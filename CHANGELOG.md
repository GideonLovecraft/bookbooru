# Changelog

First public release. Earlier monbooru and pre-release history is not published.

## [v1.9.9] - 2026-12-31

### Added
- **Author sort.** The library sort menu now has an Author option. It orders by the book's author case-insensitively, ascending by default, with missing authors last and Name as the tie-break. The direction control can reverse the order. The sort label is localized in English and Russian and the sort is accepted by the API.

### Fixed
- **Gallery sort and book-type controls.** Sorting from the library menu no longer returns a sidebar template error after HTMX swaps. The Book type control now follows the active query after an HTMX search or browser history navigation instead of keeping its previous value.
- **Rejected tags in conflicts and suggestions.** Rejected tags are no longer counted or listed as conflicts or same-name choices, and typing a bare tag name now resolves to a live same-name tag when one exists.
- **Windows moves across drives.** Moving or replacing a book file now falls back to a copy when Windows reports `ERROR_NOT_SAME_DEVICE`, so a gallery and its data folder can live on different drives.
- **Temporary upload files.** API and web multipart uploads now remove their parsed temporary files when the request finishes.

## [v1.9.8] - 2026-12-30

### Added
- **AO3 HTML → EPUB conversion.** AO3 HTML books now have a **Convert to EPUB 3** button. The EPUB keeps the AO3 preface/title page (rating, archive warnings, categories, fandoms, relationships, characters, additional tags, summary and stats) and the afterword as visible pages along with the story chapters. The metadata remains in the book record. Chapter summaries, chapter notes and endnote blocks are preserved, and in-chapter `#endnotesN` links still jump to their note. The HTML chapter parser now handles AO3's native multi-chapter layout, including chapter-range downloads.
- **Server-side AO3 page loading.** Loading an AO3 page, another result page or all pages now runs as a tracked server job with progress, **Cancel** and **Retry**. A browser refresh reattaches to the running load, and pages already loaded are kept after a cancel or failure.
- **Reader notes.** The note bubble is much wider and scrollable, stays open while the pointer moves into it or scrolls, closes after a short grace delay and reopens at the top. The Highlights window separates highlighted text from the personal note and shows chapter/page location; note-backed highlights have a small marker dot. **Oxford Dictionary** replaces the placeholder label, and **Define with Google** opens Google with `Give me definition: <selected text>`.

### Changed
- **Conversions happen in place.** The preview/confirm subpage is gone. FB2 and AO3 HTML conversions confirm in an in-page popup and convert directly; the original file still moves to the trash.
- **Format tags are canonical.** Work format tags live under META. Converting removes the old `html`/`fb2` format tag and adds `epub`, including in the temporary sidecar.
- **AO3 downloads show loader wait timers.** AO3 work fetch, file download, chapter-range download and Download all from URL now report retry waits from the shared loader timers. Empty AO3 search results finish a background scan instead of queueing an empty page.
- **Download failure retries keep their request.** Batch identity and FanFicFare options survive a retry, and FanFicFare failures are keyed by work URL and format.
- Removed the dead FB2 reader code and the unused annotation-overlay toggle.

### Fixed
- **Converted books keep all metadata.** The gallery watcher no longer re-reads a freshly converted EPUB and replaces AO3 rating, warnings, category, status, kudos, dates and origin data with the EPUB's basic metadata. Conversion marks its own paths so the watcher leaves them alone.
- **AO3/Ficbook session messages.** Closing the browser window before the session is saved is stated clearly, and closing it after a saved session is active no longer reports a login error.
- **Obsidian export.** The ISBN field is now spelled `ISBN`, not `ISNB`.

## [v1.9.7] - 2026-12-29

### Changed
- The greeting header is now one compact row: a larger left-aligned logo and title, with the language and theme selectors on the right and the "Bookbooru vX is ready" heading below. The duplicate warning box above the changelog is gone; the old-gallery hint under the gallery list keeps the keep/remove explanation.

### Fixed
- Opening or submitting `/setup` after the greeting was already acknowledged now redirects to the library instead of showing a 404. A greeting tab left open in another window no longer errors when it refreshes or submits again.

## [v1.9.6] - 2026-12-29

### Added
- **Update greeting on every install/update.** The installer marks the greeting as pending, and a version change also opens it. On desktop the greeting shows the current libraries read-only, other old galleries on the computer with keep/remove checkboxes, a warning that unticked old databases are removed, and a collapsible **What's new** section with the latest changelog plus a GitHub link. Current libraries, their AO3 state and their library folders stay untouched; selected old galleries are copied without overwriting the current AO3 state.
- **AO3 result pagination and progress.** AO3 search shows the total work count, total page count, current page and how many works/pages are loaded (for example `Found 80 works · 4 pages · page 1 of 4 · showing 20`). Every AO3 page has a button; clicking an unloaded page loads it. A visible progress box covers page loading, loading all pages, queueing selected works, and both download-all actions. Load failures show the error with a **Retry** button.
- **Grouped loader history.** AO3, FFN, Wattpad, Ficbook, RanobeLIB and FanFicFare history now groups downloaded works by the search or request that queued them, inside collapsible groups. Groups have Open source, Download queue, Redownload all and Delete from history controls; AO3 groups also have Sync tags and Check updates. Old entries without a recorded request appear as an **Earlier … downloads** group. Deleting a group hides only its history; the books and tags stay.

### Changed
- Redownload and AO3 update checks keep the original request batch, so redownloading or updating works does not split or lose their history group.
- History pages show up to 100 works at a time so a normal search request stays in one history group.
- FFN and Wattpad **Download all pages** now start the tracked background scan, like AO3 and Ficbook.

## [v1.9.5] - 2026-12-29

### Added
- **Background scan status.** "Download all from URL" now has a tracked worker for AO3, FFN, Wattpad and Ficbook: each downloader page and the shared Download queue show phase, pages scanned, queued/skipped counts, URL/format, elapsed time, recent results/failures and a Cancel scan action. The top job bar shows a clickable scan chip.
- The Russian README is included in the Windows installer and portable ZIP.

### Changed
- Re-clicking Download all from URL now points to the Background scans card instead of only reporting a duplicate.
- Downloader Source and History lists share one explicit order — AO3, FanFiction.net, Wattpad, Ficbook, RanobeLIB, FanFicFare — and `/downloads` opens AO3. The order is documented in the loader standard.
- Filled primary buttons are flat, use the active theme's accent with white text, and share one style across the app; the downloader sidebar uses the same treatment. Downloader pages no longer use fixed downloader-only colors.

### Fixed
- The theme stylesheet is requested with the active theme name, so switching themes cannot keep serving the previous `/theme.css`; downloader cards, sidebar and buttons follow every built-in theme.

## [v1.9.4] - 2026-12-29

### Added
- **Current galleries are carried by default.** Setup reads the previous Bookbooru configuration and preselects every gallery it actually uses, whatever the gallery names are. The real database, thumbnails and original library paths are copied into the new data folder; book files are not moved. The previous default gallery stays the main library.
- Current AO3 session/cache, paused tag-sync state and download log are carried from the previous data root when current galleries are selected.
- Old databases found on disk are listed separately with their book/tag counts and library folders, unchecked by default. Selecting one keeps it as an extra library; current databases already using the same books are marked so the older copy is identifiable.

### Changed
- **Unselected old databases are deleted after setup succeeds**, together with their thumbnails. Setup failures delete nothing. Current galleries, selected old copies, library folders and the new data folder are protected from this cleanup.
- If an imported current gallery is named `default` and the new installation's empty placeholder already has that name, the placeholder is renamed to `new_library` so the real gallery keeps its name and AO3 state target.
- The greeting now distinguishes current galleries, optional old galleries and the new empty library, and states the old-database deletion rule before submission.

## [v1.9.3] - 2026-12-29

### Added
- **Self-contained Windows install:** the installer lets you choose the install folder (default `C:\Users\<you>\Bookbooru`) and keeps the config, data, logs, plugins and default library inside it by default. No AppData/LocalAppData paths are used for these files unless you explicitly choose one. The installer's folder page can still point data, library, logs and plugins elsewhere, shows whether the chosen data folder already contains a `bookbooru.db`, and stores the choices for updates. Existing configuration is read and preserved.
- `paths.logs_path` (and `BOOKBOORU_PATHS_LOGS_PATH`) makes the logs folder configurable; the Windows installer includes a logs folder field.
- **Old galleries on the greeting page:** the first-run page finds inactive old Bookbooru galleries, shows their book/tag counts, library folder and whether a copy is older, newest or empty, and asks which ones to use. The currently configured live gallery is skipped before its database is opened and is never offered as an old gallery. Selected old galleries are copied into the new data folder and become separate libraries; originals are left untouched. The first selected gallery becomes the main library. Matching AO3 browser session/cache, tag-sync state, download log and download history from the selected old data root are carried over, and the app restarts.
- The installer Welcome page is enabled, matching the app's own greeting on a fresh install.
- The installer stops a running Bookbooru before replacing files and applying paths.
- Uninstall offers to remove Bookbooru application data, logs, settings, themes and plugins while keeping configured libraries.

### Changed
- Gallery databases are copied with SQLite's online backup, so even an interrupted old app leaves a consistent copy; partial copies are rolled back if setup or the config save fails.
- AO3 download log, AO3 tag-sync state and per-work tag-sync history, download-history visibility, and download-failure entries now live in the gallery database. Existing `ao3/download-log.jsonl`, `ao3/tag-sync.json`, `download-history.json`, and `download-failures.json` files are imported automatically and removed.
- Exporting or importing `bookbooru.db` now carries download and tag history with the library. Moving a portable data folder to an installed copy no longer drops it.
- A fresh install no longer creates or seeds a `themes` folder; built-in themes stay embedded in the app. Custom-theme loading code remains for existing setups.

### Fixed
- The installer no longer stops at startup with `Unknown constant "userprofile"`; its default install folder is derived from `%USERPROFILE%\Bookbooru`.
- Upgrading from the old Program Files install now starts the wizard in `%USERPROFILE%\Bookbooru` instead of prefilling the legacy Program Files path.
- Silent installs with `/DIR=` now keep the config, data, logs, plugins and library under the selected install folder instead of the profile default.

## [v1.9.1] - 2026-12-28

### Added
- **Download all from URL** for AO3, FFN, Wattpad and Ficbook. A server-side background crawl follows every result page from the pasted URL, applies the selected format and chapter scope, and queues each page through the normal download queue. The page can be closed; the scan keeps running until the last page.
- Loader timers now expose every retry wait and attempt count: AO3 bot-page retry wait/attempts, AO3 transient attempts plus network and HTTP 5xx retry waits, FFN/Wattpad retry wait/attempts, and Ficbook retry wait/max wait/attempts.

### Changed
- Loader timer changes now take effect during an existing wait. Request spacing and rolling hourly limits are rechecked while waiting; an active 429 fallback is recalculated from its original start. A server-provided `Retry-After` is left untouched.
- AO3 bot-protection pages are retried as bot challenges rather than starting the long HTTP 429 fallback cooldown, even when AO3 sends that page with status 429. Bot retries use their own timer/attempt settings, share request spacing and count toward the hourly budget.
- Saves to the Loader timers page now reset or shorten running spacing, retry backoff, hourly-cap and fallback-429 waits without a restart.

### Fixed
- Changing **Wait after HTTP 429** from 300 seconds to 15 no longer leaves an existing cooldown at the old duration.
- Lowering or disabling **Requests per hour** releases a waiting request immediately when the new limit allows it; lowering it below current use waits only until enough old request starts expire.
- AO3 tag sync, list loading, downloads and background scans share the AO3 queue and limits; FFN/Wattpad and Ficbook retry waits are no longer hardcoded and no longer borrow the 429 setting.

## [v1.9.0] - 2026-12-27

### Added
- Native **Tag cloud** view at `/tag-cloud`, reachable from the main navigation: real tag links are packed into a centred, near-square cloud whose type size follows tag usage and whose text colour follows category (with a Mono option).
- Tag cloud controls for category scope, tag count, Popularity/Random placement, compact `H` / `HV25` / `HV50` / `ANGLE` angle toggles, font, overall text size, size spread and spacing. Settings apply immediately.
- 25 explicit font choices plus **Random by category**, which gives every category one coherent seeded font per load. Quill and Gothic have bundled Cyrillic companions, and the added Windows faces were verified for Cyrillic.
- Saved cloud presets in the browser (dropdown + Save) and **Export PNG**, which renders the placed cloud at 2× resolution with its fonts, colours, rotations and active theme background.

### Changed
- Tag counts are hidden in the cloud; usage remains in each tag's tooltip and accessible name.
- The cloud uses a centered, aspect-balanced layout with overlap-free collision packing for up to 1000 tags, plus a readable weighted-flow fallback for small screens or no JavaScript.

## [v1.8.0] - 2026-12-26

### Added
- Shared chapter range controls for AO3, FanFiction.net, Wattpad, Ficbook, RanobeLIB and FanFicFare: choose a starting chapter, an ending chapter, or both; leaving the end empty downloads through the last chapter.
- Optional file splitting for every loader. Chapter-built formats accept a chapters-per-file count and emit separate files named with `- Ch start-end`; the original title is added as the `series` tag.
- FanFicFare now displays the supported-site list from its installed adapters and rejects URLs whose hostname is not supported before queueing.
- Chapter range and split settings survive failed-download retries.

## [v1.7.1] - 2026-12-23

### Fixed
- FanFicFare browser transport now applies to every normal HTTP(S) document request for all FanFicFare sites, not only FanFiction.net. Cloudflare-handled pages and browser cookies therefore work across providers while FanFicFare remains the selected loader.
- Cookies from Bookbooru's native FFN, AO3 and Ficbook sessions and from the optional Netscape cookies-file field are seeded into the Chrome profile used by the FanFicFare relay. The manual cookie file also supports `#HttpOnly_` entries.
- README, changelog and the FanFicFare integration memo now describe the all-site transport and cookie seeding accurately.

## [v1.7.0] - 2026-12-23

### Added
- Optional **FanFicFare** downloader under Downloads, with its own page, history, live/stored logs, queue integration and `gallery/FanFicFare/` storage. Files, metadata, tags, history and redownload stay attributed to the FanFicFare source.
- FanFicFare output formats: EPUB, HTML and MOBI. `--json-meta-file` is always enabled and imported into the library.
- Per-download options for updating an existing EPUB, forcing a fresh download, verbose debug logs, chapter ranges (`--begin`/`--end`), progress dots and a Netscape cookies-file override.
- Metadata-only preview using `--meta-only --json-meta --no-output`, shown as mapped fields and categorized Bookbooru tags.
- List-page and pasted-URL downloads: discover story URLs with `--list --json-meta` or `--normalize-list`, select results, and queue each through the normal FanFicFare queue.
- Automatic FanFicFare runtime installation/update from the official PyPI release into `data/fanficfare/runtime`, with an auto-update toggle and a SHA256-verified wheel fallback. Python 3 + pip is required; the page links to python.org and bundles neither Python nor FanFicFare.
- A small embedded metadata bridge around unmodified FanFicFare preserves real JSON lists for authors, fandoms, characters, pairings and tags instead of flattened strings.
- Bookbooru's verified FFN browser session is automatically reused as the HTTP transport for FanFicFare’s FanFiction.net requests through a token-protected loopback relay. FanFicFare remains the selected loader and does its own parsing, metadata and EPUB work.

### Changed
- FanFicFare provenance/tags, loader cover matching, tags provenance view, history and redownload identity were added to the existing library database and source registry.
- FFN native browser sessions are refreshed automatically when needed. AO3 and Ficbook native sessions are also reused for FanFicFare requests when available.
- Historical download logs are kept under `data/fanficfare/logs/` and linked from FanFicFare download history.
- FanFicFare previews and list discovery reuse cookies and diagnostics; downloads additionally support chapter ranges and progress dots.

### Fixed
- Removing a temporary downloader sidecar no longer triggers the gallery watcher to re-read embedded metadata and discard database-only download provenance.
- FanFiction.net Cloudflare 403 responses from FanFicFare’s HTTP stack now work through the verified browser relay instead of failing with a traceback or requiring manual cookie export.
- FanFicFare failure messages identify site-level blocks and partial download failures more clearly.

## [v1.6.0] - 2026-12-22

### Added
- Settings → Covers now has persistent cover assignments: per-book custom covers, tag rules, broad ghost and loader rules, and an embedded default fallback. Tag rules can share one cover across multiple tags, and suggested cover tags come with accessible suggestions.
- Optional second search bar for exclusions. Every tag or filter added there gets a leading minus automatically, while the main search stays unchanged.
- Downloads → Loader timers: one saved timing panel shared by AO3, FanFiction.net, Wattpad and Ficbook. Request delay is a random time between configurable inclusive minimum and maximum bounds; HTTP 429 fallback wait and rolling hourly request limits are configurable too. Settings apply immediately, persist in the config, and can be restored to defaults. Existing single-value delay configs migrate to the new min/max fields.
- Ghost books can be deleted with confirmation; the delete dialog can instead save the book as a ghost with `meta:ghost`. `Shift+Delete` skips the confirmation.
- Library statistics now live in Settings → Stats and include book counts and file weight by first-level folder.
- More keyboard shortcuts for book work: `Shift+E` edits metadata, `r`/`R` opens the reader, `F` focuses tag input, `m` opens Rename / Move, `Shift+C` adds to a shelf and `Shift+N` focuses the note.
- Settings forms track real unsaved changes and warn before leaving the page.

### Changed
- Search context now survives navigation through reader links, bookmarks, related books, metadata edit, file attach, settings, global navigation, download pages, download histories and reader close/back actions.
- Downloads are organized into loader-named folders, and AO3, RanobeLIB and other download histories use SQLite-backed library metadata instead of sidecar files.
- Cover rendering now follows custom → tag → ghost → loader → embedded → default precedence, with shared tag keys prefetched once per thumbnail grid.
- Book actions and dialogs were tightened: Delete is explicit, the delete option for ghosts is clear, and labels for destructive actions are more specific.
- Settings navigation and spacing were refreshed, with Appearance & language grouped together and disabled-looking controls made less misleading.
- Suggestion controls and focus states have improved keyboard/ARIA behavior, including listbox active-descendant handling for cover tag suggestions.

### Fixed
- Book metadata edit, reader and attach pages no longer lose the original gallery search or its sort, order and page when used or cancelled.
- Download history titles, pagination, loader tabs, queue links and history back links keep the same search context.
- Save/reset and dirty-state indicators on cover and loader-timer settings now reflect the real save result rather than stale form state.
- Thumbnail and cover fallback selection stays consistent across custom covers, ghost books and loader downloads.

## [v1.5.5.1] - 2026-12-20

### Added
- The Path in Book Details is now clickable: it copies the full file path and shows a `copied` confirmation.

### Fixed
- Collapsed tag categories stay collapsed after a refresh or sidebar update.
- A book's `‹ Books` and top-bar Books links return to its original search, while Books on other pages opens the unfiltered library. The logo still clears the search.
- AO3 tag-sync pass counts are now formatted instead of showing literal `%d` placeholders.

## [v1.5.5] - 2026-12-20

### Added
- Book pages can download an Obsidian Markdown note. It includes the review, full Bookbooru metadata and provenance fields, with tag categories exported as separate metadata lists instead of invalid Obsidian tags.
- Shelves now use a compact add dialog with existing-name suggestions. Each shelf shows up to four other books from that shelf, and removing its last book deletes the shelf.
- Authors page: hovering an author shows the series that imply that author tag, with a delayed close and immediate replacement when moving to another author. Authors without series are marked, with All / With series / Without series filters.
- Series page: series without an implied author are marked, with All / With author / Without author filters.

### Changed
- Book-detail actions are reduced and restyled: Edit and Rename moved into Details, Google is icon-only, Obsidian export is an `MD` button, Favorite was removed from the detail page, and all shared buttons outside the top bar use the compact monospace style.
- Related books use smaller 4:5 covers and are capped at four per author/series group; the same-year group was removed.
- Author and series names on `/authors`, `/series`, book headers and related headings link to canonical tag searches instead of the unused individual author/series pages.

### Fixed
- Archive toggle can be pressed again without refreshing (the swapped button kept the wrong target ID).
- App-wide 125% zoom no longer makes the layout taller than the viewport and breaks scrolling; the Note form and Save note button are reachable at normal zoom, and scroll returns after saving/deleting a note.
- Gallery pagination resets scroll to the top after page changes, and pager links/buttons align on the same baseline.
- Topbar stays available while scrolling and anchor navigation no longer hides section headings beneath it.
- Empty shelves left by earlier membership removals are cleaned up by an automatic shelf-cleanup trigger.

## [v1.5.4] - 2026-12-19

### Fixed
- Reader text no longer clips at the right edge: the reader is excluded from the app-wide 125% page zoom, which made Foliate's measured columns wider than its viewport. Verified for EPUB and MOBI in single-page and two-page modes.
- The reader page counter for books without word/character metadata no longer grows on every zoom: its location-count fallback now has a stable base, so repeated font-size changes settle at the normal 180% maximum instead of overflowing to `NaN / Infinity`.
- The two-page button is now disabled when the reader opens in scroll mode. Leaving scroll mode restores the saved two-page spread instead of leaving the button active but ineffective.
- Two-page spreads now enforce at least a 1 cm column gutter (even when Column gap is set to 0%). Added an optional Page divider setting: the divider is centered between the pages, uses a subtle theme-specific color, matches the rendered text block height, and is hidden in scroll and single-page modes.
- Reader page backgrounds now extend all the way to the fixed bottom bar, and the space below the page is painted with the active theme instead of leaving a dark band.
- Reader chrome, TOC, dialogs, context menus, selection popups, and TTS panels now inherit the active reading theme instead of staying on the app's dark colors. AO3, Ficbook, and Ficbook Dark use the corresponding app-theme palettes; removed Azure and Rosewood, and saved Dawn/Parchment/Gothic choices automatically migrate to AO3/Ficbook/Ficbook Dark.
- The chapter title in the reader header is now centered, uses the book's rendered font, and is much larger (`20–26px`) than the old 12.5px label.

## [v1.5.3] - 2026-12-19

### Added
- The Logs page now has a live log-level selector (Debug, Info, Warning), so debug logging can be enabled or turned off without editing the config.
- Added the `fanfiction` book type. AO3, FanFiction.net, Wattpad and Ficbook downloads default to it; RanobeLIB downloads remain `light_novel`. Existing downloaded books with an empty type get the same default once, and their metadata tags are refreshed.
- Added four more metadata book types: `article`, `textbook`, `non_fiction` and `academic_work`. They are available in the book editor and gallery type filter.

### Changed
- Book-type dropdowns now sort all real types alphabetically by their displayed label in English or Russian, with Unknown/All types kept first.
- Retuned the Ficbook dark accent family to wood tones like Ficbook light: accent, link, warning, wordmark and navigation accents. The charcoal surfaces, text, borders and category colors are unchanged.
- Library cards follow HomeBranch's clean structure: borderless, shadowless covers with title and author directly below. Captions show only title and author, and type/series/word count stay in metadata. Titles no longer reserve a second line; their inherited page-title margin is removed so the cover-to-title gap is truly 2px, and the year is a bottom-right cover badge. Grid covers use a HomeBranch-style 4:5 crop that overrides the natural-fit setting. Generated placeholder covers no longer have the colored side stripe or type/year text. S/M/L cover presets are compensated for the 125% page zoom (128/176/256 CSS px → 160/220/320px before the flexible grid fills spare width).

### Fixed
- Replaced the remaining monbooru cat-girl mascot images with the current Bookbooru character across the empty, search, error and job states, for the dark and light art sets.
- Capped the Logs page output window to a readable scrollable height instead of stretching to the full viewport.

## [v1.5.2] - 2026-12-19

### Fixed
- Ficbook search now uses the live `/search_fanfics?query=…` endpoint. Old `/find?q=…` links are converted, single-word queries are treated as searches instead of story IDs, and next-page detection follows only the same page's pagination link.
- Ficbook downloader now skips native download links when Ficbook marks them disabled (`can-download=false`) and uses the chapter-by-chapter EPUB fallback. UI copy now states that native downloads require an improved Ficbook account.
- Ficbook search results now keep selected works across Next pages, and the Select all on page checkbox reflects only the current page.
- Ficbook chapter downloads now start with a 2-second gap, slow the remaining chapters after any 429, and handle 429/5xx responses with backoff. A 429 starts a shared cooldown (honoring `Retry-After`, otherwise 30 seconds with exponential growth), and Cancel still interrupts the wait.
- Ficbook chapters are now cached under `data/ficbook/downloads/<work-id>/` by stable chapter part ID. Retry and app restart reuse cached chapters without re-requesting them; the cache is removed only after the EPUB and sidecar are written.
- Ficbook queueing now skips up-to-date downloaded works and active/queued duplicates. Forced redownload replaces the existing Ficbook file while preserving Work/Edition UIDs.
- Added the Ficbook download-history page with downloaded-file list, source links and explicit redownload.
- Ficbook search cards now populate author, rating, status, word/page/chapter counts, fandoms, tags, summary, updated date and likes when the card provides them.
- Ficbook now accepts fandom/category, author, tag and collection listing URLs as input, using the existing listing parser and preserving filters/pagination.
- RanobeLIB now checkpoints each parsed chapter by novel, volume, branch and chapter ID. Retry/app restart reuses cached chapters without refetching; forced redownload clears the volume cache, and successful output removes it.
- FFN and Wattpad retry waits now publish the shared `wait_until`/reason fields, so all five downloaders expose the same countdown status.

## [v1.5.1] - 2026-12-19

### Added
- `ao3` built-in theme: white content, deep-red toolbar and links, light-grey filter sidebar and controls.
- `ficbook` built-in theme: cream reading surfaces with a chocolate/wood frame, walnut controls and walnut text selection.
- `ficbook-dark` built-in theme: dark charcoal surfaces with warm gold accents, matching Ficbook's dark interface.

### Changed
- Ficbook presets now carry component styling as well as colours: larger text and compact flat buttons. The light preset uses chocolate/wood framing, a dark-brown top bar/sidebar and walnut controls around cream paper; the dark preset keeps its amber accent.
- The AO3 preset follows its reference screenshots beyond color: deep-red navigation bar with white links, grey controls and filter sidebar, and a larger text scale.
- Shared top bar across all themes and languages: vertically centered logo/title and navigation, a larger 46px logo and 22px Bookbooru title, 16px navigation labels, compact spacing on narrower desktops, and bundled Latin/Cyrillic PT Sans.
- Unified English/Russian interface typography on the bundled PT Sans family across all themes. Tags table rows use larger text, the Action column has room for translated buttons, Rename no longer forces a fixed 6em width, and the Implies Edit control is a centered readable button.
- Preload PT Sans regular and bold before stylesheets and block the fallback paint for UI/tag text, removing the brief bold flash on page refresh.
- Default UI scale is now 125% across pages; the Settings content and navigation are scaled to 150% while the shared top bar stays at 125%.
- Tags header actions are larger, padded, square-cornered and aligned with the Tags title/count, with the ellipsis removed from the labels. The delete-tag confirmation title, warning, primary/alternate labels and `esc` hint are localized.
- First-run greeting page now has a theme picker alongside the language picker; choosing a theme saves it and reloads setup in that theme.
- Debian packaging is now a Go tool (`go run ./packaging/build-deb`) instead of Python; the `.deb` uses gzip-compressed package members.

## [v1.5.0] - 2026-12-19

### Added
- **Theme rework:** completed the semantic token set for shared UI, reworked the built-in `light` theme into a neutral paper palette and refined the default `dark` theme. Added the BookLore-inspired built-in presets `sepia`, `meadow`, `ocean` and `amoled`; old custom themes keep working through the existing theme-variable contract.
- **Theme verification:** added theme registration, token-coverage and WCAG contrast tests plus light/dark/preset screenshot checks.
- **Localization core:** embedded English and Russian catalogues, English-default fallback, CLDR plural handling, server/template translation helpers and a browser message bridge. The UI language is an application setting and never follows the browser locale automatically.
- **Language pickers:** language selection in Settings and on the first-run setup page. Changing the setup language saves it immediately and reloads the greeting page in that language. A new language needs only a catalogue and registry entry.
- **Russian UI:** translated the main chrome, library and book views, settings, categories, shelves, history/logs, reader chrome, book forms, downloaders and histories, tag pages/dialogs and many shared messages. User content, tag names, aliases, category names and tag-like data stay verbatim.

### Changed
- Hard-coded dark colours in shared CSS, downloader panels, logs, AO3 statuses and book badges now use theme tokens, removing light-theme islands.
- Restored book-page hotkeys and adapted the shortcut help; expanded AO3 and Ficbook fanfic glossaries; grouped long downloader help into collapsible sections and unified downloader history styling.
- Gallery sync and the watcher skip non-book media.

## [v1.4.0] - 2026-12-19

### Added
- **FFN and Wattpad downloader parity:** both load search/story pages with Previous/Next and page chips, Load all pages, Download all pages, cross-page selection and persisted page state. Downloads support EPUB and AO3-style single-file HTML, up-to-date/already-queued dedupe, chapter checkpoints with resume, sleep-retry with a live countdown, polite request pacing and history pages with Redownload.
- **Download history and source labels:** FFN and Wattpad have dedicated Download history pages and book-page Redownload support. FFN’s Favorites/Reviews/Follows and Wattpad’s Votes/Reads/Comments are shown in the Details stats grid with source-correct labels instead of AO3 names in the title hero.
- **Unified notifications:** bottom-right toast notifications for success, warning and error messages across the app, including loads, conversions, tag sync and each completed download. Native browser alerts/confirm dialogs were replaced with the centered in-app dialog.
- **Tag category palette:** restored monbooru-style tag sidebar ordering and colors, with colors added to the remaining categories and format/source tags kept under `meta`.

### Fixed
- FFN HTML opens lazily by chapter and FFN HTML exports mirror AO3’s structure.
- FFN browser sessions are hidden after verification, orphaned browser windows are closed after restarts, and completion toasts are not lost when the next queued download starts.

## [v1.3.0] - 2026-12-18

### Added
- **MOBI and AZW3 support:** `.mobi`/`.prc` and `.azw3` are now library book formats. They use the existing Foliate reader and keep progress, bookmarks, annotations, search, display settings and read-aloud through the same reader pipeline. PalmDOC/EXTH metadata (title, authors, publisher, ISBN, summary, subjects, date, language) and the EXTH cover image are parsed in Go; filename/sidecar still fill gaps.
- **AO3 link scope and series expansion:** AO3 search, tag, author, series, bookmark and direct-work URLs now load in the Download page. An **Include series** option follows series linked from the loaded works; series/subscription pages without blurb cards fall back to their work links. Rich search cards show chapters, comments, bookmarks, kudos, hits and the series name.
- **AO3 work updates and metadata:** AO3 history rows now have **Check for updates**, which fetches the work from AO3 and queues only when the chapter count grows. Book pages show the stored comments and bookmarks alongside chapters, kudos and hits. AO3 sidecars already keep those stats; the UI now surfaces them.
- **AO3 download log:** every completed, skipped, failed or cancelled AO3 download appends a JSONL entry under `<data_path>/ao3/download-log.jsonl`; the AO3 history page shows the latest 200, newest first.

## [v1.2.0] - 2026-12-18

### Added
- **In-app RanobeLIB downloader:** a Download page loads a RanobeLIB book URL, shows the novel, tags, translation branches and chapter/volume tree, and saves each selected volume as EPUB + sidecar into the active library. EPUBs embed title/author/language/summary/series/source/tags/cover/chapter images; sidecars carry generic `work_uid`/`edition_uid`, `extra.ranobelib_id`/volume/branch and source URL. OAuth login uses the system browser (bookmarklet captures the existing browser token; token paste fallback). API/image budgets match the reference client (100 API + 400 image requests per 60s, sequential chapters, 5-attempt exponential backoff, Retry-After backpressure). EPUB parsing now reads series, publisher, contributor and year, so a library rebuilt from files keeps them.
- Download page reloads preserve the loaded novel, branch and selected chapters; downloads can be queued while one is running, and the page shows status, chapter count, rate-limit wait/error, Cancel current and Clear queue. The card shows Completed/Failed/Cancelled and a Last download result that survives the job lane and page reloads; EPUB chapter headings/TOC include chapter numbers.
- **AO3 search and queue:** paste an AO3 search URL to scrape its result cards (all tag groups, rating, warnings, categories, summary, stats, series, total count and page links); select works across pages and queue them with a format choice (Auto/HTML/EPUB/PDF/MOBI/AZW3). Only selected work pages are fetched. Uses AO3's official download links (HTML currently; Auto prefers EPUB when restored), writes the generic sidecar with `extra.ao3_id`/`ao3_format`, stats and AO3 tag categories, and honors 429/Retry-After with a process-wide pause. Search/selection persists across reloads; status/queue/last result are shared with RanobeLIB.
- AO3 429 handling now retries search automatically with a visible countdown; queued downloads wait through Retry-After with a job countdown and remain cancellable.
- Download now has separate `/downloads/ranobelib` and `/downloads/ao3` subpages with the source picker in the app’s left sidebar; AO3 files are named `<author> - <title> - ao3_<id>.<format>`.
- **AO3 browser-session connection:** Connect AO3 browser opens a small Chrome/Edge window and saves the guest/Cloudflare browser cookies and user agent outside the repo for search/download requests. Sign in is optional for restricted works. Clear session removes them.
- AO3 Connect now captures a guest/Cloudflare browser session automatically while the window is open, so no account or manual close is required for public works; Sign in is optional for restricted works.
- **AO3 tag hierarchy sync (bounded):** a background job reads AO3 tag pages for tags already on downloaded AO3 works and adds synonym aliases; for relationship tags it also reads the directly listed character pages and adds relationship→character implications. General, character and fandom pages are leaves: their parent/metatag lists and children are never crawled. AO3 tag pages are the source of truth: existing book-created tag rows are adopted as AO3-origin tags and carried alias/merger conflicts are merged instead of left as duplicate canonical tags. Downloaded works keep their own tags; a pass only enriches those definitions and moves membership when AO3 itself marks the tag as a merger/synonym. It runs sequentially with randomized AO3 request spacing and rate-limit waits and can be cancelled.
- **Download history:** `/downloads/ao3/history` and `/downloads/ranobelib/history` are real Download subpages with the shared sidebar. AO3 history shows each work's current loaded/left AO3 tag pages (live while a pass runs), last-pass downloaded/skipped/failed counts, last error, per-work Retry and a Sync-all/cancel control. RanobeLIB history lists downloaded books/volumes. Both have pagination, per-entry **Delete from history**, **Delete all history**, a title link to the local downloaded book and a separate source button. Deleting history removes entries from this page, not the books or their tags.
- **Redownload a downloaded book:** AO3 and RanobeLIB history rows and the book page now have a forced re-download action. It fetches the latest source version, including new chapters, replaces the same library file and keeps its Work/Edition IDs, and recovers files marked missing or corrupted. RanobeLIB re-downloads select every current chapter in the volume; ordinary duplicate RanobeLIB attempts now skip before fetching chapter content.
- AO3 search now keeps loaded result pages as buttons, lets **Load all pages** scan every page without queueing downloads, and still queues all pages incrementally with **Download all pages**. Loaded pages and selections survive reloads, and the result summary shows how many pages and works are loaded instead of only the current 20.
- **Download failures are kept:** each failed work/volume, its source link, error and attempt count is saved across restarts on the Download queue page, with Retry, Retry all failed, Remove and Clear list. AO3 works whose page has no Download menu now report that explicitly (hidden, unrevealed, or downloads disabled) instead of a generic no-format error.
- AO3 tag sync no longer auto-resumes after a restart. The Download page shows the current source tags of downloaded works with no AO3 requests, and the tag-page/alias/parent pass only starts when the user presses the button.
- AO3 tag-sync Cancel is now available for running and paused/resumable syncs; cancelling a paused sync clears its pending state while keeping the cached tag pages.
- AO3 fetches now preserve AO3's adult-consent cookie across its warning-page redirect, so age-gated works load their real work page and Download menu instead of being reported as missing a Download menu.
- AO3 pacing now shows a live countdown on the download queue and on the AO3 search page while the 5–15s request gap or the hourly cap is active.
- The AO3 downloads and tags page now verifies each work tag against the library database: **Synced** means added in the last request, **Pending — cached** includes the diagnostic reason, **Pending — needs fetch** means no page, and **Skipped** covers already-synced and fetch-failed tags.
- AO3 tag sync has **Force refresh all AO3 tags** and per-work **Force tags** actions that ignore the cached tag pages and re-fetch them, updating old definitions. Normal **Sync tags** still reuses cached pages for fetched/ready tags.
- AO3 tag sync now processes tag pages individually and immediately, depth-first: a relationship page is followed by its directly listed character pages, then the next relationship. Cached pages are applied without fetching; a freshly fetched page is applied as soon as it arrives, so a slow or 429-blocked page no longer holds up already available tags. General/character parent lists and children are not traversed.
- The AO3 downloads and tags page now shows **Synced** only for tags added during the last request; tags preserved from earlier passes are shown as **Skipped** (the old Failed bucket is now Skipped). The page polls continuously, updates rows while a pass runs, and uses monbooru's fixed action-flash box to announce each processed tag.
- AO3-imported tag and alias names now use monbooru's import folding for reserved characters (`"` and `*` become `_`), and the sync readiness check uses the same folding. Synonyms that previously failed validation no longer leave cached AO3 pages permanently pending.
- Fetch-failed AO3 tags remain part of the Skipped bucket but are styled red again; already-synced tags that were skipped stay gray.
- Settings → **Downloads** has separate **AO3 tag cache** and **AO3 tag history** actions for all libraries: dropping the cache leaves books/library tags and history alone; deleting history leaves cached pages alone.
- Bookbooru now uses the new character illustration for its topbar logo, favicon, app icon and light-theme branding; the demo server is named **Bookbooru** instead of “bookbooru demo”.
- AO3 tag sync persists its in-progress state, exposes an explicit **Resume tag sync** action after a restart, and keeps a 429 cooldown across restarts. It first applies every cached page whose dependencies are available, without AO3 requests, before starting the network pass.
- **Pending — cached** cards now list the exact reason (missing alias, parent page/tag, implication edge, etc.) so a cached-tag backlog can be diagnosed without guesswork.
- AO3 accepts a direct work link as well as a search URL; Download all pages follows pagination and queues every result. Duplicate AO3 works are skipped unless the source now has more chapters, in which case the existing file is updated in place with the same Work/Edition IDs. Queued downloads execute one at a time.
- **HTML and FB2 now run in the EPUB reader UI:** the existing Foliate reader and its full display settings (theme, typography, columns, pagination, search, bookmarks, highlights, TTS controls) are used for HTML and FB2 as well as EPUB. HTML is adapted in memory — the stored file is not converted — and large chapter containers are split into lazy-loaded sections for faster first render. PDF keeps its fixed-page reader.

### Fixed
- The Windows release is now a real Inno Setup installer: its manifest requires administrator rights before setup starts, it installs for all users under `C:\Program Files\Bookbooru`, creates Start Menu and optional desktop shortcuts, and ships an uninstaller. The installer and wizard use the Bookbooru logo and icon; the installer and portable archive include `bookbooru.ico`, so the tray icon has the Bookbooru logo instead of the generic Windows icon.
- First-run setup now shows the Bookbooru logo, centers its title and uses consistent full-size buttons. New desktop libraries default to `Documents\bookbooru` instead of `Pictures\bookbooru`, and the setup copy says libraries rather than galleries.
- Settings → Desktop now shows the actual Config, Data, Library, Logs and Models paths instead of raw folder chips. Visible gallery wording in Settings and tagger dialogs is now library wording.
- Restored the **Where this tag comes from** graph on tag pages. Its route is wired again and its source lanes now show book-side provenance — metadata, embedded/local book tags, AO3 download tags, RanobeLIB download tags, and AO3 tag pages — instead of the old monloader/tagger lanes.
- AO3 and RanobeLIB downloads now record distinct tag source labels (`ao3` and `ranobelib`) from their sidecars instead of the generic `book` label. Local and embedded book tags stay under `book`; the format tag stays under `book`.
- HTML/FB2 scroll mode now advances to the next or previous chapter when the wheel reaches a section boundary instead of stopping at the end of the current chapter.
- Removed the scroll-mode transition cooldown that could stall fast chapter-to-chapter scrolling; chapter turns now wait for the actual section load instead.
- Selecting a chapter in the chapters list now closes the list and focuses the reader, so wheel scrolling continues into subsequent chapters without an extra click.
- AO3 work fetching now recognizes the adult-content warning even when its Continue control is localized or not a plain link, and retries the work page with `view_adult=true` instead of treating the warning page as a work with no formats.
- Cancel acknowledges immediately, an AO3 work already downloading is no longer queued again, and the rate-limit status distinguishes a fresh HTTP 429 from a cooldown that is still active.
- AO3 request spacing is now randomized between 5 and 15 seconds, with a 240-request rolling hourly cap and the remaining wait and hourly usage shown in the UI. AO3's checked-in Rack::Attack config allows 300 requests per 300 seconds per IP; this client stays well below it.
- AO3 tag parsing now maps the current **Additional Tags** page category to the internal `general` category, so those pages' aliases and parent implications are applied instead of skipped.
- Book edits now preserve source `extra` metadata (AO3/RanobeLIB IDs and download time) in sidecars, so downloaded works stay in history; new AO3 and RanobeLIB downloads stamp that download time.
- Download job progress, last result and the queue now live on their own `/downloads/queue` page instead of under the source forms.
- The queue page now shows the current work's title, source, format and chapter count, and queued items have stable IDs with an individual **Cancel** action (plus Clear queue).
- A completed AO3 download now records the work's real title in the queue page's last-result card instead of the search placeholder.
- Added a `/logs` page that tails the app log; server/portable runs now write the same log file under `<data_path>/logs/bookbooru.log`.
