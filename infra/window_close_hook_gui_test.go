//go:build darwin || linux || windows

package infra

import (
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// GUI toolkits need the process's main thread, which only TestMain runs on.
func init() { runtime.LockOSThread() }

// TestMain runs the real-window close hook check first when WVG_GUI_TESTS=1
// (it opens a window, so it needs a desktop session), then the normal tests.
//
// vhco:test window_events.close_hook -- a real native close request is blocked and reported; CloseWebviewWindow then closes the window and Run returns (PROP-2026-0002 T-10)
func TestMain(m *testing.M) {
	if os.Getenv("WVG_GUI_TESTS") == "1" {
		if err := runCloseHookGUICheck(); err != nil {
			fmt.Fprintln(os.Stderr, "FAIL: close hook GUI check:", err)
			os.Exit(1)
		}
		fmt.Println("ok   close hook GUI check")
	}
	os.Exit(m.Run())
}

func runCloseHookGUICheck() error {
	h := NewWebviewHandle("close hook test", 240, 160, false)
	defer DestroyWebview(h)

	var asked atomic.Int32
	if err := InstallCloseHook(h, func() { asked.Add(1) }); err != nil {
		return err
	}
	h.WV.SetHtml("<p>close hook test</p>")

	var stillOpen atomic.Bool
	var closedByUs atomic.Bool
	go func() {
		time.Sleep(300 * time.Millisecond)
		h.WV.Dispatch(func() { requestNativeClose(h) }) // like clicking ✕: must be blocked
		time.Sleep(300 * time.Millisecond)
		h.WV.Dispatch(func() { stillOpen.Store(h.WV.Window() != nil) })
		time.Sleep(200 * time.Millisecond)
		closedByUs.Store(true)
		CloseWebviewWindow(h) // must close without asking again
	}()
	ran := make(chan struct{})
	go func() { // watchdog: never hang the test binary
		select {
		case <-time.After(5 * time.Second):
			h.WV.Dispatch(func() { h.WV.Terminate() })
		case <-ran: // the window is about to be destroyed: Dispatch would crash
		}
	}()

	h.WV.Run()
	close(ran)

	switch {
	case asked.Load() != 1:
		return fmt.Errorf("onRequest called %d times, want 1", asked.Load())
	case !stillOpen.Load():
		return fmt.Errorf("window closed even though the hook blocked it")
	case !closedByUs.Load():
		return fmt.Errorf("Run returned before CloseWebviewWindow was called")
	}
	return nil
}
