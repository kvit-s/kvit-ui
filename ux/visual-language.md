# Visual language for the mockups

The HTML mockups in [PATTERN.md](PATTERN.md) use the library's colours
and sizes so a proposed layout can be compared with an application window.
`tools/tokens-to-css` writes `tokens.css` from `kvitui/tokens`. The classes
in `frame.css` use those values for controls, text and charts.

## Token map

Every colour token keeps its field name in `Tokens`, kebab-cased. `WindowBackground`
becomes `--window-background`, `AxisAttentionText` becomes `--axis-attention-text`.
The table below gives the ones a mockup actually reaches for; the stylesheet carries the full
set, including the five code-highlighting colours a mockup of the document panel would need.

| `Tokens` field | CSS variable | dark (default) | light |
|---|---|---|---|
| `WindowBackground` | `--window-background` | `#1e1e1e` | `#ffffff` |
| `PanelBackground` | `--panel-background` | `#252526` | `#f4f4f4` |
| `ListBackground` | `--list-background` | `#212122` | `#fafafa` |
| `PopupBackground` | `--popup-background` | `#2d2d30` | `#ffffff` |
| `ChipBackground` | `--chip-background` | `#37373a` | `#f2f2f0` |
| `TextPrimary` | `--text-primary` | `#e8e8e8` | `#1a1a1a` |
| `TextSecondary` | `--text-secondary` | `#c8c8c8` | `#555555` |
| `TextMuted` | `--text-muted` | `#a8a8a8` | `#666666` |
| `TextFaint` | `--text-faint` | `#848484` | `#999999` |
| `Border` | `--border` | `#3c3c3c` | `#dddddd` |
| `BorderStrong` | `--border-strong` | `#5a5a5a` | `#b0b0b0` |
| `HoverTint` | `--hover-tint` | `#333336` | `#ebebeb` |
| `FocusTint` | `--focus-tint` | `#263544` | `#eaf2fb` |
| `FocusRing` | `--focus-ring` | `#58a6ff` | `#1f6feb` |
| `SelectionTint` | `--selection-tint` | `#2d4356` | `#dce8f5` |
| `Accent` | `--accent` | `#5c9fe0` | `#4a90d9` |
| `Link` | `--link` | `#6fb1ff` | `#2970c8` |
| `Danger` | `--danger` | `#e06c60` | `#b3261e` |
| `Success` | `--success` | `#5abd82` | `#27ae60` |
| `Warning` | `--warning` | `#e0a34c` | `#f39c12` |
| `AddedText` | `--added-text` | `#6cc086` | `#1f7a3d` |
| `RemovedText` | `--removed-text` | `#f0847a` | `#b42318` |
| `AxisAttention` | `--axis-attention` | `#d9a04c` | `#d99a3d` |
| `AxisAttentionText` | `--axis-attention-text` | `#e6b877` | `#b06a10` |
| `AxisAgent` | `--axis-agent` | `#4aa3a3` | `#4aa3a3` |
| `AxisAgentText` | `--axis-agent-text` | `#7cc7c4` | `#1f7a7a` |
| `ScopeDiscovered` | `--scope-discovered` | `#a37fd4` | `#8a5cc0` |
| `SignalHard` | `--signal-hard` | `#e06c60` | `#c0392b` |
| `SignalSoft` | `--signal-soft` | `#e0a34c` | `#d99a3d` |
| `SignalHygiene` | `--signal-hygiene` | `#a37fd4` | `#8a5cc0` |
| `HatchAlt` | `--hatch-alt` | `#1e1e1e` | `#ffffff` |

Two pairs deserve a note. Each axis has a **bar hue** and a **text hue**: the bar hue is what
a filled bar is painted with, and the text hue is a shifted version legible as small type on
the theme's background. Attention text in light is `#b06a10`, much darker than the bar's
`#d99a3d`; in dark it is `#e6b877`, lighter. A figure printed in the bar hue would be
unreadable in one theme or the other, so `.figure--attention` and `.figure--agent` use the
text hue and `.bar` uses the bar hue. And `--hatch-alt` is the stroke colour of the hatch
that marks an upper bound; it is the theme's own background colour, which is what keeps the
hatch visible on every ground a bar can sit on.

Sepia and high contrast are in the stylesheet as `.theme-sepia` and `.theme-contrast` with
their full tables. High contrast is the accessibility check: pure black ground, white body
text, white structural borders, a yellow focus ring. Rendering a mockup with
`class="theme-contrast"` on `<body>` is the cheapest way to prove that nothing in it depends
on colour alone.

## The default theme

The default theme is dark. Set the class on `<body>` to `theme-light`,
`theme-dark`, `theme-sepia` or `theme-contrast` to choose a theme.

## Type

The type scale is seven roles, each a size in pixels at the default interface size of 12,
taken from `Interface` in the `tokens` package. A mockup asks for a role rather than doing
arithmetic.

| Interface role | CSS variable | px | Where it is used |
|---|---|---|---|
| `Caption` | `--type-caption` | 10 | kind tags, counts |
| `Small` | `--type-small` | 11 | chip labels, sub-lines |
| `Body` | `--type-body` | 12 | row text, prose |
| `Strong` | `--type-strong` | 13 | a name, an emphasised row |
| `Title` | `--type-title` | 15 | a section heading |
| `Headline` | `--type-headline` | 17 | a pane title, the wordmark |
| `Display` | `--type-display` | 20 | a page title |

The stylesheet includes aliases for earlier type names. Use the seven
roles above in new mockups. Keep the local font stacks from `frame.css`
so the browser can render the page offline. Use the monospace family
for identifiers and code.

## Density

The following sizes apply at the default interface size of 12 px.

| Measure | CSS variable | px | `Interface` method |
|---|---|---|---|
| view outer margin | `--view-margin` | 16 | `ViewMargin` |
| gap between columns | `--column-gap` | 14 | `ColumnGap` |
| gap between stacked blocks | `--stack-gap` | 7 | `StackGap` |
| shell header | `--header-height` | 52 | `HeaderHeight` |
| breadcrumb strip | `--breadcrumb-height` | 34 | `BreadcrumbHeight` |
| project row | `--row-height` | 56 | `RowHeight` |
| expanded milestone line | `--row-height-sub` | 48 | `RowHeightSub` |
| disclosure or triage line | `--row-height-compact` | 24 | `RowHeightCompact` |
| tab | `--tab-height` | 30 | `TabHeight` |
| milestone chip | `--chip-height` | 17 | `ChipHeight` |
| kind tag, count chip | `--tag-height` | 16 | `TagHeight` |
| confidence tag, bucket chip | `--pill-height` | 15 | `PillHeight` |
| compact axis bar | `--bar-height` | 7 | `BarHeight` |
| full axis bar | `--bar-height-wide` | 9 | `BarHeightWide` |

Radii are `--radius-bar` 2, `--radius-chip` 3, `--radius-control` 4, `--radius-card` 6,
`--radius-pill` 8. Every separator is one pixel of `--border`; the rule under a column header
row is `--border-strong`.

For a two-line row, use a bold name and a smaller description in
`--text-muted`. A single line can use `.row--slim`.

## Time charts

In a chart of work time, distinguish time a person spent on the task
(`AxisAttention`) from elapsed time for an automated task (`AxisAgent`).
They can overlap. Give each its own row, label and scale.

Use `.bar` for the track. Set `--spent` and `--remaining` to percentages
of a scale shared by the rows in that column. The spent part is solid
and the remaining part has an outline. For an upper bound, add
`.is-bounded` to the spent part and prefix the number with ≤.

Use `.figure` for the label. Its tabular numerals line up across rows.
For a chart of hours, show whole hours at 10 h and above and one decimal
below. A percentage needs a denominator. For example, show completed and
open counts next to the progress bar.

## Missing measurements

Use `<span class="dash"></span>` for a missing value. Leave the track
empty and omit the unit. Show a measured zero as 0 with its unit.

## Status colours

Use `--signal-hard` for something the reader can act on immediately,
`--signal-soft` for a decision and `--signal-hygiene` for cleanup.
For ordinary waiting, use muted text and say what needs to finish.
Reserve `--danger` for errors such as a file the app cannot open.

## Interactive states

The application distinguishes four states, and a static mockup cannot hover, so the
stylesheet exposes each as a class you paint deliberately.

- **A link** is `--link` coloured with no underline. `.is-hover` on it turns it `--accent`
  and underlines it. Every drill-in in the application is a link of this kind, including the
  project name in a ledger row.
- **A row** is transparent, `--hover-tint` under the pointer (`.is-hover`), `--focus-tint`
  when it holds keyboard focus (`.is-focus`). A row that expands carries `▸` / `▾` at its
  left, in a fixed 14 px slot.
- **A button** is `.btn`: 26 px, one-pixel `--border-strong`, `--footer-background` fill.
  `.btn--primary` fills with `--accent` and takes `--on-accent` text. `.btn--quiet` drops the
  border and is what the header tools (`?`, `↻`, `⛭`) look like. Keyboard focus is a two-pixel
  `--focus-ring` outline, which `.is-keyboard-focus` paints.
- **A tab** is a pill at `--radius-control`; the current one fills with `--selection-tint` and
  goes bold. A count riding on a tab is a `--signal-soft` badge.

A screenshot cannot respond to a pointer. Make essential information
visible at rest and draw a separate example when a hover or focus state
matters.

## Checks

- Keep fonts, styles and images local. Inline small symbols as SVG.
- Use named colours and sizes. Check all four themes, especially high
  contrast. Every distinction needs a shape, label or pattern as well
  as a colour.
- Explain abbreviations and give each row a readable title before any
  identifier. Check that text fits at the intended window size.
- Run `./render.sh` and inspect the PNGs in `renders/`. The default
  viewport is 1440 × 960. When changing `WIDTH` or `HEIGHT`, match
  `--page-width` and `--page-height` in the page so the frame fits.
