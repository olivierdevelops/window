package infra

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"webview_gui/domain"
)

// backendDisconnected is the error every pending request receives when the
// backend connection ends before the request got its final reply.
const backendDisconnected = "backend disconnected"

type SocketServer struct {
	ln       net.Listener
	cmd      *exec.Cmd // backend process; nil in tests
	conn     net.Conn
	requests *sync.Map // request id -> *replyQueue
	addr     string    // socket file; removed by Close

	mu           sync.Mutex // guards disconnected against new requests
	disconnected bool
	closeOnce    sync.Once
}

// socketAddr is the backend socket path: a socket file in the temp directory
// on every OS (Go supports AF_UNIX on Windows 10 and later).
func socketAddr() string {
	return filepath.Join(os.TempDir(), fmt.Sprintf("echo_%d.sock", os.Getpid()))
}

// StartSocketServer creates a server and starts the backend process.
// Returns the server ready to accept one connection.
func StartSocketServer(script string) (*SocketServer, error) {
	addr := socketAddr()
	os.Remove(addr)

	ln, err := net.Listen("unix", addr)
	if err != nil {
		return nil, fmt.Errorf("failed to create listener: %w", err)
	}

	cmd := GetRunScriptCMD(script, nil)
	if cmd == nil {
		ln.Close()
		os.Remove(addr)
		return nil, fmt.Errorf("failed to create command for: %s", script)
	}

	log.Println("Socket address:", addr)
	cmd.Env = append(os.Environ(), fmt.Sprintf("WINDOW_SOCK_PATH=%s", addr))
	cmd.Stdout = NewWriterWrapper("Stdout", os.Stdout)
	cmd.Stderr = NewWriterWrapper("Stderr", os.Stderr)
	// Bound how long Wait blocks on output copying if a grandchild keeps
	// the pipes open after the backend itself has exited.
	cmd.WaitDelay = 2 * time.Second

	if err := cmd.Start(); err != nil {
		ln.Close()
		os.Remove(addr)
		return nil, fmt.Errorf("failed to start backend: %w", err)
	}

	ss := &SocketServer{
		ln:       ln,
		cmd:      cmd,
		requests: &sync.Map{},
		addr:     addr,
	}

	// Wait for backend to connect
	connCh := make(chan net.Conn, 1)
	errCh := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			errCh <- err
			return
		}
		connCh <- conn
	}()

	select {
	case conn := <-connCh:
		ss.conn = conn
		log.Println(">> backend connected")
	case err := <-errCh:
		ss.Close()
		return nil, fmt.Errorf("failed to accept backend connection: %w", err)
	case <-time.After(10 * time.Second):
		ss.Close()
		return nil, fmt.Errorf("timeout waiting for backend connection")
	}

	return ss, nil
}

// Close stops the bridge: it closes the connection and the listener, kills
// the backend, waits for it to exit (no zombie) and removes the socket file.
// It is safe to call more than once.
func (ss *SocketServer) Close() {
	ss.closeOnce.Do(func() {
		if ss.conn != nil {
			ss.conn.Close()
		}
		if ss.ln != nil {
			ss.ln.Close()
		}
		if ss.cmd != nil && ss.cmd.Process != nil {
			// Reap the leader while signalling, so a zombie leader does not make
			// the process group look alive for the whole grace period.
			reaped := make(chan struct{})
			go func() { ss.cmd.Wait(); close(reaped) }()
			// Stops the backend and everything it spawned (PROP-2026-0003 F13).
			if err := StopProcessTree(ss.cmd, 3*time.Second); err != nil {
				log.Println("[backend] stop:", err)
			}
			select {
			case <-reaped:
			case <-time.After(5 * time.Second):
				log.Println("[backend] did not exit")
			}
		}
		if ss.addr != "" {
			os.Remove(ss.addr)
		}
	})
}

// HandleMessages reads backend messages until the connection ends. On a read
// error (backend exited, connection closed) it completes every pending request
// with a final done reply carrying {"error": "backend disconnected"}, closes
// the connection and returns.
func (ss *SocketServer) HandleMessages(onServerPush func(*domain.Message)) {
	defer ss.conn.Close()
	reader := bufio.NewReader(ss.conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Println("(ReadString)", err)
			ss.failPending()
			return
		}
		log.Println("[backend]:", line)

		var msg domain.Message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			log.Printf("JSON unmarshal error: %v for %q", err, line)
			continue
		}

		if onServerPush != nil && len(msg.ID) > 6 && msg.ID[:7] == "server:" {
			onServerPush(&msg)
			continue
		}

		if strings.HasPrefix(msg.ID, notifyIDPrefix) {
			// Notifications expect no reply; drop any that arrive.
			continue
		}

		val, ok := ss.requests.Load(msg.ID)
		if !ok {
			log.Printf("request ID not found: %s", msg.ID)
			continue
		}
		q, ok := val.(*replyQueue)
		if !ok {
			log.Printf("invalid queue type for ID: %s", msg.ID)
			continue
		}
		m := msg
		q.push(&m)
		if msg.Done {
			ss.requests.Delete(msg.ID)
		}
	}
}

// failPending marks the server disconnected and delivers a final error reply
// to every request still waiting for its done message.
func (ss *SocketServer) failPending() {
	ss.mu.Lock()
	ss.disconnected = true
	ss.mu.Unlock()
	ss.requests.Range(func(key, val any) bool {
		id, _ := key.(string)
		if q, ok := val.(*replyQueue); ok {
			q.push(&domain.Message{
				ID:   id,
				Data: map[string]any{"error": backendDisconnected},
				Done: true,
			})
		}
		ss.requests.Delete(key)
		return true
	})
}

func (ss *SocketServer) HandleRequest(fn string, data map[string]any, onReply func(*domain.Message)) (string, error) {
	if ss.conn == nil {
		return "", fmt.Errorf("no active connection")
	}
	if onReply == nil {
		return "", fmt.Errorf("onReply is nil")
	}

	id := uuid.NewString()
	req := domain.Message{
		ID:       id,
		Data:     data,
		Function: fn,
		Done:     true,
	}
	b, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	q := newReplyQueue()
	ss.mu.Lock()
	if ss.disconnected {
		ss.mu.Unlock()
		return "", fmt.Errorf("%s", backendDisconnected)
	}
	ss.requests.Store(id, q)
	ss.mu.Unlock()

	go q.drain(func(msg *domain.Message) {
		log.Println("GOT REPLY ->", msg.ID)
		if s, ok := msg.Data.(string); ok {
			var items map[string]any
			if err := json.Unmarshal([]byte(s), &items); err == nil {
				msg.Data = items
			}
		}
		onReply(msg)
	})

	b = append(b, '\n')
	if _, err := ss.conn.Write(b); err != nil {
		ss.requests.Delete(id)
		q.stop()
		return "", fmt.Errorf("failed to write request: %w", err)
	}

	return id, nil
}

// replyQueue is an unbounded, ordered queue of replies for one request.
// HandleMessages pushes without ever blocking or dropping; one goroutine
// (drain) delivers the replies in order. The queue ends after the first
// message with Done set (or after stop); later pushes are ignored.
type replyQueue struct {
	mu     sync.Mutex
	items  []*domain.Message
	ended  bool
	signal chan struct{} // capacity 1: "items or the end are waiting"
}

func newReplyQueue() *replyQueue {
	return &replyQueue{signal: make(chan struct{}, 1)}
}

// push appends msg; it returns false when the queue has already ended.
func (q *replyQueue) push(msg *domain.Message) bool {
	q.mu.Lock()
	if q.ended {
		q.mu.Unlock()
		return false
	}
	q.items = append(q.items, msg)
	if msg.Done {
		q.ended = true
	}
	q.mu.Unlock()
	q.wake()
	return true
}

// stop ends the queue without a final message.
func (q *replyQueue) stop() {
	q.mu.Lock()
	q.ended = true
	q.mu.Unlock()
	q.wake()
}

func (q *replyQueue) wake() {
	select {
	case q.signal <- struct{}{}:
	default: // a wake-up is already pending
	}
}

// drain delivers every queued message in order and returns once the queue
// has ended and is empty.
func (q *replyQueue) drain(deliver func(*domain.Message)) {
	for {
		q.mu.Lock()
		batch := q.items
		q.items = nil
		ended := q.ended
		q.mu.Unlock()
		for _, m := range batch {
			deliver(m)
		}
		if ended {
			q.mu.Lock()
			empty := len(q.items) == 0
			q.mu.Unlock()
			if empty {
				return
			}
			continue
		}
		<-q.signal
	}
}

// notifyIDPrefix marks one-way messages sent with Notify.
const notifyIDPrefix = "event:"

// Notify sends a one-way message to the backend. The id starts with "event:"
// and the backend must not reply to it (replies are dropped).
func (ss *SocketServer) Notify(fn string, data map[string]any) error {
	if ss.conn == nil {
		return fmt.Errorf("no active connection")
	}
	b, err := json.Marshal(domain.Message{
		ID:       notifyIDPrefix + uuid.NewString(),
		Data:     data,
		Function: fn,
		Done:     true,
		Type:     "data",
	})
	if err != nil {
		return fmt.Errorf("failed to marshal notification: %w", err)
	}
	_, err = ss.conn.Write(append(b, '\n'))
	return err
}
