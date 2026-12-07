package orchusecases

import (
	"sync"
	"testing"
	"webview_gui/domain"
	"webview_gui/features"
)

type sentEvent struct {
	id     string
	detail any
}

type bridgeRig struct {
	mu       sync.Mutex
	bindings map[string]any
	events   []sentEvent
	evals    []string
	push     func(*domain.Message)
	// replyNow, when set, is called synchronously inside HandleRequest,
	// before it returns — the fastest possible backend.
	replyNow *domain.Message
}

func newBridgeRig() *bridgeRig { return &bridgeRig{bindings: map[string]any{}} }

func (r *bridgeRig) win() features.Windowing {
	return features.Windowing{
		Bind: func(_ features.WindowHandle, name string, fn any) error {
			r.bindings[name] = fn
			return nil
		},
		Init: func(features.WindowHandle, string) {},
		Eval: func(_ features.WindowHandle, js string) {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.evals = append(r.evals, js)
		},
		SendEvent: func(_ features.WindowHandle, id string, data any) {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.events = append(r.events, sentEvent{id, data})
		},
	}
}

func (r *bridgeRig) bridge() features.BackendBridge {
	return features.BackendBridge{
		Start:        func(string) error { return nil },
		OnServerPush: func(cb func(*domain.Message)) { r.push = cb },
		HandleRequest: func(fn string, data map[string]any, onReply func(*domain.Message)) (string, error) {
			if r.replyNow != nil {
				onReply(r.replyNow)
			}
			return "req-1", nil
		},
		Close: func() {},
	}
}

// vhco:test init_window.call_backend -- a reply sent before HandleRequest returns goes to the page-chosen event id with the full envelope
func TestMakeInitWindow_CallBackend_UsesPageEventID(t *testing.T) {
	r := newBridgeRig()
	r.replyNow = &domain.Message{ID: "req-1", Function: "add", Data: map[string]any{"v": 6}, Done: true, Type: "data"}
	if err := MakeInitWindow(r.win(), r.bridge())("h", &domain.AppConfig{RunBackendScript: "x"}); err != nil {
		t.Fatal(err)
	}
	call, ok := r.bindings["__CALL_BACKEND"].(func(string, map[string]any, string) map[string]any)
	if !ok {
		t.Fatalf("__CALL_BACKEND has type %T, want func(string, map[string]any, string) map[string]any", r.bindings["__CALL_BACKEND"])
	}
	res := call("add", map[string]any{"v": 5}, "backend:result:page-1")
	if res["eventId"] != "backend:result:page-1" || res["err"] != nil {
		t.Fatalf("result = %v", res)
	}
	if len(r.events) != 1 || r.events[0].id != "backend:result:page-1" {
		t.Fatalf("events = %+v, want one on backend:result:page-1", r.events)
	}
	msg, ok := r.events[0].detail.(*domain.Message)
	if !ok || !msg.Done || msg.Type != "data" {
		t.Fatalf("detail = %#v, want the full reply envelope", r.events[0].detail)
	}
}

// vhco:test init_window.call_backend -- a call without an event id is refused instead of losing its replies
func TestMakeInitWindow_CallBackend_MissingEventID(t *testing.T) {
	r := newBridgeRig()
	if err := MakeInitWindow(r.win(), r.bridge())("h", &domain.AppConfig{RunBackendScript: "x"}); err != nil {
		t.Fatal(err)
	}
	call := r.bindings["__CALL_BACKEND"].(func(string, map[string]any, string) map[string]any)
	if res := call("add", nil, ""); res["err"] == nil {
		t.Fatalf("result = %v, want err", res)
	}
}

// vhco:test init_window.call_backend -- the in-process binding accepts and ignores the third argument and returns {result}
func TestMakeInitWindow_InProcess_AcceptsEventID(t *testing.T) {
	r := newBridgeRig()
	if err := MakeInitWindow(r.win(), r.bridge())("h", &domain.AppConfig{}); err != nil {
		t.Fatal(err)
	}
	call, ok := r.bindings["__CALL_BACKEND"].(func(string, map[string]any, string) map[string]any)
	if !ok {
		t.Fatalf("__CALL_BACKEND has type %T", r.bindings["__CALL_BACKEND"])
	}
	res := call("no-such-handler", map[string]any{}, "backend:result:x")
	if _, hasEvent := res["eventId"]; hasEvent {
		t.Fatalf("in-process binding returned eventId: %v", res)
	}
	if res["err"] == nil && res["result"] == nil {
		t.Fatalf("result = %v, want err or result", res)
	}
}

// vhco:test init_window.server_push -- a pushed {"type":"eval"} runs its code in the page; data pushes stay events
func TestMakeInitWindow_ServerPush_Eval(t *testing.T) {
	r := newBridgeRig()
	if err := MakeInitWindow(r.win(), r.bridge())("h", &domain.AppConfig{RunBackendScript: "x"}); err != nil {
		t.Fatal(err)
	}
	if r.push == nil {
		t.Fatal("OnServerPush not registered")
	}
	r.push(&domain.Message{ID: "server:1", Function: "noop", Type: "eval", Code: "document.title='hi'", Done: true})
	if len(r.evals) != 1 || r.evals[0] != "document.title='hi'" {
		t.Fatalf("evals = %v", r.evals)
	}
	if len(r.events) != 0 {
		t.Fatalf("eval push also sent events: %+v", r.events)
	}
	r.push(&domain.Message{ID: "server:2", Function: "timer", Type: "data", Data: map[string]any{"t": 1}, Done: true})
	if len(r.events) != 1 || r.events[0].id != "timer" {
		t.Fatalf("events = %+v", r.events)
	}
	if d, ok := r.events[0].detail.(map[string]any); !ok || d["t"] != 1 {
		t.Fatalf("push detail = %#v, want msg.Data", r.events[0].detail)
	}
}
