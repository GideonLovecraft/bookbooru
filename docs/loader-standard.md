# Loader standard — all current and future downloaders

Status: normative reliability and quality bar. Date: 2026-12-19.
Applies to RanobeLIB, AO3, FFN, Wattpad, Ficbook, and every loader added later.
The downloader pages list sources in this order: AO3, FanFiction.net, Wattpad,
Ficbook, RanobeLIB, FanFicFare. `/downloads` opens AO3. Keep Source, History
and the landing page in the same order.

The point of this memo is that reliability must be a shared contract, not
something rediscovered source by source. A new loader is not finished when its
happy path works once. It is finished when it behaves correctly in the cases
below.

## Why this standard exists

An Ficbook download of the 44-chapter work **«Я исправлю тебя»**
(`01991aa9-c7cd-7bc2-9c31-fdb09145fb52`) fetched chapters 1–13 and then hit
HTTP 429 on chapter 14. Clicking Retry requested chapter 1 again. Thirteen
already-completed chapter fetches were thrown away.

That must never happen in any loader. An interruption caused by a rate limit,
network error, Cancel, or app restart may stop the job, but it must not discard
completed page/chapter work. Retry must resume from the first unfinished page,
not from the beginning.

## Non-negotiable loader contract

### 1. Input, identity and selection

- Accept every work-discovery input the source exposes: canonical record URL,
  documented short form (ID or query), search URL, and listing pages such as
  fandom/category catalogs, author works pages, tag pages and collections.
  Reject or explain unsupported hosts clearly; do not reject a listing merely
  because it is not the search endpoint. Preserve its filters and pagination
  query string.
- Keep the source's own ID separate from Bookbooru's random `work_uid` and
  `edition_uid`.
- Search may use HTML or an API, but must be sequential and respect rate
  limits. Follow pagination; do not stop at page one silently.
- Keep user selection while paging, reset it for a genuinely new search, and
  make “select all” reflect the current page. Do not show metadata fields that
  the source did not provide.
- Queueing is the only action that starts a download. Reload/refresh/search
  must not start one.

Acceptance cases:

1. A Ficbook fandom/category URL such as
   `https://ficbook.net/fanfiction/movies_and_tv_series/garri_potter` loads its
   works instead of returning "not a Ficbook search or story URL".
2. A Ficbook author page such as `https://ficbook.net/authors/2699956` loads
   that author's works with the same metadata parsing as a search result.
3. The exact site search URL
   `https://ficbook.net/search_fanfics?query=obsession` loads its results and
   preserves `query`; `&p=N` and other filters remain intact. A bare query,
   direct work URL, bare ID and legacy `/find` link continue to work, and
   foreign hosts are still rejected.

### 2. Durable page/chapter cache and resume (hard requirement)

Every successfully fetched and parsed page/chapter must be persisted before the
next source request.

- Store under the app data directory, scoped by source and stable source record
  id: `data/<source>/downloads/<safe record id>/…`.
- Key each cache entry by the page/chapter's stable source identity, not only
  by position in the list. Position can change when a work is revised.
- Write atomically. A half-written page must never become a cache hit.
- On retry, a cached entry must bypass the network fetch completely. A hit may
  display in progress, but must not call the source URL again.
- Keep the cache across failed fetches, cancellation, EPUB-build failure and
  app restart. Clear it only after the final output file(s) and sidecar have
  been written successfully.
- Ordinary Retry reuses the cache. Only an explicit force/re-download may
  discard or replace it. A failed update must leave the previous good output
  intact.
- A missing or empty cache file is a miss for that page only. A read/save
  failure must be reported, not silently converted into a re-fetch.

Acceptance cases:

1. Cache pages 1–13. Page 14 fails. Retry: pages 1–13 make **zero** source
   requests; the request starts at page 14 and the finished output contains
   all pages in order.
2. Cancel after page 13, restart the app, then Retry: resume starts at page 14.
3. A cache entry for a removed/reordered old page is not attached to a
   different page at that position.
4. Output and sidecar are written atomically. The cache disappears only after
   both are successful.
5. Force re-download ignores/replaces cached pages; an ordinary retry never
   does.

### 3. Rate limits, retries and pacing

- Fetch pages sequentially by default. No unbounded parallel chapter crawl.
- Start with a conservative pacing gap. A 429 is a stop signal, not an
  invitation to try again immediately.
- Honour `Retry-After` (seconds or HTTP date). Without it use exponential
  backoff with a 30-second floor and a bounded ceiling.
- A 429 sets a process-wide/source cooldown shared by all requests of that
  source. Retry the same page only after the cooldown; never restart the whole
  work.
- After observing a 429, increase the pacing for the remaining pages instead of
  returning to the old speed.
- Only retry temporary failures: 408, 429, 5xx and transient network errors.
  Never automatically retry 400/403/404 or a login page.
- The download status must expose the wait deadline and reason (the shared
  `WaitUntil`/`WaitReason` fields), so the UI can show a countdown.
- Cancel must interrupt both a network wait and a cooldown promptly, without
  issuing another request or deleting completed cache entries.

Acceptance cases:

1. Mock 429 with `Retry-After: 42` issues no request for the wait, then retries
   that same page once. The status endpoint reports a wait deadline.
2. Mock 429 without the header waits 30s; repeated throttling grows the wait,
   capped. Never more than one request in flight per source.
3. Cancel during the wait returns promptly, reports Cancelled, makes no further
   request, and leaves cache intact.
4. A normal multi-page source run is sequential with its configured gap.

### 4. Progress, queue, failure and recovery

- The queue is single-lane and persistent in memory; batch items run one at a
  time. One failed item is recorded without changing the completed files of
  other items.
- Job status includes current item, pages/processed count, message, wait
  countdown, and the last result (completed/failed/cancelled).
- A failure says exactly which page failed and why. If progress is cached, say
  that Retry resumes at that page. Never imply work was lost when it was kept.
- A retryable rate limit or temporary error must not lose state. Retry of a
  failed job resumes at the first missing cached page. If the whole output was
  already written, normal queueing must skip it rather than duplicate it.
- Prevent the same source record/format from being queued twice while active.

### 5. Output contract

- Write to temporary files, validate, then rename EPUB and sidecar into the
  gallery. A watcher must never ingest a partial book.
- EPUB carries its own metadata: title, author, language, description, series,
  source URL, cover, all source tags as `dc:subject`, chapter/TOC structure and
  chapter count. Sidecar adds generic Work/Edition UIDs, source-specific extra
  IDs, categories and richer metadata. Either alone must be usable.
- Do not put derived tags such as format/language/source into the sidecar tag
  list; Bookbooru derives those itself. Source tags keep their original names
  and map to the source's categories.
- All fetched pages appear in order. Preserve images/cover when supported. A
  chapter fetch failure leaves no partial final EPUB.

Acceptance cases:

1. A downloaded file imports with correct title, author, tags, cover, source
   URL and chapter count.
2. Ficbook's tag categories (fandom/general/relationship/character/direction)
   arrive in the library; system tags are added by Bookbooru.
3. Rebuild the library from files alone and the same metadata/tags remain.
4. Failed EPUB build/write leaves the old output (if an update) intact.

### 6. Existing work, updates and re-download

- Before queueing/downloading, find an existing gallery record by the source's
  stable ID (e.g. `extra.<source>_id`) and format.
- Skip a normal download when the recorded page/chapter count is already at
  least the source's.
- If the source has more pages, or the user explicitly re-downloads, update in
  place while preserving Work/Edition UIDs. Do not create a duplicate copy.
- A forced re-download must replace both content and source metadata.
- If the old record is missing/incomplete, report it instead of guessing or
  silently overwriting an unrelated work.

### 7. Source history and explicit redownload

- Provide a per-source history page for sources that keep downloaded records:
  filter by source, show status/time/title, link to the book, allow explicit
  redownload.
- Do not advertise History in the UI until routes/templates work.

### 8. Authentication, secrets and privacy

- Prefer a browser-session cookie for sites where a browser login is required.
  Do not store site passwords in config/JSON; use an OS credential vault only
  if explicitly requested and implemented.
- Never log, return, put in sidecars or commit cookies/tokens. Respect the
  site's access rules; do not bypass a paid/account-only feature.
- Report login-required and Cloudflare-challenge cases as actionable errors.

### 9. Formats and metadata choices

- Offer only formats the loader can actually build/obtain correctly. Do not show
  fake choices for links the site disables for this account.
- If several formats are offered, each needs a round-trip test and a consistent
  sidecar/metadata contract.
- Search result cards should expose the metadata the source provides (author,
  rating, status, word/chapter counts, fandoms). Never invent absent values.

### 10. Tests, fixtures and release gates

- Unit tests for URL parsing, search/list parsing, pagination, retries,
  cooldown/cancel, cache hits/misses, and metadata/tag mapping.
- Fixture-based offline tests for rate limit and failure cases. Live tests are
  opt-in and never required in CI.
- One end-to-end integration test per loader: fake source → queue → cache →
  resume → EPUB/sidecar → watcher ingestion → tags/metadata.
- CI tests must not make live source requests or wait on real 30-second
  backoffs.
- New loaders must update this memo's matrix and ship the P0 cases above.

## Source status against the standard (2026-12-19 audit)

| Capability | RanobeLIB | AO3 | FFN | Wattpad | Ficbook |
|---|---|---|---|---|---|
| Durable page cache / resume | **yes** — per-volume/branch chapter checkpoints | native file download (no chapter cache needed for normal EPUB) | **yes** (`chapterCheckpoint*`) | **yes** (same helpers) | **yes** — chapter checkpoints by part ID |
| Visible rate-limit wait | WaitInfo in limiters | WaitInfo/pacing | **yes** — shared retry countdown | **yes** — shared retry countdown | **yes** — WaitInfo exposed in shared status |
| Existing-work skip/update | `findRanobeExisting` | `findAO3Existing*` | `findFFNExisting` | `findWattpadExisting` | **yes** — lookup, skip, forced in-place update |
| Per-source history page | yes | yes | yes | yes | **yes** |
| Search + paging + card metadata | yes (API) | yes | yes | yes | yes |
| Tags into library | yes | yes | yes | yes | yes (verified) |
| EPUB/sidecar metadata | yes | yes | yes | yes | yes (verified) |

This matrix is an honest snapshot, not a claim that every other loader is
perfect. Any capability lacking above is a candidate to fix in the shared
standard; Ficbook is the active work item.

## Implementation order for the current Ficbook case

1. **P0 — cache/resume — implemented.** Shared `chapterCheckpoint*` helpers,
   Ficbook directory per work ID, stable chapter-part ID keys, atomic writes,
   reuse on retry, cleanup after final output, Cancel-safe.
2. **P0 — visible cooldown — implemented.** `WaitInfo` is exposed in
   `/downloads/status` so the shared UI can show a countdown while retrying.
3. **P1 — dedupe/update and duplicate queue protection — implemented.**
4. **P1/P2 — history (implemented), search-card metadata, any remaining source parity.**

## Recheck notes (code audit)

- FFN defines `ffnCheckpointDir`; FFN and Wattpad now use the shared
  `readChapterCheckpoint` / `writeChapterCheckpoint` helpers. Both append
  cached HTML without fetching and remove the checkpoint dir after output
  succeeds. Ficbook now uses the same helpers via `ficbookCheckpointDir` and
  `ficbookChapterCheckpointKey`.
- AO3 and RanobeLIB expose WaitInfo; shared `downloadsStatus` already has
  `WaitUntil`/`WaitKind`/`WaitReason`. Ficbook's `WaitInfo` is now wired into
  that status for 429 cooldowns.
- Ficbook now has `findFicbookExisting`, `ficbookShouldSkip`,
  `ficbookQueueMatches`, `startFicbookRedownload`, and a history page at
  `/downloads/ficbook/history`; the main Ficbook page still uses the shared
  downloads body.
- Ficbook search, pagination, cross-page selection, chapter fallback, EPUB,
  sidecar, tag ingestion and search-card metadata are verified and must not
  regress.
- Ficbook listing-page forms were verified live: the fandom page
  `/fanfiction/movies_and_tv_series/garri_potter` parsed 41 works and the author
  page `/authors/2699956` parsed 10 works. `FetchListing` now accepts
  `/fanfiction/...`, `/authors/...`, `/tags/...` and `/collections/...` listing
  URLs; the old "not a Ficbook search or story URL" rejection was the gap.
- The exact site search URL `https://ficbook.net/search_fanfics?query=obsession`
  was verified live: 31 works, first result "Как второстепенный герой приручает
  одержимого герцога…", next URL with `p=2`. Search URLs must never be rejected
  as non-search inputs.
- RanobeLIB now reads/writes the shared chapter checkpoint helpers via
  `ranobeCheckpointVolumeDir` / `ranobeCheckpointBranchDir`; the key is the
  stable chapter ID inside a volume/branch directory. The offline fake-API test
  cached chapter 1, failed on chapter 2, and a fresh client retry requested only
  chapter 2 before cleaning the cache after EPUB success.

## Remaining follow-up candidates after the 2026-12-19 cache audit

- **FFN and Wattpad rate-limit visibility:** implemented via the shared
  `retryWaitInfo` state set by their retry callbacks. `/downloads/status` now
  publishes `wait_until`, `wait_kind=retry` and a source-specific reason, so
  the shared UI can show a countdown like AO3/RanobeLIB/Ficbook.
- **AO3:** uses a direct native file download rather than chapter-by-chapter
  assembly, so a chapter cache is not applicable to that path. If a fallback
  chapter path is added later, it must follow the same checkpoint contract.
- No loader may regress the P0 cache/resume contract: a retry must make zero
  source requests for pages already stored in its checkpoint.
- This standard will be applied to every future loader before its first
  release; deviations need an explicit reason and a test.
