package platform

import "time"

// HoverTime is how long the pointer rests on something before the desktop
// takes it as pointed at, and whether the desktop says. It is Windows' mouse
// hover time (SPI_GETMOUSEHOVERTIME, 0.4 seconds unless changed); every other
// system answers false.
func HoverTime() (time.Duration, bool) { return hoverTime() }

// MessageDuration is how long the desktop shows a message that goes away by
// itself, and whether the desktop says. It is Windows' "Dismiss notifications
// after this amount of time" (Settings, Accessibility, Visual effects;
// SPI_GETMESSAGEDURATION, 5 seconds unless changed), which a reader who needs
// longer raises; every other system answers false.
func MessageDuration() (time.Duration, bool) { return messageDuration() }
