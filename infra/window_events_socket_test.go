package infra

import (
	"bufio"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"webview_gui/domain"
)

// vhco:test window_events.notify -- Notify writes a one-way "event:" message with function, data and done (PROP-2026-0002 T-02)
func TestNotify_WritesEventMessage(t *testing.T) {
	ss, clientConn := makeSocketServerWithConn(t)

	if err := ss.Notify("window:focus", map[string]any{"window_id": "main"}); err != nil {
		t.Fatal(err)
	}

	clientConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	line, err := bufio.NewReader(clientConn).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	var msg domain.Message
	if err := json.Unmarshal([]byte(line), &msg); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(msg.ID, "event:") || len(msg.ID) <= len("event:") {
		t.Errorf("id = %q, want event:<uuid>", msg.ID)
	}
	if msg.Function != "window:focus" || !msg.Done {
		t.Errorf("got function=%q done=%v", msg.Function, msg.Done)
	}
	if data, _ := msg.Data.(map[string]any); data["window_id"] != "main" {
		t.Errorf("data = %v, want window_id main", msg.Data)
	}
}

// vhco:test window_events.notify -- Notify without a connected backend returns an error
func TestNotify_NoConn(t *testing.T) {
	ss := &SocketServer{requests: &sync.Map{}}
	if err := ss.Notify("window:focus", nil); err == nil {
		t.Error("expected error without a connection")
	}
}

// vhco:test window_events.notify -- a reply to an "event:" id is dropped and does not reach any request or push handler
func TestHandleMessages_DropsEventReplies(t *testing.T) {
	ss, clientConn := makeSocketServerWithConn(t)

	pushed := make(chan *domain.Message, 2)
	go ss.HandleMessages(func(m *domain.Message) { pushed <- m })

	// A reply to a notification, then a real server push.
	clientConn.Write([]byte(`{"id":"event:abc","function":"window:focus","done":true}` + "\n"))
	clientConn.Write([]byte(`{"id":"server:1","function":"tick","done":true}` + "\n"))

	select {
	case m := <-pushed:
		if m.ID != "server:1" {
			t.Errorf("first push = %q, want server:1 (event reply should be dropped)", m.ID)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server push not delivered")
	}
}

// vhco:test window_events.controller_events -- SendEvent writes an {"event","id","window_id","data"} line to the controller (T-08)
func TestControlSocket_SendEvent(t *testing.T) {
	client, server := inProcessSocketPair(t)
	cs := &ControlSocket{latest: server}

	err := cs.SendEvent(ControlEvent{Event: "window:resize", ID: "evt1", WindowID: "win1",
		Data: map[string]any{"width": 800, "height": 600}})
	if err != nil {
		t.Fatal(err)
	}
	client.SetReadDeadline(time.Now().Add(2 * time.Second))
	line, err := bufio.NewReader(client).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(line), &got); err != nil {
		t.Fatal(err)
	}
	if got["event"] != "window:resize" || got["id"] != "evt1" || got["window_id"] != "win1" {
		t.Errorf("event line = %s", line)
	}
	if data, _ := got["data"].(map[string]any); data["width"] != float64(800) {
		t.Errorf("data = %v", got["data"])
	}
}

// vhco:test window_events.controller_events -- SendEvent without a controller returns an error
func TestControlSocket_SendEvent_NoConn(t *testing.T) {
	cs := &ControlSocket{}
	if err := cs.SendEvent(ControlEvent{Event: "window:focus"}); err == nil {
		t.Error("expected error without a controller")
	}
}
