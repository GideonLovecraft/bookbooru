package gallery

import (
	"regexp"
	"strings"

	"bookbooru/internal/models"
	"bookbooru/internal/shared/logx"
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
	var isGhost int
	if err := h.DB.Read.QueryRow(`SELECT is_ghost FROM files WHERE id = ?`, fileID).Scan(&isGhost); err == nil && isGhost == 1 {
		add("meta", "ghost")
	}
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
	var authorTagID, seriesTagID int64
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
		switch item.category {
		case "author":
			authorTagID = tag.ID
		case "series":
			seriesTagID = tag.ID
		}
	}
	// Same idea as year → year-range: the series tag implies its author tag.
	// A series can have several authors over time, so several implied author
	// edges are allowed; the edge is global tag metadata.
	if seriesTagID != 0 && authorTagID != 0 {
		if _, err := h.TagSvc.AddImplicationFrom(seriesTagID, authorTagID, models.TagSourceMetadata); err != nil {
			logx.Warnf("metadata tags: series %d implies author %d: %v", seriesTagID, authorTagID, err)
		}
	}
	return nil
}

// BackfillMetadataImplications creates the series → author implication for
// every series/author pair already described by book metadata. It only adds
// missing edges, so it is cheap and safe to call on startup.
func BackfillMetadataImplications(h Handle) error {
	type pair struct{ series, author string }
	rows, err := h.DB.Read.Query(`SELECT DISTINCT bm.series, bm.author
		FROM book_metadata bm JOIN files f ON f.id = bm.file_id
		WHERE TRIM(bm.series) != '' AND TRIM(bm.author) != '' AND f.is_missing = 0`)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	var pairs []pair
	for rows.Next() {
		var p pair
		if rows.Scan(&p.series, &p.author) == nil {
			pairs = append(pairs, p)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, p := range pairs {
		seriesTag, err := h.TagSvc.FindMetadataTag("series", p.series)
		if err != nil || seriesTag == nil {
			continue
		}
		authorTag, err := h.TagSvc.FindMetadataTag("author", p.author)
		if err != nil || authorTag == nil {
			continue
		}
		var exists int
		_ = h.DB.Read.QueryRow(`SELECT COUNT(*) FROM tag_implications WHERE parent_tag_id = ? AND implied_tag_id = ?`,
			seriesTag.ID, authorTag.ID).Scan(&exists)
		if exists > 0 {
			continue
		}
		if _, err := h.TagSvc.AddImplicationFrom(seriesTag.ID, authorTag.ID, models.TagSourceMetadata); err != nil {
			logx.Warnf("metadata implication %q → %q: %v", p.series, p.author, err)
		}
	}
	return nil
}

// RefreshDownloadedBookTypeTags regenerates metadata tags after the one-time
// migration that filled types for existing downloaded books. It is called
// once per library open, immediately after startup sync.
func RefreshDownloadedBookTypeTags(h Handle) (int, error) {
	rows, err := h.DB.Read.Query(`SELECT DISTINCT w.primary_file_id
		FROM works w JOIN book_metadata bm ON bm.file_id = w.primary_file_id
		WHERE bm.extra LIKE '%"ao3_id"%' OR bm.extra LIKE '%"ffn_id"%'
		   OR bm.extra LIKE '%"wattpad_id"%' OR bm.extra LIKE '%"ficbook_id"%'
		   OR bm.extra LIKE '%"ranobelib_id"%'`)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for i, id := range ids {
		if err := GenerateBookMetadataTags(h, id); err != nil {
			return i, err
		}
	}
	return len(ids), nil
}
