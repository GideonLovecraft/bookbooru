package web

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"bookbooru/internal/library"
	"bookbooru/internal/shared/logx"
)

type duplicatesPageData struct {
	baseData
	Groups  []duplicateGroup
	Copied  bool
	Deleted bool
}

type duplicateGroup struct {
	Title  string
	Author string
	Copies []duplicateCopy
}

type duplicateCopy struct {
	ID       int64
	FileType string
	FileSize int64
	Path     string
}

func (s *Server) duplicatesHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db().Read.Query(
		`SELECT bm.image_id, bm.title, bm.author, i.file_type, i.file_size, i.canonical_path
		 FROM book_metadata bm
		 JOIN images i ON i.id = bm.image_id
		 WHERE trim(bm.title) != ''
		 ORDER BY lower(bm.title), lower(bm.author), i.id`)
	if err != nil {
		http.Error(w, "Could not load duplicates.", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type group struct {
		title, author string
		copies        []duplicateCopy
	}
	order := []string{}
	groups := map[string]*group{}
	for rows.Next() {
		var title, author string
		var copy duplicateCopy
		if err := rows.Scan(&copy.ID, &title, &author, &copy.FileType, &copy.FileSize, &copy.Path); err != nil {
			http.Error(w, "Could not load duplicates.", http.StatusInternalServerError)
			return
		}
		key := strings.ToLower(strings.TrimSpace(title)) + "\x00" + strings.ToLower(strings.TrimSpace(author))
		g := groups[key]
		if g == nil {
			g = &group{title: strings.TrimSpace(title), author: strings.TrimSpace(author)}
			groups[key] = g
			order = append(order, key)
		}
		g.copies = append(g.copies, copy)
	}
	data := duplicatesPageData{
		Copied:  r.URL.Query().Get("copied") == "1",
		Deleted: r.URL.Query().Get("deleted") == "1",
	}
	for _, key := range order {
		if g := groups[key]; len(g.copies) > 1 {
			data.Groups = append(data.Groups, duplicateGroup{Title: g.title, Author: g.author, Copies: g.copies})
		}
	}
	data.baseData = s.base(r, "duplicates", "Duplicates - "+s.booruName())
	s.renderTemplate(w, "duplicates.html", data)
}

func (s *Server) duplicatesCopyTags(w http.ResponseWriter, r *http.Request) {
	if !parseFormOK(w, r) {
		return
	}
	source, ok := formID(w, r, "source_id")
	if !ok {
		return
	}
	target, ok := formID(w, r, "target_id")
	if !ok {
		return
	}
	if source == target {
		http.Redirect(w, r, "/duplicates", http.StatusSeeOther)
		return
	}
	if err := s.copyBookTags(source, target); err != nil {
		logx.Warnf("duplicate copy tags %d -> %d: %v", source, target, err)
		http.Error(w, "Could not copy tags.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/duplicates?copied=1", http.StatusSeeOther)
}

func (s *Server) duplicatesDelete(w http.ResponseWriter, r *http.Request) {
	if !parseFormOK(w, r) {
		return
	}
	id, ok := formID(w, r, "image_id")
	if !ok {
		return
	}
	if raw := strings.TrimSpace(r.FormValue("copy_from")); raw != "" {
		source, err := parseID(raw)
		if err != nil || source == id {
			http.Error(w, "Bad source copy.", http.StatusBadRequest)
			return
		}
		if err := s.copyBookTags(source, id); err != nil {
			logx.Warnf("duplicate delete copy tags %d -> %d: %v", source, id, err)
			http.Error(w, "Could not copy tags before deleting.", http.StatusInternalServerError)
			return
		}
	}
	cx := s.active()
	if cx == nil {
		http.Error(w, "No active library.", http.StatusServiceUnavailable)
		return
	}
	res, err := cx.DeleteImages(context.Background(), []int64{id}, library.DeleteOptions{}, nil)
	if err != nil || len(res.Deleted) == 0 {
		logx.Warnf("duplicate delete %d: %v", id, err)
		http.Error(w, "Could not delete the duplicate.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/duplicates?deleted=1", http.StatusSeeOther)
}

func (s *Server) copyBookTags(source, target int64) error {
	_, tags, err := s.tagSvc().GetImageTags(source)
	if err != nil {
		return err
	}
	ids := make([]int64, 0, len(tags))
	for _, t := range tags {
		if t.Category != "rating" {
			ids = append(ids, t.TagID)
		}
	}
	_, err = s.tagSvc().AddTagsToOneImage(target, ids, "duplicate copy")
	return err
}

func formID(w http.ResponseWriter, r *http.Request, field string) (int64, bool) {
	id, err := parseID(strings.TrimSpace(r.FormValue(field)))
	if err != nil || id <= 0 {
		http.Error(w, "Bad id.", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func parseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, http.ErrNotSupported
	}
	return id, nil
}
