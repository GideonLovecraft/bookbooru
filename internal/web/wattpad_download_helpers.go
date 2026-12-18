package web

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
)

var wattpadFormats = []string{"epub", "html"}

func wattpadNormalizeFormat(format string) string {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		return "epub"
	}
	return format
}

func wattpadValidFormat(format string) bool {
	for _, f := range wattpadFormats {
		if f == format {
			return true
		}
	}
	return false
}

func wattpadQueueMatches(req downloadRequest, id, format string) bool {
	if req.Source != "wattpad" || req.Slug != id {
		return false
	}
	return wattpadNormalizeFormat(req.Format) == format
}

type wattpadExisting struct {
	Path       string
	Chapters   string
	Format     string
	WorkUID    string
	EditionUID string
}

func wattpadShouldSkip(existing []wattpadExisting, chapters string) bool {
	if len(existing) == 0 {
		return false
	}
	newCount := ao3ChapterCount(chapters)
	if newCount <= 0 {
		return true
	}
	for _, e := range existing {
		if n := ao3ChapterCount(e.Chapters); n > 0 && n >= newCount {
			return true
		}
	}
	return false
}

func (s *Server) findWattpadExisting(id, format string, includeMissing bool) []wattpadExisting {
	cx := s.active()
	if cx == nil {
		return nil
	}
	where := `bm.extra LIKE '%wattpad_id%'`
	if !includeMissing {
		where += ` AND f.is_missing = 0`
	}
	rows, err := cx.DB.Read.Query(`SELECT f.canonical_path, bm.chapters, bm.extra,
		COALESCE(w.uid, ''), COALESCE(e.uid, '')
		FROM book_metadata bm
		JOIN files f ON f.id = bm.file_id
		LEFT JOIN work_files wf ON wf.file_id = f.id
		LEFT JOIN works w ON w.id = wf.work_id
		LEFT JOIN editions e ON e.id = wf.edition_id
		WHERE ` + where + ` ORDER BY f.is_missing, f.id`)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	var out []wattpadExisting
	format = wattpadNormalizeFormat(format)
	for rows.Next() {
		var existing wattpadExisting
		var extraRaw string
		if rows.Scan(&existing.Path, &existing.Chapters, &extraRaw, &existing.WorkUID, &existing.EditionUID) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(extraRaw), &extra) != nil {
			continue
		}
		if extraStringValue(extra, "wattpad_id") != id {
			continue
		}
		existing.Format = wattpadNormalizeFormat(extraStringValue(extra, "wattpad_format"))
		if existing.Format == "epub" && extraStringValue(extra, "wattpad_format") == "" {
			existing.Format = wattpadNormalizeFormat(strings.TrimPrefix(strings.ToLower(filepath.Ext(existing.Path)), "."))
		}
		if existing.Format != format {
			continue
		}
		out = append(out, existing)
	}
	return out
}

func wattpadCheckpointDir(dataPath, storyID string) string {
	id, err := strconv.ParseInt(strings.TrimSpace(storyID), 10, 64)
	if err != nil || id <= 0 {
		return filepath.Join(dataPath, "wattpad", "downloads", "unknown")
	}
	return filepath.Join(dataPath, "wattpad", "downloads", strconv.FormatInt(id, 10))
}
