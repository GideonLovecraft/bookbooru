package gallery

import (
	"encoding/json"

	"bookbooru/internal/models"
)

func downloadSourceTagName(source string) string {
	switch source {
	case models.TagSourceAO3, models.TagSourceRanobeLIB, models.TagSourceFFN,
		models.TagSourceWattpad, models.TagSourceFicbook:
		return source
	}
	return ""
}

// BackfillDownloadSourceTags adds the source:<loader> tag to existing
// downloaded books. New ingests get the same tag from ApplyBookTags.
func BackfillDownloadSourceTags(h Handle) (int, error) {
	rows, err := h.DB.Read.Query(`SELECT bm.file_id, bm.extra
		FROM book_metadata bm
		JOIN files f ON f.id = bm.file_id
		WHERE f.is_missing = 0`)
	if err != nil {
		return 0, err
	}
	type item struct {
		fileID int64
		source string
	}
	var items []item
	for rows.Next() {
		var fileID int64
		var raw string
		if rows.Scan(&fileID, &raw) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(raw), &extra) != nil {
			continue
		}
		source := bookTagSource(extra)
		if downloadSourceTagName(source) == "" {
			continue
		}
		items = append(items, item{fileID: fileID, source: source})
	}
	_ = rows.Close()
	if len(items) == 0 {
		return 0, nil
	}
	catID, err := ensureTagCategory(h.DB, h.TagSvc, "source")
	if err != nil {
		return 0, err
	}
	count := 0
	for _, it := range items {
		ids, err := h.TagSvc.GetOrCreateTagsFrom([]string{it.source}, catID, it.source)
		if err != nil {
			return count, err
		}
		if _, err := h.TagSvc.SyncSourceTags(it.fileID, ids, it.source, false); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}
