# Desktop mockups

Draw a static HTML page beside `tokens.css` and `frame.css`. The first
stylesheet contains the generated design values, and the second contains the
classes for the window, controls and layout. Use fictional examples that
show the range of data the screen needs to fit. See [Visual
language](visual-language.md) for the colours, sizes and states.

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
view, place `.crumbs` below `.chrome` and add `.is-current` to the current
tab. Make sure any count on a tab is the number of items it represents.

## Available space

At 1440 × 960 the caption is 34 px high and the header 52 px, which leaves
874 px for the stage. The breadcrumbs use a further 34 px. If there is no
sidebar, the two 16 px margins leave 1408 px across. Subtract the headings
and controls before you work out how many rows fit.

| Class | Height | Contents |
|---|---|---|
| `.row` | 56 px | Name and description |
| `.row--sub` | 48 px | Expanded detail |
| `.row--slim` | 30 px | One line |
| `.row--compact` | 24 px | Disclosure |

Use `.region` for a scrolling list. Only the visible part of the list
appears in the screenshot, and scrollbars are hidden. If a state can only be
seen by scrolling, draw a separate example for it.

## Components in `frame.css`

- `.row` `.row--sub` `.row--compact` `.row--dim` `.row-title` `.row-sub` `.disclose`: rows.
  `.is-hover` and `.is-focus` paint the two states that a static page can't produce.
- `.figure` `.figure--attention` `.figure--agent` `.figure--large` `.figure .unit`: a
  measured quantity. Tabular numerals; whole hours at 10 h and above, one decimal below.
- `.dash`: not measured. An empty `<span class="dash"></span>` draws the em dash by itself.
- `.bar` `.bar--wide` `.bar--agent` with `.spent` and `.remaining` children. Set `--spent`
  and `--remaining` to percentages of a scale shared by the rows in the column. `.axis-dot`
  and `.axis-dot--agent` mark which axis a bar is on.
- `.scope` with `.closed` and `.discovered`: the bar that shows the scope in items. Always
  draw it beside a percentage. Set `--closed` and `--disc` to percentages; both are 0 unless
  set.
- `.chip` `.chip--closed` `.chip--active` (`--fill`) `.chip--planned` `.chip--unestimated`,
  `.sev-hard`, `.sev-soft` or `.sev-hygiene` on the border, and `.pip` for ready-to-close.
- `.tag` `.tag--hard` `.tag--soft` `.tag--hygiene`: a kind tag. `.count` and `.count--zero`: a
  severity count. `.confidence` `.confidence--bounded` `.confidence--unmeasured`.
  `.bucket` `.bucket--agent` `.bucket--none`: a frozen estimate.
- `.slug`: an identifier, in monospace. Don't put it first in a row that a person reads.
- `.btn` `.btn--primary` `.btn--quiet`, `.tab` `.tab .badge`, `.card` `.panel` `.list`.
- `.stack` `.hstack` `.grow` `.nowrap`, `.muted` `.faint` `.secondary` `.label`.

### Window and layout

- **window**: `.app`, `.chrome` (`.back` `.wordmark` `.places` `.tools`), `.crumbs`,
  `.stage`, `.caption`. `.stage--flush` drops the margins; `.stage--split` puts a `.pane`
  down the right with `.stage-main` beside it.
- **`.region`** fills the remaining height and scrolls its own overflow. Use
  `.region--fixed` for a block that should keep its natural height.
- **`.view-head`** is the 40 px strip at the top of a view, with `.counts` for what it is
  counting (wrap each number in `<strong>`), followed by the view's controls.
- **`.heading`** is a section heading with an optional `.count-of` and a hairline reaching
  the right edge. `.heading--strong` for the rule under a column-header row.
- **`.row--slim`** with `.row-name`, `.row-what` and `.row-when`: the one-line row. Use your
  own grid to lay out these three, so that the columns line up.
- **`.phrase`** describes status or missing data. It has five levels, each with a shape as
  well as a hue, so that none of them relies on colour alone:

  | Class | Marker | Means |
  |---|---|---|
  | `.phrase--act` | tall solid bar, bold text, red | action available today |
  | `.phrase--decide` | short solid bar, amber | a decision is wanted |
  | `.phrase--tidy` | small square, violet | record cleanup |
  | `.phrase--state` | none, capitalised `.lead` | the object is absent or only partly there |
  | `.phrase` | none | everything else, including ordinary sequencing |

  A `<span class="detail">` inside any of them contains the qualifying clause. If you print
  amber text of your own, use `--signal-soft-text` and not `--signal-soft`. The latter is a
  bar hue, with a contrast of 2.4:1 on the light window background and 3.2:1 on the sepia
  one. `--signal-hard` and `--signal-hygiene` are above 4.5:1 on the window background of
  every theme, so neither has a separate text hue. On some other grounds they are below it,
  such as 4.2:1 on the dark `--popup-background`, so check small text there.
- **`.figure-block`** is a figure and its label. Put the figure first and the `.label` after
  it, as `FigureBlock` draws them: the number above, its name below. `.axis-line` with
  `.axis-name` puts one axis's name, dot and bar on one line.
- **`.spark`** is an inline activity strip. Use one `<i>` per day with `style="height:N%"`.
  For a day that was never measured, add `.is-none`, which draws a tick on the baseline
  instead of a bar, so that nothing and zero don't look the same. Use `.spark--agent` for
  the other axis, and never put both in one strip.
- **`.disclosure`**: `.trigger` (with a `.disclose` triangle) above a `.body`, with
  `.source` for the source. The stylesheet doesn't hide the `.body`, so leave it out when
  you draw the disclosure closed.
- **`.toast`**: `.said` (the action in plain words), `.reason.is-focused` (an empty field
  already focused, with a `.caret`), `.moves`. Position it inside a `position: relative`
  parent.
- **`.pane`**: the side pane, built from `.pane-head` (with `.scope-of`), `.pane-body`, and
  `.pane-foot` containing `.ask`. It is `--pane-width` wide wherever it appears.
- **helpers**: `.right` `.tabular` `.baseline` `.pad` `.pad-y` `.divider` `.divider--strong`.

## Page layout

Scope the custom styles of a page to a class on its container. For example,
a list with a name, description and amount could use the following grid.

```css
.accounts .row {
  display: grid;
  grid-template-columns: 160px minmax(0, 1fr) 120px;
  gap: var(--column-gap);
}
```

## Rendering

`render.sh` renders the pages in its own directory, so copy it next to your
page and the two stylesheets. Run `./render.sh accounts.html` there. Open
`renders/accounts.png` and check the text, the symbols and the right and
bottom edges. Run `./render.sh` without arguments to render every HTML file
in the directory.

To check another theme, add `class="theme-contrast"` or
`class="theme-light"` to `<body>` and render the page again. Include a
label, shape or border for each state so that the reader can distinguish
them without colour. Show hover and keyboard focus explicitly, in separate
examples. Use local fonts and inline SVG. Make sure the installed fonts
contain every glyph the page uses.
