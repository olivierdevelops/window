package orchusecases

import (
	"fmt"
	"os"
	"time"
	"webview_gui/domain"
	"webview_gui/features"
	"webview_gui/infra"
)

// MakeRunServerMode returns a function that runs the app in server mode:
// starts a local HTTP server and opens a webview pointing to it. cleanup
// (which closes the backend bridge) runs when the window's Run returns.
func MakeRunServerMode(win features.Windowing, srv features.StaticServer, initWindow func(features.WindowHandle, *domain.AppConfig) error, cleanup Cleanup) func(*domain.AppConfig) {
	return func(cfg *domain.AppConfig) {
		defer cleanup.Run()

		port, err := srv.ResolvePort()
		if err != nil {
			fatal(cleanup, err)
			return
		}
		addr := fmt.Sprintf(":%d", port)

		mux := srv.BuildMux(features.StaticMuxConfig{
			HTML:      cfg.HTML,
			EntryPath: cfg.EntryPath,
			Dirs:      cfg.Dirs,
			Files:     cfg.Files,
		})

		slot := &windowSlot{}
		srv.Listen(addr, infra.LogMiddleware(mux), onServerFail(win, slot, cleanup, addr))

		if os.Getenv("DEV_MODE") == "1" {
			for {
				time.Sleep(200 * time.Millisecond)
			}
		}

		h, err := win.New(cfg.Title, cfg.Size, cfg.DebugMode)
		if err != nil {
			fatal(cleanup, err)
			return
		}
		slot.set(h)
		defer win.Destroy(h)

		if err := initWindow(h, cfg); err != nil {
			fatal(cleanup, err)
			return
		}

		win.Navigate(h, fmt.Sprintf("http://127.0.0.1:%d", port))
		win.Run(h)
	}
}
