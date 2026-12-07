package orchusecases

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	"webview_gui/features"
)

// ProcessStopGrace is how long a backend or dev-server process tree gets
// between SIGTERM and SIGKILL when the app shuts down (PROP-2026-0003 F13).
const ProcessStopGrace = 3 * time.Second

// Cleanup collects shutdown steps (close the backend bridge, stop a proxy
// command, remove a socket file) and runs them once, newest first, whether the
// app ends normally, on a fatal error, or on SIGINT/SIGTERM (F12).
type Cleanup struct {
	Add func(step func())
	Run func()
}

// MakeCleanup builds an empty Cleanup. Run is idempotent and safe from any
// goroutine; a concurrent second caller waits until the first has finished.
func MakeCleanup() Cleanup {
	var mu sync.Mutex
	var steps []func()
	var once sync.Once
	return Cleanup{
		Add: func(step func()) {
			mu.Lock()
			steps = append(steps, step)
			mu.Unlock()
		},
		Run: func() {
			once.Do(func() {
				mu.Lock()
				todo := steps
				steps = nil
				mu.Unlock()
				for i := len(todo) - 1; i >= 0; i-- {
					todo[i]()
				}
			})
		},
	}
}

// MakeWatchSignals returns a function that, on SIGINT or SIGTERM, runs cleanup
// and exits with 130 or 143 (128 + signal). Calling the returned stop function
// stops watching.
func MakeWatchSignals(cleanup Cleanup, exit func(code int)) (stop func()) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		select {
		case sig := <-ch:
			cleanup.Run()
			exit(signalExitCode(sig))
		case <-done:
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			signal.Stop(ch)
			close(done)
		})
	}
}

func signalExitCode(sig os.Signal) int {
	if sig == syscall.SIGTERM {
		return 143
	}
	return 130
}

// exitProcess is os.Exit; tests replace it.
var exitProcess = os.Exit

// fatal reports a startup error on stderr (always, even with the log output
// silenced — F18), runs cleanup and exits 1.
func fatal(cleanup Cleanup, v ...any) {
	fmt.Fprintln(os.Stderr, append([]any{"window:"}, v...)...)
	cleanup.Run()
	exitProcess(1)
}

// windowSlot holds the main window handle across goroutines: the server
// failure callback may fire before or while the window exists (F20).
type windowSlot struct {
	mu sync.Mutex
	h  features.WindowHandle
}

func (s *windowSlot) set(h features.WindowHandle) {
	s.mu.Lock()
	s.h = h
	s.mu.Unlock()
}

func (s *windowSlot) get() features.WindowHandle {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.h
}

// onServerFail returns the srv.Listen failure callback: it reports the error
// on stderr, closes the window through the UI thread (never Destroy from this
// goroutine), runs cleanup and exits 1.
func onServerFail(win features.Windowing, slot *windowSlot, cleanup Cleanup, addr string) func() {
	return func() {
		fmt.Fprintf(os.Stderr, "window: local HTTP server on %s failed (is the port in use?)\n", addr)
		if h := slot.get(); h != nil && win.Close != nil {
			win.Close(h)
		}
		cleanup.Run()
		exitProcess(1)
	}
}
