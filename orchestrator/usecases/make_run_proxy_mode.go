package orchusecases

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sync/atomic"
	"webview_gui/domain"
	"webview_gui/features"
	"webview_gui/infra"
)

// MakeRunProxyMode returns a function that runs the app in proxy mode:
// forwards requests to a target URL (optionally starting a subprocess first).
// When the window's Run returns, the proxy command is stopped with its whole
// process tree and cleanup (which closes the backend bridge) runs.
func MakeRunProxyMode(win features.Windowing, srv features.StaticServer, initWindow func(features.WindowHandle, *domain.AppConfig) error, cleanup Cleanup) func(*domain.AppConfig) {
	return func(cfg *domain.AppConfig) {
		if cfg.ProxyTarget == "" {
			if cfg.URL != "" {
				MakeRunURLMode(win, initWindow, cleanup)(cfg)
				return
			}
			fatal(cleanup, "proxy mode requires proxy_target to be set")
			return
		}
		defer cleanup.Run()

		expandedTarget := os.ExpandEnv(cfg.ProxyTarget)
		target, err := url.Parse(expandedTarget)
		if err != nil {
			fatal(cleanup, "invalid proxy_target:", err)
			return
		}

		if target.Port() == "0" || target.Port() == "" {
			port, err := infra.GetFreePort()
			if err != nil {
				fatal(cleanup, "failed to get free port:", err)
				return
			}
			target.Host = fmt.Sprintf("%s:%d", target.Hostname(), port)
			os.Setenv("PORT", fmt.Sprintf("%d", port))
		}

		proxy := &httputil.ReverseProxy{
			Director: func(req *http.Request) {
				req.URL.Scheme = target.Scheme
				req.URL.Host = target.Host
				req.Host = target.Host
			},
			FlushInterval: -1,
			Transport:     &http.Transport{DisableCompression: true},
		}

		mux := http.NewServeMux()
		mux.Handle("/", proxy)

		port, err := srv.ResolvePort()
		if err != nil {
			fatal(cleanup, err)
			return
		}
		addr := fmt.Sprintf(":%d", port)

		slot := &windowSlot{}
		// Bind now and use the port actually held: choosing a port first and
		// binding it later lets another process take it (PROP-2026-0005).
		port, err = srv.Listen(addr, infra.LogMiddleware(mux), onServerFail(win, slot, cleanup, addr))
		if err != nil {
			fatal(cleanup, err)
			return
		}
		log.Printf("Address: http://127.0.0.1:%d → proxying to %s", port, cfg.ProxyTarget)

		if cfg.ProxyCommand != "" {
			cmd := infra.GetRunScriptCMD(cfg.ProxyCommand, nil)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Start(); err != nil {
				fatal(cleanup, "failed to start proxy command:", err)
				return
			}
			var stopping atomic.Bool
			cleanup.Add(func() {
				stopping.Store(true)
				if err := infra.StopProcessTree(cmd, ProcessStopGrace); err != nil {
					log.Println("stopping proxy command:", err)
				}
			})
			go func() {
				err := cmd.Wait()
				if stopping.Load() {
					return // we stopped it; whoever did decides the exit code
				}
				if err != nil {
					log.Println("proxy command exited:", err)
				}
				cleanup.Run()
				exitProcess(0)
			}()
			if err := srv.WaitForServer(target.Host); err != nil {
				fatal(cleanup, err)
				return
			}
			log.Println("connected to server, opening window")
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
