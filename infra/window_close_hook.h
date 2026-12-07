// Native window close hook, one implementation per OS (PROP-2026-0002).
#ifndef WVG_WINDOW_CLOSE_HOOK_H
#define WVG_WINDOW_CLOSE_HOOK_H

#include <stdint.h>

// Installs the hook on a native window (NSWindow*, GtkWindow*, HWND).
// handle is a cgo.Handle passed back to goWindowShouldClose. Returns 1 on success.
int wvg_install_close_hook(void *window, uintptr_t handle);

// Closes the native window. Must run on the UI thread.
void wvg_close_window(void *window);

// Asks the window to close as if the user clicked its close button
// (goes through the hook). Must run on the UI thread. Used by tests.
void wvg_request_close(void *window);

#endif
