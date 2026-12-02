package platform

import "time"

// Idle is how long the person has given this computer no keyboard or mouse
// input, and whether that can be told. An app uses it to hold back a
// notification to the person's phone while they are at the desk. It is read
// on Windows (GetLastInputInfo, for the person's own session); every other
// system answers false, and an app then takes the person to be away.
func Idle() (time.Duration, bool) { return idle() }
