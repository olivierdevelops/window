package infra

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"sync"
)

// ControlCmd is a window-management command from the backend subprocess.
type ControlCmd struct {
	Cmd      string         `json:"cmd"`
	ID       string         `json:"id"`
	WindowID string         `json:"window_id,omitempty"`
	Params   map[string]any `json:"params,omitempty"`
	URL      string         `json:"url,omitempty"`
	JS       string         `json:"js,omitempty"`
	Cancel   bool           `json:"cancel,omitempty"` // close_reply: keep the window open
}

// ControlEvent is a window lifecycle event sent to the controller.
// For window:close_requested the controller answers with a close_reply
// command that echoes ID.
type ControlEvent struct {
	Event    string         `json:"event"`
	ID       string         `json:"id"`
	WindowID string         `json:"window_id"`
	Data     map[string]any `json:"data,omitempty"`
}

// ControlReply is sent back to the backend after executing a command.
type ControlReply struct {
	ID       string `json:"id"`
	WindowID string `json:"window_id,omitempty"`
	Error    string `json:"error,omitempty"`
}

// ControlSocket accepts commands from a backend subprocess over a Unix socket.
//
// Several controllers may connect. A reply goes to the connection its command
// came from (matched by command ID, first in first out); events go to the most
// recent connection that is still open.
type ControlSocket struct {
	ln net.Listener

	mu      sync.Mutex
	latest  net.Conn              // most recent open connection; events go here
	origins map[string][]net.Conn // command ID -> connections awaiting a reply
	writeMu sync.Mutex            // serialises writes so lines never interleave
}

// controlSocketAddr is the default control socket path: a socket file in the
// temp directory on every OS (Go supports AF_UNIX on Windows 10 and later).
func controlSocketAddr() string {
	return filepath.Join(os.TempDir(), fmt.Sprintf("control_%d.sock", os.Getpid()))
}

// StartControlSocket binds a Unix socket and returns a channel of incoming commands.
// The caller must call Reply on the returned socket to respond to each command.
func StartControlSocket(sockPath string) (*ControlSocket, <-chan ControlCmd, error) {
	if sockPath == "" {
		sockPath = controlSocketAddr()
	}
	os.Remove(sockPath)
	os.Setenv("WINDOW_CONTROL_SOCK_PATH", sockPath)

	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		return nil, nil, fmt.Errorf("control socket listen: %w", err)
	}

	log.Println("Control socket:", sockPath)
	cs := &ControlSocket{ln: ln, origins: map[string][]net.Conn{}}
	ch := make(chan ControlCmd, 16)

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				close(ch)
				return
			}
			cs.mu.Lock()
			cs.latest = conn
			cs.mu.Unlock()
			go cs.readLoop(conn, ch)
		}
	}()

	return cs, ch, nil
}

// readLoop reads newline-delimited JSON commands from one connection. Lines
// have no fixed size limit.
func (cs *ControlSocket) readLoop(conn net.Conn, ch chan<- ControlCmd) {
	defer cs.forget(conn)
	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			var cmd ControlCmd
			if jerr := json.Unmarshal(line, &cmd); jerr != nil {
				log.Printf("control socket: bad JSON: %v", jerr)
			} else {
				cs.mu.Lock()
				cs.origins[cmd.ID] = append(cs.origins[cmd.ID], conn)
				cs.mu.Unlock()
				ch <- cmd
			}
		}
		if err != nil {
			if !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) {
				log.Printf("control socket: read error: %v", err)
			}
			return
		}
	}
}

// forget closes conn and drops it from the routing state.
func (cs *ControlSocket) forget(conn net.Conn) {
	conn.Close()
	cs.mu.Lock()
	defer cs.mu.Unlock()
	if cs.latest == conn {
		cs.latest = nil
	}
	for id, conns := range cs.origins {
		kept := conns[:0]
		for _, c := range conns {
			if c != conn {
				kept = append(kept, c)
			}
		}
		if len(kept) == 0 {
			delete(cs.origins, id)
		} else {
			cs.origins[id] = kept
		}
	}
}

// replyConn returns the connection the command with this ID came from,
// falling back to the most recent connection.
func (cs *ControlSocket) replyConn(id string) net.Conn {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	if conns := cs.origins[id]; len(conns) > 0 {
		conn := conns[0]
		if len(conns) == 1 {
			delete(cs.origins, id)
		} else {
			cs.origins[id] = conns[1:]
		}
		return conn
	}
	return cs.latest
}

func (cs *ControlSocket) writeLine(conn net.Conn, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	cs.writeMu.Lock()
	defer cs.writeMu.Unlock()
	_, err = conn.Write(append(b, '\n'))
	return err
}

// Reply sends a ControlReply to the controller that sent the command with
// the same ID.
func (cs *ControlSocket) Reply(r ControlReply) {
	conn := cs.replyConn(r.ID)
	if conn == nil {
		return
	}
	if err := cs.writeLine(conn, r); err != nil {
		log.Printf("control socket: reply %q: %v", r.ID, err)
	}
}

// SendEvent sends a lifecycle event line to the most recently connected
// controller. It returns an error when no controller is connected.
func (cs *ControlSocket) SendEvent(ev ControlEvent) error {
	cs.mu.Lock()
	conn := cs.latest
	cs.mu.Unlock()
	if conn == nil {
		return fmt.Errorf("no controller connected")
	}
	return cs.writeLine(conn, ev)
}

// Close shuts down the control socket.
func (cs *ControlSocket) Close() {
	cs.ln.Close()
}
