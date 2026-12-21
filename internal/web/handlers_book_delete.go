package web

import (
	"fmt"
	"net/http"

	"bookbooru/internal/library"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/works"
)

// bookDeleteGhost removes the file but keeps its metadata record as a ghost.
// ghostWorkFile regenerates metadata tags, including meta:ghost.
func (s *Server) bookDeleteGhost(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	if !img.IsGhost {
		if err := s.ghostWorkFile(img.ID); err != nil {
			logx.Warnf("delete book %d as ghost: %v", img.ID, err)
			http.Error(w, "Could not keep the book as a ghost.", http.StatusInternalServerError)
			return
		}
	}
	http.Redirect(w, r, fmt.Sprintf("/books/%d", img.ID), http.StatusSeeOther)
}

// bookDelete removes the catalog row and permanently deletes the book files.
func (s *Server) bookDelete(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	cx := s.active()
	if cx == nil {
		http.Error(w, "no active library", http.StatusServiceUnavailable)
		return
	}
	if wid := s.workIDForFile(img.ID); wid != 0 {
		wk, err := works.ByID(s.db(), wid)
		if err == nil {
			ids := make([]int64, 0, len(wk.Files))
			for _, f := range wk.Files {
				ids = append(ids, f.FileID)
			}
			// Remove the work before its files: the delete trigger must not
			// trip over this work's primary pointer.
			if _, err := s.db().Write.Exec(`DELETE FROM works WHERE id = ?`, wid); err != nil {
				logx.Warnf("delete work %d: %v", wid, err)
				http.Error(w, "Could not delete the book.", http.StatusInternalServerError)
				return
			}
			if _, err := cx.DeleteImages(r.Context(), ids, library.DeleteOptions{ContinuePastFailure: true}, nil); err != nil {
				logx.Warnf("delete book %d files: %v", img.ID, err)
				http.Error(w, "Could not delete the book.", http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
	}
	res, err := cx.DeleteImages(r.Context(), []int64{img.ID}, library.DeleteOptions{}, nil)
	if err != nil || len(res.Deleted) == 0 {
		if err != nil {
			logx.Warnf("delete book %d: %v", img.ID, err)
		}
		http.Error(w, "Could not delete the book.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
