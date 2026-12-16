package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"bookbooru/internal/ao3"
	"bookbooru/internal/library"
	"bookbooru/internal/models"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/tags"
)

type ao3TagSyncState struct {
	InProgress bool                         `json:"in_progress"`
	Gallery    string                       `json:"gallery,omitempty"`
	WorkID     int64                        `json:"work_id,omitempty"`
	StartedAt  time.Time                    `json:"started_at,omitempty"`
	Pages      map[string]*ao3.TagPage      `json:"pages,omitempty"`
	History    map[string]ao3WorkTagHistory `json:"history,omitempty"`
}

func (s *Server) ao3TagStatePath() string {
	return filepath.Join(s.dataPath(), "ao3", "tag-sync.json")
}

func (s *Server) loadAO3TagState() ao3TagSyncState {
	st := ao3TagSyncState{Pages: map[string]*ao3.TagPage{}}
	raw, err := os.ReadFile(s.ao3TagStatePath())
	if err != nil {
		return st
	}
	if json.Unmarshal(raw, &st) != nil {
		return ao3TagSyncState{Pages: map[string]*ao3.TagPage{}}
	}
	if st.Pages == nil {
		st.Pages = map[string]*ao3.TagPage{}
	}
	if st.History == nil {
		st.History = map[string]ao3WorkTagHistory{}
	}
	for _, page := range st.Pages {
		if page != nil && page.Name != "" {
			st.Pages[ao3TagKey(page.Name)] = page
		}
	}
	return st
}

func (s *Server) saveAO3TagState(st ao3TagSyncState) error {
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	path := s.ao3TagStatePath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "tag-sync-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	_ = os.Remove(path)
	return os.Rename(tmpName, path)
}

func (s *Server) beginAO3TagSync(cx *library.Gallery, workID int64) error {
	if err := s.jobs.Start(models.JobTypeAO3Tags, cx.Name); err != nil {
		return err
	}
	st := s.loadAO3TagState()
	st.InProgress = true
	st.Gallery = cx.Name
	st.WorkID = workID
	st.StartedAt = time.Now().UTC()
	if err := s.saveAO3TagState(st); err != nil {
		logx.Warnf("AO3 tag sync: save resume state: %v", err)
	}
	ctx := s.jobs.Context()
	go s.runAO3TagSyncJob(ctx, cx, workID)
	return nil
}

func (s *Server) runAO3TagSyncJob(ctx context.Context, cx *library.Gallery, workID int64) {
	defer func() {
		if v := recover(); v != nil {
			logx.Errorf("AO3 tag sync panic: %v", v)
			s.recordAO3TagFailure(cx, workID, "AO3 tag sync failed unexpectedly")
			s.jobs.Fail("AO3 tag sync failed unexpectedly")
		}
	}()
	if err := s.runAO3TagSync(ctx, cx, workID); err != nil {
		if ctx.Err() != nil {
			stopping := false
			select {
			case <-s.done:
				stopping = true
			default:
			}
			if !stopping {
				st := s.loadAO3TagState()
				st.InProgress = false
				_ = s.saveAO3TagState(st)
			}
			s.jobs.Complete("AO3 tag sync cancelled")
			return
		}
		s.recordAO3TagFailure(cx, workID, err.Error())
		s.jobs.Fail(err.Error())
	}
}

func (s *Server) recordAO3TagFailure(cx *library.Gallery, workID int64, message string) {
	state := s.loadAO3TagState()
	works, _ := ao3DownloadedWorks(cx.GalleryPath)
	if state.History == nil {
		state.History = map[string]ao3WorkTagHistory{}
	}
	now := time.Now().UTC()
	for _, work := range works {
		if workID != 0 && work.ID != workID {
			continue
		}
		key := ao3WorkHistoryKey(work.ID)
		h := state.History[key]
		h.WorkID, h.Title, h.Author, h.Format = work.ID, work.Title, work.Author, work.Format
		h.Error, h.Status, h.UpdatedAt = message, "error", now
		state.History[key] = h
	}
	state.InProgress = false
	if err := s.saveAO3TagState(state); err != nil {
		logx.Warnf("AO3 tag sync: save failure state: %v", err)
	}
}

// resumeAO3TagSyncOnStart continues an interrupted sync after a restart. It
// waits for the AO3 session and the single job lane, but never re-fetches a
// tag page already present in the saved cache.
func (s *Server) resumeAO3TagSyncOnStart() {
	st := s.loadAO3TagState()
	if !st.InProgress {
		return
	}
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		select {
		case <-time.After(5 * time.Second):
		case <-s.done:
			return
		}
		for {
			st := s.loadAO3TagState()
			if !st.InProgress {
				return
			}
			if s.ao3Auth != nil {
				if connected, _ := s.ao3Auth.Status(); connected {
					cx := s.get(st.Gallery)
					if st.Gallery == "" {
						cx = s.active()
					}
					if cx != nil && cx.TagSvc != nil && s.beginAO3TagSync(cx, st.WorkID) == nil {
						return
					}
				}
			}
			select {
			case <-ticker.C:
			case <-s.done:
				return
			}
		}
	}()
}

func (s *Server) downloadsAO3TagsStart(w http.ResponseWriter, r *http.Request) {
	s.startAO3TagSync(w, r, 0)
}

func (s *Server) startAO3TagSync(w http.ResponseWriter, r *http.Request, workID int64) {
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
	if workID != 0 {
		works, err := ao3DownloadedWorks(cx.GalleryPath)
		if err != nil {
			writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		found := false
		for _, work := range works {
			if work.ID == workID {
				found = true
				break
			}
		}
		if !found {
			writeDownloadJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "AO3 work not found in downloaded sidecars"})
			return
		}
	}
	if err := s.beginAO3TagSync(cx, workID); err != nil {
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "another job is already running"})
		return
	}
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true})
}

func (s *Server) downloadsAO3TagsStatus(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"ok": true, "running": false}
	if state := s.loadAO3TagState(); state.InProgress {
		out["resumable"] = true
		out["cached_pages"] = len(state.Pages)
		if state.WorkID != 0 {
			out["work_id"] = state.WorkID
		}
	} else {
		out["resumable"] = false
	}
	if st := s.jobs.Get(); st != nil && st.JobType == models.JobTypeAO3Tags {
		out["running"] = st.Running
		out["processed"] = st.Processed
		out["total"] = st.Total
		out["message"] = st.Message
		out["summary"] = st.Summary
		out["error"] = st.Error
	}
	if s.ao3 != nil {
		if wait := s.ao3.WaitInfo(); !wait.Until.IsZero() {
			out["wait_until"] = wait.Until.UnixMilli()
			out["wait_kind"] = wait.Kind
			out["wait_reason"] = wait.Reason
		}
		if used, limit := s.ao3.HourUsage(); limit > 0 {
			out["hour_requests"] = used
			out["hour_limit"] = limit
		}
	}
	writeDownloadJSON(w, http.StatusOK, out)
}

func (s *Server) downloadsAO3TagsCancel(w http.ResponseWriter, r *http.Request) {
	st := s.jobs.Get()
	if st != nil && st.JobType == models.JobTypeAO3Tags && st.Running {
		state := s.loadAO3TagState()
		state.InProgress = false
		_ = s.saveAO3TagState(state)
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
	case "freeform", "additionaltags":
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

// ao3AliasOrMerge makes a site synonym/merger the alias target. A book-created
// tag already used by works cannot simply become an alias, so merge it instead
// of leaving those works attached to the old row.
func (s *Server) ao3AliasOrMerge(cx *library.Gallery, name string, catID, canonicalID int64) (*models.Tag, error) {
	alias, err := cx.TagSvc.CreateAliasFrom(name, catID, canonicalID, "ao3")
	if err == nil {
		return alias, nil
	}
	if !errors.Is(err, tags.ErrAliasNameInUse) {
		return nil, err
	}
	existing, findErr := cx.TagSvc.FindTag(name, catID)
	if findErr != nil || existing == nil || existing.ID == canonicalID {
		return nil, err
	}
	if mergeErr := cx.TagSvc.MergeTags(existing.ID, canonicalID); mergeErr != nil {
		return nil, mergeErr
	}
	alias, err = cx.TagSvc.GetTag(existing.ID)
	if err != nil {
		return nil, err
	}
	return alias, nil
}

func (s *Server) runAO3TagSync(ctx context.Context, cx *library.Gallery, workID int64) error {
	works, err := ao3DownloadedWorks(cx.GalleryPath)
	if err != nil {
		return err
	}
	if workID != 0 {
		target := works[:0]
		for _, work := range works {
			if work.ID == workID {
				target = append(target, work)
			}
		}
		works = target
		if len(works) == 0 {
			return fmt.Errorf("AO3 work %d was not found in downloaded sidecars", workID)
		}
	}
	used := ao3UniqueWorkTags(works)
	if len(used) == 0 {
		st := s.loadAO3TagState()
		st.InProgress = false
		_ = s.saveAO3TagState(st)
		s.jobs.Complete("No AO3 tags were found on downloaded works.")
		return nil
	}
	s.jobs.Update(0, len(used), "Reading AO3 tag pages…")

	state := s.loadAO3TagState()
	if state.Pages == nil {
		state.Pages = map[string]*ao3.TagPage{}
	}
	cacheBefore := make(map[string]bool, len(state.Pages))
	for key := range state.Pages {
		cacheBefore[key] = true
	}
	queue := append([]string(nil), used...)
	visited := map[string]bool{}
	pages := map[string]*ao3.TagPage{}
	processed, networkFetches, cacheHits, skipped := 0, 0, 0, 0
	fetchErrors := map[string]string{}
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
		page := state.Pages[key]
		if page == nil {
			var fetchedPage *ao3.TagPage
			err := s.ao3Retry(ctx, func() error {
				var e error
				fetchedPage, e = s.ao3.FetchTag(ctx, name)
				return e
			})
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				skipped++
				fetchErrors[key] = err.Error()
				logx.Warnf("AO3 tag sync: %q: %v", name, err)
				continue
			}
			page = fetchedPage
			if page == nil || page.Name == "" {
				skipped++
				fetchErrors[key] = "AO3 returned an empty tag page"
				continue
			}
			state.Pages[key] = page
			state.Pages[ao3TagKey(page.Name)] = page
			if err := s.saveAO3TagState(state); err != nil {
				logx.Warnf("AO3 tag sync: save cached page %q: %v", name, err)
			}
			networkFetches++
		} else {
			cacheHits++
		}
		if page == nil || page.Name == "" {
			skipped++
			continue
		}
		processed++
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
		s.jobs.Update(processed, len(visited)+len(queue), fmt.Sprintf("Reading AO3 tag %s", page.Name))
	}
	if processed == 0 {
		return errors.New("no AO3 tag pages could be read")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	s.jobs.Update(processed, processed, "Applying AO3 tag hierarchy…")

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
	createdTags, createdAliases, createdImplications, adoptedTags, tagErrors := 0, 0, 0, 0, 0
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
		if tag.Origin != "ao3" {
			if err := cx.TagSvc.AdoptOrigin(tag.ID, "ao3"); err != nil {
				logx.Warnf("AO3 tag sync: adopt tag %q: %v", page.Name, err)
			} else {
				adoptedTags++
			}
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
		if tag.Origin != "ao3" {
			if err := cx.TagSvc.AdoptOrigin(tag.ID, "ao3"); err != nil {
				logx.Warnf("AO3 tag sync: adopt tag %q: %v", page.Merger, err)
			} else {
				adoptedTags++
			}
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
			if alias, err := s.ao3AliasOrMerge(cx, page.Name, catID, canonical.ID); err == nil {
				if alias.Origin != "ao3" {
					if err := cx.TagSvc.AdoptOrigin(alias.ID, "ao3"); err != nil {
						logx.Warnf("AO3 tag sync: adopt alias %q: %v", page.Name, err)
					} else {
						adoptedTags++
					}
				}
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
			if alias, err := s.ao3AliasOrMerge(cx, synonym, catID, canonical.ID); err == nil {
				if alias.Origin != "ao3" {
					if err := cx.TagSvc.AdoptOrigin(alias.ID, "ao3"); err != nil {
						logx.Warnf("AO3 tag sync: adopt alias %q: %v", synonym, err)
					} else {
						adoptedTags++
					}
				}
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
	summary := fmt.Sprintf("AO3 tags synced: %d pages (%d fetched, %d cached), %d tags, %d aliases, %d implications", processed, networkFetches, cacheHits, createdTags, createdAliases, createdImplications)
	if adoptedTags > 0 {
		summary += fmt.Sprintf(" (%d adopted from book)", adoptedTags)
	}
	if skipped > 0 {
		summary += fmt.Sprintf(" (%d pages skipped)", skipped)
	}
	if tagErrors > 0 {
		summary += fmt.Sprintf(" (%d tag steps skipped)", tagErrors)
	}
	summary += "."
	if state.History == nil {
		state.History = map[string]ao3WorkTagHistory{}
	}
	for _, work := range works {
		h := ao3WorkTagHistoryFor(work, state, cacheBefore)
		h.Error = ao3HistoryError(h, fetchErrors)
		state.History[ao3WorkHistoryKey(work.ID)] = h
	}
	state.InProgress = false
	if err := s.saveAO3TagState(state); err != nil {
		logx.Warnf("AO3 tag sync: clear resume state: %v", err)
	}
	s.jobs.Update(processed, processed, "AO3 tag hierarchy applied.")
	s.jobs.Complete(summary)
	return nil
}
