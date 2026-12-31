package kvitui

import (
	"unicode"

	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// fieldUndoBytes is how much text a field keeps for undo. Each step keeps the
// whole text as it was after it, so a text area holding 100 KB goes back about
// 80 steps, and a field with a line of text as far as anyone wants.
const fieldUndoBytes = 8 << 20

// fieldUndo is what a field's own undo keeps.
type fieldUndo struct {
	manager *unison.UndoManager // nil until something was typed
	last    *fieldEdit          // the step the last change went into
	filling bool                // the application is setting the text
	alone   bool                // the change under way is a step of its own
	telling bool                // the application is being told of a change
	going   bool                // a step is being taken back or done again
}

// UndoManager gives the field's own undo to whatever looks for one from the
// text inside it, as Ctrl+Z, a menu's Undo line and the field's context menu
// do. It takes back what the reader typed, pasted, cut or cleared, a word at a
// time; SetText by the application forgets it. It is nil, so the search goes
// on, when a panel around the field has an undo manager of its own, whose
// application then records the field's changes itself, and for a ReadOnly or
// a Masked field, since a secret is not kept.
func (f *Field) UndoManager() *unison.UndoManager {
	if f.ReadOnly || f.Masked {
		return nil
	}
	if p := f.Parent(); p != nil && unison.UndoManagerFor(p) != nil {
		return nil
	}
	if f.undo.manager == nil {
		f.undo.manager = unison.NewUndoManager(fieldUndoBytes, nil)
	}
	return f.undo.manager
}

// forgetUndo drops every step.
func (f *Field) forgetUndo() {
	f.undo.last = nil
	if f.undo.manager != nil {
		f.undo.manager.Clear()
	}
}

// modified notes a change of the text for undo and tells the field and the
// application of it.
func (f *Field) modified(before, after *unison.FieldState) {
	f.noteEdit(before, after)
	f.tellChange(after.Text)
}

// noteEdit makes a change of the text a step that can be taken back, or part
// of the last one.
func (f *Field) noteEdit(before, after *unison.FieldState) {
	u := &f.undo
	switch {
	case u.going:
		return
	case u.telling:
		// The application, told of a change, put other text in its place, as
		// one that writes a code in capitals does. That is one step.
		if u.last != nil {
			u.last.after = after
		}
		return
	case u.filling || f.Masked:
		f.forgetUndo()
		return
	}
	m := f.UndoManager()
	if m == nil {
		return
	}
	e := &fieldEdit{f: f, id: f.edit.CurrentUndoID(), before: before, after: after, kind: editKindOf(before, after)}
	if u.alone {
		e.kind = editOther
	}
	if u.last != nil && u.last.after.Text == before.Text {
		before.Text = u.last.after.Text // the same words, kept once
	}
	u.last = e
	m.Add(e)
}

// tellChange runs what follows every change of the text.
func (f *Field) tellChange(words string) {
	was := f.undo.telling
	f.undo.telling = true
	defer func() { f.undo.telling = was }()
	f.checkLength()
	if f.changed != nil {
		f.changed()
	}
	if f.OnChange != nil {
		f.OnChange(words)
	}
	f.MarkForLayoutAndRedraw()
}

// replaceText puts s in the field for the reader, as a clear button does: one
// step that can be taken back.
func (f *Field) replaceText(s string) {
	f.undo.alone = true
	defer func() { f.undo.alone = false }()
	f.edit.SetText(s)
}

// undoKeys takes back or does again a step of the focused field's when a key
// press is Undo's or Redo's, and reports whether it did. A window's own Undo
// command comes first, and does the same (runFocused).
func (f *Field) undoKeys(key unison.KeyCode, mods mod.Modifiers) bool {
	for _, std := range []StdCommand{StdUndo, StdRedo} {
		for _, s := range StdKeys(std, f.ui.form) {
			if s.Matches(f.ui.form, key, mods) {
				return undoInField(std, f.edit.AsPanel())
			}
		}
	}
	return false
}

// undoInField takes back the last change in a text field, or does it again,
// and reports whether there was one.
func undoInField(std StdCommand, field *unison.Panel) bool {
	m := unison.UndoManagerFor(field)
	switch {
	case m == nil:
		return false
	case std == StdUndo && m.CanUndo():
		m.Undo()
	case std == StdRedo && m.CanRedo():
		m.Redo()
	default:
		return false
	}
	return true
}

// editKind is what a change did, for joining it to the one before.
type editKind int

const (
	editOther  editKind = iota // a paste, a cut, a clear
	editTyped                  // one character typed
	editErased                 // one character deleted
)

// editKindOf tells a change from the lengths and the caret alone.
func editKindOf(before, after *unison.FieldState) editKind {
	had, has := len([]rune(before.Text)), len([]rune(after.Text))
	picked := before.SelectionEnd - before.SelectionStart
	switch {
	case has == had-picked+1 && after.SelectionStart == before.SelectionStart+1:
		return editTyped
	case picked == 0 && has == had-1:
		return editErased
	}
	return editOther
}

// fieldEdit is a step of a field's undo.
type fieldEdit struct {
	f             *Field
	id            int64 // unison's, which changes when the caret is moved
	before, after *unison.FieldState
	kind          editKind
}

// Name implements unison.Undoable. Kvit's Undo line has the command's name.
func (e *fieldEdit) Name() string { return "typing" }

// Cost implements unison.Undoable.
func (e *fieldEdit) Cost() int { return len(e.after.Text) + 1 }

// Undo implements unison.Undoable.
func (e *fieldEdit) Undo() { e.f.goTo(e.before) }

// Redo implements unison.Undoable.
func (e *fieldEdit) Redo() { e.f.goTo(e.after) }

// Absorb implements unison.Undoable: characters typed one after another, up
// to the start of the next word, are one step, and so are characters deleted
// one after another.
func (e *fieldEdit) Absorb(other unison.Undoable) bool {
	o, ok := other.(*fieldEdit)
	if !ok || o.kind != e.kind || o.kind == editOther ||
		o.before.SelectionStart != e.after.SelectionStart || o.before.SelectionEnd != e.after.SelectionEnd {
		return false
	}
	if o.kind == editTyped && (o.id != e.id || startsWord(o.after)) {
		return false
	}
	e.after = o.after
	e.f.undo.last = e
	return true
}

// Release implements unison.Undoable.
func (e *fieldEdit) Release() {}

// startsWord reports whether the character before the caret is the first of a
// word, after a space.
func startsWord(s *unison.FieldState) bool {
	r, at := []rune(s.Text), s.SelectionStart
	return at >= 2 && at <= len(r) && !unicode.IsSpace(r[at-1]) && unicode.IsSpace(r[at-2])
}

// goTo puts the text and the caret back as they were at a step, and tells the
// field and the application, which unison does not do for this.
func (f *Field) goTo(state *unison.FieldState) {
	f.undo.going = true
	defer func() { f.undo.going = false }()
	f.edit.ApplyFieldState(state)
	// A panic in the application's OnChange goes where one after typing does.
	unison.SafeCall(func() { f.tellChange(state.Text) })
}
