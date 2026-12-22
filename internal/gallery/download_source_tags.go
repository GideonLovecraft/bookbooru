package gallery

import (
	"bookbooru/internal/book"
	"bookbooru/internal/models"
	"bookbooru/internal/tags"
)

func downloadSourceTagName(source string) string {
	switch source {
	case models.TagSourceAO3, models.TagSourceRanobeLIB, models.TagSourceFFN,
		models.TagSourceWattpad, models.TagSourceFicbook, models.TagSourceFanFicFare:
		return source
	}
	return ""
}

// BackfillMetaBookTags moves the old general format/source tags into meta and
// re-applies loader source tags to existing books. Once migrated, the candidate
// query returns no rows, so later boots do no work.
func BackfillMetaBookTags(h Handle) (int, error) {
	rows, err := h.DB.Read.Query(`SELECT DISTINCT f.id, f.canonical_path, f.file_type
		FROM book_metadata bm
		JOIN files f ON f.id = bm.file_id
		JOIN work_tags it ON it.file_id = f.id
		JOIN tags t ON t.id = it.tag_id
		JOIN tag_categories c ON c.id = t.category_id
		WHERE f.is_missing = 0 AND c.name = 'general'
		  AND t.name IN ('epub','pdf','fb2','html','mobi','azw3','ao3','ffn','wattpad','ficbook','ranobelib')`)
	if err != nil {
		return 0, err
	}
	type item struct {
		fileID   int64
		path     string
		fileType string
	}
	var items []item
	for rows.Next() {
		var it item
		if rows.Scan(&it.fileID, &it.path, &it.fileType) != nil {
			continue
		}
		items = append(items, it)
	}
	_ = rows.Close()
	if len(items) == 0 {
		return 0, nil
	}
	count := 0
	for _, it := range items {
		res, err := book.ReadWithSidecar(it.path, it.fileType)
		if err != nil {
			continue
		}
		filtered := make([]book.Tag, 0, len(res.Meta.Tags))
		for _, tag := range res.Meta.Tags {
			if _, err := tags.ValidateTagName(tag.Name); err != nil {
				continue
			}
			filtered = append(filtered, tag)
		}
		if err := ApplyBookTags(h, it.fileID, filtered, bookTagSource(res.Meta.Extra), it.fileType); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}
