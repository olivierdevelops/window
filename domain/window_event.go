package domain

// Window lifecycle event names sent to the program connected to a window
// when window_events is on (PROP-2026-0002).
const (
	EventWindowReady          = "window:ready"
	EventWindowFocus          = "window:focus"
	EventWindowBlur           = "window:blur"
	EventWindowResize         = "window:resize"
	EventWindowCloseRequested = "window:close_requested"
	EventWindowClosed         = "window:closed"
)

// MainWindowID is the window_id of the single window in config (non-controlled) modes.
const MainWindowID = "main"

// IsPageLifecycleEvent reports whether name is an event the page script may report.
// close_requested and closed are raised by the window layer, never by the page.
func IsPageLifecycleEvent(name string) bool {
	switch name {
	case EventWindowReady, EventWindowFocus, EventWindowBlur, EventWindowResize:
		return true
	}
	return false
}
