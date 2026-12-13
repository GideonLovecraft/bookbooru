package web

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bookbooru/internal/book"
	"bookbooru/internal/fb2convert"
	"bookbooru/internal/gallery"
	"bookbooru/internal/models"
)

type bookConvertData struct {
	baseData
	Image     models.Image
	Book      models.BookMetadata
	Size      int64
	SizeLabel string
	Error     string
}

func sizeLabel(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d bytes", n)
	}
}

func (s *Server) convertStagingPath(id int64) string {
	return filepath.Join(s.dataPath(), "convert", fmt.Sprintf("%d.epub", id))
}

func (s *Server) renderConvertPage(w http.ResponseWriter, r *http.Request, img *models.Image, bm *models.BookMetadata, msg string, status int) {
	size := int64(0)
	if info, err := os.Stat(s.convertStagingPath(img.ID)); err == nil {
		size = info.Size()
	}
	if status != 0 {
		w.WriteHeader(status)
	}
	s.renderTemplate(w, "book_convert.html", bookConvertData{
		baseData: s.base(r, "gallery", "Convert to EPUB 3 - "+s.booruName()),
		Image:     *img,
		Book:      *bm,
		Size:      size,
		SizeLabel: sizeLabel(size),
		Error:     msg,
	})
}

func (s *Server) bookConvertPreview(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	if img.FileType != "fb2" {
		s.notFoundHandler(w, r)
		return
	}
	bm, err := gallery.LoadBookMeta(s.db().Read, img.ID)
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	if _, err := os.Stat(img.CanonicalPath); err != nil {
		s.renderConvertPage(w, r, img, bm, "The FB2 source file is missing.", http.StatusBadRequest)
		return
	}
	stage := s.convertStagingPath(img.ID)
	_ = os.Remove(stage)
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	if err := fb2convert.Convert(ctx, img.CanonicalPath, stage, filepath.Join(s.dataPath(), "tools")); err != nil {
		_ = os.Remove(stage)
		s.renderConvertPage(w, r, img, bm, "Conversion failed: "+err.Error(), http.StatusBadRequest)
		return
	}
	s.renderConvertPage(w, r, img, bm, "", 0)
}

func (s *Server) bookConvertCancel(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	_ = os.Remove(s.convertStagingPath(img.ID))
	http.Redirect(w, r, fmt.Sprintf("/books/%d", img.ID), http.StatusSeeOther)
}

func (s *Server) bookConvertConfirm(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	if img.FileType != "fb2" {
		s.notFoundHandler(w, r)
		return
	}
	bm, err := gallery.LoadBookMeta(s.db().Read, img.ID)
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	stage := s.convertStagingPath(img.ID)
	if _, err := os.Stat(stage); err != nil {
		s.renderConvertPage(w, r, img, bm, "Converted file expired. Run the conversion again.", http.StatusBadRequest)
		return
	}
	cx := s.active()
	if cx == nil {
		s.renderConvertPage(w, r, img, bm, "No active library.", http.StatusBadRequest)
		return
	}
	original := img.CanonicalPath
	target := convertedTargetPath(original)
	if !gallery.NamedInside(cx.GalleryPath, target) {
		s.renderConvertPage(w, r, img, bm, "The converted file would leave the library folder.", http.StatusBadRequest)
		return
	}
	// Write the sidecar before the EPUB appears so the watcher never imports
	// fbc's generated metadata over the operator's metadata.
	sidecar := book.SidecarPath(target)
	oldSidecar := book.SidecarPath(original)
	newImg := *img
	newImg.CanonicalPath = target
	newImg.FileType = "epub"
	s.writeBookSidecar(&newImg, *bm)
	if _, err := os.Stat(sidecar); err != nil {
		s.renderConvertPage(w, r, img, bm, "Could not write the metadata sidecar.", http.StatusInternalServerError)
		return
	}
	sum, md5sum, size, err := copyConvertedAtomic(stage, target)
	if err != nil {
		_ = os.Remove(sidecar)
		s.renderConvertPage(w, r, img, bm, "Could not save the EPUB: "+err.Error(), http.StatusInternalServerError)
		return
	}
	var other int64
	if err := s.db().Read.QueryRow(`SELECT id FROM images WHERE sha256 = ? AND id <> ?`, sum, img.ID).Scan(&other); err == nil {
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		s.renderConvertPage(w, r, img, bm, fmt.Sprintf("That EPUB already exists as book #%d.", other), http.StatusConflict)
		return
	}
	folder := ""
	if rel, err := filepath.Rel(cx.GalleryPath, filepath.Dir(target)); err == nil && rel != "." {
		folder = filepath.ToSlash(rel)
	}
	info, err := os.Stat(target)
	if err != nil {
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		s.renderConvertPage(w, r, img, bm, "Could not stat the EPUB.", http.StatusInternalServerError)
		return
	}
	tx, err := s.db().Write.Begin()
	if err != nil {
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		s.renderConvertPage(w, r, img, bm, "Could not start the database update.", http.StatusInternalServerError)
		return
	}
	rollback := func() { _ = tx.Rollback() }
	if _, err = tx.Exec(
		`UPDATE images SET sha256 = ?, md5 = ?, canonical_path = ?, folder_path = ?, file_type = 'epub',
		 file_size = ?, width = NULL, height = NULL, is_missing = 0 WHERE id = ?`,
		sum, md5sum, target, folder, size, img.ID); err != nil {
		rollback()
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		s.renderConvertPage(w, r, img, bm, "Could not update the book row: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if _, err = tx.Exec(`DELETE FROM image_paths WHERE image_id = ?`, img.ID); err != nil {
		rollback()
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		s.renderConvertPage(w, r, img, bm, "Could not update image paths: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if _, err = tx.Exec(
		`INSERT INTO image_paths (image_id, path, is_canonical, mtime_unix, mtime_nsec) VALUES (?, ?, 1, ?, ?)`,
		img.ID, target, info.ModTime().Unix(), info.ModTime().Nanosecond()); err != nil {
		rollback()
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		s.renderConvertPage(w, r, img, bm, "Could not record the new path: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if sc, statErr := os.Stat(sidecar); statErr == nil {
		_, _ = tx.Exec(`UPDATE images SET meta_mtime = ? WHERE id = ?`,
			float64(sc.ModTime().UnixNano())/1e9, img.ID)
	}
	if err = tx.Commit(); err != nil {
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		s.renderConvertPage(w, r, img, bm, "Could not commit the conversion: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if oldSidecar != sidecar {
		_ = os.Remove(oldSidecar)
	}
	_ = gallery.Rebuild(target, s.thumbnailsPath(), img.ID, "epub")
	_, _ = gallery.RecomputeAndStorePhash(context.Background(), s.db(), img.ID, s.thumbnailsPath())
	_ = os.Remove(stage)
	removed := true
	if err := os.Remove(original); err != nil {
		removed = false
	}
	status := "1"
	if !removed {
		status = "partial"
	}
	http.Redirect(w, r, fmt.Sprintf("/books/%d?converted=%s", img.ID, status), http.StatusSeeOther)
}

func convertedTargetPath(source string) string {
	ext := filepath.Ext(source)
	base := strings.TrimSuffix(source, ext)
	candidate := base + ".epub"
	if _, err := os.Stat(candidate); os.IsNotExist(err) {
		return candidate
	}
	for i := 2; ; i++ {
		candidate = fmt.Sprintf("%s (converted %d).epub", base, i)
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}

func copyConvertedAtomic(src, dst string) (sha, md5sum string, size int64, err error) {
	_ = os.Remove(dst)
	in, err := os.Open(src)
	if err != nil {
		return "", "", 0, err
	}
	defer func() { _ = in.Close() }()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".bookbooru-convert-*.epub")
	if err != nil {
		return "", "", 0, err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	sh := sha256.New()
	mh := md5.New()
	n, copyErr := io.Copy(io.MultiWriter(tmp, sh, mh), in)
	closeErr := tmp.Close()
	if copyErr != nil {
		return "", "", 0, copyErr
	}
	if closeErr != nil {
		return "", "", 0, closeErr
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return "", "", 0, err
	}
	cleanup = false
	return hex.EncodeToString(sh.Sum(nil)), hex.EncodeToString(mh.Sum(nil)), n, nil
}
