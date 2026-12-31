# Visual language for the mockups

The HTML mockups in [PATTERN.md](PATTERN.md) use the library's colours and
sizes, so you can compare a proposed layout with an application window.
`tools/tokens-to-css` writes `tokens.css` from `kvitui/tokens`. The classes
in `frame.css` use those values for controls, text and charts.

## Token map

Every colour variable is named after its field in `Tokens`, in kebab case.
`WindowBackground` becomes `--window-background`, `AxisAttentionText` becomes
`--axis-attention-text`. The table below gives the ones a mockup usually needs. The
stylesheet has the full set, including the five code-highlighting colours for a mockup of
the document panel.

| `Tokens` field | CSS variable | dark (default) | light |
|---|---|---|---|
| `WindowBackground` | `--window-background` | `#1e1e1e` | `#ffffff` |
| `PanelBackground` | `--panel-background` | `#252526` | `#f4f4f4` |
| `ListBackground` | `--list-background` | `#212122` | `#fafafa` |
| `PopupBackground` | `--popup-background` | `#2d2d30` | `#ffffff` |
| `ChipBackground` | `--chip-background` | `#37373a` | `#f2f2f0` |
| `TextPrimary` | `--text-primary` | `#eeeeee` | `#1a1a1a` |
| `TextSecondary` | `--text-secondary` | `#c8c8c8` | `#555555` |
| `TextMuted` | `--text-muted` | `#a8a8a8` | `#666666` |
| `TextFaint` | `--text-faint` | `#858585` | `#767676` |
| `Border` | `--border` | `#3c3c3c` | `#dddddd` |
| `BorderStrong` | `--border-strong` | `#696969` | `#949494` |
| `HoverTint` | `--hover-tint` | `#333336` | `#ebebeb` |
| `FocusTint` | `--focus-tint` | `#263544` | `#eaf2fb` |
| `FocusRing` | `--focus-ring` | `#58a6ff` | `#1f6feb` |
| `SelectionTint` | `--selection-tint` | `#2d4356` | `#dce8f5` |
| `Accent` | `--accent` | `#5c9fe0` | `#4a90d9` |
| `Link` | `--link` | `#6fb1ff` | `#2970c8` |
| `Danger` | `--danger` | `#e06c60` | `#b3261e` |
| `Success` | `--success` | `#5abd82` | `#1e874b` |
| `Warning` | `--warning` | `#e0a34c` | `#a66908` |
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

Each axis has a **bar hue** and a **text hue**. The bar hue is what a filled bar is painted
with, and the text hue is a shifted version of it, legible as small text on the theme's
background. Attention text is `#b06a10` in the light theme, much darker than the bar's
`#d99a3d`, and `#e6b877` in the dark theme, which is lighter than the bar. A figure printed
in the bar hue would be unreadable in one theme or the other. `.figure--attention` and
`.figure--agent` therefore use the text hue and `.bar` uses the bar hue.

`--hatch-alt` is the stroke colour of the hatch that marks an upper bound. It is the theme's
own background colour, which keeps the hatch visible on any ground a bar can sit on.

Sepia and high contrast are in the stylesheet as `.theme-sepia` and `.theme-contrast`, with
their full tables. High contrast is the accessibility check: pure black ground, white body
text, white structural borders and a yellow focus ring. Render a mockup with
`class="theme-contrast"` on `<body>` to see what depends on a subtle tint. It doesn't show
what depends on hue, because success, danger and warning have different hues there too.
Check that each of these also has a shape, a label or a pattern.

## The default theme

The default theme is dark. To choose a theme, set the class on `<body>` to
`theme-light`, `theme-dark`, `theme-sepia` or `theme-contrast`.

## Type

The type scale has seven roles. Each is a size in pixels at the default interface size of
12, taken from `Interface` in the `tokens` package. Use a role in a mockup, and don't do the
arithmetic yourself.

| Interface role | CSS variable | px | Where it is used |
|---|---|---|---|
| `Caption` | `--type-caption` | 10 | kind tags, counts |
| `Small` | `--type-small` | 11 | chip labels, sub-lines |
| `Body` | `--type-body` | 12 | row text, prose |
| `Strong` | `--type-strong` | 13 | a name, an emphasised row |
| `Title` | `--type-title` | 15 | a section heading |
| `Headline` | `--type-headline` | 17 | a pane title, the wordmark |
| `Display` | `--type-display` | 20 | a page title |

The stylesheet includes aliases for older type names. Use the seven roles
above in new mockups. Keep the local font stacks from `frame.css` so that
the browser can render the page offline. Use the monospace family for
identifiers and code.

## Density

These sizes apply at the default interface size of 12 px.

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
`--text-muted`. For a single line, use `.row--slim`.

## Time charts

In a chart of work time, distinguish time a person spent on the task
(`AxisAttention`) from elapsed time for an automated task (`AxisAgent`).
They can overlap. Give each its own row, label and scale.

Use `.bar` for the track. Set `--spent` and `--remaining` to percentages of
a scale shared by the rows in that column. The spent part is solid and the
remaining part has an outline. To show an upper bound, add `.is-bounded` to
the spent part, which hatches it as the application's `Bar` does, and put ~
before the number, as its `Figure` does.

Use `.figure` for the label. Its tabular numerals line up across rows.
For a chart of hours, show whole hours at 10 h and above and one decimal
below. A percentage needs a denominator. For example, show completed and
open counts next to the progress bar.

## Missing measurements

Use `<span class="dash"></span>` for a missing value and omit the unit. In
the application, `Bar` draws a missing value as an empty track with a thin
mark at its start. In a mockup, give the spent part `style="width: 2px;
background: var(--text-faint)"`. Show a measured zero as 0 with its unit.

## Status colours

Use `--signal-hard` for something the reader can act on immediately,
`--signal-soft` for a decision and `--signal-hygiene` for cleanup.
For ordinary waiting, use muted text and say what needs to finish.
Reserve `--danger` for errors such as a file the app cannot open.

## Interactive states

The application distinguishes four states. A static mockup can't respond to the pointer, so
the stylesheet has a class for each state that you add yourself.

- **A link** is `--link` coloured, with no underline. `class="link is-hover"` makes it
  `--accent` coloured and underlined. An `<a>` needs the `link` class for this too. Inside
  a sentence, underline it all the time with `style="text-decoration: underline"`. If
  pressing something in the application opens it, it is a link of this kind, including the
  project name in a ledger row.
- **A row** is transparent, `--hover-tint` under the pointer (`.is-hover`), and
  `--focus-tint` when it holds keyboard focus (`.is-focus`). A row that expands shows `▸` or
  `▾` at its left, in a fixed 14 px space.
- **A button** is `.btn`: 26 px high, with a one-pixel `--border-strong` border and a
  `--footer-background` fill. `.btn--primary` has an `--accent` fill and `--on-accent` text.
  `.btn--quiet` has no border, like the header tools (`?`, `↻`, `⛭`). Keyboard focus is a
  two-pixel `--focus-ring` outline, which `.is-keyboard-focus` paints.
- **A tab** is a pill with a `--radius-control` radius. The current tab is filled with
  `--selection-tint` and is bold. A count on a tab is a `--signal-soft` badge.

A screenshot can't respond to a pointer. Make essential information visible
at rest, and draw a separate example when a hover or focus state matters.

## Checks

- Keep fonts, styles and images local. Inline small symbols as SVG.
- Use named colours and sizes. Check all four themes, especially high
  contrast. Every distinction needs a shape, label or pattern as well
  as a colour.
- Explain abbreviations and give each row a readable title before any
  identifier. Check that text fits at the intended window size.
- Run `./render.sh` and look at the PNGs in `renders/`. The default viewport
  is 1440 × 960. If you change `WIDTH` or `HEIGHT`, change `--page-width`
  and `--page-height` in the page to match, so that the frame fits.
