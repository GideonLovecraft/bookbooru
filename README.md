# bookbooru

A local, reader-first library for **EPUB, FB2, PDF and HTML** books.

Fork of [monbooru](https://github.com/monbooru/monbooru) (AGPL-3.0): same single Go
binary, one SQLite database per library, file watcher, tags and search — with the
image gallery replaced by a book library and in-browser reader.

**Version 1.0.0**

## Features

- Book library with covers, metadata, series, tags, shelves and reading progress.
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

No full-text index/search over book text or OCR text is included in 1.0.

## Build

Windows:

```powershell
$env:CGO_ENABLED="0"
go build -ldflags "-X bookbooru/internal/web.Version=v1.0.0" -o bookbooru.exe ./cmd/bookbooru
```

Linux/macOS:

```sh
CGO_ENABLED=0 go build \
  -ldflags "-X bookbooru/internal/web.Version=v1.0.0" \
  -o bookbooru ./cmd/bookbooru
```

Or:

```sh
make build
```

## Run

```sh
./bookbooru.exe -config ./bookbooru.toml
```

Minimal config:

```toml
[server]
listen = "127.0.0.1:8460"

[paths]
data_path = "D:\\bookbooru\\demo\\data"
gallery_path = "D:\\bookbooru\\demo\\gallery"
model_path = "D:\\bookbooru\\models"
```

## Models

Default model root:

```text
models/
  kokoro-en/       # Kokoro English model + voices
  kokoro-ru/       # Kokoro-ru model + Russian voices
  ocr-en/          # PaddleOCR English detection/recognition
  ocr-ru/          # PaddleOCR Russian detection/recognition
  ocr-layout/      # PP-DocLayout + orientation
```

Use **Settings → Models** to download/remove them. Readers prefer local files and
fall back to Hugging Face when a model is missing.

Runtime policy: models stay loaded for the reader session. They are unloaded when
the reader page is left, OCR language changes, or the TTS engine changes. See
[docs/model-lifecycle.md](docs/model-lifecycle.md).

## GPU

- Kokoro TTS: fp32 on WebGPU.
- PaddleOCR text detection/recognition: WebGPU.
- PP-DocLayout: WASM, because its `MaxPool` (`ceil_mode`) kernel is not implemented
  in ONNX Runtime WebGPU. Forcing it to WebGPU fails.

## Status

1.0 is a usable local release, not a polished commercial reader. Known gaps:

- PP-DocLayout runs on CPU.
- OCR layout is strong for prose, weaker for complex tables/columns.
- No book/OCR text search index.
- EPUB and PDF read-aloud still use separate front-end controllers, though they
  share the model layer for PDF.

## License

AGPL-3.0, inherited from monbooru. See [LICENSE](LICENSE).
