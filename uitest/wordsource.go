package uitest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	kvitui "github.com/kvit-s/kvit-ui"
)

// sourceLiteral is one string literal in a program's source, and where it is.
type sourceLiteral struct {
	value string
	where string // file:line, from the module's root
	parts []string
	// fixedStart and fixedEnd say whether the literal starts and ends with
	// fixed text rather than a format verb, so a word from it must too.
	fixedStart, fixedEnd bool
	fixed                int // the length of its fixed text
}

// sourceIndex is the string literals of a module, and of kvit-ui's own
// components, read once per test run.
type sourceIndex struct {
	exact    map[string][]string // a literal's value, plain, to where it is
	patterns []sourceLiteral     // the literals with a format verb in them
}

var (
	sourceIndexes   = map[string]*sourceIndex{}
	sourceIndexesMu sync.Mutex
)

// formatVerb is a format verb in a literal passed to fmt, such as %d or %q.
var formatVerb = regexp.MustCompile(`%[-+# 0-9.*]*[a-zA-Z]`)

// indexFor is the index of the literals under a module's root, and in
// kvit-ui's own package, built the first time it is asked for.
func indexFor(root string) *sourceIndex {
	sourceIndexesMu.Lock()
	defer sourceIndexesMu.Unlock()
	if ix, ok := sourceIndexes[root]; ok {
		return ix
	}
	ix := &sourceIndex{exact: map[string][]string{}}
	if root != "" {
		ix.read(root, root, "", true)
	}
	if lib := kvituiDir(); lib != "" && lib != root {
		ix.read(lib, lib, "kvit-ui/", false)
	}
	sourceIndexes[root] = ix
	return ix
}

// kvituiDir is the folder of kvit-ui's own components in this build, "" when
// it cannot be found.
func kvituiDir() string {
	f := runtime.FuncForPC(reflect.ValueOf(kvitui.NewButton).Pointer())
	if f == nil {
		return ""
	}
	file, _ := f.FileLine(f.Entry())
	return filepath.Dir(file)
}

// read adds the string literals of the Go files under dir, other than
// tests, to the index, each placed by its path from the folder from, after
// prefix. deep reads the folders under dir as well.
func (ix *sourceIndex) read(dir, from, prefix string, deep bool) {
	fset := token.NewFileSet()
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if path != dir && (!deep || name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".") || name == "build") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			rel = path
		}
		rel = prefix + filepath.ToSlash(rel)
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(lit.Value)
			if err != nil || !hasLetterOrDigit(value) {
				return true
			}
			where := fmt.Sprintf("%s:%d", rel, fset.Position(lit.Pos()).Line)
			key := plain(value)
			ix.exact[key] = append(ix.exact[key], where)
			if formatVerb.MatchString(value) {
				var parts []string
				for _, p := range formatVerb.Split(value, -1) {
					if p = plain(p); p != "" {
						parts = append(parts, p)
					}
				}
				if fixed := len(strings.Join(parts, "")); fixed >= minPatternText {
					verbs := formatVerb.FindAllStringIndex(value, -1)
					ix.patterns = append(ix.patterns, sourceLiteral{value: value, where: where, parts: parts, fixed: fixed,
						fixedStart: verbs[0][0] > 0, fixedEnd: verbs[len(verbs)-1][1] < len(value)})
				}
			}
			return true
		})
		return nil
	})
}

// minPatternText is how many characters of fixed text a format string must
// have before a word is said to come from it, so "%d" alone matches
// nothing.
const minPatternText = 4

// minPatternShare says how much of a word a format string's fixed text must
// make up: at least one part in minPatternShare, so a short fixed text
// matches only short words.
const minPatternShare = 3

// maxPlaces is how many places a word set in several is listed at.
const maxPlaces = 2

// setAt says where in the source a word's text is written: the literal that
// holds it whole, or a format string whose fixed parts it has in order.
func (ix *sourceIndex) setAt(words string) string {
	key := plain(words)
	if places := ix.exact[key]; len(places) > 0 {
		return listPlaces(places)
	}
	var found []string
	for _, p := range ix.patterns {
		if p.fixed*minPatternShare < len(key) || p.fixedStart && !strings.HasPrefix(key, p.parts[0]) ||
			p.fixedEnd && !strings.HasSuffix(key, p.parts[len(p.parts)-1]) {
			continue
		}
		if inOrder(key, p.parts) {
			found = append(found, p.where)
		}
	}
	if len(found) > 0 {
		return listPlaces(found) + " (formatted)"
	}
	return ""
}

// listPlaces lists the first places and how many more there are, each
// place once.
func listPlaces(places []string) string {
	places = slices.Compact(slices.Clone(places))
	if len(places) <= maxPlaces {
		return strings.Join(places, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(places[:maxPlaces], ", "), len(places)-maxPlaces)
}

// inOrder reports whether s holds every part, in order.
func inOrder(s string, parts []string) bool {
	at := 0
	for _, p := range parts {
		i := strings.Index(s[at:], p)
		if i < 0 {
			return false
		}
		at += i + len(p)
	}
	return true
}
