# Plan: Work / Edition / File model

Status: plan for review. Covers **multiformat books**, **bilingual books**, and **relations
rework** as one task.

## 1. What we are building

Replace the current "one book row = one book file" model with three levels:

| Level | Meaning | Examples |
|---|---|---|
| **Work** | The book as an intellectual work. One author/title identity. | *The Blade Itself*; *Великая Ордалия* |
| **Edition** | One language/version of the work. A translation is another edition. | English 2006 original; Russian 2014 translation; English revised edition |
| **File** | One concrete format file in an edition. | EPUB, PDF, FB2, HTML |

Consequences:

- **Multiformat:** one Work has one English Edition with EPUB + PDF + FB2 files. The library
  shows one book, not three.
- **Bilingual:** one Work has an English Edition and a Russian Edition. The original is marked
  as the original edition; translations sit beside it under the same Work.
- **Relations:** formats and translations become structure, not relation edges. The old
  image-pair graph is retired; only real work-to-work links (adaptation, derivative, related)
  remain.

These are the same task because all three need the same missing layer: an identity above the
file. Doing formats alone would force a second migration for translations. Doing relations
alone would keep the wrong unit of identity.

## 2. Why this model

Today one `images` row is simultaneously:

- the file record (path, hash, format, watcher state),
- the catalog record (title, author, series, status, tags, shelves, reviews),
- the reading record (progress, bookmarks, annotations).

That was fine while one file was one book. It breaks as soon as:

- the same book exists as EPUB and PDF — duplicate catalog entries, duplicated tags, shelves
  and reviews, split progress;
- the original and translation exist — two unrelated entries even though they are one work;
- a file is converted or replaced — its identity changes and tags/sidecars need hand patching;
- relations need to say "same book, different format" — the relation graph only knows pairs of
  image IDs, and old `duplicate`/`alternate`/`version`/`derivative` categories become ambiguous.

The proposed split is the standard bibliographic shape (work → expression/edition →
manifestation/file), simplified. Each concern gets one owner:

- Work owns identity, catalog metadata, tags, shelves, reviews, status/rating.
- Edition owns language, translation/edition metadata, and per-language reading summary.
- File owns bytes, format, hashes, paths, cover candidate, OCR cache, annotations and exact
  reading locator.

Why keep `images` as the File row instead of building a new file table:

- The existing pipeline already works on image rows: watcher, sync, SHA uniqueness, sidecars,
  cover/thumbnail generation, PDF OCR cache, EPUB/PDF/FB2/HTML readers, TTS/OCR, conversion,
  export/import, API. Reusing it avoids rewriting all of that at once.
- Existing IDs stay valid for `/read/{id}`, API consumers, and file paths.
- `images` becomes the implementation of File; the UI stops calling it "image".

## 3. Data model

New tables. Names are working names; details can change during implementation, but ownership
must not.

### 3.1 `works`

One row per book work:

- `id` integer primary key
- `uid` text unique — stable UUID for sidecars, export/import, loader
- `title`, `original_title`
- `author` (display), `author_sort`
- `series`, `series_index`
- `year` (first publication), `published`, `updated`
- `book_type`, `status`, `rating`, `summary`, `warnings`, `category`
- `original_language`
- AO3/loader fields currently on book metadata: `kudos`, `hits`, `bookmarks`, `comments`,
  `source`, `extra`
- `created_at`, `updated_at`

Work-level tags, shelves and reviews move here.

### 3.2 `editions`

One row per language/version:

- `id` integer primary key
- `uid` text unique
- `work_id` → `works(id)` on delete cascade
- `language` — empty if unknown
- `title_override`, `author_override` — translation title/transliterated author; empty means
  inherit from work
- `translator`, `publisher`, `year`, `isbn`
- `edition_label` — e.g. "2nd edition", translator name, "annotated"
- `is_original` — exactly one original edition per work should be marked once language is known
- `position` — display order on the work page
- `created_at`, `updated_at`

Editions can share a language if they are genuinely different versions (different translator,
annotated, revised). The label distinguishes them.

### 3.3 `work_files`

The link table and file facts. `images` stays the file table.

- `image_id` primary key → `images(id)` on delete cascade
- `work_id` → `works(id)`
- `edition_id` → `editions(id)`
- `is_primary` — default file for the work (cover, "Read")
- `is_format_primary` — default file for this edition+format
- `words`, `characters`, `chapters` — facts that used to live in `book_metadata` and are
  inherently per-file
- `created_at`

Partial unique indexes:

- one `is_primary = 1` per `work_id`;
- one `is_format_primary = 1` per `(edition_id, images.file_type)`.

Invariants:

- every non-legacy book/image row belongs to exactly one work and one edition;
- a file row belongs to at most one work;
- one file can be primary for its work and/or its format;
- ghost books remain image rows with `is_ghost = 1`; they are placeholder files in an edition.
  Attaching a real file fills that row, preserving the ID. This keeps existing ghost workflows.

### 3.4 Tags

- Move tag ownership from `image_tags` to `work_tags` (same columns: source, auto, implied,
  stale, confidence).
- Work tags are the single user-facing tag set for the book. Merging works unions the tag sets.
- **Format tags** (`epub`, `pdf`, `fb2`, `html`) are derived: the work has the union of formats
  of its files. They are not stored in sidecars and not permanently trusted from old rows.
- **Language tags** are derived from the editions' languages (plus the work's original
  language); they are not stored in sidecars.
- The names `epub`, `pdf`, `fb2`, `html` are reserved as format tags. Manual additions are
  normalized by the same sync; a work with another PDF keeps `pdf`.
- `bookGenerateTags` becomes work-level: author, series, booktype, status, rating, year,
  language(s), format(s). It removes stale known format/language tags and adds the current set.
- Migration: copy every `image_tags` row to `work_tags`; deduplicate collisions.

Why work-level tags: one library entry must not show different tags per format. Derived
format/language tags preserve filtering without letting them drift.

### 3.5 Shelves, collections, reviews

- `image_collections` → `work_shelves` (or `work_collections`); same shelf names.
- `collection_items` → `collection_works`; collection covers point at a work/file as today.
- `book_reviews` → `work_reviews`; reviews from merged works are combined.
- `shelves` name table stays.
- `images.series` mirror logic moves to the work; remove image-level duplicate membership.

### 3.6 Reading state

Keep exact locators per file, because CFI/page/scroll positions cannot be translated between
formats:

- `book_progress` — stays keyed by `image_id` (file).
- `book_bookmarks`, `book_annotations` — stay keyed by file; annotations are format-specific.
- `book_history` — stays keyed by file; `opened_at`.
- New `edition_progress`:
  - `edition_id` primary key
  - `last_image_id`, `percent`, `finished`, `updated_at`

The work page shows progress **per edition/language**, using the last read file's percent; the
format list shows each file's own percent. "Continue" opens the last-read file; if none, the
primary file.

Why not one progress value per work: an EPUB CFI is meaningless in a PDF. A shared percent
would be a guess and would lie about resume position. The plan does not invent cross-format
position mapping; it keeps exact per-file resume and an honest edition summary. Finished state
can be explicit per edition later.

### 3.7 Work-to-work links

New, optional, small table `work_links`:

- `id`, `a_work_id`, `b_work_id`, `kind` (`related`, `adaptation`, `derivative`), `note`,
  `created_at`

Not in the first migration unless cheap. Existing "same author / same series / same year"
sections on the book page are metadata-derived and need no link table. Formats and translations
never use `work_links`; they are structural.

## 4. Relations rework

### 4.1 What the old stack does

`internal/relations` is an image-pair graph: duplicate/alternate groups, version chains,
derivative edges, not-related pairs, pHash BK-tree and tag-pair candidate queues, plus a review
session. Its UI routes are already gone; the service, handlers and tables are dormant.

### 4.2 Disposition

- **Delete** the old image relation stack: `internal/relations`, relation handlers/templates,
  relation API routes, and its tables (`dup_groups*`, `alt_groups*`, `version_edges`,
  `derivative_edges`, `not_related_pairs`, `relation_session`, `potential_relation_pairs`,
  relation/tag-pair queue tables).
- **Do not migrate** old relation edges. They describe image pairs and have no reliable
  work-level meaning; the routes are already unreachable. Back up the DB first; drop the tables
  in the final cleanup step of this task, after the work model is stable.
- **Keep** `internal/tagger` and workers for Phase 2. They are not relations and are not
  deleted.
- Replace the useful remainder with:
  - structural formats/translations (Work/Edition/File);
  - metadata-derived same author/series/year;
  - optional manual `work_links` for adaptation/derivative/related;
  - duplicate detection for files: same SHA means same row (existing unique rule); same work
    duplicates are merged, not queued.

Why: duplicate/alternate/version/derivative were approximation for "same book" before a work
identity existed. Once formats and translations are structural, only true cross-work
relationships remain, and those are simple links. Keeping the pair graph would duplicate the
new structure and preserve a second source of truth.

### 4.3 Merging as the single UI primitive

One operation covers both requirements:

**Merge works** — choose target work + source works:
- Same-language sources: their editions merge (or remain separate labelled editions if the user
  says they are different versions); files become formats.
- Different-language sources: files stay in separate editions under the target work.
- Tags, shelves and reviews union; progress remains with each file; edition summaries rebuild.
- Empty source works are removed only after a final preview; source entries are not silently
  destroyed.
- Preview before commit: show resulting work, editions, files, and what merges where.
- Undo in v1 = detach/ungroup before deleting sources; no full undo log required if the preview
  is clear.

This replaces separate "group formats" and "add translation" primitives. It also works from
the batch bar on selected works.

## 5. Sidecars, identity, sync, export

### 5.1 Sidecar identity

Extend the per-file sidecar (`<stem>.json`) with:

- `work_uid`, `edition_uid`
- `language` and edition fields (`translator`, `publisher`, `isbn`, `edition_label`,
  `is_original`)
- `tags`: work tags **excluding derived format/language tags**

The file's own format is already `file_type`; format tags are derived. This prevents the old
bug where a converted EPUB inherited a stale `fb2` tag from the sidecar.

On re-ingest/sync:

- known path/DB row wins for file identity;
- if sidecar carries `work_uid`/`edition_uid` matching an existing work/edition, attach there;
- unknown UID creates a new work/edition;
- no UID: create a new single-file work, as today.

Every file gets its work/edition UIDs written on migration and on metadata changes so a DB
rebuild, loader import or export can regroup files without guessing by title.

### 5.2 Conversion

FB2 → EPUB now happens inside an edition:

- replace the file's bytes/type/path in the same `images` row/work_file;
- preserve work, edition, tags, shelves, reviews, progress and bookings;
- recompute derived format tags as the **union** of all files in the work;
- rewrite the sidecar with work/edition UIDs and the EPUB format;
- if an EPUB already exists in that edition, ask before replacing it; never create a second
  silent work.

The existing immediate tag swap (`fb2` → `epub`) remains, but only removes `fb2` when no other
file in the work is still FB2. This is the multiformat-correct version of the current fix.

### 5.3 Export/import and loader

- DB/JSON/light export/import must include Works, Editions and WorkFiles. JSON export carries
  work/edition UIDs and metadata per file; import maps UIDs and recreates grouped works.
- Old exports without grouping import as single-file works (one work per book), exactly as now.
- Sidecar-first loader contract: `bookloader` can emit multiple files with the same `work_uid`
  (formats) or different editions with the same `work_uid` and distinct `edition_uid`
  (translations). Importer groups them.
- Public API: existing `/api/v1/images*` stays file-level and gains work/edition fields so
  existing consumers do not break. Add work endpoints only when the loader/dashboard needs
  them; do not force a big API rewrite into this task.

## 6. UI and routes

### 6.1 Canonical routes

- `/works/{workID}` — work page (new canonical book page).
- `/books/{fileID}` — compatibility: resolve file → work and redirect (or render the work
  page); old links/bookmarks keep working.
- `/read/{fileID}` — unchanged; the reader still reads one file.
- Reader Escape/close returns to the file's work page instead of a single book page.
- `/authors`, `/series`, `/` and search results list **works**, not files.
- `/books/{id}` currently used in links throughout the UI will be updated to `/works/{id}`
  where appropriate; redirects cover the rest.

### 6.2 Work page

- Cover, title, author, original language, series/year, status/rating.
- Primary action: **Continue** (last read file) or **Read** (primary file).
- **Editions & formats** section:
  - per language/edition: label, translator/publisher/year, original marker;
  - per file: format, size, words, progress, Read, Download, Set primary, Set cover,
    Convert (FB2), Remove file;
  - Add format / Add edition (opens the merge picker or file attach).
- Metadata/tags/shelves/reviews at work level.
- Related works: same author/series/year, manual links if implemented.
- Delete:
  - **Delete work** deletes all files (via existing trash/delete semantics) and the work;
  - **Remove file** only when the work has other files; last-file removal asks whether to keep
    the work as a ghost or delete the work.
- Ghost works remain creatable/editable; attaching fills the ghost file or adds a format.

### 6.3 Library and batch bar

- Library cards are works; a card shows badges such as "3 formats · 2 languages".
- Selection is over works.
- Batch bar gains **Merge works** (the single grouping primitive) and bulk **Generate tags**
  acts on works.
- Search/filter:
  - one result per work;
  - format filter matches if any file has that format;
  - language filter matches if any edition has that language;
  - tags/shelves filter works;
  - sort and pagination on works.

### 6.4 Bilingual reading

In scope: keep original and translations under one work; per-language editions; per-language
progress summary; choose language and format; remember last file per edition.
Out of scope in this task: side-by-side parallel text, sentence alignment, automatic
translation, synchronized scrolling. Those need a separate design and are not required to
"keep books together".

## 7. Migration

Migration is one-time, transactional, and backed up. It runs in `internal/db` before the
watcher starts.

### 7.1 Steps

1. Back up the SQLite DB and record schema version. Take a copy of sidecars if desired.
2. Create new tables and indexes.
3. For every existing book/ghost image row (`MediaKind == "book"` or `is_ghost = 1`):
   - create one work (UUID, metadata from `book_metadata`; fallback filename/title);
   - create one original edition (language from metadata; UID);
   - insert work_file (`is_primary = 1`, `is_format_primary = 1`; words/chars/chapters moved);
   - copy tags → `work_tags`;
   - copy `image_collections` → work shelves; `collection_items` → collection works;
   - copy `book_reviews` → `work_reviews`;
   - leave `book_progress`, `book_bookmarks`, `book_annotations`, `book_history` on the image;
   - seed `edition_progress` from existing progress.
4. Rewrite sidecars for book files with work/edition UIDs, edition fields, normalized tags
   (no derived format/language tags). Do this transactionally or via a resumable startup pass;
   a failure to write one sidecar must not corrupt the DB.
5. Validation:
   - count of migrated book rows == count of work_files;
   - every work has ≥1 edition and ≥1 file;
   - tags/shelves/reviews counts match where expected;
   - sample library opens; old `/books/{id}` redirects resolve.
6. Switch code reads to the new tables. Keep `book_metadata`, `image_collections`,
   `book_reviews` read-only until validation passes, then drop in the cleanup step. Do not
   dual-write: two sources of truth guarantee drift.

`book_metadata` fields split as:

- work: title, author, book_type, year, series, series_index, language→original_language,
  summary, rating, warnings, category, status, published, updated, source, extra, engagement
  counts;
- edition: language, year (initial copy of work year), original flag;
- file: words, characters, chapters.

### 7.2 Rollback

- Restore DB backup if migration validation fails.
- Because old tables are retained read-only through the implementation phase, a code rollback
  can still read them.
- File bytes are never rewritten by migration; only sidecars are updated. Sidecar backups can
  be restored if needed.

## 8. Implementation order

Each phase should leave the library usable; reader/TTS/OCR behavior stays file-level and must
not regress.

### Phase 0 — decisions and fixtures

- Confirm this plan and open decisions (section 11).
- Build migration fixtures: same book in 3 formats; original + translation; ghost; missing
  file; shared tags/shelves/reviews/progress; old converted FB2.
- Add backup/restore procedure for migration tests.

### Phase 1 — schema, migration, read-only work page

- New tables, migration, sidecar identity.
- New `internal/works` (or `internal/catalog`) package: types, reads, work page data, tag sync,
  edition progress.
- Single-file works render on `/works/{id}`; `/books/{id}` redirects; reader return path fixed.
- Library/search/tags/shelves/reviews read works; tags/shelves/reviews migrated.
- No merge UI yet; every work has one edition/file. Verify parity with today.

### Phase 2 — merge, formats, translations

- Merge works preview + commit; detach/ungroup; batch merge from selection.
- Edition/format selectors on work page; add format/translation; per-file progress/read.
- Derived format/language tags union; bulk/single Generate tags on works; conversion inside
  edition; cover/primary rules.
- Search/filter dedupe; language/format facets; authors/series pages show works.
- Ghost/attach; remove file; delete work.

### Phase 3 — relations cleanup and integration

- Delete `internal/relations`, handlers/templates/routes; drop relation tables after backup.
- Add `work_links` only if needed for adaptation/derivative/related.
- Verify tagger/workers untouched.
- Conversion, transfer, cover, delete, attach all work with grouped works.
- Export/import (DB/JSON/light) and loader UID grouping; API compatibility fields.
- Remove legacy `book_metadata`/image tag/shelf/review tables after a clean validation period.
- OpenAPI cleanup remains last, outside this task.

## 9. Testing and acceptance

Migration:
- old DB with 40+ EPUB/PDF books and ghost rows migrates with exact counts;
- every existing book opens from old URL and new URL;
- tags, shelves, reviews, progress preserved; sidecars carry UIDs;
- re-running migration is idempotent/safe.

Multiformat:
- EPUB+PDF+FB2 in one work → one library card and one work page, three format rows;
- reading each opens the correct file; progress stays per file; edition progress shows last;
- tags/shelves/reviews exist once on the work;
- format tags show the union; converting FB2→EPUB keeps `pdf` and `epub`, removes `fb2` only if
  no other FB2 file remains;
- bulk Generate tags does not remove formats present on other files;
- remove one file leaves others; delete work removes all;
- attach/merge then detach/ungroup preserves files and IDs.

Bilingual:
- English + Russian files → one work, two editions, both language tags;
- per-edition progress does not overwrite the other language;
- work page opens the chosen language/format; reader close returns to work;
- original edition marker is correct; title/author overrides and translator display;
- search filters by language and format.

Relations:
- no dead `/relations` handlers/templates/API references remain;
- old relation tables dropped only after backup;
- tagger/worker code still builds and starts;
- metadata-derived related books and optional work links work; no auto-merge.

Sync/loader/export:
- rename/move/rewrite of a file keeps its work/edition (watcher);
- delete+restore file reattaches by UID/sidecar;
- import two formats with same `work_uid` → one work; old export → separate works;
- conversion/transfer/ghost attach preserve grouping and sidecar UIDs.

Reader:
- existing TOC, zoom, footnote Backspace, TTS, OCR, PDF native text, bookmarks and annotations
  tests still pass; annotations remain per file and are not expected to move formats.

## 10. Non-goals

- No side-by-side bilingual reader, sentence alignment, synchronized scrolling, or automatic
  translation.
- No cross-format exact position mapping; progress is exact per file, summarized per edition.
- No automatic merging of works; no destructive grouping without preview.
- No full-text index or OCR text search.
- No loader/download implementation here; only the file/edition/work contract it will write.
- No OpenAPI cleanup in this task.
- No rewrite of TTS/OCR/model systems; they stay file-level.

## 11. Recommended defaults / decisions

1. **Work / Edition / File model** — approve. Alternative "just add `work_id` to images and
   keep tags on canonical image" rejected: tags/search/shelves/reviews still split and every
   query needs special cases.
2. **Work-level tags**, with format and language tags derived and reserved. Recommended.
3. **Per-file exact progress + per-edition summary**; no cross-format mapping. Recommended.
4. **One Merge works primitive** for both formats and translations, with preview. Recommended.
5. **Manual grouping first**; suggestions by normalized title/author/ISBN later. Recommended.
6. **Old relation stack deleted**, not reused; tables dropped after backup. Recommended.
7. **Bilingual v1 = together + per-language progress**; parallel reader later. Recommended.
8. **Last file removal** keeps the work as ghost unless the user chooses Delete work.
   Recommended (protects reviews/tags/identity).
9. **Sidecar carries work/edition UIDs**; loader/export grouping uses them. Required for
   reliable sync/import.
10. **Canonical `/works/{id}` + redirects from `/books/{fileID}`**; `/read/{fileID}` untouched.
    Recommended.

Open questions for you before Phase 1:

- Does "books in both languages together" mean only catalog/reading-together (this plan), or
  do you expect parallel side-by-side reading in the same task?
- Are same-language multiple editions (different translator/annotated/revised) needed now, or
  only one edition per language?
- Is it acceptable to drop the dormant image relation data after backup, with no migration?
- Should the work page route be `/works/{id}` with redirects, or do you want to keep
  `/books/{id}` as the visible canonical URL?
