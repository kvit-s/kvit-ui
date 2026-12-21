# Phone pages

A desktop app can serve pages to a paired iPhone over Tailscale using
`github.com/kvit-s/kvit-ui/kvitui/phone`. Add the site to the home screen
to open it full screen and receive notifications. Paths starting with
`phone/` below are relative to `kvitui/`.

The package holds the way in and the frame around the pages: the pairing of
a phone, the gate that lets in a paired phone alone, Tailscale, the layout
with its bar, tabs and notices, the stylesheet and script every page has,
what makes the pages an app on the home screen, live updates, pictures sent
from the phone, and notifications. The app holds its own pages: their
templates, what they read, what each press does, and what is worth a
notification.

The package draws nothing with unison and needs no window, so an app's pages
and their tests run without one. It builds with cgo off for Windows, macOS
and Linux.

## How a phone reaches the pages

```mermaid
flowchart LR
  phone["iPhone<br/>(Tailscale app)"] -- "https://my-pc.example.ts.net:8443" --> ts["tailscale serve<br/>on the PC"]
  ts -- "http://127.0.0.1:47410<br/>+ Tailscale-User-Login" --> gate["phone.Server<br/>(the gate)"]
  gate -- "paired phone" --> app["the app's pages"]
  gate -- "no cookie" --> pair["/pair"]
```

1. The app's server listens on `127.0.0.1` only, on a port chosen once from
   the app's range and kept in its pairing file.
2. Tailscale on the PC takes the phone's HTTPS requests at the PC's
   Tailscale name with a certificate the phone trusts, and passes them to
   that port (`tailscale serve --bg http://127.0.0.1:<port>`, with
   `--https=<port>` for a port other than 443). It names the Tailscale
   account of the device that sent each request in `Tailscale-User-Login`.
3. The gate refuses a request from another Tailscale account than the PC's,
   and a form whose `Origin` is another site's. Without the cookie a paired
   phone was given, a page sends the phone to the pairing page, and anything
   else is refused, except what adding the pages to the home screen needs.
4. The phone is paired once with an eight-letter code shown in the app's
   settings (good for ten minutes and once; five wrong tries void it), and
   then holds a cookie for a year. The pairing file keeps only the SHA-256
   of the cookie's token.

For two apps on the same PC, use different HTTPS ports, for example
`https://my-pc.example.ts.net` and `https://my-pc.example.ts.net:8443`.
Use a distinct cookie name for each app because browsers send cookies to
every port on a host. The server rejects forms from another port.

## What the app gives

`phone.New(phone.Options{…})` takes:

| Option | What it is |
|---|---|
| `Name` | The app's name: under its icon on the home screen, on the pairing page, and the title of a notification without one |
| `Icon` | The app's icon as a PNG, drawn at 180 and 512 pixels on the light theme's window colour |
| `File` | The pairing file, `phone.json` beside the app's settings file |
| `Cookie` | A unique cookie name for this app, such as `sample_phone` |
| `FirstPort`, `LastPort` | The ports on `127.0.0.1` to choose from; `LastPort` 0 is `FirstPort` + 89. For example, `FirstPort: 47410` gives 47410 to 47499 |
| `HTTPSPort` | The port Tailscale takes the phone's requests on; 0 is 443 |
| `Stylesheet`, `Script` | The app's own stylesheet and script, which every page asks for after kvit-ui's as `/app.css` and `/app.js` |
| `Said` | The words a page says for each code a form sends the phone back with (`"sent": "Sent"`) |
| `PairHint` | The line under the pairing page's Code field, saying where the PC shows the code |
| `NotPages` | Starts of the app's paths that are parts of a page (live updates, pictures, counts), which a phone not paired is refused rather than sent to the pairing page for |
| `Serving` | Called after the pages start or stop being listened on |
| `Changed` | Called as what `Status` says changes, so the settings draw it again |
| `Log` | Writes a line of the app's log; a page taking more than 2 s is logged with its time |

`Listen`, `Tailscale`, `PushClient` and `Now` are for tests.

## What the app gets

| Function | What it does |
|---|---|
| `srv.HandleFunc(pattern, f)`, `srv.Handle` | Adds a page of the app's behind the gate, with `http.ServeMux` patterns (`"GET /c/{id}"`) |
| `phone.PhoneOf(r)` | The paired phone a request came from: id, name, when paired and last seen, whether it allows notifications |
| `srv.Layout()` | A copy of the layout, for the app to parse a page's `content` template into |
| `srv.Render(w, r, page, phone.Page{…})` | Draws and sends a page |
| `srv.Problem(w, r, status, title, words)` | Draws a page saying why the page asked for cannot be shown |
| `phone.Back(w, r, to, said, refused)` | Sends the phone on after a form, with what it did or why not |
| `phone.FormID()` | An id a form sends, so the same form sent twice is taken once |
| `srv.SetOn(on)`, `srv.Follow(settings, key)`, `phone.On(settings, key)` | Turns the pages on and off, or follows a switch in the app's settings |
| `srv.Status()` | What the settings show: on, listening, the address, what Tailscale lacks (`phone.MissingHTTPS` and the others), the code waiting, the phones paired |
| `srv.NewCode()`, `srv.Unpair(id)` | Pair phone and Unpair in the settings |
| `srv.RefreshTailscale()`, `srv.SetUpTailscale(done)` | Reads Tailscale's state; Connect Tailscale, which refuses to replace what Tailscale serves at that port already |
| `srv.Notify(phone.Notification{…})`, `srv.Notifies()` | Sends a notification to every phone that allowed them, forgetting a subscription the push service says is gone |
| `phone.NewEvents(w, retry)` | A live updates connection: `Parts` sends parts of the page drawn again, `Changed` says the page changed |
| `phone.PicturesOf(r, field)`, `phone.PictureAsPNG` | Pictures a form sent, each a PNG of at most 2,560 pixels on its long side |
| `phone.Unnamed(html)` | The controls in a page's HTML without a name a screen reader says |
| `phone.ThemeCSS()`, `phone.ColoursCSS(theme)`, `phone.Colour(name)`, `phone.CSSName(name)` | The themes' colours as CSS variables |
| `platform.Idle()` | How long the PC has had no keyboard or mouse input (Windows' `GetLastInputInfo`), for an app that holds notifications while the user is at the desk |

The package answers these paths itself, which the app must not use:
`/pair`, `/manifest.webmanifest`, `/icon.png`, `/icon-512.png`,
`/theme.css`, `/base.css`, `/base.js`, `/app.css`, `/app.js`, `/sw.js` and
`/notify/`.

The Phone section of the app's settings is a kvit-ui component,
`kvitui.NewPhoneSettings(ui, srv, key)`: a column of setting rows for a
settings pane, holding the switch (the setting `key` in `UI.Settings`, which
the server follows) with the pages' address under it; what Tailscale lacks,
with Connect Tailscale, or Check again for what the user corrects in
Tailscale itself; Pair phone, with the code it shows and a QR code of the
address beside it; and each phone paired, with Unpair, which asks first.
The app calls the section's `Changed` from `Options.Changed`, and `Refresh`
when the settings open. See KvitPhoneSettings in the gallery.

## The least an app writes

One page behind the gate, as `phone/example_test.go` has it:

```go
srv, err := phone.New(phone.Options{
	Name:      "Sample",
	Icon:      icon,
	File:      file,
	Cookie:    "sample_phone",
	FirstPort: 47410,
	HTTPSPort: 8443,
})
if err != nil {
	return nil, err
}
today := template.Must(srv.Layout().Parse(`{{define "content"}}
<ul class="rows">
  {{- range .Data}}
  <li class="row"><a class="row-link" href="/task/{{.ID}}">
    <span class="mark {{.Mark}}" aria-hidden="true"></span>
    <span class="row-text"><span class="row-title">{{.Title}}</span><span class="row-sub">{{.Project}}</span></span>
    <span class="row-side"><span class="state">{{.State}}</span></span>
  </a></li>
  {{- end}}
</ul>
{{template "allow-notifications" .}}
{{end}}`))
srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
	srv.Render(w, r, today, phone.Page{Title: "Today", Sub: "For " + phone.PhoneOf(r).Name, Data: tasksForToday()})
})
srv.Follow(settingsStore, "phone.pages") // or srv.SetOn(true)
```

The app's settings show `srv.Status()`. The user turns the pages on,
presses Connect Tailscale, opens the address on the phone, adds it to the home
screen, and pairs it with the code Pair phone shows.

The sample page at an iPhone's size (393 × 852 points), light and dark:

![The sample page in the light theme](phone-pages/sample-light.png)
![The sample page in the dark theme](phone-pages/sample-dark.png)

Every part the stylesheet draws, from `phone/specimen_test.go`: a drawing
before the page's title, a notice, segments, rows with each mark and two with a
drawing before the title, a reply in Markdown with an open fold, the question
card, the buttons, the message box and the tabs with a count:

![Every shared part in the light theme](phone-pages/specimen-whole-light.png)
![Every shared part in the dark theme](phone-pages/specimen-whole-dark.png)

`KVIT_PHONE_SHOTS="$PWD/build/phone" go test ./kvitui/phone -run TestShotsOfThePages`
draws these again, with the pairing page, into `build/phone`.

## The page's parts

`Page` carries what the layout draws around the content: `Title` and `Sub`
in the bar, `Mark` (a small drawing before the title, on its line), `Icon` (a
picture's address, drawn as a tile beside the title), `Back`, `Refresh` (a
Refresh press, and the page asked for again every minute while shown unless
something is typed or a fold is open), `Said` and `Refused`, `Tabs` (each with
`Label`, `Link`, `Current`, and a `Count` its `CountFrom` address keeps up to
date), `Live`, `ClearDraft`, `Listing`, `Head` (more of the page's head, such
as a script that draws maths) and `Data`.

`Mark` is an `<svg>` element with a `viewBox` and no `width` or `height`. It is
drawn 18 pixels square in `span.title-mark` inside the page's `<h1>`, in the
title's colour where it uses `currentColor`. Screen readers skip it, the
browser's own title stays the words alone, and a long title still shortens
with "…". A page may have both `Mark` and `Icon`.

The stylesheet (`phone/static/base.css`) names every colour by its design
value (`var(--text-muted)`), from `/theme.css`, which holds the light theme
and, while the phone is set to dark, the dark one. A test fails if it writes
a colour of its own or names a variable no theme sets. Its classes:

| Part | Markup |
|---|---|
| Rows | `ul.rows > li.row > a.row-link` with `.row-text` (`.row-title`, `.row-sub`, `.row-note`) and `.row-side` (`.state`, a time); `.row-action` for a press beside the link |
| Marks | `span.mark` with `question`, `running`, `finished`, `failed`, `read`, `closed` or `idle`, always beside the state's word (`.state`), so no state rests on its colour alone; running turns, failed is square and read is hollow |
| A drawing before a title | `span.title-mark[aria-hidden="true"]` > `svg` (a `viewBox`, no `width` or `height`), first in a `.row-title` or in other text, as `Page.Mark` is in the page's title: slightly larger than the text's size, centred on its capitals, and in its colour where the svg uses `currentColor`; in a row, the title's other lines, the `.row-sub` and the `.row-note` start under the title's first word |
| Notices | `p.notice` with `said`, `refused` or `warned` |
| Question card | `form.compose[data-question=<id>]` holding `fieldset` > `legend` (with `span.chip`) and `label.option` > `input` + `span` > `strong` + `.option-note`, and a `textarea` |
| Message box | `form.compose[data-message=<id>]` with a `textarea` and a button |
| Pictures | `label.pictures` > `span` + `input[type=file]`; the script keeps each choice in a list under it |
| Buttons | `button` (the accent), `.secondary`, `.quiet`, `.danger`; `a.button` for a link drawn as one; `.actions` for a row of them |
| Folds | `details.fold > summary` |
| Segments | `nav.segments > a`, the current one `aria-current="page"` |
| Replies | `article.turn.reply` > `.turn-head` + `div.md` (rendered Markdown) |
| Back to the question | `button.go-to[data-go-to]`, shown while the question or message box is off the screen |
| Allow notifications | `{{template "allow-notifications" $}}` |

The script (`phone/static/base.js`) runs on every page before the app's. It
goes to the page a pressed notification names; keeps what is typed in a
`form[data-draft]`, field by field (`data-draft-field`), until a page names
the draft to forget (`Page.ClearDraft`); darkens what is pressed and runs a
bar under the top bar until the next page comes; shows a press's
`data-busy` words while its form is sent; makes chosen pictures PNGs of at
most 2,560 pixels, which also reads the iPhone's HEIC; asks a page drawn for
a link for again when the phone shows it from its history, or says
"Changed · Reload" when something is typed in it; opens a page scrolled to
its question or message box; follows live updates; keeps the tabs' counts;
and subscribes for notifications. The app's script reaches what it shares
through `window.kvitPhone`: `typing()`, `whileTyping(check)`,
`showChanged(words)`, `wire(form)`, `drawAgain(id, html)` and `goTo(address)`.
A part drawn again sends the event `kvit:drawn` from its element.

## Live updates and notifications

A page whose `Page.Live` names an address keeps a server-sent events
connection to it while it is shown. The app's handler makes
`phone.NewEvents(w, retry)` and sends `Parts(map[id]html, query)`, which the
script puts in place of each element's contents (keeping open the
`details[data-key]` that were open), or `Changed()`, after which the page is
asked for again. `query` holds values the page's live address is to have the
next time it connects.

Notifications use the Web Push standard (`phone/webpush`): Allow
notifications has the phone's browser give an address at Apple's push
service and a key; `srv.Notify` encrypts each notification for that key
(RFC 8291), signs it with the pages' own key pair (VAPID, RFC 8292), and
posts it, which needs no Apple account. A notification's `Tag` names it: a
newer one with the same tag replaces it, a page with `data-seen-tag="<tag>"`
takes it down, and a page with `Page.Listing` takes down every notification
whose tag no `[data-tag]` on the page has. Pressing one opens its `Link`.

## Tests for an app

`phone/phonetest` gives an app's tests a phone (`Open`, then `Pair`, `Get`,
`Post`, `PostPictures`), a Tailscale that answers as a signed-in PC
(`phonetest.Tailscale`), headless Chrome to run the script in (`Browse`),
and pictures of pages at an iPhone's size in both themes (`Shoot`, `Sheet`).
Headless Chrome is `HEADLESS_SHELL`, or Playwright's in
`~/.cache/ms-playwright`; a test needing it is skipped without it.

## Application code

The app supplies the page templates and data, converts Markdown to HTML,
and responds to user actions. It decides when to send notifications and
where to display the Phone section in its settings.
