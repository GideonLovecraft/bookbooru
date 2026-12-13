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
- EPUB/PDF highlights exist but are postponed for rework.
- Ghost books: create, edit, tags, reviews, attach a real file.
- Editable metadata for every book; manual values write the DB and the sidecar JSON.
- Book language and content-rating selects, with language codes managed in Settings.
- Generate tags from metadata: `author:`, `series:`, `booktype:`, `status:`, `rating:`, `year:`, `language:`.
- Book relations: same author, same series, same published year.
- Continuous EPUB scroll across the whole book.
- Controlled book status.

- Metadata search across title, author, series, year; author/series browse pages.

## Next

1. **Library catalog work**
   - Shelves, linked formats, metadata enrichment.

2. **Book page reader-first**
   - Reading as the primary surface; metadata/tags in a collapsible panel.

3. **Full-text search** — dropped for now; too costly for the library size.

## Later

- OCR for scanned PDFs; then search/selection works without an embedded text layer.
- Replace FB2 with `rupor-github/fb2cng`.
- PDF cover extraction instead of placeholder covers.
- Loader: separate `bookloader` repo (AO3 search → EPUB + sidecar).
- Dictionary lookup on selected text (Oxford/Google).
- **Reader highlights/notes rework — end of roadmap.** Existing EPUB/PDF highlights are raw; FB2/HTML highlights are not implemented.
