package db

import "fmt"

// ensureWorkModel creates the Work/Edition/File triggers and backfills one
// work for every existing book/ghost file. It runs after the legacy migrations
// so book_metadata already has its current columns.
func ensureWorkModel(b *bootstrapper) {
	const triggers = `
DROP TRIGGER IF EXISTS trg_work_after_image_insert;
DROP TRIGGER IF EXISTS trg_work_after_image_type_update;
DROP TRIGGER IF EXISTS trg_work_after_image_delete;
DROP TRIGGER IF EXISTS trg_work_after_bookmeta_insert;
DROP TRIGGER IF EXISTS trg_work_after_bookmeta_update;
DROP TRIGGER IF EXISTS trg_edition_progress_after_insert;
DROP TRIGGER IF EXISTS trg_edition_progress_after_update;

CREATE TRIGGER IF NOT EXISTS trg_work_after_image_insert
AFTER INSERT ON files
WHEN NEW.is_ghost = 1 OR NEW.file_type IN ('epub', 'pdf', 'fb2', 'html', 'mobi', 'azw3')
BEGIN
    INSERT INTO works (uid, primary_file_id, original_language)
    VALUES (lower(hex(randomblob(16))), NEW.id, '');
    INSERT INTO editions (uid, work_id, language, is_original)
    SELECT lower(hex(randomblob(16))), w.id,
           COALESCE((SELECT language FROM book_metadata WHERE file_id = NEW.id), ''), 1
    FROM works w WHERE w.primary_file_id = NEW.id;
    INSERT INTO work_files (file_id, work_id, edition_id, is_primary, is_format_primary,
                            format, words, characters, chapters)
    SELECT NEW.id, w.id, e.id, 1, 1,
           CASE WHEN NEW.is_ghost = 1 THEN '' ELSE NEW.file_type END,
           COALESCE((SELECT words FROM book_metadata WHERE file_id = NEW.id), 0),
           COALESCE((SELECT characters FROM book_metadata WHERE file_id = NEW.id), 0),
           COALESCE((SELECT chapters FROM book_metadata WHERE file_id = NEW.id), '')
    FROM works w JOIN editions e ON e.work_id = w.id
    WHERE w.primary_file_id = NEW.id;
END;

CREATE TRIGGER IF NOT EXISTS trg_work_after_image_type_update
AFTER UPDATE OF file_type, is_ghost ON files
BEGIN
    UPDATE work_files
    SET is_format_primary = 0
    WHERE is_format_primary = 1
      AND file_id != NEW.id
      AND format = CASE WHEN NEW.is_ghost = 1 THEN '' ELSE NEW.file_type END
      AND edition_id = (SELECT edition_id FROM work_files WHERE file_id = NEW.id);
    UPDATE work_files
    SET format = CASE WHEN NEW.is_ghost = 1 THEN '' ELSE NEW.file_type END
    WHERE file_id = NEW.id;
END;

CREATE TRIGGER IF NOT EXISTS trg_work_after_image_delete
AFTER DELETE ON files
BEGIN
    UPDATE works
    SET primary_file_id = (
        SELECT file_id FROM work_files
        WHERE work_id = works.id AND file_id != OLD.id
        ORDER BY is_format_primary DESC, file_id LIMIT 1
    )
    WHERE primary_file_id IS NULL
      AND EXISTS (SELECT 1 FROM work_files WHERE work_id = works.id AND file_id != OLD.id);
    UPDATE work_files
    SET is_primary = 1
    WHERE is_primary = 0
      AND file_id IN (SELECT primary_file_id FROM works WHERE primary_file_id IS NOT NULL)
      AND NOT EXISTS (SELECT 1 FROM work_files wf2
                      WHERE wf2.work_id = work_files.work_id AND wf2.is_primary = 1);
    UPDATE work_files
    SET is_format_primary = 1
    WHERE is_format_primary = 0
      AND file_id IN (SELECT primary_file_id FROM works WHERE primary_file_id IS NOT NULL)
      AND NOT EXISTS (SELECT 1 FROM work_files wf2
                      WHERE wf2.edition_id = work_files.edition_id
                        AND wf2.format = work_files.format
                        AND wf2.is_format_primary = 1);
    DELETE FROM works WHERE primary_file_id IS NULL
      AND NOT EXISTS (SELECT 1 FROM work_files WHERE work_id = works.id);
END;

CREATE TRIGGER IF NOT EXISTS trg_work_after_bookmeta_insert
AFTER INSERT ON book_metadata
BEGIN
    UPDATE work_files
    SET words = NEW.words, characters = NEW.characters, chapters = NEW.chapters
    WHERE file_id = NEW.file_id;
    UPDATE editions
    SET language = NEW.language
    WHERE language = ''
      AND id = (SELECT edition_id FROM work_files
                WHERE file_id = NEW.file_id
                  AND work_id = (SELECT work_id FROM work_files WHERE file_id = NEW.file_id));
    UPDATE works
    SET original_language = NEW.language
    WHERE primary_file_id = NEW.file_id AND original_language = '' AND NEW.language != '';
END;

CREATE TRIGGER IF NOT EXISTS trg_work_after_bookmeta_update
AFTER UPDATE OF language, words, characters, chapters ON book_metadata
BEGIN
    UPDATE work_files
    SET words = NEW.words, characters = NEW.characters, chapters = NEW.chapters
    WHERE file_id = NEW.file_id;
    UPDATE editions
    SET language = NEW.language
    WHERE id = (SELECT wf.edition_id FROM work_files wf
                JOIN works w ON w.id = wf.work_id
                WHERE wf.file_id = NEW.file_id AND w.primary_file_id = NEW.file_id)
      AND NOT EXISTS (
          SELECT 1 FROM editions e2
          WHERE e2.work_id = editions.work_id AND e2.id != editions.id
            AND lower(e2.language) = lower(NEW.language));
    UPDATE works
    SET original_language = NEW.language
    WHERE primary_file_id = NEW.file_id;
END;

CREATE TRIGGER IF NOT EXISTS trg_edition_progress_after_insert
AFTER INSERT ON book_progress
BEGIN
    INSERT INTO edition_progress (edition_id, last_file_id, percent, finished, updated_at)
    SELECT wf.edition_id, NEW.file_id, NEW.percent, 0, NEW.updated_at
    FROM work_files wf WHERE wf.file_id = NEW.file_id
    ON CONFLICT(edition_id) DO UPDATE SET
        last_file_id = excluded.last_file_id,
        percent = excluded.percent,
        updated_at = excluded.updated_at;
END;

CREATE TRIGGER IF NOT EXISTS trg_edition_progress_after_update
AFTER UPDATE ON book_progress
BEGIN
    INSERT INTO edition_progress (edition_id, last_file_id, percent, finished, updated_at)
    SELECT wf.edition_id, NEW.file_id, NEW.percent, 0, NEW.updated_at
    FROM work_files wf WHERE wf.file_id = NEW.file_id
    ON CONFLICT(edition_id) DO UPDATE SET
        last_file_id = excluded.last_file_id,
        percent = excluded.percent,
        updated_at = excluded.updated_at;
END;
`
	b.exec("create work model triggers", triggers)

	// Backfill one work/edition/file row for every existing book or ghost.
	// Every insert is guarded so a boot interrupted mid-migration resumes.
	const backfill = `
INSERT INTO works (uid, primary_file_id, original_language, created_at, updated_at)
SELECT lower(hex(randomblob(16))), i.id,
       COALESCE((SELECT language FROM book_metadata WHERE file_id = i.id), ''),
       COALESCE(i.ingested_at, strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
       strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
FROM files i
WHERE (i.is_ghost = 1 OR i.file_type IN ('epub', 'pdf', 'fb2', 'html', 'mobi', 'azw3'))
  AND NOT EXISTS (SELECT 1 FROM work_files wf WHERE wf.file_id = i.id)
  AND NOT EXISTS (SELECT 1 FROM works w WHERE w.primary_file_id = i.id);

INSERT INTO editions (uid, work_id, language, is_original)
SELECT lower(hex(randomblob(16))), w.id,
       COALESCE((SELECT language FROM book_metadata WHERE file_id = w.primary_file_id), ''), 1
FROM works w
WHERE NOT EXISTS (SELECT 1 FROM editions e WHERE e.work_id = w.id);

INSERT INTO work_files (file_id, work_id, edition_id, is_primary, is_format_primary,
                        format, words, characters, chapters)
SELECT i.id, w.id, e.id, 1, 1,
       CASE WHEN i.is_ghost = 1 THEN '' ELSE i.file_type END,
       COALESCE(bm.words, 0), COALESCE(bm.characters, 0), COALESCE(bm.chapters, '')
FROM files i
JOIN works w ON w.primary_file_id = i.id
JOIN editions e ON e.work_id = w.id
LEFT JOIN book_metadata bm ON bm.file_id = i.id
WHERE (i.is_ghost = 1 OR i.file_type IN ('epub', 'pdf', 'fb2', 'html', 'mobi', 'azw3'))
  AND NOT EXISTS (SELECT 1 FROM work_files wf WHERE wf.file_id = i.id);

INSERT OR IGNORE INTO edition_progress (edition_id, last_file_id, percent, finished, updated_at)
SELECT wf.edition_id, wf.file_id, COALESCE(bp.percent, 0),
       CASE WHEN COALESCE(bp.percent, 0) >= 0.995 THEN 1 ELSE 0 END,
       COALESCE(bp.updated_at, strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
FROM work_files wf
JOIN book_progress bp ON bp.file_id = wf.file_id
WHERE wf.is_primary = 1;

-- A merge or interrupted migration can leave a work with no files. It has no
-- identity or attachments worth keeping; drop it so its old primary pointer
-- cannot collide with the new owner.
DELETE FROM works WHERE NOT EXISTS (SELECT 1 FROM work_files wf WHERE wf.work_id = works.id);
`
	b.execTx("backfill work model", backfill)
	if b.err != nil {
		b.err = fmt.Errorf("work model: %w", b.err)
	}
	// A default file is always the main file of its own format. Older
	// libraries could set a copy as default; settle those without changing
	// which file is default.
	b.exec("normalize default format main", `
UPDATE work_files SET is_format_primary = 0
WHERE is_format_primary = 1
  AND EXISTS (
    SELECT 1 FROM works w
    JOIN work_files p ON p.work_id = w.id AND p.file_id = w.primary_file_id
    WHERE w.id = work_files.work_id
      AND p.edition_id = work_files.edition_id
      AND p.format = work_files.format
      AND p.file_id != work_files.file_id);
UPDATE work_files SET is_format_primary = 1
WHERE file_id IN (SELECT primary_file_id FROM works WHERE primary_file_id IS NOT NULL)
  AND EXISTS (SELECT 1 FROM works w WHERE w.primary_file_id = work_files.file_id);`)
}

// DropWorkModelTriggers removes the work-model triggers while a JSON import
// streams explicit works/editions/files rows. Bootstrap recreates them after
// the import; without this, inserting images would auto-create conflicting
// works before the exported rows arrive.
func DropWorkModelTriggers(database *DB) error {
	_, err := database.Write.Exec(`
DROP TRIGGER IF EXISTS trg_work_after_image_insert;
DROP TRIGGER IF EXISTS trg_work_after_image_type_update;
DROP TRIGGER IF EXISTS trg_work_after_image_delete;
DROP TRIGGER IF EXISTS trg_work_after_bookmeta_insert;
DROP TRIGGER IF EXISTS trg_work_after_bookmeta_update;
DROP TRIGGER IF EXISTS trg_edition_progress_after_insert;
DROP TRIGGER IF EXISTS trg_edition_progress_after_update;`)
	return err
}
