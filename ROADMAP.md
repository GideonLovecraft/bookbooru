# Roadmap

## Done

- Book-only library: EPUB, PDF, FB2, HTML; image/video/archive files are ignored and existing non-book rows can be removed without touching files.
- Sidebar tags, folders, path and add-tag.
- Book pages at `/books/{id}`; reader at `/read/{id}`.
- EPUB (epub.js), PDF (PDF.js, selectable text layer, zoom, find highlight), FB2 (frozen), HTML.
- Progress, bookmarks with excerpts, two-page mode, page jump, find, font family/size.
- Ghost books: create, edit, tags, reviews, attach a real file.

## Next

1. **Editable metadata for every book**
   - Title, author, series/index, type, status, summary, rating, tags.
   - Manual values are authoritative: write the database and the sidecar JSON; ingesting or regenerating a sidecar must not overwrite manual values.
   - Do not rewrite the book binary.

2. **Book relations on the book page**
   - Same author, same series (ordered), same published year/decade, same language.
   - Reuse the monbooru relation-card layout; books instead of images.

3. **Generate tags from metadata**
   - Button on the book page.
   - Example: author `Henry Ford` → `author:Henry_Ford`, plus series, type, status, rating, year, language.
   - Tags appear in the normal tag pages and can be edited/removed.

4. **Continuous EPUB scroll**
   - Scroll mode must use epub.js's continuous manager, not chapter-by-chapter pagination.
   - Wheel/Up/Down must scroll the whole book.

5. **Full-text search**
   - FTS5 index over book text, rebuild job, jump to match.

## Later

- OCR for scanned PDFs; then search/selection works without an embedded text layer.
- Replace FB2 with `rupor-github/fb2cng`.
- PDF cover extraction instead of placeholder covers.
- Loader: separate `bookloader` repo (AO3 search → EPUB + sidecar).
- Dictionary lookup on selected text (Oxford/Google).
- Persistent reader annotations/highlights.
