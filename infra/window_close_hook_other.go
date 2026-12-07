//go:build !darwin && !linux && !windows

package infra

import "errors"

// InstallCloseHook is not supported on this OS.
func InstallCloseHook(h *WebviewHandle, onRequest func()) error {
	return errors.New("close hook not supported on this OS")
}

// CloseWebviewWindow ends the window's run loop.
func CloseWebviewWindow(h *WebviewHandle) {
	h.WV.Dispatch(func() { h.WV.Terminate() })
}
