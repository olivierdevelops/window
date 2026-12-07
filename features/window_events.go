package features

// WindowEventSink is where a window's lifecycle events go: the backend
// subprocess, a controller, or the page itself (PROP-2026-0002).
type WindowEventSink struct {
	// Notify sends a one-way lifecycle event. It must not block.
	Notify func(name, windowID string, data map[string]any)
	// AskClose asks whether the window may close. It must not block; answer
	// may be called later from any goroutine, at most once is honoured.
	AskClose func(windowID string, answer func(cancel bool))
}
