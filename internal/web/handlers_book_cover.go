package web

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"bookbooru/internal/book"
	"bookbooru/internal/gallery"
	"bookbooru/internal/models"
)

const maxCoverBytes = 20 << 20

func (s *Server) customCoverPath(id int64) string {
	return filepath.Join(s.thumbnailsPath(), fmt.Sprintf("%d_custom.jpg", id))
}

func (s *Server) hiddenCoverPath(id int64) string {
	return filepath.Join(s.thumbnailsPath(), fmt.Sprintf("%d_nocover.jpg", id))
}

func (s *Server) bookCoverPost(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	if err := os.MkdirAll(s.thumbnailsPath(), 0o755); err != nil {
		http.Error(w, "could not store cover", http.StatusInternalServerError)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxCoverBytes)
	src, _, err := r.FormFile("cover")
	if err != nil {
		http.Redirect(w, r, fmt.Sprintf("/books/%d?cover=missing", img.ID), http.StatusSeeOther)
		return
	}
	defer func() { _ = src.Close() }()
	if err := book.WriteCustomCover(src, s.customCoverPath(img.ID)); err != nil {
		http.Redirect(w, r, fmt.Sprintf("/books/%d?cover=invalid", img.ID), http.StatusSeeOther)
		return
	}
	_ = os.Remove(s.hiddenCoverPath(img.ID))
	http.Redirect(w, r, fmt.Sprintf("/books/%d?cover=updated", img.ID), http.StatusSeeOther)
}

func (s *Server) bookCoverDelete(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	if err := os.MkdirAll(s.thumbnailsPath(), 0o755); err != nil {
		http.Error(w, "could not store cover", http.StatusInternalServerError)
		return
	}
	primary := filepath.Join(s.thumbnailsPath(), fmt.Sprintf("%d.jpg", img.ID))
	_ = os.Remove(s.customCoverPath(img.ID))
	_ = os.Remove(s.hiddenCoverPath(img.ID))
	if img.IsGhost {
		if err := book.WriteGhostCover(primary); err != nil {
			http.Error(w, "could not render cover", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/books/%d?cover=removed", img.ID), http.StatusSeeOther)
		return
	}
	if !img.IsGhost && img.CanonicalPath != "" {
		if err := book.WriteThumbnail(img.CanonicalPath, img.FileType, primary); err == nil {
			http.Redirect(w, r, fmt.Sprintf("/books/%d?cover=removed", img.ID), http.StatusSeeOther)
			return
		}
	}
	bm, err := gallery.LoadBookMeta(s.db().Read, img.ID)
	if err != nil {
		bm = &models.BookMetadata{Title: filepath.Base(img.CanonicalPath)}
	}
	title := bm.Title
	if title == "" {
		title = filepath.Base(img.CanonicalPath)
	}
	if err := book.WritePlaceholder(book.Metadata{Title: title, Author: bm.Author, Type: bm.BookType}, primary); err != nil {
		http.Error(w, "could not render cover", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/books/%d?cover=removed", img.ID), http.StatusSeeOther)
}
