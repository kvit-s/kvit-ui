package phone

// What makes the pages an app on the phone's home screen: the manifest with
// the app's name, colours and icon; the icon drawn at the sizes the phone
// asks for; the service worker, which shows notifications; and the
// stylesheets and scripts every page asks for, under their content's digest
// so the phone keeps them.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"net/http"
	"strings"

	"golang.org/x/image/draw"

	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
)

// asset is a stylesheet or a script every page asks for.
type asset struct {
	kind    string
	data    []byte
	version string
}

// keptFor is how a stylesheet or a script asked for under its digest is
// sent: the phone keeps it for a year, since another build names another
// digest.
const keptFor = "public, max-age=31536000, immutable"

// prepare reads the templates and the static files and adds kvit-ui's own
// routes to the mux.
func (s *Server) prepare() {
	s.assets = map[string]asset{}
	add := func(name, kind string, data []byte) {
		if data == nil {
			return
		}
		sum := sha256.Sum256(data)
		s.assets[name] = asset{kind: kind, data: data, version: hex.EncodeToString(sum[:6])}
	}
	css, js := "text/css; charset=utf-8", "text/javascript; charset=utf-8"
	add("theme.css", css, []byte(ThemeCSS()))
	base, _ := files.ReadFile("static/base.css")
	add("base.css", css, base)
	script, _ := files.ReadFile("static/base.js")
	add("base.js", js, script)
	add("app.css", css, s.opts.Stylesheet)
	add("app.js", js, s.opts.Script)

	functions := template.FuncMap{
		"asset":    func(name string) string { return "/" + name + "?v=" + s.assets[name].version },
		"hasAsset": func(name string) bool { _, ok := s.assets[name]; return ok },
		"appName":  func() string { return s.opts.Name },
		"waiting": func(w *Waiting) string {
			data, _ := json.Marshal(w)
			return string(data)
		},
	}
	s.layout = template.Must(template.New("layout").Funcs(functions).ParseFS(files, "templates/layout.html"))
	s.pair = template.Must(s.Layout().ParseFS(files, "templates/pair.html"))
	s.fault = template.Must(s.Layout().ParseFS(files, "templates/problem.html"))

	s.icons = map[int][]byte{180: homeIcon(s.opts.Icon, 180), 512: homeIcon(s.opts.Icon, 512)}
	name, _ := json.Marshal(s.opts.Name)
	worker, _ := files.ReadFile("static/sw.js")
	away := []byte("null")
	if s.opts.Away {
		away, _ = json.Marshal(s.awayPage())
	}
	s.worker = append([]byte("const appName = "+string(name)+";\nconst awayPage = "+string(away)+";\n"), worker...)

	m := s.mux
	m.HandleFunc("GET /pair", s.pairPage)
	m.HandleFunc("POST /pair", s.pairPhone)
	m.HandleFunc("GET /manifest.webmanifest", s.manifest)
	m.HandleFunc("GET /icon.png", func(w http.ResponseWriter, r *http.Request) { checked(w, "image/png", s.icons[180]) })
	m.HandleFunc("GET /icon-512.png", func(w http.ResponseWriter, r *http.Request) { checked(w, "image/png", s.icons[512]) })
	for name, a := range s.assets {
		m.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("v") != a.version {
				checked(w, a.kind, a.data)
				return
			}
			w.Header().Set("Content-Type", a.kind)
			w.Header().Set("Cache-Control", keptFor)
			w.Write(a.data)
		})
	}
	// The service worker is asked for by its own address, which the phone
	// checks again as it opens a page.
	m.HandleFunc("GET /sw.js", func(w http.ResponseWriter, r *http.Request) { checked(w, js, s.worker) })
	m.HandleFunc("GET /notify/key", s.notifyKey)
	m.HandleFunc("POST /notify/subscribe", s.subscribe)
}

// awayPage is the page the service worker shows while the PC does not
// answer. It asks nothing of the PC to be drawn, so its colours are in it.
func (s *Server) awayPage() string {
	var colours strings.Builder
	used := []string{"WindowBackground", "TextPrimary", "TextSecondary", "Accent", "OnAccent", "FocusRing"}
	colours.WriteString(":root{color-scheme:light dark;")
	writeColours(&colours, tokens.TokensFor(tokens.Light), used...)
	colours.WriteString("}@media (prefers-color-scheme: dark){:root{")
	writeColours(&colours, tokens.TokensFor(tokens.Dark), used...)
	colours.WriteString("}}")
	page := template.Must(template.ParseFS(files, "templates/away.html"))
	var b bytes.Buffer
	if err := page.Execute(&b, struct {
		Name    string
		Colours template.CSS
	}{s.opts.Name, template.CSS(colours.String())}); err != nil {
		s.logf("page while the PC is away: %v", err)
	}
	return b.String()
}

// checked sends data for the phone to check again each time it is asked
// for.
func checked(w http.ResponseWriter, kind string, data []byte) {
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(data)
}

// manifest is what the phone reads to add the pages to its home screen.
func (s *Server) manifest(w http.ResponseWriter, r *http.Request) {
	type icon struct {
		Src   string `json:"src"`
		Sizes string `json:"sizes"`
		Type  string `json:"type"`
	}
	data, _ := json.Marshal(struct {
		Name            string `json:"name"`
		ShortName       string `json:"short_name"`
		StartURL        string `json:"start_url"`
		Scope           string `json:"scope"`
		Display         string `json:"display"`
		BackgroundColor string `json:"background_color"`
		ThemeColor      string `json:"theme_color"`
		Icons           []icon `json:"icons"`
	}{s.opts.Name, s.opts.Name, "/", "/", "standalone", Colour("WindowBackground"), Colour("WindowBackground"),
		[]icon{{"/icon.png", "180x180", "image/png"}, {"/icon-512.png", "512x512", "image/png"}}})
	checked(w, "application/manifest+json", data)
}

// homeIcon is the app's icon on a square of the light theme's window
// colour, side pixels wide, with an eighth of the side clear round it: the
// phone draws a picture's clear parts black on its home screen.
func homeIcon(icon []byte, side int) []byte {
	square := image.NewNRGBA(image.Rect(0, 0, side, side))
	r, g, b := palette.Hex(Colour("WindowBackground")).RGBA8()
	draw.Draw(square, square.Bounds(), &image.Uniform{C: color.NRGBA{R: r, G: g, B: b, A: 255}}, image.Point{}, draw.Src)
	if picture, _, err := image.Decode(bytes.NewReader(icon)); err == nil {
		inset := side / 8
		draw.CatmullRom.Scale(square, image.Rect(inset, inset, side-inset, side-inset), picture, picture.Bounds(), draw.Over, nil)
	}
	var out bytes.Buffer
	png.Encode(&out, square)
	return out.Bytes()
}
