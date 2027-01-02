package platform

// What an urgent notification says to Windows: the toast's XML, and the tag
// it is withdrawn by. Showing it is toast_windows.go's.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"strings"
)

// toastXML is an urgent notification as a toast, with the picture in the file
// at a path, or none for "". The path is given as it is: written as a file:///
// address, with its letters escaped as an address has them, Windows 11 leaves
// out a picture whose path has any outside ASCII, as a person's folder may.
//
// The "reminder" scenario is what keeps it on the screen until it is closed
// or clicked, and Windows ignores the scenario unless the toast has a button.
// The button is Windows' own Dismiss, which closes the toast without telling
// the app, and with no words of its own gets Windows' in the reader's
// language. The other scenario that comes near, "urgent", asks to be let
// through Do Not Disturb and does not keep the toast on the screen.
//
// https://learn.microsoft.com/windows/apps/develop/notifications/app-notifications/app-notifications-content
func toastXML(n Notification, picture string) string {
	var b strings.Builder
	b.WriteString(`<toast scenario="reminder"><visual><binding template="ToastGeneric">`)
	if picture != "" {
		b.WriteString(`<image placement="appLogoOverride" src="`)
		_ = xml.EscapeText(&b, []byte(picture))
		b.WriteString(`"/>`)
	}
	for _, text := range []string{n.Title, n.Message} {
		if text == "" {
			continue
		}
		b.WriteString("<text>")
		// It escapes what XML reserves and replaces what XML cannot hold; a
		// strings.Builder returns no error.
		_ = xml.EscapeText(&b, []byte(text))
		b.WriteString("</text>")
	}
	b.WriteString(`</binding></visual><audio src="ms-winsoundevent:Notification.Reminder"/>` +
		`<actions><action activationType="system" arguments="dismiss" content=""/></actions></toast>`)
	return b.String()
}

// toastTag is the name Windows knows the notification with an ID by, which
// may have at most 64 characters where an ID may have any number. It is the
// same in every run of the app, so one posted before a restart can be
// withdrawn after it.
func toastTag(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:16])
}
