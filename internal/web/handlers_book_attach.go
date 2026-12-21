package web

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"bookbooru/internal/gallery"
	"bookbooru/internal/models"
	"bookbooru/internal/shared/logx"
)

type bookAttachData struct {
	baseData
	Image models.File
	Book  models.BookMetadata
	Error string
}

func (s *Server) bookAttachForm(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	if !img.IsGhost {
		s.notFoundHandler(w, r)
		return
	}
	bm, err := gallery.LoadBookMeta(s.db().Read, img.ID)
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	s.renderTemplate(w, "book_attach.html", bookAttachData{
		baseData: s.base(r, "gallery", "Attach file - "+s.booruName()),
		Image:    *img,
		Book:     *bm,
	})
}

func (s *Server) bookAttachPost(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	if !img.IsGhost {
		s.notFoundHandler(w, r)
		return
	}
	cfg := s.cfgSnapshot()
	maxBytes := int64(cfg.Gallery.MaxFileSizeMB) * 1024 * 1024
	if maxBytes > 0 {
		r.Body = http.MaxBytesReader(w, r.Body, maxBytes+8<<20)
	}
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		s.renderAttachError(w, r, img, "Upload too large or invalid.")
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		s.renderAttachError(w, r, img, "Choose a file to attach.")
		return
	}
	fh := files[0]
	if maxBytes > 0 && fh.Size > maxBytes {
		s.renderAttachError(w, r, img, "That file is over the configured size limit.")
		return
	}

	name := gallery.SanitizeReceivedName(fh.Filename)
	fileType := models.ExtFileType(name)
	if fileType == "" {
		s.renderAttachError(w, r, img, "Unsupported file type. Use EPUB, PDF, FB2, HTML, MOBI or AZW3.")
		return
	}
	cx := s.active()
	if cx == nil {
		s.renderAttachError(w, r, img, "No active library.")
		return
	}
	destDir := cx.GalleryPath
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		s.renderAttachError(w, r, img, "Could not create the library folder.")
		return
	}
	path := uniqueAttachmentPath(destDir, name)
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		s.renderAttachError(w, r, img, "Could not save the file.")
		return
	}
	src, err := fh.Open()
	if err != nil {
		_ = out.Close()
		_ = os.Remove(path)
		s.renderAttachError(w, r, img, "Could not read the upload.")
		return
	}
	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(out, hash), src)
	_ = src.Close()
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(path)
		s.renderAttachError(w, r, img, "Could not save the file.")
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		_ = os.Remove(path)
		s.renderAttachError(w, r, img, "Could not stat the saved file.")
		return
	}
	sum := hex.EncodeToString(hash.Sum(nil))
	var existing int64
	if err := s.db().Read.QueryRow(`SELECT id FROM files WHERE sha256 = ? AND id <> ?`, sum, img.ID).Scan(&existing); err == nil {
		_ = os.Remove(path)
		s.renderAttachError(w, r, img, fmt.Sprintf("That file is already in the library as book #%d.", existing))
		return
	}
	rel, err := filepath.Rel(destDir, filepath.Dir(path))
	if err != nil {
		rel = ""
	}
	folder := ""
	if rel != "." {
		folder = filepath.ToSlash(rel)
	}
	res, err := s.db().Write.Exec(
		`UPDATE files SET sha256 = ?, canonical_path = ?, folder_path = ?, file_type = ?, file_size = ?,
		 is_ghost = 0, is_missing = 0, origin = ? WHERE id = ? AND is_ghost = 1`,
		sum, path, folder, fileType, info.Size(), models.OriginUpload, img.ID)
	if err != nil {
		_ = os.Remove(path)
		s.renderAttachError(w, r, img, "Could not attach the file: "+err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n != 1 {
		_ = os.Remove(path)
		s.renderAttachError(w, r, img, "That ghost book no longer exists.")
		return
	}
	_, _ = s.db().Write.Exec(
		`INSERT INTO file_paths (file_id, path, is_canonical, mtime_unix, mtime_nsec, created_unix) VALUES (?, ?, 1, ?, ?, ?)`,
		img.ID, path, info.ModTime().Unix(), info.ModTime().Nanosecond(), gallery.FileCreatedUnix(info))
	// The ghost's metadata is operator-authored and wins over the file's.
	if err := s.generateBookTags(img.ID); err != nil {
		logx.Warnf("attach file: metadata tags for %d: %v", img.ID, err)
	}
	_ = gallery.Rebuild(path, s.thumbnailsPath(), img.ID, fileType)
	http.Redirect(w, r, fmt.Sprintf("/books/%d%s", img.ID, parseBackContext(r).QueryString("?")), http.StatusSeeOther)
}

func (s *Server) renderAttachError(w http.ResponseWriter, r *http.Request, img *models.File, msg string) {
	bm, err := gallery.LoadBookMeta(s.db().Read, img.ID)
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	w.WriteHeader(http.StatusBadRequest)
	s.renderTemplate(w, "book_attach.html", bookAttachData{
		baseData: s.base(r, "gallery", "Attach file - "+s.booruName()),
		Image:    *img,
		Book:     *bm,
		Error:    msg,
	})
}

func uniqueAttachmentPath(dir, name string) string {
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	if stem == "" {
		stem = "book"
	}
	for i := 1; ; i++ {
		candidate := filepath.Join(dir, name)
		if i > 1 {
			candidate = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", stem, i, ext))
		}
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}
