package phone_test

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/exec"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/kvit-s/kvit-ui/kvitui/phone/phonetest"
)

// setUp presses Connect Tailscale and waits for it.
func setUp(t *testing.T, srv *phone.Server) error {
	t.Helper()
	done := make(chan error, 1)
	srv.SetUpTailscale(func(err error) { done <- err })
	return <-done
}

func portOf(t *testing.T, address string) string {
	t.Helper()
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatal(err)
	}
	return port
}

// serveCommands are the commands Tailscale was given to serve something.
func serveCommands(ts *phonetest.Tailscale) [][]string {
	var served [][]string
	for _, c := range ts.Commands() {
		if len(c) > 1 && c[0] == "serve" && c[1] == "--bg" {
			served = append(served, c)
		}
	}
	return served
}

// missingTailscale is a PC without Tailscale installed.
type missingTailscale struct{}

func (missingTailscale) Run(context.Context, ...string) ([]byte, error) { return nil, exec.ErrNotFound }

// signedOut is a PC whose Tailscale is not signed in.
type signedOut struct{}

func (signedOut) Run(_ context.Context, arguments ...string) ([]byte, error) {
	return []byte(`{"BackendState":"NeedsLogin","Self":{"DNSName":""}}`), nil
}

// The settings say what Tailscale lacks for the phone to reach the pages,
// and Set up has it pass the phone's requests to them at HTTPS's own port.
func TestTailscaleIsSetUpToPassThePhonesRequests(t *testing.T) {
	srv, ts := newServer(t, nil)
	if err := setUp(t, srv); err == nil || err.Error() != "Turn the pages on first" {
		t.Fatalf("set up with the pages off says %v", err)
	}
	ts.SetHTTPS(false)
	srv.SetOn(true)
	srv.RefreshTailscale()
	if got := srv.Status().Tailscale; got != phone.MissingHTTPS {
		t.Fatalf("with HTTPS certificates off the settings say %q", got)
	}
	ts.SetHTTPS(true)
	srv.RefreshTailscale()
	if got := srv.Status().Tailscale; got != phone.MissingServe {
		t.Fatalf("before it is set up the settings say %q", got)
	}
	if err := setUp(t, srv); err != nil {
		t.Fatal(err)
	}
	status := srv.Status()
	if status.Address != "https://"+phonetest.Name || status.Tailscale != "" {
		t.Fatalf("once set up the settings say %+v", status)
	}
	target := "http://127.0.0.1:" + portOf(t, srv.Addr())
	if served := serveCommands(ts); !reflect.DeepEqual(served, [][]string{{"serve", "--bg", target}}) {
		t.Fatalf("Tailscale was told %v", served)
	}
	ts.Serve("443", "http://127.0.0.1:9")
	srv.RefreshTailscale()
	if got := srv.Status().Tailscale; got != phone.MissingTaken {
		t.Fatalf("with something else served the settings say %q", got)
	}
	if err := setUp(t, srv); err == nil || err.Error() != phone.MissingTaken {
		t.Fatalf("set up over something else served says %v", err)
	}
	if ts.Served("443") != "http://127.0.0.1:9" {
		t.Fatal("set up replaced what Tailscale served")
	}
}

// An app given another HTTPS port, as kvit-hub is beside Kvit Works, is set
// up at that port, and its address has the port after the name; what
// another app serves at 443 is not in its way.
func TestTailscaleIsSetUpAtTheAppsPort(t *testing.T) {
	srv, ts := newServer(t, func(o *phone.Options) { o.HTTPSPort = 8443 })
	ts.Serve("443", "http://127.0.0.1:47310")
	srv.SetOn(true)
	srv.RefreshTailscale()
	if got := srv.Status().Tailscale; got != phone.MissingServe {
		t.Fatalf("before it is set up the settings say %q", got)
	}
	if err := setUp(t, srv); err != nil {
		t.Fatal(err)
	}
	target := "http://127.0.0.1:" + portOf(t, srv.Addr())
	if served := serveCommands(ts); !reflect.DeepEqual(served, [][]string{{"serve", "--bg", "--https=8443", target}}) {
		t.Fatalf("Tailscale was told %v", served)
	}
	if status := srv.Status(); status.Address != "https://"+phonetest.Name+":8443" || status.Tailscale != "" {
		t.Fatalf("once set up the settings say %+v", status)
	}
	if ts.Served("443") != "http://127.0.0.1:47310" {
		t.Fatal("the other app's pages are no longer served")
	}
}

// A PC without Tailscale, or signed out of it, says so.
func TestWhatTailscaleLacksIsSaid(t *testing.T) {
	srv, _ := newServer(t, func(o *phone.Options) { o.Tailscale = missingTailscale{} })
	srv.RefreshTailscale()
	if got := srv.Status().Tailscale; got != phone.MissingInstalled {
		t.Fatalf("without Tailscale the settings say %q", got)
	}
	srv, _ = newServer(t, func(o *phone.Options) { o.Tailscale = signedOut{} })
	srv.RefreshTailscale()
	if got := srv.Status().Tailscale; got != phone.MissingSignedIn {
		t.Fatalf("signed out the settings say %q", got)
	}
}

// The port the pages are listened on is the first free one of the app's,
// and is kept, so that what Tailscale passes requests to stays the same.
func TestThePortIsChosenOnceAndKept(t *testing.T) {
	// A port in use, then the range from it.
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	first, _ := strconv.Atoi(portOf(t, taken.Addr().String()))
	srv, _ := newServer(t, func(o *phone.Options) { o.Listen, o.FirstPort, o.LastPort = "", first, first+20 })
	srv.SetOn(true)
	port, _ := strconv.Atoi(portOf(t, srv.Addr()))
	if port <= first || port > first+20 {
		t.Fatalf("the pages are listened on %d, not after %d", port, first)
	}
	data, _ := os.ReadFile(optionsFile(t, srv))
	if !strings.Contains(string(data), `"port": `+strconv.Itoa(port)) {
		t.Fatalf("the port is not kept:\n%s", data)
	}
	if response, err := http.Get("http://" + srv.Addr() + "/manifest.webmanifest"); err != nil || response.StatusCode != 200 {
		t.Fatalf("the pages are not served there: %v", err)
	}
	srv.SetOn(false)
	if srv.Addr() != "" || srv.Status().Listening != "" {
		t.Fatal("the pages are still listened on")
	}
	srv.SetOn(true)
	if again, _ := strconv.Atoi(portOf(t, srv.Addr())); again != port {
		t.Fatalf("turned on again, the pages are listened on %d, not %d", again, port)
	}
}
