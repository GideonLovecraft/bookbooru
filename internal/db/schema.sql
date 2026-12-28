-- Runs on every boot, before Bootstrap's migrations: each statement must
-- be idempotent, and none may reference a column a migration adds.

CREATE TABLE IF NOT EXISTS tag_categories (
    id         INTEGER PRIMARY KEY,
    name       TEXT    NOT NULL UNIQUE,
    color      TEXT    NOT NULL DEFAULT '#888888',
    is_builtin INTEGER NOT NULL DEFAULT 0
);

INSERT OR IGNORE INTO tag_categories (name, color, is_builtin) VALUES
    ('general',   '#3d90e3', 1),
    ('character', '#00aa00', 1),
    ('author',    '#b85c9e', 1),
    ('meta',      '#ffaa00', 1),
    ('rating',    '#996666', 1),
    ('year',      '#4a8fa8', 1),
    ('series',    '#5c9e6a', 1),
    ('language',  '#6a9ec9', 1),
    ('status',    '#9e7b5c', 1),
    ('booktype',  '#8a8a3d', 1);

-- A library may hold these as custom categories from before they were built in.
UPDATE tag_categories SET is_builtin = 1 WHERE name IN ('medium', 'person', 'year', 'species');

CREATE TABLE IF NOT EXISTS tags (
    id               INTEGER PRIMARY KEY,
    name             TEXT    NOT NULL,
    category_id      INTEGER NOT NULL REFERENCES tag_categories(id),
    usage_count      INTEGER NOT NULL DEFAULT 0,
    is_alias         INTEGER NOT NULL DEFAULT 0,
    canonical_tag_id INTEGER REFERENCES tags(id),
    created_at       TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    -- 'user', a booru site, 'ptr', a tagger or an import; set once at insert.
    origin           TEXT    NOT NULL DEFAULT '',
    -- NULL = never applied to an image.
    last_used_at     TEXT,
    -- 1 = PTR alias the latest refresh dropped; kept until the operator acts.
    stale            INTEGER NOT NULL DEFAULT 0,
    -- 1 = a name mapped to nothing: every add path drops it.
    rejected         INTEGER NOT NULL DEFAULT 0,
    rejected_drops   INTEGER NOT NULL DEFAULT 0,
    is_global        INTEGER NOT NULL DEFAULT 0,
    UNIQUE(name, category_id)
);

-- Fixed: rating_rank and the tag service key on these four names.
INSERT OR IGNORE INTO tags (name, category_id) VALUES
    ('general',      (SELECT id FROM tag_categories WHERE name = 'rating')),
    ('sensitive',    (SELECT id FROM tag_categories WHERE name = 'rating')),
    ('questionable', (SELECT id FROM tag_categories WHERE name = 'rating')),
    ('explicit',     (SELECT id FROM tag_categories WHERE name = 'rating'));

CREATE TABLE IF NOT EXISTS files (
    id             INTEGER PRIMARY KEY,
    sha256         TEXT    NOT NULL UNIQUE,
    -- '' until computed. Never a dedup key, never copied from a source's claim.
    md5            TEXT    NOT NULL DEFAULT '',
    canonical_path TEXT    NOT NULL,
    folder_path    TEXT    NOT NULL DEFAULT '',
    file_type      TEXT    NOT NULL,
    width          INTEGER,
    height         INTEGER,
    file_size      INTEGER NOT NULL,
    is_missing     INTEGER NOT NULL DEFAULT 0,
    is_favorited   INTEGER NOT NULL DEFAULT 0,
    -- 1 = in the inbox awaiting triage, 0 = archived.
    is_inbox       INTEGER NOT NULL DEFAULT 1,
    -- 1 = catalog-only book: metadata, tags and reviews, no file.
    is_ghost       INTEGER NOT NULL DEFAULT 0,
    auto_tagged_at TEXT,
    source_type    TEXT    NOT NULL DEFAULT 'none',
    origin         TEXT    NOT NULL DEFAULT 'ingest',
    source         TEXT    NOT NULL DEFAULT '',
    url            TEXT    NOT NULL DEFAULT '',
    note           TEXT    NOT NULL DEFAULT '',
    -- Operator-set URL of the artist's first post (not file_sources.original).
    original_source TEXT   NOT NULL DEFAULT '',
    -- NULL = unknown (not a video, or not probed), never read as zero.
    duration_seconds REAL,
    -- Mirror-canonical DCT pHash; NULL = not yet computed or nothing to hash.
    phash          INTEGER,
    ingested_at    TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    -- UnixNano token shared by one web-UI upload's rows; NULL otherwise.
    upload_batch   INTEGER
);

CREATE TABLE IF NOT EXISTS file_paths (
    id           INTEGER PRIMARY KEY,
    file_id     INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    path         TEXT    NOT NULL UNIQUE,
    is_canonical INTEGER NOT NULL DEFAULT 0,
    -- Unix seconds and full Unix nanoseconds; 0 = not recorded.
    mtime_unix   INTEGER NOT NULL DEFAULT 0,
    mtime_nsec   INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS work_tags (
    file_id    INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    tag_id      INTEGER NOT NULL REFERENCES tags(id)   ON DELETE CASCADE,
    is_auto     INTEGER NOT NULL DEFAULT 0,
    is_implied  INTEGER NOT NULL DEFAULT 0,
    confidence  REAL,
    tagger_name TEXT,
    created_at  TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    -- 1 = the attributed source's latest fetch no longer carried this tag.
    stale       INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (file_id, tag_id)
);

-- files.series / series_order mirror one "home" membership per image.
CREATE TABLE IF NOT EXISTS work_shelves (
    file_id INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    name     TEXT    NOT NULL COLLATE NOCASE,
    position INTEGER,
    PRIMARY KEY (file_id, name)
);

CREATE TABLE IF NOT EXISTS shelves (
    name       TEXT PRIMARY KEY COLLATE NOCASE,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now'))
);

CREATE TRIGGER IF NOT EXISTS trg_shelf_cleanup_after_membership_delete
AFTER DELETE ON work_shelves
WHEN NOT EXISTS (SELECT 1 FROM work_shelves WHERE name = OLD.name)
BEGIN
    DELETE FROM shelves WHERE name = OLD.name;
END;

-- files.source / url mirror each image's first origin.
CREATE TABLE IF NOT EXISTS file_sources (
    file_id   INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    site       TEXT    NOT NULL DEFAULT '' COLLATE NOCASE,
    post_id    TEXT    NOT NULL DEFAULT '',
    url        TEXT    NOT NULL DEFAULT '',
    md5        TEXT    NOT NULL DEFAULT '', -- the source's last claimed md5, as sent; never a dedup key
    commentary TEXT    NOT NULL DEFAULT '', -- operator-editable, but a re-pull overwrites it
    commentary_translated TEXT NOT NULL DEFAULT '',
    original   TEXT    NOT NULL DEFAULT '', -- the post's declared upstream source(s), newline-joined
    similarity REAL    NOT NULL DEFAULT 0, -- 0-100 best lookup match score; 0 = exact or manual
    md5_match  TEXT    NOT NULL DEFAULT '', -- claim vs file: '' unknown, 'match' or 'differ'
    parent_url TEXT    NOT NULL DEFAULT '', -- the declared parent post, in url's canonical form
    upgrade_kept INTEGER NOT NULL DEFAULT 0, -- 1 = operator kept the local file; a new claimed md5 clears it
    post_width  INTEGER NOT NULL DEFAULT 0, -- post_*: as the post declares, 0 / '' if unpublished; never measured
    post_height INTEGER NOT NULL DEFAULT 0,
    post_size   INTEGER NOT NULL DEFAULT 0,
    post_ext    TEXT    NOT NULL DEFAULT '',
    fetched_at TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (file_id, site, post_id)
);

-- Danbooru-style notes: x/y/w/h in original-image pixels.
CREATE TABLE IF NOT EXISTS file_annotations (
    id         INTEGER PRIMARY KEY,
    file_id   INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    site       TEXT    NOT NULL DEFAULT '' COLLATE NOCASE,
    post_id    TEXT    NOT NULL DEFAULT '',
    x          INTEGER NOT NULL,
    y          INTEGER NOT NULL,
    w          INTEGER NOT NULL,
    h          INTEGER NOT NULL,
    body       TEXT    NOT NULL DEFAULT '',
    -- 1 = operator-drawn; source-keyed deletes and replaces must spare it.
    manual     INTEGER NOT NULL DEFAULT 0,
    fetched_at TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
CREATE INDEX IF NOT EXISTS idx_file_annotations_image ON file_annotations(file_id);

CREATE TABLE IF NOT EXISTS tag_implications (
    parent_tag_id  INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    implied_tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    created_at     TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    -- Same values as tags.origin, set when the edge is created.
    origin         TEXT    NOT NULL DEFAULT '',
    -- 1 = a PTR edge the latest refresh no longer carries.
    stale          INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (parent_tag_id, implied_tag_id)
);

CREATE TABLE IF NOT EXISTS global_tag_changes (
    tag_id   INTEGER PRIMARY KEY,
    name     TEXT NOT NULL,
    category TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS global_tag_removals (
    tag_id   INTEGER NOT NULL,
    kind     TEXT    NOT NULL,
    name     TEXT    NOT NULL,
    category TEXT    NOT NULL,
    PRIMARY KEY (tag_id, kind, name, category)
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS global_tag_applying (
    id INTEGER PRIMARY KEY CHECK (id = 1)
);
CREATE TABLE IF NOT EXISTS global_tag_making (
    tag_id INTEGER PRIMARY KEY,
    merge  INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS tag_notes (
    tag_id INTEGER PRIMARY KEY REFERENCES tags(id) ON DELETE CASCADE,
    body   TEXT    NOT NULL DEFAULT '',
    -- One link per line; a leading '-' marks a dead one.
    links  TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS sd_metadata (
    file_id        INTEGER PRIMARY KEY REFERENCES files(id) ON DELETE CASCADE,
    prompt          TEXT,
    negative_prompt TEXT,
    model           TEXT,
    seed            INTEGER,
    sampler         TEXT,
    steps           INTEGER,
    cfg_scale       REAL,
    raw_params      TEXT,
    generation_hash TEXT
);

CREATE TABLE IF NOT EXISTS comfyui_metadata (
    file_id         INTEGER PRIMARY KEY REFERENCES files(id) ON DELETE CASCADE,
    prompt           TEXT,
    model_checkpoint TEXT,
    seed             INTEGER,
    sampler          TEXT,
    steps            INTEGER,
    cfg_scale        REAL,
    raw_workflow     TEXT,
    generation_hash  TEXT
);

-- Workflow search terms: node classes, titles and scalar inputs as name=value.
-- The FK targets comfyui_metadata so replacing that row clears its terms.
CREATE TABLE IF NOT EXISTS comfyui_terms (
    file_id INTEGER NOT NULL REFERENCES comfyui_metadata(file_id) ON DELETE CASCADE,
    term     TEXT    NOT NULL,
    PRIMARY KEY (file_id, term)
) WITHOUT ROWID;

CREATE TABLE IF NOT EXISTS manga_metadata (
    file_id         INTEGER PRIMARY KEY REFERENCES files(id) ON DELETE CASCADE,
    title            TEXT,
    series           TEXT,
    number           TEXT,
    volume           TEXT,
    count            INTEGER,
    summary          TEXT,
    notes            TEXT,
    year             INTEGER,
    month            INTEGER,
    day              INTEGER,
    writer           TEXT,
    penciller        TEXT,
    inker            TEXT,
    colorist         TEXT,
    letterer         TEXT,
    cover_artist     TEXT,
    editor           TEXT,
    publisher        TEXT,
    imprint          TEXT,
    genre            TEXT,
    web              TEXT,
    language_iso     TEXT,
    format           TEXT,
    manga            TEXT,
    age_rating       TEXT,
    community_rating REAL,
    xml_page_count   INTEGER,
    raw_xml          TEXT
);

CREATE TABLE IF NOT EXISTS saved_searches (
    id         INTEGER PRIMARY KEY,
    name       TEXT NOT NULL UNIQUE,
    query      TEXT NOT NULL,
    sort       TEXT NOT NULL DEFAULT '',
    sort_order TEXT NOT NULL DEFAULT '',
    seed       TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

-- Canonicalised a < b. Two same-name tags the operator ruled are
-- different things, so the pair stops counting as a category conflict.
CREATE TABLE IF NOT EXISTS tag_distinct_pairs (
    a_tag_id   INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    b_tag_id   INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (a_tag_id, b_tag_id)
);

-- old_id (a pre-widening fold) -> new_id (the richer spelling that
-- superseded it); ambiguous = 1 when old_id has several candidates.
CREATE TABLE IF NOT EXISTS folded_tag_pairs (
    old_id      INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    new_id      INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    category_id INTEGER NOT NULL,
    ambiguous   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (old_id, new_id)
);

-- Created at first enqueue. queued_at set = in flight (job_id:
-- monloader's id); attempts = consecutive misses; next_due_at NULL =
-- nothing scheduled; ptr_cursor = monloader's index position at the miss.
CREATE TABLE IF NOT EXISTS file_lookups (
    file_id    INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    backend     TEXT    NOT NULL,
    attempts    INTEGER NOT NULL DEFAULT 0,
    queued_at   TEXT,
    job_id      INTEGER,
    last_at     TEXT,
    last_result TEXT    NOT NULL DEFAULT '',
    next_due_at TEXT,
    ptr_cursor  INTEGER,
    PRIMARY KEY (file_id, backend)
);

CREATE INDEX IF NOT EXISTS idx_tags_name         ON tags(name);
CREATE INDEX IF NOT EXISTS idx_tags_category     ON tags(category_id);
CREATE INDEX IF NOT EXISTS idx_tags_usage        ON tags(usage_count DESC);
CREATE INDEX IF NOT EXISTS idx_tags_active_usage ON tags(usage_count DESC, name) WHERE is_alias = 0;
CREATE INDEX IF NOT EXISTS idx_tags_alias_canonical ON tags(canonical_tag_id, name) WHERE is_alias = 1;
-- Not a duplicate of the alias index: every tag delete's self-FK check seeks it.
CREATE INDEX IF NOT EXISTS idx_tags_canonical ON tags(canonical_tag_id) WHERE canonical_tag_id IS NOT NULL;
-- file_id makes tag seeks covering, and tag_id = ? AND file_id >= ? a range.
CREATE INDEX IF NOT EXISTS idx_work_tags_tag_image ON work_tags(tag_id, file_id);
CREATE INDEX IF NOT EXISTS idx_work_tags_image  ON work_tags(file_id);
CREATE INDEX IF NOT EXISTS idx_work_shelves_name ON work_shelves(name, file_id, position);
CREATE INDEX IF NOT EXISTS idx_file_sources_site ON file_sources(site, file_id);
CREATE INDEX IF NOT EXISTS idx_file_sources_url ON file_sources(url) WHERE url != '';
CREATE INDEX IF NOT EXISTS idx_tag_implications_implied ON tag_implications(implied_tag_id);
CREATE INDEX IF NOT EXISTS idx_work_tags_user_tag ON work_tags(tag_id) WHERE is_auto = 0;
CREATE INDEX IF NOT EXISTS idx_work_tags_auto_tagger ON work_tags(tagger_name)
    WHERE is_auto = 1 AND tagger_name IS NOT NULL AND tagger_name != '';
CREATE INDEX IF NOT EXISTS idx_files_ingested   ON files(ingested_at DESC);
CREATE INDEX IF NOT EXISTS idx_files_favorited  ON files(is_favorited);
CREATE INDEX IF NOT EXISTS idx_files_source_type ON files(source_type);
CREATE INDEX IF NOT EXISTS idx_files_missing    ON files(is_missing);
CREATE INDEX IF NOT EXISTS idx_files_folder     ON files(folder_path);
CREATE INDEX IF NOT EXISTS idx_files_folder_visible ON files(folder_path) WHERE is_missing = 0;
CREATE INDEX IF NOT EXISTS idx_files_filesize_visible ON files(file_size DESC, id DESC) WHERE is_missing = 0;
CREATE INDEX IF NOT EXISTS idx_files_ingested_visible ON files(ingested_at DESC, id DESC) WHERE is_missing = 0;
-- Visible-only, so mime:, type: and ai: don't fall back on idx_files_missing.
CREATE INDEX IF NOT EXISTS idx_files_file_type_visible   ON files(file_type)   WHERE is_missing = 0;
CREATE INDEX IF NOT EXISTS idx_files_source_type_visible ON files(source_type) WHERE is_missing = 0;
CREATE INDEX IF NOT EXISTS idx_file_paths_file ON file_paths(file_id);
-- Aliases are a small slice of file_paths; alias walks seek here, not scan.
CREATE INDEX IF NOT EXISTS idx_file_paths_aliases ON file_paths(file_id) WHERE is_canonical = 0;
CREATE INDEX IF NOT EXISTS idx_sd_metadata_genhash      ON sd_metadata(generation_hash)      WHERE generation_hash IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_comfyui_metadata_genhash ON comfyui_metadata(generation_hash) WHERE generation_hash IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_sd_metadata_seed         ON sd_metadata(seed)                 WHERE seed IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_comfyui_metadata_seed    ON comfyui_metadata(seed)            WHERE seed IS NOT NULL;
-- NOCASE so a lowercase comfyui: query seeks the stored CamelCase term.
CREATE INDEX IF NOT EXISTS idx_comfyui_terms_term ON comfyui_terms(term COLLATE NOCASE, file_id);
CREATE INDEX IF NOT EXISTS idx_tag_distinct_pairs_b    ON tag_distinct_pairs(b_tag_id, a_tag_id);
CREATE INDEX IF NOT EXISTS idx_file_lookups_due        ON file_lookups(backend, next_due_at);
-- Keeps the reconcile sweep proportional to in-flight rows, not the table.
CREATE INDEX IF NOT EXISTS idx_file_lookups_inflight   ON file_lookups(queued_at) WHERE queued_at IS NOT NULL;

-- Book side table: one row per book file, keyed by files.id. The images row
-- keeps file facts (path, hash, size, type); this keeps bibliographic facts.
CREATE TABLE IF NOT EXISTS book_metadata (
    file_id     INTEGER PRIMARY KEY REFERENCES files(id) ON DELETE CASCADE,
    title        TEXT NOT NULL DEFAULT '',
    author       TEXT NOT NULL DEFAULT '',
    book_type    TEXT NOT NULL DEFAULT '',
    year         TEXT NOT NULL DEFAULT '',
    series       TEXT NOT NULL DEFAULT '',
    series_index TEXT NOT NULL DEFAULT '',
    language     TEXT NOT NULL DEFAULT '',
    summary      TEXT NOT NULL DEFAULT '',
    rating       TEXT NOT NULL DEFAULT '',
    warnings     TEXT NOT NULL DEFAULT '',
    category     TEXT NOT NULL DEFAULT '',
    status       TEXT NOT NULL DEFAULT '',
    words        INTEGER NOT NULL DEFAULT 0,
    characters   INTEGER NOT NULL DEFAULT 0,
    chapters     TEXT NOT NULL DEFAULT '',
    kudos        INTEGER NOT NULL DEFAULT 0,
    hits         INTEGER NOT NULL DEFAULT 0,
    bookmarks    INTEGER NOT NULL DEFAULT 0,
    comments     INTEGER NOT NULL DEFAULT 0,
    published    TEXT NOT NULL DEFAULT '',
    updated      TEXT NOT NULL DEFAULT '',
    source       TEXT NOT NULL DEFAULT '',
    extra        TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS pdf_ocr_pages (
    file_id   INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    page       INTEGER NOT NULL,
    lang       TEXT NOT NULL DEFAULT '',
    text       TEXT NOT NULL DEFAULT '',
    boxes      TEXT NOT NULL DEFAULT '[]',
    blocks     TEXT NOT NULL DEFAULT '[]',
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now')),
    PRIMARY KEY (file_id, page)
);
CREATE TABLE IF NOT EXISTS book_history (
    file_id  INTEGER PRIMARY KEY REFERENCES files(id) ON DELETE CASCADE,
    opened_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now'))
);

CREATE TABLE IF NOT EXISTS book_progress (
    file_id     INTEGER PRIMARY KEY REFERENCES files(id) ON DELETE CASCADE,
    locator_type TEXT NOT NULL,
    locator      TEXT NOT NULL,
    percent      REAL NOT NULL DEFAULT 0,
    updated_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now'))
);

CREATE TABLE IF NOT EXISTS book_bookmarks (
    id           INTEGER PRIMARY KEY,
    file_id     INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    locator_type TEXT NOT NULL,
    locator      TEXT NOT NULL,
    note         TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now'))
);

CREATE TABLE IF NOT EXISTS collections (
    id             INTEGER PRIMARY KEY,
    name           TEXT NOT NULL UNIQUE COLLATE NOCASE,
    description    TEXT NOT NULL DEFAULT '',
    cover_file_id INTEGER REFERENCES files(id) ON DELETE SET NULL,
    position       INTEGER NOT NULL DEFAULT 0,
    created_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now'))
);

CREATE TABLE IF NOT EXISTS collection_works (
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    file_id      INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    position      INTEGER,
    PRIMARY KEY (collection_id, file_id)
);

CREATE TABLE IF NOT EXISTS work_reviews (
    id           INTEGER PRIMARY KEY,
    file_id     INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    rating       INTEGER NOT NULL DEFAULT 0,
    body         TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now')),
    updated_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now'))
);

CREATE INDEX IF NOT EXISTS idx_book_metadata_title   ON book_metadata(title);
CREATE INDEX IF NOT EXISTS idx_book_bookmarks_file  ON book_bookmarks(file_id);

CREATE TABLE IF NOT EXISTS book_annotations (
    id           INTEGER PRIMARY KEY,
    file_id     INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    locator_type TEXT NOT NULL,
    locator      TEXT NOT NULL,
    quote        TEXT NOT NULL DEFAULT '',
    note         TEXT NOT NULL DEFAULT '',
    color        TEXT NOT NULL DEFAULT '#ffd54f',
    created_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_book_annotations_file ON book_annotations(file_id);
CREATE INDEX IF NOT EXISTS idx_work_reviews_image     ON work_reviews(file_id);
CREATE INDEX IF NOT EXISTS idx_collection_works_image ON collection_works(file_id);

-- Work / Edition / File model. A Work is the book object; an Edition is one
-- language of it; a File is one concrete format/copy (an images row). The
-- primary file carries work metadata and tags for now.
CREATE TABLE IF NOT EXISTS works (
    id                INTEGER PRIMARY KEY,
    uid               TEXT    NOT NULL UNIQUE,
    -- NULL only while a deletion promotes another file.
    primary_file_id   INTEGER UNIQUE REFERENCES files(id) ON DELETE SET NULL,
    original_language TEXT    NOT NULL DEFAULT '',
    created_at        TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at        TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS editions (
    id            INTEGER PRIMARY KEY,
    uid           TEXT    NOT NULL UNIQUE,
    work_id       INTEGER NOT NULL REFERENCES works(id) ON DELETE CASCADE,
    language      TEXT    NOT NULL DEFAULT '',
    title_override TEXT   NOT NULL DEFAULT '',
    author_override TEXT  NOT NULL DEFAULT '',
    translator    TEXT    NOT NULL DEFAULT '',
    publisher     TEXT    NOT NULL DEFAULT '',
    year          TEXT    NOT NULL DEFAULT '',
    isbn          TEXT    NOT NULL DEFAULT '',
    is_original   INTEGER NOT NULL DEFAULT 0,
    position      INTEGER NOT NULL DEFAULT 0,
    created_at    TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at    TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    UNIQUE(work_id, language)
);

CREATE TABLE IF NOT EXISTS work_files (
    file_id           INTEGER PRIMARY KEY REFERENCES files(id) ON DELETE CASCADE,
    work_id           INTEGER NOT NULL REFERENCES works(id) ON DELETE CASCADE,
    edition_id        INTEGER NOT NULL REFERENCES editions(id) ON DELETE CASCADE,
    is_primary        INTEGER NOT NULL DEFAULT 0,
    is_format_primary INTEGER NOT NULL DEFAULT 0,
    format            TEXT    NOT NULL DEFAULT '',
    words             INTEGER NOT NULL DEFAULT 0,
    characters        INTEGER NOT NULL DEFAULT 0,
    chapters          TEXT    NOT NULL DEFAULT '',
    created_at        TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_work_files_one_primary
    ON work_files(work_id) WHERE is_primary = 1;
CREATE UNIQUE INDEX IF NOT EXISTS idx_work_files_one_format_primary
    ON work_files(edition_id, format) WHERE is_format_primary = 1;
CREATE INDEX IF NOT EXISTS idx_work_files_work    ON work_files(work_id);
CREATE INDEX IF NOT EXISTS idx_work_files_edition ON work_files(edition_id);
CREATE INDEX IF NOT EXISTS idx_editions_work      ON editions(work_id);

CREATE TABLE IF NOT EXISTS edition_progress (
    edition_id   INTEGER PRIMARY KEY REFERENCES editions(id) ON DELETE CASCADE,
    last_file_id INTEGER REFERENCES files(id) ON DELETE SET NULL,
    percent      REAL    NOT NULL DEFAULT 0,
    finished     INTEGER NOT NULL DEFAULT 0,
    updated_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

-- Downloader history lives in the gallery database so exporting or importing
-- bookbooru.db carries it with the books and tags.
CREATE TABLE IF NOT EXISTS ao3_download_log (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    logged_at TEXT    NOT NULL,
    work_id   INTEGER NOT NULL,
    title     TEXT    NOT NULL DEFAULT '',
    format    TEXT    NOT NULL DEFAULT '',
    url       TEXT    NOT NULL DEFAULT '',
    chapters  TEXT    NOT NULL DEFAULT '',
    status    TEXT    NOT NULL DEFAULT '',
    summary   TEXT    NOT NULL DEFAULT '',
    error     TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_ao3_download_log_work ON ao3_download_log(work_id);

CREATE TABLE IF NOT EXISTS ao3_tag_sync_state (
    id    INTEGER PRIMARY KEY CHECK (id = 1),
    state TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS download_history_state (
    id    INTEGER PRIMARY KEY CHECK (id = 1),
    state TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS download_failures (
    key       TEXT PRIMARY KEY,
    failed_at TEXT NOT NULL,
    payload   TEXT NOT NULL
) WITHOUT ROWID;
