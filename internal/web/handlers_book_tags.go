package web

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"bookbooru/internal/gallery"
	"bookbooru/internal/models"
	"bookbooru/internal/tags"
	"bookbooru/internal/works"
)

var yearRe = regexp.MustCompile(`(?:^|\D)((?:19|20)\d{2})(?:\D|$)`)

func (s *Server) bookGenerateTags(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	if err := s.generateBookTags(img.ID); err != nil {
		s.notFoundHandler(w, r)
		return
	}
	http.Redirect(w, r, "/books/"+r.PathValue("id"), http.StatusSeeOther)
}

var bookFormatTags = []string{"epub", "pdf", "fb2", "html"}

// syncWorkDerivedTags derives the work's format and language tags from its
// files/editions. They are real booru tags on the work's primary file: the
// union of every format and every language.
func (s *Server) syncWorkDerivedTags(workID int64) error {
	if workID == 0 {
		return nil
	}
	wk, err := works.ByID(s.db(), workID)
	if err != nil {
		return err
	}
	pf := wk.PrimaryFile()
	if pf == nil {
		return nil
	}
	formats := map[string]string{}
	for _, f := range wk.Files {
		if f.Format == "" {
			continue
		}
		v := strings.ToLower(strings.TrimSpace(f.Format))
		formats[v] = v
	}
	languages := map[string]string{}
	for _, e := range wk.Editions {
		v := strings.ToLower(strings.TrimSpace(e.Language))
		if v != "" {
			languages[v] = v
		}
	}
	_, imageTags, err := s.tagSvc().GetImageTags(pf.FileID)
	if err != nil {
		return err
	}
	var remove []int64
	for _, t := range imageTags {
		if strings.EqualFold(t.Category, "general") {
			for _, f := range bookFormatTags {
				if strings.EqualFold(t.TagName, f) {
					if _, ok := formats[strings.ToLower(f)]; !ok {
						remove = append(remove, t.TagID)
					}
					break
				}
			}
		}
		if strings.EqualFold(t.Category, "language") {
			if _, ok := languages[strings.ToLower(strings.TrimSpace(t.TagName))]; !ok {
				remove = append(remove, t.TagID)
			}
		}
	}
	if len(remove) > 0 {
		if err := s.tagSvc().RemoveTagsFromOneImage(pf.FileID, remove); err != nil {
			return err
		}
	}
	add := func(catName string, names map[string]string) error {
		if len(names) == 0 {
			return nil
		}
		var catID int64
		if err := s.db().Read.QueryRow(`SELECT id FROM tag_categories WHERE name = ?`, catName).Scan(&catID); err != nil {
			return err
		}
		var ids []int64
		for _, name := range names {
			tag, err := s.tagSvc().GetOrCreateTagFrom(name, catID, models.TagSourceBook)
			if err != nil {
				return err
			}
			if tag != nil {
				ids = append(ids, tag.ID)
			}
		}
		if len(ids) > 0 {
			_, err := s.tagSvc().AddTagsToOneImage(pf.FileID, ids, models.TagSourceBook)
			return err
		}
		return nil
	}
	if err := add("general", formats); err != nil {
		return err
	}
	return add("language", languages)
}

// syncFileWorkTags resolves a file to its work and refreshes derived tags.
func (s *Server) syncFileWorkTags(fileID int64) error {
	return s.syncWorkDerivedTags(s.workIDForFile(fileID))
}

func (s *Server) generateBookTags(id int64) error {
	img, err := loadImage(context.Background(), s.db(), id)
	if err != nil {
		return err
	}
	bm, err := gallery.LoadBookMeta(s.db().Read, id)
	if err != nil {
		return err
	}
	type desired struct {
		name string
		cat  string
	}
	var list []desired
	add := func(name, category string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		list = append(list, desired{name: strings.ReplaceAll(name, " ", "_"), cat: category})
	}
	// The category supplies the prefix in the tag UI (author:…, year:…),
	// so the name itself must not repeat it.
	add(bm.Author, "author")
	add(bm.Series, "series")
	if bm.BookType != "" {
		add(bm.BookType, "booktype")
	}
	if bm.Status != "" {
		add(bm.Status, "status")
	}
	if bm.Rating != "" {
		add(bm.Rating, "rating")
	}
	year := strings.TrimSpace(bm.Year)
	if year == "" {
		if m := yearRe.FindStringSubmatch(bm.Published); m != nil {
			year = m[1]
		}
	}
	if year != "" {
		list = append(list, desired{name: year, cat: "year"})
	}

	seen := map[string]bool{}
	for _, d := range list {
		d.name = tags.NormalizeTagName(d.name)
		if d.name == "" || seen[d.name] {
			continue
		}
		seen[d.name] = true
		var catID int64
		if err := s.db().Read.QueryRow(`SELECT id FROM tag_categories WHERE name = ?`, d.cat).Scan(&catID); err != nil {
			_ = s.db().Read.QueryRow(`SELECT id FROM tag_categories WHERE name = 'general'`).Scan(&catID)
		}
		tag, err := s.tagSvc().GetOrCreateTag(d.name, catID)
		if err == nil && tag != nil {
			_, _ = s.tagSvc().AddTagsToOneImage(id, []int64{tag.ID}, "")
		}
	}
	_ = img
	return s.syncFileWorkTags(id)
}

func (s *Server) batchBookGenerateTags(w http.ResponseWriter, r *http.Request) {
	s.startScopedJob(w, r, "batch-book-tags", models.JobTypeTag, false, func(ids []int64) {
		done, failed, cancelled := s.perImageLoop(ids, "generate tags", "generating tags", func(_ int, id int64) error {
			return s.generateBookTags(id)
		})
		doneMsg := fmt.Sprintf("Generated tags for %d book%s.", done, plural(done))
		if failed > 0 {
			doneMsg += fmt.Sprintf(" %d failed.", failed)
		}
		cancelMsg := fmt.Sprintf("Tag generation cancelled (%d/%d processed)", done, len(ids))
		s.jobs.Finish(nil, cancelled, cancelMsg, doneMsg)
	})
}
