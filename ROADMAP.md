# Roadmap

## Done

- Book-only library: EPUB, PDF, FB2, HTML; image/video/archive files are ignored and existing non-book rows can be removed without touching files.
- Sidebar tags, folders, path and add-tag.
- Book pages at `/books/{id}`; reader at `/read/{id}`.
- EPUB (epub.js), PDF (PDF.js, selectable text layer, zoom, find highlight), FB2 (frozen), HTML.
- Progress, bookmarks with excerpts, two-page mode, page jump, find, font family/size.
- Ghost books: create, edit, tags, reviews, attach a real file.
- Editable metadata for every book; manual values write the DB and the sidecar JSON.
- Book language and content-rating selects, with language codes managed in Settings.
- Generate tags from metadata: `author:`, `series:`, `booktype:`, `status:`, `rating:`, `year:`, `language:`.
- Book relations: same author, same series, same published year.
- Continuous EPUB scroll across the whole book.
- Controlled book status.

- Metadata search across title, author, series, year; author/series browse pages.
- EPUB and PDF persistent highlights with notes, jump and delete.

## Next

1. **FB2/HTML highlights**
   - Same annotation API for the DOM-based readers.

2. **Book page reader-first**
   - Reading as the primary surface; metadata/tags in a collapsible panel.

3. **Full-text search** — dropped for now; too costly for the library size.

## Later

- OCR for scanned PDFs; then search/selection works without an embedded text layer.
- Replace FB2 with `rupor-github/fb2cng`.
- PDF cover extraction instead of placeholder covers.
- Loader: separate `bookloader` repo (AO3 search → EPUB + sidecar).
- Dictionary lookup on selected text (Oxford/Google).
- Persistent reader annotations/highlights.
