package uitest

import (
	"bufio"
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"math"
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

	"github.com/kvit-s/kvit-ui/kvitui"
)

// SourceWithoutWords are files and folders of the app's source, from its
// module's root, whose string literals never reach a screen, such as the
// scripted states of a screenshot tool or a report written to a file. The
// word table's "Set at" never points into them. An app fills it in a test
// package's init, as it fills Verbs.
var SourceWithoutWords []string

// SourceBuildingWords are folders of the app's source, from its module's
// root, that build the words its components show without being the folder
// of a component or of a handler, such as a view model's. The word table's
// "Set at" ranks their places after those in the folders of the word's own
// components and handlers, and before kvit-ui's and the rest. An app fills
// it in a test package's init, as it fills SourceWithoutWords.
var SourceBuildingWords []string

// sourceLiteral is one string literal in a program's source, or one string
// built from literals and other values, and where it is.
type sourceLiteral struct {
	where  string // file:line, from the module's root
	file   string // the file, as where names it
	folder string // the folder of the file
	parts  []string
	// fixedStart and fixedEnd say whether the string starts and ends with
	// fixed text rather than a format verb or a value added with +, so a
	// word from it must too.
	fixedStart, fixedEnd bool
	fixed                int  // the length of its fixed text
	capital              bool // its first letter is a capital, or it starts with no letter
	// numeric says every value in the pattern is a number written out, as
	// strconv.Itoa(n) + " failed" is, so a word from it has numbers there.
	numeric bool
}

// sourceIndex is the string literals of a module, of kvit-ui's own
// components and of the other packages whose components a window shows,
// read once per test run.
type sourceIndex struct {
	mu     sync.Mutex
	exact  map[string][]sourceLiteral // a literal's value, with single spaces
	folded map[string][]sourceLiteral // the same, lower case
	// access are the labels written with the "&" that chooses an access
	// key, by the label without it, where a word too short to look up
	// otherwise is looked up, as a menu's "&Go" is.
	access   map[string][]sourceLiteral
	patterns []sourceLiteral // the literals with a format verb, and the strings built with + and +=
	// types is the file each type is declared in, by its folder and name,
	// as "ui/shell.railTile".
	types map[string]string
	// funcs are where each function and method is declared, by its name
	// and its receiver's type, as "Window.toggleSidebar", which a method
	// value's handler, whose wrapper Go writes without a file, is found by.
	funcs map[string][]funcAt
	read  map[string]bool // the folders read
	fset  *token.FileSet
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
	ix := &sourceIndex{exact: map[string][]sourceLiteral{}, folded: map[string][]sourceLiteral{},
		access: map[string][]sourceLiteral{}, types: map[string]string{}, funcs: map[string][]funcAt{}, read: map[string]bool{},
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

// typeFile is the file a type is declared in, as sourcePlace names it, by
// the type's folder and name; "" when it is not known.
func (ix *sourceIndex) typeFile(folder, name string) string {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	return ix.types[folder+"."+name]
}

// readDir adds the string literals of the Go files in dir, other than tests,
// to the index, each placed by sourcePlace, with the strings the files build
// from literals and values and the types they declare. A literal that is only
// compared, a key, an import path or a field's tag is left out. deep reads
// the folders under dir as well, except those the go.mod in dir ignores.
func (ix *sourceIndex) readDir(dir string, deep bool) {
	var found []sourceLiteral
	type whole struct {
		value, where, file, folder string
		access                     bool // the value is a label with its access key's "&" taken out
	}
	var exact []whole // the literals, and the strings of literals only, said whole
	types := map[string]string{}
	funcs := map[string][]funcAt{}
	ignored := ignoredFolders(dir)
	_ = filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if file != dir && (!deep || name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".") || name == "build" || ignored(file)) {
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
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok != token.TYPE {
					continue
				}
				for _, spec := range d.Specs {
					if ts, ok := spec.(*ast.TypeSpec); ok {
						types[folder+"."+ts.Name.Name] = place
					}
				}
			case *ast.FuncDecl:
				name := d.Name.Name
				if d.Recv != nil && len(d.Recv.List) > 0 {
					name = receiverName(d.Recv.List[0].Type) + "." + name
				}
				ix.mu.Lock()
				line := ix.fset.Position(d.Pos()).Line
				ix.mu.Unlock()
				funcs[name] = append(funcs[name], funcAt{folder: folder, file: place, line: line})
			}
		}
		notShown := literalsNotShown(f)
		ast.Inspect(f, func(n ast.Node) bool {
			x, ok := n.(*ast.BasicLit)
			if !ok || x.Kind != token.STRING || notShown[x] {
				return true
			}
			value, err := strconv.Unquote(x.Value)
			if err != nil || !hasLetterOrDigit(value) {
				return true
			}
			where := at(x.Pos())
			exact = append(exact, whole{value: value, where: where, file: place, folder: folder})
			// A label written with the "&" that chooses its access key is
			// drawn without it.
			if strings.Contains(value, "&") {
				if bare, _, _ := kvitui.AccessText(value); bare != value {
					exact = append(exact, whole{value: bare, where: where, file: place, folder: folder, access: true})
				}
			}
			if formatVerb.MatchString(value) {
				if lit, ok := chainLiteral(built{{text: value, fixed: true}}, where, place, folder); ok {
					found = append(found, lit)
				}
			}
			return true
		})
		for _, b := range builtStrings(f) {
			where := at(b.pos)
			for _, alt := range b.alts {
				if v, ok := alt.literal(); ok {
					if hasLetterOrDigit(v) {
						exact = append(exact, whole{value: v, where: where, file: place, folder: folder})
					}
				} else if lit, ok := chainLiteral(alt, where, place, folder); ok {
					found = append(found, lit)
				}
			}
		}
		return nil
	})
	ix.mu.Lock()
	defer ix.mu.Unlock()
	ix.read[dir] = true
	for _, e := range exact {
		key := squash(e.value)
		lit := sourceLiteral{where: e.where, file: e.file, folder: e.folder, fixed: len(key), capital: startsCapital(key)}
		ix.exact[key] = append(ix.exact[key], lit)
		ix.folded[strings.ToLower(key)] = append(ix.folded[strings.ToLower(key)], lit)
		if e.access {
			ix.access[key] = append(ix.access[key], lit)
		}
	}
	ix.patterns = append(ix.patterns, found...)
	maps.Copy(ix.types, types)
	for name, at := range funcs {
		ix.funcs[name] = append(ix.funcs[name], at...)
	}
}

// funcAt is where a function is declared.
type funcAt struct {
	folder, file string
	line         int
}

// receiverName is the name of a method's receiver's type, without its
// pointer and type parameters.
func receiverName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.StarExpr:
		return receiverName(x.X)
	case *ast.IndexExpr:
		return receiverName(x.X)
	case *ast.IndexListExpr:
		return receiverName(x.X)
	case *ast.Ident:
		return x.Name
	}
	return ""
}

// funcNamed is where a function is declared, found by the name Go gives it
// at run time, such as "example.com/ledger/ui/window.(*Window).toggleSidebar":
// the folder whose path ends the package's, the receiver's type and the
// name. It is false when the index does not have it.
func (ix *sourceIndex) funcNamed(runtimeName string) (funcAt, bool) {
	slash := strings.LastIndex(runtimeName, "/")
	dot := strings.Index(runtimeName[slash+1:], ".")
	if dot < 0 {
		return funcAt{}, false
	}
	pkg, rest := runtimeName[:slash+1+dot], runtimeName[slash+1+dot+1:]
	rest = strings.TrimSuffix(rest, "-fm")
	if recv, name, ok := strings.Cut(rest, ")."); ok {
		rest = strings.Trim(recv, "(*") + "." + name
	}
	ix.mu.Lock()
	defer ix.mu.Unlock()
	for _, at := range ix.funcs[rest] {
		if pkg == at.folder || strings.HasSuffix(pkg, "/"+at.folder) {
			return at, true
		}
	}
	return funcAt{}, false
}

// literalsNotShown are a file's string literals that are never words of a
// screen: an import path, a field's tag, a key of a map or an index, a value
// in a switch's case and either side of a comparison, as "main" is in
// branch == "main".
func literalsNotShown(f *ast.File) map[*ast.BasicLit]bool {
	out := map[*ast.BasicLit]bool{}
	mark := func(e ast.Expr) {
		if lit, ok := ast.Unparen(e).(*ast.BasicLit); ok {
			out[lit] = true
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ImportSpec:
			mark(x.Path)
		case *ast.Field:
			if x.Tag != nil {
				mark(x.Tag)
			}
		case *ast.BinaryExpr:
			switch x.Op {
			case token.EQL, token.NEQ, token.LSS, token.GTR, token.LEQ, token.GEQ:
				mark(x.X)
				mark(x.Y)
			}
		case *ast.CaseClause:
			for _, e := range x.List {
				mark(e)
			}
		case *ast.IndexExpr:
			mark(x.Index)
		case *ast.KeyValueExpr:
			mark(x.Key)
		}
		return true
	})
	return out
}

// piece is a part of a string the source builds: fixed text, or a value
// that varies, whose text is "".
type piece struct {
	text  string
	fixed bool
	// number says a value is a number written out, as strconv.Itoa's is.
	number bool
}

// built is one way the source may build a string: its pieces in order.
type built []piece

// literal is the string when every piece of it is fixed text.
func (b built) literal() (string, bool) {
	var s strings.Builder
	for _, p := range b {
		if !p.fixed {
			return "", false
		}
		s.WriteString(p.text)
	}
	return s.String(), true
}

// key tells two ways of building apart.
func (b built) key() string {
	var s strings.Builder
	for _, p := range b {
		switch {
		case p.fixed:
			s.WriteString("\x01" + p.text)
		case p.number:
			s.WriteString("\x03")
		default:
			s.WriteString("\x02")
		}
	}
	return s.String()
}

// builtAt is a string the source builds with + or +=, the ways it may be
// built, and where.
type builtAt struct {
	pos  token.Pos
	alts []built
}

// maxBuilt is how many ways of building one string are kept, so a value
// set in many places does not multiply them past use.
const maxBuilt = 12

// builtStrings are the strings a file builds with + and with +=, each with
// the ways it may be built. A variable set from literals in the same
// function, as a noun chosen in a switch, is read as each of them, and one
// that grows with += after it is set is read as one string with what it was
// set to. A field set in one function and read in another of the same file,
// as a line kept on a struct and drawn later, is read the same way.
func builtStrings(f *ast.File) []builtAt {
	r := &stringBuilder{fields: map[string][]built{}}
	for _, record := range []bool{false, true} {
		r.record = record
		for _, decl := range f.Decls {
			r.vars, r.done = map[string][]built{}, map[ast.Expr]bool{}
			ast.Inspect(decl, r.visit)
		}
	}
	return r.out
}

// stringBuilder reads the strings a file builds.
type stringBuilder struct {
	fields map[string][]built // what the file sets each field to, by its name
	vars   map[string][]built // what the declaration being read sets each variable to
	done   map[ast.Expr]bool  // the + inside a chain already read
	record bool               // the reading that keeps what it finds, after the one that learns the fields
	out    []builtAt
}

func (r *stringBuilder) visit(n ast.Node) bool {
	switch x := n.(type) {
	case *ast.AssignStmt:
		r.assign(x)
	case *ast.ValueSpec:
		for i, name := range x.Names {
			if i < len(x.Values) {
				r.set(name, r.chain(x.Values[i]))
			}
		}
	case *ast.BinaryExpr:
		if x.Op == token.ADD && !r.done[x] {
			r.chain(x)
		}
	}
	return true
}

// assign reads what an assignment sets, all of it read before any is set,
// as Go does.
func (r *stringBuilder) assign(x *ast.AssignStmt) {
	switch x.Tok {
	case token.ASSIGN, token.DEFINE:
		if len(x.Lhs) != len(x.Rhs) {
			return
		}
		values := make([][]built, len(x.Rhs))
		for i, e := range x.Rhs {
			values[i] = r.chain(e)
		}
		for i, l := range x.Lhs {
			if x.Tok == token.DEFINE {
				// A new variable holds only what it is set to here.
				delete(r.vars, nameOf(l))
			}
			r.set(l, values[i])
		}
	case token.ADD_ASSIGN:
		if len(x.Lhs) != 1 || len(x.Rhs) != 1 || nameOf(x.Lhs[0]) == "" {
			return
		}
		grown := joinBuilt(r.eval(x.Lhs[0]), r.chain(x.Rhs[0]))
		r.keep(x.Pos(), grown)
		r.set(x.Lhs[0], grown)
	}
}

// set adds what a variable or field may now hold to what it held: without
// following the branches of a function, every value it is set to is one it
// may have.
func (r *stringBuilder) set(e ast.Expr, values []built) {
	name := nameOf(e)
	if name == "" {
		return
	}
	r.vars[name] = unionBuilt(r.vars[name], values)
	if s, ok := e.(*ast.SelectorExpr); ok {
		r.fields["."+s.Sel.Name] = unionBuilt(r.fields["."+s.Sel.Name], values)
	}
}

// chain is the ways an expression may build a string, keeping a chain of +
// once, where it starts.
func (r *stringBuilder) chain(e ast.Expr) []built {
	values := r.eval(e)
	if b, ok := ast.Unparen(e).(*ast.BinaryExpr); ok && b.Op == token.ADD && !r.done[b] {
		r.markChain(b)
		r.keep(b.Pos(), values)
	}
	return values
}

// markChain marks the + of a chain as read.
func (r *stringBuilder) markChain(e ast.Expr) {
	if b, ok := ast.Unparen(e).(*ast.BinaryExpr); ok && b.Op == token.ADD {
		r.done[b] = true
		r.markChain(b.X)
		r.markChain(b.Y)
	}
}

// keep records the ways a string may be built that have fixed text.
func (r *stringBuilder) keep(pos token.Pos, values []built) {
	if !r.record {
		return
	}
	var kept []built
	for _, b := range values {
		if slices.ContainsFunc(b, func(p piece) bool { return p.fixed && p.text != "" }) {
			kept = append(kept, b)
		}
	}
	if len(kept) > 0 {
		r.out = append(r.out, builtAt{pos: pos, alts: kept})
	}
}

// eval is the ways an expression may build a string: a literal is fixed
// text, a variable or field is what the source sets it to, and anything
// else is a value.
func (r *stringBuilder) eval(e ast.Expr) []built {
	value := []built{{{}}}
	switch x := ast.Unparen(e).(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			if v, err := strconv.Unquote(x.Value); err == nil {
				return []built{{{text: v, fixed: true}}}
			}
		}
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			return joinBuilt(r.eval(x.X), r.eval(x.Y))
		}
	case *ast.CallExpr:
		if numberCall(x) {
			return []built{{{number: true}}}
		}
	case *ast.Ident, *ast.SelectorExpr:
		if v, ok := r.vars[nameOf(x)]; ok {
			return v
		}
		if s, ok := x.(*ast.SelectorExpr); ok {
			if v, ok := r.fields["."+s.Sel.Name]; ok {
				return unionBuilt(v, value)
			}
		}
	}
	return value
}

// numberCall reports whether a call writes a number out, as strconv.Itoa
// does.
func numberCall(c *ast.CallExpr) bool {
	s, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := s.X.(*ast.Ident)
	if !ok || pkg.Name != "strconv" {
		return false
	}
	switch s.Sel.Name {
	case "Itoa", "FormatInt", "FormatUint", "FormatFloat":
		return true
	}
	return false
}

// nameOf names a variable or a field, as x or a.b.c, "" for anything else.
func nameOf(e ast.Expr) string {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		if x.Name == "_" {
			return ""
		}
		return x.Name
	case *ast.SelectorExpr:
		if in := nameOf(x.X); in != "" {
			return in + "." + x.Sel.Name
		}
	}
	return ""
}

// joinBuilt is each way of building a followed by each way of building b,
// fixed text next to fixed text joined, and values next to values.
func joinBuilt(a, b []built) []built {
	var out []built
	for _, x := range a {
		for _, y := range b {
			var j built
			for _, p := range append(slices.Clone(x), y...) {
				if n := len(j); n > 0 && j[n-1].fixed == p.fixed {
					j[n-1].text += p.text
					j[n-1].number = j[n-1].number && p.number
					continue
				}
				j = append(j, p)
			}
			out = unionBuilt(out, []built{j})
		}
	}
	return out
}

// unionBuilt is the ways of building in a and in b, each once, up to
// maxBuilt.
func unionBuilt(a, b []built) []built {
	out := slices.Clone(a)
	for _, x := range b {
		if len(out) >= maxBuilt {
			break
		}
		if !slices.ContainsFunc(out, func(y built) bool { return y.key() == x.key() }) {
			out = append(out, x)
		}
	}
	return out
}

// chainLiteral is a way of building a string as a pattern: its fixed parts,
// with each format verb in a fixed piece a value too. It is false when its
// fixed text is too short to place a word by.
func chainLiteral(b built, where, file, folder string) (sourceLiteral, bool) {
	var parts []string
	startFixed, endFixed := false, false
	for i, p := range b {
		if !p.fixed {
			continue
		}
		verbs := formatVerb.FindAllStringIndex(p.text, -1)
		if i == 0 && (len(verbs) == 0 || verbs[0][0] > 0) && strings.TrimSpace(p.text) != "" {
			startFixed = true
		}
		if i == len(b)-1 && (len(verbs) == 0 || verbs[len(verbs)-1][1] < len(p.text)) && strings.TrimSpace(p.text) != "" {
			endFixed = true
		}
		segments := formatVerb.Split(p.text, -1)
		for j, q := range segments {
			// A space between fixed text and a value is kept, so "Commit " +
			// n makes "Commit 3 files" and not "Committing".
			before := j > 0 || i > 0
			after := j < len(segments)-1 || i < len(b)-1
			if q = edgeSpaced(q, before, after); strings.TrimSpace(q) != "" {
				parts = append(parts, q)
			}
		}
	}
	n := len(strings.TrimSpace(strings.Join(parts, "")))
	if n < minPatternText || len(parts) == 0 {
		return sourceLiteral{}, false
	}
	numeric := true
	for _, p := range b {
		if !p.fixed && !p.number {
			numeric = false
		}
		if p.fixed {
			for _, v := range formatVerb.FindAllString(p.text, -1) {
				if !strings.ContainsAny(v[len(v)-1:], "dxXobfgeE") {
					numeric = false
				}
			}
		}
	}
	return sourceLiteral{where: where, file: file, folder: folder, parts: parts, fixed: n, fixedStart: startFixed,
		fixedEnd: endFixed, capital: !startFixed || startsCapital(parts[0]), numeric: numeric}, true
}

// edgeSpaced is fixed text with single spaces, keeping one space at an
// edge that had one where a value is next to it.
func edgeSpaced(q string, before, after bool) string {
	out := squash(q)
	if out == "" {
		return ""
	}
	if before && strings.TrimLeftFunc(q, unicode.IsSpace) != q {
		out = " " + out
	}
	if after && strings.TrimRightFunc(q, unicode.IsSpace) != q {
		out += " "
	}
	return out
}

// minPatternText is how many characters of fixed text a format string must
// have before a word is said to come from it, so "%d" alone matches
// nothing.
const minPatternText = 4

// minPatternShare says how much of a word a format string's fixed text must
// make up: at least one part in minPatternShare, so a short fixed text
// matches only short words, unless each value in the word is words the
// screen shows elsewhere or a literal of the pattern's own folder.
const minPatternShare = 3

// maxPlaces is how many places a word set in several is listed at.
const maxPlaces = 2

// minSetAtText is how many characters a word must have before it is looked
// for in the source: a key's digit, a monogram or a two-letter word is found
// in a literal only by chance. A shorter word is looked for only among the
// labels written with an access key, as a menu's "&Go" is.
const minSetAtText = 3

// placeNear is what a word's place in the source is ranked by.
type placeNear struct {
	// own is the file that declares the component the word belongs to,
	// where a component writes its own words.
	own string
	// folders are the folders of the app's components the word sits in,
	// nearest first, then those of their handlers.
	folders []string
	// files are the files that declare those components and hold their
	// handlers, nearest first, which rank before the rest of those folders.
	files []string
	// closest are the folders of the nearest of the app's components the
	// word sits in and of its own handler, where a place is not a guess.
	closest []string
	// kin are the files where the other words of the word's node, of the
	// node above it and of the nodes inside it are first placed: a
	// heading's action is set beside its title, often by the same call.
	kin map[string]bool
	// lib is kvit-ui's folder.
	lib string
	// onScreen are the folders of every component the window shows.
	onScreen map[string]bool
	// shown are the words the screen shows, plain, with how many words
	// show each, any of which may be a value in a pattern's word, as a
	// track's title is in "… failed".
	shown map[string]int
}

// The tiers a word's places are ranked in, best first.
const (
	tierOwn      = iota // the file of the word's own component
	tierKin             // the files the other words of its node and the nodes around it are set in
	tierFiles           // the files of its components' types and handlers
	tierBuilding        // the folders the app says build words
	tierNear            // the other files of the folders of its components and handlers
	tierLib             // kvit-ui's
	tierOnScreen        // the folders of the window's other components
	tierElse
)

// rank is a place's tier and its order within it.
func (near placeNear) rank(l sourceLiteral) (tier, order int) {
	switch {
	case near.own != "" && l.file == near.own:
		return tierOwn, 0
	case near.kin[l.file]:
		return tierKin, 0
	case slices.Contains(near.files, l.file):
		return tierFiles, slices.Index(near.files, l.file)
	case buildingWords(l.folder) >= 0:
		return tierBuilding, buildingWords(l.folder)
	case slices.Contains(near.folders, l.folder):
		return tierNear, slices.Index(near.folders, l.folder)
	case l.folder == near.lib:
		return tierLib, 0
	case near.onScreen[l.folder]:
		return tierOnScreen, 0
	}
	return tierElse, 0
}

// guess reports whether a place is far enough from a word to share only its
// spelling: outside the files and the nearest folders of the word's
// components and handlers, the folders that build words, and kvit-ui. A
// word with no component around it, as the window's title, is not judged.
func (near placeNear) guess(l sourceLiteral) bool {
	if len(near.files) == 0 && len(near.folders) == 0 {
		return false // nothing to judge by, as for the window's title
	}
	switch tier, _ := near.rank(l); tier {
	case tierOwn, tierKin, tierFiles, tierBuilding, tierLib:
		return false
	case tierNear:
		return !slices.Contains(near.closest, l.folder)
	}
	return true
}

// shownBesides are the words the screen shows other than in the word
// itself.
func (near placeNear) shownBesides(word string) map[string]bool {
	self := shownOnScreen([]Word{{Text: word}})
	out := map[string]bool{}
	for v, n := range near.shown {
		if n > self[v] {
			out[v] = true
		}
	}
	return out
}

// buildingWords is the index in SourceBuildingWords of the folder a folder
// is in, -1 for none.
func buildingWords(folder string) int {
	for i, p := range SourceBuildingWords {
		p = strings.TrimSuffix(filepath.ToSlash(p), "/")
		if folder == p || strings.HasPrefix(folder, p+"/") {
			return i
		}
	}
	return -1
}

// setAt says where in the source a word's text is written (placesOf),
// for a word alone.
func (ix *sourceIndex) setAt(words string, near placeNear) string {
	return ix.placesOf(words, near).String()
}

// wordPlaces are the places in the source that may hold a word, best first.
type wordPlaces struct {
	found     []sourceLiteral
	formatted bool // they are format strings or strings built with + or +=
	near      placeNear
}

// placesOf is where in the source a word's text is written: the literals
// that hold it whole, or the format strings and strings built with + or +=
// whose fixed parts it has in order, compared case and all, with a capital
// in the word allowed where the macOS form writes a label in title case. A
// word a kvit-ui component completes, with "…" or its shortcut, is looked
// for without them. The places nearest the word's component come first.
func (ix *sourceIndex) placesOf(words string, near placeNear) wordPlaces {
	key := squash(words)
	if !hasLetter(key) {
		return wordPlaces{near: near}
	}
	short := utf8.RuneCountInString(key) < minSetAtText
	ix.mu.Lock()
	defer ix.mu.Unlock()
	find := func(k string) wordPlaces {
		var p wordPlaces
		if short {
			p.found = ix.access[k]
		} else {
			p.found, p.formatted = ix.lookup(k, near.shownBesides(k))
		}
		p.found = slices.DeleteFunc(slices.Clone(p.found), func(l sourceLiteral) bool { return withoutWords(l.where) })
		p.near = near
		p.sort(wordsAround{})
		return p
	}
	found := find(key)
	// The label without what kvit-ui adds is taken when it is found nearer
	// the word than the label as it is shown, which a format string far away
	// may make by chance.
	if bare := withoutAdded(key); bare != key && utf8.RuneCountInString(bare) >= minSetAtText {
		if b := find(bare); len(b.found) > 0 && (len(found.found) == 0 || b.compare(b.found[0], found.found[0], wordsAround{}) < 0) {
			found = b
		}
	}
	return found
}

// wordsAround are where the words related to a word are first placed.
type wordsAround struct {
	// count is how many of the words of its node, of the node above it, of
	// the nodes inside it and beside it, and of the words just before and
	// after it in the table, are first placed in each file.
	count map[string]int
	// lines are the lines, by file, where the words of its node, of the
	// node above it and of the nodes inside it are first placed, other than
	// its own words with what kvit-ui adds, as a tooltip "New track
	// (Ctrl+N)" is to a label "New track", which are set apart from it.
	lines map[string][]int
}

// distance is how many lines a place is from the nearest of the lines in
// its file, which ranks the places of one file: a heading's action, for
// one, is set beside its title.
func (around wordsAround) distance(l sourceLiteral) int {
	line, best := lineOf(l.where), math.MaxInt
	for _, other := range around.lines[l.file] {
		best = min(best, max(line-other, other-line))
	}
	return best
}

// compare ranks two places: by their tier and order (placeNear.rank), then
// by how many of the words related to the word are first placed in their
// file (around), then by how much of the word their fixed text makes, then
// by file, by how near they are to a related word's place in that file, and
// by line.
func (p wordPlaces) compare(a, b sourceLiteral, around wordsAround) int {
	ta, oa := p.near.rank(a)
	tb, ob := p.near.rank(b)
	return cmp.Or(cmp.Compare(ta, tb), cmp.Compare(oa, ob), cmp.Compare(around.count[b.file], around.count[a.file]),
		cmp.Compare(b.fixed, a.fixed), strings.Compare(a.file, b.file),
		cmp.Compare(around.distance(a), around.distance(b)), cmp.Compare(lineOf(a.where), lineOf(b.where)))
}

// sort puts the places in order (compare).
func (p wordPlaces) sort(around wordsAround) {
	slices.SortStableFunc(p.found, func(a, b sourceLiteral) int { return p.compare(a, b, around) })
}

// String lists the places: up to maxPlaces lines of the first file, the
// first line of the next file, and how many more there are, with
// "formatted" for a pattern's and "a guess" when the first is far from the
// word's components and handlers (placeNear.guess).
func (p wordPlaces) String() string {
	if len(p.found) == 0 {
		return ""
	}
	var places []string
	for _, l := range p.found {
		if !slices.Contains(places, l.where) {
			places = append(places, l.where)
		}
	}
	var notes []string
	if p.formatted {
		notes = append(notes, "formatted")
	}
	if p.near.guess(p.found[0]) {
		notes = append(notes, "a guess")
	}
	s := listPlaces(places)
	if len(notes) > 0 {
		s += " (" + strings.Join(notes, ", ") + ")"
	}
	return s
}

// fileOf is the file of a place, file:line.
func fileOf(where string) string {
	file, _, _ := strings.Cut(where, ":")
	return file
}

// placeAround is how many words on each side of a word, in the order a
// screen reader reads them, count towards the file a place of it is in.
const placeAround = 3

// related are, for each word, the other words of its node, of the node
// above it and of the nodes inside it (close), and of the nodes beside it,
// under the same node (beside), by their index.
type related struct{ close, beside [][]int }

// placeWords sets each word's SetAt: its places (placesOf), ranked first by
// the files where the close words of its node are first placed, unless
// that place is a guess, and among places as near as each other, by the
// files and lines where the words related to it (rel) and around it in the
// table are first placed.
func placeWords(words []Word, places []wordPlaces, rel related) {
	first := make([]sourceLiteral, len(places))
	trusted := make([]bool, len(places))
	for i, p := range places {
		if len(p.found) > 0 {
			first[i], trusted[i] = p.found[0], !p.near.guess(p.found[0])
		}
	}
	for i := range words {
		around := wordsAround{count: map[string]int{}, lines: map[string][]int{}}
		counted := map[int]bool{i: true}
		add := func(j int) {
			if counted[j] || first[j].file == "" {
				return
			}
			counted[j] = true
			around.count[first[j].file]++
		}
		kin := map[string]bool{}
		self := plain(withoutAdded(words[i].Text))
		for _, j := range rel.close[i] {
			add(j)
			if first[j].file == "" {
				continue
			}
			if trusted[j] {
				kin[first[j].file] = true
			}
			if plain(withoutAdded(words[j].Text)) != self {
				around.lines[first[j].file] = append(around.lines[first[j].file], lineOf(first[j].where))
			}
		}
		for _, j := range rel.beside[i] {
			add(j)
		}
		for j := max(0, i-placeAround); j <= min(len(words)-1, i+placeAround); j++ {
			add(j)
		}
		places[i].near.kin = kin
		places[i].sort(around)
		words[i].SetAt = places[i].String()
	}
}

// lookup is the literals that hold a word whole, or failing that the
// patterns that make it, compared case and all, and failing that with a
// word's capitals allowed where the literal has a capital first letter.
func (ix *sourceIndex) lookup(key string, shown map[string]bool) (found []sourceLiteral, formatted bool) {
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
			if p.fixedStart && !strings.HasPrefix(k, parts[0]) || p.fixedEnd && !strings.HasSuffix(k, parts[len(parts)-1]) ||
				!inOrder(k, parts) {
				continue
			}
			values := valuesOf(k, parts)
			if p.numeric && slices.ContainsFunc(values, func(v string) bool { return v != "" && !isNumber(v) }) {
				continue
			}
			if p.fixed*minPatternShare < len(k) && !ix.valuesKnown(values, p.folder, shown) {
				continue
			}
			found = append(found, p)
		}
		// Where the word's values are numbers and a pattern writes numbers
		// there, the patterns that write anything there are left out.
		if slices.ContainsFunc(found, func(l sourceLiteral) bool { return l.numeric }) {
			found = slices.DeleteFunc(found, func(l sourceLiteral) bool { return !l.numeric })
		}
		if len(found) > 0 {
			return found, true
		}
	}
	return nil, false
}

// lineOf is the line of a place, file:line.
func lineOf(where string) int {
	_, line, _ := strings.Cut(where, ":")
	n, _ := strconv.Atoi(line)
	return n
}

// valuesOf are the values a pattern's fixed parts leave in a word, before,
// between and after them, each with single spaces; "" where there is none.
func valuesOf(k string, parts []string) []string {
	at := 0
	var values []string
	for _, p := range parts {
		i := strings.Index(k[at:], p)
		if i < 0 {
			return nil
		}
		values = append(values, strings.Trim(squash(k[at:at+i]), " ,;:·"))
		at += i + len(p)
	}
	return append(values, strings.Trim(squash(k[at:]), " ,;:·"))
}

// number is a number written out, as "3", "1,024" or "0.5".
var number = regexp.MustCompile(`^[0-9][0-9.,]*$`)

// isNumber reports whether a value is a number written out.
func isNumber(v string) bool { return number.MatchString(v) }

// valuesKnown reports whether each value a pattern's fixed parts leave in a
// word is known: words the screen shows elsewhere, or one of the parts of
// such words between " · " or ", ", as a track's title is; a literal of the
// pattern's own folder, as a block's kind is; or under minSetAtText
// characters, as a count or an age is. The index's lock is held.
func (ix *sourceIndex) valuesKnown(values []string, folder string, shown map[string]bool) bool {
	for _, bare := range values {
		if utf8.RuneCountInString(bare) < minSetAtText || shown[plain(bare)] {
			continue
		}
		if !slices.ContainsFunc(ix.folded[strings.ToLower(bare)], func(l sourceLiteral) bool { return l.folder == folder }) {
			return false
		}
	}
	return true
}

// shownOnScreen are the words of a screen, plain, as values a pattern may
// hold, with how many words show each: each word whole, and each of its
// parts between " · " or ", ".
func shownOnScreen(words []Word) map[string]int {
	out := map[string]int{}
	for _, w := range words {
		t := plain(w.Text)
		seen := map[string]bool{t: true}
		for _, sep := range []string{" · ", ", "} {
			for part := range strings.SplitSeq(t, sep) {
				if utf8.RuneCountInString(part) >= minSetAtText {
					seen[part] = true
				}
			}
		}
		for v := range seen {
			out[v]++
		}
	}
	return out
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

// listPlaces lists the first places and how many more there are: up to
// maxPlaces lines of the first file, a later line of it written as ":line",
// and the first line of the next file, since a reader learns more from two
// files than from two lines of one.
func listPlaces(places []string) string {
	first := fileOf(places[0])
	var shown []string
	listed := 0
	for i, w := range places {
		if fileOf(w) == first && listed < maxPlaces {
			if i == 0 {
				shown = append(shown, w)
			} else {
				shown = append(shown, w[len(first):])
			}
			listed++
		}
	}
	for _, w := range places {
		if fileOf(w) != first {
			shown = append(shown, w)
			break
		}
	}
	s := strings.Join(shown, ", ")
	if more := len(places) - len(shown); more > 0 {
		s += fmt.Sprintf(" and %d more", more)
	}
	return s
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

// ignoredFolders says which folders under root the ignore lines of its go.mod
// leave out of the module, as the go command leaves them out of ./...: one
// written ./private is the folder private in root, and one written without
// the ./ is any folder of that name or path.
func ignoredFolders(root string) func(folder string) bool {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return func(string) bool { return false }
	}
	var ignored []string
	block := false
	for line := range strings.Lines(string(data)) {
		line, _, _ = strings.Cut(line, "//")
		words := strings.Fields(line)
		switch {
		case len(words) == 0:
			continue
		case block && words[0] == ")":
			block = false
			continue
		case !block && words[0] != "ignore":
			continue
		case !block:
			words = words[1:]
			if len(words) > 0 && words[0] == "(" {
				block = true
				continue
			}
		}
		if len(words) > 0 {
			ignored = append(ignored, strings.TrimSuffix(strings.Trim(words[0], "\"`"), "/"))
		}
	}
	return func(folder string) bool {
		rel, err := filepath.Rel(root, folder)
		if err != nil {
			return false
		}
		rel = filepath.ToSlash(rel)
		return slices.ContainsFunc(ignored, func(name string) bool {
			if at, ok := strings.CutPrefix(name, "./"); ok {
				return rel == at
			}
			return rel == name || strings.HasSuffix(rel, "/"+name)
		})
	}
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
// path from that module's root, as kvit-ui/kvitui/button.go: the same on
// every machine, wherever Go keeps the module.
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
