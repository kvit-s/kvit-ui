package phone_test

import (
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
		{Name: "specimen-whole", Path: "/", Tall: 1760, Change: func(html string) string {
			return strings.Replace(html, `<details class="fold" data-key="steps">`, `<details class="fold" data-key="steps" open>`, 1)
		}},
	})
	for _, theme := range phonetest.Themes {
		all := append(append(append([]string{}, shots[theme]...), paired[theme]...), specimens[theme][0])
		phonetest.Sheet(t, all, filepath.Join(folder, "pages-"+theme+".png"))
	}
	_ = phone.Page{}
}
