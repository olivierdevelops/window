package orchusecases

import (
	"log"
	"sync"
	"time"
	"webview_gui/assets"
	"webview_gui/domain"
	"webview_gui/features"
)

// CloseAnswerTimeout is how long a window waits for the connected program to
// answer window:close_requested before it closes anyway (PROP-2026-0002 R3).
const CloseAnswerTimeout = 5 * time.Second

// closeState is the per-window close state machine:
//
//	open --click--> asking --cancel--> open
//	  |               | allow / timeout / error
//	  +--closeNow()--> closing --> native close
type closeState int

// closeRequest is one outstanding window:close_requested question.
type closeRequest struct {
	done   bool   // decided: answered, timed out, or closed without asking
	forget func() // drops the request at the sink; nil once called
}

const (
	stateOpen closeState = iota
	stateAsking
	stateClosing
)

// MakeWireWindowEvents returns a function that turns on lifecycle events and
// the cancellable close for one window, sending them to sink. It returns
// closeNow, which closes the window without asking (used for the backend's
// {type:"close"} message, WINDOW.close() and the controller's close command).
func MakeWireWindowEvents(win features.Windowing, timeout time.Duration) func(h features.WindowHandle, windowID string, sink features.WindowEventSink) (closeNow func(), err error) {
	return func(h features.WindowHandle, windowID string, sink features.WindowEventSink) (func(), error) {
		var mu sync.Mutex
		state := stateOpen
		round := 0 // identifies the current close request; late answers are ignored
		// pending is the outstanding close request, nil when none.
		var pending *closeRequest

		// endRequest marks req decided and tells the sink to forget it, so a
		// late reply is rejected instead of reporting success (F23). Calling
		// forget for a request the sink already answered is a no-op.
		endRequest := func(req *closeRequest) {
			mu.Lock()
			req.done = true
			forget := req.forget
			req.forget = nil
			if pending == req {
				pending = nil
			}
			mu.Unlock()
			if forget != nil {
				forget()
			}
		}

		closeNow := func() {
			mu.Lock()
			if state == stateClosing {
				mu.Unlock()
				return
			}
			state = stateClosing
			req := pending
			mu.Unlock()
			if req != nil {
				endRequest(req) // closing without (or after) the answer
			}
			sink.Notify(domain.EventWindowClosed, windowID, nil)
			win.Close(h)
		}

		onRequest := func() {
			mu.Lock()
			if state != stateOpen {
				mu.Unlock() // already asking or closing: ignore repeated clicks
				return
			}
			state = stateAsking
			round++
			mine := round
			req := &closeRequest{}
			pending = req
			mu.Unlock()

			decide := func(cancel bool) {
				mu.Lock()
				if state != stateAsking || round != mine {
					mu.Unlock()
					return
				}
				if cancel {
					state = stateOpen
					mu.Unlock()
					endRequest(req)
					return
				}
				mu.Unlock()
				closeNow() // ends req
			}
			time.AfterFunc(timeout, func() { decide(false) })
			forget := sink.AskClose(windowID, decide)

			mu.Lock()
			if req.done {
				// Decided before AskClose returned (e.g. send failed).
				mu.Unlock()
				if forget != nil {
					forget()
				}
				return
			}
			req.forget = forget
			mu.Unlock()
		}

		if err := win.InterceptClose(h, onRequest); err != nil {
			// Events still flow; the close just cannot be cancelled.
			log.Println("[window-events] close cannot be intercepted:", err)
		}

		win.Init(h, string(assets.WindowEventsJS))
		if err := win.Bind(h, "__window_event", func(name string, data map[string]any) {
			if !domain.IsPageLifecycleEvent(name) {
				return
			}
			mu.Lock()
			closing := state == stateClosing
			mu.Unlock()
			if closing {
				return // window:closed must stay the last event (e.g. blur during teardown)
			}
			sink.Notify(name, windowID, data)
		}); err != nil {
			return nil, err
		}
		if err := win.Bind(h, "__window_close", func() { closeNow() }); err != nil {
			return nil, err
		}
		return closeNow, nil
	}
}
