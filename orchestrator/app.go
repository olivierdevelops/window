package orchestrator

import (
	"os"
	"webview_gui/domain"
	orchfeatures "webview_gui/orchestrator/features"
	orchusecases "webview_gui/orchestrator/usecases"
)

// Run wires all features together and dispatches to the configured run mode.
// The backend bridge is closed when the mode returns, on a fatal error, and
// on SIGINT/SIGTERM (exit 130/143), so backends are never orphaned (F12).
func Run(cfg *domain.AppConfig) {
	win := orchfeatures.MakeWindowing()
	srv := orchfeatures.MakeStaticServer()
	bridge := orchfeatures.MakeBackendBridge()
	ctrl := orchfeatures.MakeControlledMode()

	cleanup := orchusecases.MakeCleanup()
	cleanup.Add(bridge.Close)
	stopSignals := orchusecases.MakeWatchSignals(cleanup, os.Exit)
	defer stopSignals()
	defer cleanup.Run()

	initWindow := orchusecases.MakeInitWindow(win, bridge)

	switch cfg.Mode {
	case domain.ModeBrowser:
		orchusecases.MakeRunBrowserMode(win, initWindow, cleanup)(cfg)
	case domain.ModeProxy:
		orchusecases.MakeRunProxyMode(win, srv, initWindow, cleanup)(cfg)
	case domain.ModeURL:
		orchusecases.MakeRunURLMode(win, initWindow, cleanup)(cfg)
	case domain.ModeControlled:
		orchusecases.MakeRunControlledMode(win, ctrl, cleanup)(cfg)
	case domain.ModeWASM:
		orchusecases.MakeRunWASMMode(win, srv, cleanup)(cfg)
	default:
		orchusecases.MakeRunServerMode(win, srv, initWindow, cleanup)(cfg)
	}
}
