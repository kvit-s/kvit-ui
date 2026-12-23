package phonetest

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

// Tab is a page open in headless Chrome at an iPhone's size, in real time:
// where Browse answers what a page comes to by itself, a test presses,
// types in, reloads and leaves a Tab, and asks it what it shows.
type Tab struct {
	t       testing.TB
	session string
	to      io.Writer
	mu      sync.Mutex
	last    int
	waiting map[int]chan answer
	loaded  chan struct{}
}

type answer struct {
	Result json.RawMessage
	Error  *struct{ Message string }
}

// tabWait is how long a Tab waits for what a test asks of it.
const tabWait = 15 * time.Second

// Visit opens address in headless Chrome (HeadlessShell; the test is
// skipped without one), with the cookies given, once before has run in it:
// a script every page of the tab runs ahead of its own, such as one that has
// the pages' timers run faster, "" for none.
func Visit(t testing.TB, address, before string, cookies ...*http.Cookie) *Tab {
	t.Helper()
	shell := HeadlessShell(t)
	profile, err := os.MkdirTemp("", "kvit-phonetest-")
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command(shell, "--headless", "--disable-gpu", "--no-sandbox", "--hide-scrollbars",
		"--remote-debugging-pipe", "--user-data-dir="+profile)
	// Chrome reads what it is asked from file 3 and answers on file 4.
	asks, to, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	from, answers, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	command.ExtraFiles = []*os.File{asks, answers}
	if err = command.Start(); err != nil {
		t.Fatal(err)
	}
	asks.Close()
	answers.Close()
	tab := &Tab{t: t, to: to, waiting: map[int]chan answer{}, loaded: make(chan struct{}, 64)}
	go tab.listen(from)
	t.Cleanup(func() {
		tab.close(command)
		to.Close()
		from.Close()
		// Chrome's other processes may write to the profile for a moment
		// after the first has ended. One left behind is no fault of a test's.
		for range 50 {
			if err := os.RemoveAll(profile); err == nil {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Logf("Chrome's profile %s was left behind", profile)
	})

	var target struct{ TargetID string }
	tab.ask("Target.createTarget", map[string]any{"url": "about:blank"}, &target)
	var attached struct{ SessionID string }
	tab.ask("Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, &attached)
	tab.session = attached.SessionID
	tab.ask("Page.enable", nil, nil)
	tab.ask("Emulation.setDeviceMetricsOverride", map[string]any{"width": ScreenWide, "height": ScreenTall,
		"deviceScaleFactor": ScreenScale, "mobile": true}, nil)
	tab.ask("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": before}, nil)
	for _, c := range cookies {
		tab.ask("Network.setCookie", map[string]any{"name": c.Name, "value": c.Value, "url": address}, nil)
	}
	tab.Go(address)
	return tab
}

// listen hands on what Chrome answers, and notes each page loaded.
func (tab *Tab) listen(from io.Reader) {
	lines := bufio.NewReader(from)
	for {
		message, err := lines.ReadBytes(0)
		if err != nil {
			return
		}
		var said struct {
			ID     int
			Method string
			answer
		}
		if json.Unmarshal(message[:len(message)-1], &said) != nil {
			continue
		}
		if said.Method == "Page.loadEventFired" {
			select {
			case tab.loaded <- struct{}{}:
			default:
			}
		}
		tab.mu.Lock()
		waits := tab.waiting[said.ID]
		delete(tab.waiting, said.ID)
		tab.mu.Unlock()
		if waits != nil {
			waits <- said.answer
		}
	}
}

// ask has Chrome do something of its debugging protocol, and reads its
// answer into result, nil for none.
func (tab *Tab) ask(method string, parameters map[string]any, result any) {
	tab.t.Helper()
	if err := tab.try(method, parameters, result); err != nil {
		tab.t.Fatal(err)
	}
}

// try is ask, answering what went wrong, as a script does whose page was
// left before it ended.
func (tab *Tab) try(method string, parameters map[string]any, result any) error {
	if parameters == nil {
		parameters = map[string]any{}
	}
	waits := make(chan answer, 1)
	tab.mu.Lock()
	tab.last++
	message, err := json.Marshal(struct {
		ID        int            `json:"id"`
		Method    string         `json:"method"`
		Params    map[string]any `json:"params"`
		SessionID string         `json:"sessionId,omitempty"`
	}{tab.last, method, parameters, tab.session})
	tab.waiting[tab.last] = waits
	if err == nil {
		_, err = tab.to.Write(append(message, 0))
	}
	tab.mu.Unlock()
	if err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	select {
	case got := <-waits:
		if got.Error != nil {
			return fmt.Errorf("%s: %s", method, got.Error.Message)
		}
		if result != nil {
			return json.Unmarshal(got.Result, result)
		}
		return nil
	case <-time.After(tabWait):
		return fmt.Errorf("%s: headless Chrome did not answer", method)
	}
}

// close has Chrome end by itself, with its other processes, and ends it when
// it has not after a while.
func (tab *Tab) close(command *exec.Cmd) {
	ended := make(chan struct{})
	go func() {
		command.Wait()
		close(ended)
	}()
	tab.mu.Lock()
	tab.last++
	fmt.Fprintf(tab.to, `{"id":%d,"method":"Browser.close"}`+"\x00", tab.last)
	tab.mu.Unlock()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		command.Process.Kill()
		<-ended
	}
}

// Leaves does something that has the tab load a page, and waits until that
// page is loaded.
func (tab *Tab) Leaves(what func()) {
	tab.t.Helper()
	for len(tab.loaded) > 0 {
		<-tab.loaded
	}
	what()
	select {
	case <-tab.loaded:
	case <-time.After(tabWait):
		tab.t.Fatalf("no page was loaded; the tab shows %s", tab.Eval("location.href + ' ' + document.body.innerText"))
	}
}

// Go opens an address in the tab.
func (tab *Tab) Go(address string) {
	tab.t.Helper()
	tab.Leaves(func() { tab.ask("Page.navigate", map[string]any{"url": address}, nil) })
}

// Reload loads the page again, as its own script does.
func (tab *Tab) Reload() {
	tab.t.Helper()
	tab.Leaves(func() { tab.Eval("void setTimeout(() => location.reload())") })
}

// Eval is what a script answers in the page, waiting for it where it is a
// promise: words as they are, anything else as JSON.
func (tab *Tab) Eval(script string) string {
	tab.t.Helper()
	got, err := tab.eval(script)
	if err != nil {
		tab.t.Fatal(err)
	}
	return got
}

func (tab *Tab) eval(script string) (string, error) {
	var got struct {
		Result struct {
			Value json.RawMessage
		}
		ExceptionDetails *struct {
			Text      string
			Exception struct{ Description string }
		}
	}
	err := tab.try("Runtime.evaluate", map[string]any{"expression": script, "awaitPromise": true, "returnByValue": true}, &got)
	if err != nil {
		return "", err
	}
	if e := got.ExceptionDetails; e != nil {
		return "", fmt.Errorf("%s\n%s %s", script, e.Text, e.Exception.Description)
	}
	var words string
	if json.Unmarshal(got.Result.Value, &words) == nil {
		return words, nil
	}
	return string(got.Result.Value), nil
}

// Until waits for a script to answer want in the page, through any page the
// tab loads meanwhile, and fails the test when it does not.
func (tab *Tab) Until(script, want string) {
	tab.t.Helper()
	var got string
	var err error
	for until := time.Now().Add(tabWait); time.Now().Before(until); time.Sleep(20 * time.Millisecond) {
		if got, err = tab.eval(script); err == nil && got == want {
			return
		}
	}
	tab.t.Fatalf("%s is %q, want %q (%v)", script, got, want, err)
}

// Type types words into the field a selector finds, after what it holds, as
// the phone's keyboard does.
func (tab *Tab) Type(selector, words string) {
	tab.t.Helper()
	tab.Eval(fmt.Sprintf("void document.querySelector(%s).focus()", quoted(selector)))
	tab.ask("Input.insertText", map[string]any{"text": words}, nil)
}

// Press presses what a selector finds.
func (tab *Tab) Press(selector string) {
	tab.t.Helper()
	tab.Eval(fmt.Sprintf("void setTimeout(() => document.querySelector(%s).click())", quoted(selector)))
}

// quoted is words as a script writes them.
func quoted(words string) string {
	b, _ := json.Marshal(words)
	return strings.ReplaceAll(string(b), "</", `<\/`)
}
