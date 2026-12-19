# Theme rework plan

Status: **implemented — awaiting visual review**

Reference: BookLore was the UI/reader reference for Bookbooru
(`docs/project-brief.md`). We will use its theme families and type direction
as the visual reference, not copy its application code or backend.

## Verified starting point

- Bookbooru has two built-in theme names: `dark` and `light`.
  `dark` is the app's own sheet. `light` is seeded from
  `internal/registry/plugins/themes/light/theme.css`.
- A theme is a stylesheet of CSS custom properties. `ThemeVars` is the
  advertised stable contract; `internal/web/theme.go` adds the older
  booru-specific colour tokens.
- Seeded themes have update-safe behaviour: an untouched seeded copy can be
  replaced by a newer bundled palette; a user-edited copy is preserved.
  Custom themes must keep working.
- The current light palette still uses an old warm-yellow paper background
  and dark-red accent. Its token set is incomplete (`--bg-hover`,
  `--border-strong`, `--wordmark-*`, and many newer component states fall back
  to hard-coded dark values).
- Shared CSS still contains hard-coded colours: about 22 lines in `main.css`
  and 124 in `bookui.css`. Newer downloader and dialog CSS mostly uses tokens,
  but it sits on components whose buttons/panels still contain dark literals.
  That is why the light theme does not cover all new pages and panels.
- The default dark-blue theme is usable but not final: button fills, panel
  hover states, footer text, table rows and the reader chrome need a pass.

## Design decisions to make before coding

1. **One shared token vocabulary.** Keep the existing published variables;
   add optional variables only where a real missing state needs one
   (`--bg-hover`, `--border-strong`, `--panel-alt`, control hover/pressed,
   selection, row striping, reading-paper). Components consume tokens only;
   theme files set values.
2. **Light is paper, not yellow.** Rework the existing `light` name (not a new
   name) to a neutral warm-paper look with dark ink, a restrained accent and
   proper raised panels/inputs. No dark islands on any page.
3. **BookLore-inspired presets.** Candidate first batch:
   `sepia` (reading paper), `meadow` (green-accent light),
   `ocean` (teal/blue light), `amoled` (true-black high-contrast dark).
   Final palette values, names and count follow the BookLore comparison pass.
   Keep `dark` as the default and add a restrained refinement pass for it.
4. **Typography.** Compare BookLore's UI and reading typefaces. Only bundle a
   font if its licence allows redistribution; otherwise use a licensed system
   stack. Separate UI text from reading text; do not force a serif UI font.
5. **Reader consistency.** Audit reader chrome and settings alongside the app
   sheets. Reading-paper themes may share palette values but should not force
   a light reader onto a dark UI or the reverse.

## Phases

### Phase 0 — inventory and reference pass

- Capture the current pages in `dark` and `light`: library, book detail,
  tags/tag detail, settings, download source pages, queue, all histories,
  confirmation dialog, popup notification, help sheet, reader chrome.
- List every visible dark literal and every token not covered by `light`.
- Record the actual BookLore palette/type direction for the chosen presets
  with a pinned reference note. Check font licences before bundling anything.

Exit gate: a token map plus a screenshot inventory that names every broken
surface, with no guessing about what "ugly" means.

### Phase 1 — token foundation

- Complete the built-in palette contract and add defaults for every shared
  component state.
- Replace hard-coded colour literals in shared CSS with tokens; leave only
  category colours and genuinely data-driven colours as literals.
- Rework `light`: neutral page background, clearly separated surface/input
  levels, readable muted text, visible focus/hover states, no dark blocks.
- Re-check the default `dark` theme against the same inventory and fix its
  obvious weak spots without changing its identity.

Exit gate: switching only the palette file cleanly changes every shared
surface; custom themes using the old `ThemeVars` still load.

### Phase 2 — BookLore-inspired presets

- Add the agreed built-in theme files under the registry and expose them in
  the existing theme cluster/settings picker.
- Each preset is palette-only; no page-specific forks.
- Preserve the seeded-theme update rule and do not overwrite edited user
  copies.

Exit gate: every built-in theme renders all sampled pages with readable
contrast and no unstyled panel.

### Phase 3 — verification and polish

- Screenshot matrix: each built-in theme × library, detail, tags, settings,
  downloads main/queue/history, dialog, notification, reader toolbar.
- Programmatic contrast checks for body/muted text, controls, borders,
  selected rows, warnings/errors and success states.
- Test theme selection persistence through a restart and test switching from
  a custom theme.
- Final visual pass for spacing/typography introduced by the new palette.

Exit gate: all matrix entries pass, tests pass, no hard-coded dark surfaces
remain in shared components.

## Acceptance criteria

- `light` is a deliberate neutral paper theme, not a yellow leftover.
- All new book/downloader/downloader-history/settings/dialog/reader surfaces
  change correctly with each built-in theme.
- The agreed new presets appear in the theme picker and persist.
- Existing custom themes continue to load; user-edited copies are not lost.
- No unreadable text or hard-coded dark panel appears in any matrix capture.
- Automated checks cover the token set, theme switching and contrast-critical
  combinations; `go test ./...` passes.

## Non-goals in this pass

- No backend redesign and no replacement of Bookbooru's theme-seeding system.
- No per-page colour overrides for every new feature; if a component needs a
  colour, it belongs in the shared token vocabulary.
- No remote font/CDN dependency. No unlicensed font or copied upstream code.
- No broad visual redesign of layout or reader engine behaviour.

## Implementation record

- Reworked `light` to a neutral white/cool-paper palette based on BookLore's
  default light reference, with the BookLore system UI font stack.
- Added `sepia`, `meadow`, `ocean` and `amoled` built-in presets based on
  BookLore's reference colors. Each includes the complete shared token set,
  category/nav colors, font variables and explicit color scheme.
- Added missing semantic tokens (`--bg-hover`, `--bg-elevated`,
  `--bg-control`, `--bg-control-hover`, `--border-strong`, `--font-ui`) and
  converted the shared component CSS plus downloader sidebar, logs and AO3
  pending states off hard-coded dark colors. Dark preserves its original
  palette values.
- Added `internal/web/theme_test.go`: built-in registration, full token
  coverage, color-scheme declarations and WCAG contrast checks for every
  light preset.
- Verified screenshots for `light` plus each new preset on library, detail,
  tags, downloader and settings; verified the selected theme survives a
  server restart. Demo was restored to `dark` afterward.
