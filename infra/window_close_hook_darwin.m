// macOS close hook: adds windowShouldClose: to the window's delegate class
// (webview only implements windowWillClose:) and asks Go before closing.
#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>
#include "window_close_hook.h"
#include "_cgo_export.h"

static char wvg_hook_key; // address used as the associated-object key

static BOOL wvg_window_should_close(id self, SEL cmd, NSWindow *sender) {
    NSNumber *n = objc_getAssociatedObject(sender, &wvg_hook_key);
    if (n == nil) {
        return YES; // not one of our hooked windows
    }
    return goWindowShouldClose((uintptr_t)[n unsignedLongLongValue]) ? YES : NO;
}

int wvg_install_close_hook(void *window, uintptr_t handle) {
    NSWindow *w = (__bridge NSWindow *)window;
    id delegate = [w delegate];
    if (delegate == nil) {
        return 0;
    }
    char types[8];
    snprintf(types, sizeof types, "%s@:@", @encode(BOOL));
    // The delegate class is shared by every webview window; the method looks
    // up its per-window hook through the associated object, so replacing it
    // again for a second window is harmless.
    class_replaceMethod(object_getClass(delegate), @selector(windowShouldClose:),
                        (IMP)wvg_window_should_close, types);
    objc_setAssociatedObject(w, &wvg_hook_key,
                             [NSNumber numberWithUnsignedLongLong:handle],
                             OBJC_ASSOCIATION_RETAIN_NONATOMIC);
    return 1;
}

void wvg_request_close(void *window) {
    [(__bridge NSWindow *)window performClose:nil];
}

void wvg_close_window(void *window) {
    // -close does not consult windowShouldClose:, unlike -performClose:.
    [(__bridge NSWindow *)window close];
}
