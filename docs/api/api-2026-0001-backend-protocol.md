---
document_id: API-2026-0001
title: "Backend Protocol"
document_type: api
status: active

created_date: 2026-05-29
last_updated: 2026-11-19
document_revision: 2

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

1. Go creates a Unix socket at a temp path.
2. The subprocess is started with `WINDOW_SOCK_PATH` set to that path.
3. The subprocess connects to the socket.
4. Both sides exchange newline-delimited JSON messages.

On Windows, a named pipe is used instead of a Unix socket (`\\.\pipe\echo_<pid>.sock`).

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
