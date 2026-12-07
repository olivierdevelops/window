// Window lifecycle events (PROP-2026-0002). Injected only when window_events is on.
// Reports ready/focus/blur/resize to the window layer, and exposes:
//   WINDOW.close()                      close now, without asking
//   "window:close_requested" DOM event  cancelable; preventDefault() keeps the
//                                       window open (only when no backend is connected)
(function () {
    if (window.WINDOW && window.WINDOW.__lifecycle) return;

    function send(name, data) {
        try { __window_event(name, data || {}); } catch (_) {}
    }

    window.WINDOW = window.WINDOW || {};
    window.WINDOW.__lifecycle = true;
    window.WINDOW.close = function () { return __window_close(); };
    window.WINDOW.__askClose = function (token, windowID) {
        var prevented = false;
        try {
            var ev = new CustomEvent('window:close_requested', {
                cancelable: true,
                detail: { window_id: windowID },
            });
            prevented = !window.dispatchEvent(ev);
        } catch (_) {
            prevented = false;
        }
        __window_close_reply(token, prevented);
    };

    window.addEventListener('focus', function () { send('window:focus'); });
    window.addEventListener('blur', function () { send('window:blur'); });

    var resizeTimer = null;
    window.addEventListener('resize', function () {
        clearTimeout(resizeTimer);
        resizeTimer = setTimeout(function () {
            send('window:resize', { width: window.innerWidth, height: window.innerHeight });
        }, 150);
    });

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', function () { send('window:ready'); });
    } else {
        send('window:ready');
    }
})();
