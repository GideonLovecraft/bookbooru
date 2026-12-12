package web

import (
	"fmt"
	"net/http"
)

// removeNonBookRows drops image/video/archive rows from this library. It
// never touches the files on disk, and ingest now refuses those formats.
func (s *Server) removeNonBookRows(w http.ResponseWriter, r *http.Request) {
	cx := s.active()
	if cx == nil {
		http.Error(w, "no active library", http.StatusBadRequest)
		return
	}
	tx, err := s.db().Write.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(
		`DELETE FROM dup_groups WHERE original_image_id IN (
		   SELECT id FROM images WHERE file_type NOT IN ('epub','pdf','fb2','html','ghost'))`,
	); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res, err := tx.Exec(
		`DELETE FROM images WHERE file_type NOT IN ('epub','pdf','fb2','html','ghost')`,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tx.Commit(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	cx.InvalidateCaches()
	removed, _ := res.RowsAffected()
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"ok":true,"removed":%d}`, removed)
}
