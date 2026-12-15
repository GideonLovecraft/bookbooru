package gallery

import (
	"regexp"
	"strings"

	"bookbooru/internal/models"
	"bookbooru/internal/tags"
)

var metadataYearRe = regexp.MustCompile(`(?:^|\D)((?:19|20)\d{2})(?:\D|$)`)

type metadataTag struct {
	category string
	value    string
}

// GenerateBookMetadataTags replaces the tags derived from a work's metadata:
// author, series, year, booktype, status and rating. Metadata keeps its own
// display wording; each value is normalized to a tag and resolved through the
// tag alias table, so "Джо Аберкромби" aliased to author:joe_abercrombie lands
// on the canonical author tag. Tags come from the work's primary file, so
// editing a translation's metadata still updates the work-level tags.
func GenerateBookMetadataTags(h Handle, fileID int64) error {
	var primary int64
	if err := h.DB.Read.QueryRow(
		`SELECT w.primary_file_id FROM work_files wf JOIN works w ON w.id = wf.work_id WHERE wf.file_id = ?`, fileID,
	).Scan(&primary); err == nil && primary != 0 && primary != fileID {
		return GenerateBookMetadataTags(h, primary)
	}
	bm, err := LoadBookMeta(h.DB.Read, fileID)
	if err != nil {
		return err
	}
	if _, _, err := h.TagSvc.DropSourceFromWorkTags(fileID, models.TagSourceMetadata, nil); err != nil {
		return err
	}

	var list []metadataTag
	add := func(category, value string) {
		value = strings.TrimSpace(value)
		if value != "" {
			list = append(list, metadataTag{category: category, value: value})
		}
	}
	add("author", bm.Author)
	add("series", bm.Series)
	add("booktype", bm.BookType)
	add("status", bm.Status)
	add("rating", bm.Rating)
	year := strings.TrimSpace(bm.Year)
	if year == "" {
		if m := metadataYearRe.FindStringSubmatch(bm.Published); m != nil {
			year = m[1]
		}
	}
	add("year", year)
	if len(list) == 0 {
		return nil
	}

	seen := map[string]bool{}
	for _, item := range list {
		name := tags.MetadataTagName(item.value)
		if name == "" {
			continue
		}
		key := item.category + "\x00" + name
		if seen[key] {
			continue
		}
		seen[key] = true
		catID, err := ensureTagCategory(h.DB, h.TagSvc, item.category)
		if err != nil {
			return err
		}
		tag, err := h.TagSvc.GetOrCreateTag(name, catID)
		if err != nil || tag == nil {
			// Invalid/unavailable values (for example a non-canonical rating)
			// are skipped, matching the old Generate tags behaviour.
			continue
		}
		if _, err := h.TagSvc.SyncSourceTags(fileID, []int64{tag.ID}, models.TagSourceMetadata, false); err != nil {
			return err
		}
	}
	return nil
}
