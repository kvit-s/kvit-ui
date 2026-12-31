# Showing HTML in a kvit-ui app

kvit-ui has no HTML viewer, and unison doesn't have one either. When your app has
to show HTML, such as an email, use
[onerender](https://github.com/recursive-ai-oss/onerender-go). It lays out HTML
and stylesheets in Go without cgo, and returns a list of rectangles, borders,
pictures and positioned letters for your app to draw. It doesn't run scripts or
download anything.

The example uses version 1.6.0. Without the style rule at the top, a table inside
a centred part is drawn with its text centred. Browsers don't do that. With the
rule, nine test emails came out close to Chromium's on Linux.

```sh
go get recursiveai.org/go/onerender@v1.6.0
```

```go
// Browsers don't centre the text of a table inside a centred part.
const tableRule = `<style>:where(center, [align=center]) :where(table) { text-align: start }</style>`

func loadPage(source string, width, height, scale float64) (*onerender.Page, error) {
	doc, err := onehtml.Parse(strings.NewReader(source + tableRule))
	if err != nil {
		return nil, err
	}
	page := onerender.NewPage(onerender.Options{
		Width: width, Height: height, DevicePixelRatio: scale,
		Fonts: onerender.NewFonts(defaultfonts.Package()),
		// Called for each picture and stylesheet that the HTML links to.
		Resources: func(address string) ([]byte, bool) { return nil, false },
	})
	if err := page.LoadDocument(doc); err != nil {
		return nil, err
	}
	page.Layout()
	return page, nil
}
```

`onehtml` is `recursiveai.org/go/onehtml`, and `defaultfonts` is in onerender.
`page.Paint` then fills the list to draw. Your app has to do the rest:

- **Draw the list** on unison's canvas. The test emails needed only filled
  rectangles, borders, shadows, pictures, clipping and letters.
- **Pass on the mouse and keyboard,** and do the scrolling. The page finds what is
  under the pointer (`HitTest`), selects and copies text, and searches it.
- **Block remote pictures** in emails until the reader allows them, since they
  tell the sender that the email was opened. The function above blocks all of
  them.
- **Connect the installed fonts** with `Fonts.SetSystemFonts`. onerender's own
  fonts have no Chinese characters and no colour emoji.
- **Tell screen readers** what the page says. onerender's `accessibility` package
  lists the text of a page and where it is, but doesn't pass it to the system.

onerender is new: its public repository dates from December 2026. Stay on one
version, and keep the code that uses it in a package of its own so that you can
replace it. It adds up to about 19 MB to a program. Its own fonts, which the
example uses, add about 7 MB more.
