# Bookbooru

![Bookbooru](web/static/logo.png)

**A local, tag-first booru for books.** EPUB, FB2, PDF and HTML.

Bookbooru is a fork of [monbooru](https://github.com/monbooru/monbooru) (AGPL-3.0)
that keeps the booru spine and replaces images with books. Tags, aliases,
implications, global tags and search are the base. Books are ordinary files in
ordinary folders; each library is one SQLite database. One Go binary, one
embedded web UI, no Docker/Postgres/Redis/Node stack.

**Version 1.2.0** · [Changelog](CHANGELOG.md) · [Releases](https://github.com/GideonLovecraft/bookbooru/releases)

## What I wanted

A booru for my books, for me.

- Tags first. Not a reader with tags bolted on.
- One person, one library, one machine. No accounts, no telemetry, no client ecosystem.
- My books stay files. One SQLite file per library. One binary that runs on a home machine.
- A tool that fits the way I actually use a library: drop files in, scan, download, read, tag, search.
- Pull requests and forks are welcome if they respect that; I am not building a committee product.

## What it does

- Tag engine: categories, aliases, implications, global tags, tag search, tag provenance graph.
- Work / Edition / File model with formats, copies, merge, related books and reading progress.
- Readers for EPUB, FB2, PDF and HTML, with bookmarks, annotations, themes and typography.
- Read aloud with Kokoro (English/Russian, WebGPU) and PDF OCR with PaddleOCR.
- AO3 search/download and RanobeLIB download, with queue, history, retry and AO3 tag sync.
- Download, install and read on Windows or Linux. See [releases](https://github.com/GideonLovecraft/bookbooru/releases).

## Download

Windows installer, Windows portable ZIP and a Linux `amd64` `.deb` are on the
[releases page](https://github.com/GideonLovecraft/bookbooru/releases).

- **Windows:** run the installer. It asks for administrator rights and installs under `C:\Program Files\Bookbooru`. The portable ZIP keeps its data in its own folder.
- **Linux:** `sudo apt install ./bookbooru-v1.2.0-linux-amd64.deb`, then launch **Bookbooru**.
- First run opens a browser wizard.

## Inspirations

- **monbooru** — the base. The tag engine, search, library model and booru UI are its work.
- **[BookLore](https://github.com/booklore-app/booklore)** and **[HomeBranch](https://github.com/Oghamark/homebranch)** — the book-side reference: reading, shelves, progress, annotations and library UX.
- **Foliate / foliate-view, pdf.js and epub.js** — the readers, not rewritten.
- **AO3 and RanobeLIB** — the acquisition side.
- **Yuno Miles meme** — Yuno Miles thanks Martin Luther King for the ability to steal.
- **Calibre** — fuck Calibre; all my homies use Bookbooru.
- **Apache and MySQL** — fuck Apache and MySQL; my homies use lightway Go.

## Build

Go 1.27.4 or newer, with `CGO_ENABLED=0`. The repo is one Go module; the web UI
is embedded. Installer and Linux package scripts live in [packaging](packaging).

```powershell
go build -trimpath -ldflags "-s -w -H windowsgui -X main.defaultDesktop=true -X bookbooru/internal/web.Version=v1.2.0" -o bookbooru.exe ./cmd/bookbooru
```

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath \
  -ldflags "-s -w -X main.defaultDesktop=true -X bookbooru/internal/web.Version=v1.2.0" \
  -o bookbooru ./cmd/bookbooru
```

Run `go test ./...` before sending a patch. Project identity, bases and history
are in [docs/project-brief.md](docs/project-brief.md).

## License

AGPL-3.0, inherited from monbooru. See [LICENSE](LICENSE).
