# Phone pages

A desktop app can serve pages to a paired iPhone over Tailscale using
`github.com/kvit-s/kvit-ui/kvitui/phone`. The user adds the site to the home
screen to open it full screen and to receive notifications from it. Paths
starting with `phone/` below are relative to `kvitui/`.

The package does the following:

- It sets up Tailscale, pairs the phone and lets in only paired phones.
- It gives every page a layout (a bar, tabs and notices), a stylesheet and a
  script.
- It makes the pages an app on the home screen, and handles live updates,
  pictures sent from the phone and notifications.

Your app supplies the pages: their templates and data, what each press does, and
when to send a notification.

The package draws nothing with unison and needs no window, so you can run your
app's pages and their tests without one. It builds with cgo off for Windows,
macOS and Linux.

## How a phone reaches the pages

```mermaid
flowchart LR
  phone["iPhone<br/>(Tailscale app)"] -- "https://my-pc.example.ts.net:8443" --> ts["tailscale serve<br/>on the PC"]
  ts -- "http://127.0.0.1:47410<br/>+ Tailscale-User-Login" --> gate["phone.Server<br/>(the gate)"]
  gate -- "paired phone" --> app["the app's pages"]
  gate -- "no cookie" --> pair["/pair"]
```

1. The app's server listens only on `127.0.0.1`, on a port chosen once from the
   app's port range and kept in its pairing file.
2. Tailscale on the PC takes the phone's HTTPS requests to the PC's Tailscale
   name, with a certificate the phone trusts, and forwards them to that port. For
   the ports in the drawing the command is
   `tailscale serve --bg --https=8443 http://127.0.0.1:47410`. For HTTPS port 443,
   leave out `--https`. Tailscale names the account of the device that sent each
   request in the `Tailscale-User-Login` header.
3. All requests need the cookie that was given to a paired phone. If it's missing,
   a request for a page sends the phone to the pairing page, and other requests
   are refused, except for what the phone needs to add the pages to its home
   screen. The gate also refuses requests that name another Tailscale account
   than the PC's, and forms whose `Origin` header names another site.
4. A phone is paired once, with a code of eight letters and digits shown in the
   app's settings. The code works once, within ten minutes, and five wrong tries
   make it invalid. The phone then has a cookie that lasts a year. The pairing
   file only stores the SHA-256 of the cookie's token.

If you run two apps on the same PC, use different HTTPS ports for them, for example
`https://my-pc.example.ts.net` and `https://my-pc.example.ts.net:8443`. Give each
app its own cookie name, because browsers send cookies to all ports on a host. A
form sent from a page on another port counts as another site's and is refused.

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
| `Away` | Has the phone show a page saying "Not connected", with Try again, in place of the browser's own error. Every page is then asked for through the service worker |
| `Serving` | Called, on any goroutine, after the pages start or stop being listened on |
| `Changed` | Called, on any goroutine, as what `Status` says changes, so the settings draw it again |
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
| `phone.FormID()` | An id a form sends, by which your app can tell a form sent twice. Put it in a hidden field marked `data-form-id` in a form with a draft (see "Forms") |
| `phone.Age(at)`, `phone.AgeWords(age)` | How long ago something was ("2m"), in a `<time data-age>` element the script keeps up to date; the words alone |
| `srv.SetOn(on)`, `srv.Follow(settings, key)`, `phone.On(settings, key)` | Turns the pages on and off, or follows a switch in the app's settings |
| `srv.Status()` | What the settings show: on, listening, the address, what Tailscale lacks (`phone.MissingHTTPS` and the others), the code waiting, the phones paired |
| `srv.NewCode()`, `srv.Unpair(id)` | Pair phone and Unpair in the settings |
| `srv.RefreshTailscale()`, `srv.SetUpTailscale(done)` | Reads Tailscale's state, and waits for it, so call it on a goroutine of its own; Connect Tailscale, which starts its own goroutine and refuses to replace what Tailscale serves at that port already |
| `srv.Notify(phone.Notification{…})` | Sends a notification to every phone that allowed them, and returns how many push services took it. It waits for the network, so call it on a goroutine of its own |
| `srv.Notifies()` | Whether any paired phone allowed notifications |
| `phone.SendWaiting(w, phone.Waiting{…})` | Answers a tab's count address with the count and what still waits (see "What still waits") |
| `phone.NewEvents(w, retry)` | A live updates connection, and false when the response cannot be sent in parts. `Parts` sends parts of the page drawn again, `Changed` says the page changed |
| `phone.PicturesOf(r, field)`, `phone.PictureAsPNG` | Pictures a form sent, each a PNG of at most 2,560 pixels on its long side. Call `r.ParseMultipartForm(phone.FormLimit)` first; without it there are no pictures and no error |
| `phone.Unnamed(html)` | The controls in a page's HTML without a name a screen reader says |
| `phone.ThemeCSS()`, `phone.ColoursCSS(theme)` | The colours as a stylesheet of CSS variables: the light and dark themes', or one theme's |
| `phone.Colour(name)`, `phone.CSSName(name)` | One colour of the light theme as `#rrggbb`; the name of its CSS variable |
| `platform.Idle()` | How long the PC has had no keyboard or mouse input (Windows' `GetLastInputInfo`), for an app that holds notifications while the user is at the desk |

The package answers these paths itself, which the app must not use:
`/pair`, `/manifest.webmanifest`, `/icon.png`, `/icon-512.png`,
`/theme.css`, `/base.css`, `/base.js`, `/app.css`, `/app.js`, `/sw.js` and
`/notify/`.

The Phone section of the app's settings is a kvit-ui component,
`kvitui.NewPhoneSettings(ui, srv, key)`. It is a column of rows for a settings
pane:

- a switch (the setting `key` in `UI.Settings`, which the server follows), with
  the pages' address below it;
- what Tailscale is missing, with Connect Tailscale, or Check again for what the
  user fixes in Tailscale itself;
- Pair phone, with the code it shows and a QR code of the address next to it;
- each paired phone, with Unpair, which asks first.

The app calls the section's `Changed` from `Options.Changed`, and its `Refresh`
when the settings open. The switch is only saved if `UI.Settings` is a settings
file (`Options.SettingsPath` of `kvitui.New`), and `srv.Follow` needs that same
store and key. See KvitPhoneSettings in the gallery.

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
srv.Follow(ui.Settings, "phone.pages") // or srv.SetOn(true)
```

Each row links to `/task/{{.ID}}`, which your app adds with another `HandleFunc`.

The app's settings show `srv.Status()`. The user turns the pages on, presses
Connect Tailscale, opens the address on the phone, adds it to the home screen,
and then pairs the phone with the code shown by Pair phone.

The sample page at an iPhone's size (393 × 852 points), light and dark:

![The sample page in the light theme](phone-pages/sample-light.png)
![The sample page in the dark theme](phone-pages/sample-dark.png)

Every part the stylesheet draws, from `phone/specimen_test.go`: a drawing
before the page's title, a notice, segments, rows with each mark and two with a
drawing before the title, a reply in Markdown with an open fold and a quote
holding a list, a wide table and code, the question card, the buttons, the
message box and the tabs with a count:

![Every shared part in the light theme](phone-pages/specimen-whole-light.png)
![Every shared part in the dark theme](phone-pages/specimen-whole-dark.png)

`KVIT_PHONE_SHOTS="$PWD/build/phone" go test ./kvitui/phone -run TestShotsOfThePages`
draws these again, with the pairing page, into `build/phone`. It needs headless
Chrome (see "Tests for an app") and is skipped without it. Add `-count=1` when
Go says the result is cached.

## The page's parts

`Page` has what the layout draws around the content:

| Field | What it is |
|---|---|
| `Title`, `Sub` | The words in the bar |
| `Mark` | A small drawing before the title, on its line |
| `Icon` | The address of a picture, drawn as a tile beside the title |
| `Back` | The address the Back press goes to |
| `Refresh` | Adds a Refresh press, and asks for the page again every minute while it is shown, unless something is typed or a fold is open |
| `Said`, `Refused` | What the last form did, or why it was refused |
| `Tabs` | Each with `Label`, `Link`, `Current` and a `Count`, which its `CountFrom` address keeps up to date on the other tabs' pages |
| `Live`, `Listing` | See "Live updates and notifications" |
| `ClearDraft` | See "Forms" |
| `Waiting` | What still waits as the page is drawn (see "What still waits") |
| `Head` | More for the page's head, such as a script that draws maths |
| `Data` | Your own data, for the `content` template |

`Mark` is an `<svg>` element with a `viewBox` and no `width` or `height`. It is
drawn 18 pixels square in `span.title-mark` inside the page's `<h1>`, in the
title's colour where it uses `currentColor`. Screen readers skip it, the browser's
own title has only the words, and a long title is still shortened with "…". A
page may have both `Mark` and `Icon`.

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
| Text box | `textarea`, as many lines tall as its `rows` (1 to 10 or 12, otherwise two), growing with its words up to 45% of the screen's height; `textarea { field-sizing: fixed; max-height: none; }` in the app's stylesheet keeps one its height |
| Fields | `label.field` > `span` + an `input` with no `type` or of the type `text`, `search`, `url` or `date`, a `select` or a `textarea`: each as wide as the page and 44 points tall or more |
| An age | `phone.Age(at)`, or `<time data-age datetime="2026-01-02T15:04:05Z">2m</time>` |
| Pictures | `label.pictures` > `span` + `input[type=file]`; the script keeps each choice in a list under it |
| Buttons | `button` (the accent), `.secondary`, `.quiet`, `.danger`; `a.button` for a link drawn as one; `.small` on either for one drawn 32 points tall, which is pressed over 44; `.actions` for a row of them |
| Folds | `details.fold > summary` |
| Segments | `nav.segments > a`, the current one `aria-current="page"` |
| Replies | `article.turn.reply` > `.turn-head` + `div.md`, which holds HTML your app made from Markdown |
| Back to the question | `button.go-to[data-go-to]`, shown while the question or message box is off the screen |
| Allow notifications | `{{template "allow-notifications" $}}` |

The script (`phone/static/base.js`) runs on every page before the app's. It does
the following:

- It goes to the page that a pressed notification names.
- It darkens what is pressed, and runs a bar under the top bar until the next page
  comes.
- It opens a page scrolled to its question or message box.
- It keeps the ages and the tabs' counts up to date.
- It keeps drafts and sends forms (see "Forms").
- It follows live updates, and subscribes to notifications.
- It lets a long address or path in a table of `div.md` break, so that its column
  isn't as wide as all of it.

A long address or path in a table breaks after its slashes. A name in it of 24
characters or more also breaks after its hyphens, underscores and dots, but not
inside a version number (`0.12.3`) or before a file ending such as `.md`, unless the
name has nowhere else to break. A word that is itself 24 characters or more, such
as a commit number, breaks after every twelve. What fits its column stays whole,
and nothing is added to what the user copies. Outside links and `code`, only a word
with a slash in it breaks, and none breaks in a cell with a formula.

The script asks for a page again when it has `Page.Refresh`, when the phone shows
it from its history, and when it is shown after a while. It asks first, and loads
the page once it is there. While the PC doesn't answer, the page stays as it is,
says "Not connected" at its foot and asks again every five seconds.

A page with something begun in it isn't loaded again. It says "Changed · Reload"
instead when it has changed. Something begun means words in a `textarea`, the
keyboard in any field, an option picked or a picture chosen. Words in an `input`
stop counting once the keyboard leaves it, so add a check of your own for those
with `kvitPhone.whileTyping`.

The app's script reaches what it shares through `window.kvitPhone`:

| Call | What it does |
|---|---|
| `typing()` | Whether something was begun in the page |
| `whileTyping(check)` | Adds a check of the app's that `typing()` asks |
| `showChanged(words)` | Shows the line at the foot saying the page changed |
| `wire(form)` | Readies a form the app drew into the page |
| `drawAgain(id, html)` | Puts a part in place, as live updates do, leaving the page where it is read |
| `goTo(address)` | Goes to a page of the pages |
| `query` | The query the page was opened with, as `URLSearchParams`. The script takes what a form did (`said`, `words`, `refused`, `draft`) out of the address once it has read it, so the app's script reads it here |
| `keep(form, name, value)`, `kept(form, name)` | Keeps something of the app's with a form's draft, such as passages quoted, as anything JSON holds, and gives it back; `null` forgets it |
| `ageWords(ms)` | The words of an age, which the app's script may replace with a function of its own |

A part drawn again sends the event `kvit:drawn` from its element, and a form that
wasn't sent sends `kvit:unsent` (see "Forms").

## Forms

A form with `data-draft="<name>"` remembers what was begun in it on the phone:

- the words of each field with `data-draft-field`;
- the options picked for the question the form asks (`data-question`), so that a
  pick isn't put into the next question;
- what the app's script adds for that question with `kvitPhone.keep`.

A page that names the draft in `Page.ClearDraft` forgets it as the page opens. Set
it on the page `phone.Back` goes to after your app took the form. Words typed while
the form was being sent are then still there. On a page opened in any other way, it
clears the whole draft.

If the answer to a form is lost, your app may already have taken the form, and the
user will send it again. You can detect this by giving the form a field marked
`data-form-id` with an id from `phone.FormID()`. The form sent again has the same
id, as long as the words, the picks and the question are the same. Your app must
remember the ids of the forms it took, and do nothing when a known id comes. After
the form is changed, or refused with `phone.Back`, it has another id. In this
example, the app's `Data` has a `FormID` from `phone.FormID()`:

```html
<form class="compose" method="post" action="/say" data-message="{{.Data.ID}}" data-draft="{{.Data.ID}}">
  <input type="hidden" name="id" value="{{.Data.FormID}}" data-form-id>
  <textarea name="words" data-draft-field="words" aria-label="Message"></textarea>
  <button type="submit" data-busy="Sending">Send</button>
</form>
```

The button shows its `data-busy` words while the form is being sent.

The script sends every form that posts, with the fields, the address and the
encoding the browser would use. It then goes to the page the app names with
`phone.Back`.

- **When the app doesn't answer,** the page stays as it is with its words, and says
  "Not sent · check the connection" at its foot. The buttons are as they were
  before the press, and pressing again sends the form again under the same id.
- **When the app answers with an error,** the page also stays, and says why after
  "Not sent". The reason is the text of the answer's `.notice.refused` or
  `main .empty`, as `srv.Problem` draws them, or the text of an `http.Error`.
- **Any other page** the app answers with is shown, such as the form drawn again
  with what was wrong in it.

A form that wasn't sent sends the event `kvit:unsent`. If your script changes
something when a button is pressed, such as a button that asks for a second tap,
put it back then.

A form with a `target`, or a button with a `formtarget`, is left to the browser.
Use it for an answer that isn't a page, such as a file. It only works for forms
without pictures.

In a form with pictures, the script takes them from the first file field and turns
each into a PNG of at most 2,560 pixels, which also reads the iPhone's HEIC. **The
app must answer it with `phone.Back`** or another redirect. After any other answer,
or a refusal that comes back to the same page, the page keeps its words and
pictures, and says "Not sent" with the reason.

## Live updates and notifications

A page whose `Page.Live` names an address keeps a server-sent events connection to
it while it is shown. The app's handler calls
`events, ok := phone.NewEvents(w, retry)`, and then sends one of these:

- `events.Parts(parts, query)` sends the HTML of parts of the page, by element id.
  The script puts each in place of that element's contents, and keeps open the
  `details[data-key]` that were open. Both arguments are `map[string]string`.
  `query` holds the values the page's live address should have the next time it
  connects, and may be nil.
- `events.Changed()` has the page asked for again.

If the address answers with an error, for example while the app restarts, the
script connects again after five seconds.

Notifications use the Web Push standard (`phone/webpush`). When the user presses
Allow notifications, the phone's browser gives an address at Apple's push service
and a key. `srv.Notify` encrypts each notification for that key (RFC 8291) and posts
it with a token signed by the pages' own key pair (VAPID, RFC 8292). No Apple
account is needed. Pressing a notification opens its `Link`.

A notification's `Tag` names it. A newer notification with the same tag replaces it,
and a page with `data-seen-tag="<tag>"` takes it down. A page with `Page.Listing`
takes down every notification whose tag isn't on any `[data-tag]` of the page.

### What still waits

An iPhone only takes a notification down when a page is open or another
notification arrives, so if the user answers a question at the PC, its notification
stays on the phone. `phone.Waiting` has it taken down at the next such moment, and
can put a number on the app's icon:

| Field | What it is |
|---|---|
| `Tags` | The tags (`Notification.Tag`) whose notifications may stay up. The phone takes down every other notification of the app's that was sent with a tag |
| `Count` | How many wait, for the tab's count |
| `OnIcon` | Puts `Count` on the app's icon, and takes the number off for 0 |
| `At` | When `Tags` were gathered, now when left out. A notification sent after it stays up |

The app gives it in three places, each of them optional:

1. `Notification.Waiting`, with each notification. The notification's own tag
   belongs in the list. When the list doesn't fit in a notification (4 kB, about
   200 tags), the notification is sent with just the count.
2. The address a tab's `CountFrom` names, answered with
   `phone.SendWaiting(w, waiting)` instead of `{"count": 3}`.
3. `Page.Waiting`, with a page the app draws.

Without it, notifications and counts work as described above. The number on the icon
stays until the phone is next told, so it's too high for a while after something is
settled at the PC.

## Tests for an app

An app's tests can use `phone/phonetest`, which has:

- a phone (`Open`, then `Pair`, `Get`, `Post`, `PostPictures`);
- a Tailscale that answers like a signed-in PC (`phonetest.Tailscale`);
- headless Chrome to run the script in (`Browse`), and a tab of it in which to go
  from page to page, type and press (`Visit`);
- pictures of pages at an iPhone's size in both themes (`Shoot`, `Sheet`).

Headless Chrome is the program `HEADLESS_SHELL` names, or Playwright's in
`~/.cache/ms-playwright`. Without it, a test that needs it is skipped.
