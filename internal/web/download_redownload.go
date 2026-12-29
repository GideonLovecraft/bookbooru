package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"bookbooru/internal/ao3"
	"bookbooru/internal/book"
	"bookbooru/internal/ffn"
	"bookbooru/internal/gallery"
	"bookbooru/internal/library"
)

type ranobeExisting struct {
	Path       string
	Title      string
	WorkUID    string
	EditionUID string
	BranchID   int64
}

func extraStringValue(extra map[string]any, key string) string {
	switch value := extra[key].(type) {
	case string:
		return strings.TrimSpace(value)
	case float64:
		return strconv.FormatInt(int64(value), 10)
	}
	return ""
}

func extraInt64Value(extra map[string]any, key string) int64 {
	switch value := extra[key].(type) {
	case float64:
		return int64(value)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		return n
	}
	return 0
}

// findRanobeExisting returns the downloaded volume even after the watcher has
// marked its file missing. A non-missing copy wins when both exist.
func (s *Server) findRanobeExisting(id int64, volume string) (ranobeExisting, bool) {
	if s.set == nil {
		return ranobeExisting{}, false
	}
	cx := s.active()
	if cx == nil {
		return ranobeExisting{}, false
	}
	rows, err := cx.DB.Read.Query(`SELECT f.canonical_path, COALESCE(bm.title, ''), bm.extra,
		COALESCE(w.uid, ''), COALESCE(e.uid, '')
		FROM book_metadata bm
		JOIN files f ON f.id = bm.file_id
		LEFT JOIN work_files wf ON wf.file_id = f.id
		LEFT JOIN works w ON w.id = wf.work_id
		LEFT JOIN editions e ON e.id = wf.edition_id
		WHERE bm.extra LIKE '%ranobelib_id%'
		ORDER BY f.is_missing, f.id`)
	if err != nil {
		return ranobeExisting{}, false
	}
	defer func() { _ = rows.Close() }()
	volume = strings.TrimSpace(volume)
	for rows.Next() {
		var path, title, raw, workUID, editionUID string
		if rows.Scan(&path, &title, &raw, &workUID, &editionUID) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(raw), &extra) != nil {
			continue
		}
		if extraInt64Value(extra, "ranobelib_id") != id || extraStringValue(extra, "ranobelib_volume") != volume {
			continue
		}
		return ranobeExisting{
			Path: path, Title: title, WorkUID: workUID, EditionUID: editionUID,
			BranchID: extraInt64Value(extra, "ranobelib_branch_id"),
		}, true
	}
	return ranobeExisting{}, false
}

func downloadSourceLabel(raw string) string {
	var extra map[string]any
	if json.Unmarshal([]byte(raw), &extra) != nil {
		return ""
	}
	return downloadSourceLabelMap(extra)
}

func downloadSourceLabelMap(extra map[string]any) string {
	if _, ok := extra["ao3_id"]; ok {
		return "AO3"
	}
	if _, ok := extra["ranobelib_id"]; ok {
		return "RanobeLIB"
	}
	if _, ok := extra["ffn_id"]; ok {
		return "FFN"
	}
	if _, ok := extra["wattpad_id"]; ok {
		return "Wattpad"
	}
	if _, ok := extra["ficbook_id"]; ok {
		return "Ficbook"
	}
	if _, ok := extra["fanficfare_id"]; ok {
		return "FanFicFare"
	}
	return ""
}

func (s *Server) startAO3Redownload(cx *library.Gallery, id int64, format, title, sourceURL, batchID, batchURL string) (bool, error) {
	if id <= 0 {
		return false, errors.New("invalid AO3 work")
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" || format == "auto" {
		if existing := s.findAO3ExistingMode(id, "auto", true); len(existing) > 0 && existing[0].Format != "" {
			format = existing[0].Format
		} else if format == "" {
			format = "auto"
		}
	}
	if strings.TrimSpace(sourceURL) == "" {
		sourceURL = strings.TrimRight(ao3.BaseURL, "/") + "/works/" + strconv.FormatInt(id, 10)
	}
	return s.queueDownloadRequest(downloadRequest{
		Source: "ao3", AO3ID: id, AO3URL: sourceURL, Title: title, Format: format,
		BatchID: batchID, BatchURL: batchURL,
		Force: true, Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
	})
}

func (s *Server) startRanobeRedownload(cx *library.Gallery, id int64, slug, lang, title, volume string, branchID int64, batchID, batchURL string) (bool, error) {
	if id <= 0 || strings.TrimSpace(slug) == "" {
		return false, errors.New("invalid RanobeLIB work")
	}
	volume = strings.TrimSpace(volume)
	if volume == "" {
		volume = "1"
	}
	return s.queueDownloadRequest(downloadRequest{
		Source: "ranobelib", Slug: slug, Lang: lang, Title: title, Volume: volume, BranchID: branchID,
		BatchID: batchID, BatchURL: batchURL,
		Force: true, Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
	})
}

func (s *Server) startFFNRedownload(cx *library.Gallery, id int64, format, title, sourceURL, batchID, batchURL string) (bool, error) {
	if id <= 0 {
		return false, errors.New("invalid FFN story")
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if !ffnValidFormat(format) {
		if format == "" {
			format = "epub"
		} else {
			return false, errors.New("unsupported FFN format")
		}
	}
	if strings.TrimSpace(sourceURL) == "" {
		sourceURL = strings.TrimRight(ffn.BaseURL, "/") + "/s/" + strconv.FormatInt(id, 10) + "/1/"
	}
	return s.queueDownloadRequest(downloadRequest{
		Source: "ffn", FFNID: id, FFNURL: sourceURL, Title: title, Format: format,
		BatchID: batchID, BatchURL: batchURL,
		Force: true, Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
	})
}

func (s *Server) startWattpadRedownload(cx *library.Gallery, id, format, title, batchID, batchURL string) (bool, error) {
	if strings.TrimSpace(id) == "" {
		return false, errors.New("invalid Wattpad story")
	}
	format = wattpadNormalizeFormat(format)
	if !wattpadValidFormat(format) {
		return false, errors.New("unsupported Wattpad format")
	}
	return s.queueDownloadRequest(downloadRequest{
		Source: "wattpad", Slug: id, Title: title, Format: format,
		BatchID: batchID, BatchURL: batchURL,
		Force: true, Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
	})
}

func (s *Server) startFicbookRedownload(cx *library.Gallery, id, title, batchID, batchURL string) (bool, error) {
	if strings.TrimSpace(id) == "" {
		return false, errors.New("invalid Ficbook work")
	}
	return s.queueDownloadRequest(downloadRequest{
		Source: "ficbook", Slug: id, Title: title, Format: "epub",
		BatchID: batchID, BatchURL: batchURL,
		Force: true, Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
	})
}

func (s *Server) bookRedownload(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid book"})
		return
	}
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	img, err := loadImage(r.Context(), cx.DB, id)
	if err != nil {
		writeDownloadJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "book not found"})
		return
	}
	bm, err := gallery.LoadBookMeta(cx.DB.Read, id)
	if err != nil {
		writeDownloadJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "book metadata not found"})
		return
	}
	raw := strings.TrimSpace(bm.Extra)
	if raw == "" {
		if side, ok := book.ReadSidecar(img.CanonicalPath); ok {
			if encoded, err := json.Marshal(side.Extra); err == nil && len(side.Extra) > 0 {
				raw = string(encoded)
			}
		}
	}
	var extra map[string]any
	if raw == "" || json.Unmarshal([]byte(raw), &extra) != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "this book has no recorded download source"})
		return
	}
	if id := extraInt64Value(extra, "ao3_id"); id > 0 {
		format := extraStringValue(extra, "ao3_format")
		if format == "" {
			format = img.FileType
		}
		batchID, batchURL := downloadBatchFromExtra(extra, "ao3")
		queued, err := s.startAO3Redownload(cx, id, format, bm.Title, extraStringValue(extra, "ao3_url"), batchID, batchURL)
		if err != nil {
			writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued})
		return
	}
	if id := extraInt64Value(extra, "ranobelib_id"); id > 0 {
		batchID, batchURL := downloadBatchFromExtra(extra, "ranobelib")
		queued, err := s.startRanobeRedownload(cx, id,
			extraStringValue(extra, "ranobelib_slug"), bm.Language, bm.Title,
			extraStringValue(extra, "ranobelib_volume"), extraInt64Value(extra, "ranobelib_branch_id"), batchID, batchURL)
		if err != nil {
			writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued})
		return
	}
	if id := extraInt64Value(extra, "ffn_id"); id > 0 {
		format := extraStringValue(extra, "ffn_format")
		if format == "" {
			format = img.FileType
		}
		if !ffnValidFormat(format) {
			format = "epub"
		}
		batchID, batchURL := downloadBatchFromExtra(extra, "ffn")
		queued, err := s.startFFNRedownload(cx, id, format, bm.Title, extraStringValue(extra, "ffn_url"), batchID, batchURL)
		if err != nil {
			writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued})
		return
	}
	if id := extraStringValue(extra, "wattpad_id"); id != "" {
		format := extraStringValue(extra, "wattpad_format")
		if format == "" {
			format = img.FileType
		}
		if !wattpadValidFormat(wattpadNormalizeFormat(format)) {
			format = "epub"
		}
		batchID, batchURL := downloadBatchFromExtra(extra, "wattpad")
		queued, err := s.startWattpadRedownload(cx, id, format, bm.Title, batchID, batchURL)
		if err != nil {
			writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued})
		return
	}
	if id := extraStringValue(extra, "ficbook_id"); id != "" {
		batchID, batchURL := downloadBatchFromExtra(extra, "ficbook")
		queued, err := s.startFicbookRedownload(cx, id, bm.Title, batchID, batchURL)
		if err != nil {
			writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued})
		return
	}
	if extraStringValue(extra, "fanficfare_id") != "" {
		format := extraStringValue(extra, "fanficfare_format")
		if !fanficFareValidFormat(format) {
			format = img.FileType
		}
		batchID, batchURL := downloadBatchFromExtra(extra, "fanficfare")
		queued, err := s.startFanficFareRedownload(cx, extraStringValue(extra, "fanficfare_url"), format, bm.Title, id, extraStringValue(extra, "fanficfare_cookies"), batchID, batchURL)
		if err != nil {
			writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued})
		return
	}
	writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "this book has no recorded download source"})
}
