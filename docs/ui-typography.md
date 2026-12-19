# UI typography

Short references behind the library-card type scale:

- [Apple Human Interface Guidelines — Typography](https://developer.apple.com/design/human-interface-guidelines/typography):
  use one UI typeface, avoid light weights, and use size, weight and color
  for hierarchy.
- [Material Design 3 — type scale](https://m3.material.io/styles/typography/type-scale-tokens):
  Title Medium is 16/24, Body Medium 14/20, Label Medium 12/16.
- [WCAG 2.2 — Contrast Minimum](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html):
  normal text needs at least 4.5:1 contrast.

Bookbooru keeps the bundled PT Sans Regular/Bold as its one UI family
(Latin/Cyrillic). Only the real 400 and 700 weights are used for cards.

| Card role | Size / line height | Weight | Color |
|---|---|---|---|
| Title | 16px / 24px, up to two lines | 700 | `--fg` |
| Author | 14px / 20px, 8px below the title | 400 | 88% `--fg` mixed with 12% `--bg` |
| Metadata chips | 12px / 16px | 400 | `--fg-dim` |

Measured against each built-in theme's card surface: the author color is at
least 7.8:1 and metadata is at least 5.3:1. Titles use the highest-contrast
foreground; authors are still clearly visible instead of being a tiny dim
caption. The title does not reserve an empty second-line slot: short titles
stay compact, and authors follow their own title at the same 8px gap.

The grid caption is title + author only. Book type, series and word count
remain in the book's metadata/details instead of appearing as extra rows.
Cards are borderless and shadowless like HomeBranch: the rounded cover,
title and author are the whole card. Grid covers use a 4:5
`object-fit: cover` crop like HomeBranch rather than showing uncropped.

Cover-size presets are checked against the global 125% page zoom: S/M/L use
128/176/256 CSS px, giving a 160/220/320px baseline after zoom before the
flexible grid distributes spare width.
