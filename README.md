# Bookbooru

![Bookbooru](web/static/logo.png)

**A local, tag-first booru for books.** EPUB, MOBI, AZW3, FB2, PDF and HTML.

Bookbooru is a fork of [monbooru](https://github.com/monbooru/monbooru) (AGPL-3.0)
that keeps the booru spine and replaces images with books. Tags, aliases,
implications, global tags and search are the base. Books are ordinary files in
ordinary folders; each library is one SQLite database. One Go binary, one
embedded web UI, no Docker/Postgres/Redis/Node stack.

[Changelog](CHANGELOG.md) · [Releases](https://github.com/GideonLovecraft/bookbooru/releases)

## What I wanted

A booru for my books, for me.

- Tags first. Not a reader with tags bolted on.
- One person, one library, one machine. No accounts, no telemetry, no client ecosystem.
- My books stay as untouched files in folders. One SQLite file per library. One binary that runs on a home machine.
- A tool that fits the way I actually use a library: drop files in, scan, download, read, tag, search.
- Pull requests and forks are welcome.

## What it does

- Tag engine: categories, aliases, implications, global tags, tag search, tag provenance graph.
- Work / Edition / File model with formats, copies, merge, related books and reading progress.
- Readers for EPUB, MOBI, AZW3, FB2, PDF and HTML, with bookmarks, annotations, themes and typography.
- Read aloud with Kokoro (English/Russian, WebGPU) and PDF OCR with PaddleOCR.
- **Theme presets:** token-driven dark and light themes, plus built-in Sepia, Meadow, Ocean, AMOLED, AO3 (white page, deep-red toolbar, grey controls), Ficbook light (dark-brown frame, cream paper, gold accents) and Ficbook dark (charcoal and gold) presets. The AO3 and Ficbook themes also carry their own typography and control styling. Existing custom themes keep working.
- **Shared top bar:** every theme and both interface languages use the same centered header, with a larger logo and Bookbooru title and 16px navigation labels. Interface text uses the bundled Latin/Cyrillic PT Sans typeface for consistent English/Russian typography.
- **Tags table:** action buttons auto-size to their labels, Edit is a centered button, and rows use larger, consistent typography. The Tags header actions are larger, padded and square-cornered.
- **Comfortable scale:** pages render at 125% by default; the Settings page and its navigation render at 150%.
- **Interface language:** English and Русский, with a persistent picker on the first-run setup page and in Settings. Missing text falls back to English, and additional languages are catalogue-only.
- **RanobeLIB downloader** — ported from `zeroma25/ranobelib-downloader`: browser login, translation branches, chapter/volume selection, queue, history, and EPUB + sidecar output.
- **AO3 links, downloads, updates and tag sync** — recreated from AO3's public pages because there is no API: search, tag, author, series, bookmark and direct-work links; optional series expansion; browser session, 429 pacing, queue/history, update checks, redownload, download log, and bounded tag-hierarchy sync.
- **FanFiction.net** — search, category, author and direct-story links; a verified background browser session for Cloudflare; AO3-style multi-page loading and selection; resumable chapter downloads into EPUB or single-file HTML; fandom, genre, character and pairing tags.
- **Wattpad** — search API, search URL and story links; category → genre and tag → general tags; chapter-to-EPUB download.
- **Ficbook** — logged-in browser session for find links and native EPUB/FB2/PDF/TXT download; EPUB fallback; Russian tag names with fandom, general, pairing, character and direction mapping.
- Download, install and read on Windows or Linux. See [releases](https://github.com/GideonLovecraft/bookbooru/releases).

## Download

Windows installer, Windows portable ZIP and a Linux `amd64` `.deb` are on the
[releases page](https://github.com/GideonLovecraft/bookbooru/releases).

- **Windows:** run the installer. It asks for administrator rights and installs under `C:\Program Files\Bookbooru`. The portable ZIP keeps its data in its own folder.
- **Linux:** `sudo apt install ./bookbooru-v1.5.0-linux-amd64.deb`, then launch **Bookbooru**.
- First run opens a browser wizard with language and theme pickers.

## Inspirations

> Ayy, monbooru, shoutout to big bro<br>
> If it wasn't for big bro, I wouldn't be tagging, though<br>
> If it wasn't for him, I wouldn't even be here reading this shit<br>
> Tagging this shit, stealing this shit, for my library and shit<br>
> Can't forget about BookLore<br>
> And HomeBranch<br>
> I feel like we made it out the pa-a-ark<br>
> But it don't matter because I'm Bookbooru<br>
> Big bro had a dream that I started tagging, so that's what I did, ayy

- **Calibre** — fuck Calibre; all my homies use Bookbooru.
- **BookLore and HomeBranch's stack** — Java, Spring Boot, Angular, NestJS, React, TypeScript, MariaDB, Redis, BullMQ and Docker. Fuck all of that; my homies use lightway Go, SQLite and htmx.

## Build

Go 1.27.4 or newer, with `CGO_ENABLED=0`. The repo is one Go module; the web UI
is embedded. Installer files and the Go Debian-package builder live in [packaging](packaging).
Release artifacts are kept in `dist/v<version>/`.

```powershell
go build -trimpath -ldflags "-s -w -H windowsgui -X main.defaultDesktop=true -X bookbooru/internal/web.Version=v1.5.0" -o bookbooru.exe ./cmd/bookbooru
```

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath \
  -ldflags "-s -w -X main.defaultDesktop=true -X bookbooru/internal/web.Version=v1.5.0" \
  -o bookbooru ./cmd/bookbooru
```

Run `go test ./...` before sending a patch. Project identity, bases and history
are in [docs/project-brief.md](docs/project-brief.md).

After building the Linux binary, create the `.deb` with:

```sh
go run ./packaging/build-deb
```

## License

AGPL-3.0, inherited from monbooru. See [LICENSE](LICENSE).
