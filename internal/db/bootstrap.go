package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "embed"

	"bookbooru/internal/shared/logx"
)

// Bootstrap runs every step on every boot, so each must be idempotent.
// Indexes and triggers on migrated columns, and tables with a backfill,
// go here: schema.sql runs before the ALTERs and the freshness probes.
func Bootstrap(db *DB) error {
	b := &bootstrapper{db: db}
	db.BookTypesBackfilled = false
	// Each one-shot is pinned to the marker that introduced it, or the one
	// it was gated under, so a library past it skips the step.
	marker := b.queryInt("read user_version", `PRAGMA user_version`)
	legacyImages := b.queryInt("probe images table", `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'images'`) > 0
	existing := legacyImages || b.queryInt("probe files table", `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'files'`) > 0
	if existing && marker < MinUpgradeUserVersion && b.err == nil {
		return fmt.Errorf("%w: its schema marker is %d and this release opens %d or later; open it once with bookbooru %s, which upgrades it, then with this release",
			ErrLibraryTooOld, marker, MinUpgradeUserVersion, UpgradeVia)
	}
	// Rename the old image-centric tables and columns before schema.sql runs,
	// so CREATE TABLE IF NOT EXISTS finds the renamed tables instead of
	// creating empty files/file_paths tables beside the old ones.
	if legacyImages && b.err == nil {
		if err := migrateFileVocabulary(db); err != nil {
			return fmt.Errorf("migrate file vocabulary: %w", err)
		}
	}
	if b.err == nil {
		if err := migrateTableVocabulary(db); err != nil {
			return fmt.Errorf("migrate table vocabulary: %w", err)
		}
	}
	if existing {
		b.exec("bootstrapping schema", schemaSQL)
	} else {
		// A fresh library left at marker 0 by a later failure would be refused as too old.
		b.execTx("bootstrapping schema", schemaSQL+fmt.Sprintf(";\nPRAGMA user_version = %d", MinUpgradeUserVersion))
		db.Created = b.err == nil
	}
	if marker < 20 {
		b.dropRelationStack()
	}
	b.exec("create idx_files_inbox_visible", `CREATE INDEX IF NOT EXISTS idx_files_inbox_visible ON files(is_inbox) WHERE is_missing = 0`)
	if marker < 15 {
		// files.source is the primary origin's mirror, read by id only:
		// the source: filter runs on file_sources.
		b.exec("drop idx_files_source", `DROP INDEX IF EXISTS idx_files_source`)
		b.exec("drop idx_files_source_visible", `DROP INDEX IF EXISTS idx_files_source_visible`)
		b.exec("drop idx_files_source_nocase_visible", `DROP INDEX IF EXISTS idx_files_source_nocase_visible`)
	}
	if marker < 16 {
		b.exec("null infinite sd cfg_scale", `UPDATE sd_metadata SET cfg_scale = NULL WHERE cfg_scale IN (9e999, -9e999)`)
		b.exec("null infinite comfyui cfg_scale", `UPDATE comfyui_metadata SET cfg_scale = NULL WHERE cfg_scale IN (9e999, -9e999)`)
		b.exec("null infinite community_rating", `UPDATE manga_metadata SET community_rating = NULL WHERE community_rating IN (9e999, -9e999)`)
	}
	if existing && marker < 17 {
		db.UnturnedThumbs = true
	}
	if marker < 18 {
		// The UNIQUE column's own index already serves every sha256 lookup.
		b.exec("drop idx_files_sha256", `DROP INDEX IF EXISTS idx_files_sha256`)
	}
	b.ensureColumn("file_sources", "commentary_translated", `ALTER TABLE file_sources ADD COLUMN commentary_translated TEXT NOT NULL DEFAULT ''`)
	b.exec("create idx_file_sources_parent_url", `CREATE INDEX IF NOT EXISTS idx_file_sources_parent_url ON file_sources(parent_url) WHERE parent_url != ''`)
	// Must match upgrade.CandidateWhere, or the planner stops using it.
	b.exec("create idx_file_sources_upgradable", `CREATE INDEX IF NOT EXISTS idx_file_sources_upgradable ON file_sources(file_id)
		WHERE url <> '' AND upgrade_kept = 0 AND (md5_match = 'differ' OR (similarity > 0 AND md5_match = ''))`)
	b.ensureColumn("files", "page_count", `ALTER TABLE files ADD COLUMN page_count INTEGER`)
	b.ensureColumn("files", "is_ghost", `ALTER TABLE files ADD COLUMN is_ghost INTEGER NOT NULL DEFAULT 0`)
	// A ghost has no path to stat; the missing sweep must never claim it.
	b.exec("ghosts are never missing", `UPDATE files SET is_missing = 0 WHERE is_ghost = 1`)
	b.ensureColumn("files", "last_read_page", `ALTER TABLE files ADD COLUMN last_read_page INTEGER`)
	b.ensureColumn("files", "read_state", `ALTER TABLE files ADD COLUMN read_state TEXT NOT NULL DEFAULT 'unread'`)
	b.ensureColumn("files", "meta_mtime", `ALTER TABLE files ADD COLUMN meta_mtime REAL NOT NULL DEFAULT 0`)
	b.ensureColumn("saved_searches", "pinned", `ALTER TABLE saved_searches ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0`)
	b.ensureColumn("book_metadata", "book_type", `ALTER TABLE book_metadata ADD COLUMN book_type TEXT NOT NULL DEFAULT ''`)
	b.ensureColumn("book_metadata", "year", `ALTER TABLE book_metadata ADD COLUMN year TEXT NOT NULL DEFAULT ''`)
	b.ensureColumn("book_metadata", "characters", `ALTER TABLE book_metadata ADD COLUMN characters INTEGER NOT NULL DEFAULT 0`)
	b.exec("create book history table", `CREATE TABLE IF NOT EXISTS book_history (
		file_id  INTEGER PRIMARY KEY REFERENCES files(id) ON DELETE CASCADE,
		opened_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now'))
	)`)
	b.exec("backfill book history", `INSERT OR IGNORE INTO book_history (file_id, opened_at)
		SELECT file_id, updated_at FROM book_progress WHERE updated_at != ''`)
	b.exec("create pdf ocr table", `CREATE TABLE IF NOT EXISTS pdf_ocr_pages (
		file_id   INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
		page       INTEGER NOT NULL,
		lang       TEXT NOT NULL DEFAULT '',
		text       TEXT NOT NULL DEFAULT '',
		boxes      TEXT NOT NULL DEFAULT '[]',
		blocks     TEXT NOT NULL DEFAULT '[]',
		updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now')),
		PRIMARY KEY (file_id, page)
	)`)
	b.ensureColumn("pdf_ocr_pages", "boxes", `ALTER TABLE pdf_ocr_pages ADD COLUMN boxes TEXT NOT NULL DEFAULT '[]'`)
	b.ensureColumn("pdf_ocr_pages", "blocks", `ALTER TABLE pdf_ocr_pages ADD COLUMN blocks TEXT NOT NULL DEFAULT '[]'`)
	b.exec("backfill book years", `UPDATE book_metadata SET year = substr(published, 1, 4)
		WHERE year = '' AND length(published) >= 4 AND substr(published, 1, 4) GLOB '[12][0-9][0-9][0-9]'`)
	if marker < 24 {
		b.exec("default downloaded book types", `UPDATE book_metadata SET book_type = CASE
			WHEN extra LIKE '%"ranobelib_id"%' THEN 'light_novel'
			ELSE 'fanfiction' END
			WHERE book_type = '' AND (
				extra LIKE '%"ao3_id"%' OR extra LIKE '%"ffn_id"%' OR
				extra LIKE '%"wattpad_id"%' OR extra LIKE '%"ficbook_id"%' OR
				extra LIKE '%"ranobelib_id"%'
			)`)
		db.BookTypesBackfilled = b.err == nil
	}
	// monbooru used to fabricate an AO3 source URL from the book id when no
	// source was known. Keep real AO3 sources with a different work id.
	b.exec("clear fabricated ao3 sources", `UPDATE book_metadata SET source = ''
		WHERE source = 'https://archiveofourown.org/works/' || file_id`)
	// Book libraries use author/series, not the image categories artist,
	// copyright and person.
	b.exec("clean generated author prefixes", `UPDATE OR IGNORE tags
		SET name = substr(name, length('author:') + 1)
		WHERE name LIKE 'author:%'
		  AND category_id IN (SELECT id FROM tag_categories WHERE name IN ('person','artist'))`)
	b.exec("clean generated year tags", `UPDATE OR IGNORE tags
		SET name = substr(name, length('year:') + 1)
		WHERE name LIKE 'year:%'
		  AND category_id = (SELECT id FROM tag_categories WHERE name = 'year')`)
	b.exec("move generated author tags to author", `UPDATE OR IGNORE tags
		SET name = CASE WHEN name LIKE 'author:%' THEN substr(name, length('author:') + 1) ELSE name END,
		    category_id = (SELECT id FROM tag_categories WHERE name = 'author')
		WHERE (name LIKE 'author:%' OR category_id IN (SELECT id FROM tag_categories WHERE name IN ('person','artist')))
		  AND category_id != (SELECT id FROM tag_categories WHERE name = 'author')`)
	b.exec("move generated series tags to series", `UPDATE OR IGNORE tags
		SET name = substr(name, length('series:') + 1),
		    category_id = (SELECT id FROM tag_categories WHERE name = 'series')
		WHERE name LIKE 'series:%'
		  AND category_id != (SELECT id FROM tag_categories WHERE name = 'series')`)
	b.exec("move copyright tags to series", `UPDATE OR IGNORE tags
		SET category_id = (SELECT id FROM tag_categories WHERE name = 'series')
		WHERE category_id = (SELECT id FROM tag_categories WHERE name = 'copyright')`)
	b.exec("move language tags", `UPDATE OR IGNORE tags
		SET name = CASE
		      WHEN substr(name,1,9) = 'language:' THEN substr(name,10)
		      WHEN substr(name,1,9) = 'language_' THEN substr(name,10)
		      ELSE name END,
		    category_id = (SELECT id FROM tag_categories WHERE name = 'language')
		WHERE (substr(name,1,9) IN ('language:','language_'))
		  AND category_id != (SELECT id FROM tag_categories WHERE name = 'language')`)
	b.exec("move booktype tags", `UPDATE OR IGNORE tags
		SET name = substr(name,10),
		    category_id = (SELECT id FROM tag_categories WHERE name = 'booktype')
		WHERE substr(name,1,9) = 'booktype_'
		  AND category_id != (SELECT id FROM tag_categories WHERE name = 'booktype')`)
	b.exec("move status tags", `UPDATE OR IGNORE tags
		SET name = substr(name,8),
		    category_id = (SELECT id FROM tag_categories WHERE name = 'status')
		WHERE substr(name,1,7) = 'status_'
		  AND category_id != (SELECT id FROM tag_categories WHERE name = 'status')`)
	b.exec("drop image-only tag categories", `DELETE FROM tag_categories
		WHERE name IN ('person','artist','copyright','medium','species')
		  AND NOT EXISTS (SELECT 1 FROM tags WHERE category_id = tag_categories.id)`)
	// An alias belongs to its canonical's category. Older alias forms could
	// leave one in general; move it unless the target category already holds
	// the same name.
	b.exec("align alias categories", `UPDATE OR IGNORE tags
		SET category_id = (SELECT c.category_id FROM tags c WHERE c.id = tags.canonical_tag_id)
		WHERE is_alias = 1 AND canonical_tag_id IS NOT NULL
		  AND category_id != (SELECT c.category_id FROM tags c WHERE c.id = tags.canonical_tag_id)`)
	b.exec("create idx_files_duration_visible", `CREATE INDEX IF NOT EXISTS idx_files_duration_visible ON files(duration_seconds) WHERE is_missing = 0 AND duration_seconds IS NOT NULL`)
	// Not UNIQUE: a crafted md5 collision would abort an ingest.
	b.exec("create idx_files_md5", `CREATE INDEX IF NOT EXISTS idx_files_md5 ON files(md5) WHERE md5 != ''`)
	// Triggers, not the write sites: many paths write either digest.
	// Neither side rules while a digest is empty, so a fetch's verdict
	// stands. Only the claim is lowercased: files.md5 already is.
	b.exec("create trg_file_sources_verdict_ai", `CREATE TRIGGER IF NOT EXISTS trg_file_sources_verdict_ai
		AFTER INSERT ON file_sources
		WHEN NEW.md5 != '' AND (SELECT md5 FROM files WHERE id = NEW.file_id) != ''
		BEGIN
			UPDATE file_sources SET md5_match = CASE
				WHEN lower(NEW.md5) = (SELECT md5 FROM files WHERE id = NEW.file_id) THEN 'match' ELSE 'differ' END
			 WHERE file_id = NEW.file_id AND site = NEW.site AND post_id = NEW.post_id;
		END`)
	// A new claim lapses the keep ruling even when no verdict can be written.
	b.exec("create trg_file_sources_verdict_au", `CREATE TRIGGER IF NOT EXISTS trg_file_sources_verdict_au
		AFTER UPDATE OF md5 ON file_sources
		WHEN NEW.md5 != ''
		BEGIN
			UPDATE file_sources SET upgrade_kept = 0
			 WHERE file_id = NEW.file_id AND site = NEW.site AND post_id = NEW.post_id
			   AND lower(NEW.md5) != lower(OLD.md5);
			UPDATE file_sources SET md5_match = CASE
				WHEN lower(NEW.md5) = (SELECT md5 FROM files WHERE id = NEW.file_id) THEN 'match' ELSE 'differ' END
			 WHERE file_id = NEW.file_id AND site = NEW.site AND post_id = NEW.post_id
			   AND (SELECT md5 FROM files WHERE id = NEW.file_id) != '';
		END`)
	// Only a moved digest re-derives: the lazy fill rewrites the same
	// value on every hit, and must not undo a refused refetch's verdict.
	b.exec("create trg_files_verdict_au", `CREATE TRIGGER IF NOT EXISTS trg_files_verdict_au
		AFTER UPDATE OF md5 ON files
		WHEN NEW.md5 != '' AND NEW.md5 IS NOT OLD.md5
		BEGIN
			UPDATE file_sources SET md5_match = CASE
				WHEN lower(md5) = NEW.md5 THEN 'match' ELSE 'differ' END
			 WHERE file_id = NEW.id AND md5 != '';
		END`)
	// One row per http(s) URL an image's sources carry, so sourceurl:
	// seeks a prefix instead of scanning the newline-joined originals.
	b.backfillIfFreshTable("file_source_urls",
		`CREATE TABLE IF NOT EXISTS file_source_urls (
			key      TEXT    NOT NULL COLLATE NOCASE,
			file_id INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
			PRIMARY KEY (key, file_id)
		) WITHOUT ROWID`,
		`INSERT OR IGNORE INTO file_source_urls (file_id, key) `+sourceURLKeys("file_sources"),
		"backfill file_source_urls")
	b.exec("create idx_file_source_urls_image", `CREATE INDEX IF NOT EXISTS idx_file_source_urls_image ON file_source_urls(file_id)`)
	// Triggers, not the write sites: url and original are written by many
	// paths. A new row only adds its keys; a change or a removal rebuilds
	// the image's, as another of its sources may share a key. One copy of
	// sourceURLKeys each, as every write to file_sources compiles them. An
	// upsert that rewrites the same url fires the update, hence its WHEN.
	addRow := `INSERT OR IGNORE INTO file_source_urls (file_id, key) ` + sourceURLKeys("(SELECT NEW.file_id AS file_id, NEW.url AS url, NEW.original AS original)")
	rebuildImage := `DELETE FROM file_source_urls WHERE file_id = OLD.file_id;
		INSERT OR IGNORE INTO file_source_urls (file_id, key) ` + sourceURLKeys("(SELECT file_id, url, original FROM file_sources WHERE file_id = OLD.file_id)")
	b.triggers(b.queryInt("probe the source url triggers", `SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'trigger' AND name LIKE 'trg_file_sources_urls_a_' AND sql NOT LIKE '%GROUP BY%'`) > 0, []trigger{
		{"trg_file_sources_urls_ai", "AFTER INSERT ON file_sources", addRow},
		{"trg_file_sources_urls_au", "AFTER UPDATE OF url, original ON file_sources WHEN NEW.url IS NOT OLD.url OR NEW.original IS NOT OLD.original", rebuildImage},
		{"trg_file_sources_urls_ad", "AFTER DELETE ON file_sources", rebuildImage},
	})
	// VIRTUAL: ALTER TABLE cannot add a STORED column, and the index stores it.
	b.ensureColumn("files", "basename_lower",
		`ALTER TABLE files ADD COLUMN basename_lower TEXT GENERATED ALWAYS AS (lower(basename(canonical_path))) VIRTUAL`)
	b.exec("create idx_files_basename_lower_visible", `CREATE INDEX IF NOT EXISTS idx_files_basename_lower_visible ON files(basename_lower) WHERE is_missing = 0 AND basename_lower != ''`)
	b.ensureColumn("file_paths", "basename_lower",
		`ALTER TABLE file_paths ADD COLUMN basename_lower TEXT GENERATED ALWAYS AS (lower(basename(path))) VIRTUAL`)
	b.ensureColumn("file_paths", "created_unix", `ALTER TABLE file_paths ADD COLUMN created_unix INTEGER NOT NULL DEFAULT 0`)
	b.ensureColumn("files", "series", `ALTER TABLE files ADD COLUMN series TEXT NOT NULL DEFAULT ''`)
	// NULL = no position; sorts after the numbered members.
	b.ensureColumn("files", "series_order", `ALTER TABLE files ADD COLUMN series_order INTEGER`)
	b.exec("create idx_files_series", `CREATE INDEX IF NOT EXISTS idx_files_series ON files(series) WHERE series != ''`)
	b.exec("create idx_files_series_nocase", `CREATE INDEX IF NOT EXISTS idx_files_series_nocase ON files(series COLLATE NOCASE)`)
	// folder: compares NOCASE, which the BINARY idx_files_folder_visible
	// can't serve; without this the planner walks idx_files_missing and
	// temp-sorts.
	b.exec("create idx_files_folder_nocase_visible", `CREATE INDEX IF NOT EXISTS idx_files_folder_nocase_visible ON files(folder_path COLLATE NOCASE) WHERE is_missing = 0`)
	// 0 = opted out of that backend's scheduled lookup. The PTR flag is
	// seeded from the single flag it split off.
	b.ensureColumn("files", "scheduled_lookup", `ALTER TABLE files ADD COLUMN scheduled_lookup INTEGER NOT NULL DEFAULT 1`)
	b.backfillIfFreshColumn("files", "scheduled_lookup_ptr",
		`ALTER TABLE files ADD COLUMN scheduled_lookup_ptr INTEGER NOT NULL DEFAULT 1`,
		`UPDATE files SET scheduled_lookup_ptr = scheduled_lookup`,
		"backfill files.scheduled_lookup_ptr")
	b.exec("create idx_files_phash", `CREATE INDEX IF NOT EXISTS idx_files_phash ON files(phash) WHERE phash IS NOT NULL`)
	// Stored so tagcount: seeks an index instead of counting per visible row.
	b.backfillIfFreshColumn("files", "tag_count",
		`ALTER TABLE files ADD COLUMN tag_count INTEGER NOT NULL DEFAULT 0`,
		`UPDATE files SET tag_count = (SELECT COUNT(*) FROM work_tags WHERE file_id = files.id)`,
		"backfill files.tag_count")
	b.exec("create idx_files_tag_count_visible", `CREATE INDEX IF NOT EXISTS idx_files_tag_count_visible ON files(tag_count) WHERE is_missing = 0`)
	b.exec("create trg_work_tags_count_ai", `CREATE TRIGGER IF NOT EXISTS trg_work_tags_count_ai
		AFTER INSERT ON work_tags
		BEGIN
			UPDATE files SET tag_count = tag_count + 1 WHERE id = NEW.file_id;
		END`)
	b.exec("create trg_work_tags_count_ad", `CREATE TRIGGER IF NOT EXISTS trg_work_tags_count_ad
		AFTER DELETE ON work_tags
		BEGIN
			UPDATE files SET tag_count = MAX(0, tag_count - 1) WHERE id = OLD.file_id;
		END`)
	// Bumped by every write that moves the active tag total, so a cached
	// total survives the image tag edits that leave it alone.
	b.exec("create tags_version", `CREATE TABLE IF NOT EXISTS tags_version (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			n  INTEGER NOT NULL
		)`)
	b.exec("seed tags_version", `INSERT OR IGNORE INTO tags_version (id, n) VALUES (1, 0)`)
	b.exec("create trg_tags_version_ai", `CREATE TRIGGER IF NOT EXISTS trg_tags_version_ai
		AFTER INSERT ON tags
		WHEN NEW.is_alias = 0 AND NEW.rejected = 0
		BEGIN
			UPDATE tags_version SET n = n + 1;
		END`)
	b.exec("create trg_tags_version_ad", `CREATE TRIGGER IF NOT EXISTS trg_tags_version_ad
		AFTER DELETE ON tags
		WHEN OLD.is_alias = 0 AND OLD.rejected = 0
		BEGIN
			UPDATE tags_version SET n = n + 1;
		END`)
	b.exec("create trg_tags_version_au", `CREATE TRIGGER IF NOT EXISTS trg_tags_version_au
		AFTER UPDATE OF is_alias, rejected ON tags
		WHEN OLD.is_alias IS NOT NEW.is_alias OR OLD.rejected IS NOT NEW.rejected
		BEGIN
			UPDATE tags_version SET n = n + 1;
		END`)
	// Trigger-maintained so the listing reads one row per label instead
	// of probing each membership's visibility. Rows at 0 stay; readers
	// filter visible_count > 0.
	b.backfillIfFreshTable("collection_counts",
		`CREATE TABLE IF NOT EXISTS collection_counts (
			name          TEXT PRIMARY KEY COLLATE NOCASE,
			visible_count INTEGER NOT NULL DEFAULT 0
		)`,
		collectionCountsFill,
		"backfill collection_counts")
	b.exec("create shelves table", `CREATE TABLE IF NOT EXISTS shelves (
		name       TEXT PRIMARY KEY COLLATE NOCASE,
		created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now'))
	)`)
	b.exec("backfill shelves", `INSERT OR IGNORE INTO shelves (name)
		SELECT DISTINCT name FROM work_shelves`)
	b.exec("create trg_work_shelves_count_ai", `CREATE TRIGGER IF NOT EXISTS trg_work_shelves_count_ai
		AFTER INSERT ON work_shelves
		WHEN EXISTS (SELECT 1 FROM files i WHERE i.id = NEW.file_id AND i.is_missing = 0)
		BEGIN
			INSERT INTO collection_counts (name, visible_count) VALUES (NEW.name, 1)
			ON CONFLICT(name) DO UPDATE SET visible_count = visible_count + 1;
		END`)
	b.exec("create trg_work_shelves_count_ad", `CREATE TRIGGER IF NOT EXISTS trg_work_shelves_count_ad
		AFTER DELETE ON work_shelves
		WHEN EXISTS (SELECT 1 FROM files i WHERE i.id = OLD.file_id AND i.is_missing = 0)
		BEGIN
			UPDATE collection_counts SET visible_count = MAX(0, visible_count - 1) WHERE name = OLD.name;
		END`)
	b.exec("create trg_work_shelves_count_au", `CREATE TRIGGER IF NOT EXISTS trg_work_shelves_count_au
		AFTER UPDATE OF name ON work_shelves
		WHEN EXISTS (SELECT 1 FROM files i WHERE i.id = NEW.file_id AND i.is_missing = 0)
		BEGIN
			UPDATE collection_counts SET visible_count = MAX(0, visible_count - 1) WHERE name = OLD.name;
			INSERT INTO collection_counts (name, visible_count) VALUES (NEW.name, 1)
			ON CONFLICT(name) DO UPDATE SET visible_count = visible_count + 1;
		END`)
	b.exec("create trg_files_collection_count_hide", `CREATE TRIGGER IF NOT EXISTS trg_files_collection_count_hide
		AFTER UPDATE OF is_missing ON files
		WHEN OLD.is_missing = 0 AND NEW.is_missing != 0
		BEGIN
			UPDATE collection_counts SET visible_count = MAX(0, visible_count - 1)
			WHERE name IN (SELECT name FROM work_shelves WHERE file_id = NEW.id);
		END`)
	b.exec("create trg_files_collection_count_show", `CREATE TRIGGER IF NOT EXISTS trg_files_collection_count_show
		AFTER UPDATE OF is_missing ON files
		WHEN OLD.is_missing != 0 AND NEW.is_missing = 0
		BEGIN
			UPDATE collection_counts SET visible_count = visible_count + 1
			WHERE name IN (SELECT name FROM work_shelves WHERE file_id = NEW.id);
		END`)
	// BEFORE, while the memberships are readable: the cascade then finds
	// the image gone, so the membership trigger can't decrement twice.
	b.exec("create trg_files_collection_count_bd", `CREATE TRIGGER IF NOT EXISTS trg_files_collection_count_bd
		BEFORE DELETE ON files
		WHEN OLD.is_missing = 0
		BEGIN
			UPDATE collection_counts SET visible_count = MAX(0, visible_count - 1)
			WHERE name IN (SELECT name FROM work_shelves WHERE file_id = OLD.id);
		END`)
	// The position IS NULL key must match the member walks' ORDER BY, so
	// a LIMIT stops early instead of sorting the whole label.
	b.exec("create idx_work_shelves_reading", `CREATE INDEX IF NOT EXISTS idx_work_shelves_reading
		ON work_shelves(name, position IS NULL, position, file_id)`)
	// Stored so the rating ceiling is one indexed range, not a NOT EXISTS
	// per excluded rating. -1 = unrated, not NULL, so rating_rank <= ?
	// passes unrated rows.
	b.backfillIfFreshColumn("files", "rating_rank",
		`ALTER TABLE files ADD COLUMN rating_rank INTEGER NOT NULL DEFAULT -1`,
		`UPDATE files SET rating_rank = `+ratingRankExpr("files.id")+``,
		"backfill files.rating_rank")
	b.backfillIfFreshColumn("tag_categories", "position",
		`ALTER TABLE tag_categories ADD COLUMN position INTEGER NOT NULL DEFAULT 0`,
		ResetCategoryPositions, "backfill tag_categories.position")
	if marker < 23 {
		b.exec("restore monbooru category order", ResetCategoryPositions)
		b.exec("mark meta category builtin", `UPDATE tag_categories SET is_builtin = 1 WHERE name = 'meta'`)
		b.exec("color missing book tag categories", `UPDATE tag_categories SET color = CASE name
			WHEN 'meta' THEN '#ffaa00'
			WHEN 'genre' THEN '#7d4fbf'
			WHEN 'fandom' THEN '#aa00aa'
			WHEN 'warning' THEN '#cc0000'
			WHEN 'relationship' THEN '#ed5d1f'
			WHEN 'ao3_category' THEN '#d97706'
			WHEN 'media' THEN '#2a9d8f'
			END
			WHERE name IN ('meta','genre','fandom','warning','relationship','ao3_category','media')
			  AND (color = '' OR color = '#888888')`)
	}
	b.ensureColumn("tags", "rejected", `ALTER TABLE tags ADD COLUMN rejected INTEGER NOT NULL DEFAULT 0`)
	b.ensureColumn("tags", "rejected_drops", `ALTER TABLE tags ADD COLUMN rejected_drops INTEGER NOT NULL DEFAULT 0`)
	b.ensureColumn("tags", "is_global", `ALTER TABLE tags ADD COLUMN is_global INTEGER NOT NULL DEFAULT 0`)
	b.exec("create idx_tags_global", `CREATE INDEX IF NOT EXISTS idx_tags_global ON tags(id) WHERE is_global = 1`)
	// An earlier build's bodies inserted with OR IGNORE, and its category
	// rename left out the aliases of a global tag.
	b.triggers(b.queryInt("probe the global tag triggers", `SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger'
		AND (sql LIKE '%INSERT OR IGNORE INTO global_tag_%' OR (name = 'trg_tag_categories_global_au' AND sql NOT LIKE '%global_tag_removals%'))`) > 0,
		globalTagTriggers())
	// The ComfyTermsVersion its terms were derived under; 0 = never indexed.
	b.ensureColumn("comfyui_metadata", "terms_version",
		`ALTER TABLE comfyui_metadata ADD COLUMN terms_version INTEGER NOT NULL DEFAULT 0`)
	b.exec("create idx_comfyui_metadata_terms_version",
		`CREATE INDEX IF NOT EXISTS idx_comfyui_metadata_terms_version ON comfyui_metadata(terms_version)`)
	b.exec("create idx_work_tags_stale_tag",
		`CREATE INDEX IF NOT EXISTS idx_work_tags_stale_tag ON work_tags(tag_id, file_id) WHERE stale = 1`)
	b.exec("create idx_work_tags_stale_image",
		`CREATE INDEX IF NOT EXISTS idx_work_tags_stale_image ON work_tags(file_id) WHERE stale = 1`)
	// Keeps the /tags sidebar's two whole-catalog scans inside an index.
	b.exec("create idx_tags_active_name_rejected",
		`CREATE INDEX IF NOT EXISTS idx_tags_active_name_rejected ON tags(name, rejected) WHERE is_alias = 0`)
	b.exec("drop idx_tags_active_name", `DROP INDEX IF EXISTS idx_tags_active_name`)
	b.exec("create idx_tags_origin",
		`CREATE INDEX IF NOT EXISTS idx_tags_origin ON tags(origin)`)
	// Without it the created_at sort temp-sorts the catalog. last_used_at
	// gets none: every tag application rewrites it.
	b.exec("create idx_tags_active_created",
		`CREATE INDEX IF NOT EXISTS idx_tags_active_created ON tags(created_at DESC) WHERE is_alias = 0`)
	// One row per source that confirmed a tag, where work_tags keeps
	// only the first. Implied rows get none: their provenance is the
	// implication edge.
	b.backfillIfFreshTable("work_tag_sources",
		`CREATE TABLE IF NOT EXISTS work_tag_sources (
			file_id   INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
			tag_id     INTEGER NOT NULL REFERENCES tags(id)   ON DELETE CASCADE,
			source     TEXT    NOT NULL,
			created_at TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
			PRIMARY KEY (file_id, tag_id, source)
		)`,
		`INSERT OR IGNORE INTO work_tag_sources (file_id, tag_id, source, created_at)
		 SELECT it.file_id, it.tag_id, COALESCE(NULLIF(it.tagger_name, ''), 'user'), it.created_at
		 FROM work_tags it
		 JOIN files i ON i.id = it.file_id
		 JOIN tags t ON t.id = it.tag_id
		 WHERE it.is_implied = 0`,
		"backfill work_tag_sources from tagger_name")
	// The PK leads on file_id, so reads keyed by source would scan the table.
	b.exec("create idx_work_tag_sources_source",
		`CREATE INDEX IF NOT EXISTS idx_work_tag_sources_source ON work_tag_sources(source, tag_id)`)
	b.exec("create idx_work_tag_sources_tag", "CREATE INDEX IF NOT EXISTS idx_work_tag_sources_tag ON work_tag_sources(tag_id)")
	// A trigger, not per-call cleanup: work_tags rows die through too
	// many paths, FK cascades included.
	b.exec("create trg_work_tags_sources_ad", `CREATE TRIGGER IF NOT EXISTS trg_work_tags_sources_ad
		AFTER DELETE ON work_tags
		BEGIN
			DELETE FROM work_tag_sources WHERE file_id = OLD.file_id AND tag_id = OLD.tag_id;
		END`)
	// Lets fav:true walk favorites in sort order; with the bare
	// idx_files_favorited the planner may pick idx_files_missing and
	// temp-sort.
	b.exec("create idx_files_favorited_visible", `CREATE INDEX IF NOT EXISTS idx_files_favorited_visible ON files(ingested_at DESC, id DESC) WHERE is_missing = 0 AND is_favorited = 1`)
	// rating_rank trails the sort key so a cursor walk under the rating
	// ceiling filters in the index, without a table lookup per row.
	b.exec("create idx_files_ingested_rating_visible", `CREATE INDEX IF NOT EXISTS idx_files_ingested_rating_visible ON files(ingested_at DESC, id DESC, rating_rank) WHERE is_missing = 0`)
	b.exec("create idx_files_filesize_rating_visible", `CREATE INDEX IF NOT EXISTS idx_files_filesize_rating_visible ON files(file_size DESC, id DESC, rating_rank) WHERE is_missing = 0`)
	// The sort indexes above can't seek a bare rating_rank <= ? range.
	b.exec("create idx_files_rating_rank_visible", `CREATE INDEX IF NOT EXISTS idx_files_rating_rank_visible ON files(rating_rank) WHERE is_missing = 0`)
	b.exec("create trg_work_tags_rating_rank_ai", `CREATE TRIGGER IF NOT EXISTS trg_work_tags_rating_rank_ai
		AFTER INSERT ON work_tags
		WHEN NEW.tag_id IN (SELECT t.id FROM tags t JOIN tag_categories tc ON tc.id = t.category_id WHERE tc.name = 'rating')
		BEGIN
			UPDATE files SET rating_rank = `+ratingRankExpr("NEW.file_id")+` WHERE id = NEW.file_id;
		END`)
	b.exec("create trg_work_tags_rating_rank_ad", `CREATE TRIGGER IF NOT EXISTS trg_work_tags_rating_rank_ad
		AFTER DELETE ON work_tags
		WHEN OLD.tag_id IN (SELECT t.id FROM tags t JOIN tag_categories tc ON tc.id = t.category_id WHERE tc.name = 'rating')
		BEGIN
			UPDATE files SET rating_rank = `+ratingRankExpr("OLD.file_id")+` WHERE id = OLD.file_id;
		END`)
	// Trigram FTS makes name: substrings a seek; a leading-% LIKE can't seek.
	b.exec("create file_basename_canonical_fts", `CREATE VIRTUAL TABLE IF NOT EXISTS file_basename_canonical_fts USING fts5(basename, tokenize='trigram', content='', contentless_delete=1)`)
	b.exec("create file_basename_alias_fts", `CREATE VIRTUAL TABLE IF NOT EXISTS file_basename_alias_fts USING fts5(basename, file_id UNINDEXED, tokenize='trigram', content='', contentless_delete=1)`)
	b.exec("create trg_file_basename_canonical_fts_ai", `CREATE TRIGGER IF NOT EXISTS trg_file_basename_canonical_fts_ai
		AFTER INSERT ON files
		WHEN NEW.basename_lower != ''
		BEGIN
			INSERT OR REPLACE INTO file_basename_canonical_fts (rowid, basename) VALUES (NEW.id, NEW.basename_lower);
		END`)
	b.exec("create trg_file_basename_canonical_fts_au", `CREATE TRIGGER IF NOT EXISTS trg_file_basename_canonical_fts_au
		AFTER UPDATE OF canonical_path ON files
		BEGIN
			DELETE FROM file_basename_canonical_fts WHERE rowid = OLD.id;
			INSERT INTO file_basename_canonical_fts (rowid, basename) SELECT NEW.id, NEW.basename_lower WHERE NEW.basename_lower != '';
		END`)
	b.exec("create trg_file_basename_canonical_fts_ad", `CREATE TRIGGER IF NOT EXISTS trg_file_basename_canonical_fts_ad
		AFTER DELETE ON files
		BEGIN
			DELETE FROM file_basename_canonical_fts WHERE rowid = OLD.id;
		END`)
	b.exec("create trg_file_basename_alias_fts_ai", `CREATE TRIGGER IF NOT EXISTS trg_file_basename_alias_fts_ai
		AFTER INSERT ON file_paths
		WHEN NEW.is_canonical = 0 AND NEW.basename_lower != ''
		BEGIN
			INSERT OR REPLACE INTO file_basename_alias_fts (rowid, basename, file_id) VALUES (NEW.id, NEW.basename_lower, NEW.file_id);
		END`)
	b.exec("create trg_file_basename_alias_fts_au", `CREATE TRIGGER IF NOT EXISTS trg_file_basename_alias_fts_au
		AFTER UPDATE OF path, is_canonical ON file_paths
		BEGIN
			DELETE FROM file_basename_alias_fts WHERE rowid = OLD.id;
			INSERT INTO file_basename_alias_fts (rowid, basename, file_id)
				SELECT NEW.id, NEW.basename_lower, NEW.file_id
				WHERE NEW.is_canonical = 0 AND NEW.basename_lower != '';
		END`)
	b.exec("create trg_file_basename_alias_fts_ad", `CREATE TRIGGER IF NOT EXISTS trg_file_basename_alias_fts_ad
		AFTER DELETE ON file_paths
		BEGIN
			DELETE FROM file_basename_alias_fts WHERE rowid = OLD.id;
		END`)
	b.backfillIfFreshTable("file_tagger_runs", `CREATE TABLE file_tagger_runs (
			file_id    INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
			tagger_name TEXT    NOT NULL,
			tagged_at   TEXT    NOT NULL,
			PRIMARY KEY (file_id, tagger_name)
		) WITHOUT ROWID`, backfillTaggerRunsSQL, "create file_tagger_runs")
	// ANALYZE runs once per marker bump: over work_tags it can blow the
	// start-up budget on a cold cache, and PRAGMA optimize covers the
	// drift in between. 400 is SQLite's recommended analysis_limit; images
	// reads in full, as a sample makes its boolean indexes look selective.
	if b.queryInt("read user_version", `PRAGMA user_version`) < bootstrapSchemaVersion {
		b.exec("set analysis_limit", `PRAGMA analysis_limit = 400`)
		b.exec("analyze work_tags", `ANALYZE work_tags`)
		b.exec("reset analysis_limit", `PRAGMA analysis_limit = 0`)
		b.exec("analyze files", `ANALYZE files`)
		b.exec("set user_version", fmt.Sprintf(`PRAGMA user_version = %d`, bootstrapSchemaVersion))
	} else if b.imagesStatsMissing() {
		b.exec("analyze files", `ANALYZE files`)
	}
	b.exec("pragma optimize", `PRAGMA optimize`)
	ensureWorkModel(b)
	return b.err
}

// An image whose stamp was cleared has new bytes: its old auto-tags are no
// proof that a tagger read them.
const backfillTaggerRunsSQL = `INSERT OR IGNORE INTO file_tagger_runs (file_id, tagger_name, tagged_at)
	SELECT it.file_id, it.tagger_name, i.auto_tagged_at
	FROM work_tags it JOIN files i ON i.id = it.file_id
	WHERE it.is_auto = 1 AND it.tagger_name IS NOT NULL AND it.tagger_name != '' AND i.auto_tagged_at IS NOT NULL
	GROUP BY it.file_id, it.tagger_name`

type trigger struct{ name, event, body string }

func globalTagTriggers() []trigger {
	const quiet = `NOT EXISTS (SELECT 1 FROM global_tag_applying)`
	// Not OR IGNORE: an upsert's update branch runs its triggers under its
	// own conflict policy, so each insert skips a waiting record itself.
	fresh := func(id string) string {
		return ` AND NOT EXISTS (SELECT 1 FROM global_tag_changes WHERE tag_id = ` + id + `)`
	}
	gone := func(id, kind, name, category string) string {
		return ` AND NOT EXISTS (SELECT 1 FROM global_tag_removals r
			 WHERE r.tag_id = ` + id + ` AND r.kind = '` + kind + `' AND r.name = ` + name + ` AND r.category = ` + category + `)`
	}
	record := func(id string) string {
		return `INSERT INTO global_tag_changes (tag_id, name, category)
			SELECT t.id, t.name, c.name FROM tags t JOIN tag_categories c ON c.id = t.category_id
			 WHERE t.id = ` + id + ` AND t.is_global = 1 AND t.is_alias = 0 AND ` + quiet + fresh("t.id")
	}
	asKnown := `INSERT INTO global_tag_changes (tag_id, name, category)
			SELECT OLD.id, OLD.name, c.name FROM tag_categories c WHERE c.id = OLD.category_id AND ` + quiet + fresh("OLD.id")
	dropAlias := `INSERT INTO global_tag_removals (tag_id, kind, name, category)
			SELECT t.id, 'alias', OLD.name, c.name FROM tags t, tag_categories c
			 WHERE t.id = OLD.canonical_tag_id AND t.is_global = 1 AND c.id = OLD.category_id AND ` + quiet + gone("t.id", "alias", "OLD.name", "c.name")
	dropEdge := `INSERT INTO global_tag_removals (tag_id, kind, name, category)
			SELECT p.id, 'implies', v.name, c.name FROM tags p, tags v JOIN tag_categories c ON c.id = v.category_id
			 WHERE p.id = OLD.parent_tag_id AND p.is_global = 1 AND v.id = OLD.implied_tag_id AND ` + quiet + gone("p.id", "implies", "v.name", "c.name")
	return []trigger{
		{"trg_tags_global_au", "AFTER UPDATE OF name, category_id, is_alias, canonical_tag_id, is_global ON tags WHEN OLD.is_alias = 0 AND (OLD.is_global = 1 OR NEW.is_global = 1)", asKnown},
		{"trg_tags_global_bd", "BEFORE DELETE ON tags WHEN OLD.is_global = 1 AND OLD.is_alias = 0", asKnown},
		{"trg_tags_global_alias_ai", "AFTER INSERT ON tags WHEN NEW.is_alias = 1", record("NEW.canonical_tag_id")},
		{"trg_tags_global_alias_au", "AFTER UPDATE OF name, category_id, is_alias, canonical_tag_id ON tags WHEN OLD.is_alias = 1 OR NEW.is_alias = 1",
			record("OLD.canonical_tag_id") + `;
			` + record("NEW.canonical_tag_id")},
		{"trg_tags_global_alias_gone_au", `AFTER UPDATE OF name, category_id, is_alias, canonical_tag_id ON tags WHEN OLD.is_alias = 1
			AND (NEW.is_alias = 0 OR NEW.canonical_tag_id IS NOT OLD.canonical_tag_id OR NEW.name != OLD.name OR NEW.category_id != OLD.category_id)`, dropAlias},
		{"trg_tags_global_alias_ad", "AFTER DELETE ON tags WHEN OLD.is_alias = 1", record("OLD.canonical_tag_id") + `;
			` + dropAlias},
		{"trg_tag_implications_global_ai", "AFTER INSERT ON tag_implications", record("NEW.parent_tag_id")},
		{"trg_tag_implications_global_au", "AFTER UPDATE OF parent_tag_id, implied_tag_id ON tag_implications",
			record("OLD.parent_tag_id") + `;
			` + record("NEW.parent_tag_id") + `;
			` + dropEdge},
		{"trg_tag_implications_global_ad", "AFTER DELETE ON tag_implications", record("OLD.parent_tag_id") + `;
			` + dropEdge},
		{"trg_tag_notes_global_ai", "AFTER INSERT ON tag_notes", record("NEW.tag_id")},
		{"trg_tag_notes_global_au", "AFTER UPDATE OF body, links ON tag_notes", record("NEW.tag_id")},
		{"trg_tag_notes_global_ad", "AFTER DELETE ON tag_notes", record("OLD.tag_id")},
		{"trg_tag_categories_global_au", "AFTER UPDATE OF name ON tag_categories WHEN NEW.name != OLD.name",
			`INSERT INTO global_tag_changes (tag_id, name, category)
			SELECT t.id, t.name, OLD.name FROM tags t
			 WHERE t.category_id = NEW.id AND t.is_global = 1 AND t.is_alias = 0 AND ` + quiet + fresh("t.id") + `;
			INSERT INTO global_tag_changes (tag_id, name, category)
			SELECT DISTINCT t.id, t.name, c.name FROM tags a JOIN tags t ON t.id = a.canonical_tag_id JOIN tag_categories c ON c.id = t.category_id
			 WHERE a.category_id = NEW.id AND a.is_alias = 1 AND t.category_id != NEW.id AND t.is_global = 1 AND ` + quiet + fresh("t.id") + `;
			INSERT INTO global_tag_removals (tag_id, kind, name, category)
			SELECT t.id, 'alias', a.name, OLD.name FROM tags a JOIN tags t ON t.id = a.canonical_tag_id
			 WHERE a.category_id = NEW.id AND a.is_alias = 1 AND t.category_id != NEW.id AND t.is_global = 1 AND ` + quiet + gone("t.id", "alias", "a.name", "OLD.name")},
	}
}

// BackfillTaggerRuns records, for rows loaded from a document that does
// not carry the runs, each tagger that left a tag on a stamped image.
func BackfillTaggerRuns(x Execer) error {
	_, err := x.Exec(backfillTaggerRunsSQL)
	return err
}

type bootstrapper struct {
	db  *DB
	err error
}

// An index of an empty table gets no stat1 row, so a library created
// empty has none for most images indexes, and PRAGMA optimize would fill
// them from a sample.
func (b *bootstrapper) imagesStatsMissing() bool {
	if b.queryInt("probe images rows", `SELECT EXISTS (SELECT 1 FROM files)`) == 0 {
		return false
	}
	if b.queryInt("probe sqlite_stat1", `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'sqlite_stat1'`) == 0 {
		return true
	}
	return b.queryInt("probe files stats", `SELECT COUNT(*) FROM pragma_index_list('files') il
		WHERE NOT EXISTS (SELECT 1 FROM sqlite_stat1 s WHERE s.tbl = 'files' AND s.idx = il.name)`) > 0
}

func (b *bootstrapper) queryInt(label, query string, args ...any) int {
	if b.err != nil {
		return 0
	}
	var n int
	if err := b.db.Write.QueryRow(query, args...).Scan(&n); err != nil {
		b.err = fmt.Errorf("%s: %w", label, err)
	}
	return n
}

func (b *bootstrapper) hasColumn(table, column string) bool {
	return b.queryInt(fmt.Sprintf("inspect %s.%s", table, column),
		`SELECT COUNT(*) FROM pragma_table_xinfo(?) WHERE name = ?`, table, column) > 0
}

const slowBootstrapStep = 100 * time.Millisecond

func logSlowStep(label string, started time.Time) {
	if took := time.Since(started); took >= slowBootstrapStep {
		logx.Debugf("bootstrap: %s took %s", label, took.Round(time.Millisecond))
	}
}

func (b *bootstrapper) exec(label, sql string) {
	if b.err != nil {
		return
	}
	defer logSlowStep(label, time.Now())
	if _, err := b.db.Write.Exec(sql); err != nil {
		b.err = fmt.Errorf("%s: %w", label, err)
	}
}

// A rebuild that dies between DROP and RENAME would strand its rows: the
// next boot's schema.sql creates an empty table under the old name.
func (b *bootstrapper) execTx(label, stmts string) {
	if b.err != nil {
		return
	}
	defer logSlowStep(label, time.Now())
	if err := InWriteTx(b.db.Write, func(tx *sql.Tx) error {
		_, err := tx.Exec(stmts)
		return err
	}); err != nil {
		b.err = fmt.Errorf("%s: %w", label, err)
	}
}

const collectionCountsFill = `INSERT INTO collection_counts (name, visible_count)
	SELECT c.name, SUM(EXISTS (SELECT 1 FROM files i WHERE i.id = c.file_id AND i.is_missing = 0))
	FROM work_shelves c GROUP BY c.name`

// RederiveTriggerColumns recomputes what the work_tags and
// work_shelves insert triggers keep, for rows inserted before the
// images, tags and categories those triggers read.
func RederiveTriggerColumns(e Execer) error {
	for _, stmt := range []string{
		`UPDATE files SET tag_count = (SELECT COUNT(*) FROM work_tags WHERE file_id = files.id),
		                   rating_rank = ` + ratingRankExpr("files.id"),
		`DELETE FROM collection_counts`,
		collectionCountsFill,
	} {
		if _, err := e.Exec(stmt); err != nil {
			return fmt.Errorf("rederive trigger columns: %w", err)
		}
	}
	return nil
}

func ratingRankExpr(fileIDCol string) string {
	return `COALESCE((
				SELECT MAX(CASE t.name
					WHEN 'general' THEN 0
					WHEN 'sensitive' THEN 1
					WHEN 'questionable' THEN 2
					WHEN 'explicit' THEN 3
					ELSE -1 END)
				FROM work_tags it
				JOIN tags t ON t.id = it.tag_id
				JOIN tag_categories tc ON tc.id = t.category_id
				WHERE it.file_id = ` + fileIDCol + ` AND tc.name = 'rating'
			), -1)`
}

// sourceURLKeys selects (file_id, key) for the url and each original line
// of rows, which has file_id, url and original. Newlines become U+E000
// before json_quote, which leaves it alone, so the split never meets an escape.
func sourceURLKeys(rows string) string {
	return `SELECT file_id, CASE
			WHEN u LIKE 'https://www.%' THEN substr(u, 13)
			WHEN u LIKE 'http://www.%' THEN substr(u, 12)
			WHEN u LIKE 'https://%' THEN substr(u, 9)
			ELSE substr(u, 8) END AS key
		FROM (SELECT s.file_id, trim(j.value, ' ' || char(9, 13)) AS u FROM ` + rows + ` s,
			json_each('[' || replace(json_quote(replace(s.url || char(10) || s.original, char(10), char(57344))), char(57344), '","') || ']') j)
		WHERE (u LIKE 'http://%' OR u LIKE 'https://%') AND key != ''
		GROUP BY file_id, key COLLATE NOCASE`
}

func (b *bootstrapper) triggers(stale bool, list []trigger) {
	if stale {
		for _, t := range list {
			b.exec("drop "+t.name, `DROP TRIGGER IF EXISTS `+t.name)
		}
	}
	for _, t := range list {
		b.exec("create "+t.name, `CREATE TRIGGER IF NOT EXISTS `+t.name+` `+t.event+`
		BEGIN
			`+t.body+`;
		END`)
	}
}

func (b *bootstrapper) ensureColumn(table, column, alterSQL string) {
	if b.hasColumn(table, column) {
		return
	}
	b.exec("add column "+table+"."+column, alterSQL)
}

// relationTables are the retired image-relation graph, child tables first.
var relationTables = []string{
	"dup_group_members", "alt_group_members", "dup_groups", "alt_groups",
	"version_edges", "derivative_edges", "not_related_pairs", "relation_session",
	"potential_relation_pairs", "collection_find_relations",
}

// dropRelationStack removes the old image-relation graph once. A trigger on a
// surviving table can reference a dropped one, so those go first; triggers
// attached to the relation tables themselves go with their table.
func (b *bootstrapper) dropRelationStack() {
	if b.err != nil {
		return
	}
	rows, err := b.db.Write.Query(`SELECT name, sql FROM sqlite_master WHERE type = 'trigger' AND sql IS NOT NULL`)
	if err != nil {
		b.err = fmt.Errorf("list triggers before dropping relation tables: %w", err)
		return
	}
	var drops []string
	for rows.Next() {
		var name, body string
		if err := rows.Scan(&name, &body); err != nil {
			b.err = fmt.Errorf("scan trigger before dropping relation tables: %w", err)
			break
		}
		for _, table := range relationTables {
			if strings.Contains(body, table) {
				drops = append(drops, name)
				break
			}
		}
	}
	if err := rows.Err(); err != nil && b.err == nil {
		b.err = fmt.Errorf("read triggers before dropping relation tables: %w", err)
	}
	_ = rows.Close()
	if b.err != nil {
		return
	}
	var stmts strings.Builder
	for _, name := range drops {
		stmts.WriteString(`DROP TRIGGER IF EXISTS "`)
		stmts.WriteString(strings.ReplaceAll(name, `"`, `""`))
		stmts.WriteString("\";\n")
	}
	for _, table := range relationTables {
		stmts.WriteString("DROP TABLE IF EXISTS " + table + ";\n")
	}
	b.execTx("drop relation tables", stmts.String())
}

// The DDL and its backfill commit together: a kill between them would
// leave the column or table in place and the backfill never run.
func (b *bootstrapper) backfillIfFreshColumn(table, column, alterSQL, backfillSQL, backfillLabel string) {
	if !b.hasColumn(table, column) {
		b.execTx(backfillLabel, alterSQL+";\n"+backfillSQL)
	}
}

func (b *bootstrapper) backfillIfFreshTable(table, createSQL, backfillSQL, backfillLabel string) {
	if b.queryInt("inspect table "+table,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, table) == 0 {
		b.execTx(backfillLabel, createSQL+";\n"+backfillSQL)
	}
}
