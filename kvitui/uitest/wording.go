package uitest

import (
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"strconv"
	"strings"
)

var (
	oops      = regexp.MustCompile(`(?i)\boops\b`)
	tap       = regexp.MustCompile(`(?i)\btap(ped|ping|s)?\b`)
	clickHere = regexp.MustCompile(`(?i)\bclick here\b`)
	// possessiveOwn is "X's own", as in "The program's own" or "The file's
	// own text.", which leaves the reader asking whose and what.
	possessiveOwn = regexp.MustCompile(`(?i)\w['’]s\s+own\b`)
	// typedShortcut is a key written into words: "Ctrl+Alt+N", "Cmd+S", a
	// modifier ending a string another is joined to, as in "Alt+" +
	// letter, a Mac key symbol, or a function key or one of the keys named
	// here alone in parentheses, "(F11)", "(Enter)". Arrows, Home and End
	// are left out, since "(Left)" or "(Home)" can be words.
	typedShortcut = regexp.MustCompile(`(?i:\b(ctrl|alt|shift|cmd|option|win)\+(\S|$))|[⌃⌥⇧⌘]|\((F([1-9]|1[0-9]|2[0-4])|Enter|Return|Esc|Escape|Tab|Space|Delete|Del|Backspace|PgUp|PgDn)\)`)
	// labelCalls are the constructors whose argument at the index given is
	// a command's words.
	labelCalls = map[string]int{"NewButton": 1, "NewMenuButton": 1, "NewIconButton": 2, "NewChoiceButton": 1}
	// commandWords are, for each type a person runs as a command, the
	// fields holding its words: what a menu line, a button or a tooltip
	// says, and what a screen reader calls it.
	commandWords = map[string][]string{
		"MenuItem":     {"Text", "TurnOn", "TurnOff"},
		"Command":      {"Name", "TurnOn", "TurnOff"},
		"Button":       {"Text"},
		"MenuButton":   {"Text"},
		"ChoiceButton": {"Text"},
		"IconButton":   {"Label"},
	}
	// explanations are, for each type that has one, the field holding its
	// explanation: a sentence shown in its tooltip and told to a screen
	// reader as its description.
	explanations = map[string][]string{
		"Button":         {"Explanation"},
		"MenuButton":     {"Explanation"},
		"ChoiceButton":   {"Explanation"},
		"IconButton":     {"Explanation"},
		"ChipButton":     {"Explanation"},
		"MenuItem":       {"Explanation"},
		"Command":        {"Explanation"},
		"Tab":            {"Explanation"},
		"Link":           {"Explanation"},
		"Chip":           {"Explanation"},
		"StatusFact":     {"Explanation"},
		"SectionHeading": {"ActionExplanation", "ActionUnavailableReason"},
		"Segmented":      {"UnavailableReason"},
		"Notice":         {"ActionHint"},
	}
	// fieldWords are a field's words: its label, its placeholder and its
	// error message. Its Shortcut is left out, since it is where the keys
	// that reach the field are written, and only the Windows form shows it.
	fieldWords = []string{"Label", "Placeholder", "Error"}
	// shownWords are, for each type, the other fields holding words a
	// person reads or a screen reader is told: labels, titles, messages and
	// the words of buttons that are not commands, such as a dialog's.
	// Values, identifiers and the reader's own data (a tag, a slug, a
	// breadcrumb, a table cell, a tree node, a timeline entry) are left out.
	shownWords = map[string][]string{
		"Field":          fieldWords,
		"SearchField":    fieldWords,
		"NumberField":    fieldWords,
		"MoneyField":     fieldWords,
		"TypeAhead":      fieldWords,
		"Select":         {"Label", "Placeholder"},
		"Check":          {"Text", "Name"},
		"Switch":         {"Text", "Name", "OnText", "OffText"},
		"Label":          {"Text", "Name"},
		"Link":           {"Text"},
		"Tab":            {"Text"},
		"Button":         {"BusyText"},
		"MenuButton":     {"BusyText"},
		"ChoiceButton":   {"BusyText", "ChoiceLabel"},
		"SplitButton":    {"MenuLabel"},
		"ChipButton":     {"Text", "UnavailableReason"},
		"Chip":           {"Text"},
		"Card":           {"Label", "OpensLabel"},
		"ListRow":        {"Label", "OpensLabel", "Description"},
		"Table":          {"Label", "EmptyTitle", "EmptyDetail", "OpensLabel"},
		"TableColumn":    {"Title"},
		"Dialog":         {"Title", "Detail", "ConfirmText", "CancelText", "OtherText"},
		"EmptyState":     {"Title", "Detail", "Action"},
		"Toast":          {"Text", "Action"},
		"Notice":         {"Text", "Detail", "Action"},
		"ConfirmInPlace": {"Text", "UndoText"},
		"Disclosure":     {"Title"},
		"FloatingView":   {"Title", "TitleDetail", "CloseLabel"},
		"Pane":           {"Title", "CloseLabel"},
		"Popover":        {"Title"},
		"Hint":           {"Label", "Text"},
		"Progress":       {"Label", "HaltText", "Problem"},
		"ProgressRing":   {"Name"},
		"RadioGroup":     {"Label"},
		"RadioOption":    {"Label", "Detail"},
		"Option":         {"Label", "Mark", "MarkWords"},
		"Segmented":      {"Label"},
		"Slider":         {"Label"},
		"Stepper":        {"Label"},
		"SettingRow":     {"Label", "Description"},
		"SettingsPane":   {"Name"},
		"AboutLink":      {"Text"},
		"SidebarHeading": {"Text"},
		"SidebarItem":    {"Text"},
		"SectionHeading": {"Text", "Kind", "Action"},
		"Spotlight":      {"Title", "Detail"},
		"StatusFact":     {"Text"},
		"StatusGroup":    {"Label"},
		"StatusBar":      {"Activity"},
		"Tip":            {"Title", "Text", "Action"},
		"Toolbar":        {"Label"},
		"Tree":           {"Label"},
		"Timeline":       {"Label"},
		"ViewHead":       {"Title", "Subtitle"},
		"Icon":           {"Label"},
		"Dot":            {"Label"},
		"Signal":         {"Label"},
		"Pip":            {"Label"},
		"DualList":       {"AvailableLabel", "ChosenLabel"},
		"FormRow":        {"Label"},
		"HelpLink":       {"Question"},
		"ShownMenu":      {"Title"},
		"BarMenu":        {"Title"},
	}
	// shownCalls are the constructors whose arguments at the indexes given
	// are words a person reads, other than a command's (labelCalls).
	shownCalls = map[string][]int{
		"NewLabel": {1}, "NewCheck": {1}, "NewSwitch": {1}, "NewLink": {1},
		"NewTab": {1}, "NewChip": {1}, "NewChipButton": {1}, "NewSignal": {1},
		"NewDisclosure": {1}, "NewPane": {1}, "NewPopover": {1},
		"NewFloatingView": {1}, "NewViewHead": {1}, "NewDialog": {1},
		"NewMessage": {1, 2}, "NewEmptyState": {1}, "NewToast": {1},
		"NewNotice": {1}, "NewConfirmInPlace": {1}, "NewHint": {1, 2},
		"NewTip": {2, 3}, "NewSpotlight": {2, 3}, "NewSelect": {1},
		"NewSegmented": {1}, "NewTypeAhead": {1}, "NewRadioGroup": {1},
		"NewStepper": {1}, "NewSlider": {1}, "NewProgress": {1}, "NewProgressRing": {1},
		"NewFormRow": {1}, "NewSettingRow": {1, 2}, "NewSectionHeading": {1},
		"NewSidebarHeading": {1}, "NewSidebarItem": {1}, "NewToolbar": {1},
		"NewTree": {1}, "NewTimeline": {1}, "NewHelpLink": {2},
		"NewChoiceButton": {2}, "NewWindow": {1},
	}
)

// WordingViolations lists where a file's source writes what the interface
// rules forbid: "Oops" (WRD-15), "tap" (WRD-17) or "click here" (WRD-18) in a
// string; three full stops for an ellipsis, or an ellipsis typed anywhere
// in a command's words, where Asks adds it in the form's way (WRD-4); a
// shortcut typed into a command's words, an explanation or other words a
// person reads, which is written in one form only, where the line's or command's shortcut, or
// UI.ShortcutText, is written in the form's way (WRD-24); a key binding
// written with mod.Control or mod.Command, which is right on one system
// only, where kvitui.Keys with ModPrimary is right on both (KEY-3); and a
// button's words starting with a sign typed for a symbol (CMD-22); and "X's
// own" in a command's words, an explanation or other words a person reads,
// as in "The program's own", which the kvit-ui skill's wording.md forbids
// because it leaves the reader asking whose and what.
//
// A command's words are the words of a menu line, a command, a button, a
// menu button, a choice button and an icon button: given to its
// constructor, written in a literal, or assigned to the field later, as in
// w.addButton.Label = "New note". They are read in the strings they are made
// from: joined with +, or passed to a call, as in
// editor.KeyNames("Quick capture… (Ctrl+Alt+N)"). An explanation is the
// Explanation of a control or command, and a section heading's and a
// notice's sentence about its action. The other words a person reads are
// the labels, titles, messages and other buttons' words of kvit-ui's
// components (shownWords and shownCalls), where only a typed key is
// reported, since "…" is ordinary there. A menu line, command or key binding
// written inside a list, as in []kvitui.MenuItem{{Text: "Open…"}}, is read as
// if its type were written on it.
//
// A field assigned later is read when the source says what the value
// holds: a variable made by a constructor (NewButton makes a Button), a
// literal or a type assertion, a parameter or variable declared with its
// type, an element of a list declared with one, or a struct field declared
// with one in the file or in others, the package's other files. Where a
// name holds two types, as a field named the same in two structs may, it is
// read only when the field holds a command's words in both, so a Field's
// Label, which is no command's, is never read as one.
func WordingViolations(fset *token.FileSet, f *ast.File, others ...*ast.File) []string {
	return wordingViolations(fset, f, packageHolders(append([]*ast.File{f}, others...)))
}

// wordingViolations is WordingViolations with what the names of the file's
// package hold read already.
func wordingViolations(fset *token.FileSet, f *ast.File, h *holders) []string {
	var out []string
	types := readImpliedTypes(f)
	flag := func(at ast.Node, what string) {
		out = append(out, fmt.Sprintf("%s: %s", fset.Position(at.Pos()), what))
	}
	words := func(e ast.Expr) (string, bool) {
		lit, ok := e.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(lit.Value)
		return s, err == nil
	}
	// own is read only in the words a person reads, since a log line or an
	// error wrapped for a log may say "the app's own" to the programmer.
	own := func(part *ast.BasicLit, s string) {
		if possessiveOwn.MatchString(s) {
			flag(part, ownWhat+" (WRD-15)")
		}
	}
	label := func(e ast.Expr) {
		if s, ok := words(e); ok && (strings.HasPrefix(s, "+ ") || strings.HasPrefix(s, "- ")) {
			flag(e, "a sign typed before a command's words; give the button its symbol instead")
		}
		for _, part := range wordParts(e) {
			s, ok := words(part)
			if !ok {
				continue
			}
			if strings.Contains(s, "…") {
				flag(part, "an ellipsis typed into a command's words; set Asks and kvit-ui adds it in the form's way")
			}
			if typedShortcut.MatchString(s) {
				flag(part, "a shortcut typed into a command's words; give it as a menu line's or command's shortcut, which kvit-ui writes in the form's way (WRD-24)")
			}
			own(part, s)
		}
	}
	explanation := func(e ast.Expr) {
		for _, part := range wordParts(e) {
			s, ok := words(part)
			if !ok {
				continue
			}
			if typedShortcut.MatchString(s) {
				flag(part, "a shortcut typed into an explanation; write another command's key with UI.ShortcutText, and leave an access key out, since the Windows form underlines its letter (WRD-24)")
			}
			own(part, s)
		}
	}
	shown := func(e ast.Expr) {
		for _, part := range wordParts(e) {
			s, ok := words(part)
			if !ok {
				continue
			}
			if typedShortcut.MatchString(s) {
				flag(part, "a shortcut typed into words a person reads; write it with UI.ShortcutText, which writes it in the form's way, or give it to the command it runs (WRD-24)")
			}
			own(part, s)
		}
	}
	// field reads what is written into a field of a value holding the
	// type named, or the types x holds when typeName is "".
	field := func(typeName string, x ast.Expr, name string, value ast.Expr) {
		in := func(tables ...map[string][]string) bool {
			if typeName == "" {
				return h.holds(x, name, tables...)
			}
			return listed(typeName, name, tables)
		}
		switch {
		case in(commandWords):
			label(value)
		case in(explanations):
			explanation(value)
		case in(commandWords, explanations, shownWords):
			shown(value)
		}
	}
	for _, decl := range f.Decls {
		h.readLocals(decl)
		ast.Inspect(decl, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.BasicLit:
				s, ok := words(v)
				if !ok {
					return true
				}
				switch {
				case oops.MatchString(s):
					flag(v, `"Oops" in a message; say what happened (WRD-15)`)
				case tap.MatchString(s):
					flag(v, `"tap" on a desktop; say select, choose or click (WRD-17)`)
				case clickHere.MatchString(s):
					flag(v, `"click here"; a link says where it goes (WRD-18)`)
				}
				if strings.HasSuffix(s, "...") {
					flag(v, "three full stops; write the ellipsis character, or set Asks (WRD-4)")
				}
			case *ast.CallExpr:
				name := ""
				switch fn := v.Fun.(type) {
				case *ast.SelectorExpr:
					name = fn.Sel.Name
				case *ast.Ident:
					name = fn.Name
				}
				if i, ok := labelCalls[name]; ok && i < len(v.Args) {
					label(v.Args[i])
				}
				for _, i := range shownCalls[name] {
					if i < len(v.Args) {
						shown(v.Args[i])
					}
				}
			case *ast.AssignStmt:
				if len(v.Lhs) != len(v.Rhs) {
					return true
				}
				for i, l := range v.Lhs {
					if sel, ok := l.(*ast.SelectorExpr); ok {
						field("", sel.X, sel.Sel.Name, v.Rhs[i])
					}
				}
			case *ast.CompositeLit:
				own := literalTypeName(types.of(v))
				if own == "KeyBinding" {
					for _, el := range v.Elts {
						if kv, ok := el.(*ast.KeyValueExpr); ok {
							ast.Inspect(kv.Value, func(m ast.Node) bool {
								if sel, ok := m.(*ast.SelectorExpr); ok && (selectorName(sel) == "mod.Control" || selectorName(sel) == "mod.Command") {
									flag(sel, "a key binding written with "+selectorName(sel)+", right on one system only; write kvitui.Keys with ModPrimary (KEY-3)")
								}
								return true
							})
						}
					}
				}
				for _, el := range v.Elts {
					if kv, ok := el.(*ast.KeyValueExpr); ok {
						if k, ok := kv.Key.(*ast.Ident); ok && own != "" {
							field(own, nil, k.Name, kv.Value)
						}
					}
				}
			}
			return true
		})
	}
	return out
}

// wordParts are the string literals a command's words are made from: the
// words themselves, the strings joined with +, and the arguments of a call
// that makes the words.
func wordParts(e ast.Expr) []*ast.BasicLit {
	switch v := e.(type) {
	case *ast.BasicLit:
		if v.Kind == token.STRING {
			return []*ast.BasicLit{v}
		}
	case *ast.ParenExpr:
		return wordParts(v.X)
	case *ast.BinaryExpr:
		if v.Op == token.ADD {
			return append(wordParts(v.X), wordParts(v.Y)...)
		}
	case *ast.CallExpr:
		var parts []*ast.BasicLit
		for _, a := range v.Args {
			parts = append(parts, wordParts(a)...)
		}
		return parts
	}
	return nil
}
