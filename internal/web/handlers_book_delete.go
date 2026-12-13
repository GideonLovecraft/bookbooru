package web

import (
	"net/http"

	"bookbooru/internal/library"
	"bookbooru/internal/shared/logx"
)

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
