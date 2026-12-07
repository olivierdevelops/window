---
document_id: API-2026-0004
title: "Controlled Mode"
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
  - controlled-mode

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows

audience:
  - backend-authors

scope: "The controlled-mode command protocol through which a backend process creates, navigates, evaluates JavaScript in and destroys windows."

reason: "Backend authors driving windows programmatically need the command protocol and the WindowManager client."

related_documents:
  - API-2026-0001
  - ROADMAP-2026-0001
  - GOALS-2026-0001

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
  - controlled-mode
  - multiwindow

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---
# Controlled Mode

> **Status:** Active
> **Created:** 2026-05-29
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** controlled-mode
> **Document ID:** API-2026-0004 (revision 2)

## Summary

The controlled-mode command protocol through which a backend process creates, navigates, evaluates JavaScript in and destroys windows.

In controlled mode, the **backend process drives the window manager** — it can create, navigate, evaluate JS in, and destroy windows at will.

```yaml
mode: controlled
controlled_script: python3 controller.py
```

Go starts the subprocess and sets `WINDOW_CONTROL_SOCK_PATH` to a Unix socket path (`<tmp>/control_<pid>.sock`
on every OS, Windows included). The subprocess connects and sends window-management commands.

## Connections, lifetime and exit status

```text
 controller A ──cmd id=a1──▶ ┐
 controller B ──cmd id=b1──▶ ├─ control socket ─┬─ reply a1 ──▶ A   (reply goes to the sender)
                             │                  ├─ reply b1 ──▶ B
                             │                  └─ events  ───▶ B   (newest open connection)
 controller process exits with status N ──▶ windows close, socket file removed, app exits N
```

| Rule | Behaviour |
|---|---|
| Replies | Go to the connection that sent the command. Two commands with the same `id` on one connection are answered in order. |
| Events | Go to the most recently opened connection that is still open. |
| Line length | No limit. Large `eval` scripts are fine. |
| Controller exits | The app exits with the controller's exit status (1 if it was killed or failed without one) and removes the socket file. A non-zero status is printed to stderr. |
| SIGINT / SIGTERM to the app | The controller's process group is stopped (SIGTERM, then SIGKILL after 3 s); exit 130 / 143. |

## Command protocol

All messages are newline-delimited JSON, same transport as the backend protocol.

### Go → backend (replies)

```jsonc
{
  "id": "req1",              // matches the command that triggered this reply
  "window_id": "win1",       // present for create_window and window-scoped commands
  "error": ""                // non-empty string if the command failed
}
```

### Backend → Go (commands)

#### `create_window`

```json
{
  "cmd": "create_window",
  "id": "req1",
  "params": {
    "title": "My Window",
    "url": "https://example.com",
    "width": 800,
    "height": 600
  }
}
```

Reply: `{"id": "req1", "window_id": "win1"}`

The window opens immediately and runs its event loop in a goroutine. `url` is optional; the window can be navigated later.

#### `navigate`

```json
{"cmd": "navigate", "id": "req2", "window_id": "win1", "url": "https://example.org"}
```

#### `eval`

```json
{"cmd": "eval", "id": "req3", "window_id": "win1", "js": "document.title = 'hi'"}
```

#### `close`

```json
{"cmd": "close", "id": "req4", "window_id": "win1"}
```

Closes without asking. For a window created with `window_events: true` it sends `window:closed` first.
The native window closes on its UI thread. Its id is then removed.

#### Commands on a closed window

Once a window has closed, whether by `close` or by the user, every command that names it fails:

```json
{"id": "req5", "error": "window \"win1\" not found"}
```

```text
 create_window ─▶ win1 open ──┬── close ───────────┐
                              └── user clicks ✕ ───┴─▶ win1 removed ─▶ navigate/eval/close win1
                                                                       └─▶ error: window "win1" not found
```

#### `close_reply`

Answers a `window:close_requested` event (see below). `id` is the event's `id`.

```json
{"cmd": "close_reply", "id": "evt3", "cancel": true}
```

Reply: `{"id": "evt3"}`, or `{"id": "evt3", "error": "unknown close request \"evt3\""}` when the
request is unknown or already answered. A request decided without the controller (the 5 s timeout, or a
`close` command) is forgotten, so a late `close_reply` gets this error too.

## Window events (`"window_events": true`)

Pass `"window_events": true` in `create_window` params to get lifecycle events for that window and to be
asked before it closes ([PROP-2026-0002](../proposals/prop-2026-0002-window-lifecycle-events-and-cancellable-close.md)).
Windows created without it behave as before.

```json
{"cmd": "create_window", "id": "req1", "params": {"title": "Editor", "url": "http://…", "window_events": true}}
```

Go then writes **event lines** to the controller, interleaved with replies. Tell them apart by the
`event` field:

```json
{"event": "window:resize", "id": "evt2", "window_id": "win1", "data": {"width": 800, "height": 600}}
{"event": "window:close_requested", "id": "evt3", "window_id": "win1"}
```

| Field | Type | Meaning |
|---|---|---|
| `event` | string | `window:ready`, `window:focus`, `window:blur`, `window:resize`, `window:close_requested`, `window:closed` |
| `id` | string | `evt<N>`; echo it in `close_reply` for `window:close_requested` |
| `window_id` | string | The window it is about |
| `data` | object | `width`/`height` for `window:resize`; otherwise absent |

```text
 controller                                      window win1
     │  create_window {window_events:true}  ──▶     │
     │  ◀── {"event":"window:ready", …}             │
     │                                   user clicks ✕
     │  ◀── {"event":"window:close_requested","id":"evt3"}
     │  close_reply {id:"evt3", cancel:true} ──▶    │ stays open
     │  … ask the user …                            │
     │  close {window_id:"win1"}            ──▶     │
     │  ◀── {"event":"window:closed", …}            ▼ closed
```

No `close_reply` within 5 s closes the window.

## Python controller example

Copy the `WindowManager` class from `demos/multiwindow/controller.py`:

```python
import asyncio, json, os, uuid

class WindowManager:
    def __init__(self):
        self.sock_path = os.getenv("WINDOW_CONTROL_SOCK_PATH")
        self.reader = self.writer = None
        self._pending = {}

    async def connect(self):
        for _ in range(20):
            try:
                self.reader, self.writer = await asyncio.open_unix_connection(self.sock_path)
                asyncio.create_task(self._recv_loop())
                return
            except (FileNotFoundError, ConnectionRefusedError):
                await asyncio.sleep(0.2)
        raise RuntimeError("could not connect to control socket")

    async def _recv_loop(self):
        async for line in self.reader:
            msg = json.loads(line)
            if (fut := self._pending.pop(msg.get("id"), None)):
                fut.set_result(msg)

    async def _send(self, cmd):
        cmd["id"] = uuid.uuid4().hex
        fut = asyncio.get_event_loop().create_future()
        self._pending[cmd["id"]] = fut
        self.writer.write((json.dumps(cmd) + "\n").encode())
        await self.writer.drain()
        return await asyncio.wait_for(fut, 5)

    async def create_window(self, title, url, width=800, height=600):
        r = await self._send({"cmd": "create_window",
                               "params": {"title": title, "url": url,
                                          "width": width, "height": height}})
        return r["window_id"]

    async def navigate(self, win_id, url):
        await self._send({"cmd": "navigate", "window_id": win_id, "url": url})

    async def eval(self, win_id, js):
        await self._send({"cmd": "eval", "window_id": win_id, "js": js})

    async def close(self, win_id):
        await self._send({"cmd": "close", "window_id": win_id})


async def main():
    wm = WindowManager()
    await wm.connect()

    win = await wm.create_window("Hello", "https://example.com", 700, 500)
    await asyncio.sleep(2)
    await wm.eval(win, "document.body.style.background = 'red'")
    await asyncio.sleep(2)
    await wm.close(win)

asyncio.run(main())
```

## Platform notes

- **Linux (GTK)**: Multiple simultaneous windows work correctly.
- **macOS (WKWebView)**: Cocoa requires UI on the main thread. Multiple windows created from goroutines may behave unexpectedly. The demo works best on Linux.
- **Windows (WebView2)**: Similar threading constraints to macOS.

## Environment variables

| Variable | Description |
|----------|-------------|
| `WINDOW_CONTROL_SOCK_PATH` | Set by Go automatically; read by the subprocess |
| `WINDOW_SOCK_PATH` | Not set in controlled mode (no backend socket) |

---

## Project Goals and Roadmap Alignment

Alignment is **pending**: the project goals and roadmap are draft and not yet approved. The mapping below is a candidate and is recorded in front matter once both are approved (owner: Olivier, due 2026-12-19).

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| pending: [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md) (draft rev 1) | pending: [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md) (draft rev 1) | whole document | documents: Backend authors driving windows programmatically need the command protocol and the WindowManager client | none (pre-standard document) | review on approval of the goals and roadmap |

## Use-Case Alignment

Alignment is **pending**: the canonical use cases are draft and not yet approved (owner: Olivier, due 2026-12-19).

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| none identified yet | not applicable | whole document | no canonical use case covers this content yet | gap: see the "Journeys not yet documented" table in the use-case index |

## Related Documents

- [API-2026-0001](api-2026-0001-backend-protocol.md): the backend protocol this mode extends.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): candidate item RM-003 moves window creation onto the main thread.
- [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md): the draft project goals this document will be aligned to.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): the draft roadmap this document will be aligned to.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-05-29 | Olivier | Initial document, created as `docs/controlled-mode.md` before the documentation standard was adopted. |
| 2 | 2026-11-19 | Claude (agent, for Olivier) | Migrated to the documentation standard (revision 9): assigned API-2026-0004, moved to `docs/api/api-2026-0004-controlled-mode-protocol.md`, added front matter, visible header, summary, alignment tables, related documents and this history. Body content unchanged apart from rewritten relative links. |
| 3 | 2026-12-07 | Claude (agent, for Olivier) | Added `close_reply`, the `window_events` create param and the "Window events" section per PROP-2026-0002 rev 1. |
| 4 | 2026-12-07 | Claude (agent, for Olivier) | PROP-2026-0003: closed-window errors (API-06), late `close_reply` rejected, added "Connections, lifetime and exit status" (reply routing, no line limit, controller exit status, socket path on Windows). |
