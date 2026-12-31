package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
)

// Every component in the catalogue is in the gallery shown on GitHub, once.
func TestTheGalleryHasEveryComponent(t *testing.T) {
	seen := map[string]int{}
	for _, g := range publicGroups {
		for _, c := range g.components {
			seen[c.name]++
			e, ok := entryNamed(c.name)
			if !ok {
				t.Errorf("publishtext.go has %s, which is not in the catalogue", c.name)
				continue
			}
			for _, i := range c.pick {
				if i < 0 || i >= len(e.specimens) {
					t.Errorf("publishtext.go picks specimen %d of %s, which has %d", i, c.name, len(e.specimens))
				}
			}
		}
	}
	for _, e := range catalog {
		if seen[e.name] != 1 {
			t.Errorf("%s is in publishtext.go %d times, want once", e.name, seen[e.name])
		}
	}
}

// Every page is in the sidebar's groups, once and in the group its entry
// names: a page missing there is in neither the sidebar nor the catalogue's
// index.
func TestEveryPageIsInItsGroup(t *testing.T) {
	in := map[string][]string{}
	for _, g := range groups {
		for _, page := range g.pages {
			in[page] = append(in[page], g.name)
			if !hasPage(page) {
				t.Errorf("the group %s lists %s, which has no page", g.name, page)
			}
		}
	}
	for _, e := range catalog {
		if got := in[e.name]; len(got) != 1 || got[0] != e.group {
			t.Errorf("%s is in the groups %v, want %s alone", e.name, got, e.group)
		}
	}
}

// docs/gallery is what --publish writes: the page's words, and a picture for
// everything on it. Whether a picture is still how its component looks is
// not checked, since its text is drawn in the fonts of the machine that drew
// it.
func TestThePublishedGalleryIsCurrent(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	const again = "run ./build.sh --publish"
	got, err := os.ReadFile(filepath.Join(root, publishPath, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != renderGallery() {
		t.Errorf("%s/README.md is not what --publish writes; %s", publishPath, again)
	}
	entries, err := os.ReadDir(filepath.Join(root, publishPath, "pictures"))
	if err != nil {
		t.Fatal(err)
	}
	var have []string
	for _, e := range entries {
		have = append(have, e.Name())
	}
	want := publishedPictures()
	slices.Sort(want)
	if !slices.Equal(have, want) {
		for _, name := range want {
			if !slices.Contains(have, name) {
				t.Errorf("no picture %s; %s", name, again)
			}
		}
		for _, name := range have {
			if !slices.Contains(want, name) {
				t.Errorf("the picture %s is of nothing in the gallery; %s", name, again)
			}
		}
	}
}

// The README's pictures and the files and headings it links to are there, and so
// are the gallery's. Neither says how many components there are, since the number
// changes whenever one is added.
func TestTheREADMEsLinksLead(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	link := regexp.MustCompile(`\]\(([^)\s]+)\)|(?:src|srcset)="([^"]+)"`)
	heading := regexp.MustCompile(`(?m)^#+ (.+)$`)
	count := regexp.MustCompile(`\d+\s+components\b`)
	headings := map[string][]string{}
	for _, page := range []string{"README.md", filepath.Join(publishPath, "README.md")} {
		text, err := os.ReadFile(filepath.Join(root, page))
		if err != nil {
			t.Fatal(err)
		}
		if said := count.FindString(string(text)); said != "" {
			t.Errorf("%s says %q; leave the number out, as it changes with each new component", page, said)
		}
		for _, m := range link.FindAllStringSubmatch(string(text), -1) {
			to := m[1] + m[2]
			if strings.Contains(to, "://") {
				continue
			}
			file, at, _ := strings.Cut(to, "#")
			path := filepath.Join(root, page)
			if file != "" {
				path = filepath.Join(filepath.Dir(path), file)
			}
			if _, err := os.Stat(path); err != nil {
				t.Errorf("%s links to %s, which is not there", page, to)
				continue
			}
			if at == "" {
				continue
			}
			if headings[path] == nil {
				target, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				for _, h := range heading.FindAllStringSubmatch(string(target), -1) {
					headings[path] = append(headings[path], anchor(h[1]))
				}
			}
			if !slices.Contains(headings[path], at) {
				t.Errorf("%s links to %s, and no heading there has that link", page, to)
			}
		}
	}
}

// The sample window, the first thing a visitor sees of the library, follows
// the rules the library checks an app against.
func TestTheSampleWindowFollowsTheRules(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	ui.Theme.SetReducedMotion(true)
	var w *kvitui.Window
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: windowWidth, Height: windowHeight},
		unison.StartupFinishedCallback(func() {
			if w, err = newSampleWindow(ui); err == nil {
				w.ToFront()
			}
		}))
	if err != nil {
		t.Fatal(err)
	}
	defer screen.Stop()
	screen.Sync()
	s := uitest.Attach(t, screen, ui, w)
	s.CheckNamed()
	s.CheckLabels()
	s.CheckReach()
	var screens []uitest.Screen
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		s.Do(func() { ui.SetForm(form) })
		s.Sync()
		screens = append(screens, s.Collect("sample, "+form.String()+" form"))
	}
	uitest.CheckApp(t, screens)
}
