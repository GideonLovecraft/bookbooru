# Roadmap

Plans only. Shipped work lives in [CHANGELOG.md](CHANGELOG.md).

## Nearest

1. **Work / Edition / File model** — one task covering multiformat books, bilingual books and
   the relations rework. Full plan: [docs/work-model-plan.md](docs/work-model-plan.md).
   Current relation mechanics: [docs/relations.md](docs/relations.md).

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
