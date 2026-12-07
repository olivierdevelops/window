package orchusecases

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"webview_gui/domain"
	"webview_gui/features"
	"webview_gui/infra"
)

// controlledWindow is one window the controller created.
type controlledWindow struct {
	h        features.WindowHandle
	closeNow func() // window_events on: closes via the state machine (sends window:closed)
}

// MakeRunControlledMode returns a function that runs in controlled mode:
// the backend subprocess drives window creation, navigation, and destruction
// via a Unix socket at WINDOW_CONTROL_SOCK_PATH.
//
// Threading: only a window's own goroutine calls Destroy, once, after its Run
// returns. Every other close goes through win.Close, which is dispatched to
// the UI thread (F16). A window leaves the registry as soon as its native
// window closes, even if Run has not returned yet (F17).
func MakeRunControlledMode(win features.Windowing, ctrl features.ControlledMode, cleanup Cleanup) func(*domain.AppConfig) {
	return func(cfg *domain.AppConfig) {
		var mu sync.Mutex
		windows := map[string]*controlledWindow{}
		nextID := 0
		wireWindowEvents := MakeWireWindowEvents(win, CloseAnswerTimeout)

		// forget removes a closed window; later commands on its id fail.
		forget := func(id string) {
			mu.Lock()
			delete(windows, id)
			mu.Unlock()
		}
		lookup := func(id string) (*controlledWindow, error) {
			mu.Lock()
			defer mu.Unlock()
			w, ok := windows[id]
			if !ok {
				return nil, fmt.Errorf("window %q not found", id)
			}
			return w, nil
		}

		// Remove a window-events window from the registry when it closes:
		// window:closed is always sent right before its native close.
		events := ctrl.Events
		if notify := events.Notify; notify != nil {
			events.Notify = func(name, windowID string, data map[string]any) {
				if name == domain.EventWindowClosed {
					forget(windowID)
				}
				notify(name, windowID, data)
			}
		}

		executor := features.WindowCommandExecutor{
			CreateWindow: func(title, url string, width, height int, windowEvents bool) (string, error) {
				if title == "" {
					title = "Window"
				}
				size := &domain.WindowSize{Width: width, Height: height}
				h, err := win.New(title, size, cfg.DebugMode)
				if err != nil {
					return "", err
				}
				mu.Lock()
				nextID++
				id := fmt.Sprintf("win%d", nextID)
				w := &controlledWindow{h: h}
				windows[id] = w
				mu.Unlock()

				if windowEvents {
					closeNow, err := wireWindowEvents(h, id, events)
					if err != nil {
						log.Println("[controlled] window events for", id, "not enabled:", err)
					} else {
						mu.Lock()
						w.closeNow = closeNow
						mu.Unlock()
					}
				}
				if w.closeNow == nil {
					// No events: the close button closes at once, but the
					// registry must still learn about it.
					if err := win.InterceptClose(h, func() {
						forget(id)
						win.Close(h)
					}); err != nil {
						log.Println("[controlled] close of", id, "not tracked:", err)
					}
				}

				go func() {
					if url != "" {
						win.Navigate(h, url)
					}
					win.Run(h)
					forget(id)
					win.Destroy(h)
				}()
				return id, nil
			},
			DestroyWindow: func(windowID string) error {
				w, err := lookup(windowID)
				if err != nil {
					return err
				}
				mu.Lock()
				closeNow := w.closeNow
				mu.Unlock()
				if closeNow != nil {
					closeNow() // sends window:closed (which forgets the id), closes without asking
					return nil
				}
				forget(windowID)
				win.Close(w.h)
				return nil
			},
			NavigateWindow: func(windowID, url string) error {
				w, err := lookup(windowID)
				if err != nil {
					return err
				}
				win.Navigate(w.h, url)
				return nil
			},
			EvalWindow: func(windowID, js string) error {
				w, err := lookup(windowID)
				if err != nil {
					return err
				}
				win.Eval(w.h, js)
				return nil
			},
		}

		if err := ctrl.StartManagementSocket("", executor); err != nil {
			fatal(cleanup, "control socket:", err)
			return
		}
		if sock := os.Getenv("WINDOW_CONTROL_SOCK_PATH"); sock != "" {
			cleanup.Add(func() { os.Remove(sock) })
		}

		if cfg.ControlledScript != "" {
			cmd := infra.GetRunScriptCMD(cfg.ControlledScript, nil)
			cmd.Env = append(os.Environ(),
				fmt.Sprintf("WINDOW_CONTROL_SOCK_PATH=%s", os.Getenv("WINDOW_CONTROL_SOCK_PATH")),
			)
			cmd.Stdout = infra.NewWriterWrapper("ctrl", os.Stdout)
			cmd.Stderr = infra.NewWriterWrapper("ctrl", os.Stderr)

			if err := cmd.Start(); err != nil {
				fatal(cleanup, "controlled script:", err)
				return
			}
			var stopping atomic.Bool // set when we stop the controller ourselves
			cleanup.Add(func() {
				stopping.Store(true)
				if err := infra.StopProcessTree(cmd, ProcessStopGrace); err != nil {
					log.Println("stopping controlled script:", err)
				}
			})
			go func() {
				code := controllerExitCode(cmd.Wait())
				if stopping.Load() {
					return // a signal handler stopped it and chooses the exit code
				}
				if code != 0 {
					fmt.Fprintf(os.Stderr, "window: controlled script exited with status %d\n", code)
				}
				cleanup.Run() // removes the control socket file
				exitProcess(code)
			}()
		}

		// Block the main goroutine — windows run in their own goroutines.
		select {}
	}
}

// controllerExitCode maps the controller's Wait error to our exit status:
// its own exit code, or 1 when it failed without one (killed, Wait error).
func controllerExitCode(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() > 0 {
		return ee.ExitCode()
	}
	return 1
}
