---
document_id: USECASE-2026-0002
title: Connect an any-language backend
document_type: use-case
status: draft

created_date: 2026-11-19
last_updated: 2026-12-07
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
  - wasm-runtime
  - static-http-server
  - webview-adapter
  - config-loader

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows
audience:
  - app-authors
  - backend-developers
  - maintainers

scope: "The journey of attaching backend logic to a window app: a subprocess in any language over a newline-delimited-JSON Unix socket (request/reply, streamed replies, server push), the built-in in-process handlers used when no backend is configured, and the WASM-module backend as an alternate path, with their failure modes."
reason: "The any-language backend is the project's headline capability; proposals, tests and manuals need one canonical definition of how a frontend call reaches backend code and what happens when it does not."

related_documents:
  - API-2026-0001
  - API-2026-0005
  - MAN-2026-0002
  - DEMO-2026-0001
  - ARCH-2026-0001
  - USECASE-2026-0001
  - GOALS-2026-0001
  - ROADMAP-2026-0001
supersedes: null
superseded_by: null

actors:
  - app-author
  - backend-process
supported_surfaces:
  - cli
  - ui
  - ipc
availability: supported
version_applicability: "1.2.0 and later"

strategic_alignment:
  status: pending
  reason: "Project goals GOALS-2026-0001 and roadmap ROADMAP-2026-0001 are draft and not yet approved; mappings are recorded once they are."
  owner: Olivier
  resolution_due: 2026-12-19

tags:
  - backend
  - ipc
  - unix-socket
  - ndjson
  - wasm

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---

# Connect an any-language backend

> **Status:** Draft
> **Created:** 2026-11-19
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** backend-socket-bridge, wasm-runtime, static-http-server, webview-adapter, config-loader

## Purpose — Why and When to Use This Workflow

An **app author** with logic already written in Python, Node, Go, Rust or a shell script wants the HTML
frontend to call it. Success means: `BACKEND.call("name", params, cb)` in the page reaches a handler in the
backend, replies arrive in `cb`, and the backend can push events to the page.

| Backend choice | When to use |
|---|---|
| Subprocess over socket (SC-01..SC-03) | Existing code in any language; long-running work; streaming; server push. |
| No backend: built-in handlers (SC-04) | Prototypes needing only `echo`, `time`, `uuid`, `random`, `math`, `sysinfo`, `reverse`, `store.*`, `http.get`. |
| WASM module (SC-05) | One self-contained `.wasm`, synchronous request/reply only, no subprocess. |
| Native OS access with no backend at all | `native_features` (not yet a use case; see [index](index.md)). |

```text
  page (webview)            window (Go)                           backend process
  ──────────────            ───────────                           ───────────────
  BACKEND.call(n,p,cb) ──►  __CALL_BACKEND binding
                            id = uuid; write NDJSON  ───────────►  {"id","function":n,"data":p,"done":true}
                            ◄─ returns {eventId:"backend:result:<id>"}
  listen on eventId                                  ◄───────────  {"id",…,"data":…,"done":false}  (0..n chunks)
  cb({data}) per chunk ◄──  CustomEvent(eventId, msg)◄───────────  {"id",…,"data":…,"done":true}   (final)
                                                     ◄───────────  {"id":"server:…","function":"timer",…}
  window "timer" event ◄──  CustomEvent("timer", data)                (server push, any time)
```

## Project Goals and Roadmap Alignment

Alignment is **pending** (see front matter). Candidate mapping for review only:

| Qualified Goal / Revision | Qualified Roadmap Item / Revision | Contribution | Acceptance / Evidence |
|---|---|---|---|
| GOALS-2026-0001 / GOAL-001 (candidate, pending approval) | none | SC-01..SC-05 define the "any-language backend, one prebuilt binary" journey. | `infra/socket_server_test.go`, `TestMakeInitWindow_WithBackendScript`, demo `demos/counter`. |
| GOALS-2026-0001 / GOAL-004 (candidate, pending approval) | ROADMAP-2026-0001 / RM-001, RM-002 (candidates) | Records that the page serving the bridge is reachable on all interfaces and that the bridge is bound regardless of page origin. | Limitations section; no test yet. |

## Availability and Approved Baseline

| Revision | Availability | Applicable Versions / Environments | Approval Record | Proposal / Contract Baseline | Verified Release / Evidence |
|---|---|---|---|---|---|
| 1 | supported (behaviour exists in 1.2.0) | 1.2.0 and later; macOS, Linux; Windows unverified (see Open Questions) | **Not approved.** Status stays `draft` until a human approves this revision and verified release evidence exists. | No approved proposal; protocol described in API-2026-0001 (socket) and API-2026-0005 (WASM). | None recorded for this revision: SC-01..SC-03 not exercised end-to-end (needs a GUI session). Source-level evidence only. |

## Actors, Permissions and Preconditions

| Item | Definition |
|---|---|
| Actors | **app-author** (writes config, frontend and backend); **backend-process** (the subprocess `window` launches). |
| Trigger | The page needs data or side effects that HTML/JS alone cannot do. |
| Preconditions | USECASE-2026-0001 / SC-01 works. For SC-01..SC-03: the backend's interpreter on `PATH` (e.g. `python3`). For SC-05: a `.wasm` exporting `alloc` and `handle`. |
| Permissions | The backend runs as the same OS user with the same environment as `window`, plus `WINDOW_SOCK_PATH`. |
| Authentication | None between page, `window` and backend. The socket path is in the temp dir. |

## Inputs and Interface Contracts

| Field / Resource | Type / Constraints | Required / Default | Description | Exact CMD / API / IO Definition and Revision |
|---|---|---|---|---|
| `run_backend_script` | shell command string | optional | Run with `sh -c <script>` (Unix) or `cmd.exe /C <script>` (Windows), cwd = config dir. | MAN-2026-0002; `infra/proc.go` |
| `WINDOW_SOCK_PATH` (IO) | env var set for the backend | set by `window` | `<os.TempDir()>/echo_<pid>.sock` on every OS (an `AF_UNIX` file under `%TEMP%` on Windows). | API-2026-0001 rev 4; `infra/socket_server.go` |
| Socket messages (IO) | one JSON object per line: `id`, `function`, `data`, `done`, `type`, `code` | — | Request: `{"id":<uuid>,"function":n,"data":p,"done":true}`. Reply: same `id`; final reply `done:true`. Push: `id` starting with `server:`. | API-2026-0001; `domain/message.go` |
| `BACKEND.call(name, params, onReply)` | JS; `onReply({data, err})` per chunk | — | Injected by `assets/backend.js` on every page. Returns a Promise resolved on the final chunk. | API-2026-0001 |
| `BACKEND.onEvent(eventId, cb)` | JS | — | Listens for a `window` CustomEvent; `cb(detail)`. | API-2026-0001 |
| `mode: wasm` + `wasm_backend` | path to `.wasm` | required for SC-05 | Module must export `alloc(i32) i32` and `handle(i32,i32,i32,i32) i64`; optional `init()`. | API-2026-0005 rev 2; `infra/wasm/runtime.go` |
| Connect timeout | fixed 10 s | — | Backend must connect within 10 s of start. | `infra/socket_server.go` |

## Scenario Catalogue

| Scenario ID | Name / Kind | Trigger / Preconditions | Expected Outcome | Acceptance Criteria | Planned Tests / Evidence |
|---|---|---|---|---|---|
| SC-01 | Request/reply with a Python backend / normal | `run_backend_script: python3 main.py` (`demos/counter`) | `cb` receives the handler's reply | Backend sees `WINDOW_SOCK_PATH`; request line carries a fresh UUID; reply with same `id` and `done:true` reaches `cb({data})` and resolves the Promise | `TestHandleRequest_SendsJSON`, `TestHandleMessages_DispatchesReply` (infra/socket_server_test.go), `TestMakeInitWindow_WithBackendScript`; `TestDemo_Counter_ServesHTML` |
| SC-02 | Streamed replies / alternate | Handler sends several replies | `cb` called once per chunk | Each chunk with the request `id` calls `cb`; the chunk with `done:true` resolves the Promise and closes the channel | `TestHandleMessages_DispatchesReply` (single chunk only); multi-chunk: no automated test yet |
| SC-03 | Server push / alternate | Backend writes a message whose `id` starts with `server:` | Page receives a `window` event named after `function` | `window.addEventListener("<function>")` / `BACKEND.onEvent` receives `data` as `detail` | `TestHandleMessages_ServerPush` |
| SC-04 | No backend: built-in handlers / alternate | No `run_backend_script` | `BACKEND.call("time", {}, cb)` answers in-process | `cb({data})` called synchronously with the handler result; unknown name → `cb(null, err)` | `infra/handlers_test.go` (Echo, Math, StoreRoundTrip, TimeAndUUID, Unknown), `TestMakeInitWindow_NoBackendScript` |
| SC-05 | WASM module backend / alternate | `mode: wasm`, `wasm_backend: ./app.wasm` | `BACKEND.call` answered by the module | `cb({data: result})`; `BACKEND.onEvent` is a no-op in this mode | No automated test and no demo yet |
| SC-06 | Backend fails to start or connect / error | Bad command, or backend never connects | Window closes, process exits 1 | Within ~10 s: `timeout waiting for backend connection` (or `failed to start backend: …`), exit 1; message visible only with `DEBUG=1` | No automated test yet |
| SC-07 | Call to a function the backend does not handle / error | `BACKEND.call("nope", …)` | `cb` is **never** called for that call | With the shipped Python client a `server:error` push event carries `{"error":"missing handler for function='nope'"}`; the original Promise stays pending (no timeout) | No automated test yet |
| SC-08 | WASM module missing exports / error | Module lacks `alloc` or `handle` | Exit 1 before the window opens | `load wasm:wasm module must export 'alloc' and 'handle'` (with `DEBUG=1`) | No automated test yet |

## SC-01 — Normal User Journey

| Step | Actor / Surface | Exact User Action / Input | System Response / Visible State | Next Step / Side Effects |
|---|---|---|---|---|
| 1 | author / editor | Add `run_backend_script: python3 main.py` to `window.yaml`; copy `demos/counter/client.py` next to `main.py` | n/a | — |
| 2 | author / editor | In `main.py`: `@app.handle("add") async def add(req, rw): await rw.send({"value": req.get("value", 0) + 1})` | n/a | — |
| 3 | author / CLI | `window window.yaml` | Server and window start (USECASE-2026-0001 / SC-01). `initWindow` creates the socket, starts `sh -c "python3 main.py"` with `WINDOW_SOCK_PATH`, waits ≤10 s for it to connect. | Backend stdout/stderr are forwarded prefixed `[backend] [Stdout]:` / `[backend] [Stderr]:`. |
| 4 | page / JS | `BACKEND.call("add", {value: 5}, ({data, err}) => …)` | `window` writes `{"id":"<uuid>","data":{"value":5},"function":"add","done":true}` + `\n`; returns `{eventId:"backend:result:<uuid>"}` to the page. | Page listens for that event. |
| 5 | backend | Handler replies | Line `{"id":"<uuid>","function":"add","data":{"value":6},"done":true}` read; dispatched as CustomEvent `backend:result:<uuid>` with the whole message as `detail`. | `cb({data:{value:6}})`; Promise resolves. |
| 6 | author / UI | Close window | Process exits. | Backend process group stopped (SIGTERM, SIGKILL after 3 s); socket file removed (PROP-2026-0003 F09, F13). |

```text
 [config has run_backend_script]
        |
        v  window window.yaml
 [window open] --start backend--> [waiting ≤10s] --timeout/err--> SC-06 (window destroyed, exit 1)
                                         |
                                     connected
                                         v
                                   [bridge ready] --BACKEND.call--> [request pending]
                                         ^                               |   |
                                         |                     reply done:false (SC-02: cb per chunk)
                                         +----- reply done:true ---------+   |
                                                                      no reply (SC-07): stays pending forever
```

### CLI / API / UI and Other Surface Workflows

Backend side (any language) — the minimum is: read `WINDOW_SOCK_PATH`, connect, read lines, write lines:

```text
<- {"id":"550e8400-e29b-41d4-a716-446655440000","data":{"value":5},"function":"add","done":true}
-> {"id":"550e8400-e29b-41d4-a716-446655440000","function":"add","data":{"value":6},"done":true}
-> {"id":"server:tick-1","function":"timer","data":{"current_time":"12:34:56"},"done":true}
```

Frontend side:

```js
BACKEND.call("add", { value: 5 }, ({ data, err }) => { if (!err) console.log(data.value) }) // 6
BACKEND.onEvent("timer", ({ current_time }) => { clock.textContent = current_time })
```

```text
+-- Counter ---------------------------------------- [-][o][x] +
|   value: 6        [ + ]  [ - ]                               |
|   server time: 12:34:56   <- updated by "timer" pushes       |
+--------------------------------------------------------------+
```

## Alternate, Error, Cancellation and Recovery Scenarios

### SC-02 — Streamed replies

The backend writes several lines with the same `id`; every line calls `cb({data})`. The Promise resolves
on the line with `"done": true`, after which further lines for that `id` are logged as
`request ID not found` and dropped. Each request has its own unbounded, ordered queue, so fast streams
lose no chunks (PROP-2026-0003 F02). If the backend disconnects, every pending call gets a final
`{"error": "backend disconnected"}` reply.

### SC-03 — Server push

Any line whose `id` starts with `server:` bypasses request matching and is dispatched as
`window.dispatchEvent(new CustomEvent(<function>, {detail: <data>}))`. With the Python client:
`await app.publish("timer", {...})`.

### SC-04 — No backend: built-in handlers

With no `run_backend_script`, `__CALL_BACKEND` is served by in-process Go handlers registered in
`infra/handlers.go`: `echo`, `time`, `uuid`, `random`, `math`, `sysinfo`, `reverse`, `store.set`,
`store.get`, `store.keys`, `http.get`. The result comes back synchronously and `cb({data})` fires once.
Unknown names return `{err}` → `cb(null, err)`.

### SC-05 — WASM module backend

```yaml
mode: wasm
wasm_backend: ./app.wasm
entry_path: ./static/index.html
static_dirs:
  "/static": ./static/
```

`window` loads the module with wazero before starting the server, calls `init()` if exported, and binds
`__CALL_BACKEND` to `handle`. A WASM-specific `BACKEND` shim replaces `backend.js`: `call` returns one
result; `onEvent` does nothing. **This mode skips `initWindow`**, so `native_features` and `js_inject` in
the same config are ignored (source: `orchestrator/usecases/make_run_wasm_mode.go`).

### SC-06 — Backend fails to start or connect

| Step | System response |
|---|---|
| 1 | The window is created, then `initWindow` starts the backend. |
| 2a | Command cannot start → `failed to start backend: <err>`. |
| 2b | Process starts but never connects within 10 s → process killed, `timeout waiting for backend connection`. |
| 3 | Window destroyed; `log.Fatal` → exit 1. Message printed only with `DEBUG=1`. |

Recovery: run the backend command by hand from the config directory; re-run with `DEBUG=1`.

### SC-07 — Unhandled function

`window` does not know which functions a subprocess implements, and has no per-call timeout. The shipped
Python client answers an unknown function with a push event `server:error` carrying
`{"error": "missing handler for function='<name>'"}`; the caller's `cb` is never invoked and its Promise
never settles. Recovery: listen for `server:error` in the page, or add the handler.

### SC-08 — WASM module missing exports

`wasm.Load` fails with `wasm module must export 'alloc' and 'handle'` (or `read wasm: …` /
`instantiate wasm: …`); the process exits 1 before any window (`load wasm:` prefix, visible with `DEBUG=1`).

## Outputs, Postconditions and Side Effects

| Output / Effect | Detail |
|---|---|
| Processes | One backend child process per window (SC-01..SC-03), in its own process group, stopped with its whole tree on bridge `Close`. |
| Files | Socket file `<tmp>/echo_<pid>.sock` (removed and recreated at start, removed on `Close`). |
| Page globals | `BACKEND`, `__CALL_BACKEND`, `logFromJS` on every page the window loads. |
| Events | `backend:result:<uuid>` per call; `<function>` per server push. |
| Logs | Backend stdout/stderr forwarded to `window`'s stdout/stderr with a tag; Go log lines only with `DEBUG=1`. |

## Non-Goals, Constraints and Compatibility

- Non-goals: authentication between page and backend, request timeouts, multiple backends per window,
  backend auto-restart.
- **Limitations** (1.2.0): `backend.js` checks `code == "eval"` instead of `type == "eval"`, so the documented
  "eval" message type does not execute as API-2026-0001 describes (source reading; unverified at runtime).
  The bridge is bound regardless of page origin (candidate fix ROADMAP-2026-0001 / RM-002); the local HTTP
  server listens on all interfaces (RM-001).
- Compatibility: any language that can open a Unix domain socket and read/write lines.

## Acceptance, Tests and Verification

| Scenario ID | Behavior / Acceptance Criterion | Test / Validation Document | Result / Version / Evidence | Demo / Manual |
|---|---|---|---|---|
| SC-01 | Request carries UUID; reply reaches callback | `TestHandleRequest_SendsJSON`, `TestHandleMessages_DispatchesReply`, `TestMakeInitWindow_WithBackendScript`, `TestMakeInitWindow_CALL_BACKEND_Registered` | Not executed in this revision (source build blocked by missing `../capylang-claude/go.mod`) | `demos/counter`; API-2026-0001 |
| SC-02 | Every chunk calls `cb`; `done` resolves | partial: `TestHandleMessages_DispatchesReply` | Not executed | API-2026-0001 |
| SC-03 | `server:` ids dispatched as events | `TestHandleMessages_ServerPush` | Not executed | `demos/counter` (timer); API-2026-0001 |
| SC-04 | Built-in handlers answer synchronously | `infra/handlers_test.go`, `TestMakeInitWindow_NoBackendScript` | Not executed | MAN-2026-0002 |
| SC-05 | WASM `handle` answers `BACKEND.call` | no automated test yet | Not verified | API-2026-0005 |
| SC-06 | 10 s connect timeout → exit 1 | no automated test yet | Not verified | API-2026-0001 |
| SC-07 | Unhandled function → `server:error`, callback never fires | no automated test yet | Not verified | API-2026-0001 |
| SC-08 | Missing exports → exit 1 | no automated test yet | Not verified | API-2026-0005 |

## Delivery and Change Traceability

| Scenario IDs | Proposal / Revision / Local UC IDs | Plan / Tasks | Source / Contract IDs | Release / Update IDs | Behavior Delta / Remaining Gaps |
|---|---|---|---|---|---|
| SC-01..SC-08 | none (pre-standard behaviour) | none | `orchestrator/usecases/make_init_window.go`, `orchestrator/features/make_backend_bridge.go`, `infra/socket_server.go`, `infra/proc.go`, `infra/handlers.go`, `infra/wasm/runtime.go`, `orchestrator/usecases/make_run_wasm_mode.go`, `assets/backend.js` | Shipped before the standard (1.2.0); no `REL-` document | Typed protocol field tables in an approved proposal; tests for SC-02 multi-chunk, SC-05..SC-08; a WASM demo. |

## Open Questions

1. ~~Windows named pipe~~ — resolved by PROP-2026-0003 F03: an `AF_UNIX` file under `%TEMP%`. Cross-built; not yet run on Windows.
2. ~~1-slot channel drops chunks~~ — resolved by PROP-2026-0003 F02: unbounded ordered queue per request.
3. Should a per-call timeout or an error reply for unknown functions (SC-07) be part of the contract?
4. ~~Remove the socket file on exit~~ — resolved by PROP-2026-0003 F09: yes.

## Related Use Cases and Reading Order

1. [USECASE-2026-0001](usecase-2026-0001-run-an-html-app-from-window-yaml.md) — prerequisite: the app this backend attaches to.
2. **This document.**
3. [USECASE-2026-0005](usecase-2026-0005-package-a-macos-app-bundle.md) — bundling a backend with `mac_app.extra_binaries` / `files`.

## Related Documents

| Document | Relevance |
|---|---|
| [API-2026-0001 backend protocol](../api/api-2026-0001-backend-protocol.md) | Message envelope, Python client API and JS API used in SC-01..SC-04 and SC-07. |
| [API-2026-0005 WASM backend contract](../api/api-2026-0005-wasm-backend-contract.md) | `alloc`/`handle`/`init` contract for SC-05 and SC-08. |
| [MAN-2026-0002 window.yaml reference](../manuals/man-2026-0002-window-yaml-reference.md) | `run_backend_script`, `mode`, `wasm_backend` fields. |
| [DEMO-2026-0001 demo catalogue](../demos/demo-2026-0001-demo-catalogue.md) | `demos/counter` and `demos/simple_py` exercise SC-01..SC-03. |
| [ARCH-2026-0001 package architecture](../architecture/system-overview/arch-2026-0001-package-architecture.md) | `BackendBridge` capability struct and where the socket server sits. |
| GOALS-2026-0001 / ROADMAP-2026-0001 | Draft GOAL-001/GOAL-004 and candidate RM-001/RM-002 referenced above. |

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-11-19 | Claude (agent, for Olivier) | Initial draft, grounded in `infra/socket_server.go`, `make_init_window.go`, `assets/backend.js`, `infra/wasm/runtime.go` and the `demos/counter` Python client. |
| 2 | 2026-12-07 | Claude (agent, for Olivier) | PROP-2026-0003: socket path on Windows, per-request queue (no dropped chunks), disconnect reply, process-tree shutdown and socket removal; open questions 1, 2 and 4 resolved. |
