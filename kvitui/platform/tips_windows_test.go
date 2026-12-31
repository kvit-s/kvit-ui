package platform

import (
	"testing"
	"time"
)

// Windows answers both times, whatever they are set to.
func TestWindowsSaysItsTooltipTimes(t *testing.T) {
	hover, ok := HoverTime()
	if !ok || hover < 10*time.Millisecond || hover > 10*time.Second {
		t.Errorf("the hover time is %v, %v", hover, ok)
	}
	message, ok := MessageDuration()
	if !ok || message < time.Second || message > 10*time.Minute {
		t.Errorf("the message duration is %v, %v", message, ok)
	}
	t.Logf("hover %v, messages %v", hover, message)
}
