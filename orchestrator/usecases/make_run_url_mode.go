package orchusecases

import (
	"webview_gui/domain"
	"webview_gui/features"
)

// MakeRunURLMode returns a function that opens a webview navigating to cfg.URL.
// cleanup (which closes the backend bridge) runs when the window's Run returns.
func MakeRunURLMode(win features.Windowing, initWindow func(features.WindowHandle, *domain.AppConfig) error, cleanup Cleanup) func(*domain.AppConfig) {
	return func(cfg *domain.AppConfig) {
		defer cleanup.Run()

		h, err := win.New(cfg.Title, cfg.Size, cfg.DebugMode)
		if err != nil {
			fatal(cleanup, err)
			return
		}
		defer win.Destroy(h)

		if err := initWindow(h, cfg); err != nil {
			fatal(cleanup, err)
			return
		}

		win.Navigate(h, cfg.URL)
		win.Run(h)
	}
}
