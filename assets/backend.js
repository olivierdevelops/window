(function () {

    // Never throws: circular objects, BigInt and other values JSON cannot
    // encode fall back to String(x), so the original console always runs.
    function safeStringify(x) {
        try {
            const s = JSON.stringify(x);
            return typeof s === "string" ? s : String(x);
        } catch (_) {
            try { return String(x); } catch (_) { return "[unprintable]"; }
        }
    }

    const levels = ["log", "warn", "error", "info"];
    levels.forEach(level => {
        const orig = console[level];
        console[level] = function (...args) {
            try {
                logFromJS(level, args.map(a => safeStringify(a)).join(" "));
            } catch (_) { }
            if (orig) orig.apply(console, args);
        };
    });

    window.onerror = function (msg, src, line, col) {
        logFromJS("error", msg + " @" + src + ":" + line + ":" + col);
    };

    window.onunhandledrejection = function (e) {
        logFromJS("error", "UnhandledPromise: " + e.reason);
    };
})();

let __backendCallSeq = 0;

function __backendEventId() {
    __backendCallSeq += 1;
    let rand = "";
    try {
        if (typeof crypto !== "undefined" && crypto.randomUUID) rand = crypto.randomUUID();
    } catch (_) { }
    if (!rand) rand = Date.now().toString(36) + "-" + Math.random().toString(36).slice(2);
    return "backend:result:" + rand + "-" + __backendCallSeq;
}

class Backend {
    constructor() {
    }

    /**
    * Calls a backend function. onReply (optional) is called once per reply
    * chunk with ({data, err}), or (null, err) when the call itself fails.
    * The returned promise resolves after the final reply (done) or after an
    * {err} answer, and rejects when __CALL_BACKEND throws or rejects.
    *
    * Internal contract: the page creates the reply event id and listens on it
    * BEFORE calling __CALL_BACKEND(name, params, eventId), so no reply is lost.
    *
    * @param {string} name
    * @param {Map<string, any>} params
    * @returns {Promise<void>}
    */
    call(name, params, onReply) {
        const reply = typeof onReply === "function" ? onReply : function () { };
        return new Promise((resolve, reject) => {
            const eventId = __backendEventId();
            let settled = false;

            const cleanup = () => window.removeEventListener(eventId, listener);
            const finish = () => {
                if (settled) return;
                settled = true;
                cleanup();
                resolve();
            };
            const fail = (err) => {
                if (settled) return;
                settled = true;
                cleanup();
                try { reply(null, err); } catch (e) { console.log("[unexpected error]", `${e}`); }
                reject(err);
            };

            // Subprocess/socket backend: replies stream in as events keyed by
            // eventId; the detail is the full reply envelope.
            function listener(ev) {
                if (settled) return;
                const detail = (ev && ev.detail) || {};
                if (detail.type === "eval") {
                    try {
                        (0, eval)(String(detail.code || ""));
                    } catch (e) {
                        console.log("[backend eval error]", `${e}`);
                    }
                } else {
                    const data = detail.data;
                    const err = detail.err || (data && typeof data === "object" ? data.error : undefined);
                    try {
                        reply({ data, err });
                    } catch (e) {
                        console.log("[unexpected error]", `${e}`);
                    }
                }
                if (detail.done) finish();
            }
            window.addEventListener(eventId, listener);

            let pending;
            try {
                pending = __CALL_BACKEND(name, params || {}, eventId);
            } catch (e) {
                fail(e);
                return;
            }
            Promise.resolve(pending).then((res) => {
                if (settled) return;
                const { err, result } = res || {};
                if (err) {
                    // The call was refused (unknown handler, bridge error):
                    // report it to the callback and settle, as before.
                    settled = true;
                    cleanup();
                    try { reply(null, err); } catch (e) { console.log("[unexpected error]", `${e}`); }
                    resolve();
                    return;
                }
                // In-process Go handler: result is returned synchronously, no
                // streaming event.
                if (typeof result !== "undefined") {
                    settled = true;
                    cleanup();
                    try { reply({ data: result }); } catch (e) { console.log("[unexpected error]", `${e}`); }
                    resolve();
                }
            }, (e) => fail(e));
        });
    }

    onEvent(eventId, onReply) {
        window.addEventListener(eventId, (e) => {
            const { detail } = e;
            onReply(detail)
        })
    }
}

const BACKEND = new Backend()
