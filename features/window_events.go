package features

// WindowEventSink is where a window's lifecycle events go: the backend
// subprocess, a controller, or the page itself (PROP-2026-0002).
type WindowEventSink struct {
	// Notify sends a one-way lifecycle event. It must not block.
	Notify func(name, windowID string, data map[string]any)
	// AskClose asks whether the window may close. It must not block; answer
	// may be called later from any goroutine, at most once is honoured.
	// The returned forget is called when the request was decided without the
	// sink (timeout or an unasked close): the sink must drop the pending
	// request so a late reply is rejected (PROP-2026-0003 F23). forget must
	// not block and may be called more than once.
	AskClose func(windowID string, answer func(cancel bool)) (forget func())
}
