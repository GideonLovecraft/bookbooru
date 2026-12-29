package web

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
	"bookbooru/internal/shared/logx"
)

func (s *Server) convertStagingPath(id int64) string {
	return filepath.Join(s.dataPath(), "convert", fmt.Sprintf("%d.epub", id))
}

func (s *Server) bookConvertPost(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	switch img.FileType {
	case "fb2":
		s.convertFB2(w, r, img)
	case "html":
		s.convertAO3HTML(w, r, img)
	default:
		s.notFoundHandler(w, r)
	}
}

func (s *Server) convertFailed(w http.ResponseWriter, r *http.Request, msg string) {
	hxErr(w, r, msg, msg, http.StatusBadRequest)
}

func (s *Server) convertFinished(w http.ResponseWriter, r *http.Request, target string) {
	if isHTMXRequest(r) {
		w.Header().Set("HX-Redirect", target)
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (s *Server) convertFB2(w http.ResponseWriter, r *http.Request, img *models.File) {
	bm, err := gallery.LoadBookMeta(s.db().Read, img.ID)
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	if _, err := os.Stat(img.CanonicalPath); err != nil {
		s.convertFailed(w, r, "The FB2 source file is missing.")
		return
	}
	stage := s.convertStagingPath(img.ID)
	_ = os.Remove(stage)
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	if err := fb2convert.Convert(ctx, img.CanonicalPath, stage, filepath.Join(s.dataPath(), "tools")); err != nil {
		_ = os.Remove(stage)
		s.convertFailed(w, r, "Conversion failed: "+err.Error())
		return
	}
	removed, err := s.finalizeConversion(img, bm, stage)
	if err != nil {
		_ = os.Remove(stage)
		s.convertFailed(w, r, err.Error())
		return
	}
	status := "1"
	if !removed {
		status = "partial"
	}
	s.convertFinished(w, r, fmt.Sprintf("/books/%d?converted=%s", img.ID, status))
}

func (s *Server) convertAO3HTML(w http.ResponseWriter, r *http.Request, img *models.File) {
	bm, err := gallery.LoadBookMeta(s.db().Read, img.ID)
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	extra, ok := s.ao3HTMLConversionExtra(img, bm)
	if !ok {
		s.convertFailed(w, r, "This HTML book is not an AO3 work.")
		return
	}
	if _, err := os.Stat(img.CanonicalPath); err != nil {
		s.convertFailed(w, r, "The AO3 HTML source file is missing.")
		return
	}
	stage := s.convertStagingPath(img.ID)
	_ = os.Remove(stage)
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	data, err := s.buildAO3HTMLEpub(ctx, img, bm, extra)
	if err != nil {
		s.convertFailed(w, r, "Conversion failed: "+err.Error())
		return
	}
	if err := os.MkdirAll(filepath.Dir(stage), 0o755); err != nil {
		s.convertFailed(w, r, "Could not create the conversion folder: "+err.Error())
		return
	}
	if err := writeFileAtomic(stage, data); err != nil {
		_ = os.Remove(stage)
		s.convertFailed(w, r, "Could not save the converted EPUB: "+err.Error())
		return
	}
	removed, err := s.finalizeAO3HTMLConversion(img, bm, extra, stage)
	if err != nil {
		_ = os.Remove(stage)
		s.convertFailed(w, r, err.Error())
		return
	}
	status := "ao3html"
	if !removed {
		status = "ao3html-partial"
	}
	s.convertFinished(w, r, fmt.Sprintf("/books/%d?converted=%s", img.ID, status))
}

// finalizeConversion replaces the FB2 with the staged EPUB only after the new
// file, sidecar and database row are all in place.
func (s *Server) finalizeConversion(img *models.File, bm *models.BookMetadata, stage string) (removed bool, err error) {
	cx := s.active()
	if cx == nil {
		return false, fmt.Errorf("no active library")
	}
	original := img.CanonicalPath
	target := convertedTargetPath(original)
	if !gallery.NamedInside(cx.GalleryPath, target) {
		return false, fmt.Errorf("the converted file would leave the library folder")
	}
	// Write the sidecar before the EPUB appears so the watcher never imports
	// fbc's generated metadata over the operator's metadata.
	sidecar := book.SidecarPath(target)
	oldSidecar := book.SidecarPath(original)
	cx.ClaimSelfChanges(original, target, sidecar, oldSidecar)
	newImg := *img
	newImg.CanonicalPath = target
	newImg.FileType = "epub"
	s.writeBookSidecar(&newImg, *bm, "epub")
	if _, statErr := os.Stat(sidecar); statErr != nil {
		return false, fmt.Errorf("could not write the metadata sidecar")
	}
	sum, md5sum, size, err := copyConvertedAtomic(stage, target)
	if err != nil {
		_ = os.Remove(sidecar)
		return false, fmt.Errorf("could not save the EPUB: %w", err)
	}
	var other int64
	if err := s.db().Read.QueryRow(`SELECT id FROM files WHERE sha256 = ? AND id <> ?`, sum, img.ID).Scan(&other); err == nil {
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		return false, fmt.Errorf("that EPUB already exists as book #%d", other)
	}
	folder := ""
	if rel, err := filepath.Rel(cx.GalleryPath, filepath.Dir(target)); err == nil && rel != "." {
		folder = filepath.ToSlash(rel)
	}
	info, err := os.Stat(target)
	if err != nil {
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		return false, fmt.Errorf("could not stat the EPUB")
	}
	tx, err := s.db().Write.Begin()
	if err != nil {
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		return false, fmt.Errorf("could not start the database update")
	}
	rollback := func() { _ = tx.Rollback() }
	if _, err = tx.Exec(
		`UPDATE files SET sha256 = ?, md5 = ?, canonical_path = ?, folder_path = ?, file_type = 'epub',
		 file_size = ?, width = NULL, height = NULL, is_missing = 0 WHERE id = ?`,
		sum, md5sum, target, folder, size, img.ID); err != nil {
		rollback()
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		return false, fmt.Errorf("could not update the book row: %w", err)
	}
	if _, err = tx.Exec(`DELETE FROM file_paths WHERE file_id = ?`, img.ID); err != nil {
		rollback()
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		return false, fmt.Errorf("could not update image paths: %w", err)
	}
	if _, err = tx.Exec(
		`INSERT INTO file_paths (file_id, path, is_canonical, mtime_unix, mtime_nsec, created_unix) VALUES (?, ?, 1, ?, ?, ?)`,
		img.ID, target, info.ModTime().Unix(), info.ModTime().Nanosecond(), gallery.FileCreatedUnix(info)); err != nil {
		rollback()
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		return false, fmt.Errorf("could not record the new path: %w", err)
	}
	if sc, statErr := os.Stat(sidecar); statErr == nil {
		_, _ = tx.Exec(`UPDATE files SET meta_mtime = ? WHERE id = ?`,
			float64(sc.ModTime().UnixNano())/1e9, img.ID)
	}
	if err = tx.Commit(); err != nil {
		_ = os.Remove(target)
		_ = os.Remove(sidecar)
		return false, fmt.Errorf("could not commit the conversion: %w", err)
	}
	// The sidecar was only a temporary handoff during the conversion. The
	// metadata is already in SQLite and the file row points at the new bytes.
	defer func() {
		cx.ClaimSelfChanges(original, target, sidecar, oldSidecar)
		_ = os.Remove(sidecar)
		_, _ = s.db().Write.Exec(`UPDATE files SET meta_mtime = 0 WHERE id = ? AND canonical_path = ?`, img.ID, target)
	}()
	if oldSidecar != sidecar {
		_ = os.Remove(oldSidecar)
	}
	_ = gallery.Rebuild(target, s.thumbnailsPath(), img.ID, "epub")
	_, _ = gallery.RecomputeAndStorePhash(context.Background(), s.db(), img.ID, s.thumbnailsPath())
	_ = os.Remove(stage)
	trashErr := s.trashOriginal(img, original)
	if err := s.syncFileWorkTags(img.ID); err != nil {
		logx.Warnf("converted book %d: format tag: %v", img.ID, err)
	}
	if trashErr != nil {
		return false, nil
	}
	return true, nil
}

// trashOriginal keeps a recoverable copy outside the gallery. The original is
// only removed after the copy is known to be complete.
func (s *Server) trashOriginal(img *models.File, original string) error {
	_, err := s.trashFile(img, original, "converted")
	return err
}

func (s *Server) trashFile(img *models.File, original, category string) (string, error) {
	dir := filepath.Join(s.dataPath(), "trash", category, fmt.Sprintf("%d", img.ID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dest := filepath.Join(dir, filepath.Base(original))
	if _, err := os.Stat(dest); err == nil {
		dest = filepath.Join(dir, fmt.Sprintf("%d-%s", time.Now().UnixNano(), filepath.Base(original)))
	}
	if err := os.Rename(original, dest); err == nil {
		return dest, nil
	}
	in, err := os.Open(original)
	if err != nil {
		return "", err
	}
	defer func() { _ = in.Close() }()
	tmp, err := os.CreateTemp(dir, ".trash-*")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := io.Copy(tmp, in); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmpName, dest); err != nil {
		return "", err
	}
	cleanup = false
	srcInfo, err := os.Stat(original)
	if err != nil {
		return "", err
	}
	dstInfo, err := os.Stat(dest)
	if err != nil || srcInfo.Size() != dstInfo.Size() {
		return "", fmt.Errorf("trash copy size mismatch")
	}
	if err := os.Remove(original); err != nil {
		return "", err
	}
	return dest, nil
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

type convertCheck struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Reason string `json:"reason,omitempty"`
}

type convertPreflight struct {
	Total   int            `json:"total"`
	Ready   int            `json:"ready"`
	Skipped []convertCheck `json:"skipped"`
}

func (s *Server) batchConvertPreflight(w http.ResponseWriter, r *http.Request) {
	ids, ok := s.resolveBatchScope(w, r, "convert check", false)
	if !ok {
		return
	}
	cx := s.active()
	if cx == nil {
		http.Error(w, "no active library", http.StatusBadRequest)
		return
	}
	report := convertPreflight{Total: len(ids), Skipped: []convertCheck{}}
	for _, id := range ids {
		img, err := loadImage(r.Context(), s.db(), id)
		if err != nil {
			report.Skipped = append(report.Skipped, convertCheck{ID: id, Reason: "book not found"})
			continue
		}
		check := convertCheck{ID: id, Title: filepath.Base(img.CanonicalPath)}
		if img.FileType != "fb2" {
			check.Reason = "not an FB2 file"
			report.Skipped = append(report.Skipped, check)
			continue
		}
		if _, err := os.Stat(img.CanonicalPath); err != nil {
			check.Reason = "source file missing"
			report.Skipped = append(report.Skipped, check)
			continue
		}
		bm, err := gallery.LoadBookMeta(s.db().Read, id)
		if err != nil {
			check.Reason = "metadata unreadable"
			report.Skipped = append(report.Skipped, check)
			continue
		}
		if bm.Title != "" {
			check.Title = bm.Title
		}
		target := convertedTargetPath(img.CanonicalPath)
		if !gallery.NamedInside(cx.GalleryPath, target) {
			check.Reason = "target would leave the library folder"
			report.Skipped = append(report.Skipped, check)
			continue
		}
		if err := dirWritable(filepath.Dir(target)); err != nil {
			check.Reason = "source folder is not writable"
			report.Skipped = append(report.Skipped, check)
			continue
		}
		report.Ready++
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(report)
}

func dirWritable(dir string) error {
	f, err := os.CreateTemp(dir, ".bookbooru-write-check-*")
	if err != nil {
		return err
	}
	name := f.Name()
	_ = f.Close()
	return os.Remove(name)
}

// batchConvert converts the selected FB2 books in the background.
func (s *Server) batchConvert(w http.ResponseWriter, r *http.Request) {
	ids, ok := s.resolveBatchScope(w, r, "convert", false)
	if !ok {
		return
	}
	var fb2 []int64
	for _, id := range ids {
		var fileType string
		if err := s.db().Read.QueryRow(`SELECT file_type FROM files WHERE id = ?`, id).Scan(&fileType); err == nil && fileType == "fb2" {
			fb2 = append(fb2, id)
		}
	}
	if len(fb2) == 0 {
		flashStatus(w, http.StatusBadRequest, "No FB2 books in the selection.")
		return
	}
	s.startIDsJob(w, models.JobTypeConvert, fb2, s.runBulkConvert)
}

func (s *Server) runBulkConvert(ids []int64) {
	total := len(ids)
	s.jobs.Update(0, total, "converting FB2…")
	converted, failed, partial := 0, 0, 0
	var firstErr error
	var failures []string
	for i, id := range ids {
		if s.jobs.Context().Err() != nil {
			break
		}
		img, err := loadImage(s.jobs.Context(), s.db(), id)
		if err != nil {
			failed++
			failures = append(failures, fmt.Sprintf("#%d: %v", id, err))
			if firstErr == nil {
				firstErr = fmt.Errorf("book %d: %w", id, err)
			}
			s.jobs.Update(i+1, total, "converting FB2…")
			continue
		}
		bm, err := gallery.LoadBookMeta(s.db().Read, id)
		if err == nil {
			stage := s.convertStagingPath(id)
			_ = os.Remove(stage)
			err = fb2convert.Convert(s.jobs.Context(), img.CanonicalPath, stage, filepath.Join(s.dataPath(), "tools"))
			if err == nil {
				removed, ferr := s.finalizeConversion(img, bm, stage)
				err = ferr
				if ferr == nil && !removed {
					partial++
				}
			}
			_ = os.Remove(stage)
		}
		if err != nil {
			failed++
			failures = append(failures, fmt.Sprintf("#%d: %v", id, err))
			if firstErr == nil {
				firstErr = fmt.Errorf("book %d: %w", id, err)
			}
		} else {
			converted++
		}
		s.jobs.Update(i+1, total, "converting FB2…")
	}
	done := fmt.Sprintf("Converted %d of %d FB2 book%s.", converted, total, plural(total))
	if partial > 0 {
		done += fmt.Sprintf(" %d original file%s could not be removed.", partial, plural(partial))
	}
	if failed > 0 {
		done += fmt.Sprintf(" %d failed.", failed)
		if len(failures) > 0 {
			shown := failures
			if len(shown) > 3 {
				shown = shown[:3]
			}
			done += " " + strings.Join(shown, " · ")
			if len(failures) > 3 {
				done += " · …"
			}
		}
	}
	cancelled := s.jobs.Context().Err() != nil
	s.jobs.Finish(firstErr, cancelled, fmt.Sprintf("conversion cancelled (%d/%d converted)", converted, total), done)
}
