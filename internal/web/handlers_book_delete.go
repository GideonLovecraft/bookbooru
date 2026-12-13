package web

import (
	"io"
	"net/http"
	"os"

	"bookbooru/internal/db"
	"bookbooru/internal/library"
	"bookbooru/internal/models"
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
	parked, err := s.parkBookFiles(img)
	if err != nil {
		logx.Warnf("delete book %d: park file: %v", img.ID, err)
		http.Error(w, "Could not move the book file to trash.", http.StatusInternalServerError)
		return
	}
	// Every path is already parked, so a normal delete only removes the row and
	// artifacts; UnlinkImageFile sees the missing paths and leaves them alone.
	res, err := cx.DeleteImages(r.Context(), []int64{img.ID}, library.DeleteOptions{}, nil)
	if err != nil || len(res.Deleted) == 0 {
		restoreParkedFiles(parked)
		if err != nil {
			logx.Warnf("delete book %d: %v", img.ID, err)
		}
		http.Error(w, "Could not remove the book from the catalog.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

type parkedBookFile struct {
	trashed string
	original string
}

// parkBookFiles moves every file the catalog holds for a book, including
// aliases, into the hidden recoverable trash before its rows are deleted.
func (s *Server) parkBookFiles(img *models.Image) ([]parkedBookFile, error) {
	paths, err := db.QueryStrings(s.db().Read, `SELECT path FROM image_paths WHERE image_id = ?`, img.ID)
	if err != nil {
		return nil, err
	}
	canonical := img.CanonicalPath
	if canonical == "" {
		_ = s.db().Read.QueryRow(`SELECT canonical_path FROM images WHERE id = ?`, img.ID).Scan(&canonical)
	}
	if canonical != "" {
		paths = append(paths, canonical)
	}
	seen := make(map[string]bool, len(paths))
	var parked []parkedBookFile
	for _, path := range paths {
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		if _, err := os.Stat(path); os.IsNotExist(err) {
			continue
		}
		dest, err := s.trashFile(img, path, "books")
		if err != nil {
			restoreParkedFiles(parked)
			return nil, err
		}
		parked = append(parked, parkedBookFile{trashed: dest, original: path})
	}
	return parked, nil
}

func restoreParkedFiles(files []parkedBookFile) {
	for i := len(files) - 1; i >= 0; i-- {
		if err := restoreTrashedFile(files[i].trashed, files[i].original); err != nil {
			logx.Warnf("restore parked file %q: %v", files[i].original, err)
		}
	}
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
