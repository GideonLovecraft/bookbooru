package web

import (
	"net/http"
	"regexp"
	"strings"

	"bookbooru/internal/gallery"
	"bookbooru/internal/tags"
)

var yearRe = regexp.MustCompile(`(?:^|\D)((?:19|20)\d{2})(?:\D|$)`)

func (s *Server) bookGenerateTags(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	bm, err := gallery.LoadBookMeta(s.db().Read, img.ID)
	if err != nil {
		s.notFoundHandler(w, r)
		return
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
	// The category supplies the prefix in the tag UI (person:…, year:…),
	// so the name itself must not repeat it.
	add(bm.Author, "person")
	add(bm.Series, "general")
	if bm.BookType != "" {
		add("booktype_"+bm.BookType, "meta")
	}
	if bm.Status != "" {
		add("status_"+bm.Status, "meta")
	}
	if bm.Rating != "" {
		add(bm.Rating, "rating")
	}
	if bm.Language != "" {
		add("language_"+bm.Language, "meta")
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
			_, _ = s.tagSvc().AddTagsToOneImage(img.ID, []int64{tag.ID}, "")
		}
	}
	http.Redirect(w, r, "/books/"+r.PathValue("id"), http.StatusSeeOther)
}
