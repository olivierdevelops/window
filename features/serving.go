package features

import "net/http"

// StaticServer builds and serves static HTTP content.
type StaticServer struct {
	BuildMux func(cfg StaticMuxConfig) *http.ServeMux
	// Listen binds addr before returning and serves on it; it returns the bound
	// port (the OS's pick for port 0) or the bind error.
	Listen        func(addr string, handler http.Handler, onFail func()) (int, error)
	ResolvePort   func() (int, error)
	WaitForServer func(addr string) error
}

type StaticMuxConfig struct {
	HTML      string
	EntryPath string
	Dirs      map[string]string
	Files     map[string]string
}
