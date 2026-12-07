package orchusecases

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"

	"webview_gui/domain"
	"webview_gui/features"
)

// fakeWinAndSrv builds minimal fake Windowing and StaticServer for testing run modes.
// win.Run is a no-op so mode functions return immediately.
type runRecorder struct {
	newCalls      int
	runCalled     bool
	navigateURLs  []string
	evalJS        []string
	destroyCalled int
	initJS        []string
	closeCalls    int
	onFail        func()
	initCalled    bool
	initHandle    features.WindowHandle
	initCfg       *domain.AppConfig
	listenAddr    string
	buildMuxCfg   features.StaticMuxConfig
	resolvedPort  int
	boundPort     int   // what the fake Listen reports as bound (0: the resolved port)
	listenErr     error // what the fake Listen returns
}

func fakeWinForMode(r *runRecorder, handle features.WindowHandle) features.Windowing {
	return features.Windowing{
		New: func(title string, size *domain.WindowSize, debug bool) (features.WindowHandle, error) {
			r.newCalls++
			return handle, nil
		},
		Destroy:   func(h features.WindowHandle) { r.destroyCalled++ },
		Navigate:  func(h features.WindowHandle, url string) { r.navigateURLs = append(r.navigateURLs, url) },
		Eval:      func(h features.WindowHandle, js string) { r.evalJS = append(r.evalJS, js) },
		Bind:      func(h features.WindowHandle, name string, fn any) error { return nil },
		Init:      func(h features.WindowHandle, js string) { r.initJS = append(r.initJS, js) },
		Run:       func(h features.WindowHandle) { r.runCalled = true },
		SetTitle:  func(h features.WindowHandle, title string) {},
		SendEvent: func(h features.WindowHandle, id string, data any) {},
		Close:     func(h features.WindowHandle) { r.closeCalls++ },
		InterceptClose: func(h features.WindowHandle, onRequest func()) error {
			return nil
		},
	}
}

func fakeSrvForMode(r *runRecorder, port int) features.StaticServer {
	return features.StaticServer{
		ResolvePort: func() (int, error) {
			r.resolvedPort = port
			return port, nil
		},
		BuildMux: func(cfg features.StaticMuxConfig) *http.ServeMux {
			r.buildMuxCfg = cfg
			return http.NewServeMux()
		},
		Listen: func(addr string, handler http.Handler, onFail func()) (int, error) {
			r.listenAddr = addr
			r.onFail = onFail
			if r.listenErr != nil {
				return 0, r.listenErr
			}
			if r.boundPort != 0 {
				return r.boundPort, nil
			}
			return port, nil
		},
		WaitForServer: func(addr string) error {
			return nil
		},
	}
}

func fakeInitWindow(r *runRecorder) func(features.WindowHandle, *domain.AppConfig) error {
	return func(h features.WindowHandle, cfg *domain.AppConfig) error {
		r.initCalled = true
		r.initHandle = h
		r.initCfg = cfg
		return nil
	}
}

// ---- MakeRunServerMode ----

func TestRunServerMode_ResolvesPort(t *testing.T) {
	r := &runRecorder{}
	win := fakeWinForMode(r, "h1")
	srv := fakeSrvForMode(r, 18081)
	run := MakeRunServerMode(win, srv, fakeInitWindow(r), MakeCleanup())
	run(&domain.AppConfig{Title: "T", HTML: "<html/>"})
	if r.resolvedPort != 18081 {
		t.Errorf("resolvedPort = %d, want 18081", r.resolvedPort)
	}
}

func TestRunServerMode_ListensOnPort(t *testing.T) {
	r := &runRecorder{}
	win := fakeWinForMode(r, "h1")
	srv := fakeSrvForMode(r, 18082)
	MakeRunServerMode(win, srv, fakeInitWindow(r), MakeCleanup())(&domain.AppConfig{HTML: "<html/>"})
	if r.listenAddr != ":18082" {
		t.Errorf("listenAddr = %q, want :18082", r.listenAddr)
	}
}

func TestRunServerMode_NavigatesToLocalHost(t *testing.T) {
	r := &runRecorder{}
	win := fakeWinForMode(r, "h1")
	srv := fakeSrvForMode(r, 18083)
	MakeRunServerMode(win, srv, fakeInitWindow(r), MakeCleanup())(&domain.AppConfig{HTML: "<html/>"})
	if len(r.navigateURLs) == 0 {
		t.Fatal("Navigate not called")
	}
	if !strings.HasPrefix(r.navigateURLs[0], "http://127.0.0.1:18083") {
		t.Errorf("Navigate URL = %q, want http://127.0.0.1:18083...", r.navigateURLs[0])
	}
}

func TestRunServerMode_CallsInitWindow(t *testing.T) {
	r := &runRecorder{}
	win := fakeWinForMode(r, "h1")
	srv := fakeSrvForMode(r, 18084)
	cfg := &domain.AppConfig{HTML: "<html/>"}
	MakeRunServerMode(win, srv, fakeInitWindow(r), MakeCleanup())(cfg)
	if !r.initCalled {
		t.Error("initWindow not called")
	}
	if r.initCfg != cfg {
		t.Error("initWindow called with wrong config")
	}
}

func TestRunServerMode_CallsRun(t *testing.T) {
	r := &runRecorder{}
	win := fakeWinForMode(r, "h1")
	srv := fakeSrvForMode(r, 18085)
	MakeRunServerMode(win, srv, fakeInitWindow(r), MakeCleanup())(&domain.AppConfig{HTML: "<html/>"})
	if !r.runCalled {
		t.Error("win.Run not called")
	}
}

func TestRunServerMode_PassesStaticDirsToMux(t *testing.T) {
	r := &runRecorder{}
	win := fakeWinForMode(r, "h1")
	srv := fakeSrvForMode(r, 18086)
	cfg := &domain.AppConfig{
		HTML: "<html/>",
		Dirs: map[string]string{"/static": "./static"},
	}
	MakeRunServerMode(win, srv, fakeInitWindow(r), MakeCleanup())(cfg)
	if r.buildMuxCfg.HTML != "<html/>" {
		t.Errorf("BuildMux HTML = %q", r.buildMuxCfg.HTML)
	}
	if r.buildMuxCfg.Dirs["/static"] != "./static" {
		t.Errorf("BuildMux Dirs = %v", r.buildMuxCfg.Dirs)
	}
}

// ---- MakeRunURLMode ----

func TestRunURLMode_NavigatesToConfigURL(t *testing.T) {
	r := &runRecorder{}
	win := fakeWinForMode(r, "h1")
	cfg := &domain.AppConfig{URL: "https://example.com"}
	MakeRunURLMode(win, fakeInitWindow(r), MakeCleanup())(cfg)
	if len(r.navigateURLs) == 0 {
		t.Fatal("Navigate not called")
	}
	if r.navigateURLs[0] != "https://example.com" {
		t.Errorf("Navigate URL = %q, want https://example.com", r.navigateURLs[0])
	}
}

func TestRunURLMode_CallsInitWindow(t *testing.T) {
	r := &runRecorder{}
	win := fakeWinForMode(r, "h1")
	cfg := &domain.AppConfig{URL: "https://example.com"}
	MakeRunURLMode(win, fakeInitWindow(r), MakeCleanup())(cfg)
	if !r.initCalled {
		t.Error("initWindow not called")
	}
}

func TestRunURLMode_CallsRun(t *testing.T) {
	r := &runRecorder{}
	win := fakeWinForMode(r, "h1")
	MakeRunURLMode(win, fakeInitWindow(r), MakeCleanup())(&domain.AppConfig{URL: "https://x.com"})
	if !r.runCalled {
		t.Error("win.Run not called")
	}
}

// ---- MakeRunProxyMode ----

func TestRunProxyMode_FallsBackToURLMode_WhenNoProxyTarget(t *testing.T) {
	r := &runRecorder{}
	win := fakeWinForMode(r, "h1")
	srv := fakeSrvForMode(r, 18087)
	cfg := &domain.AppConfig{URL: "https://fallback.example.com"}
	MakeRunProxyMode(win, srv, fakeInitWindow(r), MakeCleanup())(cfg)
	if len(r.navigateURLs) == 0 {
		t.Fatal("Navigate not called")
	}
	if r.navigateURLs[0] != "https://fallback.example.com" {
		t.Errorf("Navigate URL = %q, want https://fallback.example.com", r.navigateURLs[0])
	}
}

func TestRunProxyMode_ListensAndNavigates_WhenProxyTargetSet(t *testing.T) {
	r := &runRecorder{}
	win := fakeWinForMode(r, "h1")
	srv := fakeSrvForMode(r, 18088)
	// Use a fixed port in the target so no port allocation happens
	cfg := &domain.AppConfig{ProxyTarget: "http://127.0.0.1:19999"}
	MakeRunProxyMode(win, srv, fakeInitWindow(r), MakeCleanup())(cfg)
	if r.listenAddr != ":18088" {
		t.Errorf("listenAddr = %q, want :18088", r.listenAddr)
	}
	if len(r.navigateURLs) == 0 {
		t.Fatal("Navigate not called")
	}
	if !strings.HasPrefix(r.navigateURLs[0], "http://127.0.0.1:18088") {
		t.Errorf("Navigate URL = %q", r.navigateURLs[0])
	}
}

func TestRunProxyMode_ExpandsEnvVars(t *testing.T) {
	os.Setenv("TEST_PROXY_PORT", "19998")
	defer os.Unsetenv("TEST_PROXY_PORT")

	r := &runRecorder{}
	win := fakeWinForMode(r, "h1")
	srv := fakeSrvForMode(r, 18089)
	cfg := &domain.AppConfig{ProxyTarget: "http://127.0.0.1:${TEST_PROXY_PORT}"}
	MakeRunProxyMode(win, srv, fakeInitWindow(r), MakeCleanup())(cfg)
	// Should expand env var and proceed (no fatal since port is specified)
	if r.runCalled == false {
		t.Error("expected win.Run to be called")
	}
}

// ---- PROP-2026-0005: bind once, use the bound port ----

// vhco:test run_modes.bind_once -- server and proxy modes navigate to the port Listen bound, not the one ResolvePort suggested (PROP-2026-0005 T-02)
func TestRunModes_NavigateToBoundPort(t *testing.T) {
	for name, run := range map[string]func(features.Windowing, features.StaticServer, *runRecorder){
		"server": func(w features.Windowing, s features.StaticServer, r *runRecorder) {
			MakeRunServerMode(w, s, fakeInitWindow(r), MakeCleanup())(&domain.AppConfig{HTML: "<html/>"})
		},
		"proxy": func(w features.Windowing, s features.StaticServer, r *runRecorder) {
			MakeRunProxyMode(w, s, fakeInitWindow(r), MakeCleanup())(&domain.AppConfig{ProxyTarget: "http://127.0.0.1:19999"})
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := &runRecorder{boundPort: 41234}
			run(fakeWinForMode(r, "h1"), fakeSrvForMode(r, 0), r)
			if r.listenAddr != ":0" {
				t.Errorf("listenAddr = %q, want :0 (the OS picks at bind)", r.listenAddr)
			}
			if len(r.navigateURLs) == 0 || !strings.HasPrefix(r.navigateURLs[0], "http://127.0.0.1:41234") {
				t.Errorf("Navigate = %v, want http://127.0.0.1:41234", r.navigateURLs)
			}
		})
	}
}

// vhco:test run_modes.bind_once -- a bind error stops server mode with exit 1 before any window opens (PROP-2026-0005 R2)
func TestRunServerMode_BindErrorIsFatal(t *testing.T) {
	codes := captureExit(t)
	r := &runRecorder{listenErr: errors.New("listen tcp :8080: bind: address already in use")}
	MakeRunServerMode(fakeWinForMode(r, "h1"), fakeSrvForMode(r, 8080), fakeInitWindow(r), MakeCleanup())(&domain.AppConfig{HTML: "<html/>"})
	select {
	case code := <-codes:
		if code != 1 {
			t.Errorf("exit code = %d, want 1", code)
		}
	default:
		t.Fatal("bind error did not exit")
	}
	if len(r.navigateURLs) != 0 || r.runCalled {
		t.Error("window opened despite the bind error")
	}
}
