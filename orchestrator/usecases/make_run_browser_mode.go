package orchusecases

import (
	"fmt"
	"os"
	"strings"
	"webview_gui/assets"
	"webview_gui/domain"
	"webview_gui/features"
)

// MakeRunBrowserMode returns a function that opens cfg.URL (or, without a
// url, the proxy_target) in a webview with the inject_html overlay on top.
// The overlay is injected with Init, so it is added again on every page load.
func MakeRunBrowserMode(win features.Windowing, initWindow func(features.WindowHandle, *domain.AppConfig) error, cleanup Cleanup) func(*domain.AppConfig) {
	return func(cfg *domain.AppConfig) {
		defer cleanup.Run()

		target := cfg.URL
		if target == "" {
			target = os.ExpandEnv(cfg.ProxyTarget)
		}
		if target == "" {
			fatal(cleanup, "browser mode requires url (or proxy_target) to be set")
			return
		}

		uiHTML, err := os.ReadFile(cfg.InjectHTMLPath)
		if err != nil {
			fatal(cleanup, err)
			return
		}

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

		overlay := strings.ReplaceAll(string(assets.BrowserJS), "<HTML>", string(uiHTML))
		win.Init(h, onDOMReady(overlay))
		win.Navigate(h, target)
		win.Run(h)
	}
}

// onDOMReady wraps a script so it runs once the document has been parsed.
// Init scripts run at document start, before <html>'s children exist; the
// overlay script appends to document.documentElement and needs the DOM.
func onDOMReady(js string) string {
	return fmt.Sprintf(`(function(){var run=function(){
%s
};if(document.readyState==="loading"){document.addEventListener("DOMContentLoaded",run,{once:true})}else{run()}})();`, js)
}
