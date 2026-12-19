package kvitui

// LookChoice is the look a reader chose for the app in its settings: Kvit's
// own, or the system's. It is kept in the settings file apart from the
// system it was made on, so a file taken to another system still means that
// system's look.
type LookChoice string

const (
	// LookNotChosen is the reader not having chosen: the app draws in the
	// look it set itself (SetLook).
	LookNotChosen LookChoice = ""
	// LookChoiceKvit is Kvit's own look.
	LookChoiceKvit LookChoice = "kvit"
	// LookChoiceSystem is the look of the system the app runs on.
	LookChoiceSystem LookChoice = "system"
)

// keyLook is the setting the reader's choice is kept under, beside the
// interface size and the font family.
const keyLook = "interface.look"

// CanChooseLook reports whether the reader has a look to choose: the system
// has a look of its own, as Windows and macOS have and Linux does not (L-1).
// Where it is false a choice saved on another system is kept but changes
// nothing, and NewLookSetting makes no row.
func (u *UI) CanChooseLook() bool { return u.systemsLook() != LookKvit }

// LookChoice is the look the reader chose, LookNotChosen until they have.
func (u *UI) LookChoice() LookChoice { return u.lookChoice }

// SetLookChoice draws the app's windows in the look the reader chose and
// saves the choice, which New reads at the next start. It wins over the look
// the app set with SetLook. LookNotChosen forgets the choice; a value that is
// none of the three is ignored.
func (u *UI) SetLookChoice(c LookChoice) {
	if c == u.lookChoice || !c.known() {
		return
	}
	u.lookChoice = c
	if u.Settings != nil {
		if c == LookNotChosen {
			u.Settings.Remove(keyLook)
		} else {
			u.Settings.SetValue(keyLook, string(c))
		}
	}
	u.applyLook()
}

func (c LookChoice) known() bool {
	return c == LookNotChosen || c == LookChoiceKvit || c == LookChoiceSystem
}

// readLookChoice takes the choice the settings file has. A value written by
// hand, or by a later version, that is no choice here counts as none.
func (u *UI) readLookChoice() {
	v, _ := u.Settings.Value(keyLook)
	words, _ := v.(string)
	if c := LookChoice(words); c.known() {
		u.lookChoice = c
	}
	u.applyLook()
}

// systemsLook is the look the reader can choose beside Kvit's own: the
// system's. With IgnoreDesktop it is the look that goes with the form, so a
// test and a screenshot have the same row on every machine.
func (u *UI) systemsLook() Look {
	if !u.ignoreDesktop {
		return SystemLook()
	}
	if u.form == FormMac {
		return LookMac
	}
	return LookWindows
}

// wantedLook is the look to draw in: the reader's choice where they have
// made one, and otherwise the app's.
func (u *UI) wantedLook() Look {
	if u.CanChooseLook() {
		switch u.lookChoice {
		case LookChoiceKvit:
			return LookKvit
		case LookChoiceSystem:
			return u.systemsLook()
		}
	}
	return u.appLook
}

// NewLookSetting returns the row an app's settings offer the choice of look
// with: Kvit's own or the system's, each named, with the look the app is
// drawn in now marked. Choosing one draws every window in it at once and
// saves the choice. It returns false where there is nothing to choose, on
// Linux, and the app then leaves the row out:
//
//	if row, ok := kvitui.NewLookSetting(ui); ok {
//		rows = append(rows, kvitui.FullWidth(row))
//	}
func NewLookSetting(ui *UI) (*SettingRow, bool) {
	if !ui.CanChooseLook() {
		return nil, false
	}
	looks := NewSegmented(ui, "",
		Option{Value: string(LookChoiceKvit), Label: LookKvit.String()},
		Option{Value: string(LookChoiceSystem), Label: ui.systemsLook().String()})
	looks.OnChoose = func(v string) { ui.SetLookChoice(LookChoice(v)) }
	// The row shows the look the windows are drawn in, whatever set it, and
	// the name of the system whose look it is.
	looks.SetLayout(syncing{Layout: looks.Layout(), sync: func() {
		system := ui.systemsLook()
		looks.segments[1].option.Label = system.String()
		switch ui.look {
		case LookKvit:
			looks.Current = string(LookChoiceKvit)
		case system:
			looks.Current = string(LookChoiceSystem)
		default:
			looks.Current = ""
		}
	}})
	return NewSettingRow(ui, "Look", "How buttons and windows are drawn.", looks), true
}
