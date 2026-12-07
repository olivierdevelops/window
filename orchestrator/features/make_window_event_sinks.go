package orchfeatures

import (
	"fmt"
	"log"
	"sync"
	"webview_gui/domain"
	"webview_gui/features"
)

// MakeBackendEventSink sends window events to the backend subprocess over
// the socket protocol: notifications for lifecycle events, and a
// window:close_requested request whose reply carries {"cancel": bool}.
func MakeBackendEventSink(bridge features.BackendBridge) features.WindowEventSink {
	return features.WindowEventSink{
		Notify: func(name, windowID string, data map[string]any) {
			if err := bridge.Notify(name, withWindowID(data, windowID)); err != nil {
				log.Println("[window-events]", name, "not sent:", err)
			}
		},
		AskClose: func(windowID string, answer func(cancel bool)) func() {
			var once sync.Once
			_, err := bridge.HandleRequest(domain.EventWindowCloseRequested,
				map[string]any{"window_id": windowID},
				func(msg *domain.Message) {
					once.Do(func() { answer(cancelFromReply(msg.Data)) })
				})
			if err != nil {
				log.Println("[window-events] close request not sent:", err)
				once.Do(func() { answer(false) })
			}
			// forget is a no-op: the reply callback lives in the bridge's
			// request table, which this sink cannot reach, and a late reply
			// gets no answer back anyway (the backend protocol has no reply to
			// a reply). The window's state machine ignores the late answer.
			return func() {}
		},
	}
}

// pageCloseAskJS calls the page-side helper from assets/window_events.js.
const pageCloseAskJS = `window.WINDOW && window.WINDOW.__askClose(%q, %q)`

// MakePageEventSink lets the page itself decide on close, for windows with no
// backend: it dispatches a cancelable "window:close_requested" DOM event and
// reads back whether a listener called preventDefault(). Lifecycle
// notifications are not forwarded; the page already sees those DOM events.
func MakePageEventSink(win features.Windowing, h features.WindowHandle) (features.WindowEventSink, error) {
	var mu sync.Mutex
	next := 0
	pending := map[string]func(bool){}

	err := win.Bind(h, "__window_close_reply", func(token string, cancel bool) {
		mu.Lock()
		answer, ok := pending[token]
		delete(pending, token)
		mu.Unlock()
		if ok {
			answer(cancel)
		}
	})
	if err != nil {
		return features.WindowEventSink{}, err
	}

	return features.WindowEventSink{
		Notify: func(string, string, map[string]any) {},
		AskClose: func(windowID string, answer func(cancel bool)) func() {
			mu.Lock()
			next++
			token := fmt.Sprintf("close%d", next)
			pending[token] = answer
			mu.Unlock()
			win.Eval(h, fmt.Sprintf(pageCloseAskJS, token, windowID))
			return func() {
				mu.Lock()
				delete(pending, token)
				mu.Unlock()
			}
		},
	}, nil
}

func withWindowID(data map[string]any, windowID string) map[string]any {
	out := make(map[string]any, len(data)+1)
	for k, v := range data {
		out[k] = v
	}
	out["window_id"] = windowID
	return out
}

// cancelFromReply reads {"cancel": true} from a reply; anything else means allow.
func cancelFromReply(data any) bool {
	m, ok := data.(map[string]any)
	if !ok {
		return false
	}
	cancel, _ := m["cancel"].(bool)
	return cancel
}
