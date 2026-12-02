# What kvit-ui asks of Kvit Works: serve the phone pages with kvit-ui's `phone` package

This is a brief for a session working in the kvit-works repository, written
2026-12-02 in kvit-ui. It asks Kvit Works to serve its phone pages with the
package kvit-ui now holds for them, and to delete its own copies of the parts
that moved there, so that Kvit Works and kvit-hub serve their phone pages
with one copy of those parts.

## Background

**Kvit Works' phone pages.** The Kvit Works client on the owner's PC (Aorus)
serves a small web app to his iPhone through Tailscale
(`docs/phone-pages.md` in kvit-works). The code is `ui/phone` (the pages,
pairing, the gate, Tailscale, notifications, the stylesheet, script and
service worker), `ui/webpush` (encrypting and signing a notification) and
`ui/dialogs/settingsphone.go` (the Phone section of the settings).

**kvit-ui's `phone` package.** The owner asked on 1 December 2026 to use
kvit-hub from the phone as he uses Kvit Works, and chose on 2 December to
have the parts the two apps share in kvit-ui first. kvit-ui now has them,
taken from Kvit Works' `main` at `f2aab2f3`:

- `phone`: the pairing file and codes, the gate in front of the pages,
  Tailscale's state and set-up, the layout with its bar, tabs and notices,
  the base stylesheet and script, the service worker, the manifest and
  home-screen icon, live updates, pictures sent from the phone, and
  notifications;
- `phone/webpush`: Kvit Works' `ui/webpush`, unchanged but for its package
  comment;
- `phone/phonetest`: a paired phone for tests, a stand-in Tailscale,
  headless Chrome, and pictures of pages at an iPhone's size;
- `platform.Idle()`: how long the PC has had no input;
- `kvitui.NewPhoneSettings`: the Phone section of the settings, with its QR
  code.

kvit-ui's `docs/phone-pages.md` says how an app uses them. Its last section,
"Kvit Works' switch", is a table of what replaces what; this brief says the
same at more length. kvit-hub will serve its own pages with the package, at
port 8443 of the same Tailscale name.

## Before starting

Kvit Works names kvit-ui at one commit in its `go.mod`. The package must be
on kvit-ui's `main` on GitHub first (kvit-ui track `phone-pages-42e2a7`, once
the owner has pushed it); then move to that commit with
`go get github.com/kvit-s/kvit-ui@<commit>`. kvit-ui's new module needs
`rsc.io/qr` and `golang.org/x/net`, which Kvit Works already has.

On 2026-12-02, Kvit Works at `f2aab2f3` built against kvit-ui's working copy
with the package, and its `ui/phone` and `ui/webpush` tests passed: the
package adds to kvit-ui and changes nothing Kvit Works uses today.

## What to change

1. **The server.** Make a `phone.Server` with these options, which keep
   everything the owner's iPhone already has:

   | Option | Value |
   |---|---|
   | `Name` | `"Kvit Works"` |
   | `Icon` | the program's icon, as `Options.Icon` is today |
   | `File` | `phone.json` in the client's configuration folder, the file kept today |
   | `Cookie` | `"kvit_phone"`, the cookie the iPhone holds today |
   | `FirstPort`, `LastPort` | 47310 and 47399 |
   | `HTTPSPort` | 0 (443) |
   | `Stylesheet`, `Script` | what is left of `static/app.css` and `static/app.js` (point 6) |
   | `Said` | the `said` map in `pages.go` |
   | `PairHint` | `"Shown in the client's settings, under Phone"` |
   | `NotPages` | `/live/`, `/picture/`, `/waiting/` (`/notify/` is always one) |
   | `Serving` | starts and stops the notification watcher |
   | `Changed`, `Log`, `Tailscale`, `PushClient`, `Now` | as `Options` has them today |

   `srv.Follow(store, "phone.pages")` replaces `Server.Follow`. Kvit Works'
   own `Server` keeps what is its own (the coordinators, the watcher, the
   Waiting count) around it, and adds its pages with `srv.HandleFunc`.
   Delete `store.go`, `tailscale.go`, `os_windows.go`, `os_other.go`,
   `ServeHTTP`, `sameOrigin`, `phoneOf`, the pairing handlers, `manifest`,
   `homeIcon`, `notifyKey`, `subscribe`, and `theme.go` except
   `exportColours`. A page's phone is `phone.PhoneOf(r)`.

2. **The pages' layout.** `pages/layout.html` gives way to kvit-ui's: parse
   each page's template, and the shared ones (`plan`, `goes`, `stopped`,
   `presses`, the symbols), into a copy of `srv.Layout()` with Kvit Works'
   functions added. `view` becomes `phone.Page`: `Tab` becomes `Tabs`
   (Waiting with `Count` from the Waiting counter and `CountFrom:
   "/waiting/count"`, Start, Projects); `Math` and `Mermaid` become `Head`,
   the two scripts the layout writes today; the Waiting page sets `Listing`.
   `render` becomes `srv.Render`, `problem` `srv.Problem`, `back`
   `phone.Back`, `newID` `phone.FormID`. `pair.html` and `problem.html` go;
   the package draws both. The Waiting tab's count is `span.tab-count` with
   `data-count-from` rather than `data-waiting-count`.

3. **Live updates.** `live.go` uses `phone.NewEvents(w, liveRetry)`. The
   `reply` event becomes `events.Parts` with the parts `reply`, `work` and
   `waiting` by their element ids, and `{"progress": …}` as its query;
   `changed` becomes `events.Changed()`, and the waiting comment
   `events.Waiting()`.

4. **Notifications.** The watcher keeps deciding what is told and when.
   `tell` becomes `srv.Notify(phone.Notification{Title, Body, Link, Tag})`
   for each notification, which sends to every phone that allowed them and
   forgets an ended subscription; `store.subscribed()` becomes
   `srv.Notifies()`; `Idle` becomes `platform.Idle`.

5. **Pictures.** `pictureAsPNG` becomes `phone.PictureAsPNG`, and
   `picturesOf` can use `phone.PicturesOf(r, "pictures")`, which answers each
   picture's PNG bytes for Kvit Works to put in base64.

6. **The stylesheet and the script.** Remove from `static/app.css` and
   `static/app.js` what kvit-ui's `phone/static/base.css` and `base.js` now
   hold, and keep the rest. Kvit Works keeps: quoting part of a reply,
   comments on a file, a Push's fold (`details[data-goes]`), tracks, files,
   changes, steps, plans, stages, checks, `.push-press`, `.path`, the diff
   counts. Then:
   - add `.push-press:active` and `.track-name:active`, which the base
     stylesheet leaves to the app;
   - register the quotes as typing:
     `kvitPhone.whileTyping(() => quotes.length > 0)`;
   - run MathJax and mermaid.js on a part drawn again:
     `document.addEventListener('kvit:drawn', (e) => finishDrawing(e.target))`;
   - use `kvitPhone.showChanged` and `kvitPhone.wire` where the script
     calls its own today.
   `static/sw.js` goes; the package serves its own.

7. **The settings section.** `ui/dialogs/settingsphone.go` gives way to
   `kvitui.NewPhoneSettings(ui, server, "phone.pages")`, put in This PC where
   the Phone section is today, with its `Changed` called from the server's
   `Changed` and its `Refresh` as the settings open. Drop `rsc.io/qr` if
   nothing else uses it.

8. **Tests.** The tests of what moved now run in kvit-ui: the RFC 8291
   example and the other Web Push tests, pairing with a wrong code, an
   expired code and a code used twice, no cookie, a form from another site,
   another Tailscale account, Tailscale's set-up and the older-read case, the
   pairing file, the digests, and the script's notification and press
   tests. Keep Kvit Works' tests of its own pages, moved onto
   `phonetest.Open` and `Pair` or onto its own harness with the cookie
   `kvit_phone`. `TestShotsOfThePages` can draw with `phonetest.Shoot`.

## What must stay the same

The pages must behave as kvit-works' `docs/phone-pages.md` says. In
particular:

- the iPhone paired today stays paired: the same `phone.json`, cookie name
  and port, and the address `https://aorus.tail585a76.ts.net`;
- notifications reach it without allowing them again: the key pair and
  subscription in `phone.json` are read as they are;
- every page draws as it does today. Draw the pages with `KVIT_PHONE_SHOTS`
  before the switch and after it, in both themes, and compare the two sets.

These small differences come with the package; say in the reply if any is
unwanted:

- a wrong pairing code says "Not the code Kvit Works shows" rather than "Not
  the code the client shows";
- a chosen picture's Remove is named "Remove picture 1" for a screen reader;
- the Phone section shows Tailscale's state in a row of its own; its press
  is Connect Tailscale rather than Set up Tailscale, since kvit-ui's wording
  rules leave "set" out of a command's verbs, with Check again when what is
  missing is set in Tailscale itself; and the code's minutes left count down
  while it is shown.

## The result wanted

- Kvit Works serving its pages with kvit-ui's `phone`, with `ui/webpush`,
  the moved files and `settingsphone.go` deleted, and `./build.sh --test`
  passing.
- The two sets of pictures, before and after, with any difference named.
- kvit-works' `docs/phone-pages.md` updated where it names the moved code
  ("Where the code is", "What the client keeps").
- In the reply: what changed, anything kept in Kvit Works and why, and the
  commit.
