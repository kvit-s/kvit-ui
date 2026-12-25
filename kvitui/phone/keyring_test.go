//go:build linux

package phone_test

import (
	"bufio"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/kvit-s/kvit-ui/kvitui/phone/phonetest"
)

// lockedKeyring stands in for a desktop's keyring that waits for its
// password: what it is asked is answered once the test is over.
type lockedKeyring struct{ over chan struct{} }

func (k lockedKeyring) LookupObject(dbus.ObjectPath) (dbus.ServerObject, bool) {
	<-k.over
	return nil, false
}

// Headless Chrome opens pages, with their cookies, on a desktop whose keyring
// is locked. It asked the keyring for a key before it set the first cookie,
// and each test ended with "headless Chrome did not answer".
func TestAPageIsVisitedWhileTheKeyringIsLocked(t *testing.T) {
	c := newPC(t, nil)
	c.conversation(t, func() talk { return talk{} }, phone.Page{}, nil)
	daemon, err := exec.LookPath("dbus-daemon")
	if err != nil {
		t.Skip("no dbus-daemon")
	}
	// Without an address its socket is in /tmp and stays there.
	bus := exec.Command(daemon, "--session", "--nofork", "--nopidfile", "--print-address", "--address=unix:dir="+os.TempDir())
	said, err := bus.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = bus.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { bus.Process.Kill(); bus.Wait() })
	address, err := bufio.NewReader(said).ReadString('\n')
	if err != nil {
		t.Skipf("dbus-daemon does not run here: %v", err)
	}
	address = strings.TrimSpace(address)
	over := make(chan struct{})
	keyring, err := dbus.Connect(address, dbus.WithHandler(lockedKeyring{over}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { close(over); keyring.Close() })
	if _, err = keyring.RequestName("org.freedesktop.secrets", dbus.NameFlagDoNotQueue); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", address)
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	tab := c.visit(t, "/c/1", "")
	tab.Until("document.querySelector('h1').textContent", "Map layout")
	if !strings.Contains(phonetest.Browse(t, c.base+"/pair"), "Pair this phone") {
		t.Error("the pairing page was not drawn")
	}
}
