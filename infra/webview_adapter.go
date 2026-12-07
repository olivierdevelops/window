package infra

import (
	"encoding/json"
	"fmt"
	"log"
	"sync/atomic"

	webview "github.com/webview/webview_go"
)

// WebviewHandle is the infra-layer concrete window reference.
// The orchestrator casts features.WindowHandle → *WebviewHandle.
type WebviewHandle struct {
	WV webview.WebView

	closeHook *closeHook // set by InstallCloseHook; nil when close is not intercepted
}

// closeHook is the per-window state the native close hook consults.
// The native window holds a cgo.Handle to it, so no package-level map is needed.
type closeHook struct {
	allow     atomic.Bool // true once the window may close without asking
	onRequest func()      // called on the UI thread when the user tries to close
}

// NewWebviewHandle creates a new native window.
func NewWebviewHandle(title string, width, height int, debug bool) *WebviewHandle {
	wv := webview.New(debug)
	wv.SetTitle(title)
	wv.SetSize(width, height, webview.HintNone)
	return &WebviewHandle{WV: wv}
}

func DestroyWebview(h *WebviewHandle) {
	h.WV.Destroy()
}

func NavigateWebview(h *WebviewHandle, url string) {
	h.WV.Navigate(url)
}

// EvalWebview runs js in the page. It is safe from any goroutine: the call is
// dispatched to the UI thread, because WebKit terminates apps that evaluate
// JavaScript from a background thread (seen on macOS 27).
func EvalWebview(h *WebviewHandle, js string) {
	h.WV.Dispatch(func() { h.WV.Eval(js) })
}

func BindWebview(h *WebviewHandle, name string, fn any) error {
	return h.WV.Bind(name, fn)
}

func InitWebview(h *WebviewHandle, js string) {
	h.WV.Init(js)
}

func RunWebview(h *WebviewHandle) {
	h.WV.Run()
}

func SetTitleWebview(h *WebviewHandle, title string) {
	h.WV.SetTitle(title)
}

func SendEventWebview(h *WebviewHandle, eventID string, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		log.Println("[SendEvent] marshal error:", err)
		return
	}
	EvalWebview(h, fmt.Sprintf(
		`window.dispatchEvent(new CustomEvent(%q, { detail: %s }))`,
		eventID, string(b),
	))
}
