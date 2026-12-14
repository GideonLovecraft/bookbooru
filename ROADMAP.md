# Roadmap

Plans only. Shipped work lives in [CHANGELOG.md](CHANGELOG.md).

## Nearest

1. **Multiformat books** — one work links EPUB, PDF, FB2 and HTML copies instead of separate rows.
2. **Bilingual books** — keep the original and translations together under one work, with language/edition metadata and per-language reading progress.
3. **Relations rework** — turn the old image-booru relation graph into book/work relations: editions, formats, translations, duplicates, derivatives. Reuse or delete the old stack. See [current relation model](docs/relations.md).

## Next

1. **Library catalog** — shelves, metadata enrichment.
2. **Book page reader-first** — reading as the primary surface; metadata/tags in a collapsible panel.

## Phase 2 — acquisition

- Downloaders from the web (book sources).
- Auto-tagger/worker stack: keep the existing tagger/worker code for this phase rather than deleting it now.
- Separate `bookloader` repo (AO3 search → EPUB + sidecar).

## Later

- Replace FB2 with `rupor-github/fb2cng`.
- PDF cover extraction instead of placeholder covers.
- Dictionary lookup on selected text (Oxford/Google).
- Rework highlights/notes. Existing EPUB/PDF highlights are raw; FB2/HTML highlights are not implemented.
- Clean up the OpenAPI spec for removed image/relations/autotag operations.
