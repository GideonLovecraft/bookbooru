# Downloader page plan (Phase 2)

Status: RanobeLIB download page implemented in this checkout; AO3 remains source #2.

## Goal

Add a downloader page inside the bookbooru web UI. It downloads books from a source and
saves the EPUB plus sidecar into the configured library gallery. Bookbooru's watcher
does the ingestion, work grouping, tags, metadata, covers and reader work.

Everything is Go inside bookbooru: no Python, no PyQt, no CLI, no separate service. The
page is the UI; source adapters are Go packages behind the page.

```
bookbooru web UI: Download page
  URL/id -> novel info -> branch/volume/chapter selection -> Download
                                      |
                                      v
                    EPUB + JSON sidecar written into the library
                                      |
                                      v
                    watcher ingests -> work page / reader / tags
```

## Identity — do not overload `work_uid`

`work_uid` and `edition_uid` are **generic bookbooru identities**. They are random IDs
generated once for a work/edition and are not source IDs.

- Never use `ao3:<id>` (or any source ID) as `work_uid` or `edition_uid`.
- Store source-specific identity separately:
  - `extra.ao3_id` = the numeric AO3 work id (source-specific field).
  - `source` = the full work URL, shown in the book page's Source link.
- A source adapter may define its own `extra.<source>_id` field; it must not pretend to be
  a work UID.
- UIDs are written only when the loader creates a new work/edition. If a sidecar already
  has UIDs, keep them. Re-downloads reuse the existing UIDs and files.
- Existing-work detection is by source identity (`source` URL + `extra.ao3_id`), never by
  `work_uid`. If a matching source record exists, skip it by default.
- If source identity matches an existing file but the file has no sidecar UIDs, do not
  invent a new work and do not overwrite anything; report it and require an explicit
  decision (skip or update the sidecar after the user confirms).

bookbooru already stores `source` and free-form `extra` on `book_metadata`; no schema
change is needed for this. Source links already render in Details.

## Sources

Order:

1. **RanobeLIB (ranobelib.me) — first source.**
2. **AO3 — second source.** Search results are AO3 HTML pages (20 works/page); no API. The
   download page accepts an AO3 search URL, so AO3's own tag includes/excludes, language,
   rating and sort are the filter language. Each result card supplies all tag groups,
   summary, stats, series and work link; only selected work pages are fetched.

### RanobeLIB reference implementation

[zeroma25/ranobelib-downloader](https://github.com/zeroma25/ranobelib-downloader) (MIT)
is a complete Python client for the same source. It already has:

- API base address discovery from the site's own scripts, with a cached fallback;
- optional account login/token handling (keyring or encrypted local file);
- novel metadata, translation-branch selection, volumes and chapter selection;
- chapter caching, cover and in-chapter image download, image optimisation;
- EPUB/FB2/HTML/TXT creation, including one-file-per-volume mode;
- CLI and PyQt GUI, with API/image limits and server-pause handling.

It is **not** a bookbooru loader:

- it has no sidecar output, generic `work_uid`/`edition_uid`, source id or Source
  link contract;
- it writes generic downloads, not a configured bookbooru gallery;
- it has no AO3 adapter.

The reference is MIT-licensed, so isolated parser/API logic may be ported with
attribution. It has no test suite, so the Go implementation still needs
recorded-response fixtures and contract tests.

Implementation for source #1: **Go, not Python**. The reference is a porting and UI
behavior reference only; no Python venv, no PyQt, no embedded browser. Its PyQt window is
replaced by a bookbooru Download page.

### Authorization — in the current browser, never an app window

The reference's only awkward point is its embedded PyQt WebEngine login. The Go
loader must not have that:

- The Download page's **Login / Authorize** action uses the system browser, not a
  webview. RanobeLIB only accepts its fixed `ranobelib.me` callback (a local
  callback is rejected by the OAuth server), so the page also offers a one-click
  bookmarklet: after signing in on RanobeLIB it reads the browser's stored `auth`
  token and sends it back via a URL fragment. A token or callback URL can still be
  pasted manually.
- Store the token in the OS credential store when available; otherwise in an encrypted
  local file outside the repo. Never write it to the gallery, sidecar, logs, or git.
- `fetch` fails with a clear "login required" message and an auth hint when access is
  restricted.
- A small controlled Chrome/Edge window (persistent profile in app data) is the
  primary desktop path: it opens RanobeLIB's own login page, captures the browser's
  stored `auth` token, and closes. The bookmarklet is the fallback, especially when
  the server has no desktop session.

### RanobeLIB mapping

- `extra.ranobelib_id` = numeric novel id from the URL
  (`https://ranobelib.me/ru/book/26690--...` → `26690`).
- `extra.ranobelib_volume` = volume number when the novel has volumes.
- `source` = the novel URL.
- `series` = novel title; `series_index` = volume number.
- `translator` = selected translation branch/team; branch identity may also be
  kept in `extra.ranobelib_branch_id`.
- Default output: one book per volume, so each volume gets its own generic
  `work_uid`; this is a series of works, not one work containing every volume.
  A single-file whole-novel option can be added later.
- Translation branches are a source choice. Bookbooru has one edition per
  language; switching branches is an explicit metadata/update operation, not
  two parallel editions of one work.
- RanobeLIB EPUBs are generated from chapters (the site has no official EPUB
  endpoint like AO3), so chapter parsing, images, cover and TOC are part of the
  adapter rather than the AO3 path.

### RanobeLIB tags

- Collect **all novel-level tags returned by the source API** (genres/themes and any
  other tag-like fields), not just the title/author/series.
- Put them in **both**:
  - the EPUB as `dc:subject` metadata (so the book file is self-describing), and
  - the sidecar's `tags` as `{name, category}`; default category `general` unless the
    source field maps to an existing category.
- Record the exact field mapping in a fixture/test so a site change is visible.
- Keep `translator`/translation team as metadata; do not add bookbooru's derived
  author/series/year/format/language tags to the sidecar.
- A sidecar metadata refresh may replace source-owned tags; user-added tags remain
  bookbooru edits (sidecar is not the only source of truth). Update behaviour is
  explicit, like the rest of source metadata.

Each source is an adapter behind one interface: search, work metadata, fetch to EPUB.
Source base URLs and optional cookies live in the local source settings, not in the
repository. No DRM bypass. Respect site terms, robots/rate limits and the user's access
rights; fetch only works the user can download normally.

AO3 notes (for the second adapter):

- AO3 has no official public API; search and work pages are HTML.
- Use the work page's own download links. The format picker offers Auto, HTML, EPUB, PDF,
  MOBI and AZW3; Auto prefers EPUB and falls back to HTML. During the 2026 outage AO3
  offers HTML only, so the downloaded file is stored as HTML (bookbooru reads it).
- Browser-session connection: a small Chrome/Edge window opens AO3. Guest mode
  captures the public/Cloudflare session as soon as the page loads and closes the
  window; no AO3 account is needed for public works. A separate Sign in action
  waits for login for restricted works. The app saves cookies + user agent in the
  data directory (not the repo). Search and downloads then send the same session
  cookies.
- Rate limit and sequential requests with backoff; no aggressive parallel crawling.
- Search supports title/author/tag filters and adult-work handling.
- Fetch the work page only for selected works; respect 429/Retry-After and remember the
  pause process-wide. Search retries automatically after the advertised pause with a
  visible countdown; queued downloads wait through it and keep a job countdown.
- AO3 tag hierarchy sync is bounded: it reads AO3 tag pages only for source tags on
  works already downloaded here, then follows their parent and metatag chain and
  creates parent implications and synonym aliases. It runs as a background job, one
  tag page at a time, with the same rate-limit waits; it is not a full-fandom crawl.
  Fetched tag pages are cached under the data directory; a rerun reuses them, and
  an interrupted sync resumes after restart.

## Output contract

- File: RanobeLIB uses `<source>_<id> - <Title> - <Author>.<ext>`; AO3 uses
  `<Author> - <Title> - ao3_<id>.<ext>` plus the same-stem `.json` sidecar.
- Sanitise Windows-reserved names/characters and truncate safely; filename is only a
  convenience, identity is in the sidecar.
- Sidecar and EPUB tags contain source tags, not derived format/language tags.
  Bookbooru adds derived tags itself.
- Write to a temporary name, validate the file, then rename EPUB and sidecar into the
  gallery. Never leave a partial book file for the watcher to ingest.
- **The EPUB carries its own metadata, not just the sidecar:** title, author, language,
  summary/description, year/date, translator/team as contributor, series and
  series-index, source URL as an `http` identifier, cover, all source tags as
  `dc:subject`, and the chapter/TOC structure. The sidecar adds the richer fields
  (`work_uid`/`edition_uid`, `extra` source ids, tag categories, ratings/warnings/
  stats); neither the EPUB nor the pair depends on the library database.
- A library rebuilt from the files alone (no DB) must still recover title/author/
  language/summary/series/tags/source/cover from the EPUB.
- The downloader does not write to the inbox unless a source has no title/author and the
  user chooses triage; normal fetched books land in the library.

Generic sidecar fields (existing bookbooru contract):

| Field | Meaning |
|---|---|
| `work_uid` | generic random work UID, generated once |
| `edition_uid` | generic random edition UID for this language/format edition |
| `is_original` | true for the edition fetched from the source |
| `language` | source language code |
| `title`, `author` | source work metadata |
| `series`, `series_index` | source series when present |
| `summary` | source description/summary |
| `source` | canonical work URL (Source link) |
| `extra` | source-specific IDs, e.g. `{"ao3_id": 12345}` |
| `status`, `words`, `chapters` | source progress/stats |
| `rating`, `warnings`, `category` | source classification fields |
| `kudos`, `hits`, `bookmarks`, `comments` | source stats |
| `published`, `updated` | source dates |
| `tags` | source tags with bookbooru categories; no derived tags |

AO3 tags: fandom, relationship, character and freeform tags are stored as source tags
(general category unless a matching category is chosen); AO3 rating/warnings/category
map to the existing book metadata fields. The exact mapping gets a test table.

## Behaviour

### Rate limits / anti-bot

Match the reference client's budgets rather than tight polling:

- **100 API requests per 60 seconds** and **400 image requests per 60 seconds**,
  in sliding windows shared by all page previews and downloads in the process.
- Chapter fetching is sequential by default (no parallel chapter flood).
- Server `Retry-After` / 429 / 503 backpressure pauses the relevant bucket; the
  response `X-RateLimit-Limit` / `X-RateLimit-Remaining` headers are respected.
- Retries use the reference schedule: max 5 attempts, 2s base backoff (4s for 429),
  exponential with jitter; only 408/429/5xx/network failures retry, other 4xx do not.
- Token requests and `/auth/me` use the same API budget; images use the image budget.

### Page flow

- RanobeLIB first version accepts a novel URL or numeric id (the reference downloader
  has no search either); source search can be added later.
- A source adapter may offer search returning source id, title, author, language,
  words, chapters, status, tags and URL (AO3 search is planned for source #2).
- The page shows the novel card, translation branch, volume/chapter tree, cover and
  chapter-image options, download button, queue/progress and per-item errors — adapted
  from the RanobeLIB downloader UI.
- Download writes EPUB + sidecar into the library; the page links to the resulting work
  once the watcher ingests it.
- Reloading the page keeps the loaded novel, branch and chapter selection in browser
  storage; the active job and queue come back from the server.
- A download can be queued while another is running (both are in the same API budget).
  The page shows current status, chapter count, rate-limit wait and errors, can cancel
  the current job, and can clear queued jobs. The queue is in-memory (lost on restart).
- The last finished download keeps its status/summary on the page even after the job
  lane dismisses the live job; the card heading changes to Completed/Failed/Cancelled.
- Downloaded EPUB chapter headings and TOC entries include the source chapter number
  (`1.2. Name`), falling back to `number_secondary` when the API omits `number`.
- Batch downloads run sequentially unless the source/rate limit allows more, record
  per-item success/failure, continue on a failed item and retry with bounded backoff.
- Cancel stops between files and leaves no partial files.
- AO3 selected works are queued as individual items, so one failed work does not stop the
  rest. Search results and selection survive a page reload; the queue/status/last-result
  cards are shared with RanobeLIB.
- AO3 accepts a direct `/works/<id>` link as well as a search URL. "Download all pages"
  follows search pagination and queues every result; jobs remain strictly sequential.
- AO3 duplicate detection skips an existing format while its chapter count is at least
  the source's; if AO3 now reports more chapters, the existing file is overwritten in
  place with the same Work/Edition UIDs.

### Dedupe and updates

- Before writing, scan the configured gallery's sidecars for the source URL/id.
- Already present: skip by default.
- An explicit **Refresh metadata** action refreshes metadata in the sidecar only; it does
  not replace
  the EPUB, UIDs, or user-edited files.
- An explicit **Re-download file** action is for a user-requested replacement only; the
  default never overwrites.
- Do not auto-merge a new fetch into an unrelated existing work. The user can use
  bookbooru's Add copy/format/edition if they want it grouped differently.

### In-app Download page

The intended route is `/downloads`. It uses bookbooru's existing layout,
jobs/progress, CSRF and auth, and writes only into the configured library free of local
path assumptions.

Source credentials are a separate, local source setting. They are never shown in the
page after entry, never written into book files/sidecars, and never committed.

## Bookbooru core changes

- A Go downloader package (RanobeLIB adapter first) with sidecar/UID/source-tag writer.
- EPUB metadata parsing extended for series/series-index, publisher,
  contributor/translator and year (tags and the HTTP source identifier are already
  read), so a database rebuilt from files alone keeps them.
- Routes/handlers for the download page, metadata preview, queue/progress, and
  auth/token actions.
- Reuse the existing jobs manager and watcher; no library schema change is required for
  the MVP.

Later additions only if needed:
- indexed source identity for searching/de-duplicating existing works;
- a persistent download history;
- anchor/refresh source actions on existing works.

## Testing

- Recorded HTML fixtures for search and work pages; parser tests without live network.
- Mock HTTP server for rate limiting, retries, 404/429, restricted works and EPUB body.
- Filename sanitizer tests (Windows reserved names, length, Unicode).
- Sidecar contract tests: generic UIDs, `extra.ao3_id`, `source` URL, no derived tags.
- **Files-alone test:** import a downloaded EPUB with no sidecar and no prior DB;
  title, author, language, series, tags, source URL and cover survive. Add the sidecar
  and verify categories/extra fields refine the same work.
- Integration: fetch into a temporary gallery, start bookbooru on it, verify work
  grouping, metadata, tags, Source link, reader and no duplicate on a second fetch.
- CI has no live source requests.

## Milestones

1. **M0 — contract:** this plan, the in-app downloader package/page skeleton and a fake
   source that writes a fixture EPUB + sidecar; verify bookbooru ingests it.
2. **M1 — RanobeLIB (first source, Go):** port API discovery/auth/chapter/EPUB
   subset; system-browser authorization + token fallback; novel/volume metadata,
   branch selection, chapter fetch, cover/images, EPUB generation with embedded
   metadata and all source tags as `dc:subject`; sidecar with `extra.ranobelib_id`,
   volumes, tags and source URL; fixtures and integration test.
3. **M2 — AO3 (second source):** HTML search/work parser, official EPUB download,
   AO3 sidecar (`extra.ao3_id`, source URL), optional cookie, rate limiting.
4. **M3 — batch/queue:** batch URLs/ids, retries, page progress/status, refresh-source
   metadata and re-download actions.
5. **M4 — polish:** second-source edge cases, documentation, optional bookbooru link.

## Implemented choices

1. Page: `/downloads` in bookbooru.
2. Login: system-browser authorization flows — small Chrome/Edge window or the
   RanobeLIB bookmarklet; token/callback paste remains available.
3. Existing source id + volume: skip; no automatic overwrite/merge.
4. Volume handling: one work per volume, with the novel as series and volume as
   series index.
