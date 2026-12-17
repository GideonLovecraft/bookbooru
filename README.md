# bookbooru

A local, tag-first **booru for books** — EPUB, FB2, PDF and HTML.

Fork of [monbooru](https://github.com/monbooru/monbooru) (AGPL-3.0): same single Go
binary, one SQLite database per library, file watcher, tags and search — with the
image gallery replaced by a book library and in-browser reader. Tags, global tags,
tag search and the booru-compatible API are core surfaces, not leftovers.

Project identity, bases and working history:
[`docs/project-brief.md`](docs/project-brief.md).

**Version 1.1.0**

## Features

- Book library with covers, metadata, series, tags, shelves and reading progress.
- **RanobeLIB downloader page** (`/downloads`): load a novel, choose translation branch and
  chapters/volumes, and save each volume as a standalone EPUB + sidecar into the library.
  Login uses the normal browser (small Chrome/Edge window or a one-click bookmarklet);
  source tags are embedded in the EPUB and sidecar.
- **AO3 search/download:** paste an AO3 search URL, browse the scraped result cards with
  tags/count/pagination, select works across pages, and queue them with a format choice
  (HTML works during AO3’s current outage; EPUB/PDF/MOBI/AZW3 when offered).
- **Work / Edition / File model**: one book page per work, one edition per language, formats and copies, merge / Add copy / Remove / Delete, and metadata-driven Related books with tag aliases.
- In-browser readers for EPUB, FB2, PDF and HTML.
- Bookmarks and annotations.
- **Read aloud** with Kokoro, English and Russian, running on WebGPU.
- Sentence prefetch: the next sentence is synthesized while the current one plays.
- **PDF text handling**:
  - native PDF text layer first;
  - OCR fallback when the page is a scan;
  - PaddleOCR PP-OCRv5 English/Russian;
  - PP-DocLayout for paragraphs and reading order;
  - OCR text layer and readable text view.
- **Model manager** in Settings:
  - Kokoro English + 28 voices;
  - Kokoro-ru;
  - PaddleOCR English, Russian and layout;
  - download, remove, status and local model loading.
- Single binary, embedded web UI, no Docker/Postgres/Redis/Node runtime.

No full-text index/search over book text or OCR text is included in 1.1.

## Install

### Portable

1. Unzip the portable archive anywhere writable.
2. Double-click `bookbooru.exe`.
3. First-run wizard opens in your browser.

Everything stays in that folder:

```text
bookbooru.exe
bookbooru.toml      # empty marker; app fills it
data/
data/models/
gallery/
```

No config editing. No PowerShell.

### Installed

Run the standalone `bookbooru.exe` without the portable marker. It uses:

```text
%APPDATA%\bookbooru\bookbooru.toml
%LOCALAPPDATA%\bookbooru\data
%LOCALAPPDATA%\bookbooru\models
```

Same double-click, same wizard.

## Build

Windows:

```powershell
$env:CGO_ENABLED="0"
go build -ldflags "-H windowsgui -X main.defaultDesktop=true -X bookbooru/internal/web.Version=v1.1.0" -o bookbooru.exe ./cmd/bookbooru
```

Linux/macOS:

```sh
CGO_ENABLED=0 go build \
  -ldflags "-X bookbooru/internal/web.Version=v1.1.0" \
  -o bookbooru ./cmd/bookbooru
```

## Ports

- **8460** — release / portable default
- **8461** — demo
- **8471** — tests

Do not mix them. Details: [docs/ports.md](docs/ports.md).

## Models

Models live under the app folder:

```text
portable:   <app folder>\data\models
installed:  %LOCALAPPDATA%\bookbooru\models
```

Use **Settings → Models** to download/remove them. Readers prefer local files and
fall back to Hugging Face when a model is missing. The model folder is shown in
Settings; nothing is hardcoded to a particular drive or folder.

Runtime policy: models stay loaded for the reader session. They are unloaded when
the reader page is left, OCR language changes, or the TTS engine changes. See
[docs/model-lifecycle.md](docs/model-lifecycle.md).

## GPU

- Kokoro TTS: fp32 on WebGPU.
- PaddleOCR text detection/recognition: WebGPU.
- PP-DocLayout: WASM, because its `MaxPool` (`ceil_mode`) kernel is not implemented
  in ONNX Runtime WebGPU. Forcing it to WebGPU fails.

## Status

1.1 is a usable local release, not a polished commercial reader. Known gaps:

- PP-DocLayout runs on CPU.
- OCR layout is strong for prose, weaker for complex tables/columns.
- No book/OCR text search index.
- EPUB and PDF read-aloud still use separate front-end controllers, though they
  share the model layer for PDF.

## License

AGPL-3.0, inherited from monbooru. See [LICENSE](LICENSE).
