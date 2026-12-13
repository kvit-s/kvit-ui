package uitest

import (
	"bufio"
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	kvitui "github.com/kvit-s/kvit-ui"
)

// SourceWithoutWords are files and folders of the app's source, from its
// module's root, whose string literals never reach a screen, such as the
// scripted states of a screenshot tool or a report written to a file. The
// word table's "Set at" never points into them. An app fills it in a test
// package's init, as it fills Verbs.
var SourceWithoutWords []string

// sourceLiteral is one string literal in a program's source, or one string
// built with + from literals and other values, and where it is.
type sourceLiteral struct {
	where  string // file:line, from the module's root
	folder string // the folder of the file, as where names it
	parts  []string
	// fixedStart and fixedEnd say whether the string starts and ends with
	// fixed text rather than a format verb or a value added with +, so a
	// word from it must too.
	fixedStart, fixedEnd bool
	fixed                int  // the length of its fixed text
	capital              bool // its first letter is a capital, or it starts with no letter
}

// sourceIndex is the string literals of a module, of kvit-ui's own
// components and of the other packages whose components a window shows,
// read once per test run.
type sourceIndex struct {
	mu       sync.Mutex
	exact    map[string][]sourceLiteral // a literal's value, with single spaces
	folded   map[string][]sourceLiteral // the same, lower case
	patterns []sourceLiteral            // the literals with a format verb, and the strings built with +
	read     map[string]bool            // the folders read
	fset     *token.FileSet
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
	ix := &sourceIndex{exact: map[string][]sourceLiteral{}, folded: map[string][]sourceLiteral{}, read: map[string]bool{},
		fset: token.NewFileSet()}
	if root != "" {
		ix.readDir(root, true)
	}
	if lib := kvituiDir(); lib != "" && lib != root {
		ix.readDir(lib, false)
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

// readPackages adds the literals of the folders of packages a window's
// components come from, where they have not been read: those of another
// module, such as an editor the app takes from another Kvit module.
func (ix *sourceIndex) readPackages(dirs []string) {
	for _, dir := range dirs {
		ix.mu.Lock()
		done := ix.read[dir]
		ix.mu.Unlock()
		if !done {
			ix.readDir(dir, false)
		}
	}
}

// readDir adds the string literals of the Go files in dir, other than tests,
// to the index, each placed by sourcePlace. deep reads the folders under dir
// as well.
func (ix *sourceIndex) readDir(dir string, deep bool) {
	var found []sourceLiteral
	type whole struct{ value, where, folder string }
	var exact []whole // the literals, and the strings of literals only, said whole
	_ = filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if file != dir && (!deep || name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".") || name == "build") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return nil
		}
		ix.mu.Lock()
		f, err := parser.ParseFile(ix.fset, file, nil, parser.SkipObjectResolution)
		ix.mu.Unlock()
		if err != nil {
			return nil
		}
		place := sourcePlace(file)
		folder := path.Dir(place)
		at := func(p token.Pos) string {
			ix.mu.Lock()
			defer ix.mu.Unlock()
			return fmt.Sprintf("%s:%d", place, ix.fset.Position(p).Line)
		}
		inChain := map[ast.Expr]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.BinaryExpr:
				if x.Op != token.ADD || inChain[x] {
					return true
				}
				operands := addChain(x, inChain)
				var pieces []string
				var fixed []bool
				anyLiteral, allLiteral := false, true
				for _, o := range operands {
					if lit, ok := o.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if v, err := strconv.Unquote(lit.Value); err == nil {
							pieces, fixed = append(pieces, v), append(fixed, true)
							anyLiteral = true
							continue
						}
					}
					pieces, fixed = append(pieces, ""), append(fixed, false)
					allLiteral = false
				}
				switch {
				case !anyLiteral:
				case allLiteral:
					if v := strings.Join(pieces, ""); hasLetterOrDigit(v) {
						exact = append(exact, whole{v, at(x.Pos()), folder})
					}
				default:
					if lit, ok := chainLiteral(pieces, fixed, at(x.Pos()), folder); ok {
						found = append(found, lit)
					}
				}
			case *ast.BasicLit:
				if x.Kind != token.STRING {
					return true
				}
				value, err := strconv.Unquote(x.Value)
				if err != nil || !hasLetterOrDigit(value) {
					return true
				}
				where := at(x.Pos())
				exact = append(exact, whole{value, where, folder})
				// A label written with the "&" that chooses its access key
				// is drawn without it.
				if strings.Contains(value, "&") {
					if bare, _, _ := kvitui.AccessText(value); bare != value {
						exact = append(exact, whole{bare, where, folder})
					}
				}
				if formatVerb.MatchString(value) {
					if lit, ok := chainLiteral([]string{value}, []bool{true}, where, folder); ok {
						found = append(found, lit)
					}
				}
			}
			return true
		})
		return nil
	})
	ix.mu.Lock()
	defer ix.mu.Unlock()
	ix.read[dir] = true
	for _, e := range exact {
		key := squash(e.value)
		lit := sourceLiteral{where: e.where, folder: e.folder, capital: startsCapital(key)}
		ix.exact[key] = append(ix.exact[key], lit)
		ix.folded[strings.ToLower(key)] = append(ix.folded[strings.ToLower(key)], lit)
	}
	ix.patterns = append(ix.patterns, found...)
}

// addChain is the operands of a chain of +, in order, and marks the chain's
// inner + as read.
func addChain(e ast.Expr, inChain map[ast.Expr]bool) []ast.Expr {
	switch x := e.(type) {
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			inChain[x] = true
			return append(addChain(x.X, inChain), addChain(x.Y, inChain)...)
		}
	case *ast.ParenExpr:
		return addChain(x.X, inChain)
	}
	return []ast.Expr{e}
}

// chainLiteral is a string made of pieces, each fixed text or a value that
// varies, as a pattern: its fixed parts, with each format verb in a fixed
// piece a value too. It is false when its fixed text is too short to place a
// word by.
func chainLiteral(pieces []string, fixed []bool, where, folder string) (sourceLiteral, bool) {
	var parts []string
	startFixed, endFixed := false, false
	for i, p := range pieces {
		if !fixed[i] {
			continue
		}
		verbs := formatVerb.FindAllStringIndex(p, -1)
		if i == 0 && (len(verbs) == 0 || verbs[0][0] > 0) && strings.TrimSpace(p) != "" {
			startFixed = true
		}
		if i == len(pieces)-1 && (len(verbs) == 0 || verbs[len(verbs)-1][1] < len(p)) && strings.TrimSpace(p) != "" {
			endFixed = true
		}
		for _, q := range formatVerb.Split(p, -1) {
			if q = squash(q); q != "" {
				parts = append(parts, q)
			}
		}
	}
	n := len(strings.Join(parts, ""))
	if n < minPatternText || len(parts) == 0 {
		return sourceLiteral{}, false
	}
	return sourceLiteral{where: where, folder: folder, parts: parts, fixed: n, fixedStart: startFixed, fixedEnd: endFixed,
		capital: !startFixed || startsCapital(parts[0])}, true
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

// minSetAtText is how many characters a word must have before it is looked
// for in the source: a key's digit, a monogram or a two-letter word is found
// in a literal only by chance.
const minSetAtText = 3

// placeNear is what a word's place in the source is ranked by: the folders
// of the app's components it sits in, nearest first, then that of its
// handler, then kvit-ui's; and the folders of every component the window
// shows, which come after those.
type placeNear struct {
	folders  []string
	onScreen map[string]bool
}

// setAt says where in the source a word's text is written: the literal that
// holds it whole, or a format string or a string built with + whose fixed
// parts it has in order, compared case and all, with a capital in the word
// allowed where the macOS form writes a label in title case. A word a
// kvit-ui component completes, with "…" or its shortcut, is looked for
// without them. The places nearest the word's component come first.
func (ix *sourceIndex) setAt(words string, near placeNear) string {
	key := squash(words)
	if utf8.RuneCountInString(key) < minSetAtText || !hasLetter(key) {
		return ""
	}
	rank := func(l sourceLiteral) int {
		if i := slices.Index(near.folders, l.folder); i >= 0 {
			return i
		}
		if near.onScreen[l.folder] {
			return len(near.folders)
		}
		return len(near.folders) + 1
	}
	ix.mu.Lock()
	defer ix.mu.Unlock()
	find := func(k string) ([]sourceLiteral, bool) {
		found, formatted := ix.lookup(k)
		found = slices.DeleteFunc(slices.Clone(found), func(l sourceLiteral) bool { return withoutWords(l.where) })
		slices.SortStableFunc(found, func(a, b sourceLiteral) int {
			return cmp.Or(cmp.Compare(rank(a), rank(b)), strings.Compare(a.where, b.where))
		})
		return found, formatted
	}
	found, formatted := find(key)
	// The label without what kvit-ui adds is taken when it is found nearer
	// the word than the label as it is shown, which a format string far away
	// may make by chance.
	if bare := withoutAdded(key); bare != key && utf8.RuneCountInString(bare) >= minSetAtText {
		if b, bf := find(bare); len(b) > 0 && (len(found) == 0 || rank(b[0]) < rank(found[0])) {
			found, formatted = b, bf
		}
	}
	if len(found) == 0 {
		return ""
	}
	places := make([]string, 0, len(found))
	for _, l := range found {
		if !slices.Contains(places, l.where) {
			places = append(places, l.where)
		}
	}
	s := listPlaces(places)
	if formatted {
		s += " (formatted)"
	}
	return s
}

// lookup is the literals that hold a word whole, or failing that the
// patterns that make it, compared case and all, and failing that with a
// word's capitals allowed where the literal has a capital first letter.
func (ix *sourceIndex) lookup(key string) (found []sourceLiteral, formatted bool) {
	if found = ix.exact[key]; len(found) > 0 {
		return found, false
	}
	for _, l := range ix.folded[strings.ToLower(key)] {
		if l.capital {
			found = append(found, l)
		}
	}
	if len(found) > 0 {
		return found, false
	}
	for _, fold := range []bool{false, true} {
		k := key
		if fold {
			k = strings.ToLower(key)
		}
		for _, p := range ix.patterns {
			parts := p.parts
			if fold {
				if !p.capital {
					continue
				}
				parts = make([]string, len(p.parts))
				for i, q := range p.parts {
					parts[i] = strings.ToLower(q)
				}
			}
			if p.fixed*minPatternShare < len(k) || p.fixedStart && !strings.HasPrefix(k, parts[0]) ||
				p.fixedEnd && !strings.HasSuffix(k, parts[len(parts)-1]) {
				continue
			}
			if inOrder(k, parts) {
				found = append(found, p)
			}
		}
		if len(found) > 0 {
			return found, true
		}
	}
	return nil, false
}

// addedShortcut is a shortcut a kvit-ui component adds after a label in
// brackets, as "(Ctrl+Shift+P)" or "(⌘P)".
var addedShortcut = regexp.MustCompile(`\s*\((?:Ctrl|Alt|Shift|Win|Cmd|Option|F[0-9]+|[⌘⌥⇧⌃])[^()]*\)$`)

// withoutAdded is a word without what a kvit-ui component adds to a label
// written in the source: the shortcut after it and the "…" of a button that
// asks for more.
func withoutAdded(s string) string {
	s = addedShortcut.ReplaceAllString(s, "")
	s = strings.TrimSuffix(strings.TrimSuffix(s, "…"), "...")
	return strings.TrimSpace(s)
}

// withoutWords reports whether a place is in a file or folder the app says
// holds no words of its screens.
func withoutWords(where string) bool {
	file, _, _ := strings.Cut(where, ":")
	for _, p := range SourceWithoutWords {
		p = strings.TrimSuffix(filepath.ToSlash(p), "/")
		if file == p || strings.HasPrefix(file, p+"/") {
			return true
		}
	}
	return false
}

// listPlaces lists the first places and how many more there are.
func listPlaces(places []string) string {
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

// squash is a string with single spaces and none at its ends, its case kept.
func squash(s string) string { return strings.Join(strings.Fields(s), " ") }

// hasLetter reports whether a string has a letter.
func hasLetter(s string) bool { return strings.IndexFunc(s, unicode.IsLetter) >= 0 }

// startsCapital reports whether a string's first letter is a capital, or it
// has none.
func startsCapital(s string) bool {
	i := strings.IndexFunc(s, unicode.IsLetter)
	if i < 0 {
		return true
	}
	r, _ := utf8.DecodeRuneInString(s[i:])
	return unicode.IsUpper(r)
}

// The module a source file is in, read from the go.mod above it, by folder.
var (
	moduleOfDir   = map[string]moduleAt{}
	moduleOfDirMu sync.Mutex
)

// moduleAt is a module's root folder and the last element of its path, such
// as "kvit-ui".
type moduleAt struct{ root, name string }

// sourcePlace names a source file by its path from the test's module root
// where it is in that module, and otherwise by its module's name and its
// path from that module's root, as kvit-ui/button.go: the same on every
// machine, wherever Go keeps the module.
func sourcePlace(file string) string {
	if root := moduleRoot(); root != "" {
		if rel, err := filepath.Rel(root, file); err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.ToSlash(rel)
		}
	}
	if m := moduleOf(filepath.Dir(file)); m.root != "" {
		if rel, err := filepath.Rel(m.root, file); err == nil {
			return m.name + "/" + filepath.ToSlash(rel)
		}
	}
	return filepath.ToSlash(file)
}

// moduleOf is the module whose go.mod is in dir or the nearest folder above
// it.
func moduleOf(dir string) moduleAt {
	moduleOfDirMu.Lock()
	defer moduleOfDirMu.Unlock()
	if m, ok := moduleOfDir[dir]; ok {
		return m
	}
	var m moduleAt
	for d := dir; ; {
		if f, err := os.Open(filepath.Join(d, "go.mod")); err == nil {
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				if p, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "module "); ok {
					p = strings.Trim(strings.TrimSpace(p), `"`)
					m = moduleAt{root: d, name: path.Base(p)}
					break
				}
			}
			f.Close()
			break
		}
		up := filepath.Dir(d)
		if up == d {
			break
		}
		d = up
	}
	moduleOfDir[dir] = m
	return m
}
