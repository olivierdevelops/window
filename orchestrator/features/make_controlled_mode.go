package orchfeatures

import (
	"fmt"
	"log"
	"sync"
	"webview_gui/features"
	"webview_gui/infra"
)

// controlEventPort is the part of infra.ControlSocket the event sink needs.
type controlEventPort interface {
	SendEvent(ev infra.ControlEvent) error
}

// controlEvents routes window lifecycle events to the controller and matches
// close_reply commands to pending close requests.
type controlEvents struct {
	mu      sync.Mutex
	port    controlEventPort // nil until the socket is started
	nextID  int
	pending map[string]func(cancel bool)
}

func (ce *controlEvents) send(name, windowID string, data map[string]any) (string, error) {
	ce.mu.Lock()
	ce.nextID++
	id := fmt.Sprintf("evt%d", ce.nextID)
	port := ce.port
	ce.mu.Unlock()
	if port == nil {
		return "", fmt.Errorf("control socket not started")
	}
	return id, port.SendEvent(infra.ControlEvent{Event: name, ID: id, WindowID: windowID, Data: data})
}

func (ce *controlEvents) sink() features.WindowEventSink {
	return features.WindowEventSink{
		Notify: func(name, windowID string, data map[string]any) {
			if _, err := ce.send(name, windowID, data); err != nil {
				log.Println("[controlled] event", name, "not sent:", err)
			}
		},
		AskClose: func(windowID string, answer func(cancel bool)) func() {
			ce.mu.Lock()
			ce.nextID++
			id := fmt.Sprintf("evt%d", ce.nextID)
			ce.pending[id] = answer
			port := ce.port
			ce.mu.Unlock()
			var err error
			if port == nil {
				err = fmt.Errorf("control socket not started")
			} else {
				err = port.SendEvent(infra.ControlEvent{Event: "window:close_requested", ID: id, WindowID: windowID})
			}
			if err != nil {
				ce.mu.Lock()
				delete(ce.pending, id)
				ce.mu.Unlock()
				answer(false)
			}
			return func() { ce.forget(id) }
		},
	}
}

// forget drops a close request decided without the controller (timeout or
// close), so a late close_reply gets "unknown close request" (F23).
func (ce *controlEvents) forget(id string) {
	ce.mu.Lock()
	delete(ce.pending, id)
	ce.mu.Unlock()
}

// reply answers a pending close request. It reports false for an unknown id.
func (ce *controlEvents) reply(id string, cancel bool) bool {
	ce.mu.Lock()
	answer, ok := ce.pending[id]
	delete(ce.pending, id)
	ce.mu.Unlock()
	if ok {
		answer(cancel)
	}
	return ok
}

// MakeControlledMode builds a ControlledMode backed by infra.ControlSocket.
func MakeControlledMode() features.ControlledMode {
	events := &controlEvents{pending: map[string]func(bool){}}

	return features.ControlledMode{
		Events: events.sink(),
		StartManagementSocket: func(sockPath string, exec features.WindowCommandExecutor) error {
			cs, cmds, err := infra.StartControlSocket(sockPath)
			if err != nil {
				return err
			}
			events.mu.Lock()
			events.port = cs
			events.mu.Unlock()

			go func() {
				defer cs.Close()
				for cmd := range cmds {
					cs.Reply(runControlCommand(cmd, exec, events))
				}
			}()

			return nil
		},
	}
}

// runControlCommand executes one controller command and returns its reply.
func runControlCommand(cmd infra.ControlCmd, exec features.WindowCommandExecutor, events *controlEvents) infra.ControlReply {
	reply := func(windowID string, err error) infra.ControlReply {
		if err != nil {
			return infra.ControlReply{ID: cmd.ID, Error: err.Error()}
		}
		return infra.ControlReply{ID: cmd.ID, WindowID: windowID}
	}

	switch cmd.Cmd {
	case "create_window":
		title, _ := cmd.Params["title"].(string)
		url, _ := cmd.Params["url"].(string)
		windowEvents, _ := cmd.Params["window_events"].(bool)
		w, h := 800, 600
		if v, ok := cmd.Params["width"].(float64); ok {
			w = int(v)
		}
		if v, ok := cmd.Params["height"].(float64); ok {
			h = int(v)
		}
		return reply(exec.CreateWindow(title, url, w, h, windowEvents))

	case "navigate":
		return reply(cmd.WindowID, exec.NavigateWindow(cmd.WindowID, cmd.URL))

	case "eval":
		return reply(cmd.WindowID, exec.EvalWindow(cmd.WindowID, cmd.JS))

	case "close":
		return reply("", exec.DestroyWindow(cmd.WindowID))

	case "close_reply":
		if !events.reply(cmd.ID, cmd.Cancel) {
			return reply("", fmt.Errorf("unknown close request %q", cmd.ID))
		}
		return infra.ControlReply{ID: cmd.ID}

	default:
		return reply("", fmt.Errorf("unknown cmd: %s", cmd.Cmd))
	}
}
