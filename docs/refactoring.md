# Refactoring kvit-ui without changing how apps work

Kvit desktop apps use the same Go package to build windows, display data and respond to input. The main maintenance risk is that a change to one action can require edits in several places. A table, for example, accepts input from the keyboard, the pointer, the Edit menu and screen readers. Those paths sometimes update the same state independently.

I recommend keeping the public package and extracting small private functions where the same decision is made twice. The two-part button layout, Tab navigation and table selection now use shared functions. Menu preparation, popup interaction and native presentation now have separate files.

## Scope and evidence

This assessment covers the library as it was on 19 December 2026. I mapped package imports, scanned Go files for repeated sequences, and traced selected features from input through state changes, drawing and accessibility. File paths below start at `kvitui/` unless otherwise indicated.

The desktop package has 122 non-test Go files. Excluding files ending in `_gen.go`, it has 35,482 lines including comments and blank lines. The test helpers in `uitest/` have another 7,008. I excluded the patched copy of fontscan, tests and files ending in `_gen.go` from the duplication scan. That also excludes hand-maintained tables with that suffix.

I compared runs of eight or more lines after stripping comments, blank lines and standalone closing braces and parentheses. I normalized receiver names, then repeated the comparison ignoring identifiers to find similar code with different names. The longest match across desktop files in the first pass was 13 lines, in Tab navigation. The second pass exposed the matching layouts below. This method misses reordered code and shorter repetitions, and it also matches unrelated declarations. The recommendations depend on reading the matching functions. The scan gives no reliable percentage of removable code.

## Package boundaries

| Area | Recommendation |
|---|---|
| Colours, design values, text and desktop integration | Keep the packages separate. For example, `tokens` imports `palette`, while text shaping and the platform implementations can be tested independently of the components. Keep the patched font loader isolated as described in `text/internal/fontscan/KVIT-PATCH.md`. |
| Desktop components | Keep the public types together. They share private access to window focus, popups, theme values and Unison panels. Moving each family to a new package would require exposing those details or moving them too. |
| Phone pages | The phone server already works independently of the desktop package. Only `phonesettings.go` imports `phone` directly in desktop production code. Its public interface returns `phone.Status`. Moving that settings panel would affect app imports, with little benefit for the duplication found here. |
| Tests and gallery | Keep the dependency from the test helpers and gallery toward the library. Keep reflection and source analysis out of production controls. |

The shared behavior in `control.go`, the group keyboard navigation in `roving.go`, and the shared drawing in `rowlook.go` and `barlook.go` are useful precedents. Each covers one recurring need while leaving the component in charge of its own meaning.

## Verification

The added checks in `menubar_test.go` and `keyboard_test.go` passed before and after extraction. I compared the gallery built from the production files as they were before the changes with the gallery built from the updated files. In both builds a temporary Go overlay replaced PNG saving with a checksum of each rendered image. All 2,016 gallery screenshots and eight comparison pictures matched in name, dimensions and RGBA pixel data. These headless images cover static appearance. Keyboard tests check focus movement separately.

## Changes and recommendations

### 1. Two-part button layout

In `choicebutton.go` and `menubutton.go`, both layout implementations measure two children, round each width, use the larger height and place the right child against the right edge. When an app gives the pair extra room, the left child gets it.

The shared layout in `layout.go` takes the two child panels. Each component still copies current values into its children before measurement and names the group for a screen reader. A choice button uses its main button's words, while a split button can use its toggle or current command.

`TestAPairBetweenPixelsIsDrawnOnWholePixels` checks the outline at fractional origins and compares the child rectangles at preferred and stretched widths after changing the interface size to 10 and 24 pixels.

### 2. Tab navigation

In `window.go`, the window checks popup keys and popup Tab navigation before applying the Mac setting that limits Tab to fields and lists. In `layer.go` and `windowkeys.go`, both Tab functions traverse panels, skip hidden or disabled subtrees, locate focus and wrap around at the ends.

The private function `tabWithin` in `windowkeys.go` takes a root panel, direction and eligibility test. Each caller chooses the root and eligibility. A popup that holds the keyboard currently takes priority even when the Mac setting is off.

`TestPopupTabTakesPriorityOverLimitedMacTab` checks a popup containing a button and a field. It covers both directions, focus initially outside the popup, disabled parents, a passive popup above the group and a group with zero eligible controls. In that last case Tab must still stay inside the popup.

### 3. Table actions

In `tablebody.go`, each input method interprets its own keys, pointer position or accessibility request. The following functions update the selection or ask the app to change the model.

| Function | Callers | Effect |
|---|---|---|
| `selectAll` | Edit command and shortcut | Select every model row and request a redraw once. |
| `selectOnly` | Pointer, keyboard, typing and screen reader selection | Replace the selection and set the starting row for Shift selection. |
| `toggleSelection` | Modified click and Ctrl+Space | Add or remove the row and start the next Shift selection there. |
| `toggleCheck` | Pointer, keyboard and screen reader | Ask the app for the inverse of the current value. A pointer press reuses the value read to locate the checkbox. |

Adding a row through a screen reader leaves the starting row for Shift selection alone. Moving focus, selecting a row and changing a checkbox remain separate. When rows change, `Reset` clears selection and focus because the old row numbers may now refer to other data. When only values change, `Refresh` preserves selection.

Two tests in `table_test.go` passed before and after the change. `TestTableSelectionPaths` checks selected rows, current row, the result of the next Shift selection and copied text. `TestTableCheckboxRequests` checks the order and number of requests from Space, a click and an accessibility press. When the app refuses the first request, the checkbox stays clear and the click requests the same change again. None of those three actions opens the row.

**Checkbox accessibility.** When an app omits the callback for changing a row (`OnCellToggled`) or all shown rows (`OnHeaderToggled`), the corresponding checkboxes report that they are read-only. They keep their names and checked states and omit the Press action. The check column header also omits Press and the instruction to press Enter when the app cannot change all rows. The header still accepts focus and offers the column menu.

`TestTableCheckboxActionsFollowTheirCallbacks` checks the two callbacks independently. It failed before the fix because read-only rows offered Press and the header even reported a successful press without a callback. It passed after the fix, including the checks for a checked row and a partially checked header. This test examines the accessibility tree and sends action requests through the headless window. It does not check how a desktop screen reader speaks the result.

### 4. Menus and appearance

The app supplies menu items or commands. In `menu.go`, `openMenuAt` prepares the items for the current focus and platform before choosing how to display them. Both presentations use the same rules for enabled commands, labels and shortcuts.

| File | Responsibility |
|---|---|
| `menu.go` | Public menu items, access keys, command preparation and the choice of presentation |
| `menucontext.go` | Opening a context menu from the pointer or keyboard |
| `menupopup.go` | Drawing, scrolling, submenus, input and accessibility inside a Kvit window |
| `menunative.go` | Building Unison menus and updating the Mac menu bar when the front window changes |
| `menubar.go` | Adding commands, drawing the bar, responding to input and attaching the bar to a window |
| `menubaritems.go` | Standard menu order, titles and the items to show in each menu |

I compared the two original files with the six files above using Go's parser. All 137 declarations excluding imports matched byte for byte, including function bodies. All 204 comment groups matched as text. The tests exercise commands, dynamic menu items, access keys and shortcuts. A Mac form drawn on Linux cannot verify the native menu bar.

Keep platform conventions (`Form`) independent of visual appearance (`Look`). A switch between appearances must leave key bindings intact. In `look.go`, group the checkbox and radio drawing functions separately from theme selection and typography when they next need editing. Keep reading sizes and colours at layout and draw time. Avoid introducing a separate implementation of every component for each appearance.

### 5. Test helpers and smaller repetitions

`uitest/wordpanels.go` collects information about controls for the report of words on a screen. It reads a panel's command once and uses it for the action, symbol and source locations. When a button specifies its own symbol, that symbol takes precedence. When a button has both a command and a click handler, the report describes the command. The helper still examines the callbacks that apps supply and the entries inside a menu bar.

`uitest/words.go` assembles the report. Matching drawn text and looking up strings in source files remain in `uitest/wordsdrawn.go` and `uitest/wordsource.go`. I compared ten Markdown reports from the word tests before and after the extraction. All ten matched byte for byte, including the source locations. `TestWordsPreferTheButtonsSymbolAndTheCommandsAction` checks both precedence rules.

The text and icon buttons also have identical `click` and `sync` methods. Leave them until those rules need changing together. Moving exported fields into an embedded struct could break apps that initialize those fields by name. If shared functions need more arguments than the short bodies justify, keep the methods and test them together.

## Compatibility checks

1. Before each extraction, add the relevant behavior tests against the original implementation. Record the public Go declarations, including struct fields, and compare them after the change. Keep existing imports, settings keys and saved values.
2. Run `./build.sh --test` after each independent change. The gallery tests cover keyboard use, control names, small windows and changes to interface size. They do not establish pixel equality. Save the original `./build.sh --shots` output separately before running it again on the same machine with the same fonts. Compare decoded pixels, inspect differences and check hover, focus and pressed states separately.
3. For drawing changes, exercise Kvit, Windows and Mac appearances, light and dark themes, both high-contrast themes, reduced motion and interface sizes of 10 and 24 pixels plus the default. Change settings on existing controls as well as opening new windows.
4. Run `./build.sh --cross` before merging. For native behavior, run the affected paths on the target desktop. Cross-compilation alone cannot confirm focus, menus or screen reader output.
