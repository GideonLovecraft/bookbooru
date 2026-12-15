# Downloader / bookloader plan (Phase 2)

Status: plan only. No core bookbooru code changes are required for the MVP.

## Goal

Add an optional book downloader that writes a normal book file plus its sidecar into a
bookbooru gallery. Bookbooru's watcher does the ingestion, work grouping, tags, metadata,
covers and reader work. The downloader never opens or mutates the library database.

The downloader lives in a separate repository, `bookloader`, as a small Go binary. Source
parsers are allowed to break without forcing a bookbooru release.

```
bookloader
  config: gallery path, source settings (cookies optional)
  search -> choose works -> fetch -> write EPUB + JSON sidecar
                                           |
                                           v
                              bookbooru watcher ingests both
                              metadata, tags, work grouping, reader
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
2. **AO3 — second source.**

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

The reference is MIT-licensed, so a fork may keep its notice; a Go port may copy
isolated parser/API logic with attribution. It has no test suite, so our fork/port
still needs recorded-response fixtures and contract tests.

Recommended implementation for source #1: **fork/adapt this downloader rather than
rewriting its API/auth/EPUB stack**. Add a bookbooru output mode (sidecar, target
gallery, UID policy, non-interactive CLI flags) while keeping bookbooru core
untouched. If a single Go binary is a hard requirement, port only the
API-discovery/auth/novel+chapter/EPUB subset later; the sidecar contract stays the
same.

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

Each source is an adapter behind one interface: search, work metadata, fetch to EPUB.
Source base URLs and optional cookies live in the local `bookloader` config, not in the
repository. No DRM bypass. Respect site terms, robots/rate limits and the user's access
rights; fetch only works the user can download normally.

AO3 notes (for the second adapter):

- AO3 has no official public API; search and work pages are HTML.
- Use the work page's own EPUB download link rather than rebuilding an EPUB from chapter
  HTML for the first version. Revisit generated EPUBs later if metadata/cover control is
  needed.
- Optional login cookie for restricted works; never committed.
- Rate limit and sequential requests with backoff; no aggressive parallel crawling.
- Search supports title/author/tag filters and adult-work handling.

## Output contract

- File: `<source>_<id> - <Title> - <Author>.epub` (for AO3:
  `ao3_12345 - Title - Author.epub`) plus the same-stem `.json` sidecar.
- Sanitise Windows-reserved names/characters and truncate safely; filename is only a
  convenience, identity is in the sidecar.
- Sidecar tags contain source tags, not derived format/language tags. Bookbooru adds
  derived tags itself.
- Write to a temporary name, validate the file, then rename EPUB and sidecar into the
  gallery. Never leave a partial book file for the watcher to ingest.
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

### Search and fetch

- Search returns source id, title, author, language, words, chapters, status, tags and
  URL.
- Fetch accepts a source id or URL and writes the EPUB + sidecar.
- Batch fetch runs sequentially, records per-item success/failure and continues on a
  failed item. Retries use bounded backoff.
- Cancellation stops between files and leaves no partial files.

### Dedupe and updates

- Before writing, scan the configured gallery's sidecars for the source URL/id.
- Already present: skip by default.
- Explicit `--update-sidecar` refreshes metadata in the sidecar only; it does not replace
  the EPUB, UIDs, or user-edited files.
- `--force` is for a user-requested re-download of the file only; the default never
  overwrites.
- Do not auto-merge a new fetch into an unrelated existing work. The user can use
  bookbooru's Add copy/format/edition if they want it grouped differently.

### CLI and UI

MVP: CLI.

```
bookloader search "query" --source <name>
bookloader fetch <id-or-url> --source <name>
bookloader fetch --batch ids.txt
```

Local web UI is a later step (search list, selected queue, status/retry), in the same
separate binary. Bookbooru can later add a thin “Downloads” link/page, but the core does
not need to know about sources.

## Bookbooru core changes

MVP: none. Sidecar-first loading and work/edition grouping already exist.

Possible later additions only if needed:
- a Downloads link to the external bookloader UI;
- indexed source identity for searching/de-duplicating existing works;
- an explicit “refresh source metadata” action.

## Testing

- Recorded HTML fixtures for search and work pages; parser tests without live network.
- Mock HTTP server for rate limiting, retries, 404/429, restricted works and EPUB body.
- Filename sanitizer tests (Windows reserved names, length, Unicode).
- Sidecar contract tests: generic UIDs, `extra.ao3_id`, `source` URL, no derived tags.
- Integration: fetch into a temporary gallery, start bookbooru on it, verify work
  grouping, metadata, tags, Source link, reader and no duplicate on a second fetch.
- CI has no live source requests.

## Milestones

1. **M0 — contract:** this plan, a minimal `bookloader` skeleton and a fake source that
   writes a fixture EPUB + sidecar; verify bookbooru ingests it.
2. **M1 — RanobeLIB (first source):** adapt the reference CLI/API path; novel/volume
   metadata, branch selection, chapter fetch and EPUB generation; sidecar with
   `extra.ranobelib_id`, volumes and source URL; fixtures and integration test.
3. **M2 — AO3 (second source):** HTML search/work parser, official EPUB download,
   AO3 sidecar (`extra.ao3_id`, source URL), optional cookie, rate limiting.
4. **M3 — batch/queue:** batch file/ids, retries, status, update-sidecar; optional local
   web UI.
5. **M4 — polish:** second-source edge cases, documentation, optional bookbooru link.

## Open decisions before coding

1. Implementation for RanobeLIB: fork/adapt the MIT Python downloader (recommended for
   speed), or port its API/auth/EPUB subset to Go for a single binary?
2. CLI first (recommended) or use the reference GUI first?
3. Standalone `bookloader` repo (recommended) or embed the downloader in bookbooru?
4. Default when a source id already exists: skip (recommended) or update sidecar?
5. Default volume handling: one work per volume (recommended) or one work containing
   all volumes?
