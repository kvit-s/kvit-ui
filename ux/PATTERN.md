# Desktop mockups

Draw a static HTML page beside `tokens.css` and `frame.css`. The first
stylesheet supplies the generated design values and the second supplies
the window, controls and layout classes. Use fictional examples that show
the range of data the screen needs to fit. See [Visual language](visual-language.md)
for the colours, sizes and states.

## Example page

Save this as `accounts.html`. The caption is outside the app window and
identifies the example when you compare several pictures.

```html
<!doctype html>
<meta charset="utf-8">
<title>Ledger accounts</title>
<link rel="stylesheet" href="tokens.css">
<link rel="stylesheet" href="frame.css">
<body>
<div class="app">
  <div class="pv-main">
    <div class="chrome">
      <span class="wordmark">Ledger</span>
      <span class="places">
        <span class="tab is-current">Accounts</span>
        <span class="tab">Budgets</span>
        <span class="tab">Reports</span>
      </span>
    </div>
    <div class="stage">
      <div class="heading">Accounts</div>
      <div class="region">
        <div class="row row--slim">
          <span class="row-name">Everyday</span>
          <span class="right tabular">4,182.30 USD</span>
        </div>
      </div>
    </div>
  </div>
</div>
<div class="caption">
  <span class="id">accounts</span>
  <span class="state">Sample</span>
  <span class="said">One account with a positive balance.</span>
</div>
</body>
```

For a sidebar, put `.pv-nav` before `.pv-main` inside `.app`. For a nested
view, place `.crumbs` below `.chrome` and mark the current tab with
`.is-current`. Match any count on a tab to the items it represents.

## Available space

At 1440 × 960 the caption uses 34 px and the header uses 52 px, leaving
874 px for the stage. Breadcrumbs take another 34 px. Without a sidebar,
the two 16 px margins leave 1408 px across. Deduct headings and controls
before counting rows.

| Class | Height | Contents |
|---|---|---|
| `.row` | 56 px | Name and description |
| `.row--sub` | 48 px | Expanded detail |
| `.row--slim` | 30 px | One line |
| `.row--compact` | 24 px | Disclosure |

Use `.region` for a scrolling list. The screenshot shows only the visible
part, with scrollbars hidden. Make a separate example for any state that
requires scrolling to see.

## Components in `frame.css`

- `.row` `.row--sub` `.row--compact` `.row--dim` `.row-title` `.row-sub` `.disclose`: rows.
  `.is-hover` and `.is-focus` paint the two states a static page cannot produce.
- `.figure` `.figure--attention` `.figure--agent` `.figure--large` `.figure .unit`: a
  measured quantity. Tabular numerals; whole hours at 10 h and above, one decimal below.
- `.dash`: not measured. An empty `<span class="dash"></span>` renders the em dash on its own.
- `.bar` `.bar--wide` `.bar--agent` with `.spent` and `.remaining` children, driven by
  `--spent` and `--remaining` as percentages of a scale shared down the column.
  `.axis-dot` / `.axis-dot--agent` label which axis a bar belongs to.
- `.scope` with `.closed` and `.discovered`: the item-scope bar that a percentage never
  travels without.
- `.chip` `.chip--closed` `.chip--active` (`--fill`) `.chip--planned` `.chip--unestimated`,
  `.sev-hard`, `.sev-soft` or `.sev-hygiene` on the border, and `.pip` for ready-to-close.
- `.tag` `.tag--hard` `.tag--soft` `.tag--hygiene`: a kind tag. `.count` and `.count--zero`: a
  severity count. `.confidence` `.confidence--bounded` `.confidence--unmeasured`.
  `.bucket` `.bucket--agent` `.bucket--none`: a frozen estimate.
- `.slug`: an identifier, monospace, never leading a row a person reads.
- `.btn` `.btn--primary` `.btn--quiet`, `.tab` `.tab .badge`, `.card` `.panel` `.list`.
- `.stack` `.hstack` `.grow` `.nowrap`, `.muted` `.faint` `.secondary` `.label`.

### Window and layout

- **window**: `.app`, `.chrome` (`.back` `.wordmark` `.places` `.tools`), `.crumbs`,
  `.stage`, `.caption`. `.stage--flush` drops the margins; `.stage--split` puts a `.pane`
  down the right with `.stage-main` beside it.
- **`.region`** takes the leftover height and scrolls its own overflow. `.region--fixed`
  for a block that should keep its natural height.
- **`.view-head`** is the 40 px strip at the top of a view: `.counts` for what it is counting
  (wrap each number in `<strong>`), then the view's controls.
- **`.heading`** is a section heading with an optional `.count-of` and a hairline reaching
  the right edge. `.heading--strong` for the rule under a column-header row.
- **`.row--slim`** with `.row-name`, `.row-what` and `.row-when`: the one-line row. Lay the
  slots out with your own grid so the columns line up.
- **`.phrase`** describes status or missing data. Five levels, each with a shape as well as a
  hue, so none of them rests on colour:

  | Class | Marker | Means |
  |---|---|---|
  | `.phrase--act` | tall solid bar, bold text, red | action available today |
  | `.phrase--decide` | short solid bar, amber | a decision is wanted |
  | `.phrase--tidy` | small square, violet | record cleanup |
  | `.phrase--state` | none, capitalised `.lead` | the object is absent or only partly there |
  | `.phrase` | none | everything else, including ordinary sequencing |

  A `<span class="detail">` inside any of them carries the qualifying clause. If you print
  amber text of your own, use `--signal-soft-text` rather than `--signal-soft`: the latter is
  a bar hue and reads at about 2.5:1 on the light and sepia grounds. `--signal-hard` and
  `--signal-hygiene` are legible as text on every ground and need no partner.
- **`.figure-block`** is a figure with its label above it. `.axis-line` with `.axis-name` puts
  one axis's name, dot and bar on one line.
- **`.spark`** is an inline activity strip. One `<i>` per day with `style="height:N%"`; a day
  that was never measured takes `.is-none` and draws a baseline tick instead of a bar, so
  nothing and zero do not look the same. `.spark--agent` for the other axis; never both in
  one strip.
- **`.disclosure`**: `.trigger` (with a `.disclose` triangle) over a `.body`, with `.source`
  for the source. Add `.is-open` when you are drawing it open.
- **`.toast`**: `.said` (the action in plain words), `.reason.is-focused` (an empty field
  already focused, with a `.caret`), `.moves`. Position it inside a `position: relative`
  parent.
- **`.pane`**: the side pane, built from `.pane-head` (with `.scope-of`), `.pane-body`, `.pane-foot`
  containing `.ask`. Always `--pane-width`, wherever it appears.
- **helpers**: `.right` `.tabular` `.baseline` `.pad` `.pad-y` `.divider` `.divider--strong`.

---

## Page layout

Scope a page's custom styles to a class on the container. For example, a
list with a name, description and amount could use the following grid.

```css
.accounts .row {
  display: grid;
  grid-template-columns: 160px minmax(0, 1fr) 120px;
  gap: var(--column-gap);
}
```

## Rendering

From the directory containing your page and the two stylesheets, run
`./render.sh accounts.html`. Open `renders/accounts.png` and check the
text, symbols and right and bottom edges. Run `./render.sh` without
arguments to render every HTML file in the directory.

Check another theme by adding `class="theme-contrast"` or
`class="theme-light"` to `<body>` and rendering again. Include a label,
shape or border for each state so the reader can distinguish them without
colour. Show hover and keyboard focus explicitly in separate examples.
Use local fonts and inline SVG. Check that the installed fonts include
every glyph the page uses.
