// Package platform reports what the desktop says about appearance: dark or
// light, high contrast, reduced motion, and the accent colour. Each answer is false where the
// desktop gives none, which is the safe direction: a person who has turned
// neither on sees no change, and the application's own settings stay in
// charge. Nothing here is ever written back to the desktop.
package platform

import (
	"context"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Appearance is the desktop's current answers. It implements
// tokens.Appearance, and announces changes to anything connected with
// OnChanged once Refresh finds one.
type Appearance struct {
	mu        sync.Mutex
	dark      bool
	high      bool
	reduced   bool
	available bool
	accent    Accent
	listeners []func()
}

// NewAppearance reads the desktop once.
func NewAppearance() *Appearance {
	a := &Appearance{}
	a.dark, a.high, a.reduced, a.available = readPlatform()
	a.accent = readAccent()
	return a
}

// Accent is the accent colour the desktop is set to, which a system look
// fills its controls with.
func (a *Appearance) Accent() Accent { a.mu.Lock(); defer a.mu.Unlock(); return a.accent }

// SetAccent forces the accent colour, for tests and for drawing pictures
// that do not depend on the machine they are drawn on: Accent{} is the
// system's default blue.
func (a *Appearance) SetAccent(accent Accent) {
	a.mu.Lock()
	changed := accent != a.accent
	a.accent = accent
	fns := append([]func(){}, a.listeners...)
	a.mu.Unlock()
	if changed {
		notify(fns)
	}
}

// notify calls the listeners that are still connected.
func notify(fns []func()) {
	for _, fn := range fns {
		if fn != nil {
			fn()
		}
	}
}

// DarkMode reports whether the desktop prefers dark.
func (a *Appearance) DarkMode() bool { a.mu.Lock(); defer a.mu.Unlock(); return a.dark }

// HighContrast reports whether the desktop is in a high-contrast mode.
func (a *Appearance) HighContrast() bool { a.mu.Lock(); defer a.mu.Unlock(); return a.high }

// ReducedMotion reports whether the desktop asks applications to still their
// animations.
func (a *Appearance) ReducedMotion() bool { a.mu.Lock(); defer a.mu.Unlock(); return a.reduced }

// Available reports whether this platform answers at all, so a "follow the
// system" choice can say when there is nothing to follow.
func (a *Appearance) Available() bool { a.mu.Lock(); defer a.mu.Unlock(); return a.available }

// OnChanged calls fn after Refresh finds any answer changed.
func (a *Appearance) OnChanged(fn func()) (disconnect func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.listeners = append(a.listeners, fn)
	i := len(a.listeners) - 1
	return func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.listeners[i] = nil
	}
}

// Refresh reads the desktop again and notifies if anything moved. Call it
// when the desktop announces a change (unison's theme-changed callback does),
// and when a settings dialog opens.
func (a *Appearance) Refresh() {
	dark, high, reduced, available := readPlatform()
	accent := readAccent()
	a.mu.Lock()
	changed := dark != a.dark || high != a.high || reduced != a.reduced || accent != a.accent
	a.dark, a.high, a.reduced, a.available, a.accent = dark, high, reduced, available, accent
	fns := append([]func(){}, a.listeners...)
	a.mu.Unlock()
	if changed {
		notify(fns)
	}
}

// Set forces the three answers about dark mode, high contrast and motion, for
// tests: no machine running them has high contrast turned on, and what
// matters is on this side of the platform.
func (a *Appearance) Set(dark, highContrast, reducedMotion bool) {
	a.mu.Lock()
	changed := dark != a.dark || highContrast != a.high || reducedMotion != a.reduced
	a.dark, a.high, a.reduced, a.available = dark, highContrast, reducedMotion, true
	fns := append([]func(){}, a.listeners...)
	a.mu.Unlock()
	if changed {
		for _, fn := range fns {
			if fn != nil {
				fn()
			}
		}
	}
}

// commandOutput runs a short command and returns its trimmed output, or ""
// if it is missing, slow or fails. The timeout makes it safe at startup: a
// desktop without the tool answers by not having it, and one with a wedged
// settings daemon by timing out rather than hanging the application.
func commandOutput(name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
