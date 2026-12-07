// GTK close hook: a delete-event handler that returns TRUE blocks the close
// (webview only connects "destroy").
#include <gtk/gtk.h>
#include "window_close_hook.h"
#include "_cgo_export.h"

static gboolean wvg_on_delete_event(GtkWidget *widget, GdkEvent *event, gpointer data) {
    (void)widget;
    (void)event;
    return goWindowShouldClose((uintptr_t)data) ? FALSE : TRUE;
}

int wvg_install_close_hook(void *window, uintptr_t handle) {
    if (window == NULL) {
        return 0;
    }
    g_signal_connect(G_OBJECT(window), "delete-event",
                     G_CALLBACK(wvg_on_delete_event), (gpointer)handle);
    return 1;
}

void wvg_request_close(void *window) {
    gtk_window_close(GTK_WINDOW(window));
}

void wvg_close_window(void *window) {
    // Emits delete-event; the hook now allows it, so GTK destroys the window.
    gtk_window_close(GTK_WINDOW(window));
}
