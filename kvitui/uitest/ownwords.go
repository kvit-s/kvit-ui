package uitest

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
)

// ownWhat says what is wrong with "X's own" in words a person reads, for
// the check on the source (WordingViolations) and the one on a screen
// (Labels).
const ownWhat = `"X's own" in words a person reads, which leaves them asking whose and what; name the thing, such as a default, a protocol or plain text (the kvit-ui skill's wording.md, principle 5)`

// panelType is what every component drawn as a panel of its own is.
var panelType = reflect.TypeFor[unison.Paneler]()

// possessives reports "X's own" in a component's words (WRD-15) and returns
// the words it reported, which the caller forgets once it has read what the
// component holds: a notice draws its words with a label inside it, and the
// two are one problem.
//
// The words are those the wording check's tables name, read from the
// component rather than from the source, so words an app's own function or
// type handed on are read too. A person's data may say what it likes, as a
// task's title may, so only words the source writes are reported
// (writtenOwn).
func (c *labelCheck) possessives(self any) []string {
	var reported []string
	componentWords(reflect.ValueOf(self), nil, func(typeName, field, words string) {
		if !possessiveOwn.MatchString(words) || c.possessive[words] {
			return
		}
		where, ok := writtenOwn(words)
		if !ok {
			return
		}
		c.possessive[words] = true
		reported = append(reported, words)
		c.add("WRD-15", typeName+" "+field+" "+quote(aroundOwn(words)), ownWhat+where)
	})
	return reported
}

// ownTail is the part of "X's own" a format string or a joined one writes
// when the name is a value, as "%s's own log" does.
var ownTail = regexp.MustCompile(`(?i)['’]s own\b`)

// writtenOwn reports whether the source of the module the test runs in, or
// kvit-ui's, writes the "X's own" in a text, and where, as "; written at
// ui/log.go:12": a string literal there, or the part of one between its
// format verbs, says "'s own" and is in the text whole. Tests are no part
// of that source, and neither are the files an app lists in
// SourceWithoutWords. Outside a module there is no source to ask, and every
// text counts as written.
func writtenOwn(words string) (where string, ok bool) {
	root := moduleRoot()
	if root == "" {
		return "", true
	}
	text := strings.ToLower(squash(words))
	ix := indexFor(root)
	ix.mu.Lock()
	defer ix.mu.Unlock()
	var places []string
	for literal, at := range ix.folded {
		if !strings.Contains(literal, "s own") || !slices.ContainsFunc(formatVerb.Split(literal, -1), func(part string) bool {
			return ownTail.MatchString(part) && strings.Contains(text, strings.TrimSpace(part))
		}) {
			continue
		}
		for _, l := range at {
			if !withoutWords(l.where) {
				places = append(places, l.where)
			}
		}
	}
	if len(places) == 0 {
		return "", false
	}
	slices.Sort(places)
	return "; written at " + places[0], true
}

// aroundOwn is a text as a problem quotes it: whole when it is short, and
// otherwise only the words either side of its first "X's own".
func aroundOwn(words string) string {
	const most, side = 80, 5
	if len([]rune(words)) <= most {
		return words
	}
	// The match starts at the last letter of the owner's name, so the name
	// starts after the space before it.
	start := strings.LastIndexFunc(words[:possessiveOwn.FindStringIndex(words)[0]], unicode.IsSpace) + 1
	before, after := strings.Fields(words[:start]), strings.Fields(words[start:])
	lead, tail := "", ""
	if len(before) > side {
		lead, before = "…", before[len(before)-side:]
	}
	if len(after) > side+2 {
		tail, after = "…", after[:side+2]
	}
	return lead + strings.Join(append(before, after...), " ") + tail
}

// componentWords calls do with each text of a component that the wording
// check's tables name, and with those of the choices, menu lines, commands
// and columns it holds. A panel it holds is left out, since the walk over
// the screen comes to it, and so are the words of a button or a menu line
// marked Verbatim, which are the reader's. outer are the types v is embedded
// in, whose tables may name a field of v's.
func componentWords(v reflect.Value, outer []string, do func(typeName, field, words string)) {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}
	t := v.Type()
	names := outer
	if t.PkgPath() == kvituiPackage {
		names = append(slices.Clone(outer), t.Name())
	}
	verbatim := false
	if t == reflect.TypeFor[kvitui.MenuItem]() || t == reflect.TypeFor[kvitui.Button]() {
		verbatim = v.FieldByName("Verbatim").Bool()
	}
	for i := range t.NumField() {
		f, held := t.Field(i), v.Field(i)
		switch {
		case f.Anonymous:
			componentWords(held, names, do)
		case t.PkgPath() != kvituiPackage || !f.IsExported():
			// An app's own fields are not words the tables know, and
			// kvit-ui's unexported ones are its working state.
		case f.Type.Kind() == reflect.String:
			if verbatim && f.Name == "Text" {
				continue
			}
			for _, name := range names {
				if listed(name, f.Name, []map[string][]string{commandWords, explanations, shownWords}) {
					do(names[0], f.Name, held.String())
					break
				}
			}
		case f.Type.Kind() == reflect.Slice && namedByTables(f.Type.Elem()):
			for j := range held.Len() {
				componentWords(held.Index(j), nil, do)
			}
		case namedByTables(f.Type):
			componentWords(held, nil, do)
		}
	}
	// The choices and columns a component gives only through a method.
	if !v.CanAddr() || !v.Addr().CanInterface() {
		return
	}
	switch p := v.Addr().Interface().(type) {
	case *kvitui.Segmented:
		componentList(p.Options(), do)
	case *kvitui.RadioGroup:
		componentList(p.Options(), do)
	case *kvitui.Table:
		if p.Model != nil {
			componentList(p.Model.Columns(), do)
		}
	}
}

// componentList reads the words of each of a list of choices, columns or
// menu lines.
func componentList[T any](list []T, do func(typeName, field, words string)) {
	for _, it := range list {
		componentWords(reflect.ValueOf(it), nil, do)
	}
}

// namedByTables reports whether a type is one of kvit-ui's that the wording
// check's tables name and that is no panel, such as a choice, a menu line
// or a command, or one that lists them, as a status bar's group does.
func namedByTables(t reflect.Type) bool {
	if t.Implements(panelType) || reflect.PointerTo(t).Implements(panelType) {
		return false
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct || t.PkgPath() != kvituiPackage {
		return false
	}
	return commandWords[t.Name()] != nil || explanations[t.Name()] != nil || shownWords[t.Name()] != nil
}
