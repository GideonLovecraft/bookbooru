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

### Why reuse the existing file pipeline, but rename it

There is no book-domain reason for the name "image". It is a fork leftover from monbooru, and
keeping it would keep leaking into types, SQL, routes and documentation. In this task the
file table and its types are renamed:

- `images` → `files`; `models.Image` → `models.File`; `ImageID` → `FileID`.
- `image_paths` → `file_paths`.
- `book_progress` → `file_progress`, `book_bookmarks` → `file_bookmarks`,
  `book_annotations` → `file_annotations`, `book_history` → `file_history`; their `image_id`
  columns become `file_id`.
- Legacy image-only tables (`image_sources`, SD/Comfy metadata, image notes, lookups, relations)
  are not part of the book model and are removed with the legacy cleanup.
- The public API keeps `/api/v1/images*` as a compatibility alias for the loader/export
  contract; new docs and a `/api/v1/files*` alias describe them as files. The UI never says
  "image". OpenAPI cleanup remains last.

Why reuse the rows instead of a completely new file table: the pipeline already works on them —
watcher, sync, SHA uniqueness, sidecars, covers/thumbnails, OCR cache, readers, TTS/OCR,
conversion, export/import. This is a rename plus the work/edition link, not a rewrite of the file
pipeline. Existing IDs stay valid for `/read/{id}` and API consumers.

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

The link table and file facts. `files` is the renamed `images` table.

- `file_id` primary key → `files(id)` on delete cascade
- `work_id` → `works(id)`
- `edition_id` → `editions(id)`
- `is_primary` — default file for the work (cover, "Read")
- `is_format_primary` — default file for this edition+format
- `words`, `characters`, `chapters` — facts that used to live in `book_metadata` and are
  inherently per-file
- `created_at`

Partial unique indexes:

- one `is_primary = 1` per `work_id`;
- one `is_format_primary = 1` per `(edition_id, files.file_type)`.

Invariants:

- every file row belongs to exactly one work and one edition;
- a file row belongs to at most one work;
- one file can be primary for its work and/or its format;
- ghost books remain file rows with `is_ghost = 1`; they are placeholder files in an edition.
  Attaching a real file fills that row, preserving the ID. This keeps existing ghost workflows.

### 3.4 Tag system — first-class, not simplified

Bookbooru is a booru; the tag system is the main way to browse and filter books. It is not
being replaced by metadata fields. The item that carries tags changes from File to **Work**;
the tag machinery stays.

The tag object is unchanged: tags, categories/colors, aliases, implications, tag notes,
distinct pairs, source/auto/stale flags, global tags, tag rules, reject lists, merge/rename,
batch category/alias/imply/clean/distinct, tag detail and usage pages, suggestions, and
recalc/unused/reset maintenance. All of it operates on works.

- **Ownership:** file tags (`image_tags`) move to `work_tags` (same columns: source, auto,
  implied, stale, confidence). `image_tag_sources` becomes `work_tag_sources`.
- **Work tags are the single user-facing tag set.** Every file of a work shares it. Merging
  works unions tags (same tag IDs and categories; conflicts cannot duplicate a tag).
- **All tag-facing routes operate on works:**
  - `/books/{id}/tags` and `/images/{id}/tags` (alias) resolve file → work;
  - add/remove user/auto/source/stale/category tags affect the work;
  - batch tag/strip/autotag on selected library items applies to the selected works;
  - tag detail, tag usage, tag sidebar/facets and search counts count works, not files;
  - tag rename/merge/alias/implication/notes/reject/global-tag operations keep their current
    behavior, now with work memberships.
- **Format tags** (`epub`, `pdf`, `fb2`, `html`, general category) and **language tags**
  (language category) are still real, visible, clickable tags in the booru system:
  - the work has the union of its files' formats and its editions' languages;
  - clicking `pdf` finds every work that has a PDF, even if the work also has EPUB;
  - clicking `language:ru` finds works with a Russian edition;
  - they are derived on every file/edition change; a work with another PDF keeps `pdf`;
  - they are not stored in sidecars and old `fb2`-style rows are never trusted over the files;
  - they are system-managed names: manual adds of a stale format tag are removed by sync;
    rename/delete/merge of a reserved format/language tag is blocked or immediately re-derived
    so the index cannot drift. Aliases and implications elsewhere still go through the normal
    tag service.
- **`bookGenerateTags` becomes work-level:** author, series, booktype, status, rating, year,
  original/language set, and format set. It removes stale known format/language tags and adds
  the current set. Bulk Generate tags on selected works does the same for every selected work.
- **Tagger / Phase 2 auto-tagger:** works are the tagged items. Derived format/language tags are
  system-owned and are not overwritten by tagger results.
- **Migration:** copy old file-tag rows into `work_tags`; preserve tag IDs, categories, aliases,
  implications, notes, rules, and source attributions; recompute usage counts per work;
  deduplicate collisions. Tag edits before migration are never lost.

Why work-level tags: a booru tag index only works if one item has one tag set. If each format
were tagged separately, `pdf` and `epub` copies of the same book would split tag counts, tag
detail pages, sidebar facets, saved searches and autotag results; the same book would appear
multiple times under every tag. Deriving format/language tags at work level keeps the booru
filtering power while keeping "one book = one entry".

If you later want file-specific tags (e.g., a tag that applies only to the scanned PDF), that is
a separate **file tag** layer on top of work tags; it is not in this task. Say now if you need
it, because it changes search semantics.

### 3.5 Shelves, collections, reviews

- `image_collections` → `work_shelves`; same shelf names.
- `collection_items` → `collection_works`; collection covers point at a work/file as today.
- `book_reviews` → `work_reviews`; reviews from merged works are combined.
- `shelves` name table stays.
- `files.series` mirror logic moves to the work; remove file-level duplicate membership.

### 3.6 Reading state

Keep exact locators per file, because CFI/page/scroll positions cannot be translated between
formats:

- `file_progress` (renamed from `book_progress`) — keyed by `file_id`.
- `file_bookmarks`, `file_annotations` — keyed by file; annotations are format-specific.
- `file_history` (renamed from `book_history`) — keyed by file; `opened_at`.
- New `edition_progress`:
  - `edition_id` primary key
  - `last_file_id`, `percent`, `finished`, `updated_at`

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
  relation API routes, the old `/duplicates` page (`handlers_duplicates*`, `duplicates.html`),
  and its tables (`dup_groups*`, `alt_groups*`, `version_edges`, `derivative_edges`,
  `not_related_pairs`, `relation_session`, `potential_relation_pairs`, relation/tag-pair queue
  tables). Duplicate handling becomes Merge works + exact-hash dedupe.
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

- replace the file's bytes/type/path in the same `files` row/work_file;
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
- Public API: existing `/api/v1/images*` stays a file-level compatibility alias and gains
  work/edition fields so existing consumers do not break; add `/api/v1/files*` as the clear
  name. Add work endpoints only when the loader/dashboard needs them; do not force a big API
  rewrite into this task.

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
- Selection is over works. Tag sidebar facets, tag pages and tag search all count works.
- Tags remain the primary browse/filter tool: tag chips, tag sidebar, tag detail, aliases,
  implications, tag rules, saved searches, tag categories and batch tag operations all target
  works. A work tagged `pdf` appears once under `pdf`.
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

### 6.5 Daily use: open, delete, language, duplicates

**Opening the right file and language**

- A library card opens the **Work page**; it does not guess a format.
- The work page shows:
  - language/edition selector: `English (original)`, `Русский`, plus edition labels when there
    are two same-language versions;
  - under the selected edition, one row per format: `EPUB · 42% · Read`, `PDF · Read`,
    `FB2 · Read`;
  - the primary button is labelled with what it will open, e.g.
    `Continue · Russian EPUB · 42%`; if nothing was read yet:
    `Read · English EPUB`.
- Each format row has its own **Read** button. Clicking it opens exactly that file.
  The work remembers the last language/format you opened; the reader header shows
  `Work title · Русский · EPUB`; closing the reader returns to the work page with that language
  selected.
- Per edition, the preferred format is the primary file (usually EPUB, then PDF, then FB2, then
  HTML; configurable with "Set primary"). "Continue" uses the last-read file, not a guess.
- Same-language editions: if two Russian editions exist (different translator/annotated), the
  edition selector shows their labels; newest/last-read is remembered, not arbitrarily merged.

**Deleting one unneeded file**

- On the work page, each file row has **Remove file**. Confirmation names the file and says
  what remains, e.g. `Remove The Blade Itself (PDF)? The work keeps EPUB.`
- Removing a file removes only that file's row and bytes from the library; the work, its other
  formats, tags, shelves, reviews and progress stay. Format/language tags re-derive; if the
  removed file was the primary/cover, the next file becomes primary.
- If it is the **last file** in the work, the dialog offers:
  - **Keep work as ghost** (recommended default) — metadata/tags/reviews remain; attach a file
    later;
  - **Delete work** — removes the work and all its files.
- **Delete work** always removes all editions/files after confirmation.
- Recommended bytes handling: move removed files to `data/trash/removed/<fileID>/` (the same
  recoverable mechanism conversion already uses), so a misclick does not destroy the only PDF.
  If you want Remove to be an immediate permanent unlink like today's Delete, say so.
- Removing one file is not a "duplicate cleanup" operation; duplicates are handled by merge
  (below) or by simply removing the unneeded copy.

**Language at ingest**

- Language is an **Edition** field, not a hand-maintained tag.
- At ingest the parser extracts what the file actually says:
  - EPUB: `dc:language` from the OPF;
  - FB2: `<lang>`;
  - HTML: `<html lang>` / language meta;
  - PDF: usually nothing; use sidecar `language` if present, otherwise empty and editable.
- New work: the first file's language seeds the edition language and `original_language`.
- Adding a file to an existing work: if the edition language is empty, fill it from the file;
  if it is already set and the file disagrees, ask whether to attach to the current edition or
  create a new edition for that language. Never silently overwrite a set language.
- Language tags (`language:en`, etc.) are derived from editions; you never add them by hand.
  You can correct an edition's language manually on the work page (especially PDFs).
- **Same book in another language is linked manually.** There is no reliable automatic
  translation matcher: title and author change with translation/transliteration. The flow is:
  import the translation as its own book; on the work page use **Add edition** or select both
  works in the library and **Merge works**; different languages become separate editions under
  one work. Suggestions by author/series/ISBN may be shown, but nothing merges without
  confirmation. Since there are few translations, manual is the correct default.

**Duplicates**

- Exact same bytes: `sha256` stays unique. Re-ingesting the same file resolves to the existing
  file; the UI offers to move/attach it, not create a second copy.
- Same book, different files: **Merge works** is the duplicates UI. Select the rows in the
  library (or open the merge picker on a work) and merge:
  - same language → formats under one edition;
  - different language → editions under one work.
- The merge dialog shows normalized title/author, series/index, ISBN, file hashes, languages
  and formats side by side, with the resulting editions/formats preview. Nothing is automatic.
- The old `/duplicates` page and its relation handlers are removed with the image relation
  stack; there will not be a second "duplicates" surface. The merge picker optionally shows
  suggestions from title+author+ISBN, but the user confirms each merge.
- If two copies of the same format are genuinely wanted (e.g., original scan and cleaned copy),
  keep both files in the edition, one marked primary; otherwise remove the unneeded file.

## 7. Migration

Migration is one-time, transactional, and backed up. It runs in `internal/db` before the
watcher starts.

### 7.1 Steps

1. Back up the SQLite DB and record schema version. Take a copy of sidecars if desired.
2. Rename the file tables/columns and update code/SQL: `images` → `files`, `image_paths` →
   `file_paths`, `book_progress` → `file_progress`, `book_bookmarks` → `file_bookmarks`,
   `book_annotations` → `file_annotations`, `book_history` → `file_history`; `image_id` →
   `file_id`. Keep the HTTP `/api/v1/images` alias. Create the new work tables and indexes.
3. For every existing book/ghost file row (`MediaKind == "book"` or `is_ghost = 1`):
   - create one work (UUID, metadata from `book_metadata`; fallback filename/title);
   - create one original edition (language from metadata; UID);
   - insert work_file (`is_primary = 1`, `is_format_primary = 1`; words/chars/chapters moved);
   - copy old file tags → `work_tags`; move source attributions to `work_tag_sources`;
     preserve tag IDs, aliases, implications, notes, rules, distinct pairs, global-tag state;
   - copy `image_collections` → `work_shelves`; `collection_items` → `collection_works`;
   - copy `book_reviews` → `work_reviews`;
   - leave progress/bookmarks/annotations/history on the file (`file_progress`,
     `file_bookmarks`, `file_annotations`, `file_history`);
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

- Rename `images`/`Image`/file-scoped tables to the file vocabulary; keep `/api/v1/images` as
  an alias; update SQL and tests.
- New tables, migration, sidecar identity.
- New `internal/works` (or `internal/catalog`) package: types, reads, work page data, tag sync,
  edition progress.
- Tag service moves to work IDs; rewrite tag routes/handlers and search/tag-sidebar/tag-detail
  queries to work membership; keep the full tag feature set and its tests.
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

Tag system:
- existing tag IDs, categories, aliases, implications, notes, rules, reject lists and global
  tags survive migration;
- tag search, `tag:` filters, negated tags, sidebar facets, saved searches and tag detail pages
  return each work once;
- adding/removing/renaming/merging tags, batch tag/strip/category/alias/imply/clean/distinct,
  tag rules, tag notes, tag suggestions and tag maintenance all operate on works;
- `pdf`/`epub`/language filters match works with that format/edition; tag counts equal work
  counts; derived format/language tags cannot be manually removed while a matching file/edition
  exists;
- batch Generate tags on works removes stale format/language tags and keeps formats present on
  other files;
- Phase 2 tagger, when enabled, applies to works and does not overwrite system-derived tags.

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
   Also **rename the file layer**: `images` → `files`, `Image` → `File`; "image" is fork
   vocabulary with no book meaning. Legacy `/api/v1/images` stays as an alias only.
   **Tag system stays first-class**: the tagged item is the Work; all tag features (categories,
   aliases, implications, notes, rules, global tags, batch ops, tag detail/sidebar/search,
   autotag) remain. Format/language tags are real derived work tags, not hidden metadata.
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
11. **Remove file → recoverable trash**; last file prompts Keep as ghost (default) or Delete
    work. Recommended; permanent unlink available only via Delete work/empty trash.
12. **Language from file metadata; manual translation linking**; manual Merge works replaces the
    old duplicates page. Recommended.

Open questions for you before Phase 1:

- Does "books in both languages together" mean only catalog/reading-together (this plan), or
  do you expect parallel side-by-side reading in the same task?
- Are same-language multiple editions (different translator/annotated/revised) needed now, or
  only one edition per language? (Plan supports them with an edition label; UI can hide the
  label until needed.)
- Remove file: recoverable trash (recommended) or permanent delete like today?
- Do you need file-specific tags (e.g. a tag that applies only to the scanned PDF), or is
  work-level tagging with derived format/language tags enough? Plan default: work-level only.
- Is it acceptable to drop the dormant image relation data and `/duplicates` page after backup,
  with no migration?
- Should the work page route be `/works/{id}` with redirects, or do you want to keep
  `/books/{id}` as the visible canonical URL?
