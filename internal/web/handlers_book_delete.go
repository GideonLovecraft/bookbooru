package web

import (
	"io"
	"net/http"
	"os"

	"bookbooru/internal/library"
	"bookbooru/internal/shared/logx"
)

// bookDelete removes the catalog row and parks the file in recoverable trash
// instead of unlinking it.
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
	movedPath := ""
	if !img.IsGhost && img.CanonicalPath != "" {
		p, err := s.trashFile(img, img.CanonicalPath, "books")
		if err != nil {
			logx.Warnf("delete book %d: park file: %v", img.ID, err)
			http.Error(w, "Could not move the book file to trash.", http.StatusInternalServerError)
			return
		}
		movedPath = p
	}
	// The file is already parked, so a normal delete only removes the row and
	// artifacts; UnlinkImageFile sees the missing path and leaves it alone.
	res, err := cx.DeleteImages(r.Context(), []int64{img.ID}, library.DeleteOptions{}, nil)
	if err != nil || len(res.Deleted) == 0 {
		if movedPath != "" {
			if restoreErr := restoreTrashedFile(movedPath, img.CanonicalPath); restoreErr != nil {
				logx.Warnf("delete book %d: restore after failed delete: %v", img.ID, restoreErr)
			}
		}
		if err != nil {
			logx.Warnf("delete book %d: %v", img.ID, err)
		}
		http.Error(w, "Could not remove the book from the catalog.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func restoreTrashedFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Remove(src)
}
