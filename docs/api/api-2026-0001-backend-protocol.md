---
document_id: API-2026-0001
title: "Backend Protocol"
document_type: api
status: active

created_date: 2026-05-29
last_updated: 2026-12-07
document_revision: 4

authors:
  - Olivier

owner: Olivier
reviewers:
  - Olivier

systems:
  - webview_gui

components:
  - backend-socket-bridge

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows

audience:
  - backend-authors

scope: "The socket IPC protocol between `window` and a backend subprocess: connection setup, newline-delimited JSON messages, request/response and server push, plus the Python client and the frontend `BACKEND` API."

reason: "Backend authors in any language need the exact wire protocol to implement a client."

related_documents:
  - MAN-2026-0002
  - API-2026-0005
  - USECASE-2026-0002
  - GOALS-2026-0001
  - ROADMAP-2026-0001

supersedes: null
superseded_by: null

strategic_alignment:
  status: pending
  reason: "Project goals GOALS-2026-0001 and roadmap ROADMAP-2026-0001 are draft and not yet approved; mappings are recorded once they are."
  owner: Olivier
  resolution_due: 2026-12-19

use_case_alignment:
  status: pending
  reason: "The canonical use cases USECASE-2026-0001 to 0005 are draft and not yet approved; scenario mappings are recorded once they are."
  owner: Olivier
  resolution_due: 2026-12-19

tags:
  - api
  - ipc
  - backend
  - protocol

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---
# Backend Protocol

> **Status:** Active
> **Created:** 2026-05-29
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** backend-socket-bridge
> **Document ID:** API-2026-0001 (revision 2)

## Summary

The socket IPC protocol between `window` and a backend subprocess: connection setup, newline-delimited JSON messages, request/response and server push, plus the Python client and the frontend `BACKEND` API.

When `run_backend_script` is set, `webview_gui` launches a subprocess and communicates with it over a **Unix domain socket** using newline-delimited JSON.

## Connection

1. Go creates a Unix domain socket in the OS temp directory: `<tmp>/echo_<pid>.sock`.
2. The subprocess is started with `WINDOW_SOCK_PATH` set to that path, in its own process group.
3. The subprocess connects to the socket.
4. Both sides exchange newline-delimited JSON messages.

On Windows the socket is also an `AF_UNIX` socket file under `%TEMP%` (Windows 10 1803 and later),
not a named pipe. Backends connect the same way on every OS. Python 3.9 and later on Windows: use
`socket.AF_UNIX` directly. `asyncio.open_unix_connection` is not available there.

```text
 %TEMP%\echo_4242.sock   (Windows)        /var/folders/…/T/echo_4242.sock   (macOS)
 /tmp/echo_4242.sock     (Linux)          ── always os.TempDir() + echo_<pid>.sock
```

## Message format

Every message — in both directions — is a single JSON object followed by `\n`.

```jsonc
{
  "id":       "uuid-or-server:uuid",   // request correlation ID
  "function": "myFunction",            // handler name
  "data":     { ... },                 // payload (any JSON object)
  "done":     true,                    // true when this is the final reply
  "type":     "data",                  // "data" | "eval"
  "code":     ""                       // JS to eval when type == "eval"
}
```

### Go → backend (requests)

Go sends a request when the frontend calls `BACKEND.call(name, params, cb)`:

```json
{"id": "550e8400-e29b-41d4-a716-446655440000", "function": "add", "data": {"value": 5}, "done": true}
```

### Backend → Go (replies)

The backend sends one or more replies for each request ID. The final reply must have `"done": true`.

```json
{"id": "550e8400-e29b-41d4-a716-446655440000", "function": "add", "data": {"value": 6}, "done": true}
```

### Backend → Go (server push)

The backend can push events to the frontend at any time by using an ID with the `server:` prefix:

```json
{"id": "server:abc123", "function": "timer", "data": {"current_time": "12:34:56"}, "done": true}
```

Go dispatches this as a `CustomEvent` named `"timer"` on `window`. The frontend listens with:

```js
BACKEND.onEvent("timer", ({ current_time }) => { ... })
// or equivalently:
window.addEventListener("timer", e => console.log(e.detail))
```

### Eval (backend → frontend JS)

The backend can execute arbitrary JS in the webview by sending a message with `"type": "eval"`:

```json
{"id": "server:xyz", "function": "noop", "type": "eval", "code": "document.title = 'hello'", "done": true}
```

`type: "eval"` also works **inside a reply stream**: a reply with `"type": "eval"` runs its `code` in the
page and is not passed to the call's `onReply` callback. Send `"done": false` on it unless it is the
last message for that request, because a `done: true` eval reply ends the call.

```text
 request 42 ──▶ backend
            ◀── {"id":"42","type":"eval","code":"showSpinner()","done":false}   runs JS, no callback
            ◀── {"id":"42","data":{"rows":[…]},"done":false}                    onReply({data})
            ◀── {"id":"42","type":"eval","code":"hideSpinner()","done":true}    runs JS, call resolves
```

## Delivery guarantees

| Guarantee | Behaviour |
|---|---|
| Order | Replies to one request reach `onReply` in the order the backend sent them. |
| No drops | A slow page never makes Go drop a reply: each request has its own unbounded queue. |
| No races | The page picks the reply event id and listens on it **before** the call is sent. |
| Backend exits or disconnects | Every pending call gets one final reply `{"data": {"error": "backend disconnected"}, "done": true}`. `onReply` sees `err = "backend disconnected"`. |
| Binding fails | `BACKEND.call` rejects its promise and calls `onReply(null, err)`. |

## Shutdown

When the window closes, or the app gets SIGINT/SIGTERM, Go stops the backend and **its whole process
tree**, so dev servers started by `sh -c` do not outlive the app:

```text
 window closed / SIGINT / SIGTERM
   └─▶ close connection + listener
       └─▶ SIGTERM to the backend's process group   (Windows: taskkill /T /F)
           └─▶ wait up to 3 s ── still running? ──▶ SIGKILL the group
               └─▶ remove the socket file
 exit status: 0 normally · 130 after SIGINT · 143 after SIGTERM
```

Backends that need to save state should handle SIGTERM and exit within 3 s.

## Window lifecycle events (`window_events: true`)

Opt in with `window_events: true` in `window.yaml` ([PROP-2026-0002](../proposals/prop-2026-0002-window-lifecycle-events-and-cancellable-close.md)).
The window then tells the backend about its lifecycle, and **asks before it closes**.
With the key unset, nothing below is sent and the close button closes at once.

```text
 window (Go + page)                                    backend
 ──────────────────                                    ───────
 page loaded        ── event:… window:ready      ──▶   (one-way, no reply)
 focus / blur       ── event:… window:focus/blur ──▶
 resized (150 ms)   ── event:… window:resize     ──▶   {width, height}
 user clicks ✕      ── <uuid>  window:close_requested ─▶
                    ◀─ reply   {"cancel": true|false} ─
 closing            ── event:… window:closed     ──▶   always the last event
```

### Notifications (window → backend, one-way)

```json
{"id": "event:7c1d…", "function": "window:resize", "data": {"window_id": "main", "width": 1024, "height": 700}, "done": true, "type": "data"}
```

| Field | Type | Meaning |
|---|---|---|
| `id` | string | Always starts with `event:`. **Never reply**; replies are dropped. |
| `function` | string | `window:ready`, `window:focus`, `window:blur`, `window:resize`, `window:closed` |
| `data.window_id` | string | `main` (the only window outside controlled mode) |
| `data.width`, `data.height` | integer | `window:resize` only: page viewport in CSS pixels |

A backend that has no handler for a notification must ignore it. The Python client in
`demos/lifecycle/client.py` does; older copies answer with a `server:error` push instead.

### Close request (window → backend, request/reply)

```json
{"id": "550e8400-…", "function": "window:close_requested", "data": {"window_id": "main"}, "done": true}
```

Reply with the same `id`:

```json
{"id": "550e8400-…", "function": "window:close_requested", "data": {"cancel": true}, "done": true}
```

```text
         click ✕
  open ─────────▶ asking ── cancel:true ──────────────▶ open
   ▲                │
   │                ├── cancel:false / missing ───────┐
   │                ├── no reply within 5 s ──────────┤
   │                └── backend not connected ────────┤
   │                                                  ▼
   └── further clicks while asking are ignored     closing ──▶ window:closed ──▶ window gone
```

| Reply field | Type | Default | Meaning |
|---|---|---|---|
| `data.cancel` | bool | `false` | `true` keeps the window open. Anything else allows the close. Only the first reply counts. |

### Close now (backend → window)

After cancelling, the backend usually asks the user in its own UI and then closes the window itself,
without a second `window:close_requested`:

```json
{"id": "server:any", "function": "close", "type": "close", "data": {}, "done": true}
```

The `id` must start with `server:`. With `window_events` off this message is ignored (and logged).

### Page-only apps (no backend)

With `window_events: true` and no `run_backend_script`, the page decides instead:

```js
window.addEventListener("window:close_requested", (e) => {
  if (hasUnsavedChanges()) {
    e.preventDefault()       // keep the window open
    showSavePrompt()         // later: WINDOW.close()
  }
})
```

`WINDOW.close()` closes the window without asking. It exists whenever `window_events` is on, with or
without a backend.

### Python example

```python
@app.handle("window:close_requested")
async def close_requested(req, rw):
    if state["dirty"]:
        await rw.send({"cancel": True})
        await app.publish("confirm_close", {})   # page shows "Save changes?"
    else:
        await rw.send({"cancel": False})

@app.handle("discard_and_close")
async def discard(req, rw):
    await rw.send({"ok": True})
    await app.close_window()                     # {"type": "close"}
```

Full runnable example: [`demos/lifecycle/`](../../demos/lifecycle/).

## Frontend JS API

`backend.js` is injected into every page and provides a global `BACKEND` instance.

### `BACKEND.call(name, params, onReply)`

Calls a backend function. `onReply` is called once per reply chunk with `{ data, err }`.

```js
BACKEND.call("add", { value: 5 }, ({ data, err }) => {
  if (err) { console.error(err); return; }
  console.log(data.value); // 6
});
```

### `BACKEND.onEvent(eventId, callback)`

Subscribes to server-push events. Callback receives the event detail directly.

```js
BACKEND.onEvent("timer", ({ current_time }) => {
  document.getElementById("clock").textContent = current_time;
});
```

`console.log/warn/error/info` are automatically forwarded to Go's logger.

## Python client library (`client.py`)

Copy `demos/simple_py/client.py` into your project.

```python
from client import App, ResponseWriter
import asyncio

app = App()

@app.handle("greet")
async def greet(req: dict, rw: ResponseWriter):
    name = req.get("name", "World")
    await rw.send({"message": f"Hello, {name}!"})

async def main():
    await app.run()
    # optional: start background tasks here
    try:
        await asyncio.Event().wait()
    except KeyboardInterrupt:
        await app.close()

asyncio.run(main())
```

### `App` API

| Method | Description |
|--------|-------------|
| `app.handle(name)` | Decorator: register a handler for function `name` |
| `await app.run()` | Connect to socket, start receive loop |
| `await app.publish(name, data)` | Push event to frontend (ID gets `server:` prefix) |
| `await app.close()` | Gracefully close the socket |
| `await app.close_window()` | Close the window without asking; needs `window_events: true` (`demos/lifecycle/client.py` only) |

### `ResponseWriter` API

Passed as the second argument to every handler.

| Method | Description |
|--------|-------------|
| `await rw.send(data)` | Send a reply dict to the frontend |
| `await rw.eval(js)` | Execute JS in the webview from the backend |

### Handler signature

Handlers can be sync or async functions. They receive `(req: dict, rw: ResponseWriter)`.

```python
@app.handle("add")
async def add(req, rw):
    await rw.send({"value": req["value"] + 1})
```

## Running the backend

The subprocess is started with `sh -c <script>` on Unix and `cmd.exe /C <script>` on Windows. You can use any language as long as it:

1. Reads `WINDOW_SOCK_PATH` from the environment.
2. Connects to the Unix socket.
3. Reads/writes newline-delimited JSON.

Example minimal Node.js backend:

```js
const net = require('net')
const path = process.env.WINDOW_SOCK_PATH
const client = net.connect(path, () => {
  client.on('data', buf => {
    const msg = JSON.parse(buf)
    const reply = { id: msg.id, function: msg.function, data: { result: 'ok' }, done: true }
    client.write(JSON.stringify(reply) + '\n')
  })
})
```

---

## Project Goals and Roadmap Alignment

Alignment is **pending**: the project goals and roadmap are draft and not yet approved. The mapping below is a candidate and is recorded in front matter once both are approved (owner: Olivier, due 2026-12-19).

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| pending: [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md) (draft rev 1) | pending: [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md) (draft rev 1) | whole document | documents: Backend authors in any language need the exact wire protocol to implement a client | none (pre-standard document) | review on approval of the goals and roadmap |

## Use-Case Alignment

Alignment is **pending**: the canonical use cases are draft and not yet approved (owner: Olivier, due 2026-12-19).

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| pending: [USECASE-2026-0002](../use-cases/usecase-2026-0002-connect-an-any-language-backend.md) (draft rev 1) | to be mapped | whole document | documents: the canonical journey for connecting a backend | gap: use case not yet approved |

## Related Documents

- [MAN-2026-0002](../manuals/man-2026-0002-window-yaml-reference.md): the `run_backend_script` configuration that starts the backend.
- [API-2026-0005](api-2026-0005-wasm-backend-contract.md): the WASM alternative to a subprocess backend.
- [USECASE-2026-0002](../use-cases/usecase-2026-0002-connect-an-any-language-backend.md): the canonical journey for connecting a backend.
- [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md): the draft project goals this document will be aligned to.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): the draft roadmap this document will be aligned to.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-05-29 | Olivier | Initial document, created as `docs/backend-protocol.md` before the documentation standard was adopted. |
| 2 | 2026-11-19 | Claude (agent, for Olivier) | Migrated to the documentation standard (revision 9): assigned API-2026-0001, moved to `docs/api/api-2026-0001-backend-protocol.md`, added front matter, visible header, summary, alignment tables, related documents and this history. Body content unchanged apart from rewritten relative links. |
| 3 | 2026-12-07 | Claude (agent, for Olivier) | Added "Window lifecycle events" (notifications, close request, `type:"close"`, page-only guard, `WINDOW.close()`) per PROP-2026-0002 rev 1. |
| 4 | 2026-12-07 | Claude (agent, for Olivier) | PROP-2026-0003: Windows socket is an AF_UNIX file under `%TEMP%`, not a named pipe (API-03); `type:"eval"` inside reply streams (API-02); added "Delivery guarantees" and "Shutdown". |
