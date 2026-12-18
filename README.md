# Bookbooru

![Bookbooru](web/static/logo.png)

**A local, tag-first booru for books.** EPUB, FB2, PDF and HTML.

Bookbooru is a fork of [monbooru](https://github.com/monbooru/monbooru) (AGPL-3.0)
that keeps the booru spine and replaces images with books. The tag engine is the
base of the product: categories, aliases, implications, global tags, tag search
and tag-driven navigation are not optional extras. Books are ordinary files in
ordinary folders; each library is one SQLite database. Everything runs from a
single Go binary with an embedded web UI and in-browser readers.

**Version 1.2.0** · [Changelog](CHANGELOG.md) · [Releases](https://github.com/GideonLovecraft/bookbooru/releases) · [Project brief](docs/project-brief.md)

## The goal

I wanted my own library, not another product.

- **A booru for books.** Tags, aliases, implications, global tags and search are how I find things. The book is the media, not a reason to throw the booru away.
- **Mine.** One person, one library, no accounts, no telemetry, no client ecosystem. If another person wants a different shape, they can fork it or send a pull request.
- **One binary.** No Docker, Postgres, Redis, Node runtime or separate frontend build. One Go binary, one SQLite file per library, and the books stay where I put them.
- **Tag first.** Not a reader with tags bolted on. Not Calibre with a web UI. Bookbooru.

It is personal-first. The point is a tool that fits the way I actually organize
my books: drop files in, scan, download, read, tag, search, and own the whole
thing locally. Pull requests and forks are welcome when they respect that.

## Inspirations and thanks

- **[monbooru](https://github.com/monbooru/monbooru)** — the base I forked. The tag engine, search language, SQLite library model, booru UI and API spine are its work. The license says I can take it; the meme says thank you.
- **Yuno Miles** — "Thank you, Martin Luther King, for the ability to steal." Patron meme of code reuse. All credit for the stolen parts goes to monbooru and the other sources below; the bad ideas are mine.
- **[BookLore](https://github.com/booklore-app/booklore)** and **[HomeBranch](https://github.com/Oghamark/homebranch)** — the book-side references: reader layout, themes, annotations, shelves, progress and library UX.
- **Foliate / foliate-view, pdf.js and epub.js** — the reader engines that do the part I did not want to rewrite.
- **AO3, RanobeLIB and zeroma25's downloader** — the acquisition side: AO3's tag hierarchy and browser behavior, RanobeLIB's source model, and a reference for the downloader budgets and EPUB shape.
- **Calibre** — fuck Calibre; all my homies use Bookbooru.
- **Apache and MySQL** — fuck Apache and MySQL; my homies use lightweight Go.

The booru is the identity. The books are the current media. The stack is not
Apache/PHP/MySQL; it is one Go binary and SQLite. Those are not going away.

## Features

### Library and organization

- Book library with covers, metadata, series, tags, shelves, inbox and reading progress.
- **Work / Edition / File model:** one book page per work, one edition per language, formats and copies, merge / Add copy / Remove / Delete, and metadata-driven related books with tag aliases.
- Booru-style search, tag categories, aliases, implications, saved searches and a **tag provenance graph** showing where a tag came from.
- Global tags, shared across libraries in the same Bookbooru instance.
- Single binary, embedded web UI, no Docker, Postgres, Redis, Node runtime or separate frontend build.

### Reading

- In-browser readers for EPUB, FB2, PDF and HTML. EPUB/FB2/HTML use the Foliate reader; PDF uses pdf.js.
- Reading progress, bookmarks, annotations, ratings, reviews, chapters/TOC, themes and reader typography.
- **Read aloud** with Kokoro, English and Russian voices, running on WebGPU, with sentence prefetch.
- **PDF text handling:** native PDF text layer first; optional OCR fallback with PaddleOCR English/Russian, layout/reading-order support, an OCR text layer and a readable text view.

### Acquisition

- **AO3 search and download:** paste an AO3 search URL, browse result cards across pages, select works and queue them with a format choice. Browser-session capture handles AO3's consent/Cloudflare flow; 429/Retry-After pacing and a queue/history UI are included.
- **RanobeLIB downloader:** load a novel, choose a translation branch and chapters/volumes, and save each volume as EPUB + sidecar. Source tags are embedded in the EPUB and sidecar.
- **AO3 tag hierarchy sync:** bounded link/relationship crawling from downloaded-work tags, cached and resumable, with aliases/implications, force refresh, diagnostics and resumable progress.
- Download queue, per-item cancel, retry, history, redownload and failure recovery.

### Models

- **Model manager** in Settings:
  - Kokoro English + 28 voices;
  - Kokoro-ru;
  - PaddleOCR English, Russian and layout models;
  - download, remove, status and local model loading.
- Models are not bundled in the release archives; download them from Settings. They live under the app's model folder.

## Download

Current release assets are on the [GitHub Releases page](https://github.com/GideonLovecraft/bookbooru/releases):

| Platform | Asset |
|---|---|
| Windows — installer | `bookbooru-v1.2.0-windows-installer.exe` |
| Windows — portable build | `bookbooru-v1.2.0-windows-portable.zip` |
| Linux — Debian/Ubuntu (amd64) | `bookbooru-v1.2.0-linux-amd64.deb` |

SHA-256 checksums are published as `SHA256SUMS.txt` with the release.

## Install

### Windows — installer

The Windows installer requests administrator rights and installs for all users under `C:\Program Files\Bookbooru`. It creates Start Menu and optional desktop shortcuts, installs an uninstaller, and opens the first-run wizard after installation.

It uses:

```text
%APPDATA%\bookbooru\bookbooru.toml
%LOCALAPPDATA%\bookbooru
%LOCALAPPDATA%\bookbooru\models
```

### Windows — portable build

1. Unzip the portable archive anywhere writable.
2. Run `bookbooru.exe`.
3. The first-run wizard opens in your browser.

The portable folder contains an empty `bookbooru.toml` marker. That marker is what makes the app keep everything in the folder:

```text
bookbooru.exe
bookbooru.toml      # empty marker; the app fills it
bookbooru.ico       # tray/window icon
data/
data/models/
gallery/
```

No config editing and no PowerShell needed.

### Linux — Debian/Ubuntu package

The `.deb` installs the `bookbooru` binary, a desktop launcher and icons:

```sh
sudo apt install ./bookbooru-v1.2.0-linux-amd64.deb
```

Launch **Bookbooru** from the application menu, or run:

```sh
bookbooru -desktop
```

The desktop profile uses:

```text
~/.config/bookbooru/bookbooru.toml
~/.local/share/bookbooru
~/.local/share/bookbooru/models
```

For a headless/server run, use `bookbooru -desktop=false` with a config file and set `[server].bind_address` as needed. The default port is **8460**.

The Debian package is built for `amd64`. See [packaging](packaging) for the package builder.

## First run

The first run opens a browser wizard. Choose the library folder and settings there.
The app serves its UI on the configured `bind_address`; the default is
`127.0.0.1:8460`. New desktop setups default to a `Documents\bookbooru` library
(or the XDG Documents folder on Linux); you can choose another folder. A single
instance can manage multiple libraries from the config.

## Data locations

| Profile | Config | Data | Models |
|---|---|---|---|
| Windows installer | `%APPDATA%\bookbooru\bookbooru.toml` | `%LOCALAPPDATA%\bookbooru` | `%LOCALAPPDATA%\bookbooru\models` |
| Windows portable | `<folder>\bookbooru.toml` | `<folder>\data` | `<folder>\data\models` |
| Linux .deb | `~/.config/bookbooru/bookbooru.toml` | `~/.local/share/bookbooru` | `~/.local/share/bookbooru/models` |

The library folder is chosen in the wizard. Books remain ordinary files on disk; SQLite and covers live under the data folder.

## Build from source

Go **1.27.4** or newer is required. Use `CGO_ENABLED=0`.

### Windows

```powershell
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags "-s -w -H windowsgui -X main.defaultDesktop=true -X bookbooru/internal/web.Version=v1.2.0" -o dist\bookbooru-windows.exe ./cmd/bookbooru
```

This is the same binary used for both Windows builds. For the portable build, put an empty `bookbooru.toml` next to it before zipping. To build the installer, install Inno Setup 6.4.3 or newer and run:

```powershell
Copy-Item packaging\windows\bookbooru.ico dist\
.\packaging\windows\require-admin.ps1 -InnoSetupDir "<path-to-Inno-Setup>" -Rcedit <path-to-rcedit-x64.exe>
iscc packaging\windows\bookbooru.iss
```

The installer writes `dist\bookbooru-v1.2.0-windows-installer.exe`. Inno Setup's
default loader manifest is `asInvoker`; the `require-admin.ps1` step patches the
Inno Setup loader before compiling so Windows requests UAC immediately when the
installer is double-clicked.

### Linux

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath \
  -ldflags "-s -w -X main.defaultDesktop=true -X bookbooru/internal/web.Version=v1.2.0" \
  -o dist/bookbooru-linux-amd64 ./cmd/bookbooru
python3 packaging/build-deb.py dist/bookbooru-linux-amd64
```

The Debian builder writes `dist/bookbooru-v1.2.0-linux-amd64.deb`.

### Tests

```sh
go test ./...
go vet ./...
```

`make test` and `make build` are also available on Unix-like shells.

## Ports

- **8460** — release / portable default
- **8461** — local demo
- **8471** — local tests

Do not mix them. Details: [docs/ports.md](docs/ports.md).

## Runtime notes

- **TTS and OCR use WebGPU** where available. Use a current Chrome/Edge build for the best results. PP-DocLayout runs in WASM/CPU because its pooling kernel is not implemented in the WebGPU backend.
- Models stay loaded for the reader session and are released when the reader page is left, the OCR language changes or the TTS engine changes. See [docs/model-lifecycle.md](docs/model-lifecycle.md).
- The active integration API is `/api/v1/*`. The booru-compatible API source inherited from monbooru is retained; see [docs/project-brief.md](docs/project-brief.md) for the project's non-negotiable surfaces.

## Known gaps

- No full-text index/search over book text or OCR text.
- PP-DocLayout runs on CPU/WASM.
- OCR layout is strong for prose, weaker for complex tables and columns.
- EPUB and PDF read-aloud still use separate front-end controllers, though they share the PDF model layer.
- The Debian package is currently `amd64` only.

## License

AGPL-3.0, inherited from monbooru. See [LICENSE](LICENSE).

The project is a personal-first tool; forks and pull requests are welcome, but
no client ecosystem or cloud account is required. See [CONTRIBUTING.md](CONTRIBUTING.md)
and the [issue tracker](https://github.com/GideonLovecraft/bookbooru/issues).
