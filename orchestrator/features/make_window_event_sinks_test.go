package orchfeatures

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"regexp"
	"testing"
	"time"
	"webview_gui/domain"
	"webview_gui/features"
)

// vhco:test window_events.backend_sink -- Notify adds window_id; AskClose honours only the first reply and reads data.cancel
func TestBackendEventSink(t *testing.T) {
	var notified map[string]any
	var onReply func(*domain.Message)
	bridge := features.BackendBridge{
		Notify: func(fn string, data map[string]any) error {
			notified = data
			return nil
		},
		HandleRequest: func(fn string, data map[string]any, cb func(*domain.Message)) (string, error) {
			if fn != domain.EventWindowCloseRequested || data["window_id"] != "main" {
				t.Errorf("request = %s %v", fn, data)
			}
			onReply = cb
			return "id", nil
		},
	}
	sink := MakeBackendEventSink(bridge)

	sink.Notify(domain.EventWindowResize, "main", map[string]any{"width": 10})
	if notified["window_id"] != "main" || notified["width"] != 10 {
		t.Errorf("notified = %v", notified)
	}

	var answers []bool
	sink.AskClose("main", func(cancel bool) { answers = append(answers, cancel) })
	onReply(&domain.Message{Data: map[string]any{"cancel": true}})
	onReply(&domain.Message{Data: map[string]any{"cancel": false}}) // ignored
	if len(answers) != 1 || !answers[0] {
		t.Errorf("answers = %v, want [true]", answers)
	}
}

// vhco:test window_events.backend_sink -- a request that cannot be sent answers allow
func TestBackendEventSink_SendFails(t *testing.T) {
	sink := MakeBackendEventSink(features.BackendBridge{
		HandleRequest: func(string, map[string]any, func(*domain.Message)) (string, error) {
			return "", errors.New("no active connection")
		},
	})
	got := []bool{}
	sink.AskClose("main", func(cancel bool) { got = append(got, cancel) })
	if len(got) != 1 || got[0] {
		t.Errorf("answers = %v, want [false]", got)
	}
}

// vhco:test window_events.page_sink -- AskClose evals the page helper and the bound reply resolves it once (T-07)
func TestPageEventSink(t *testing.T) {
	var reply func(string, bool)
	var evaled string
	win := features.Windowing{
		Bind: func(_ features.WindowHandle, name string, fn any) error {
			if name == "__window_close_reply" {
				reply = fn.(func(string, bool))
			}
			return nil
		},
		Eval: func(_ features.WindowHandle, js string) { evaled = js },
	}
	sink, err := MakePageEventSink(win, "h")
	if err != nil {
		t.Fatal(err)
	}

	var answers []bool
	sink.AskClose("main", func(cancel bool) { answers = append(answers, cancel) })
	m := regexp.MustCompile(`__askClose\("([^"]+)", "main"\)`).FindStringSubmatch(evaled)
	if m == nil {
		t.Fatalf("eval = %q", evaled)
	}
	reply("unknown", false) // ignored
	reply(m[1], true)
	reply(m[1], false) // already answered
	if len(answers) != 1 || !answers[0] {
		t.Errorf("answers = %v, want [true]", answers)
	}
}

// vhco:test window_events.page_sink -- a forgotten request ignores a late page reply (F23, T-B23)
func TestPageEventSink_ForgetDropsLateReply(t *testing.T) {
	var reply func(string, bool)
	var evaled string
	win := features.Windowing{
		Bind: func(_ features.WindowHandle, name string, fn any) error {
			reply = fn.(func(string, bool))
			return nil
		},
		Eval: func(_ features.WindowHandle, js string) { evaled = js },
	}
	sink, err := MakePageEventSink(win, "h")
	if err != nil {
		t.Fatal(err)
	}
	answered := false
	forget := sink.AskClose("main", func(bool) { answered = true })
	token := regexp.MustCompile(`__askClose\("([^"]+)"`).FindStringSubmatch(evaled)[1]
	forget()
	reply(token, true)
	if answered {
		t.Error("late reply answered a forgotten request")
	}
}

func readControlLine(t *testing.T, r *bufio.Reader, conn net.Conn) map[string]any {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	line, err := r.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// vhco:test window_events.controller_events -- controller gets event lines; close_reply answers the request; unknown and forgotten (late) ids get an error (T-08, T-09, T-B23)
func TestControlledMode_WindowEvents(t *testing.T) {
	r := &controlledModeRecorder{}
	cm := MakeControlledMode()
	sockPath := shortSockPath(t)
	if err := cm.StartManagementSocket(sockPath, makeTestExecutor(r, "win1")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	conn, err := net.Dial("unix", sockPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	time.Sleep(50 * time.Millisecond)
	rd := bufio.NewReader(conn)

	// create_window passes window_events through.
	conn.Write([]byte(`{"cmd":"create_window","id":"r1","params":{"window_events":true}}` + "\n"))
	readControlLine(t, rd, conn)
	if !r.createdEvents {
		t.Error("window_events param not passed to CreateWindow")
	}

	cm.Events.Notify(domain.EventWindowFocus, "win1", nil)
	ev := readControlLine(t, rd, conn)
	if ev["event"] != "window:focus" || ev["window_id"] != "win1" {
		t.Errorf("event line = %v", ev)
	}

	answered := make(chan bool, 1)
	cm.Events.AskClose("win1", func(cancel bool) { answered <- cancel })
	ask := readControlLine(t, rd, conn)
	if ask["event"] != "window:close_requested" {
		t.Fatalf("ask line = %v", ask)
	}
	conn.Write([]byte(`{"cmd":"close_reply","id":"` + ask["id"].(string) + `","cancel":true}` + "\n"))
	if rep := readControlLine(t, rd, conn); rep["id"] != ask["id"] || rep["error"] != nil {
		t.Errorf("close_reply reply = %v", rep)
	}
	select {
	case cancel := <-answered:
		if !cancel {
			t.Error("answer = false, want true")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("close_reply not delivered")
	}

	// A request decided without the controller (timeout) is forgotten: a
	// late close_reply is rejected (F23, T-B23).
	forget := cm.Events.AskClose("win1", func(bool) { t.Error("forgotten request answered") })
	late := readControlLine(t, rd, conn)
	forget()
	conn.Write([]byte(`{"cmd":"close_reply","id":"` + late["id"].(string) + `","cancel":false}` + "\n"))
	if rep := readControlLine(t, rd, conn); rep["error"] != `unknown close request "`+late["id"].(string)+`"` {
		t.Errorf("late close_reply: reply = %v, want unknown close request error", rep)
	}

	conn.Write([]byte(`{"cmd":"close_reply","id":"evt999"}` + "\n"))
	if rep := readControlLine(t, rd, conn); rep["error"] == nil {
		t.Errorf("unknown close_reply id: reply = %v, want error", rep)
	}
}
