package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/platform"
	"github.com/richardwilkes/unison"
)

// Notify posts a notification through the tray, unless one of the app's
// windows is in front: the reader is looking at the app, and a notification
// would only interrupt what they are doing (MSG-10). An urgent one is posted
// all the same, since a window in front does not say that anybody is at the
// screen. It reports whether it posted. A notification is for something that
// happened in the background, never the result of what the reader just did.
func (u *UI) Notify(t *platform.Tray, n platform.Notification) bool {
	if t == nil {
		return false
	}
	if w := unison.ActiveWindow(); !n.Urgent && w != nil && u.windows[w] != nil {
		return false
	}
	return t.Post(n)
}
