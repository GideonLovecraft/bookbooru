package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"bookbooru/internal/book"
	"bookbooru/internal/gallery"
	"bookbooru/internal/library"
	"bookbooru/internal/shared/logx"
)

// downloadLoaderFolders keeps downloaded books in a folder named after the
// loader shown in the download UI.
var downloadLoaderFolders = map[string]string{
	"ranobelib":  "RanobeLIB",
	"ao3":        "AO3",
	"ffn":        "FanFiction.net",
	"wattpad":    "Wattpad",
	"ficbook":    "Ficbook",
	"fanficfare": "FanFicFare",
}

func downloadLoaderFolder(source string) string {
	return downloadLoaderFolders[strings.ToLower(strings.TrimSpace(source))]
}

func downloadDestinationDir(req downloadRequest) string {
	if folder := downloadLoaderFolder(req.Source); folder != "" {
		return filepath.Join(req.GalleryDir, folder)
	}
	return req.GalleryDir
}

func (s *Server) downloadGallery(req downloadRequest) *library.Gallery {
	if s.set == nil {
		return nil
	}
	if req.Gallery != "" {
		if cx := s.get(req.Gallery); cx != nil {
			return cx
		}
	}
	return s.active()
}

// commitDownloadedBook uses a sidecar only as an in-process handoff to the
// gallery ingest code. The returned row is already in SQLite before the JSON
// is removed, so the library ends up with only the book file.
func (s *Server) commitDownloadedBook(req downloadRequest, path string, data []byte, meta book.Metadata) error {
	cx := s.downloadGallery(req)
	if cx == nil {
		// Downloader unit tests run without an open gallery.
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return writeFileAtomic(path, data)
	}
	return commitDownloadedBookInGallery(cx, path, data, meta)
}

func commitDownloadedBookInGallery(cx *library.Gallery, path string, data []byte, meta book.Metadata) error {
	if cx == nil {
		return errors.New("no active library")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create download folder: %w", err)
	}
	sidecarPath := book.SidecarPath(path)
	sidecar, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	sidecar = append(sidecar, '\n')
	if err := writeFileAtomic(sidecarPath, sidecar); err != nil {
		return fmt.Errorf("write temporary sidecar: %w", err)
	}
	cleanupSidecar := func() { _ = os.Remove(sidecarPath) }
	if err := writeFileAtomic(path, data); err != nil {
		cleanupSidecar()
		return err
	}
	img, _, err := gallery.Ingest(cx.Handle, path, "")
	if err != nil {
		cleanupSidecar()
		return fmt.Errorf("ingest downloaded book: %w", err)
	}
	if img == nil {
		cleanupSidecar()
		return errors.New("ingest downloaded book: no file row returned")
	}
	if _, err := cx.DB.Write.Exec(`UPDATE files SET meta_mtime = 0 WHERE id = ?`, img.ID); err != nil {
		return fmt.Errorf("clear temporary sidecar marker: %w", err)
	}
	if err := os.Remove(sidecarPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove temporary sidecar: %w", err)
	}
	cx.InvalidateCaches()
	return nil
}

// cleanupDownloaderSidecars removes legacy download sidecars only after their
// metadata is already in the database. Manually supplied JSON is left alone.
func (s *Server) cleanupDownloaderSidecars() {
	if s.set == nil {
		return
	}
	for _, cx := range s.set.All() {
		if removed := cleanupDownloaderSidecarsInGallery(cx); removed > 0 {
			logx.Infof("removed %d legacy downloader sidecar(s) from %q", removed, cx.Name)
		}
	}
}

func cleanupDownloaderSidecarsInGallery(cx *library.Gallery) int {
	if cx == nil || cx.DB == nil {
		return 0
	}
	rows, err := cx.DB.Read.Query(`SELECT f.id, f.canonical_path, COALESCE(bm.extra, '')
		FROM files f JOIN book_metadata bm ON bm.file_id = f.id
		WHERE f.is_missing = 0 AND f.canonical_path <> ''
		  AND (bm.extra LIKE '%ao3_id%' OR bm.extra LIKE '%ffn_id%'
		    OR bm.extra LIKE '%wattpad_id%' OR bm.extra LIKE '%ficbook_id%'
		    OR bm.extra LIKE '%ranobelib_id%')`)
	if err != nil {
		return 0
	}
	type target struct {
		id       int64
		path     string
		extraRaw string
	}
	var targets []target
	for rows.Next() {
		var t target
		var rawExtra string
		if rows.Scan(&t.id, &t.path, &rawExtra) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(rawExtra), &extra) == nil && downloadSourceLabelMap(extra) != "" {
			t.extraRaw = rawExtra
			targets = append(targets, t)
		}
	}
	_ = rows.Close()
	removed := 0
	for _, t := range targets {
		sidecarPath := book.SidecarPath(t.path)
		raw, readErr := os.ReadFile(sidecarPath)
		if readErr != nil {
			continue
		}
		var side book.Metadata
		if json.Unmarshal(raw, &side) != nil || downloadSourceLabelMap(side.Extra) == "" {
			continue
		}
		if strings.Contains(t.extraRaw, `"ao3_id"`) && !strings.Contains(t.extraRaw, `"ao3_tags"`) {
			var extra map[string]any
			if json.Unmarshal([]byte(t.extraRaw), &extra) == nil {
				if names := ao3SidecarTagNames(side); len(names) > 0 {
					extra["ao3_tags"] = names
					if encoded, err := json.Marshal(extra); err == nil {
						if _, err := cx.DB.Write.Exec(`UPDATE book_metadata SET extra = ? WHERE file_id = ?`, string(encoded), t.id); err != nil {
							logx.Warnf("migrate AO3 tag names for file %d: %v", t.id, err)
							continue
						}
					}
				}
			}
		}
		if err := os.Remove(sidecarPath); err != nil {
			logx.Warnf("remove legacy downloader sidecar %q: %v", sidecarPath, err)
			continue
		}
		if _, err := cx.DB.Write.Exec(`UPDATE files SET meta_mtime = 0 WHERE id = ?`, t.id); err != nil {
			logx.Warnf("clear legacy sidecar marker for file %d: %v", t.id, err)
			continue
		}
		removed++
	}
	removed += cleanupOrphanDownloaderSidecars(cx.GalleryPath)
	if removed > 0 {
		cx.InvalidateCaches()
	}
	return removed
}

func cleanupOrphanDownloaderSidecars(galleryPath string) int {
	removed := 0
	_ = filepath.WalkDir(galleryPath, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".json") {
			return nil
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		var side book.Metadata
		if json.Unmarshal(raw, &side) != nil || downloadSourceLabelMap(side.Extra) == "" {
			return nil
		}
		stem := strings.TrimSuffix(path, filepath.Ext(path))
		for _, ext := range []string{".epub", ".pdf", ".fb2", ".html", ".htm", ".mobi", ".prc", ".azw3"} {
			if _, statErr := os.Stat(stem + ext); statErr == nil {
				return nil
			}
		}
		if err := os.Remove(path); err != nil {
			logx.Warnf("remove orphan downloader sidecar %q: %v", path, err)
			return nil
		}
		removed++
		return nil
	})
	return removed
}
