// Win32 close hook: a window subclass sees WM_CLOSE before webview's own
// window procedure (which calls DestroyWindow straight away).
#include <windows.h>
#include <commctrl.h>
#include "window_close_hook.h"
#include "_cgo_export.h"

#define WVG_SUBCLASS_ID 0x57564731 /* "WVG1" */

static LRESULT CALLBACK wvg_subclass_proc(HWND hwnd, UINT msg, WPARAM wp, LPARAM lp,
                                          UINT_PTR id, DWORD_PTR ref) {
    if (msg == WM_CLOSE && !goWindowShouldClose((uintptr_t)ref)) {
        return 0; // blocked; Go decides later
    }
    if (msg == WM_NCDESTROY) {
        RemoveWindowSubclass(hwnd, wvg_subclass_proc, id);
    }
    return DefSubclassProc(hwnd, msg, wp, lp);
}

int wvg_install_close_hook(void *window, uintptr_t handle) {
    if (window == NULL) {
        return 0;
    }
    return SetWindowSubclass((HWND)window, wvg_subclass_proc, WVG_SUBCLASS_ID,
                             (DWORD_PTR)handle) ? 1 : 0;
}

void wvg_request_close(void *window) {
    PostMessageW((HWND)window, WM_CLOSE, 0, 0);
}

void wvg_close_window(void *window) {
    // Goes through the subclass, which now allows it, then webview's WM_CLOSE.
    PostMessageW((HWND)window, WM_CLOSE, 0, 0);
}
