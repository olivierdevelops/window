//go:build darwin || linux || windows

package infra

/*
#cgo darwin LDFLAGS: -framework Cocoa
#cgo linux pkg-config: gtk+-3.0
#cgo windows LDFLAGS: -lcomctl32
#include "window_close_hook.h"
*/
import "C"

import (
	"errors"
	"runtime/cgo"
	"unsafe"
)

// goWindowShouldClose is called by the native hook on the UI thread when the
// user tries to close a window. It returns 1 to let the close happen.
//
//export goWindowShouldClose
func goWindowShouldClose(h C.uintptr_t) C.int {
	hook, ok := cgo.Handle(h).Value().(*closeHook)
	if !ok || hook.allow.Load() {
		return 1
	}
	hook.onRequest()
	return 0
}

// InstallCloseHook makes the native close button call onRequest (on the UI
// thread) instead of closing. Call it once, on the UI thread, before Run.
// onRequest must not block.
func InstallCloseHook(h *WebviewHandle, onRequest func()) error {
	if h.closeHook != nil {
		return errors.New("close hook already installed")
	}
	win := h.WV.Window()
	if win == nil {
		return errors.New("no native window")
	}
	hook := &closeHook{onRequest: onRequest}
	// The handle lives as long as the native window; it is not deleted because
	// the toolkit may still deliver a close request while the window tears down.
	handle := cgo.NewHandle(hook)
	if C.wvg_install_close_hook(win, C.uintptr_t(handle)) == 0 {
		handle.Delete()
		return errors.New("installing native close hook failed")
	}
	h.closeHook = hook
	return nil
}

// CloseWebviewWindow closes the native window without asking, from any goroutine.
// Without an installed hook it closes the window the same way.
func CloseWebviewWindow(h *WebviewHandle) {
	if h.closeHook != nil {
		h.closeHook.allow.Store(true)
	}
	h.WV.Dispatch(func() {
		if win := h.WV.Window(); win != nil {
			C.wvg_close_window(unsafe.Pointer(win))
		}
	})
}

// requestNativeClose asks the window to close as if the user clicked its
// close button. Must run on the UI thread. Used by the GUI test.
func requestNativeClose(h *WebviewHandle) {
	if win := h.WV.Window(); win != nil {
		C.wvg_request_close(win)
	}
}
