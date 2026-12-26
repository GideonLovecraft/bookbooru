# FanFicFare as a Bookbooru download provider — research memo

Date: 2026-12-22; implementation status updated 2026-12-26 for v1.8.0  
Status: research and design, followed by the first implementation pass. The
implemented baseline uses the stock CLI in staging with a tiny lossless JSON
metadata bridge (formats, chapter range, preview/list discovery, Netscape
cookie files, progress dots, toggles, logs, history, automatic PyPI runtime
install). Per-request timer/progress control is intentionally skipped: the
page warns that FanFicFare handles its own pacing and Bookbooru's Loader timers
do not control its requests. The page also notes the Python 3 + pip requirement
and links to python.org. Normal document requests for every FanFicFare site are
relayed through Bookbooru's verified Chrome session, with native session cookies
and the cookies-file override seeded into that browser profile. This is part of v1.7.x.

v1.8.0 adds shared chapter-range and split-file controls to every loader.
Chapter-built downloads slice their chapter list before fetching/building;
AO3 range/split mode rebuilds EPUB or HTML from AO3's own downloaded HTML
chapter blocks. Split files use `Name - Ch start-end` names and the original
book title becomes their `series` tag. FanFicFare splitting probes the chapter
count, runs the selected ranges as separate CLI jobs, and commits each output
as a scoped part. The FanFicFare page now lists the domains from the installed
adapters (`adapters.getSiteExamples()`), caches that list per runtime version,
and rejects URLs whose hostname is not covered before queueing. Range and split
settings are persisted with failed-download records so Retry keeps them.

Inspection target: FanFicFare git `639a1fefbd9fbd9c04b109715f9e360620fe9369`
(version 4.63.4, 2026-11-10). The practical release available from PyPI at
inspection time was 4.63.0. The notes below come from reading the pinned source,
not from a completed live download through Bookbooru.

## Short version

Use FanFicFare as an optional **external Python provider behind Bookbooru's own
UI**. Bookbooru remains responsible for the page, URL field, preview, queue,
progress, cancel, errors, retry, update, history, metadata and tags. FanFicFare
is only the site adapter, fetch and EPUB-writing engine.

Do **not** expose FanFicFare's own UI, make the user run its CLI manually, or
replace the native AO3/FFN/Wattpad/Ficbook/RanobeLIB providers.

A bare CLI subprocess is enough for a first experiment, but it cannot meet all
of the "full control" requirements by itself:

- Its JSON output flattens most multi-value metadata to strings, losing the
  field/category distinction needed for Bookbooru tags.
- Its timers are not Bookbooru's min/max, 429 and hourly limits.
- It has no stable structured progress or cancellation API.

The recommended target is therefore a small, version-pinned Python **bridge**
that imports the unmodified FanFicFare package and exposes a controlled job
protocol to Go. That is integration code around FanFicFare, not a Go port or a
fork of its site adapters. See "Recommended shape" below.

## What FanFicFare provides

- A command-line program and an importable Python package. The Python package
  declares Python >= 3.7 and depends on requests, urllib3, BeautifulSoup,
  chardet, cloudscraper and requests-file; optional browser/proxy paths exist
  for difficult sites.
- 116 adapter modules in this checkout, including base and test helpers. Do
  not hard-code a supported-site count: ask the installed version for its site
  list when showing diagnostics.
- EPUB output, plus HTML/TXT/MOBI writers. EPUB is the format Bookbooru should
  request.
- Story metadata, chapter text, cover handling, chapter ranges, and updates
  from an existing EPUB.
- A CLI with options useful to a bridge:
  - `--format epub`, `--non-interactive`, `--config FILE`, `--option NAME=VALUE`
  - `--json-meta-file` — writes a per-download JSON metadata file named
    `<output_filename>.json`
  - `--json-meta` — prints JSON, but stdout can also contain ordinary messages;
    prefer the file form
  - `--meta-only --json-meta --no-output` — metadata probe without saving
    chapters
  - `--update-epub`, `--update-epub-always`, `--force`
  - `--list`, `--normalize-list`, `--download-list` for collection/list pages
  - `--sites-list`, `--version`, `--debug`, `--progressbar`

### Metadata JSON shape

`--json-meta-file` includes `storyUrl`, `site`, `siteabbrev`, `storyId`,
`title`, `author`, `description`, language/date/status/rating fields,
`numChapters`, `numWords`, adapter-specific fields, `subject_tags`,
`output_filename` and a `zchapters` list. Which fields exist is adapter-specific.
Useful common or AO3 fields include:

- identity: `site`, `siteabbrev`, `storyId`, `storyUrl`
- bibliographic: `title`, `author`, `description`, `language`, `langcode`,
  `datePublished`, `dateUpdated`, `dateCreated`, `status`, `rating`
- counts: `numChapters`, `numWords`, `chapterslashtotal`, and source-specific
  values such as `comments`, `kudos`, `hits`, `bookmarks`, `views`, `likes`
- series: `series` and often numbered `series01`, `series01Url`, etc.
- AO3 lists: `fandoms`, `freeformtags`, `ao3categories`, `warnings`,
  `characters`, `ships`, `rating`, `language`
- generic/site lists: `genre`, `category`, `tags`, and adapter-specific
  `extra_valid_entries`

Important limitation: the CLI JSON calls `Story.getAllMetadata()` in its default
flattened mode. List fields such as authors, fandoms and characters arrive as
strings joined with the default `", "` separator. Only `subject_tags` and
`zchapters` arrive as actual lists, and `subject_tags` is a configured union
that has already lost each field's category. Splitting those strings is not a
safe way to recover Bookbooru tags.

The library API can return list values without flattening
(`getAllMetadata(..., keeplists=True)` / `getList`). A bridge that needs exact
multi-value metadata should use that API, or have a controlled Python helper
write a lossless JSON inventory. Do not guess tag categories by splitting the
CLI strings.

## Important CLI and runtime gotchas

- **Exit code 0 is not proof of success.** Several caught failures
  (`InvalidStoryURL`, `StoryDoesNotExist`, `UnknownSite`, `AccessDenied`) are
  printed and then return normally. With several URLs, other exceptions can
  also be printed and swallowed per URL. Run one URL per job.
- Accept a job only after validating its artifacts: expected exit status,
  non-empty staged EPUB, valid ZIP/EPUB, valid metadata inventory and matching
  story identity. Do not rely on exit status alone.
- `continue_on_chapter_error` defaults to false, but some site sections enable
  it. Bookbooru must explicitly force it off for a clean download and still
  verify the chapter inventory. If partial files are ever allowed, they need a
  distinct "partial" outcome and must not be imported as complete books.
- Logging and progress are human-oriented. Debug messages go to stderr and
  `--progressbar` prints dots. Do not parse either as a correctness contract.
  A bridge can show coarse job phases from process lifecycle and a sanitized
  log tail. Per-chapter progress needs the Python bridge, not log scraping.
- FanFicFare's own sleep setting is applied after a non-cached fetch as a
  random duration from 0.5× to 1.5× `slow_down_sleep_time`. It is symmetric,
  per-site configurable, and not Bookbooru's inclusive min/max range. It has
  no Bookbooru-style rolling hourly cap or configurable 429 fallback.
- FanFicFare delegates 429/5xx retries to its urllib3 retry layer and exposes
  settings such as `max_request_retries`. Those waits are internal to the
  Python process and are not observable/controllable through the CLI JSON.
- The CLI reads built-in defaults and may read per-user `~/.fanficfare` or
  working-directory INI files. A supervised job should use an isolated working
  directory/home/config set so a user's unrelated FFF configuration cannot
  silently change pacing, transformations or output.
- The core `fanficfare` package and CLI are **Apache-2.0** in the inspected
  source. Only the `calibre-plugin` wrapper derives from GPLv3 code and is
  GPLv3. This corrects the earlier GPL warning for the core CLI. Apache-2.0 is
  compatible with distribution alongside Bookbooru; dependency notices still
  apply if a Python environment is ever bundled.

## Recommended shape

```
Bookbooru UI / Settings / queue / history / gallery DB
                 |
          Go downloader bridge
                 |
   isolated job directory + structured job request
                 |
  small pinned Python bridge -> unmodified FanFicFare package
                 |                     |
          events/progress        adapters/fetchers/writers
                 |
        staged EPUB + structured metadata inventory
                 |
   Go validation -> mapping -> existing book ingest/DB pipeline
```

### Ownership split

| Concern | Owner |
|---|---|
| URL form, preview, queue, status, cancel, retry, update, errors | Bookbooru |
| Settings and credentials UI | Bookbooru front end |
| Which sites are offered in the picker | Ask the installed FanFicFare |
| Network fetch, site parsing, chapter extraction | FanFicFare |
| Request/timer policy | Bookbooru bridge (see timer section) |
| Final filename and gallery folder | Bookbooru |
| Metadata normalization, categories, tag assignment | Bookbooru |
| History, provenance, redownload, covers | Existing Bookbooru DB |

The Go side should treat FanFicFare as an untrusted child process: one job per
process, isolated staging directory, no inherited user home/config by default,
bounded logs, a job timeout, and process-tree termination on cancel. Before
starting a job, check that the configured executable and an explicit supported
FanFicFare version can run. Show the detected version in Settings; do not
auto-update it.

The Python bridge should be small and owned by Bookbooru. Its purpose is to
call the installed unmodified package, install our controlled fetch wrapper
where needed, emit structured metadata with lists preserved, emit coarse
progress/cancel events, and exit nonzero on every failure. Pin it to tested
FanFicFare versions and contract-test the hooks; an upstream update must fail
diagnostically, not silently lose tags or timers.

### If only the stock CLI is used

A CLI-only proof of concept can still:

- download one URL to a staging EPUB;
- get flat metadata and `subject_tags`;
- import the file and map the common scalar fields.

It cannot provide exact categorized tags, full timer control, or reliable live
progress. Treat that as a prototype, not the final integration. Do not split
flattened author/tag strings and call the result complete metadata.

## User-facing flow

1. **Setup:** Downloads settings has an optional FanFicFare section: enable,
   executable/Python environment path, test button, detected version and site
   count, and a link to its managed config/credentials location. FanFicFare is
   not bundled in the Go binary in the first implementation.
2. **Download page:** a generic FanFicFare source page takes a story URL.
   Optionally "Check" runs `--meta-only --json-meta --no-output` and shows the
   source, title, author, language, status and mapped tags before queueing.
   Preview is optional because it makes an extra network request.
3. **List import:** later, the same page can accept a collection/list URL and
   ask FanFicFare for candidate story URLs. FanFicFare is not a search engine;
   Bookbooru should not imply it can search every supported site.
4. **Queue:** existing single download lane, one FanFicFare story per process.
   Show source/status/title when known. Jobs expose phases such as queued,
   fetching metadata, downloading chapters, writing EPUB, validating, importing,
   done, failed, cancelled. Exact chapter progress only with the bridge.
5. **Result/history:** normal library book, normal download history row, loader
   label and local `gallery/FanFicFare/` folder. Redownload/update and delete
   act on the same existing gallery book.

No FanFicFare terminal, INI editor or Calibre dialog is shown to the user.

## Safe job and ingest contract

1. Create a unique staging directory under `paths.data_path`, for example
   `data/fanficfare/jobs/<id>/`. Never let FanFicFare write directly into the
   gallery.
2. Run one requested story with non-interactive mode, EPUB output, explicit
   `continue_on_chapter_error=false`, and a fixed staging `output_filename`
   rather than letting title text choose a path. The preview/probe uses no
   chapter download and is allowed to fail without creating a job.
3. First prepare an old-EPUB copy in staging for an update. Never point
   `--update-epub` at the live library file: a crash or cancel could leave a
   half-written book in the gallery.
4. Cancel/timeout terminates the entire child tree and removes staging. A
   cancelled job never reaches the gallery or history as a book.
5. Validate before touching the library:
   - expected process status and no fatal/partial-chapter warning;
   - output path is inside staging, is non-empty and opens as an EPUB ZIP;
   - metadata inventory is valid JSON with the requested site/story identity;
   - chapter inventory is non-empty and agrees with the story's downloaded
     chapter count (the full story unless a range is explicitly supported);
   - no unresolved chapter-error policy is active.
6. Build `book.Metadata` and `book.Tag`s in Go, then use the existing
   `commitDownloadedBook` path. It supplies the temporary sidecar to existing
   ingest, writes the file into the gallery, applies tags, and removes the
   temporary sidecar. Do not reintroduce permanent downloader sidecars.
7. Clean staging/logs after recording the result. Keep a bounded failure
   diagnostic (redact cookies, credentials and query secrets) for the UI.

## Bookbooru metadata mapping

The FanFicFare inventory is input to a Bookbooru mapping layer; it is not
written blindly as Bookbooru tags. Store a normalized provenance record in the
existing gallery DB (`book_metadata.extra`), not a new settings database.

### Identity and provenance

For each download add namespaced extra values such as:

- `fanficfare_site` (normalized site/host), `fanficfare_siteabbrev`
- `fanficfare_id` (the adapter's `storyId`)
- `fanficfare_url` (the canonical `storyUrl`)
- `fanficfare_version`, `fanficfare_format`
- `downloaded_at`
- a bounded normalized copy of important raw metadata, e.g.
  `fanficfare_metadata` (keep source-specific statistics/extra fields, but do
  not store chapter bodies or duplicate the whole chapter array in `Extra`)

Fix the identity tuple as **site + siteabbrev/storyId**, not the submitted URL
or generated title. Before a new download, look up that tuple in the gallery DB
to locate the existing book for update/redownload. Preserve its `WorkUID` and
`EditionUID`; generate new UIDs only for a new work. Two formats of the same
FanFicFare story should be treated deliberately (edition or replacement), not
as unrelated random works.

This feature needs a new tag source such as `models.TagSourceFanficFare`.
Existing refresh code only knows the five native loader source names, so add the
new source to: the loader-tag drop/refresh list, source-tag naming/coloring,
loader-tag cover matching, download source labels/history/redownload and the
fallback book-type decision. Without those, redownload could leave stale tags
or fails to appear in loader history/cover rules.

### Bibliographic fields

| FanFicFare inventory | Bookbooru target | Rule |
|---|---|---|
| `title` | `Title` | Required fallback to a safe URL/id if absent |
| `author` list | `Author` | Preserve all names joined for display; keep raw list in provenance |
| `description` | `Summary` | Strip unsafe HTML for display; keep a sanitized form |
| `langcode` / `language` | `Language` | Normalize ISO code where known; keep source wording in raw data |
| `datePublished` / `dateUpdated` | `Published` / `Updated` / `Year` | Parse permissively; preserve original strings if parsing is uncertain |
| `numWords` | `Words` | Strip grouping commas; source-reported value |
| `numChapters` / `zchapters` | `Chapters` | Distinguish available chapter count from downloaded/validated count |
| `status` | `Status` | Normalize Completed/In-Progress to Bookbooru statuses |
| `rating`, `warnings` | `Rating`, `Warnings` and tags | Source rating schemes differ; never coerce arbitrary labels to a 1–5 score |
| `series` / `seriesNN` and index | `Series`, `SeriesIndex` | Preserve multiple series in raw metadata if one slot cannot hold them |
| `storyUrl` | `Source` | Canonical URL from FanFicFare |
| source-specific counts | existing counters only on semantic match | Otherwise keep under raw metadata; do not map "likes" onto kudos blindly |

Fields vary by adapter. Missing/conflicting source extras must be preserved
and displayed generically rather than dropped. Add per-site mapping tests from
recorded metadata fixtures; do not test only one AO3 example.

### Tags

Bookbooru should map the lossless field lists explicitly by meaning, not use
the flattened `subject_tags` output for this:

| Source list | Bookbooru category |
|---|---|
| `fandoms`, typically `category` where it means fandom | `fandom` |
| `genre` | `genre` |
| `characters` | `character` |
| `ships` (and `relationships` if present) | `relationship` |
| `warnings` | `warning` |
| `rating` | rating tag/field according to the existing metadata convention |
| `ao3categories` | `ao3_category` |
| `freeformtags`, `tags`, site `extratags` | `general` |
| authors/series/language/status/type derived by Bookbooru | existing derived metadata tags |

This follows the existing AO3 loader's category choices. The exact names vary
by adapter and need a small documented per-site mapping table where a field is
ambiguous. Deduplicate normalized names consistently with existing tag
normalization. Keep source-specific extra tag fields in raw provenance even
when they have no dedicated category yet.

### Tags inside the delivered EPUB

The gallery DB and exported EPUB both matter. FanFicFare's default
`include_subject_tags` is only `extratags, genre, category, characters, ships,
lastupdate, status`; AO3's richer fandom/freeform suggestions are commented
out. Its site defaults also vary. Therefore simply accepting defaults does not
guarantee all tags are in the file.

Bookbooru's managed FanFicFare config must explicitly choose the subject fields
the provider can carry, and the job validator should inspect the staged EPUB's
OPF subjects. If configuration alone is insufficient for a site, enrich the
OPF `dc:subject` list in staging before the atomic import. EPUB subjects are
flat names; Bookbooru's categories/provenance remain in SQLite. If categorized
tags must be recoverable from an exported file, that requires an additional
documented export format, not pretending `dc:subject` encodes categories.

The same rule applies to other metadata: maps counts/fields into the existing
temporary ingest sidecar and let Bookbooru write its record. FanFicFare's
titlepage/OPF text is not the database schema.

## Timers and rate limits

This is the largest mismatch between the UI requirement and a stock CLI call.

| Bookbooru requirement | Stock FanFicFare CLI |
|---|---|
| Exact per-request random delay between min and max | Only symmetric `slow_down_sleep_time` × 0.5–1.5 after non-cached fetches; cannot represent arbitrary 3–18, for example |
| Our HTTP 429 fallback and visible wait | Internal urllib3 retry policy; not controllable/visible through our timer UI |
| Rolling hourly request limit | Not provided by the CLI |
| Change timers while a job is running | New process/config only; running job keeps its old settings |

Options, in order of fit:

1. **Target: owned Python bridge with a pacing gate around FanFicFare's
   fetcher.** Run the unmodified installed package in our process; install a
   decorator that applies Bookbooru's wait before each actual network request,
   observes the response status/Retry-After, tracks the rolling hour, and
   reports wait/sleep events to Bookbooru. FanFicFare already has a
   `SleepDecorator` and a `Configuration.set_sleep_override` hook used by its
   Calibre plugin. That proves wrapping is possible, but these are internal
   hooks: pin supported versions and test every update. The limiter is our
   code; it does not modify or fork FanFicFare's site adapters.
2. **Fallback if the bridge cannot be maintained:** expose a separate
   "FanFicFare built-in request pause" setting and let FanFicFare use its
   native pacing/retries. Gate only job starts with Bookbooru's queue/timers,
   and state in the UI that internal page/chapter fetches are not controlled
   by the shared AO3/FFN/Wattpad/Ficbook timers. Do not silently claim the
   existing timers govern FanFicFare.
3. Do not scrape logs or measure process lifetime and call that per-request
   pacing.

The pacing gate must not sleep for cache hits and must account for retry
requests, not just chapters. A shared hourly budget across all FFF jobs belongs
to Bookbooru's bridge/process, not to each adapter. A second concurrent FFF
process would bypass it, so keep one process/serialized lane.

## Updates, progress and cancellation

- Fresh downloads: explicit `--force` into empty staging, then import.
- Updates: copy the existing live EPUB to staging, run `--update-epub` on that
  copy, verify the returned inventory/file, then let Bookbooru replace/ingest
  through its normal path. Do not let FanFicFare rewrite a gallery file in
  place. This is the place to preserve new-chapter efficiency while keeping
  atomic ingestion.
- FanFicFare can report progress to the bridge via its fetch decorator. The
  stock CLI's dot stream is not enough for per-chapter progress. Until the
  bridge exists, Bookbooru shows phases and a cancellable running state, not a
  fake percentage.
- Cancellation must terminate the Python process and anything it spawned.
  A process that exits after cancellation never gets imported.

## Storage and configuration

- Book file: `gallery/FanFicFare/...epub`, added to the existing loader-folder
  map. FanFicFare writes only to `data/fanficfare/jobs/...`; Bookbooru chooses
  the final safe filename and moves the validated bytes through ingest.
- Metadata/history: existing gallery SQLite database and existing download
  history, with namespaced FanFicFare extra data. No new database is needed.
- Ephemeral/possibly persistent provider state: `data/fanficfare/` for jobs,
  bounded logs, and optional cache/cookies if explicitly enabled. Document
  that these files are not part of the book or configuration.
- Configuration: TOML provider settings such as enable/path/config reference,
  not FFF's INI as Bookbooru's primary settings UI. The first version can let
  the user point at a user-managed FFF config for credentials/site options,
  while Bookbooru passes the job-critical overrides explicitly. Later, if
  Bookbooru owns credential UI, write a separate managed INI under data with
  strict permissions. Never copy a user's whole personal.ini into logs or
  metadata.

## Phased plan

**Phase 0 — isolated proof of concept.** Install a pinned FFF CLI outside the
repo. Download one public story into a temp folder. Inspect EPUB OPF and JSON
metadata; verify failure/partial behavior, exact list/tag values and timing.
No Bookbooru UI changes yet.

**Phase 1 — useful optional provider.** External CLI or small bridge, provider
Settings/test, URL page, queue job, staging, artifact validation, scalar
metadata mapping, lossless tag mapping, dedicated provenance/tag source,
`FanFicFare` folder, history/redownload identity, cancel and cleanup. State
clearly that pacing is still the provider's or gate at job level.

**Phase 2 — full provider behavior.** Structured metadata from the Python
bridge, metadata preview, update-from-staged-copy, richer errors, list-page
import and tested per-site mapping.

**Phase 3 — full rate control.** Bridge fetch decorator enforcing Bookbooru's
request min/max, 429 fallback/server header, rolling hour and visible waits;
progress events. Pin FFF versions and add contract tests around hooks.

**Phase 4 — polish/packaging decision.** Optional helper installer for a
private Python environment, version diagnostics, maybe bundling assessment.
Do not add Python to the single Go binary by default.

## Open decisions before implementation

1. Is an external Python installation acceptable for users of the optional
   provider, or must the product eventually ship its own sidecar runtime?
2. Which exact non-AO3 sites are the acceptance targets? Test those adapters,
   not just AO3, because metadata/status/rate behavior differs by adapter.
3. How are credentials handled: point to user-managed FFF config first, or
   build Bookbooru-owned credential storage immediately?
4. Should first release support only fresh downloads and later updates, or
   both from the start?
5. Is a single generic `gallery/FanFicFare/` folder right, or should each
   underlying site get its own folder while staying one provider in the UI?
6. Which tag categories count as required for every site, and which unknown
   adapter fields stay in raw provenance until mapped?

## Acceptance tests for the eventual implementation

- One process per job; one job at a time; queue ordering and cancel work with
  the existing download lane.
- Caught CLI failures with exit 0 never produce a book/history success row.
- Partial chapter errors never import as a complete book.
- Known fixture JSON for at least AO3 plus two non-AO3 adapters maps exact
  authors, fandom/genre/character/relationship/general tags and counters.
- Staged EPUB OPF contains the required subject tags; DB tags match and retain
  Bookbooru categories/provenance.
- New book lands only under `gallery/FanFicFare/`; temp files/sidecars do not
  remain in the gallery; the gallery DB keeps metadata after restart.
- Update creates no second Work for the same site/story id and does not touch
  the live gallery EPUB until validation succeeds.
- With the pacing bridge, request waits are inside the configured inclusive
  min/max, rolling hour blocks the right request, Retry-After is honored, and
  a saved timer change affects the next request/job as designed.
- Missing/mismatched FFF version fails clearly; upgrading FFF requires the
  contract tests before the bridge accepts it.

## Recommendation

Proceed only as an optional provider after a Phase 0 live spike. Use unmodified
FanFicFare in a version-pinned Python bridge owned by Bookbooru; never expose
its UI or trust its CLI exit status. Keep the native loaders. The first
deliverable should prove exact structured tags/metadata and safe staged EPUB
ingest; only then wire in Bookbooru's timers and progress.
