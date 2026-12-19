# UI localization plan

Status: **in progress — localization core and language selector are implemented**

## Verified starting point

- There is no localization package, message catalogue, language setting or
  language picker today. `<html lang="en">` is hard-coded in shared page
  shells.
- The web UI is server-rendered Go templates plus HTMX: 98 template files,
  roughly 8,345 lines. User-visible strings also live in Go handlers
  (flash/notice/error text) and in top-level JavaScript (download status,
  confirmation dialogs, shortcut help, glossary text, popups).
- Book titles, authors, series, tags, notes, bookmarks, annotations and
  downloaded content are user data, not UI strings, and must not be translated.
- English stays the default. Russian is the first complete second locale.
  Adding a later language must be catalogue-only, not a code branch.

## Architecture

1. **Catalogues.** Add an embedded catalogue per locale, e.g.
   `internal/i18n/locales/en.json` and `ru.json`. English is the source and
   fallback. Keys are stable, dotted, surface-scoped names; values carry only
   presentation text.
2. **Translator.** A small `internal/i18n` package loads catalogues at start,
   resolves a locale, exposes a `T(key, args…)`/plural helper, and reports
   missing/extra keys. Use the already-present `golang.org/x/text/language`
   for locale matching and plural categories; no new translation framework.
3. **Per-request locale.** Resolve locale from the saved language setting
   before rendering, bind the translator to that request/render, and pass it
   into templates. Missing keys fall back to English and are recorded by the
   coverage test; raw key names must never reach the browser.
4. **Templates.** Replace hard-coded UI text with translator calls, including
   aria-labels, titles and placeholders. Dynamic sentence fragments are
   replaced by whole-sentence messages with placeholders where grammar needs
   it (important for Russian).
5. **JavaScript.** Expose the active locale's small message table to the page
   and a `t()`/plural helper for popup notifications, confirmations, shortcut
   help and other client-generated text. Use `Intl` for locale-aware
   number/date display where feasible. Never bake English strings back into
   JS-created DOM.
6. **Settings.** Add an "Interface language" selector (English, Русский) with
   native language names. Persist the choice, reload the current page, and
   expose future compiled catalogues automatically. Default remains English;
   do not silently switch on browser Accept-Language.
7. **Validation/error boundary.** Server-side user-facing validation and
   action notices become keys at the presentation boundary. Internal logs
   stay English. Underlying service error text is translated where practical
   or mapped to a UI message rather than leaking raw English.

## Phases and exit gates

### Phase 0 — inventory and catalogue skeleton

- Extract all template/Go/JS UI strings and group them by surface.
- Define key naming and interpolation/plural rules, including Russian plural
  forms (one/few/many/other).
- Add catalogue loader, fallback, coverage tests and a key extraction/report
  helper. No visible UI change required yet.

Exit gate: a locale can be selected in code and one small template/JS surface
renders in English or Russian through the shared mechanism.

### Phase 1 — application chrome

- Language selector + persistence.
- Navigation, sidebar, footer, page titles, global search, selection bar,
  confirm dialog, popup notifications, help sheet structure.
- Client `t()` bridge with HTML-safe interpolation.

Exit gate: switching English ↔ Russian changes the chrome without reload
artifacts or raw keys; setting survives a restart.

### Phase 2 — library and metadata

- Library/gallery cards, filters, sorts, pagination, bulk action dialogs.
- Book detail: actions, tabs/sections, metadata labels, shelves, notes,
  related books, editions/files, add-tag form.
- Tags, tag detail, categories, authors, series, shelves, hidden history,
  duplicates, imports, settings screens and their dialogs.

Exit gate: no English UI label remains on these core workflows in Russian,
outside user data and deliberate proper names.

### Phase 3 — reading

- Reader toolbar/ARIA titles, TOC/bookmarks/annotations panels, display
  settings, TTS/OCR controls, page/percent labels, context menu, reader
  status messages and reader-generated notices.
- Keep ebook content, author/book metadata and bibliographic language intact.

Exit gate: reader chrome and feedback switch languages; reading content and
book metadata do not.

### Phase 4 — downloads and notifications

- All downloader sources, queue, history, auth instructions, source help,
  Ficbook/AO3 glossaries, queue actions, errors and statuses.
- Preserve AO3 tag controls and tag/hierarchy meaning; only surrounding UI
  prose is translated. AO3/Ficbook term names remain recognizable.

Exit gate: every downloader route/history and dialog is localized, including
JS-generated popup messages.

### Phase 5 — Russian completion and QA

- Complete the Russian catalogue for every discovered UI string.
- Automated checks: key parity, placeholder parity, plural categories,
  no raw keys in rendered HTML, English default unchanged.
- Screenshot smoke pass in both locales on key pages; long-Russian-string
  layout check (buttons, nav, dialogs, toasts).
- Document how to add a new locale (copy `en.json`, add `xx.json`, no code
  changes).

Exit gate: Russian workflow has no mixed English chrome, English is
unchanged, tests pass, and a new locale would only need a catalogue.

## Translation rules

- Do not translate user content, tag names, source identifiers, file paths,
  MIME/formats, keyboard key names or code tokens.
- Tag names, aliases, category names and tag-like metadata values are data:
  never pass them through `t`/`bbT` or auto-wrap them. Translate only the
  surrounding UI label, legend or explanation. Glossary term names from
  external sites (AO3 English terms, Ficbook Russian terms) stay verbatim.
- Translate UI labels, help prose, errors, confirmations, empty states,
  tooltips and placeholders.
- Catalogue messages must be complete sentences where Russian case/gender
  agreement matters; no concatenated English fragments.
- Preserve placeholders, HTML escaping and `<code>`/`<strong>` semantics.
- Missing translation: use English fallback and report it; never blank.
- Do not bulk-translate toast payloads. Technical diagnostics (request
  failures, backend errors, HTTP/status details, model/download diagnostics)
  stay in their original source form; translate only user-facing labels,
  confirmations and short success messages where it clearly helps.
- Focus remaining effort on text visible on screen. Do not spend passes on
  tooltips, aria-only labels, settings-only internals or hidden dialogs
  unless the user asks for them.

## Acceptance criteria

- English default remains unchanged.
- Language selector offers English and Russian, persists, and updates UI
  without developer tools or config editing.
- Russian is complete across navigation, library, metadata, reader chrome,
  downloads, dialogs, notifications and help panels.
- No raw translation keys, missing-key blanks or mixed-language primary
  workflows.
- Catalogue coverage checks and `go test ./...` pass.
- Adding another language requires one locale catalogue only.

## Non-goals

- No translation of book contents, downloaded chapter text, tags, notes or
  other user-authored data.
- No per-user account language profiles in this pass; one application-level
  language setting is the initial scope (revisit if multi-user settings
  become first-class).
- No runtime machine translation and no external translation service.
- No forced labels for third-party source branding beyond translating their
  surrounding instructions.

## Progress record

Implemented in Phase 0–1 so far:

- `internal/i18n`: embedded English/Russian catalogues, `T`/`TP` template
  helpers, CLDR plural selection through `golang.org/x/text/feature/plural`,
  English fallback, locale normalization and catalogue parity tests.
- `server.language` config setting (English default) and
  `POST /settings/language`; the settings picker lists compiled locales and
  reloads the page on change. The setting survives a restart.
- Root page `lang`, translated navigation/footer labels and pluralized footer
  counts, translated shortcut-sheet title and the new language selector.
- All 110 shortcut-sheet headings/labels plus the page-jump, library-switch
  and shared dialog-close affordances are catalogue-backed; verified in
  Russian and restored to English.
- Book detail is localized: actions and confirmations, editions/formats,
  add-copy dialog, tags/bookmarks/notes, details/stats, shelves, related books,
  rename/move dialog, empty states, tooltips and Go-generated book
  type/status/rating labels. Verified by a Russian screenshot and restored.
- Library page header and main controls are localized: search placeholder,
  book-type filter, sort menu and `sortLabel`, favorites/random/viewer
  buttons, select-mode/batch action bar, result/status strip, per-page/thumb
  controls, pagination, save-search dialog and the merge preview dialog.
  A count-format bug found by the Russian screenshot was fixed and covered by
  a word-only plural regression check.
- Library cards and empty states are localized: selection/alt labels,
  favorite/missing/ghost/similarity badges, shelf titles, preview errors,
  upload drop zone, cluster select/unselect controls and inbox/search/empty-
  library messages with pluralized page counts.
- Categories page is localized: table/description, add form, rename/delete/
  cleanup dialogs, built-in label, colour/ordering accessibility labels and
  row actions. Its JS cleanup counts, confirmations, order-live label and
  result toasts now use `bbT`; tag/alias/implication counts use Russian plural
  categories.
- Shelves page: main grid, search/sort, shelf cards, empty state, rename and
  order dialogs; shelf detail header, book counts, manage-dialog framing and
  empty-shelf state. Shelf manager rows and inline JS rename/reorder/delete/
  generate failures and confirmations are localized.
- History page (stats, rows, empty state) and Logs page (description, follow
  toggle, missing-file note, log-reader status and pluralized byte count) are
  localized.
- Book edit/create form (all field labels, book type/status/rating options,
  hints, save/create/cancel), attach-file page and FB2→EPUB conversion page
  are localized.
- Reader chrome: toolbar tooltips, find bar, chapter/bookmark/highlight
  dialogs, display settings (font/size/line height/margins/width/columns/
  justify/hyphenate), note/context menus, selection highlights, TTS and OCR
  panel labels/buttons/notes. Reader-engine JS status messages still pending.
- Download sidebar and shared shell: sidebar section labels, sources, queue/
  history links and history title count are localized. Author/series book
  listing: book count, tag/manage-alias labels, all-authors/all-series link
  and empty state.
- First-run setup page localized: path prompt, access choices/hints, launch
  options and open button; its root `html lang` now follows the UI locale.
- Taxonomy listing pages: localized author/series counts and empty states.
  FFN and Wattpad downloader bodies: session status/connection buttons,
  format controls, help text, pagination/queue controls. Downloader JS
  messages and remaining source pages still pending.
- FFN, Wattpad and RanobeLIB download-history pages: local titles/leads,
  kickers, metadata labels, redownload/source/delete controls and empty
  messages.
- Ficbook page: browser-session status/actions, URL placeholder, help text,
  pagination/queue controls and glossary framing/group headings localized.
  All glossary definitions are translated (inline code styling for tag-type
  names was reduced to plain text).
- AO3/RanobeLIB main download page: RanobeLIB sign-in/DevTools auth controls,
  novel loader, AO3 session controls, tag-hierarchy controls/help, AO3 link
  loader/formats/help, pager/queue controls, queue/last/failed-download
  headings and actions, and glossary framing/group headings. AO3 glossary
  definitions are now translated too; the live tag-count summary still needs
  translation.
- Tags page main view: sidebar filter labels/hints, bulk action bar, table
  headings, badge labels and row actions, empty state and first bulk-category
  dialog labels. Bulk alias/merge/imply/clean, create tag/alias, reject/delete
  and PTR lookup dialogs are localized too. Tags inline JS messages still
  had a follow-up pass: scope labels, merge confirmations, selection errors
  and batch failure toasts use `bbT`; selected-tag counts use Russian plural
  forms.
- Tag detail page static sections/actions are localized: aliases/implied
  relationship headings, no-relations empty states, notes/recent-books
  sections, relation-row/group action titles, badges and loading/empty text.
  Small tag dialogs are localized: rename/new-name/keep-alias, make-global
  explanation and actions, implications add/remove wording and PTR lookup
  labels. Technical failure/check toasts stay in their source language.
- AO3 history page: header actions, sync-state legend/note, per-work action
  labels/titles, progress/stat labels, tag-group summaries, log heading and
  empty states are localized. Technical error payloads stay source-language.
- Tag usage panel: Applied by/Source/Kind/Images column labels, origin kinds
  (implied/user/implication/auto/source/manual) and usage empty states are
  localized. Tag names remain verbatim data.
- Small partial batch: folder-cleanup confirmation/actions/plural summaries,
  tag-origin rules heading/hint, reusable batch-dialog labels/placeholders
  and plugin-button tab/close labels are localized.
- Tagger UI: config-dialog tabs, library scope, threshold controls and help,
  mapping filters/editor labels, reset/export button labels, label-rows
  headings/status/actions and tagger stats labels are localized. Tagger
  label names/model outputs remain verbatim; technical errors stay English.
- Tagger workers and add-worker dialog: worker/pairing tables, approve/deny,
  enable/disable, pause/resume/remove actions, connection guidance, fields
  and helper labels are localized. Worker names/addresses/states and model
  outputs remain verbatim.
- Visible library sidebar text: Sources, Folders, Saved Searches, [more],
  Tags heading and the Add tag placeholder (no tooltip/aria-only changes).
- Settings top is localized: sidebar tabs, page heading, General form and
  ignore dialog, Downloads cache/history maintenance rows, Models header,
  folder hint and table headers, plus the shared environment-pinned hint.
  Shared Desktop controls (folders, launch/tray options, restart/stop) and
  the Libraries table plus add/rename/delete/export/import dialogs are
  localized and visually verified in Russian.
  Plugins/Authentication headings, token table, password section and pairing
  request framing are localized.
  Maintenance rows now use source-text translations for titles, descriptions,
  verbs, badges, confirmations and confirmation notes; Maintenance subheads,
  Schedule labels/actions and Stats headings/table labels are localized too.
  Plugin/companion row badges, state labels, API/Web URL fields, pairing hints
  and enable/pause/remove actions are localized.
  Schedule mode descriptions/status lines, pairing countdown and the model
  manager's status/download/remove JS messages now use `t`/`bbT` too.
  Still pending in Settings: import-progress JS text and a few inline
  confirmation strings.
- A client catalogue bridge (`bb-i18n` JSON + `bbT()` in `base.js`) with
  runtime-verified Russian plural forms.
- Toast groundwork: plain-text server flash helpers (`writeInlineFlash`,
  `writeFlashOOB`, `setFlashHeader`) translate source-text keys through
  `i18n.T`; `showActionFlash` and `showConfirm` pass visible text through
  `bbT`. Cancel/OK default labels are localized, ~69 common toast/confirm
  messages have Russian translations, and a flash-helper regression test is
  in place. More server-generated and JS confirmation messages still need
  catalogue entries.

Remaining: the rest of the chrome/help-sheet strings, library and metadata
surfaces, reader chrome, downloads/handlers/notifications and complete
Russian coverage/QA from the phases above.

## Final audit note (round 40)

- Full `go test ./...` passes; working tree clean on `main`, 63 commits ahead
  of `origin/main`.
- Theme workstream is complete (token themes, built-in presets, token/contrast
  tests and screenshot verification recorded in the theme plan).
- Localization is not fully complete: 43 template files still contain no
  `t`/`tp` calls. Active visible-text candidates include `detail_sidebar`,
  `detail_danger_zone`, `viewer`, `booru_endpoints`, `job_status`,
  `collection_order`, `scheduled_lookup` and `tag_list`. PTR/image-era
  surfaces are intentionally excluded.
- Remaining work also includes some visible inline JS strings, settings
  import-progress text, and final Russian QA. Technical toast diagnostics,
  tooltips/aria-only labels and settings-only internals are intentionally not
  bulk-translated.
- Download-page follow-up: fixed page title/queue title and lead/tail intro
  copy (previously raw template variables), translated Failed downloads /
  Queued downloads headings, and localized AO3 current-tag summary counts
  with Russian plurals.
- First-run setup now has a language selector on the greeting page. Changing
  it persists the language immediately and reloads setup in that language;
  the options come from the same locale registry as Settings. Verified with
  a temporary first-run instance switching English -> Russian.
