# bookbooru — monbooru fork plan

> **Current product identity:** Bookbooru is a **booru for books**. Tags,
> global tags, tag search/rules and the Booru-compatible API are core product
> surfaces, not image-era leftovers. See `AGENTS.md`; the Keep/Drop table in
> this early plan is not current authority for removing them.
> Full identity, bases, reference examples and history:
> [`docs/project-brief.md`](docs/project-brief.md).

Status: **early fork plan, kept for history.**
Upstream: `monbooru/monbooru` (Go, AGPL-3.0), kept as the `upstream` git remote. Our project is **bookbooru**.

## Decision

Fork monbooru as **bookbooru**. Keep its spine — Go single binary, embedded assets, htmx UI, one SQLite file per library, file watcher, SHA-256 identity, tag engine, search language, collections, inbox. Replace the media pipeline with books: EPUB, FB2, PDF, HTML. Add reader, progress, bookmarks, shelves. Drop images, video, AI taggers and every network service.

## Hard constraints

- One Go binary with embedded web assets. No Docker, no MariaDB/Postgres, no Redis, no Node build, no external service.
- One SQLite file per library. Books stay ordinary files in ordinary folders.
- Readers are static JS embedded in the binary: epub.js (BSD-3) and pdf.js (Apache-2.0). No separate frontend build.
- No ffmpeg. Covers are decoded and resized in Go (`golang.org/x/image/draw`, already a dependency).
- The loader/scraper is a separate optional repo, later. The library core never touches AO3.

## Engineering rule

Steal working implementations before writing any: npm/Go libraries, existing code from sibling projects, vendored with its license. Write only the glue. Do not reimplement a parser, renderer or viewer that a maintained library already provides. A fallback is kept only while it earns its maintenance.

**Book-only library:** ingest accepts EPUB, PDF, FB2 and HTML only; image/video/archive files are skipped. `POST /internal/cleanup/nonbooks` removes existing non-book DB rows from the active library without touching their files.

**Hard rule for this fork:** reuse the existing monbooru components before adding anything. The tag sidebar, tag add flow, reader bar/pager, jump dialog, keyboard handling and tag engine already exist — wire the book surfaces into them instead of building a parallel version. If a feature exists for images, adapt that code path first.

## Reference projects

- **monbooru** — the base: tags, tag engine, database, gallery, search, reader chrome. Copy/adapt this code.
- **BookLore** and **HomeBranch** — UI/functionality references. BookLore's **foliate-view** reader engine is vendored directly in `web/static/vendor/foliate/`; the repository is also used for reader layout, themes and annotation architecture. HomeBranch is a UI/feature reference for library, shelves, progress and annotations.
- Other projects are not UI/design references. Their **implementations** can still be used at the technical level when they solve a real function (parser, OCR, conversion, OPDS, metadata API), under the engineering rule: compatible license, vendored with attribution, glue only.

## Repo layout

```
<workspace>\
  bookbooru\     # our fork; git remote "upstream" -> monbooru/monbooru
  <library>\     # book files (not in git)
  DESIGN.md
```

The module is `bookbooru`, the command is `cmd/bookbooru`, the binary is `bookbooru.exe`, the config is `bookbooru.toml`, and the Go/template identifiers are rebranded. Rename the module to the GitHub path when the repo is published. The internal `images` table keeps its name in v1; the UI says "book".

## Keep / drop / add

| Keep | Drop | Add |
|---|---|---|
| Go binary + embedded assets | ffmpeg, video probing, hover previews | EPUB/FB2/PDF/HTML file types |
| htmx server-rendered UI | EXIF / SD / ComfyUI metadata | `book_metadata` side table |
| SQLite per library | ONNX tagger + monworker + tagger pool | readers (epub.js, pdf.js, FB2→HTML, HTML) |
| watcher, SHA-256, `image_paths` | monloader link, reverse lookup | progress, bookmarks, read state |
| tags: categories, aliases, implications, provenance | Hydrus/PTR global tags | shelf metadata + smart shelves |
| search parser, saved searches | booru-compatible API + clients | FTS5 (phase 5) |
| inbox, batch ops, REST API | image relations/duplicates/annotations | OPDS (later, optional) |
| collections membership, themes | image-specific plugin hooks | cover extraction + fallback covers |
| CBZ/manga reader (hidden bonus) | gallery import/export compat | |

## Data model

Reuse, don't rewrite, the tag tables: `tags`, `tag_categories`, `tag_implications`, `tag_notes`, `image_tags`. Provenance already fits: `image_tags.is_auto` + `tagger_name` carries `embedded`, `sidecar`, `manual`, `auto`; `is_implied` stays for implications.

`images` remains "one book file" (one row per file, SHA-256 identity; `image_paths` holds moves/aliases). Keep the name internally in v1; the UI says "book". Add:

```sql
ALTER TABLE images ADD COLUMN read_state TEXT NOT NULL DEFAULT 'unread'; -- unread|reading|read|dropped
ALTER TABLE images ADD COLUMN meta_mtime REAL NOT NULL DEFAULT 0;          -- max(file mtime, sidecar mtime)

CREATE TABLE book_metadata (
  image_id     INTEGER PRIMARY KEY REFERENCES images(id) ON DELETE CASCADE,
  title        TEXT NOT NULL DEFAULT '',
  author       TEXT NOT NULL DEFAULT '',
  series       TEXT NOT NULL DEFAULT '',
  series_index TEXT NOT NULL DEFAULT '',
  language     TEXT NOT NULL DEFAULT '',
  words        INTEGER NOT NULL DEFAULT 0,
  chapters     TEXT NOT NULL DEFAULT '',
  status       TEXT NOT NULL DEFAULT '',   -- complete|incomplete|unknown
  rating       TEXT NOT NULL DEFAULT '',   -- AO3 G/T/M/E or general
  summary      TEXT NOT NULL DEFAULT '',
  publisher    TEXT NOT NULL DEFAULT '',
  isbn         TEXT NOT NULL DEFAULT '',
  source       TEXT NOT NULL DEFAULT '',   -- AO3/FFN/other URL
  published    TEXT NOT NULL DEFAULT '',
  updated      TEXT NOT NULL DEFAULT '',
  extra        TEXT NOT NULL DEFAULT ''    -- raw JSON, format-specific leftovers
);

CREATE TABLE book_progress (
  image_id     INTEGER PRIMARY KEY REFERENCES images(id) ON DELETE CASCADE,
  locator_type TEXT NOT NULL,              -- cfi|page|scroll|chapter
  locator      TEXT NOT NULL,
  percent      REAL NOT NULL DEFAULT 0,
  updated_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now'))
);

CREATE TABLE book_bookmarks (
  id           INTEGER PRIMARY KEY,
  image_id     INTEGER NOT NULL REFERENCES images(id) ON DELETE CASCADE,
  locator_type TEXT NOT NULL,
  locator      TEXT NOT NULL,
  note         TEXT NOT NULL DEFAULT '',
  created_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now'))
);

CREATE TABLE collections (
  id             INTEGER PRIMARY KEY,
  name           TEXT NOT NULL UNIQUE COLLATE NOCASE,
  description    TEXT NOT NULL DEFAULT '',
  cover_image_id INTEGER REFERENCES images(id) ON DELETE SET NULL,
  position       INTEGER NOT NULL DEFAULT 0,
  created_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now'))
);

CREATE TABLE collection_items (
  collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
  image_id      INTEGER NOT NULL REFERENCES images(id) ON DELETE CASCADE,
  position      INTEGER,
  PRIMARY KEY (collection_id, image_id)
);

ALTER TABLE saved_searches ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0;
```

Migrate `image_collections` rows into `collections` + `collection_items` during bootstrap, then point queries at the new tables. Keep the old table until the migration is proven.

Tag categories to add as built-ins: `fandom`, `relationship`, `character`, `genre`, `warning`, `trope`. Keep `general`, `meta`, `rating`. Content rating stays a rating tag so the existing SFW-ceiling logic keeps working; AO3's G/T/M/E is stored in `book_metadata.rating`.

## Ingest

Existing pipeline (`hash.go` → `ingest.go` → `deriveFileFacts` → `thumbnail.go`) is the hook:

1. Add `models.FileTypes` entries: `epub` (`application/epub+zip`), `pdf` (`application/pdf`), `fb2` (`application/x-fictionbook+xml`), `html` (`text/html`). Add `MagicFileType`/`DetectFileType` signatures: EPUB `PK` + `mimetype`, PDF `%PDF`, FB2 XML root `<FictionBook`, HTML by extension + `<html`/`<!doctype`.
2. `deriveFileFacts` for book types calls `internal/book`:
   - EPUB: OPF `dc:title`, `dc:creator`, `dc:subject` → tags, `dc:description`, `dc:language`, `dc:date`, `dc:identifier` → source, cover from `properties="cover-image"` or `<meta name="cover">`.
   - FB2: `<description><title-info>` title, authors, genres, annotation, language, date; cover from `<coverpage>` + `<binary>`.
   - PDF: filename + sidecar; page count via the trailer/`/Count` (best effort); no cover render in Go.
   - HTML: `<title>`, `<meta name="author|description">`, `<h1>` fallback; sanitize on read.
3. Sidecar `<file>.json` next to the book: precedence **manual > sidecar > embedded > filename**. Tags union; scalars override. `meta_mtime` = max(file, sidecar). The watcher also reacts to `.json` changes by re-ingesting the sibling book.
4. Covers (`thumbnail.go` `generate`): EPUB/FB2 extract, decode, resize to 300px JPEG at `data/.../<id>.jpg`; PDF/HTML/no-cover get a generated **SVG** cover (title/author, deterministic color) served by a new route; PDF can later receive a real cover from the browser.
5. New books with no parsed title/author go to the inbox; parsed books land in the library. Inbox stays for triage.

## Reader

Route `/read/{id}` (web handler) with vendored `epub.min.js` / `pdf.min.js` + a small `reader.js`.

| Format | Renderer | Locator | Bookmarks |
|---|---|---|---|
| EPUB | epub.js, paginated | CFI | CFI + note |
| PDF | pdf.js | page number | page + note |
| FB2 | server → sanitized HTML | scroll anchor/percent | anchor + note |
| HTML | sanitized, sandboxed iframe | scroll anchor/percent | anchor + note |
| CBZ | existing manga reader | page | page |

- Progress written on `relocated`/scroll (throttled) to `book_progress`; read state flips to `reading` on open and `read` at ≥98%.
- Reader chrome: TOC, prev/next, font size/theme (EPUB/HTML), bookmark button, bookmark list, close.
- PDF cover bootstrap: when a PDF is first opened, pdf.js renders page 1 to a canvas and POSTs a JPEG to `/api/v1/books/{id}/cover`; the grid then uses it.
- Sanitization for FB2/HTML: allowlist tags/attrs, strip scripts/styles/event handlers; serve with a sandbox CSP.

## Shelves

- **Collections**: manual, ordered, description, cover, bulk add from search results, drag order. New tables above.
- **Smart shelves**: `saved_searches` + `pinned` flag; live count, sidebar pin, "save current search".
- **System shelves**: Favorites (`is_favorited`), Inbox (`is_inbox`), Reading/Read/Dropped (`read_state`), Continue reading (`book_progress`), Recently added (`ingested_at`).

## UI requirements (books)

- Never show SHA-256, MD5 or pHash in the normal UI. Today they live in `web/templates/detail.html` (~lines 795–821); remove them with the detail rewrite. Digests and phash are internals/diagnostics only.
- Grid card: cover, **title/name** (`book_metadata.title`, filename only as fallback), **author**, **series + index**, word count, status/rating, a few tags.
- Detail: cover, title, author, series, summary, tags grouped by category, words/chapters/kudos, source link, read/bookmark actions.
- Tag display uses spaces; the stored key stays normalized for search. The current booru-underscore rendering is not acceptable for book tags.
- User-facing terminology: **Gallery/Galleries → Library/Libraries** and **Image/Images → Book/Books**. Internal table/route names may keep `image`/`gallery` in v1; the UI never shows them.
- **Book types**: `short_story`, `light_novel`, `compilation`, `novel`, plus unknown. Sidecar field `type`; shown as a badge and available as a filter.
- **Genres stay tags** (category `genre`), not a separate column — a genre field would fragment tags and search.
- **Do not reuse monbooru's image-detail layout** (picture centered, metadata side panes). That is image-first and wrong for books.
- **The book page is where you open the book.** The reader is the main surface; metadata, tags, source and bookmarks live in a collapsible side panel or a Details tab, never as permanent panes around the content.
- Library grid = browse; book page = read. The card's primary action is Read/Continue, not "view image". Tag facets and shelves stay on the library page.

## Search

Reuse the existing parser (`AND`/`OR`/`NOT`, quotes, wildcards, `key:value`). Add filters joined to `book_metadata`:

`words:>50000`, `status:complete`, `language:en`, `format:epub`, `rating:explicit`, `series:"..."`, `source:ao3`, `read:reading`, `favorite:true`, `tag:name`.

Add `searchkw` entries and `wherebuilder` clauses. Tag filters, aliases and implications are unchanged. FTS5 over title/author/summary/tags in phase 5; body text only for EPUB/FB2/HTML, not PDF.

## File map

**Keep / extend**
- `cmd/monbooru/main.go`, `internal/config`, `internal/db`, `internal/models`, `internal/library`, `internal/jobs`, `internal/schedule`, `internal/search`, `internal/tags`, `internal/shared/*`
- `internal/gallery/{hash,walk,boundary,watcher,sync,ingest,fields,thumbnail,collections}.go`
- `internal/web/{router,handlers_tags*,handlers_saved_search,handlers_batch,handlers_import,handlers_settings}.go`

**Delete**
- `internal/tagger`, `internal/monloader`, `internal/lookup`, `internal/globaltags`, `internal/peer`, `internal/plugins`, `internal/galleryio`
- `internal/metadata` (EXIF/SD/ComfyUI; keep `comicinfo.go` only if CBZ stays)
- `internal/gallery/{video,phash,relations*,orphans,replace}.go`, `internal/api/booru.go`
- web handlers: `handlers_autotag`, `handlers_relations*`, `handlers_duplicates_walker`, `handlers_ptr_*`, `handlers_slideshow`, `handlers_workers`, `handlers_settings_tagger`, `booru_endpoints`
- templates/partials for booru endpoints, relations, duplicates, PTR, taggers, slideshow, autotag

**Rewrite**
- `internal/web/{handlers_gallery,handlers_detail,handlers_collections,handlers_image_actions}.go`
- `web/templates/{gallery,detail,collections,layout}.html` + `partials/{sidebar_*,tag_list,search_input,sort_select,pagination}.html`
- `internal/api/{api,images,images_dto,media,collections}.go` (book names/fields; keep `/api/v1/images` as alias)
- `internal/gallery/ingest.go` + `thumbnail.go` book branches

**Add**
- `internal/book/{epub,fb2,pdf,html,cover,sidecar,locator,sanitize}.go` + tests + fixtures
- `internal/web/{handlers_reader,handlers_bookmarks,handlers_shelves}.go`
- `web/templates/reader.html`, `partials/bookmarks.html`, `partials/shelf_*.html`
- `web/static/vendor/{epub.min.js,pdf.min.js,pdf.worker.min.js}` + `web/static/reader.{js,css}`

## Phases (stop after each for review)

0. **Baseline**: build/run upstream with workspace Go caches. Confirm the UI works on a dummy image library. (If the default build cache is sandbox-denied, point `GOCACHE` at a writable workspace folder.)
1. **Fork + strip (1a done)**: create `bookbooru`, remove the unreachable routes/API surface, rename user-facing "image" → "book". Package deletion is deferred to Phase 3 (see Deferred cleanup). Deliverable: binary runs, empty library, tags/search/shelf shell alive.
2. **Schema + ingest**: add tables/migrations, file types, metadata/cover/sidecar, tests for all four formats. Deliverable: drop books → correct title/author/tags/cover/status.
3. **Library UI**: cover grid, detail, tag sidebar, filters, search fields, inbox, collections, smart shelves. Deliverable: usable library.
4. **Reader**: EPUB/PDF/FB2/HTML, progress, bookmarks, read state, continue-reading. Deliverable: read in browser.
5. **Polish**: FTS5, OPDS (optional), performance, docs, screenshots. Loader starts as a separate repo afterwards.

## Effort

Phase 1 ~1 session; phase 2 ~1–2; phase 3 ~2; phase 4 ~1–2; phase 5 ~1. The web package (60+ handlers, ~120 templates) is the bulk; the tag engine and watcher are free.

## Risks

- Stripping a 309-file Go tree breaks compile in many places; fix package-by-package.
- Templates assume media everywhere; the library UI is a real rewrite, not a find/replace.
- Reader JS must be vendored (offline, no CDN) and licensed correctly.
- FB2/HTML need sanitization; treat book files as untrusted input.
- PDF covers need the browser bootstrap, or an optional `pdftoppm`.
- Sidecar changes need watcher support; otherwise edited metadata won't refresh.
- Upstream divergence: this is a one-way fork; keep AGPL and attribution.
- `go build` must use workspace caches; the default `%LOCALAPPDATA%\go-build` is sandbox-denied.

## Ghost books

A ghost book is a catalog entry with no file: `images.is_ghost = 1`, `file_type = 'ghost'`, empty path and size, plus normal `book_metadata`, tags, status and reviews. It is created and edited in the UI (`/books/new`, `/books/{id}/edit`) and appears in the library like any other book, badged ghost. Readers and file routes reject it. It can later be given a file without losing its metadata (attach-file is the deferred half).

## Deferred reader features

- **Dictionary lookup**: select a word in the reader and right-click for a definition from Oxford or Google — the behaviour the old Edge EPUB reader had. Needs a provider choice and, for Oxford, an API key. Deferred, noted deliberately.
- **FB2 replacement**: the current FB2 reader is frozen. Much later, replace FB2 handling with `rupor-github/fb2cng`; do not invest further in the current FB2 path.
- **OCR for scanned PDFs**: later. A PDF with no embedded text layer cannot be selected or searched; add an OCR pass (Tesseract or PaddleOCR) to build a searchable text layer. Deferred, not part of the current reader.
- Attach a file to an existing ghost book.
- Reviews are local and single-user; no federation or sharing.

## Not in v1

Docker, multi-user/auth, OPDS (later), AI tagging/summaries, loader/scraper, Kobo/KOReader sync, mobile apps.

## Loader integration (later)

- The core REST API stays: `POST /api/v1/images` (file + metadata), `POST /api/v1/images/{id}/tags`, tags/categories/collections/search, galleries, jobs. Only the booru-compatible, autotag/tagger and relations endpoints were removed.
- Primary contract: the separate loader writes `[id] Title - Author.epub` + `[id] Title - Author.json` into the library; the watcher ingests both; the sidecar supplies AO3 stats, tags (with categories), source and status.
- Sidecar fields: id, source, title, author, tags [{name, category}], rating, warnings, category, language, words, chapters, status, kudos, hits, bookmarks, comments, summary, published, updated.
- API push is the secondary path for importers that cannot write files.
- Bulk JSON export/import is a later option; per-book sidecars are the v1 contract.

## Deferred cleanup

Delete during the Phase 3 UI rewrite (their gallery/detail/settings blocks get replaced): `internal/tagger`, `internal/galleryio`, `internal/relations`, and the image/video pipeline.

Keep for now, dormant: `internal/plugins`, `internal/monloader`, `internal/globaltags`, plus their dependencies `internal/peer` and `internal/lookup`. Their routes/API stay off; re-evaluate after the book core works. Do not delete them yet.
