package uitest

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/richardwilkes/unison"
)

// "Set at" finds where an app writes a word: case and all, with what a
// kvit-ui component adds taken off, through + as well as format strings,
// nearest the word's component first, never in a file the app says holds no
// screen's words, and not at all for a digit or a monogram.
func TestSetAtFindsWhereTheAppWritesAWord(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/app\n")
	write("ui/card/card.go", `package card

import "strconv"

var push = "Push and archive"

func turn(n int) string { return "Your message, turn " + strconv.Itoa(n) }

func running(title string) string { return title + " is running" }

var menu = "&File"

var commit = "Commit"

const ledger = "ledger"

var key = "1"

var monogram = "AT"
`)
	write("ui/mail/mail.go", `package mail

var push = "Push and archive"
`)
	write("cmd/shots.go", `package main

var push = "Push and archive"
`)
	old := SourceWithoutWords
	SourceWithoutWords = []string{"cmd/shots.go"}
	t.Cleanup(func() { SourceWithoutWords = old })
	t.Chdir(filepath.Join(root, "ui", "card")) // as the app's own test runs
	ix := indexFor(moduleRoot())
	near := placeNear{folders: []string{"ui/card"}}
	for _, c := range []struct{ word, want string }{
		{"Push and archive", "ui/card/card.go:5, ui/mail/mail.go:3"},
		{"Push and archive (Ctrl+Shift+P)", "ui/card/card.go:5, ui/mail/mail.go:3"},
		{"Your message, turn 3", "ui/card/card.go:7 (formatted)"},
		{"atlas is running", "ui/card/card.go:9 (formatted)"},
		{"File", "ui/card/card.go:11, kvit-ui/menubar.go:"}, // kvit-ui's own menu title comes second
		{"Commit…", "ui/card/card.go:13"},
		{"Ledger", ""},
		{"1", ""},
		{"AT", ""},
	} {
		got := ix.setAt(c.word, near)
		if strings.HasSuffix(c.want, ":") && strings.HasPrefix(got, c.want) {
			continue
		}
		if got != c.want {
			t.Errorf("%q is set at %q, want %q", c.word, got, c.want)
		}
	}
	if got := ix.setAt("Push and archive", placeNear{folders: []string{"ui/mail"}}); !strings.HasPrefix(got, "ui/mail/mail.go:3") {
		t.Errorf("for a word in the mail package, Push and archive is set at %q, with the card's place first", got)
	}
}

// A file outside the test's module, such as one of unison's in Go's module
// cache, is named from its own module's root, the same on every machine.
func TestSourcePlaceNamesAnotherModulesFileFromItsRoot(t *testing.T) {
	f := runtime.FuncForPC(reflect.ValueOf(unison.NewPanel).Pointer())
	file, _ := f.FileLine(f.Entry())
	if got := sourcePlace(file); got != "unison/panel.go" {
		t.Errorf("unison's NewPanel is in %q, named %q", file, got)
	}
}
