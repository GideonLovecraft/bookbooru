# Roadmap

## Done

- Book-only library: EPUB, PDF, FB2, HTML; image/video/archive files are ignored and existing non-book rows can be removed without touching files.
- Sidebar tags, folders, path and add-tag.
- Book pages at `/books/{id}`; reader at `/read/{id}`.
- EPUB (foliate-view, ported from BookLore), PDF (PDF.js, selectable text, zoom), FB2 (frozen), HTML.
- Progress, page count, two-page mode, page jump, search next/previous, font family/size, line height, margins, width, gap, justify, hyphenate, 10 themes.
- Reader header/footer, theme-tinted chrome, chapters panel.
- Right-click bookmarks plus bookmark list.
- FB2 → EPUB 3 conversion via embedded fb2cng/fbc, with review and confirmation before replacing the source file.
- Ghost books: create, edit, tags, reviews, attach a real file.
- Editable metadata for every book; manual values write the DB and the sidecar JSON.
- Book language and content-rating selects, with language codes managed in Settings.
- Generate tags from metadata: `author:`, `series:`, `booktype:`, `status:`, `rating:`, `year:`, `language:`.
- Book relations: same author, same series, same published year.
- Continuous EPUB scroll across the whole book.
- Controlled book status.
- Metadata search across title, author, series, year; author/series browse pages.
- Local read-aloud: Kokoro English and Kokoro-ru on WebGPU, sentence prefetch.
- PDF read-aloud: native PDF text layer first, OCR fallback, on-demand OCR.
- PDF OCR: PaddleOCR English/Russian + PP-DocLayout, text layer/text view, per-page cache.
- Model manager: Kokoro EN/RU, PaddleOCR EN/RU/layout; local model loading, download/remove.
- Portable Windows build (in-folder data/models/gallery) and AppData install mode.
- Reader v1 cleanup: removed legacy image reader/manga pages, old EPUB vendor, monbooru packaging/assets.

## Next

1. **Library catalog**
   - **Multiformat books:** one work can link EPUB, PDF, FB2 and HTML copies instead of separate rows.
   - **Bilingual books:** keep the original and translations together under one work, with language/edition metadata and per-language reading progress.
   - Shelves, metadata enrichment.
2. **Relations rework**
   - Rework the old image-booru relation graph into book/work relations: editions, formats, translations, duplicates, derivatives.
   - Current relation machinery is documented under "Current relation model"; it will be deleted or reused, not kept as-is.
3. **Book page reader-first**
   - Reading as the primary surface; metadata/tags in a collapsible panel.
4. **Full-text search** — dropped for now; too costly for the library size, and no book/OCR text index is planned in v1.

## Phase 2 — acquisition

- Downloaders from the web (book sources).
- Auto-tagger/worker stack: keep the existing tagger/worker code for this phase rather than deleting it now.
- Loader: separate `bookloader` repo (AO3 search → EPUB + sidecar).

## Later

- Replace FB2 with `rupor-github/fb2cng`.
- PDF cover extraction instead of placeholder covers.
- Dictionary lookup on selected text (Oxford/Google).
- Rework highlights/notes — end of roadmap. Existing EPUB/PDF highlights are raw; FB2/HTML highlights are not implemented.
- Clean up the OpenAPI spec for removed image/relations/autotag operations (last).

## Current relation model

- `internal/relations` is an operator-declared graph over image rows: `duplicate` and `alternate` groups, `version` parent/child chains, `derivative` edges, and `not_related` suppressions.
- Auto-candidates come from pHash BK-tree nearest neighbours and tag-pair similarity; candidates go into a queue reviewed in a session UI.
- Pair constraints: one relation kind per pair; version chains have one parent and one child; derivative has one source per pair and cannot cycle.
- Tag operations (copy/merge/transfer) and conflicts live in the same service.
- The web routes for `/relations` are already gone; handlers/templates and the service remain. For books this must become a work-level model (same work/formats/languages), not an image-level graph.
