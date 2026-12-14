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
	if bm.Language != "" {
		add(bm.Language, "language")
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
	if img.FileType != "" {
		list = append(list, desired{name: strings.ToLower(img.FileType), cat: "general"})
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
	return nil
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
