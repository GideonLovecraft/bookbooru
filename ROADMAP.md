# Roadmap

Plans only. Shipped work lives in [CHANGELOG.md](CHANGELOG.md).

## Phase 2 — acquisition

- Downloader in a separate `bookloader` repo, sidecar-first into the library (generic
  source adapters; first source TBD, AO3 second). Full plan:
  [docs/downloader-plan.md](docs/downloader-plan.md).
- Auto-tagger/worker stack: keep the existing tagger/worker code for this phase rather than deleting it now.

## Later

- Replace FB2 with `rupor-github/fb2cng`.
- PDF cover extraction instead of placeholder covers.
- PDF page counts / text stats on the book page (Words/Symbols/Pages are currently EPUB/FB2/HTML only).
- Dictionary lookup on selected text (Oxford/Google).
- Rework highlights/notes. Existing EPUB/PDF highlights are raw; FB2/HTML highlights are not implemented.
- **Possible, late, low priority:** side-by-side / parallel bilingual reading (separate design; not part of the Work/Edition/File task).
- Finish the OpenAPI cleanup: `/api/v1/files*` alias, file/work wording, and removal of the remaining
  image-era descriptions (relation endpoints are already gone).

## Not planned

- **Recoverable trash / undo for deleted files or works.** Deletion is permanent, as today. No trash folder.
- **Full-text index/search** over book text or OCR text.
