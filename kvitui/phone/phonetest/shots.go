package phonetest

import (
	"encoding/base64"
	"image"
	"image/draw"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
)

// An iPhone's screen, as the pictures are drawn: 393 by 852 points (an
// iPhone 15 or 16), at two dots to the point.
const (
	ScreenWide  = 393
	ScreenTall  = 852
	ScreenScale = 2
)

// Shot is one page to draw.
type Shot struct {
	// Name names the picture, which is <Name>-<theme>.png.
	Name string
	// Path is the page's address, asked for by the phone.
	Path string
	// Tall is how many points tall the picture is, the screen's when 0: a
	// taller one shows what is under the screen's foot.
	Tall int
	// Script runs the pages' scripts in the picture, which are left out
	// otherwise, for a page whose script draws part of it, or that has a
	// table with a long path or address, which base.js lets break.
	Script bool
	// Change changes the page's HTML before it is drawn, such as opening a
	// fold; nil for none.
	Change func(html string) string
}

// Themes are the themes the pictures are drawn in: the two a phone shows.
var Themes = []string{tokens.Light, tokens.Dark}

var (
	stylesheet = regexp.MustCompile(`<link rel="stylesheet" href="(/[^"?]+)[^"]*">`)
	script     = regexp.MustCompile(`<script src="(/[^"?]+)[^"]*"([^>]*)></script>`)
	source     = regexp.MustCompile(`src="(/[^"]*)"`)
)

// Shoot draws each page as the phone shows it into folder, in each of
// Themes, and answers the pictures' files, theme by theme. The pages are
// drawn by headless Chrome (HeadlessShell; the test is skipped without one)
// from what the phone is sent, with the theme's colours alone, so a picture
// is in its theme whatever Chrome is set to, and with the stylesheets and
// pictures the page asks for put in it.
func Shoot(t testing.TB, p *Phone, folder string, shots []Shot) map[string][]string {
	t.Helper()
	shell := HeadlessShell(t)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string][]string{}
	for _, theme := range Themes {
		for _, shot := range shots {
			response, page := p.Get(shot.Path)
			if response.StatusCode != http.StatusOK {
				t.Fatalf("%s answered %d", shot.Path, response.StatusCode)
			}
			page = p.inline(page, theme, shot.Script)
			if shot.Change != nil {
				page = shot.Change(page)
			}
			tall := shot.Tall
			if tall == 0 {
				tall = ScreenTall
			}
			page = strings.Replace(page, "<body", `<body style="min-height:`+strconv.Itoa(tall)+`px"`, 1)
			file := filepath.Join(folder, shot.Name+"-"+theme+".html")
			if err := os.WriteFile(file, []byte(page), 0o644); err != nil {
				t.Fatal(err)
			}
			picture := strings.TrimSuffix(file, ".html") + ".png"
			out, err := headless(shell, "--hide-scrollbars", "--force-device-scale-factor="+strconv.Itoa(ScreenScale),
				"--screenshot="+picture, "--window-size="+strconv.Itoa(ScreenWide)+","+strconv.Itoa(tall), "file://"+file).CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v\n%s", shot.Name, err, out)
			}
			os.Remove(file)
			files[theme] = append(files[theme], picture)
		}
	}
	return files
}

// inline puts in the page what it asks the server for: the theme's colours
// for /theme.css, the other stylesheets, the pictures, and the scripts when
// they run, since a page drawn from a file asks nothing of the server. A
// script that waits for the page (defer), as the layout's do, is put at the
// end of its body, in the order the page asks for them: one written in the page
// runs where it stands, and in the head it would find no body.
func (p *Phone) inline(page, theme string, scripts bool) string {
	page = stylesheet.ReplaceAllStringFunc(page, func(link string) string {
		path := stylesheet.FindStringSubmatch(link)[1]
		if path == "/theme.css" {
			scheme := "light"
			if theme == tokens.Dark {
				scheme = "dark"
			}
			return "<style>" + phone.ColoursCSS(theme) + ":root{color-scheme:" + scheme + "}</style>"
		}
		_, css := p.Get(path)
		return "<style>" + css + "</style>"
	})
	var atTheEnd strings.Builder
	page = script.ReplaceAllStringFunc(page, func(tag string) string {
		if !scripts {
			return ""
		}
		found := script.FindStringSubmatch(tag)
		_, js := p.Get(found[1])
		js = "<script>" + js + "</script>"
		if slices.Contains(strings.Fields(found[2]), "defer") {
			atTheEnd.WriteString(js)
			return ""
		}
		return js
	})
	page = source.ReplaceAllStringFunc(page, func(src string) string {
		path := strings.ReplaceAll(source.FindStringSubmatch(src)[1], "&amp;", "&")
		response, data := p.Get(path)
		kind := response.Header.Get("Content-Type")
		return `src="data:` + kind + `;base64,` + base64.StdEncoding.EncodeToString([]byte(data)) + `"`
	})
	if at := strings.LastIndex(page, "</body>"); at >= 0 {
		return page[:at] + atTheEnd.String() + page[at:]
	}
	return page + atTheEnd.String()
}

// Sheet puts pictures of one size side by side, four to a row, into one
// picture at into.
func Sheet(t testing.TB, pictures []string, into string) {
	t.Helper()
	var drawn []image.Image
	for _, file := range pictures {
		f, err := os.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		picture, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		drawn = append(drawn, picture)
	}
	if len(drawn) == 0 {
		return
	}
	w, h := drawn[0].Bounds().Dx(), drawn[0].Bounds().Dy()
	gap := 24
	columns := min(4, len(drawn))
	rows := (len(drawn) + columns - 1) / columns
	out := image.NewNRGBA(image.Rect(0, 0, columns*w+(columns+1)*gap, rows*h+(rows+1)*gap))
	for i, picture := range drawn {
		x, y := gap+(i%columns)*(w+gap), gap+(i/columns)*(h+gap)
		draw.Draw(out, image.Rect(x, y, x+w, y+h), picture, picture.Bounds().Min, draw.Src)
	}
	f, err := os.Create(into)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, out); err != nil {
		t.Fatal(err)
	}
}
