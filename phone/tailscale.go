package phone

// The phone reaches the pages through Tailscale on this PC: `tailscale
// serve` takes HTTPS requests at the PC's name on the owner's Tailscale
// network (https://aorus.tail585a76.ts.net, or with the app's HTTPS port
// after it, https://aorus.tail585a76.ts.net:8443), with a certificate
// Tailscale fetches and renews, and passes them to the pages on 127.0.0.1.
// The app's settings say what is missing for that, and set it up with one
// button.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Tailscale runs the tailscale command, each with its arguments, and
// answers what it wrote; os/exec's ErrNotFound when it is not installed.
type Tailscale interface {
	Run(ctx context.Context, arguments ...string) ([]byte, error)
}

// installedTailscale is the tailscale command installed on this PC.
type installedTailscale struct{}

func (installedTailscale) Run(ctx context.Context, arguments ...string) ([]byte, error) {
	program, err := tailscaleProgram()
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, program, arguments...)
	withoutWindow(cmd)
	return cmd.CombinedOutput()
}

// tailscaleProgram is the tailscale command: on the path, or where its
// Windows installer puts it, which is not on the path of a program started
// before it was installed.
func tailscaleProgram() (string, error) {
	if path, err := exec.LookPath("tailscale"); err == nil {
		return path, nil
	}
	if runtime.GOOS == "windows" {
		for _, root := range []string{os.Getenv("ProgramFiles"), `C:\Program Files`} {
			path := filepath.Join(root, "Tailscale", "tailscale.exe")
			if _, err := os.Stat(path); root != "" && err == nil {
				return path, nil
			}
		}
	}
	return "", exec.ErrNotFound
}

// tailscaleState is what was last read of Tailscale on this PC: the
// pages' address once Tailscale passes requests to them, what is missing
// for that, and the Tailscale account this PC is signed in as, the only one
// whose requests are taken.
type tailscaleState struct {
	address, missing, login string
	// name is the PC's name on the Tailscale network, without the final dot.
	name string
}

// What can be missing for the phone to reach the pages, as Status.Tailscale
// says it.
const (
	MissingInstalled = "Tailscale is not installed"
	MissingSignedIn  = "Tailscale is not signed in"
	MissingHTTPS     = "HTTPS certificates are off in Tailscale"
	MissingServe     = "Not set up in Tailscale"
	MissingTaken     = "Tailscale serves something else at this address"
	MissingRead      = "Tailscale did not answer"
)

// tailscaleWait is how long a tailscale command may take.
const tailscaleWait = 30 * time.Second

// tailscaleStatus is what `tailscale status --json` says that is read here.
type tailscaleStatus struct {
	BackendState string
	Self         struct {
		DNSName string
		UserID  int64
	}
	User        map[string]struct{ LoginName string }
	CertDomains []string
}

// serveStatus is what `tailscale serve status --json` says that is read
// here: for each name and port ("aorus.tail585a76.ts.net:443"), where each
// path's requests are passed.
type serveStatus struct {
	Web map[string]struct {
		Handlers map[string]struct{ Proxy string }
	}
}

// RefreshTailscale reads Tailscale's state again, as the pages are turned
// on and as the settings open. It waits for the tailscale command, so a
// caller on the interface's thread runs it on a goroutine of its own.
func (s *Server) RefreshTailscale() {
	s.mu.Lock()
	s.tailscaleBegun++
	read := s.tailscaleBegun
	s.mu.Unlock()
	state := s.readTailscale()
	s.mu.Lock()
	// Reads overlap: turning the pages on starts one, and a set-up made before
	// it answers starts another. An answer older than the one held is from
	// before what changed since, and would say Tailscale is not set up.
	if read < s.tailscaleKept {
		s.mu.Unlock()
		return
	}
	s.tailscaleKept = read
	changed := state != s.tailscale
	s.tailscale = state
	s.mu.Unlock()
	if changed {
		s.opts.Changed()
	}
}

// readTailscale is Tailscale's state, read with its status and its serve
// status.
func (s *Server) readTailscale() tailscaleState {
	ctx, cancel := context.WithTimeout(context.Background(), tailscaleWait)
	defer cancel()
	output, err := s.opts.Tailscale.Run(ctx, "status", "--json")
	if errors.Is(err, exec.ErrNotFound) {
		return tailscaleState{missing: MissingInstalled}
	}
	var status tailscaleStatus
	if parseErr := json.Unmarshal(output, &status); parseErr != nil {
		s.logf("tailscale status: %v %s", err, strings.TrimSpace(string(output)))
		return tailscaleState{missing: MissingRead}
	}
	state := tailscaleState{name: strings.TrimSuffix(status.Self.DNSName, ".")}
	state.login = status.User[strconv.FormatInt(status.Self.UserID, 10)].LoginName
	switch {
	case status.BackendState != "Running" || state.name == "":
		state.missing = MissingSignedIn
		return state
	case len(status.CertDomains) == 0:
		state.missing = MissingHTTPS
		return state
	}
	output, err = s.opts.Tailscale.Run(ctx, "serve", "status", "--json")
	var serve serveStatus
	parseErr := json.Unmarshal(output, &serve)
	if err != nil || parseErr != nil {
		s.logf("tailscale serve status: %v %s", err, strings.TrimSpace(string(output)))
		state.missing = MissingRead
		return state
	}
	switch proxy := strings.TrimSuffix(serve.Web[state.name+":"+strconv.Itoa(s.opts.HTTPSPort)].Handlers["/"].Proxy, "/"); {
	case proxy == "":
		state.missing = MissingServe
	case proxy != s.target():
		state.missing = MissingTaken
	default:
		state.address = s.addressAt(state.name)
	}
	return state
}

// addressAt is where the phone opens the pages on the PC named name: its
// HTTPS address, with the port after the name unless it is HTTPS's own.
func (s *Server) addressAt(name string) string {
	return "https://" + hostAt(name, s.opts.HTTPSPort)
}

// hostAt is name with port after it, as a browser writes a host, which
// leaves out HTTPS's own port.
func hostAt(name string, port int) string {
	if port == 443 {
		return name
	}
	return name + ":" + strconv.Itoa(port)
}

// target is the address Tailscale passes the phone's requests to.
func (s *Server) target() string {
	return "http://127.0.0.1:" + portOf(s.Addr())
}

// SetUpTailscale has Tailscale pass the phone's requests to the pages
// (`tailscale serve --bg http://127.0.0.1:<port>`, with `--https=<port>`
// for a port other than 443), and says why it could not; on a goroutine of
// its own, done called on it. It replaces nothing Tailscale already serves
// at the pages' address.
func (s *Server) SetUpTailscale(done func(error)) {
	go func() {
		err := s.setUpTailscale()
		s.RefreshTailscale()
		done(err)
	}()
}

func (s *Server) setUpTailscale() error {
	if s.Addr() == "" {
		return errors.New("Turn the pages on first")
	}
	state := s.readTailscale()
	switch state.missing {
	case MissingServe:
	case "":
		return nil
	default:
		return errors.New(state.missing)
	}
	ctx, cancel := context.WithTimeout(context.Background(), tailscaleWait)
	defer cancel()
	arguments := []string{"serve", "--bg"}
	if s.opts.HTTPSPort != 443 {
		arguments = append(arguments, "--https="+strconv.Itoa(s.opts.HTTPSPort))
	}
	output, err := s.opts.Tailscale.Run(ctx, append(arguments, s.target())...)
	if err != nil {
		words := strings.TrimSpace(string(output))
		s.logf("tailscale serve: %v %s", err, words)
		if words == "" {
			words = err.Error()
		}
		return errors.New("Tailscale refused: " + firstLine(words))
	}
	return nil
}

func firstLine(words string) string {
	line, _, _ := strings.Cut(words, "\n")
	return strings.TrimSpace(line)
}

// tailscaleLogin is the Tailscale account this PC is signed in as, "" when
// it is not known.
func (s *Server) tailscaleLogin() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tailscale.login
}

// tailscaleName is the PC's name on the Tailscale network, "" when it is
// not known.
func (s *Server) tailscaleName() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tailscale.name
}
