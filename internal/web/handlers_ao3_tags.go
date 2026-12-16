package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"bookbooru/internal/ao3"
	"bookbooru/internal/book"
	"bookbooru/internal/library"
	"bookbooru/internal/models"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/tags"
)

func (s *Server) downloadsAO3TagsStart(w http.ResponseWriter, r *http.Request) {
	if s.ao3Auth == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "AO3 session unavailable"})
		return
	}
	if connected, _ := s.ao3Auth.Status(); !connected {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Connect the AO3 browser session first"})
		return
	}
	cx := s.active()
	if cx == nil || cx.TagSvc == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	if err := s.jobs.Start(models.JobTypeAO3Tags, cx.Name); err != nil {
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "another job is already running"})
		return
	}
	ctx := s.jobs.Context()
	go func() {
		defer func() {
			if v := recover(); v != nil {
				logx.Errorf("AO3 tag sync panic: %v", v)
				s.jobs.Fail("AO3 tag sync failed unexpectedly")
			}
		}()
		if err := s.runAO3TagSync(ctx, cx); err != nil {
			if ctx.Err() != nil {
				s.jobs.Complete("AO3 tag sync cancelled")
				return
			}
			s.jobs.Fail(err.Error())
		}
	}()
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true})
}

func (s *Server) downloadsAO3TagsStatus(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"ok": true, "running": false}
	if st := s.jobs.Get(); st != nil && st.JobType == models.JobTypeAO3Tags {
		out["running"] = st.Running
		out["processed"] = st.Processed
		out["total"] = st.Total
		out["message"] = st.Message
		out["summary"] = st.Summary
		out["error"] = st.Error
	}
	writeDownloadJSON(w, http.StatusOK, out)
}

func (s *Server) downloadsAO3TagsCancel(w http.ResponseWriter, r *http.Request) {
	st := s.jobs.Get()
	if st != nil && st.JobType == models.JobTypeAO3Tags && st.Running {
		s.jobs.Cancel()
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func ao3BookCategory(raw string) string {
	switch strings.ToLower(strings.ReplaceAll(strings.TrimSpace(raw), " ", "")) {
	case "fandom":
		return "fandom"
	case "character":
		return "character"
	case "relationship":
		return "relationship"
	case "freeform":
		return "general"
	case "archivewarning":
		return "warning"
	case "category":
		return "ao3_category"
	case "media":
		return "media"
	case "rating":
		return "rating"
	}
	return ""
}

func ao3TagKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// ao3UsedTags reads AO3 sidecars in the active gallery and returns only source
// tag groups, so the job stays bounded to works actually downloaded here.
func ao3UsedTags(galleryPath string) ([]string, error) {
	seen := map[string]bool{}
	var names []string
	err := filepath.WalkDir(galleryPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".json") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		var m book.Metadata
		if json.Unmarshal(raw, &m) != nil {
			return nil
		}
		extraID, _ := m.Extra["ao3_id"].(float64)
		if extraID == 0 && !strings.Contains(strings.ToLower(m.Source), "archiveofourown.org") {
			return nil
		}
		for _, tag := range m.Tags {
			switch strings.ToLower(strings.TrimSpace(tag.Category)) {
			case "fandom", "warning", "ao3_category", "relationship", "character", "general":
			default:
				continue
			}
			name := strings.TrimSpace(tag.Name)
			if name == "" {
				continue
			}
			key := ao3TagKey(name)
			if seen[key] {
				continue
			}
			seen[key] = true
			names = append(names, name)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	return names, nil
}

func (s *Server) ao3EnsureCategory(cx *library.Gallery, name string) (int64, error) {
	if name == "" || name == "rating" {
		return 0, nil
	}
	if id, ok, err := tags.CategoryIDByName(cx.DB, name); err == nil && ok {
		return id, nil
	} else if err != nil {
		return 0, err
	}
	if c, err := cx.TagSvc.CreateCategory(name, "#888888"); err == nil {
		return c.ID, nil
	} else {
		if id, ok, lookupErr := tags.CategoryIDByName(cx.DB, name); lookupErr == nil && ok {
			return id, nil
		}
		return 0, err
	}
}

func (s *Server) runAO3TagSync(ctx context.Context, cx *library.Gallery) error {
	used, err := ao3UsedTags(cx.GalleryPath)
	if err != nil {
		return err
	}
	if len(used) == 0 {
		s.jobs.Complete("No AO3 tags were found on downloaded works.")
		return nil
	}
	s.jobs.Update(0, len(used), "Reading AO3 tag pages…")

	queue := append([]string(nil), used...)
	visited := map[string]bool{}
	pages := map[string]*ao3.TagPage{}
	fetched, skipped := 0, 0
	for len(queue) > 0 {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		name := queue[0]
		queue = queue[1:]
		key := ao3TagKey(name)
		if key == "" || visited[key] {
			continue
		}
		visited[key] = true
		var page *ao3.TagPage
		err := s.ao3Retry(ctx, func() error {
			var e error
			page, e = s.ao3.FetchTag(ctx, name)
			return e
		})
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			skipped++
			logx.Warnf("AO3 tag sync: %q: %v", name, err)
			continue
		}
		if page == nil || page.Name == "" {
			skipped++
			continue
		}
		fetched++
		pages[ao3TagKey(page.Name)] = page
		for _, parent := range append(append([]string(nil), page.Parents...), page.MetaTags...) {
			pk := ao3TagKey(parent)
			if pk != "" && !visited[pk] {
				queue = append(queue, parent)
			}
		}
		if page.Merger != "" {
			mk := ao3TagKey(page.Merger)
			if mk != "" && !visited[mk] {
				queue = append(queue, page.Merger)
			}
		}
		s.jobs.Update(fetched, len(visited)+len(queue), fmt.Sprintf("Reading AO3 tag %s", page.Name))
	}
	if fetched == 0 {
		return errors.New("no AO3 tag pages could be read")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	s.jobs.Update(fetched, fetched, "Applying AO3 tag hierarchy…")

	sorted := make([]*ao3.TagPage, 0, len(pages))
	for _, page := range pages {
		sorted = append(sorted, page)
	}
	sort.Slice(sorted, func(i, j int) bool { return strings.ToLower(sorted[i].Name) < strings.ToLower(sorted[j].Name) })

	categoryIDs := map[string]int64{}
	for _, page := range sorted {
		cat := ao3BookCategory(page.Category)
		if cat == "" || cat == "rating" {
			continue
		}
		if _, ok := categoryIDs[cat]; ok {
			continue
		}
		id, err := s.ao3EnsureCategory(cx, cat)
		if err != nil {
			logx.Warnf("AO3 tag sync: category %q: %v", cat, err)
			continue
		}
		categoryIDs[cat] = id
	}

	tagByKey := map[string]*models.Tag{}
	createdTags, createdAliases, createdImplications, tagErrors := 0, 0, 0, 0
	for _, page := range sorted {
		if page.Merger != "" {
			continue
		}
		cat := ao3BookCategory(page.Category)
		catID := categoryIDs[cat]
		if cat == "" || cat == "rating" || catID == 0 {
			continue
		}
		tag, err := cx.TagSvc.GetOrCreateTagFrom(page.Name, catID, "ao3")
		if err != nil {
			tagErrors++
			logx.Warnf("AO3 tag sync: create tag %q: %v", page.Name, err)
			continue
		}
		tagByKey[ao3TagKey(page.Name)] = tag
		createdTags++
	}
	// A merger target normally was queued and fetched, but keep the alias
	// useful even if its page was skipped.
	for _, page := range sorted {
		if page.Merger == "" {
			continue
		}
		key := ao3TagKey(page.Merger)
		if tagByKey[key] != nil {
			continue
		}
		cat := ao3BookCategory(page.Category)
		catID := categoryIDs[cat]
		if cat == "" || cat == "rating" || catID == 0 {
			continue
		}
		tag, err := cx.TagSvc.GetOrCreateTagFrom(page.Merger, catID, "ao3")
		if err != nil {
			tagErrors++
			logx.Warnf("AO3 tag sync: create canonical tag %q: %v", page.Merger, err)
			continue
		}
		tagByKey[key] = tag
		createdTags++
	}
	for _, page := range sorted {
		cat := ao3BookCategory(page.Category)
		catID := categoryIDs[cat]
		if cat == "" || cat == "rating" || catID == 0 {
			continue
		}
		if page.Merger != "" {
			canonical := tagByKey[ao3TagKey(page.Merger)]
			if canonical == nil {
				continue
			}
			if _, err := cx.TagSvc.CreateAliasFrom(page.Name, catID, canonical.ID, "ao3"); err == nil {
				createdAliases++
			} else {
				tagErrors++
			}
			continue
		}
		canonical := tagByKey[ao3TagKey(page.Name)]
		if canonical == nil {
			continue
		}
		for _, synonym := range page.Synonyms {
			if ao3TagKey(synonym) == ao3TagKey(page.Name) {
				continue
			}
			if _, err := cx.TagSvc.CreateAliasFrom(synonym, catID, canonical.ID, "ao3"); err == nil {
				createdAliases++
			} else {
				tagErrors++
			}
		}
	}
	for _, page := range sorted {
		if page.Merger != "" {
			continue
		}
		child := tagByKey[ao3TagKey(page.Name)]
		if child == nil {
			continue
		}
		parents := append(append([]string(nil), page.Parents...), page.MetaTags...)
		for _, parentName := range parents {
			key := ao3TagKey(parentName)
			if pp := pages[key]; pp != nil && pp.Merger != "" {
				key = ao3TagKey(pp.Merger)
			}
			parent := tagByKey[key]
			if parent == nil || parent.ID == child.ID {
				continue
			}
			isNew, err := cx.TagSvc.AddImplicationFrom(child.ID, parent.ID, "ao3")
			if err != nil {
				if !errors.Is(err, tags.ErrImplicationSelf) {
					tagErrors++
				}
				continue
			}
			if isNew {
				createdImplications++
			}
		}
	}
	summary := fmt.Sprintf("AO3 tags synced: %d pages, %d tags, %d aliases, %d implications", fetched, createdTags, createdAliases, createdImplications)
	if skipped > 0 {
		summary += fmt.Sprintf(" (%d pages skipped)", skipped)
	}
	if tagErrors > 0 {
		summary += fmt.Sprintf(" (%d tag steps skipped)", tagErrors)
	}
	summary += "."
	s.jobs.Update(fetched, fetched, "AO3 tag hierarchy applied.")
	s.jobs.Complete(summary)
	return nil
}
