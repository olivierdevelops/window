package infra

import (
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"runtime/debug"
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

// BindWebview exposes fn to JavaScript as window[name]. A panic inside fn is
// recovered, logged and returned to JavaScript as a rejected promise instead
// of crashing the app (webview_go does not recover panics itself).
func BindWebview(h *WebviewHandle, name string, fn any) error {
	return h.WV.Bind(name, recoverBinding(name, fn))
}

var errorType = reflect.TypeOf((*error)(nil)).Elem()

// recoverBinding wraps fn in a function that accepts exactly the same
// arguments, recovers any panic, and reports it through an error result.
// webview_go accepts a bound function returning nothing, a value, an error,
// or (value, error); the wrapper always returns error or (value, error):
//
//	func(A...)          -> func(A...) error
//	func(A...) error    -> func(A...) error
//	func(A...) T        -> func(A...) (T, error)
//	func(A...) (T, E)   -> func(A...) (T, error)
//
// Anything webview_go would reject (not a func, more than two results, a
// second result that is not an error) is returned unchanged so Bind reports
// the same error it always did.
func recoverBinding(name string, fn any) any {
	v := reflect.ValueOf(fn)
	if !v.IsValid() || v.Kind() != reflect.Func {
		return fn
	}
	t := v.Type()

	var outs []reflect.Type
	valueOut := -1 // index of the value result in fn's results, or -1
	errOut := -1   // index of the error result in fn's results, or -1
	switch t.NumOut() {
	case 0:
		outs = []reflect.Type{errorType}
	case 1:
		if t.Out(0).Implements(errorType) {
			outs = []reflect.Type{errorType}
			errOut = 0
		} else {
			outs = []reflect.Type{t.Out(0), errorType}
			valueOut = 0
		}
	case 2:
		if !t.Out(1).Implements(errorType) {
			return fn
		}
		outs = []reflect.Type{t.Out(0), errorType}
		valueOut, errOut = 0, 1
	default:
		return fn
	}

	ins := make([]reflect.Type, t.NumIn())
	for i := range ins {
		ins[i] = t.In(i)
	}
	wrapperType := reflect.FuncOf(ins, outs, t.IsVariadic())

	wrapper := reflect.MakeFunc(wrapperType, func(args []reflect.Value) (results []reflect.Value) {
		results = make([]reflect.Value, len(outs))
		for i, ot := range outs {
			results[i] = reflect.Zero(ot)
		}
		errIdx := len(outs) - 1

		defer func() {
			if r := recover(); r != nil {
				log.Printf("[bind] panic in bound function %q: %v\n%s", name, r, debug.Stack())
				for i, ot := range outs {
					results[i] = reflect.Zero(ot)
				}
				errVal := reflect.New(errorType).Elem()
				errVal.Set(reflect.ValueOf(fmt.Errorf("panic in %s: %v", name, r)))
				results[errIdx] = errVal
			}
		}()

		var res []reflect.Value
		if t.IsVariadic() {
			res = v.CallSlice(args)
		} else {
			res = v.Call(args)
		}
		if valueOut >= 0 {
			results[0] = res[valueOut]
		}
		if errOut >= 0 && !(res[errOut].Kind() == reflect.Interface && res[errOut].IsNil()) {
			errVal := reflect.New(errorType).Elem()
			errVal.Set(res[errOut])
			results[errIdx] = errVal
		}
		return results
	})
	return wrapper.Interface()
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
