package infra

// Tests for PROP-2026-0003 group A (T-A01 .. T-A10).

import (
	"bufio"
	"encoding/json"
	"errors"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"webview_gui/domain"
)

// vhco:test backend_bridge.handle_messages -- after the backend disconnects HandleMessages returns and every pending request gets a final done reply {"error":"backend disconnected"} (T-A01)
func TestHandleMessages_DisconnectFailsPendingAndReturns(t *testing.T) {
	ss, clientConn := makeSocketServerWithConn(t)

	replies := make(chan *domain.Message, 4)
	if _, err := ss.HandleRequest("slow", nil, func(m *domain.Message) { replies <- m }); err != nil {
		t.Fatal(err)
	}
	clientConn.SetReadDeadline(time.Now().Add(time.Second))
	bufio.NewReader(clientConn).ReadString('\n') // drain the request

	done := make(chan struct{})
	go func() { defer close(done); ss.HandleMessages(nil) }()
	clientConn.Close() // backend exits

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("HandleMessages did not return after the backend disconnected")
	}
	select {
	case m := <-replies:
		data, _ := m.Data.(map[string]any)
		if !m.Done || data["error"] != "backend disconnected" {
			t.Errorf("final reply = %+v, want done with error backend disconnected", m)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("pending request never completed")
	}
	if _, err := ss.HandleRequest("late", nil, func(*domain.Message) {}); err == nil {
		t.Error("HandleRequest after disconnect should fail")
	}
}

// vhco:test backend_bridge.handle_request -- streamed replies reach a slow onReply in order with none dropped, including the final done, and the request is then removed (T-A02)
func TestHandleRequest_StreamedRepliesNotDropped(t *testing.T) {
	ss, clientConn := makeSocketServerWithConn(t)

	const chunks = 200
	var mu sync.Mutex
	var got []int
	finished := make(chan struct{})
	id, err := ss.HandleRequest("stream", nil, func(m *domain.Message) {
		time.Sleep(time.Millisecond) // slow consumer
		data, _ := m.Data.(map[string]any)
		n, _ := data["n"].(float64)
		mu.Lock()
		got = append(got, int(n))
		mu.Unlock()
		if m.Done {
			close(finished)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	clientConn.SetReadDeadline(time.Now().Add(time.Second))
	bufio.NewReader(clientConn).ReadString('\n')
	clientConn.SetReadDeadline(time.Time{})

	go ss.HandleMessages(nil)
	for i := 0; i < chunks; i++ {
		b, _ := json.Marshal(domain.Message{ID: id, Data: map[string]any{"n": i}, Done: i == chunks-1})
		clientConn.Write(append(b, '\n'))
	}

	select {
	case <-finished:
	case <-time.After(10 * time.Second):
		t.Fatal("final done reply never delivered")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != chunks {
		t.Fatalf("delivered %d replies, want %d", len(got), chunks)
	}
	for i, n := range got {
		if n != i {
			t.Fatalf("reply %d carried n=%d: out of order", i, n)
		}
	}
	if _, ok := ss.requests.Load(id); ok {
		t.Error("request still registered after done")
	}
}

// vhco:test backend_bridge.socket_path -- backend and control sockets are files under os.TempDir() on every OS (no \\.\pipe\ path) and can be listened on (T-A03)
func TestSocketAddrs_AreTempFiles(t *testing.T) {
	pid := os.Getpid()
	cases := map[string]string{
		socketAddr():        filepath.Join(os.TempDir(), "echo_"+itoa(pid)+".sock"),
		controlSocketAddr(): filepath.Join(os.TempDir(), "control_"+itoa(pid)+".sock"),
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("addr = %q, want %q", got, want)
		}
		if strings.HasPrefix(got, `\\.\pipe\`) {
			t.Errorf("addr %q is a named pipe path", got)
		}
	}
	addr := socketAddr()
	os.Remove(addr)
	ln, err := net.Listen("unix", addr)
	if err != nil {
		t.Fatalf("listen on %s (%s): %v", addr, runtime.GOOS, err)
	}
	ln.Close()
	os.Remove(addr)
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

// vhco:test controlled_mode.control_socket -- with two controllers connected each reply goes to the connection its command came from and events go to the newest connection (T-A04)
func TestControlSocket_RepliesGoToOrigin(t *testing.T) {
	sockPath := shortTempSock(t, "ctl_or")
	cs, cmds, err := StartControlSocket(sockPath)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	dial := func() (net.Conn, *bufio.Reader) {
		c, err := net.Dial("unix", sockPath)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return c, bufio.NewReader(c)
	}
	send := func(c net.Conn, id string) {
		b, _ := json.Marshal(ControlCmd{Cmd: "eval", ID: id})
		c.Write(append(b, '\n'))
	}
	recv := func(c net.Conn, r *bufio.Reader) map[string]any {
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		json.Unmarshal([]byte(line), &m)
		return m
	}

	a, ra := dial()
	send(a, "a1")
	if c := <-cmds; c.ID != "a1" {
		t.Fatalf("got %q", c.ID)
	}
	b, rb := dial()
	send(b, "b1")
	if c := <-cmds; c.ID != "b1" {
		t.Fatalf("got %q", c.ID)
	}

	// Reply concurrently with an event to exercise the locks under -race.
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); cs.Reply(ControlReply{ID: "a1"}) }()
	go func() { defer wg.Done(); cs.Reply(ControlReply{ID: "b1"}) }()
	wg.Wait()

	if m := recv(a, ra); m["id"] != "a1" {
		t.Errorf("controller A got %v, want reply a1", m)
	}
	if m := recv(b, rb); m["id"] != "b1" {
		t.Errorf("controller B got %v, want reply b1", m)
	}
	if err := cs.SendEvent(ControlEvent{Event: "window:focus", ID: "e1"}); err != nil {
		t.Fatal(err)
	}
	if m := recv(b, rb); m["event"] != "window:focus" {
		t.Errorf("newest controller got %v, want the event", m)
	}
}

// vhco:test controlled_mode.control_socket -- a command line larger than 64 KB is read and delivered, and the loop keeps reading afterwards (T-A05)
func TestControlSocket_LargeCommand(t *testing.T) {
	sockPath := shortTempSock(t, "ctl_lg")
	cs, cmds, err := StartControlSocket(sockPath)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	conn, err := net.Dial("unix", sockPath)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	js := strings.Repeat("x", 200*1024)
	b, _ := json.Marshal(ControlCmd{Cmd: "eval", ID: "big", JS: js})
	b2, _ := json.Marshal(ControlCmd{Cmd: "eval", ID: "after"})
	go conn.Write(append(append(b, '\n'), append(b2, '\n')...))

	for _, want := range []string{"big", "after"} {
		select {
		case c := <-cmds:
			if c.ID != want {
				t.Fatalf("got %q, want %q", c.ID, want)
			}
			if want == "big" && len(c.JS) != len(js) {
				t.Fatalf("JS length %d, want %d", len(c.JS), len(js))
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("command %q not delivered", want)
		}
	}
}

// vhco:test http_server.log_middleware -- the logging writer forwards Flush to the underlying writer and Unwrap returns it, so proxied SSE streams are not buffered (T-A06)
func TestLogMiddleware_FlushAndUnwrap(t *testing.T) {
	rec := httptest.NewRecorder()
	var unwrapped http.ResponseWriter
	h := LogMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f, ok := w.(http.Flusher)
		if !ok {
			t.Fatal("middleware writer is not an http.Flusher")
		}
		w.Write([]byte("data: 1\n\n"))
		f.Flush()
		if u, ok := w.(interface{ Unwrap() http.ResponseWriter }); ok {
			unwrapped = u.Unwrap()
		}
	}))
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/events", nil))
	if !rec.Flushed {
		t.Error("Flush was not forwarded to the underlying writer")
	}
	if unwrapped != rec {
		t.Error("Unwrap did not return the underlying writer")
	}
}

// vhco:test handlers.random -- "random" rejects max <= 0, max > 2147483647 and NaN with an error instead of panicking, and still works for valid max (T-A07)
func TestBuiltinHandlers_RandomValidatesMax(t *testing.T) {
	r := BuiltinHandlers()
	for _, max := range []any{-1.0, 0.0, 1e12, math.Inf(1), math.NaN(), 2147483648.0} {
		if _, err := r.Dispatch("random", map[string]any{"max": max}); err == nil {
			t.Errorf("max=%v: expected error", max)
		}
	}
	out, err := r.Dispatch("random", map[string]any{"max": 10.0})
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := out["int"].(int64); n < 0 || n > 10 {
		t.Errorf("int = %v, want 0..10", out["int"])
	}
	if _, err := r.Dispatch("random", map[string]any{"max": 2147483647.0}); err != nil {
		t.Errorf("max=2147483647: %v", err)
	}
}

// vhco:test handlers.http_get -- "http.get" uses a client with a 15 s timeout and still fetches a URL (T-A08)
func TestBuiltinHandlers_HTTPGetTimeout(t *testing.T) {
	if httpGetClient.Timeout != 15*time.Second {
		t.Errorf("timeout = %v, want 15s", httpGetClient.Timeout)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}))
	defer srv.Close()
	out, err := BuiltinHandlers().Dispatch("http.get", map[string]any{"url": srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	if out["status"] != 200 || out["body"] != "ok" {
		t.Errorf("got %v", out)
	}
}

// vhco:test backend_bridge.close -- Close closes the connection and listener, kills and waits for the backend, removes the socket file, and is safe to call twice (T-A09)
func TestSocketServer_CloseStopsEverything(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX sleep process")
	}
	addr := shortSockPath(t, "ss_close")
	ln, err := net.Listen("unix", addr)
	if err != nil {
		t.Fatal(err)
	}
	client, server := inProcessSocketPair(t)
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	ss := &SocketServer{ln: ln, cmd: cmd, conn: server, requests: &sync.Map{}, addr: addr}

	done := make(chan struct{})
	go func() { ss.Close(); ss.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Close did not return")
	}
	if cmd.ProcessState == nil {
		t.Error("backend was not waited for")
	}
	if _, err := os.Stat(addr); !os.IsNotExist(err) {
		t.Errorf("socket file still present: %v", err)
	}
	if _, err := ln.Accept(); err == nil {
		t.Error("listener still open")
	}
	client.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := client.Read(make([]byte, 1)); err == nil {
		t.Error("connection still open")
	}
}

// vhco:test windowing.bind -- a bound function that panics returns an error instead of crashing, and the wrapper keeps the original argument types and results (T-A10)
func TestRecoverBinding(t *testing.T) {
	errT := reflect.TypeOf((*error)(nil)).Elem()

	// value-only func -> (value, error); panic becomes an error.
	w := recoverBinding("div", func(a, b int) int { return a / b })
	wt := reflect.TypeOf(w)
	if wt.NumIn() != 2 || wt.In(0) != reflect.TypeOf(0) || wt.NumOut() != 2 || wt.Out(1) != errT {
		t.Fatalf("wrapper type = %v", wt)
	}
	f := w.(func(int, int) (int, error))
	if v, err := f(6, 3); v != 2 || err != nil {
		t.Errorf("f(6,3) = %v, %v", v, err)
	}
	if _, err := f(1, 0); err == nil || !strings.Contains(err.Error(), "panic in div") {
		t.Errorf("f(1,0) err = %v, want recovered panic", err)
	}

	// (value, error) keeps its type and passes the error through.
	sentinel := errors.New("boom")
	g := recoverBinding("g", func(s string) (string, error) { return s, sentinel }).(func(string) (string, error))
	if v, err := g("x"); v != "x" || err != sentinel {
		t.Errorf("g = %v, %v", v, err)
	}

	// no results -> error.
	h := recoverBinding("h", func(m map[string]any) { panic("bad") }).(func(map[string]any) error)
	if err := h(nil); err == nil {
		t.Error("h: expected error from panic")
	}

	// error-only stays error; nil stays nil.
	e := recoverBinding("e", func() error { return nil }).(func() error)
	if err := e(); err != nil {
		t.Errorf("e = %v", err)
	}

	// variadic is preserved.
	v := recoverBinding("v", func(xs ...int) int { return len(xs) }).(func(...int) (int, error))
	if n, err := v(1, 2, 3); n != 3 || err != nil {
		t.Errorf("v = %v, %v", n, err)
	}

	// things webview rejects pass through unchanged.
	if s := recoverBinding("s", "not a func"); s != "not a func" {
		t.Errorf("non-func changed: %v", s)
	}
}
