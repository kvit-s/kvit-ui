package phone_test

import (
	"image/color"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/kvit-s/kvit-ui/kvitui/phone/phonetest"
)

// With KVIT_PHONE_SHOTS naming a folder, the sample page (example_test.go)
// and the specimen of every shared part (specimen_test.go) are drawn there
// as an iPhone shows them, in the light and the dark theme, and the pairing
// page with them; each theme's pictures are also put side by side in
// pages-<theme>.png.
//
//	KVIT_PHONE_SHOTS="$PWD/build/phone" go test ./kvitui/phone -run TestShotsOfThePages
func TestShotsOfThePages(t *testing.T) {
	folder := os.Getenv("KVIT_PHONE_SHOTS")
	if folder == "" {
		t.Skip("KVIT_PHONE_SHOTS names no folder")
	}
	icon, err := os.ReadFile("../../cmd/kvit-ui-gallery/icons/kvit-ui-gallery-64.png")
	if err != nil {
		t.Fatal(err)
	}
	sample, err := newSample(filepath.Join(t.TempDir(), "phone.json"), icon)
	if err != nil {
		t.Fatal(err)
	}
	p := phonetest.Open(t, sample, "sample_phone")
	unpaired := phonetest.Open(t, sample, "sample_phone")
	p.Pair()
	shots := phonetest.Shoot(t, p, folder, []phonetest.Shot{{Name: "sample", Path: "/"}})
	paired := phonetest.Shoot(t, unpaired, folder, []phonetest.Shot{{Name: "pair", Path: "/pair"}})

	srv, _ := newServer(t, nil)
	page := pageWith(t, srv, specimen)
	srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { srv.Render(w, r, page, specimenPage()) })
	specimenPhone := phonetest.Open(t, srv, cookie)
	specimenPhone.Pair()
	specimens := phonetest.Shoot(t, specimenPhone, folder, []phonetest.Shot{
		{Name: "specimen", Path: "/"},
		{Name: "specimen-whole", Path: "/", Tall: 2334, Change: func(html string) string {
			return strings.Replace(html, `<details class="fold" data-key="steps">`, `<details class="fold" data-key="steps" open>`, 1)
		}},
	})
	for _, theme := range phonetest.Themes {
		all := append(append(append([]string{}, shots[theme]...), paired[theme]...), specimens[theme][0])
		phonetest.Sheet(t, all, filepath.Join(folder, "pages-"+theme+".png"))
	}
	_ = phone.Page{}
}

// A picture drawn with Shot.Script shows what the pages' scripts draw, the
// app's after kvit-ui's as on the phone, and one drawn without it does not.
func TestAPictureShowsWhatTheScriptDraws(t *testing.T) {
	const drawn = `<p id="drawn" style="position: fixed; inset: 0; margin: 0; background: rgb(0, 0, 255)"></p>`
	srv, _ := newServer(t, func(o *phone.Options) {
		o.Script = []byte(`if (window.kvitPhone) kvitPhone.drawAgain('part', '` + drawn + `');`)
	})
	page := pageWith(t, srv, `{{define "content"}}<div id="part"></div>{{end}}`)
	srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		srv.Render(w, r, page, phone.Page{Title: "Today"})
	})
	p := phonetest.Open(t, srv, cookie)
	p.Pair()
	shots := phonetest.Shoot(t, p, t.TempDir(), []phonetest.Shot{
		{Name: "without", Path: "/"},
		{Name: "with", Path: "/", Script: true},
	})
	for _, theme := range phonetest.Themes {
		for i, want := range []bool{false, true} {
			f, err := os.Open(shots[theme][i])
			if err != nil {
				t.Fatal(err)
			}
			picture, err := png.Decode(f)
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
			middle := picture.Bounds().Max.Div(2)
			got := color.NRGBAModel.Convert(picture.At(middle.X, middle.Y)) == color.NRGBA{B: 255, A: 255}
			if got != want {
				t.Errorf("%s: what the script draws is shown: %v, want %v", filepath.Base(shots[theme][i]), got, want)
			}
		}
	}
}
