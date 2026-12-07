package orchusecases

import (
	"sync"
	"testing"
	"time"
	"webview_gui/assets"
	"webview_gui/domain"
	"webview_gui/features"
)

// eventsWin is a fake Windowing that records what window events wiring does.
type eventsWin struct {
	mu          sync.Mutex
	bound       map[string]any
	inits       []string
	onRequest   func()
	intercepted bool
	closes      int
	closed      chan struct{}
}

func newEventsWin() *eventsWin {
	return &eventsWin{bound: map[string]any{}, closed: make(chan struct{}, 8)}
}

func (w *eventsWin) windowing() features.Windowing {
	return features.Windowing{
		Bind: func(_ features.WindowHandle, name string, fn any) error {
			w.mu.Lock()
			defer w.mu.Unlock()
			w.bound[name] = fn
			return nil
		},
		Init: func(_ features.WindowHandle, js string) {
			w.mu.Lock()
			defer w.mu.Unlock()
			w.inits = append(w.inits, js)
		},
		Eval:      func(features.WindowHandle, string) {},
		SendEvent: func(features.WindowHandle, string, any) {},
		InterceptClose: func(_ features.WindowHandle, onRequest func()) error {
			w.mu.Lock()
			defer w.mu.Unlock()
			w.intercepted = true
			w.onRequest = onRequest
			return nil
		},
		Close: func(features.WindowHandle) {
			w.mu.Lock()
			w.closes++
			w.mu.Unlock()
			w.closed <- struct{}{}
		},
	}
}

func (w *eventsWin) closeCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.closes
}

// fakeSink records notifications and keeps close-request answer functions.
type fakeSink struct {
	mu       sync.Mutex
	notified []string
	asks     []func(bool)
	forgets  int
	asked    chan struct{}
}

func newFakeSink() *fakeSink { return &fakeSink{asked: make(chan struct{}, 8)} }

func (s *fakeSink) sink() features.WindowEventSink {
	return features.WindowEventSink{
		Notify: func(name, windowID string, _ map[string]any) {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.notified = append(s.notified, name+"@"+windowID)
		},
		AskClose: func(_ string, answer func(bool)) func() {
			s.mu.Lock()
			s.asks = append(s.asks, answer)
			s.mu.Unlock()
			s.asked <- struct{}{}
			return func() {
				s.mu.Lock()
				s.forgets++
				s.mu.Unlock()
			}
		},
	}
}

func (s *fakeSink) askCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.asks)
}

func (s *fakeSink) forgetCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.forgets
}

func (s *fakeSink) answer(i int, cancel bool) {
	s.mu.Lock()
	a := s.asks[i]
	s.mu.Unlock()
	a(cancel)
}

func (s *fakeSink) notifications() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.notified...)
}

func wireForTest(t *testing.T, timeout time.Duration) (*eventsWin, *fakeSink, func()) {
	t.Helper()
	w, s := newEventsWin(), newFakeSink()
	closeNow, err := MakeWireWindowEvents(w.windowing(), timeout)("h", "main", s.sink())
	if err != nil {
		t.Fatal(err)
	}
	return w, s, closeNow
}

func waitClosed(t *testing.T, w *eventsWin) {
	t.Helper()
	select {
	case <-w.closed:
	case <-time.After(2 * time.Second):
		t.Fatal("window was not closed")
	}
}

// vhco:test window_events.wire -- wiring installs the close hook, injects the page script and binds __window_event and __window_close
func TestWireWindowEvents_Installs(t *testing.T) {
	w, _, _ := wireForTest(t, time.Second)
	if !w.intercepted {
		t.Error("close hook not installed")
	}
	if len(w.inits) != 1 || w.inits[0] != string(assets.WindowEventsJS) {
		t.Error("window_events.js not injected")
	}
	for _, name := range []string{"__window_event", "__window_close"} {
		if _, ok := w.bound[name]; !ok {
			t.Errorf("%s not bound", name)
		}
	}
}

// vhco:test window_events.lifecycle -- page lifecycle events are forwarded with the window id; close events from the page are refused (T-03)
func TestWireWindowEvents_ForwardsPageEvents(t *testing.T) {
	w, s, _ := wireForTest(t, time.Second)
	report := w.bound["__window_event"].(func(string, map[string]any))

	report(domain.EventWindowFocus, nil)
	report(domain.EventWindowResize, map[string]any{"width": 1.0})
	report(domain.EventWindowClosed, nil)         // page may not claim this
	report(domain.EventWindowCloseRequested, nil) // nor this
	report("made:up", nil)

	got := s.notifications()
	want := []string{"window:focus@main", "window:resize@main"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("notified = %v, want %v", got, want)
	}
}

// vhco:test window_events.close -- cancel:true keeps the window open and a later click asks again; cancel:false closes and sends window:closed (T-04)
func TestWireWindowEvents_CancelThenAllow(t *testing.T) {
	w, s, _ := wireForTest(t, time.Second)

	w.onRequest()
	s.answer(0, true)
	if w.closeCount() != 0 {
		t.Fatal("window closed after cancel")
	}

	w.onRequest()
	if s.askCount() != 2 {
		t.Fatalf("asks = %d, want 2 (asks again after a cancel)", s.askCount())
	}
	s.answer(1, false)
	waitClosed(t, w)

	got := s.notifications()
	if len(got) != 1 || got[0] != "window:closed@main" {
		t.Errorf("notified = %v, want [window:closed@main]", got)
	}
}

// vhco:test window_events.close -- no answer closes after the timeout; clicks while asking are ignored; a late answer does nothing (T-05)
func TestWireWindowEvents_TimeoutAndRepeatedClicks(t *testing.T) {
	w, s, _ := wireForTest(t, 30*time.Millisecond)

	w.onRequest()
	w.onRequest()
	w.onRequest()
	if s.askCount() != 1 {
		t.Fatalf("asks = %d, want 1", s.askCount())
	}
	waitClosed(t, w)

	s.answer(0, true) // too late
	w.onRequest()     // already closing
	time.Sleep(50 * time.Millisecond)
	if w.closeCount() != 1 || s.askCount() != 1 {
		t.Errorf("closes=%d asks=%d, want 1 and 1", w.closeCount(), s.askCount())
	}
}

// vhco:test window_events.close -- a request decided by the timeout is forgotten at the sink (F23, T-B23)
func TestWireWindowEvents_TimeoutForgetsRequest(t *testing.T) {
	w, s, _ := wireForTest(t, 20*time.Millisecond)
	w.onRequest()
	waitClosed(t, w)
	if s.forgetCount() != 1 {
		t.Errorf("forgets = %d, want 1", s.forgetCount())
	}
}

// vhco:test window_events.close -- closeNow while a request is pending forgets it at the sink (F23, T-B23)
func TestWireWindowEvents_CloseNowForgetsPending(t *testing.T) {
	w, s, closeNow := wireForTest(t, time.Second)
	w.onRequest()
	closeNow()
	waitClosed(t, w)
	if s.forgetCount() != 1 {
		t.Errorf("forgets = %d, want 1", s.forgetCount())
	}
	s.answer(0, true) // late: ignored
	if w.closeCount() != 1 {
		t.Errorf("closes = %d, want 1", w.closeCount())
	}
}

// vhco:test window_events.close -- closeNow and WINDOW.close() close without asking, once (R4)
func TestWireWindowEvents_CloseNow(t *testing.T) {
	w, s, closeNow := wireForTest(t, time.Second)

	w.bound["__window_close"].(func())()
	waitClosed(t, w)
	closeNow()
	if w.closeCount() != 1 || s.askCount() != 0 {
		t.Errorf("closes=%d asks=%d, want 1 and 0", w.closeCount(), s.askCount())
	}
}

// vhco:test window_events.lifecycle -- page events after the close has started are dropped, so window:closed is last
func TestWireWindowEvents_ClosedIsLast(t *testing.T) {
	w, s, closeNow := wireForTest(t, time.Second)
	closeNow()
	waitClosed(t, w)
	w.bound["__window_event"].(func(string, map[string]any))(domain.EventWindowBlur, nil)

	got := s.notifications()
	if len(got) != 1 || got[0] != "window:closed@main" {
		t.Errorf("notified = %v, want only [window:closed@main]", got)
	}
}

// vhco:test window_events.opt_in -- with window_events off nothing is intercepted or bound (T-01)
func TestMakeInitWindow_WindowEventsOff(t *testing.T) {
	w := newEventsWin()
	err := MakeInitWindow(w.windowing(), fakeBridge(&recorder{}))("h", &domain.AppConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if w.intercepted {
		t.Error("close hook installed with window_events off")
	}
	for _, name := range []string{"__window_event", "__window_close", "__window_close_reply"} {
		if _, ok := w.bound[name]; ok {
			t.Errorf("%s bound with window_events off", name)
		}
	}
}

// vhco:test window_events.opt_in -- with window_events on and no backend, the page decides (binds __window_close_reply)
func TestMakeInitWindow_WindowEventsOn_NoBackend(t *testing.T) {
	w := newEventsWin()
	err := MakeInitWindow(w.windowing(), fakeBridge(&recorder{}))("h", &domain.AppConfig{WindowEvents: true})
	if err != nil {
		t.Fatal(err)
	}
	if !w.intercepted {
		t.Error("close hook not installed")
	}
	for _, name := range []string{"__window_event", "__window_close", "__window_close_reply"} {
		if _, ok := w.bound[name]; !ok {
			t.Errorf("%s not bound", name)
		}
	}
}

// vhco:test window_events.close -- a backend {"type":"close"} push closes without asking when on, and is ignored when off (T-06)
func TestMakeInitWindow_BackendClosePush(t *testing.T) {
	for _, on := range []bool{true, false} {
		w := newEventsWin()
		var push func(*domain.Message)
		bridge := fakeBridge(&recorder{})
		bridge.OnServerPush = func(cb func(*domain.Message)) { push = cb }
		asked := 0
		bridge.HandleRequest = func(string, map[string]any, func(*domain.Message)) (string, error) {
			asked++
			return "id", nil
		}
		bridge.Notify = func(string, map[string]any) error { return nil }

		cfg := &domain.AppConfig{WindowEvents: on, RunBackendScript: "true"}
		if err := MakeInitWindow(w.windowing(), bridge)("h", cfg); err != nil {
			t.Fatal(err)
		}
		push(&domain.Message{ID: "server:x", Type: "close"})

		want := 0
		if on {
			want = 1
			waitClosed(t, w)
		}
		if w.closeCount() != want || asked != 0 {
			t.Errorf("window_events=%v: closes=%d asks=%d, want %d and 0", on, w.closeCount(), asked, want)
		}
	}
}
