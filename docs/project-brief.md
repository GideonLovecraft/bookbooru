# Bookbooru project brief

Status: **current product definition and working history**.
This document records the identity, decisions, bases and lessons of the
project. It supersedes cleanup assumptions in the early `DESIGN.md` plan.

## What Bookbooru is

Bookbooru is a **local, self-hosted booru for books**.

The book formats are EPUB, FB2, PDF and HTML. The product model is still a
booru: collect, organize, tag, search and browse a library. Tags are the base
of the project, not a feature bolted onto a book reader.

Bookbooru is a fork of [monbooru](https://github.com/monbooru/monbooru), but it
is not a generic reader with leftover booru code. The booru layer is the
identity of the product.

## What “booru” means here

- Tags are first-class: categories, aliases, implications, notes, rejected
  tags, tag search, tag pages, tag suggestions and a tag sidebar.
- **Global tags** are local cross-library shared tag definitions: the same tag
  holds the same category, aliases, implications and note in every library in
  the same Bookbooru instance.
- **Tag provenance and tag rules** are bookbooru surfaces: they explain where
  a tag came from and which sources, mappings and gallery rules apply to it.
- The **Booru-compatible API** is a product surface, separate from the core
  REST API.
- The **plugin option** stays.
- Library organization, search, saved searches, shelves/collections, inbox,
  work/edition/file grouping, metadata and reading progress are built around
  that tag-first model.

## Non-negotiables

- Do not remove, disable or downgrade the tag engine or tag UI as cleanup.
- Do not remove global tags as “legacy.” They are local, tag-native and
  essential.
- Do not remove the Booru-compatible API as “image-era” code. It is a product
  interface for booru clients.
- Do not remove the plugin option.
- “Book-only” does not mean “booru-feature-free.”
- A feature inherited from monbooru is not bloat merely because monbooru was
  image-first. Judge it by its role in Bookbooru.
- A missing route, missing caller or unwired endpoint is a wiring question,
  not permission to delete the feature.
- Audits recommend cuts. They do not authorize product cuts. Tag,
  global-tag, tag-rule, tag-search and Booru-API functionality require explicit
  operator approval before removal.
- AI taggers are a separate topic from tags. Tags stay regardless of whether
  AI taggers are enabled or removed.

## Product surfaces

### Core REST API

`/api/v1/*` is Bookbooru’s core REST API for books/files, tags, categories,
collections, galleries, search and jobs. This is the integration surface for
loaders, scripts and Bookbooru’s own UI.

### Booru-compatible API

The Booru-compatible API is a separate read-only Danbooru-style surface for
clients such as Boorusama, LoliSnatcher and Grabber, under
`/booru/{gallery}/{key}/...`.

It has its own token class and per-gallery key, a per-library opt-in flag, and
read-only posts, counts, autocomplete, tags, notes and file/sample/mid/thumb
routes. It is not the core REST API and not a replacement for it.

At the current code state the source is present, but its mount is not wired:
`mountBooru` has no caller. That is a pre-existing wiring gap to fix if the
surface is to be used. It is not a reason to delete the source.

### Plugins

The plugin option and pairing system stay. This is independent of the old
monloader/companion-worker integration.

## Project bases and examples

### monbooru — the base codebase

The fork starts from monbooru and keeps its spine:

- Go single binary with embedded assets
- htmx/plain-JS UI, no separate frontend build
- one SQLite database per library
- ordinary book files in ordinary folders
- file watcher and SHA-256 identity
- tag engine, tag UI, search language and saved searches
- collections, inbox and library organization
- job system, API structure, themes and plugin concepts
- Booru-compatible API structure
- reader chrome patterns

**Why:** the hard, defining part of Bookbooru is the booru organization and
tag model. Rebuilding that would duplicate the identity of the application.
The intended fork change was to replace the image media pipeline with books
and add book reading, not to remove the booru core.

### BookLore — book/reader reference

BookLore was a UI and functionality reference for the book side of the
application:

- book library and reader UX
- reader layout and themes
- annotation architecture
- the vendored foliate-view reader engine

**Why:** monbooru knows booru organization but not book reading. BookLore was
the model for the reader experience. It was not forked as the backend or used
as the data model; the monbooru spine stayed.

### HomeBranch — book-library UX reference

HomeBranch was a UI/feature reference for:

- library views
- shelves
- reading progress
- annotations

**Why:** those are book-specific workflows that monbooru did not provide.

### Foliate / foliate-view, epub.js and pdf.js — reader engines

The book reader uses vendored browser engines:

- Foliate / foliate-view for the EPUB/FB2/HTML reader path, including its
  EPUB/CFI machinery
- pdf.js for PDF rendering and PDF page interaction

**Why:** reader engines are mature, hard problems; reimplementing them would
be wasteful. They are static JS embedded in the binary, with their licenses
and attribution kept in the vendor tree. This is why Bookbooru has no separate
frontend build.

### zeroma25/ranobelib-downloader — RanobeLIB reference

The MIT-licensed
[zeroma25/ranobelib-downloader](https://github.com/zeroma25/ranobelib-downloader)
was the reference for the first download source.

**Why:** it already established RanobeLIB login, chapter/volume handling,
EPUB generation and request budgets. Bookbooru ported the behavior into its
own in-app source architecture with browser login, source tags and sidecars,
rather than building a CLI or copying another application’s structure.

### AO3 — second download source and tag policy

AO3 is the second download source. It has no public API, so its HTML pages,
search/work/checkout behavior, browser gates and rate-limit policy were the
reference.

**Why:** the AO3 adapter has to behave like AO3 expects: browser-session
handling, adult-content gates, 429/Retry-After pacing, bounded tag crawling
and source tags embedded in sidecars/EPUBs. Its checked-in `Rack::Attack`
limits were used as the pacing reference.

### Model/engine components

Kokoro provides local read-aloud TTS. PaddleOCR provides local PDF OCR and
layout/text-layer support. `modernc.org/sqlite`, `fsnotify`, `BurntSushi/toml`,
`golang.org/x/image`, `golang.org/x/crypto`, `golang.org/x/sys` and similar
libraries are technical ingredients, not product-defining references.

## The week in the repository

Dates are from the repository history.

### 2026-12-12 — fork and base decisions

- Bookbooru is forked from monbooru.
- Module, command, branding and book-first vocabulary are renamed.
- Docker-based packaging is removed.
- The base decision is: keep monbooru’s spine, replace the media pipeline.

### 2026-12-12 to 12-13 — book-first conversion

- Image-only settings and relation surfaces are removed.
- Gallery wording becomes library wording.
- Book covers, book metadata and book-first setup are built.
- The reader stack is wired in: Foliate/foliate-view and pdf.js.
- Local read-aloud TTS work begins; later Kokoro becomes the TTS engine.
- PDF OCR work begins; later PaddleOCR replaces Tesseract for line layout and
  text layers.
- The local model manager for TTS and OCR is added.

### 2026-12-13 to 12-14 — the book app takes shape

- Portable desktop build, in-folder data, fixed ports for release/demo/tests.
- Book-first setup and initial releases.
- Reader work: TOC, footnote navigation, zoom, scroll chapter advancement,
  HTML/FB2 in the EPUB reader UI, TTS and OCR integration.
- Book-only metadata and library behavior are tightened.

### 2026-12-14 to 12-15 — work model and tag model

- Work → Edition → File model is designed and implemented.
- The plan explicitly makes the **booru tag system first-class** in the book
  work model.
- One edition per language; formats and copies; merge/remove semantics.
- Metadata-derived relations: author, series, year, type, status and rating
  generate tags and resolve aliases.
- File/Work vocabulary replaces image-centric vocabulary.
- v1.0.0 and v1.1.0 are released during this phase.

### 2026-12-15 — Phase 2 downloading

- The downloader plan makes RanobeLIB source #1 and AO3 source #2.
- RanobeLIB is built as an in-app Download page, with browser login, source
  tags, EPUB generation, sidecars, budgets and backoff.
- AO3 search/download is added with browser session capture, 429 handling,
  queueing, history, retry and redownload.
- Source tags and metadata are embedded in EPUBs and sidecars.

### 2026-12-16 to 12-17 — AO3 tag sync and final book surfaces

- Bounded AO3 tag hierarchy sync is added: downloaded-work tags are the start;
  relationship tags expand only directly listed character pages; general,
  character and fandom pages are leaves; metatags and children are not
  traversed; mergers resolve canonical targets without expanding them.
- Tag sync becomes cached, resumable, streamable, cancellable,
  force-refreshable and rate-limit-aware.
- AO3 download/history pages and per-work tag inspection get real UI.
- HTML/FB2 are brought into the EPUB reader UI.
- AO3 tag diagnostics, synced/skipped semantics and settings actions are built.
- Bookbooru branding and the demo server name are finalized.

### 2026-12-18 — audit, rollback and project definition

- An over-engineering audit proposed broad deletions.
- The cleanup touched tags/global tags and the Booru API.
- The operator stopped it.
- The working tree was rolled back to `7065e40`.
- `AGENTS.md`, the `DESIGN.md` status correction and this brief record the
  project definition and the non-negotiables.

## Deliberately not part of the base

- No separate frontend build; UI is embedded.
- No Docker, Postgres, Redis or Node runtime.
- No image/video pipeline in the book product.
- No fork of BookLore or HomeBranch as the backend/data model.
- No rebuilding the tag engine from scratch.
- No dismissing a booru/tag/API feature because it came from monbooru.

## Audit and cleanup policy

Use these rules before proposing or applying cleanup:

1. Identify whether the surface is a Bookbooru product feature, a
   book-compatible adaptation, an image-only leftover, or a wiring gap.
2. A missing route/caller is evidence to investigate, not deletion approval.
3. Tag, global-tag, tag-rule, tag-search, plugin and Booru-API functionality
   require explicit operator approval.
4. Remove a feature only after its current product role is understood.
5. Roll back rather than leave half-applied destructive cleanup.

## Current code state

- The audit cleanup was rolled back to `7065e40`.
- The current release is **v1.2.0**.
- The cleanup changes from the audit are not applied.
- Tags, global tags, tag UI and the Booru-compatible API source are restored.
- The Booru-compatible API still has its pre-existing mount/wiring gap.
- The tag provenance graph is wired at `GET /tags/{id}/rules` and shows book-side metadata, embedded/local book tags, AO3 download tags, RanobeLIB download tags and AO3 tag pages.
- Release commits after `7065e40` add the tag provenance fix, distinct AO3/RanobeLIB tag sources, the Windows installer, Linux `.deb` packaging, and project documentation.
