package uitest

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
)

// panelFacts is what the window's panels say that a screen reader is not
// told, by node.
type panelFacts struct {
	// does is what pressing the node's panel does; component the type of a
	// panel that is a component, such as Notice or SettingRow; symbol the
	// name of the symbol it draws; and hover the words of its tooltip.
	does, component, symbol, hover map[accessibility.NodeID]string
	// marks are the marks the node's panel draws in place of words, each
	// with the words a screen reader is told for it.
	marks map[accessibility.NodeID]map[string][]string
	// nearOf is where in the source the node's panel and what it sits in
	// are, which its words' places are ranked by.
	nearOf map[accessibility.NodeID]panelNear
	// onScreen are the source folders of every component the window shows.
	onScreen map[string]bool
	// otherDirs are the folders of the packages of components from another
	// module than the app's and kvit-ui, such as another Kvit module's
	// editor, whose literals are read for "Set at".
	otherDirs []string
	// lib is the folder of kvit-ui's components, which a word's places rank
	// after the app's own: an app's words are its own, and seldom kvit-ui's.
	lib string
}

// panelNear is where in the source a panel and what it sits in are.
type panelNear struct {
	// own is the panel's component's type, as a folder and a name, which
	// the file declaring it is found by; "" for one of unison's.
	ownFolder, ownType string
	// folders are the folders of the app's components the panel sits in,
	// nearest first, then those of the handlers of the panel and of what it
	// sits in.
	folders []string
	// files are those components' types, as folder.Name, and the files of
	// their handlers, nearest first.
	files []string
	// closest are the folders of the nearest app component and of the
	// nearest handler.
	closest []string
	// appType is the nearest of the app's component types, as folder and
	// name.
	appType string
}

// near is what a word of a node ranks its places in the source by: what
// the node's panel says, or the nearest node above it that has a panel, with
// the files of its components' types read from the index and the words the
// screen shows.
func (f panelFacts) near(tree *accessibility.Tree, id accessibility.NodeID, ix *sourceIndex, shown map[string]int) placeNear {
	out := placeNear{lib: f.lib, onScreen: f.onScreen, shown: shown}
	for id != 0 {
		if pn, ok := f.nearOf[id]; ok {
			out.folders, out.closest = pn.folders, pn.closest
			if pn.ownType != "" {
				out.own = ix.typeFile(pn.ownFolder, pn.ownType)
			}
			for _, file := range pn.files {
				if folder, name, ok := strings.Cut(file, "\x00"); ok {
					file = ix.typeFile(folder, name)
				}
				if file != "" && !slices.Contains(out.files, file) {
					out.files = append(out.files, file)
				}
			}
			// The file of the nearest of the app's components comes right
			// after the word's own, before the handlers: a control is named
			// where the component holding it makes it, while its handler
			// may be given from further out.
			if pn.appType != "" {
				if folder, name, ok := strings.Cut(pn.appType, "\x00"); ok {
					if file := ix.typeFile(folder, name); file != "" {
						rest := slices.DeleteFunc(out.files, func(f string) bool { return f == file })
						at := 0
						if len(rest) > 0 && rest[0] == out.own {
							at = 1
						}
						out.files = slices.Insert(rest, at, file)
					}
				}
			}
			return out
		}
		n := tree.Nodes[id]
		if n == nil {
			break
		}
		id = n.Parent
	}
	return out
}

// panelFacts reads what the window's panels say that a screen reader is not
// told: for each node whose panel does something when pressed, what it
// does; for each node whose panel is a component, the component's type,
// such as Notice or SettingRow; for each node whose panel draws a symbol,
// the symbol's name; for each node whose panel shows a tooltip of kvit-ui's,
// its words; for each node whose panel draws marks in place of words, as a
// select's list does, the marks; and where in the source the components it sits in and their
// handlers are.
func (s *Session) panelFacts() panelFacts {
	type fact struct {
		panel                          *unison.Panel
		does, component, symbol, hover string
		marks                          map[string][]string
		near                           panelNear
	}
	var found []fact
	onScreen := map[string]bool{}
	var otherDirs []string
	root := moduleRoot()
	lib := kvituiDir()
	libFolder := ""
	if lib != "" {
		libFolder = path.Dir(sourcePlace(filepath.Join(lib, "kvitui.go")))
	}
	s.Do(func() {
		// folders are the folders of the components a panel sits in,
		// nearest first; handlers those of the handlers of what it sits in,
		// nearest first; and files the types and handler files of both.
		var walk func(p *unison.Panel, folders, handlers, files []string, appType string)
		walk = func(p *unison.Panel, folders, handlers, files []string, appType string) {
			if p.Hidden {
				return
			}
			var pn panelNear
			own := componentOf(p.Self)
			folder, dir := sourceFolder(p.Self)
			if folder != "" {
				onScreen[folder] = true
				if dir != "" && dir != lib && (root == "" || !strings.HasPrefix(dir, root)) && !slices.Contains(otherDirs, dir) {
					otherDirs = append(otherDirs, dir)
				}
				if folder != libFolder && (len(folders) == 0 || folders[0] != folder) {
					folders = append([]string{folder}, slices.DeleteFunc(slices.Clone(folders), func(f string) bool { return f == folder })...)
				}
				if own != "" {
					pn.ownFolder, pn.ownType = folder, own
				}
			}
			var mine []string // the files of this panel's type and handlers
			if pn.ownType != "" {
				mine = append(mine, pn.ownFolder+"\x00"+pn.ownType)
			}
			var mineFolders []string
			fields := fieldsOf(p.Self)
			for _, fn := range fields.appFuncs() {
				if place, _ := handlerSource(fn); place != "" {
					mine = append(mine, place)
					if hf := path.Dir(place); hf != libFolder {
						mineFolders = append(mineFolders, hf)
					}
				}
			}
			handlers = dedupe(append(mineFolders, handlers...))
			files = dedupe(append(mine, files...))
			pn.folders = dedupe(append(slices.Clone(folders), handlers...))
			pn.files = files
			if len(folders) > 0 {
				pn.closest = append(pn.closest, folders[0])
			}
			if folder != "" && folder != libFolder && own != "" {
				appType = folder + "\x00" + own
			}
			pn.appType = appType
			if len(handlers) > 0 {
				pn.closest = append(pn.closest, handlers[0])
			}
			f := fact{panel: p, does: fields.whatItDoes(s.UI, p), component: own, symbol: fields.symbol(),
				hover: kvitui.TooltipWordsOf(p), marks: kvitui.MarkWordsOf(p), near: pn}
			found = append(found, f)
			for _, c := range p.Children() {
				walk(c, folders, handlers, files, appType)
			}
		}
		walk(s.Window.Content(), nil, nil, nil, "")
	})
	facts := panelFacts{
		does: map[accessibility.NodeID]string{}, component: map[accessibility.NodeID]string{},
		symbol: map[accessibility.NodeID]string{}, hover: map[accessibility.NodeID]string{},
		marks:  map[accessibility.NodeID]map[string][]string{},
		nearOf: map[accessibility.NodeID]panelNear{}, onScreen: onScreen, otherDirs: otherDirs, lib: libFolder,
	}
	for _, f := range found {
		n := s.Node(f.panel)
		if n == nil {
			continue
		}
		if had, ok := facts.nearOf[n.ID]; !ok || len(f.near.folders)+len(f.near.files) >= len(had.folders)+len(had.files) {
			facts.nearOf[n.ID] = f.near
		}
		if f.does != "" {
			facts.does[n.ID] = f.does
		}
		if f.component != "" {
			facts.component[n.ID] = f.component
		}
		if f.symbol != "" {
			facts.symbol[n.ID] = f.symbol
		}
		if f.hover != "" {
			facts.hover[n.ID] = f.hover
		}
		if len(f.marks) > 0 {
			facts.marks[n.ID] = f.marks
		}
	}
	return facts
}

// dedupe is a list with each string once, where it first is.
func dedupe(list []string) []string {
	var out []string
	for _, s := range list {
		if s != "" && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// Read the command once per panel. The action, symbol and source locations
// all refer to the same command, including on components defined by apps.
type panelFields struct {
	value   reflect.Value
	command *kvitui.Command
	bar     *kvitui.MenuBar
}

func fieldsOf(self any) panelFields {
	v := reflect.ValueOf(self)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return panelFields{}
	}
	fields := panelFields{value: v.Elem()}
	fields.bar, _ = self.(*kvitui.MenuBar)
	if f := fields.value.FieldByName("Command"); f.IsValid() && f.CanInterface() {
		fields.command, _ = f.Interface().(*kvitui.Command)
	}
	return fields
}

// appFuncs are the functions an app gave a panel: its command's, those in
// its fields named On…, and, for kvit-ui's menu bar, those of its menus'
// lines; kvit-ui's own are left out.
func (fields panelFields) appFuncs() []reflect.Value {
	v := fields.value
	if !v.IsValid() {
		return nil
	}
	var out []reflect.Value
	add := func(fn reflect.Value) {
		if fn.IsValid() && fn.Kind() == reflect.Func && !fn.IsNil() && !kvituiFunc(fn) {
			out = append(out, fn)
		}
	}
	if bar := fields.bar; bar != nil {
		var lines func(items []kvitui.MenuItem)
		lines = func(items []kvitui.MenuItem) {
			for _, it := range items {
				if it.Command != nil && it.Command.Run != nil {
					add(reflect.ValueOf(it.Command.Run))
				}
				if it.OnSelect != nil {
					add(reflect.ValueOf(it.OnSelect))
				}
				lines(it.Items)
			}
		}
		for _, m := range bar.Menus() {
			lines(m.Items)
		}
		return out
	}
	if c := fields.command; c != nil && c.Run != nil {
		add(reflect.ValueOf(c.Run))
	}
	t := v.Type()
	for i := range t.NumField() {
		if sf := t.Field(i); sf.IsExported() && strings.HasPrefix(sf.Name, "On") && sf.Type.Kind() == reflect.Func {
			add(v.Field(i))
		}
	}
	return out
}

// kvituiFunc reports whether a function is kvit-ui's own.
func kvituiFunc(fn reflect.Value) bool {
	f := runtime.FuncForPC(fn.Pointer())
	return f != nil && strings.HasPrefix(f.Name(), kvituiPackage+".")
}

// sourceFolder is the folder, as sourcePlace names it, of the package that
// declares a panel's type, and the folder on this machine, "" for one of
// unison's and for a type it cannot find, read from where its own methods
// are.
func sourceFolder(self any) (folder, dir string) {
	t := reflect.TypeOf(self)
	if t == nil || t.Kind() != reflect.Pointer || t.Elem().Kind() != reflect.Struct {
		return "", ""
	}
	pkg := t.Elem().PkgPath()
	if pkg == "" || strings.HasPrefix(pkg, "github.com/richardwilkes/") {
		return "", ""
	}
	sourceFoldersMu.Lock()
	defer sourceFoldersMu.Unlock()
	if d, ok := sourceFolders[pkg]; ok {
		return d[0], d[1]
	}
	for i := range t.NumMethod() {
		f := runtime.FuncForPC(t.Method(i).Func.Pointer())
		if f == nil || !strings.HasPrefix(f.Name(), pkg+".") {
			continue
		}
		file, _ := f.FileLine(f.Entry())
		if file == "" || strings.HasPrefix(file, "<") {
			continue
		}
		dir = filepath.Dir(file)
		folder = path.Dir(sourcePlace(file))
		break
	}
	sourceFolders[pkg] = [2]string{folder, dir}
	return folder, dir
}

// The folder of each package sourceFolder has found, and the folder on this
// machine.
var (
	sourceFolders   = map[string][2]string{}
	sourceFoldersMu sync.Mutex
)

// An explicit symbol takes precedence over the command's symbol.
func (fields panelFields) symbol() string {
	if !fields.value.IsValid() {
		return ""
	}
	if f := fields.value.FieldByName("Symbol"); f.Kind() == reflect.String && f.String() != "" {
		return f.String()
	}
	if fields.command != nil {
		return fields.command.SymbolName()
	}
	return ""
}

// componentOf is the type of a panel that is a component of kvit-ui's or of
// the app's own, "" for one of unison's.
func componentOf(self any) string {
	t := reflect.TypeOf(self)
	if t == nil || t.Kind() != reflect.Pointer || t.Elem().Kind() != reflect.Struct {
		return ""
	}
	t = t.Elem()
	if strings.HasPrefix(t.PkgPath(), "github.com/richardwilkes/unison") {
		return ""
	}
	return t.Name()
}

// whatItDoes says what pressing a panel does: the command it runs, or where
// its handler is in the source, read from the fields the components name
// them by. A handler of kvit-ui's own that calls the action an app gave the
// kvit-ui component holding the panel, as a section heading's action button
// does, is followed to that action. It is "" for a panel with neither.
func (fields panelFields) whatItDoes(ui *kvitui.UI, p *unison.Panel) string {
	if c := fields.command; c != nil {
		d := "runs the command " + strconv.Quote(c.Label(ui))
		if c.Run != nil {
			d += ", " + handlerPlace(reflect.ValueOf(c.Run))
		}
		return d
	}
	fn := fields.handler()
	if !fn.IsValid() {
		return ""
	}
	if kvituiFunc(fn) {
		if action, holder := givenAction(p); action.IsValid() {
			return "runs " + handlerPlace(action) + ", the action given to kvit-ui's " + holder
		}
	}
	return "runs " + handlerPlace(fn)
}

// givenAction is the action an app gave the kvit-ui component a panel is
// part of, as a section heading's or an empty state's OnAction, and the
// component's type; not valid for none.
func givenAction(p *unison.Panel) (reflect.Value, string) {
	for up, i := p.Parent(), 0; up != nil && i < 2; up, i = up.Parent(), i+1 {
		v := reflect.ValueOf(up.Self)
		if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct ||
			v.Elem().Type().PkgPath() != kvituiPackage {
			continue
		}
		if f := v.Elem().FieldByName("OnAction"); f.IsValid() && f.Kind() == reflect.Func && !f.IsNil() && !kvituiFunc(f) {
			return f, v.Elem().Type().Name()
		}
	}
	return reflect.Value{}, ""
}

// handler finds the callback for a panel without a command.
func (fields panelFields) handler() reflect.Value {
	v := fields.value
	if !v.IsValid() {
		return reflect.Value{}
	}
	for _, name := range []string{"OnClick", "OnActivate", "OnPress"} {
		if f := v.FieldByName(name); f.IsValid() && f.Kind() == reflect.Func && !f.IsNil() {
			return f
		}
	}
	return reflect.Value{}
}

// handlerSource is the file, named by sourcePlace, and the line a function
// is at, "" when it cannot be found. A method value, such as s.toggle given
// as a handler, runs a wrapper Go writes without a file, so its method is
// looked up in the index by name.
func handlerSource(fn reflect.Value) (string, int) {
	f := runtime.FuncForPC(fn.Pointer())
	if f == nil {
		return "", 0
	}
	file, line := f.FileLine(fn.Pointer())
	if !strings.HasPrefix(file, "<") {
		return sourcePlace(file), line
	}
	if at, ok := indexFor(moduleRoot()).funcNamed(f.Name()); ok {
		return at.file, at.line
	}
	return "", 0
}

// handlerPlace is where a function is in the source, as sourcePlace names
// its file, and its name.
func handlerPlace(fn reflect.Value) string {
	f := runtime.FuncForPC(fn.Pointer())
	if f == nil {
		return "a handler"
	}
	name := f.Name()
	// A handler in kvit-ui's own package is a component's, which may call a
	// function the app gave the component; this cannot follow it there.
	own := strings.HasPrefix(name, kvituiPackage+".")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	name = strings.TrimSuffix(name, "-fm")
	file, line := handlerSource(fn)
	if file == "" {
		return name
	}
	place := fmt.Sprintf("%s:%d (%s)", file, line, name)
	if own {
		return "kvit-ui's own handler, " + place + "; read it for what it does, which may be to call a function the app gave the component"
	}
	return place
}

// kvituiPackage is the import path of kvit-ui's components.
const kvituiPackage = "github.com/kvit-s/kvit-ui/kvitui"

// moduleRoot is the folder of the go.mod above the test's folder, "" when
// there is none.
func moduleRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	moduleRootsMu.Lock()
	defer moduleRootsMu.Unlock()
	if root, ok := moduleRoots[dir]; ok {
		return root
	}
	root := ""
	for d := dir; ; {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			root = d
			break
		}
		up := filepath.Dir(d)
		if up == d {
			break
		}
		d = up
	}
	moduleRoots[dir] = root
	return root
}

// The module root of each folder a test has run in.
var (
	moduleRoots   = map[string]string{}
	moduleRootsMu sync.Mutex
)
