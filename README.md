# Bookbooru

![Bookbooru](web/static/logo.png)

English · [Русский](README.ru.md)

**A local, tag-first book library, multi-format reader, and fanfiction/web-novel downloader.** EPUB, MOBI, AZW3, FB2, PDF and HTML.

Bookbooru is a fork of [monbooru](https://github.com/monbooru/monbooru) (AGPL-3.0) that keeps the booru spine and replaces images with books, then adds an in-browser reader and native downloaders for AO3, FanFiction.net, Wattpad, Ficbook and RanobeLIB plus an optional FanFicFare provider for many more sites. Tags, aliases, implications, global tags and search are the base. Books are ordinary files in ordinary folders; each library is one SQLite database. One Go binary, one embedded web UI, no Docker/Postgres/Redis/Node stack.

[Changelog](CHANGELOG.md) · [Releases](https://github.com/GideonLovecraft/bookbooru/releases)

## Screenshots

Click any screenshot to open the full-size image.

| Library and tags | Reader, themes and local read-aloud |
|:---:|:---:|
| [![Bookbooru Inbox view with cover cards, tag sidebar, search, and filters](docs/screenshots/library-grid.webp)](docs/screenshots/library-grid.webp) | [![Bookbooru two-page reader with chapter sidebar, local Kokoro TTS, and theme picker](docs/screenshots/reader-themes.webp)](docs/screenshots/reader-themes.webp) |
| **Inbox and tag sidebar** | **Reader, theme picker and Kokoro TTS** |
| [![Bookbooru AO3 download page with queue and AO3 links](docs/screenshots/ao3-download.webp)](docs/screenshots/ao3-download.webp) | [![AO3 downloads and tags page showing synced tags and AO3 tag history](docs/screenshots/ao3-tag-sync.webp)](docs/screenshots/ao3-tag-sync.webp) |
| **Search, select and queue AO3 works** | **AO3 tags, aliases and source history** |
| [![Imported AO3 fanfiction work with tags, metadata and reading options](docs/screenshots/ao3-work.webp)](docs/screenshots/ao3-work.webp) | [![Book details page for 5 - The Heroes showing metadata, formats and related books](docs/screenshots/book-details.webp)](docs/screenshots/book-details.webp) |
| **An imported AO3 work in the library** | **Work, editions and formats** |

### Tag cloud

[![Bookbooru Tag Cloud with weighted category-coloured tags, compact layout controls, saved presets and PNG export](docs/screenshots/tag-cloud.webp)](docs/screenshots/tag-cloud.webp)

The native **Cloud** view turns your tags into a centred, near-square typographic cloud: size follows use, colour follows category, and real tag links remain selectable and navigable.

## What it does

Bookbooru combines a tag-first book library, a multi-format in-browser reader, and fanfiction/web-novel downloaders in one local app.

### Library and tag engine

- Categories, aliases, implications, global tags, tag rules, tag search and the tag provenance graph.
- Native **Tag cloud** with weighted sizing, category colours, selectable fonts, compact angle/placement toggles, saved presets, Cyrillic-capable display fonts and PNG export.
- Work / Edition / File model: multiple formats and copies, series, related books, merging, covers, metadata and reading progress.
- Settings → Covers: per-book custom covers and shared tag, ghost, loader and default cover assignments. Optional second search bar adds exclusions; settings track unsaved changes.
- Drop files into ordinary folders and let the watcher sync them, or import/edit them in the app. Each library has one SQLite database; books stay ordinary files.
- Organize with tags, shelves, collections, inbox, saved searches, reading state and history.
- Settings → Stats shows library book counts and file weight by first-level folder. Keyboard shortcuts cover metadata edit, reader, tag focus, rename/move, shelf add and notes.
- Download a book's metadata and review as an Obsidian Markdown note; tag categories are exported as metadata, with Bookbooru ID, page URL, source and date added.
- Click a book's Path in Details to copy its full file path. Collapsed tag categories and a book page's originating search persist across navigation.
- Library export, maintenance tools, FB2-to-EPUB and AO3 HTML-to-EPUB conversion, and a local-first design: one Go binary with an embedded web UI, no accounts, telemetry, Docker or separate server stack.

### Supported formats

| Use | Formats |
|---|---|
| Library files and in-browser reader | **EPUB, MOBI, AZW3, FB2, PDF, HTML** |
| AO3 download | **Auto, EPUB, HTML, PDF, MOBI, AZW3** (depends on what AO3 currently offers) |
| FanFiction.net download | **EPUB, HTML (single file)** |
| Wattpad download | **EPUB, HTML (single file)** |
| Ficbook download | **EPUB** (native EPUB when the account permits it, otherwise chapter-built EPUB) |
| RanobeLIB download | **EPUB** (one file per selected volume) |
| FanFicFare provider (optional) | **EPUB, HTML, MOBI** |

EPUB, MOBI, AZW3, FB2 and HTML share the Foliate-based reader: display themes and typography, columns, pagination/scrolling, in-book search, progress, bookmarks, highlights/annotations and table of contents. PDF uses the fixed-page pdf.js reader with its text layer and page navigation.

Read aloud with **Kokoro TTS** (English/Russian) for text formats; PDF also supports read-aloud and **PaddleOCR** OCR. Models are downloaded from Settings, not bundled with the app.

### Themes and interface

- **English and Русский** interface, with a language picker on the first-run greeting page and in Settings.
- Built-in dark and light base themes plus **Sepia, Meadow, Ocean, AMOLED, AO3, Ficbook light (chocolate/wood)** and **Ficbook dark** presets.
- Shared centered top bar, bundled Latin/Cyrillic PT Sans, larger consistent typography, comfortable 125% page scale (Settings 150%), and theme + language pickers in the first-run wizard.

### Fanfiction and web-novel downloaders

All downloaders feed the same library. Downloaded books are ordinary files in library folders named after their loader (`AO3`, `FanFiction.net`, `Wattpad`, `Ficbook`, `RanobeLIB`, `FanFicFare`). Metadata, source links, tags/provenance and download history live in that library's SQLite database; temporary ingest sidecars are removed after import. The library reader and download history work the same way regardless of which loader fetched the book.

- **AO3** — search, tag, author, series, bookmark and direct-work URLs; optional series expansion; AO3's own downloads in Auto/EPUB/HTML/PDF/MOBI/AZW3 when offered; browser session; queue/history; update checks, redownload and download log; bounded AO3 tag-hierarchy sync with aliases/implications; AO3 fandom, relationship, character and freeform tags.
- **FanFiction.net** — search, category, author and direct-story URLs; paginated loading and cross-page selection; Cloudflare browser session; sequential chapter downloads into EPUB or single-file HTML; chapter cache/resume; wait countdowns; fandom, genre, character and pairing tags; history and redownload.
- **Wattpad** — search API/search URL and direct story links; cross-page selection; EPUB or single-file HTML; chapter cache/resume; wait countdowns; category → genre and story tags → general tags; history and redownload.
- **Ficbook** — search queries and `/search_fanfics?query=…` URLs, fandom/category, author, tag and collection listing URLs, direct works, legacy `/find` links and bare IDs; cross-page selection; Ficbook search-card metadata (author, rating, status, counts, fandoms, tags, summary, date, likes). Search is public; a browser session is optional and needed only where Ficbook's account/native download applies. EPUB is produced from Ficbook's native EPUB link when available, otherwise by downloading chapters and assembling EPUB. Russian tags map to fandom, general, relationship, character and direction; chapter cache/resume, pacing and 429 cooldown, dedupe/update, history and redownload.
- **RanobeLIB** — novel URL or numeric ID; browser login, translation branches, volume/chapter selection; one EPUB per selected volume; all novel tags; chapter cache/resume; queue/history and forced redownload.
- **FanFicFare (optional provider)** — Downloads → FanFicFare has its own page, history and live/stored logs. It supports the sites covered by the installed FanFicFare release, with EPUB, HTML or MOBI output. JSON metadata is always captured and imported; the small embedded bridge preserves real lists for authors, fandoms, characters, pairings and tags, retaining source-specific metadata as provenance. Tools include metadata-only preview, chapter ranges, EPUB update, force redownload, progress dots, cookies-file override, pasted URL lists and list-page discovery (`--list --json-meta`, optional `--normalize-list`) with checkboxes to queue selected works. Bookbooru downloads the official FanFicFare package automatically from PyPI into `data/fanficfare/runtime`; **Python 3 with pip** is required but neither Python nor FanFicFare is bundled in the project ([python.org](https://www.python.org/downloads/)). Normal HTTP(S) document requests from FanFicFare for **all sites** use Bookbooru's verified Chrome browser session as their transport through a token-protected loopback relay, so Cloudflare-handled pages and browser cookies work across providers. Cookies from Bookbooru's FFN, AO3 and Ficbook sessions and from the optional cookies-file field are seeded into that browser profile. FanFicFare remains the selected loader doing its own parsing, metadata and EPUB work. FanFicFare handles its own request pacing/rate limits; Bookbooru's shared Loader timers do not control requests inside it.

**Chapter ranges and splitting:** every loader page has optional From chapter / To chapter fields and a chapters-per-file split setting. Only From downloads from that chapter through the last; only To downloads chapters 1 through To. Split files are named with `- Ch start-end` and receive a `series` tag named after the original book. AO3 range/splitting rebuilds EPUB or HTML from AO3's own downloaded HTML. The installed FanFicFare adapter list is shown on its page, and unsupported site hostnames are rejected before queueing.

**Shared downloader reliability:** sequential queue with live progress and cancellation, failure list with Retry, retry-wait countdowns for the native loaders, chapter checkpoints for FFN/Wattpad/Ficbook/RanobeLIB, up-to-date skipping and duplicate-queue protection, forced in-place updates that preserve Work/Edition IDs, per-loader history pages, metadata and source tags stored in the gallery database, and logs retained for FanFicFare downloads. Download history, retry failures, the AO3 download log and AO3 tag-sync state/history are stored in the gallery database too, so they travel with an exported or imported `bookbooru.db`. **Download all from URL** starts a server-side crawl that queues every result page for AO3, FFN, Wattpad or Ficbook in the background, so the browser can be closed. **Background scans** appear on each downloader page and the shared Download queue with phase, pages scanned, queued/skipped counts, recent results and Cancel; the top bar links to them. Downloader sources and history are ordered AO3, FanFiction.net, Wattpad, Ficbook, RanobeLIB, FanFicFare, and `/downloads` opens AO3. Settings → Loader timers configures the shared per-request delay range, HTTP 429 fallback, rolling hourly limit and every retry wait/attempt count for AO3, FFN, Wattpad and Ficbook; changes apply to running waits without a restart. The shared contract is documented in [docs/loader-standard.md](docs/loader-standard.md).

## Download

Windows installer, Windows portable ZIP and a Linux `amd64` `.deb` are on the
[releases page](https://github.com/GideonLovecraft/bookbooru/releases).

- **Windows:** run the installer. It asks for administrator rights and lets you choose the **install folder**; the default is `C:\Users\<you>\Bookbooru`, not Program Files. Everything the app owns defaults inside that folder: `bookbooru.toml`, `state.toml`, `data\` (gallery databases, thumbnails, covers, caches and browser sessions), `logs\`, `plugins\` and `library\`. The installer also lets you point **data**, **library**, **logs** and **plugins** somewhere else. Choices are remembered for updates. Bookbooru does not use AppData/LocalAppData for these files by default. Updating does not delete data.
- **Current and old galleries:** on the first run, the greeting reads the previous Bookbooru configuration and **preselects the galleries that configuration actually uses**, whatever their names. Their real databases, thumbnails and library paths are copied into the new data folder, along with the current AO3 session, tag-sync state and download history; book files are not moved, and the first selected current gallery becomes the main library. Earlier databases found on disk are listed separately and left unchecked: tick any you also want as extra libraries. After setup succeeds, unchecked old databases and their thumbnails are **deleted**, while current databases and selected old copies are kept. If a current gallery has the same name as the new empty placeholder library, the placeholder is renamed so the real database keeps its name.
- **Uninstall:** runs from the chosen install folder. It asks before removing Bookbooru's data, logs, plugins and settings; configured library folders are always kept.
- The portable ZIP keeps its data in its own folder; point the installer at its folders if you want to migrate it.
- **Linux:** `sudo apt install ./bookbooru-v1.9.8-linux-amd64.deb`, then launch **Bookbooru**.
- First run opens the browser greeting page with language and theme pickers.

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

### More things this borrowed from

- **monbooru** — the tag engine, booru organization, job system, and the Go + SQLite + embedded-UI architecture.
- **BookLore / HomeBranch** — book-library and reader UX, shelves, reading progress, annotations, theme ideas and the foliate-view reader direction.
- **[zeroma25/ranobelib-downloader](https://github.com/zeroma25/ranobelib-downloader)** — RanobeLIB login, chapter/volume handling, EPUB generation and request budgets.
- **AO3** — its HTML pages, download formats, tag policy, browser gates and rate-limit behavior; the AO3 theme follows its site styling.
- **FanFiction.net, Wattpad, Ficbook and RanobeLIB** — public pages, download flows, metadata/tag systems and interface references; Ficbook light and dark follow its site styling.
- **[FanFicFare](https://github.com/JimmXinu/FanFicFare)** — optional third-party site adapters, metadata extraction and EPUB generation for the broad FanFicFare provider.
- **Foliate / foliate-view and pdf.js** — the browser reader engines for EPUB/HTML/FB2/MOBI/AZW3 and PDF.
- **Kokoro TTS and PaddleOCR** — local read-aloud and local PDF OCR/rendering support.
- **htmx and plain JavaScript** — lightweight server-driven UI without a separate frontend build.

## Build

Go 1.27.4 or newer, with `CGO_ENABLED=0`. The repo is one Go module; the web UI
is embedded. Installer files and the Go Debian-package builder live in [packaging](packaging).
Release artifacts are kept in `dist/v<version>/`.

```powershell
go build -trimpath -ldflags "-s -w -H windowsgui -X main.defaultDesktop=true -X bookbooru/internal/web.Version=v1.9.8" -o bookbooru.exe ./cmd/bookbooru
```

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath \
  -ldflags "-s -w -X main.defaultDesktop=true -X bookbooru/internal/web.Version=v1.9.8" \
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
