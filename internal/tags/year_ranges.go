package tags

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"bookbooru/internal/db"
	"bookbooru/internal/models"
)

const (
	yearRangeOrigin        = "year-range"
	defaultYearRangeOrigin = "year-range-default"
	defaultYearTagOrigin   = "year-default"
)

// Year ranges narrow as they approach the present: five-year buckets from
// 2000, ten-year buckets through the 20th century, fifty-year buckets for the
// 19th century and earlier. 1996 -> 1990-1999, 1896 -> 1850-1899.
func yearRangeBounds(year int) (int, int) {
	width := 100
	switch {
	case year >= 2000:
		width = 5
	case year >= 1900:
		width = 10
	case year >= 1800:
		width = 50
	}
	start := year / width * width
	return start, start + width - 1
}

func yearRangeName(year int) string {
	start, end := yearRangeBounds(year)
	return fmt.Sprintf("%d-%d", start, end)
}

// defaultYearRanges is the full set of buckets the Tags page should offer,
// including periods the library does not hold yet.
func defaultYearRanges() []string {
	var out []string
	// No future buckets: default ranges stop at the current five-year bucket.
	lastModern := time.Now().Year() / 5 * 5
	for year := 2000; year <= lastModern; year += 5 {
		out = append(out, yearRangeName(year))
	}
	for year := 1900; year < 2000; year += 10 {
		out = append(out, yearRangeName(year))
	}
	for year := 1800; year < 1900; year += 50 {
		out = append(out, yearRangeName(year))
	}
	return out
}

// ensureDefaultYearTagsTx makes the 20th-century years and 2000-2029 real tags
// up front, each already connected to its range.
func (s *Service) ensureDefaultYearTagsTx(tx *sql.Tx) error {
	if s.yearCatID == 0 {
		return nil
	}
	for year := 1900; year <= 2029; year++ {
		name := strconv.Itoa(year)
		if _, err := tx.Exec(
			`INSERT OR IGNORE INTO tags (name, category_id, origin) VALUES (?, ?, ?)`,
			name, s.yearCatID, defaultYearTagOrigin,
		); err != nil {
			return fmt.Errorf("creating default year %q: %w", name, err)
		}
		var id int64
		if err := tx.QueryRow(
			`SELECT id FROM tags WHERE name = ? AND category_id = ?`, name, s.yearCatID,
		).Scan(&id); err != nil {
			return fmt.Errorf("reading default year %q: %w", name, err)
		}
		tag := models.Tag{ID: id, Name: name, CategoryID: s.yearCatID}
		if _, err := s.ensureYearRangeTx(tx, &tag); err != nil {
			return err
		}
	}
	return nil
}

func ensureDefaultYearRangesTx(tx *sql.Tx, yearCatID int64) error {
	for _, name := range defaultYearRanges() {
		if _, err := tx.Exec(
			`INSERT OR IGNORE INTO tags (name, category_id, origin) VALUES (?, ?, ?)`,
			name, yearCatID, defaultYearRangeOrigin,
		); err != nil {
			return fmt.Errorf("creating default year range %q: %w", name, err)
		}
	}
	return nil
}

func parseYearTag(name string) (int, bool) {
	if len(name) != 4 {
		return 0, false
	}
	year, err := strconv.Atoi(name)
	if err != nil || year < 1000 || year > 2999 {
		return 0, false
	}
	return year, true
}

// ensureYearRangeTx gives a year tag its implied range tag. It runs in the same
// transaction that creates the year tag, before the tag is applied to an image,
// so the implication fan-out sees the edge immediately.
func (s *Service) ensureYearRangeTx(tx *sql.Tx, tag *models.Tag) (int64, error) {
	if s.yearCatID == 0 || tag == nil || tag.CategoryID != s.yearCatID || tag.IsAlias {
		return 0, nil
	}
	year, ok := parseYearTag(tag.Name)
	if !ok {
		return 0, nil
	}
	rangeName := yearRangeName(year)
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO tags (name, category_id, origin) VALUES (?, ?, ?)`,
		rangeName, s.yearCatID, yearRangeOrigin,
	); err != nil {
		return 0, fmt.Errorf("creating year range %q: %w", rangeName, err)
	}
	var rangeID int64
	if err := tx.QueryRow(
		`SELECT id FROM tags WHERE name = ? AND category_id = ?`,
		rangeName, s.yearCatID,
	).Scan(&rangeID); err != nil {
		return 0, fmt.Errorf("reading year range %q: %w", rangeName, err)
	}
	if rangeID == tag.ID {
		return 0, nil
	}
	if _, err := tx.Exec(
		`DELETE FROM tag_implications
		 WHERE parent_tag_id = ? AND origin = ? AND implied_tag_id != ?`,
		tag.ID, yearRangeOrigin, rangeID,
	); err != nil {
		return 0, fmt.Errorf("replacing old year range for %s: %w", tag.Name, err)
	}
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO tag_implications (parent_tag_id, implied_tag_id, origin)
		 VALUES (?, ?, ?)`, tag.ID, rangeID, yearRangeOrigin,
	); err != nil {
		return 0, fmt.Errorf("linking %s to %s: %w", tag.Name, rangeName, err)
	}
	return rangeID, nil
}

// pruneYearRangesTx drops implied rows and range tags left behind by an older
// bucket width, after the edges have been rewritten.
func pruneYearRangesTx(tx *sql.Tx) error {
	if _, err := tx.Exec(
		`DELETE FROM image_tags
		 WHERE is_implied = 1
		   AND tag_id IN (SELECT id FROM tags WHERE origin = ?)
		   AND NOT EXISTS (
		     SELECT 1 FROM tag_implications ti
		     JOIN image_tags p ON p.image_id = image_tags.image_id AND p.tag_id = ti.parent_tag_id
		     WHERE ti.implied_tag_id = image_tags.tag_id)`,
		yearRangeOrigin,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`UPDATE tags SET usage_count = (
		   SELECT COUNT(*) FROM image_tags it JOIN images i ON i.id = it.image_id
		   WHERE it.tag_id = tags.id AND i.is_missing = 0)
		 WHERE origin IN (?, ?)`, yearRangeOrigin, defaultYearRangeOrigin,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`DELETE FROM tags
		 WHERE origin = ? AND usage_count = 0
		   AND NOT EXISTS (SELECT 1 FROM image_tags WHERE tag_id = tags.id)
		   AND NOT EXISTS (SELECT 1 FROM tag_implications WHERE implied_tag_id = tags.id)`, yearRangeOrigin,
	); err != nil {
		return err
	}
	// Drop defaults that are no longer offered, such as future buckets left by
	// an older version of this list.
	names := defaultYearRanges()
	placeholders, args := db.InPlaceholders(names)
	args = append([]any{defaultYearRangeOrigin}, args...)
	_, err := tx.Exec(
		`DELETE FROM tags
		 WHERE origin = ? AND name NOT IN (`+placeholders+`) AND usage_count = 0
		   AND NOT EXISTS (SELECT 1 FROM image_tags WHERE tag_id = tags.id)
		   AND NOT EXISTS (SELECT 1 FROM tag_implications WHERE implied_tag_id = tags.id)`,
		args...,
	)
	return err
}

// backfillYearRanges repairs libraries tagged before ranges existed: it creates
// the range and implication for every year tag and applies the range to images
// that already carry that year.
func (s *Service) backfillYearRanges() error {
	if s.yearCatID == 0 {
		return nil
	}
	if err := s.inWriteTx(func(tx *sql.Tx) error {
		if err := ensureDefaultYearRangesTx(tx, s.yearCatID); err != nil {
			return err
		}
		return s.ensureDefaultYearTagsTx(tx)
	}); err != nil {
		return err
	}
	rows, err := s.db.Read.Query(
		`SELECT id, name, category_id, is_alias FROM tags
		 WHERE category_id = ? AND is_alias = 0 AND name GLOB '[0-9][0-9][0-9][0-9]'`,
		s.yearCatID,
	)
	if err != nil {
		return err
	}
	var years []models.Tag
	for rows.Next() {
		var tag models.Tag
		if err := rows.Scan(&tag.ID, &tag.Name, &tag.CategoryID, &tag.IsAlias); err != nil {
			rows.Close()
			return err
		}
		years = append(years, tag)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	for _, yearTag := range years {
		tag := yearTag
		if err := s.inWriteTx(func(tx *sql.Tx) error {
			rangeID, err := s.ensureYearRangeTx(tx, &tag)
			if err != nil || rangeID == 0 {
				return err
			}
			var missing int
			if err := tx.QueryRow(
				`SELECT COUNT(*) FROM image_tags yt
				 WHERE yt.tag_id = ?
				   AND NOT EXISTS (SELECT 1 FROM image_tags rt
				                   WHERE rt.image_id = yt.image_id AND rt.tag_id = ?)`,
				tag.ID, rangeID,
			).Scan(&missing); err != nil {
				return err
			}
			if missing == 0 {
				return nil
			}
			if _, err := tx.Exec(
				`INSERT OR IGNORE INTO image_tags (image_id, tag_id, is_auto, is_implied)
				 SELECT yt.image_id, ?, 0, 1 FROM image_tags yt
				 WHERE yt.tag_id = ?
				   AND NOT EXISTS (SELECT 1 FROM image_tags rt
				                   WHERE rt.image_id = yt.image_id AND rt.tag_id = ?)`,
				rangeID, tag.ID, rangeID,
			); err != nil {
				return err
			}
			_, err = tx.Exec(`UPDATE tags SET usage_count = usage_count + ? WHERE id = ?`, missing, rangeID)
			return err
		}); err != nil {
			return fmt.Errorf("backfilling year range for %s: %w", tag.Name, err)
		}
	}
	return s.inWriteTx(pruneYearRangesTx)
}
