package orchusecases

import (
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"webview_gui/domain"
	"webview_gui/features"
)

// captureExit replaces exitProcess for one test and returns the codes passed to it.
func captureExit(t *testing.T) chan int {
	t.Helper()
	codes := make(chan int, 4)
	old := exitProcess
	exitProcess = func(code int) { codes <- code }
	t.Cleanup(func() { exitProcess = old })
	return codes
}

func overlayFile(t *testing.T, body string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "overlay_*.html")
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(body)
	f.Close()
	return f.Name()
}

// ---- F12: cleanup ----

// vhco:test run_modes.cleanup -- steps run once, newest first, however often Run is called (F12, T-B12)
func TestCleanup_RunsOnceNewestFirst(t *testing.T) {
	c := MakeCleanup()
	var got []string
	c.Add(func() { got = append(got, "bridge") })
	c.Add(func() { got = append(got, "proxy") })
	c.Run()
	c.Run()
	if strings.Join(got, ",") != "proxy,bridge" {
		t.Errorf("steps = %v, want [proxy bridge]", got)
	}
}

// vhco:test run_modes.cleanup -- server, url and proxy modes close the bridge after the window's Run returns (F12, T-B12)
func TestRunModes_CleanupAfterRun(t *testing.T) {
	modes := map[string]func(features.Windowing, features.StaticServer, func(features.WindowHandle, *domain.AppConfig) error, Cleanup) func(*domain.AppConfig){
		"server": MakeRunServerMode,
		"url": func(w features.Windowing, _ features.StaticServer, i func(features.WindowHandle, *domain.AppConfig) error, c Cleanup) func(*domain.AppConfig) {
			return MakeRunURLMode(w, i, c)
		},
		"proxy": MakeRunProxyMode,
	}
	for name, mk := range modes {
		r := &runRecorder{}
		closedAfterRun := false
		c := MakeCleanup()
		c.Add(func() { closedAfterRun = r.runCalled })
		mk(fakeWinForMode(r, "h1"), fakeSrvForMode(r, 18090), fakeInitWindow(r), c)(
			&domain.AppConfig{HTML: "<html/>", URL: "https://x.test", ProxyTarget: "http://127.0.0.1:19997"})
		if !closedAfterRun {
			t.Errorf("%s: bridge not closed after Run", name)
		}
	}
}

// ---- F14: browser mode ----

// vhco:test run_modes.browser -- navigates to url, runs initWindow, injects the overlay with Init wrapped for DOMContentLoaded (F14, T-B14)
func TestRunBrowserMode_NavigatesAndInits(t *testing.T) {
	r := &runRecorder{}
	cfg := &domain.AppConfig{URL: "https://example.com", InjectHTMLPath: overlayFile(t, "<div>INJECTED</div>")}
	MakeRunBrowserMode(fakeWinForMode(r, "h1"), fakeInitWindow(r), MakeCleanup())(cfg)

	if len(r.navigateURLs) != 1 || r.navigateURLs[0] != "https://example.com" {
		t.Errorf("navigate = %v, want [https://example.com]", r.navigateURLs)
	}
	if !r.initCalled || r.initCfg != cfg {
		t.Error("initWindow not called with the config")
	}
	if len(r.evalJS) != 0 {
		t.Errorf("overlay must not be Eval'd into the blank page: %v", r.evalJS)
	}
	all := strings.Join(r.initJS, "\n")
	if !strings.Contains(all, "INJECTED") || !strings.Contains(all, "DOMContentLoaded") {
		t.Errorf("Init scripts lack the DOM-ready overlay: %q", all)
	}
	if !r.runCalled {
		t.Error("win.Run not called")
	}
}

// vhco:test run_modes.browser -- without url the proxy_target is opened (F14, T-B14)
func TestRunBrowserMode_FallsBackToProxyTarget(t *testing.T) {
	r := &runRecorder{}
	cfg := &domain.AppConfig{ProxyTarget: "http://127.0.0.1:5173", InjectHTMLPath: overlayFile(t, "<div/>")}
	MakeRunBrowserMode(fakeWinForMode(r, "h1"), fakeInitWindow(r), MakeCleanup())(cfg)
	if len(r.navigateURLs) != 1 || r.navigateURLs[0] != "http://127.0.0.1:5173" {
		t.Errorf("navigate = %v", r.navigateURLs)
	}
}

// vhco:test run_modes.browser -- with neither url nor proxy_target it fails with exit 1 instead of a blank window (F14, T-B14)
func TestRunBrowserMode_NoTargetFails(t *testing.T) {
	codes := captureExit(t)
	r := &runRecorder{}
	MakeRunBrowserMode(fakeWinForMode(r, "h1"), fakeInitWindow(r), MakeCleanup())(
		&domain.AppConfig{InjectHTMLPath: overlayFile(t, "<div/>")})
	if code := <-codes; code != 1 || r.newCalls != 0 {
		t.Errorf("exit = %d, windows = %d; want 1 and 0", code, r.newCalls)
	}
}

// ---- F20: server failure ----

// vhco:test run_modes.server_fail -- a listen failure closes the window via win.Close (not Destroy), runs cleanup and exits 1 (F20, T-B20)
func TestRunServerMode_ListenFailure(t *testing.T) {
	codes := captureExit(t)
	r := &runRecorder{}
	cleaned := false
	c := MakeCleanup()
	c.Add(func() { cleaned = true })
	MakeRunServerMode(fakeWinForMode(r, "h1"), fakeSrvForMode(r, 18091), fakeInitWindow(r), c)(&domain.AppConfig{HTML: "<html/>"})
	destroys := r.destroyCalled

	r.onFail() // the server goroutine fails
	if code := <-codes; code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	if r.closeCalls != 1 || r.destroyCalled != destroys || !cleaned {
		t.Errorf("close=%d destroyDelta=%d cleaned=%v; want 1, 0, true", r.closeCalls, r.destroyCalled-destroys, cleaned)
	}
}

// vhco:test run_modes.server_fail -- a failure before the window exists only exits (F20, T-B20)
func TestOnServerFail_BeforeWindow(t *testing.T) {
	codes := captureExit(t)
	r := &runRecorder{}
	onServerFail(fakeWinForMode(r, nil), &windowSlot{}, MakeCleanup(), ":1")()
	if code := <-codes; code != 1 || r.closeCalls != 0 {
		t.Errorf("exit=%d close=%d, want 1 and 0", code, r.closeCalls)
	}
}

// ---- F16 / F17: controlled mode ----

// ctlWin is a fake multi-window Windowing: Run blocks until the test ends it,
// and Close does NOT end Run (a native close may not return from Run).
type ctlWin struct {
	mu       sync.Mutex
	n        int
	runs     map[string]chan struct{}
	hooks    map[string]func()
	closes   map[string]int
	destroys map[string]int
	navs     []string
}

func newCtlWin() *ctlWin {
	return &ctlWin{runs: map[string]chan struct{}{}, hooks: map[string]func(){}, closes: map[string]int{}, destroys: map[string]int{}}
}

func (c *ctlWin) count(m map[string]int, h string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return m[h]
}

func (c *ctlWin) hook(h string) func() {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hooks[h]
}

func (c *ctlWin) endRun(h string) {
	c.mu.Lock()
	ch := c.runs[h]
	c.mu.Unlock()
	close(ch)
}

func (c *ctlWin) windowing() features.Windowing {
	return features.Windowing{
		New: func(string, *domain.WindowSize, bool) (features.WindowHandle, error) {
			c.mu.Lock()
			defer c.mu.Unlock()
			c.n++
			h := "h" + string(rune('0'+c.n))
			c.runs[h] = make(chan struct{})
			return h, nil
		},
		Run: func(h features.WindowHandle) {
			c.mu.Lock()
			ch := c.runs[h.(string)]
			c.mu.Unlock()
			<-ch
		},
		Destroy: func(h features.WindowHandle) {
			c.mu.Lock()
			c.destroys[h.(string)]++
			c.mu.Unlock()
		},
		Close: func(h features.WindowHandle) {
			c.mu.Lock()
			c.closes[h.(string)]++
			c.mu.Unlock()
		},
		InterceptClose: func(h features.WindowHandle, onRequest func()) error {
			c.mu.Lock()
			c.hooks[h.(string)] = onRequest
			c.mu.Unlock()
			return nil
		},
		Navigate: func(h features.WindowHandle, url string) {
			c.mu.Lock()
			c.navs = append(c.navs, url)
			c.mu.Unlock()
		},
		Eval:      func(features.WindowHandle, string) {},
		Bind:      func(features.WindowHandle, string, any) error { return nil },
		Init:      func(features.WindowHandle, string) {},
		SetTitle:  func(features.WindowHandle, string) {},
		SendEvent: func(features.WindowHandle, string, any) {},
	}
}

// startControlled runs controlled mode in the background and returns its executor.
func startControlled(t *testing.T, w *ctlWin, sink features.WindowEventSink) features.WindowCommandExecutor {
	t.Helper()
	got := make(chan features.WindowCommandExecutor, 1)
	ctrl := features.ControlledMode{
		Events: sink,
		StartManagementSocket: func(_ string, exec features.WindowCommandExecutor) error {
			got <- exec
			return nil
		},
	}
	go MakeRunControlledMode(w.windowing(), ctrl, MakeCleanup())(&domain.AppConfig{})
	select {
	case ex := <-got:
		return ex
	case <-time.After(2 * time.Second):
		t.Fatal("control socket not started")
	}
	return features.WindowCommandExecutor{}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal(what)
}

// vhco:test controlled.window_commands -- create, navigate and eval a window; unknown ids get "window not found"
func TestRunControlledMode_Executor_CreateNavigateEval(t *testing.T) {
	w := newCtlWin()
	ex := startControlled(t, w, newFakeSink().sink())
	id, err := ex.CreateWindow("Test", "https://example.com", 800, 600, false)
	if err != nil || id != "win1" {
		t.Fatalf("CreateWindow = %q, %v", id, err)
	}
	if err := ex.NavigateWindow(id, "https://other.com"); err != nil {
		t.Errorf("NavigateWindow: %v", err)
	}
	if err := ex.EvalWindow(id, "1+1"); err != nil {
		t.Errorf("EvalWindow: %v", err)
	}
	if err := ex.DestroyWindow("nonexistent"); err == nil || err.Error() != `window "nonexistent" not found` {
		t.Errorf("unknown id: err = %v", err)
	}
	w.endRun("h1")
}

// vhco:test controlled.window_commands -- close uses win.Close; only the window goroutine calls Destroy, once, after Run returns (F16, T-B16)
func TestRunControlledMode_CloseDoesNotDestroy(t *testing.T) {
	w := newCtlWin()
	ex := startControlled(t, w, newFakeSink().sink())
	id, _ := ex.CreateWindow("A", "", 0, 0, false)

	if err := ex.DestroyWindow(id); err != nil {
		t.Fatal(err)
	}
	if w.count(w.closes, "h1") != 1 || w.count(w.destroys, "h1") != 0 {
		t.Fatalf("close=%d destroy=%d while Run is active; want 1 and 0", w.count(w.closes, "h1"), w.count(w.destroys, "h1"))
	}
	w.endRun("h1")
	eventually(t, "Destroy not called after Run returned", func() bool { return w.count(w.destroys, "h1") == 1 })
	time.Sleep(20 * time.Millisecond)
	if n := w.count(w.destroys, "h1"); n != 1 {
		t.Errorf("Destroy called %d times, want 1", n)
	}
}

// vhco:test controlled.window_commands -- a window closed by the user leaves the registry even if Run has not returned; commands on it fail (F17, T-B17)
func TestRunControlledMode_UserCloseForgetsWindow(t *testing.T) {
	w := newCtlWin()
	ex := startControlled(t, w, newFakeSink().sink())
	id, _ := ex.CreateWindow("A", "", 0, 0, false)
	hook := w.hook("h1")
	if hook == nil {
		t.Fatal("no close hook installed on a window without window_events")
	}
	hook() // user clicks the close button
	if w.count(w.closes, "h1") != 1 {
		t.Errorf("close button did not close the window")
	}
	want := `window "win1" not found`
	for name, err := range map[string]error{
		"navigate": ex.NavigateWindow(id, "https://x"),
		"eval":     ex.EvalWindow(id, "1"),
		"close":    ex.DestroyWindow(id),
	} {
		if err == nil || err.Error() != want {
			t.Errorf("%s after close: err = %v, want %s", name, err, want)
		}
	}
	w.endRun("h1")
}

// vhco:test controlled.window_commands -- a window_events window leaves the registry when window:closed is sent (F17, T-B17)
func TestRunControlledMode_EventsWindowForgottenOnClose(t *testing.T) {
	w := newCtlWin()
	s := newFakeSink()
	ex := startControlled(t, w, s.sink())
	id, _ := ex.CreateWindow("A", "", 0, 0, true)
	if err := ex.DestroyWindow(id); err != nil {
		t.Fatal(err)
	}
	if got := s.notifications(); len(got) != 1 || got[0] != "window:closed@win1" {
		t.Errorf("notified = %v", got)
	}
	if err := ex.EvalWindow(id, "1"); err == nil {
		t.Error("eval on a closed window succeeded")
	}
	w.endRun("h1")
}

// vhco:test controlled.exit -- the controller's exit status becomes ours; failures without a code give 1 (F22, T-B22)
func TestControllerExitCode(t *testing.T) {
	if controllerExitCode(nil) != 0 || controllerExitCode(errors.New("wait failed")) != 1 {
		t.Error("controllerExitCode mapping wrong")
	}
}
