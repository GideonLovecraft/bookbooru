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
- `is_original` — exactly one original edition per work should be marked once language is known
- `position` — display order on the work page
- `created_at`, `updated_at`

**One edition per language per work** in this task: unique `(work_id, language)` (empty
language is one "unknown language" edition). Multiple same-language editions (different
translator / annotated / revised) are deferred. If two files are the same language but
different bytes, they are **copies under that language edition**, not two editions. See 3.3.

### 3.3 `work_files`

The link table and file facts. `files` is the renamed `images` table.

- `file_id` primary key → `files(id)` on delete cascade
- `work_id` → `works(id)`
- `edition_id` → `editions(id)`
- `is_primary` — default file for the work (cover, "Read")
- `is_format_primary` — main file for this edition+format
- `words`, `characters`, `chapters` — facts that used to live in `book_metadata` and are
  inherently per-file
- `created_at`

Partial unique indexes:

- one `is_primary = 1` per `work_id`;
- one `is_format_primary = 1` per `(edition_id, files.file_type)`.

**Formats and copies:**

- Different format in the same edition (EPUB + PDF + FB2 + HTML) = format rows.
- Another file of the **same format** in the same edition = a **copy** of that format. One is
  the format's main file; the others are related copies. Each copy can be:
  - **Set as main** (becomes the file that Read opens for that format; optionally also the
    work's default via Set as default);
  - **Remove** (unlink from the work; the file stays as its own book);
  - **Delete file** (permanent delete from disk);
  - **kept as a related copy** (e.g., original scan + cleaned copy).
- Exact same bytes cannot be two rows (`sha256` unique); copies are different bytes.
- Same-language extra files of different formats are just formats, not copies.

Invariants:

- every file row belongs to exactly one work and one edition;
- a file row belongs to at most one work;
- one file can be primary for its work and/or its format;
- ghost books remain file rows with `is_ghost = 1`; they are placeholder files in an edition.
  Attaching a real file fills that row, preserving the ID. This keeps existing ghost workflows.

### 3.4 Tag system — first-class, not simplified

Bookbooru is a booru; the tag system is the main way to browse and filter books. It is not
being replaced by metadata fields. The **object** that carries tags changes from File to
**Work**: the Work is the entity (like an image post in a picture booru), and tags are assigned
to that entity. Files/editions are not separate tagged objects.

The tag object is unchanged: tags, categories/colors, aliases, implications, tag notes,
distinct pairs, source/auto/stale flags, global tags, tag rules, reject lists, merge/rename,
batch category/alias/imply/clean/distinct, tag detail and usage pages, suggestions, and
recalc/unused/reset maintenance. All of it operates on works.

- **Ownership:** file tags (`image_tags`) move to `work_tags` (same columns: source, auto,
  implied, stale, confidence). `image_tag_sources` becomes `work_tag_sources`.
- **Tags are assigned to the Work object.** Every file of a work is that same object, so the
  object has one tag set; files do not carry a second copy. Merging works unions tags (same tag
  IDs and categories; conflicts cannot duplicate a tag).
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

Why tags belong to the Work object: in a booru, tags are assigned to the object and searches
return objects. Here the book object has formats and languages under it; the files are not
independent catalog objects. If each format were tagged separately, `pdf` and `epub` copies of
the same book would split tag counts, tag detail pages, sidebar facets, saved searches and
autotag results, and the same book would appear multiple times under every tag. Deriving
format/language tags on the Work keeps the booru filtering power while keeping one book one
object.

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
- Same-language sources: files merge into the one edition for that language. Different formats
  become format rows; same-format files become main + copies (choose which is main).
- Different-language sources: each language becomes its edition under the target work. There is
  only one edition per language; same-language merges follow the rule above.
- Tags, shelves and reviews union; progress remains with each file; edition summaries rebuild.
- Empty source works are removed only after a final preview; source entries are not silently
  destroyed.
- Preview before commit: show resulting work, editions, files, and what merges where.
- Undo in v1 = Remove (unlink a file/edition) before deleting sources; no full undo log required if the preview
  is clear.

This replaces separate "group formats" and "add translation" primitives. It also works from
the batch bar on selected works.

## 5. Sidecars, identity, sync, export

### 5.1 Sidecar identity

Extend the per-file sidecar (`<stem>.json`) with:

- `work_uid`, `edition_uid`
- `language` and edition fields (`translator`, `publisher`, `isbn`, `is_original`)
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
- if an EPUB already exists in that edition, ask before replacing it (or keep the old one as a
  copy); never create a second silent work;
- the original FB2 is permanently removed after the EPUB is committed and validated — no
  recoverable trash copy (standing product decision).

The existing immediate tag swap (`fb2` → `epub`) remains, but only removes `fb2` when no other
file in the work is still FB2. This is the multiformat-correct version of the current fix.

### 5.3 Export/import and loader

- DB/JSON/light export/import must include Works, Editions and WorkFiles. JSON export carries
  work/edition UIDs and metadata per file; import maps UIDs and recreates grouped works.
- Older JSON exports (pre-v18) are refused with a clear error instead of silently losing
  sections; old databases still migrate in place.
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
  - one section per language edition: translator/publisher/year, original marker;
  - per format: Read, progress, main file, and a **Copies** sub-list if more than one file of
    that format exists;
  - each file: size, words, progress, Read, Download, Set as main, Set as default, Set cover,
    Convert (FB2), Remove (unlink from the book), Delete file;
  - Add format / Add edition (opens the merge picker or file attach). Same-language files go
    to the existing edition as formats/copies; a new language creates an edition.
- Metadata/tags/shelves/reviews at work level.
- Related works: same author/series/year, manual links if implemented.
- Delete:
  - **Delete work** permanently deletes all files and the work;
  - **Delete file** deletes that file permanently; if it was the last file, the work stays as a
    ghost;
  - **Remove** unlinks a copy/edition from the work without deleting the file; it becomes its
    own book.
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

In scope in this task: keep the original and translations under one work; one edition per
language; per-language progress summary; choose language and format; remember the last
file/format per edition.

Out of scope: side-by-side parallel text, sentence alignment, automatic translation,
synchronized scrolling. Side-by-side reading is recorded in the roadmap as **possible, late,
low priority**; it needs its own design. It is not required to "keep books together".

### 6.5 Daily use: open, remove vs delete, language, duplicates

**Opening the right file and language**

- A library card opens the **Work page**; it does not guess a format.
- The work page shows:
  - language/edition selector: e.g. `English (original)`, `Русский`; one entry per language;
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
- Same-language extra files are formats or copies in the same edition, not separate editions:
  same format = main + copies; different formats = format rows. The last-read file is
  remembered; nothing is arbitrarily merged.

**Remove (unlink) vs Delete (remove bytes)**

- **Remove** = unlink a copy/edition from the book. The file is **not deleted**; it becomes its
  own book (own work) with a copy of the book's metadata, tags, shelves and reviews. Use this
  when a file was attached to the wrong book or the relation should be undone.
- **Delete file** = permanently delete that file's bytes and row. Confirmation names the file:
  `Delete The Blade Itself (PDF)? This cannot be undone.` The work, its other formats, tags,
  shelves, reviews and progress stay. Format/language tags re-derive; if the deleted file was
  the primary/cover, the next file becomes primary.
- If it is the **last file**, Delete file deletes the bytes and keeps the work as a **ghost**
  (metadata/tags/reviews remain; attach a file later). Use **Delete book** to remove the work
  and all its files entirely.
- **Delete book** permanently deletes all editions/files and the work after confirmation.
- **Remove edition** unlinks a whole language edition from the work; its files stay together as
  a separate book.
- **No recoverable trash.** There is no trash folder, no undo, and no soft delete. **Delete
  file**, **Delete book** and conversion cleanup permanently unlink files from disk.
  Conversion stops keeping a recoverable copy of the original FB2: the original is removed
  permanently after the EPUB is committed and validated. **Remove** never touches bytes.
- Neither Remove nor Delete is a duplicate-cleanup operation; duplicates are handled by merge
  (below).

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
- Two same-format files in one edition are **copies**: one main, others related copies. Keep
  both only when genuinely wanted (original scan + cleaned copy); otherwise remove the copy or
  make the other one main. There is no second edition for the same language in this task.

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
   - create one original edition for that language (language from metadata; UID);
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
- re-adding a previously removed file attaches by UID/sidecar;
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

- **No recoverable trash or undo.** Delete file, Delete book and conversion cleanup are
  permanent; there is no trash folder or soft delete. Remove only unlinks from the work and does
  not delete bytes.
- **No full-text index/search** over book text or OCR text.
- No side-by-side bilingual reader, sentence alignment, synchronized scrolling, or automatic
  translation in this task (side-by-side is possible later, low priority).
- No cross-format exact position mapping; progress is exact per file, summarized per edition.
- No automatic merging of works; no destructive grouping without preview.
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
7. **Bilingual v1 = together + per-language progress**; side-by-side reader is possible later,
   low priority. Decided.
8. **One edition per language.** Extra same-language files are copies of that language edition:
   set one as main, remove a copy permanently, or keep it as a related copy. Multiple
   same-language editions are deferred. Decided.
9. **No recoverable trash.** Delete file, Delete book and conversion cleanup are permanent;
   no trash/undo. **Remove** unlinks a copy/edition from the work without deleting bytes.
   Deleting the last file keeps the work as a ghost; Delete book removes the work.
10. **Sidecar carries work/edition UIDs**; loader/export grouping uses them. Required for
    reliable sync/import.
11. **Canonical `/works/{id}` + redirects from `/books/{fileID}`**; `/read/{fileID}` untouched.
    Recommended.
12. **Language from file metadata; manual translation linking**; manual Merge works replaces the
    old duplicates page. Recommended.

Open questions for you before Phase 1:

- Do you need file-specific tags (e.g. a tag that applies only to the scanned PDF), or is
  work-level tagging with derived format/language tags enough? Plan default: work-level only.
- Is it acceptable to drop the dormant image relation data and `/duplicates` page after backup,
  with no migration?
- URL only (no behavior change): work page at `/works/{id}` with old `/books/{fileID}` links
  redirecting, or do you want `/books/...` to remain the visible address? See the URL note in
  the answer; recommended `/works/{id}`.


## 13. Implementation status (final pass)

- Work/Edition/File model, merge/ungroup, Remove vs Delete, per-language progress, relation-stack removal, sidecar UID grouping, export/import and Add format / merge preview are live on the demo.
- Physical vocabulary is file/work: `files`, `file_id`, `models.File`, `work_tags`, `work_shelves`, `work_reviews`, `collection_works`, `file_sources`, `file_annotations`, `file_lookups`, `file_tagger_runs`; JSON/export keys use the new names (export v17). `/api/v1/images*`, `/images*` routes remain compatibility aliases.
- Tags/shelves/reviews are **work-level in behaviour** (they live on the work's primary file and merge/detach move them with the work) but are intentionally **not** re-keyed to `works.id`; the full work-ID tag service was reverted as over-engineered. `tag:` is not a search keyword; use bare `epub` / `general:epub` / `language:ru`.
- OpenAPI reflects the current image-alias API and work/edition fields; relation endpoints removed.
- No recoverable trash and no full-text index; reader/TTS/OCR untouched.


### Relations follow-up (implemented)
- Metadata (author/series/year/type/status/rating) auto-generates work tags on ingest/edit through the existing alias-aware tag service; Related books, author and series pages now query the canonical tags; the work page shows `author:…`/`series:…` tag chips linking to the tag page for aliases/merge.
- Manual work-to-work links (`work_links`: adaptation/derivative/same universe) remain optional and not implemented; derived metadata relations cover author/series/year.
- File-level ownership: each file has its own filename; Rename / move is per file on the work page; batch library rename/move remains for selected default files.
