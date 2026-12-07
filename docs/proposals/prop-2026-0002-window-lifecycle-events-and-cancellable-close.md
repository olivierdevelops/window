---
document_id: PROP-2026-0002
title: Window lifecycle events and cancellable close
document_type: proposal
status: implemented

created_date: 2026-12-07
last_updated: 2026-12-07
document_revision: 2

authors:
  - Claude (agent, for Olivier)
owner: Olivier
reviewers:
  - Olivier

systems:
  - webview_gui
components:
  - webview_adapter
  - socket_server
  - control_socket

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - development
  - production
audience:
  - backend authors who connect a program to window
  - webview_gui maintainers

scope: "Lifecycle events (ready, focus, blur, resize, close_requested, closed) sent from a window to the program connected to it, a cancellable native close on macOS, Linux and Windows, and the protocol, config and JS additions this needs."
reason: "A program that uses window as its UI (for example a code editor) cannot learn that its window is closing, and cannot stop the close to protect unsaved work."

related_documents:
  - GOALS-2026-0001
  - ROADMAP-2026-0001
  - USECASE-2026-0002
  - API-2026-0001
  - API-2026-0004
  - MAN-2026-0002
  - STD-2026-0001
  - STD-2026-0002
  - STD-2026-0003
  - STD-2026-0004
supersedes: null
superseded_by: null

approval:
  approved_by: Olivier
  approved_date: 2026-12-07
  approved_revision: 1
  evidence: "Conversation answer \"Approve as written\", 2026-12-07"

strategic_alignment:
  status: pending          # GOALS-2026-0001 rev 1 and ROADMAP-2026-0001 rev 1 are still drafts
  mappings:
    - goal_document: GOALS-2026-0001
      goal_revision: 1
      goal_id: GOAL-001
      roadmap_document: ROADMAP-2026-0001
      roadmap_revision: 1
      roadmap_item_id: RM-004
      relationship: advances
      contribution: "Adds a desktop basic (window lifecycle and a guarded close) that a connected backend program needs to ship a real desktop app."
      local_ids: [G-01, G-02, R1, R2, R3, R4, R5, R6, R7]
use_case_alignment:
  status: pending          # needs new scenarios in USECASE-2026-0002; none exists yet
  mappings:
    - document_id: USECASE-2026-0002
      document_revision: 1
      scenario_ids: [SC-03]
      relationship: extends
      local_ids: [UC-01, UC-02, UC-03, UC-04]
      contribution: "Adds window-to-backend lifecycle messages next to the existing backend-to-window server push (SC-03). New scenarios SC-09..SC-11 are proposed for the next revision of USECASE-2026-0002."

tags:
  - windowing
  - protocol
  - lifecycle

confidentiality: internal
review_cycle: on-change
next_review_date: 2027-01-07
---

# Window lifecycle events and cancellable close

> **Status:** Implemented (not yet released)
> **Created:** 2026-12-07
> **Last Updated:** 2026-12-07
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** webview_adapter, socket_server, control_socket (plus `features/` and `orchestrator/` wiring)

## Decision Requested

Approve revision 1 of this proposal, made of:

1. the event set and names (`window:ready`, `window:focus`, `window:blur`, `window:resize`,
   `window:close_requested`, `window:closed`);
2. the opt-in switch `window_events: true` in `window.yaml`, and `"window_events": true` in the
   controlled-mode `create_window` params;
3. the wire formats in [Complete API definitions](#complete-api-and-other-callable-interface-definitions);
4. a native close hook per OS (macOS `windowShouldClose:`, GTK `delete-event`, Win32 `WM_CLOSE`
   subclass) in `infra/`;
5. one exception to CODE-006/PHIL-001 if the reviewer judges the cgo callback path to need one (see
   [Project Validation](#project-validation)).

Approval does **not** authorise: native menus, `Cmd+Q` handling, fixing controlled mode's off-main-thread
windows (RM-003), or changing the default behaviour of any existing app.

## Project Goals and Roadmap Alignment

| Project Goal / Revision | Roadmap Item / Revision | Local Goal / Requirement IDs | Relationship and Specific Contribution | Planned Evidence |
|---|---|---|---|---|
| GOALS-2026-0001 / GOAL-001 @ rev 1 (draft) | ROADMAP-2026-0001 / RM-004 @ rev 1 (candidate) | G-01, G-02 / R1–R7 | advances: a backend program can react to its window's lifecycle and guard its close, a desktop basic RM-004 lists as expected by users shipping apps | T-01..T-10 |

Both upstream documents are drafts, so `strategic_alignment.status` is `pending`.

## Original User Request

| ID | What Was Asked or Said | Source and Date | Interpretation Notes |
|---|---|---|---|
| UQ-01 | "i want to be able to make a very lightweight code editor using this" | Conversation with Olivier, 2026-12-07 | The editor is a separate program; this project only provides its UI. |
| UQ-02 | "it just provides the UI … that nots its resposibility to do git and all that … provide a way to make UI, allow to be connected and used by other programs" | Conversation, 2026-12-07 | Scope: only UI and connection gaps belong here. |
| UQ-03 | "yes, add the close/lifecycle events" | Conversation, 2026-12-07 | Agreed after the agent listed "no close or lifecycle events to the connected program" as a gap. |
| UQ-04 | Chose "Cancellable" over "Notify only", and "Proposal doc" as the design record | Conversation (question answers), 2026-12-07 | The connected program must be able to stop a close, on all three OSes. |

## Problem and Evidence

### Current User Journey

```text
[user] -> clicks the window's close button
           -> native window closes at once (no hook)
           -> webview Run() returns, process exits, backend is killed
           -> [editor program] never hears about it; unsaved buffers are lost
```

| Problem | Affected Users | Evidence and Inline Source | Consequence | UQ IDs |
|---|---|---|---|---|
| P1. No close hook | Backend authors | `webview_go` closes without asking: macOS only implements `windowWillClose:`; Win32 `WM_CLOSE` calls `DestroyWindow`; GTK only connects `destroy` (`libs/webview/include/webview.h` in `webview_go@v0.0.0-20240831120633`) | A program cannot stop a close to save work | UQ-01, UQ-03, UQ-04 |
| P2. No lifecycle messages to the backend | Backend authors | The socket protocol only carries requests started by the page and server pushes ([API-2026-0001](../api/api-2026-0001-backend-protocol.md)); `features.Windowing` has no event fields ([features/windowing.go](../../features/windowing.go)) | A program cannot track focus, size or readiness of its window, or that it closed | UQ-02, UQ-03 |
| P3. Controlled mode is one-way | Controller authors | Go only sends replies on the control socket (`ControlReply` in [infra/control_socket.go](../../infra/control_socket.go)) | A controller managing several windows cannot hear about any of them | UQ-02 |

## Goals and Non-Goals

| ID | Goal and Observable Outcome | Problems Solved | How It Solves Them | Success Signal |
|---|---|---|---|---|
| G-01 | The connected program can cancel a window close, and later close the window itself | P1 | Native hook asks the program; the program answers `cancel`; a new close message closes without asking | T-04..T-07 pass; manual macOS walkthrough |
| G-02 | The connected program receives the window's lifecycle events, in both backend and controlled modes | P2, P3 | Window sends notifications on the existing sockets | T-01..T-03, T-08 pass |

Non-goals: native menus and `Cmd+Q`/quit handling; moving controlled-mode windows to the main thread
(RM-003); any change for apps that do not opt in; events for `mode: wasm`, `url` and `browser`.

## Proposed User Journey

```text
[user] -> clicks ✕
            |
            v
   native hook (infra)  -- blocks the close, calls Go on the UI thread
            |
            v
   window --- window:close_requested {window_id} ---> [connected program]
            |                                               |
            |<------------- {cancel: true|false} -----------+
            |
            +-- cancel:false, or no answer in 5 s --> window closes
            |                                          --> window:closed --> program
            |
            +-- cancel:true --> window stays open
                                 program shows "Save changes?" in its own UI
                                 then sends {type:"close"} (or WINDOW.close() from the page)
                                 --> window closes without asking again --> window:closed
```

## Requirements

| ID | Requirement | Type | Source and Relevance | Acceptance Criteria | Goal IDs |
|---|---|---|---|---|---|
| R1 | Event delivery is opt-in: with `window_events` unset or false, no event is sent and the close button behaves exactly as today | compatibility | The shipped Python client never replies to unknown functions and pushes `server:error` for them (USECASE-2026-0002 SC-07); always-on events would delay every close by the timeout | Existing demos close at once; no new socket traffic | G-01, G-02 |
| R2 | With `window_events: true`, clicking the native close button sends `window:close_requested` and closes only if the program does not cancel | functional | UQ-04 | Reply `cancel:true` keeps the window open; `cancel:false` closes it | G-01 |
| R3 | If no answer arrives within 5 s, or the program is not connected, the window closes | functional | A hung program must never trap the user | Close completes ≤ 5 s after the click with no reply | G-01 |
| R4 | The program can close the window without being asked again: backend `type:"close"` message; page `WINDOW.close()`; controlled `close` command (existing) | API | G-01 needs a way to finish the close after a prompt | The window closes; no second `close_requested` is sent | G-01 |
| R5 | The program receives `window:ready`, `window:focus`, `window:blur`, `window:resize` (debounced 150 ms) and `window:closed`, each with `window_id` | API | UQ-02, UQ-03 | Each event observed once per occurrence in T-01..T-03 | G-02 |
| R6 | Works on macOS, Linux (GTK) and Windows | compatibility | UQ-04 | macOS: built and run-tested. Linux: syntax-checked against GTK 3 headers. Windows: cross-compiled with mingw. Last two marked unverified at run time | G-01 |
| R7 | Without a connected backend (in-process handlers), the page itself can cancel the close by calling `preventDefault()` on a `window:close_requested` DOM event | functional | Pages with no backend also hold unsaved state | Prevented event keeps the window open | G-01 |
| R8 | Protocol docs, `window.yaml` reference and README describe the feature | docs | PHIL-004, QUAL-003 | API-2026-0001, API-2026-0004, MAN-2026-0002 and README updated | G-01, G-02 |

## Use Cases

### Use-Case Catalogue

| ID | User Outcome | Actor | Surface and Trigger | Preconditions / Environment | Inputs | Outputs / Visible Result | Negative and Error Paths | Goal IDs | Requirement IDs | Test IDs |
|---|---|---|---|---|---|---|---|---|---|---|
| UC-01 | Program guards close with unsaved work | Backend program | Socket; user clicks ✕ | `window_events: true`, `run_backend_script` set | `window:close_requested` request | Window stays open or closes | No reply → closes after 5 s; backend dead → closes after 5 s | G-01 | R1–R4, R6 | T-04, T-05, T-06, T-10 |
| UC-02 | Program tracks window state | Backend program | Socket; focus/blur/resize/load/close | `window_events: true` | DOM events in page | Notification messages | Backend without handlers ignores them | G-02 | R1, R5 | T-01, T-02, T-03 |
| UC-03 | Controller guards and tracks each window | Controller | Control socket | `create_window` with `window_events: true` | Same events with `window_id` | Event lines; `close_reply` command | Unknown event id in `close_reply` → error reply | G-01, G-02 | R2–R5 | T-08, T-09 |
| UC-04 | Page with no backend guards close | Page script | DOM event | `window_events: true`, no backend | `window:close_requested` DOM event | `preventDefault()` keeps window open; `WINDOW.close()` closes | Listener throws → treated as not prevented | G-01 | R4, R7 | T-07 |

### UC-01 — Program guards close

Belongs to `PROP-2026-0002 @ rev 1`; proposed new scenario SC-09 of USECASE-2026-0002.

1. User clicks ✕. The OS asks the window delegate (macOS), emits `delete-event` (GTK) or sends `WM_CLOSE` (Win32).
2. The infra hook returns "do not close" and calls the Go callback.
3. The orchestrator moves the window from `open` to `asking` and sends `window:close_requested`.
4. The program replies `{"cancel": true}`; the window returns to `open`.
5. Later the program sends `{"type":"close"}`; the window moves to `closing`, the hook lets it through, `window:closed` is sent.

Branches: clicks during `asking` are ignored; reply `cancel:false` → step 5 directly; 5 s timeout → step 5.

#### UI Contract

```text
+---------------- any app window ----------------+
|  [✕] --click--> (no visible change while asking)|
+------------------------------------------------+
      | program cancels -> window stays; program shows its own prompt
      | program allows / 5 s timeout -> window closes
```

CLI and HTTP contracts: NOT APPLICABLE — no command or HTTP route changes.

## Project Standards Baseline

| Standards Index | Revision | Validated At |
|---|---|---|
| docs/standards/index.md | 1 (draft) | 2026-12-07 |

## Project Validation

| Rule | Applicability | Proposal Evidence | Initial Result | Exception or Follow-Up |
|---|---|---|---|---|
| PHIL-001 / CODE-006 | Applies | Native callbacks find their Go hook through a `runtime/cgo.Handle` stored on the native window (Obj-C associated object, GTK signal user data, Win32 subclass ref data), so no package-level map is added | PASS | none |
| PHIL-003 | Applies | This proposal precedes the code | PASS | Code waits for approval |
| CODE-001 / ARCH-003 | Applies | New `features.Windowing` fields and `features.WindowEventSink` are structs of functions; `features` imports only `domain` | PASS | |
| CODE-002 / ARCH-004 | Applies | Sinks are built in `orchestrator/features/make_window_event_sinks.go`; the state machine is in `orchestrator/usecases/make_window_events.go` | PASS | |
| CODE-005 / ARCH-006 | Applies | Each `infra/window_close_hook_<os>.go` adapts one OS toolkit and holds no decisions | PASS | |
| QUAL-001 | Applies | T-01..T-10 | PASS (planned) | |
| QUAL-003 | Applies | R8 | PASS (planned) | |
| ARCH-005 | Applies | No new top-level folder | PASS | |

## Implementation Design

### Environment and Feasibility

| Environment / Version | Required Capability | Feasibility Evidence and Source | Constraint or Unknown | Resolution |
|---|---|---|---|---|
| macOS, `webview_go` 2024-08-31 | Veto close | Window delegate class `WebviewNSWindowDelegate` has no `windowShouldClose:`; `class_replaceMethod` adds one at run time; `[NSWindow close]` does not call it | Shared class for all windows | IMP looks up the hook through an associated object per window |
| Linux GTK 3 | Veto close | `delete-event` handler returning `TRUE` stops the close; webview only connects `destroy` | No Linux machine here | `zig cc` syntax check against GTK 3 headers; run test pending |
| Windows WebView2 | Veto close | `SetWindowSubclass` sees `WM_CLOSE` before webview's proc | No Windows machine here | Cross-compile with mingw; run test pending |
| All | Close later from any goroutine | `webview.Dispatch` runs the native close on the UI thread | | |

### Methods by Use Case

| Change ID | UC IDs | Method and Execution Order | Positive Path | Negative / Failure Path | Requirement Fulfilment | Feasibility |
|---|---|---|---|---|---|---|
| C-01 | UC-01, UC-03, UC-04 | Native hook per OS: install on a window; on close attempt call Go and block unless allowed | Window stays until allowed | Hook install fails → log, window closes normally | R2, R6 | proven (macOS); compile-checked (Linux, Windows) |
| C-02 | all | Lifecycle use case: state machine `open → asking → open/closing`, 5 s timeout, JS listener script, `closed` after `Run` | Events and decisions flow | Timeout, late replies ignored | R2, R3, R5 | proven |
| C-03 | UC-01, UC-02 | Backend sink: `Notify` writes `event:<uuid>` messages; `AskClose` uses `HandleRequest`; `type:"close"` push closes | Backend gets events | Not connected → AskClose answers "allow" | R2–R5 | proven |
| C-04 | UC-03 | Control-socket sink: event lines, `close_reply` command | Controller gets events | Unknown id → error reply | R2–R5 | proven at protocol level |
| C-05 | UC-04 | Page sink: cancellable DOM event, reply through a binding; `WINDOW.close()` | Page decides | Listener error → allow | R4, R7 | proven |
| C-06 | all | `window_events` config key, opt-in gate | Off by default | | R1 | proven |
| C-07 | all | Docs | | | R8 | |

### Added, Changed and Removed Contracts

| Contract ID | CRUD | Kind | Exact Name / Key / Route / Event | Purpose | Definition / Prior Contract and Revision | Change IDs | UC / Internal Constraint | Requirements | Planned Tests |
|---|---|---|---|---|---|---|---|---|---|
| IO-01 | CREATE | configuration | `window_events` (window.yaml) | Opt in | MAN-2026-0002 | C-06 | all | R1 | T-01 |
| API-01 | CREATE | event | `window:ready`, `window:focus`, `window:blur`, `window:resize`, `window:closed` (backend socket notification) | Lifecycle | API-2026-0001 | C-02, C-03 | UC-02 | R5 | T-01..T-03 |
| API-02 | CREATE | request | `window:close_requested` (backend socket request) | Ask to close | API-2026-0001 | C-03 | UC-01 | R2, R3 | T-04, T-05 |
| API-03 | CREATE | message | backend → window `{"type":"close"}` | Close without asking | API-2026-0001 | C-03 | UC-01 | R4 | T-06 |
| API-04 | CREATE | event line | control socket `{"event": …}` | Lifecycle per window | API-2026-0004 | C-04 | UC-03 | R2, R5 | T-08 |
| API-05 | CREATE | command | control socket `close_reply` | Answer a close request | API-2026-0004 | C-04 | UC-03 | R2 | T-09 |
| API-06 | UPDATE | command param | control socket `create_window.params.window_events` | Opt in per window | API-2026-0004 | C-04, C-06 | UC-03 | R1 | T-08 |
| API-07 | CREATE | JS API | DOM event `window:close_requested` (cancelable), `WINDOW.close()` | Page-level guard | API-2026-0001 | C-05 | UC-04 | R4, R7 | T-07 |

CLI commands: NOT APPLICABLE — none added or changed.

### Complete API and Other Callable Interface Definitions

| API / Operation ID | Protocol / Direction | Method / Operation | Exact Route / Topic / Tool / Symbol | Description / Purpose | Version | Authentication / Authorization | IO IDs |
|---|---|---|---|---|---|---|---|
| API-01 | backend socket, window → backend | notification (no reply expected) | `function` = event name | Lifecycle notice | 1 | Same socket, same trust as today | IO-01 |
| API-02 | backend socket, window → backend → window | request / reply | `function` = `window:close_requested` | Close decision | 1 | same | IO-01 |
| API-03 | backend socket, backend → window | message | `type` = `close` | Close now | 1 | same | IO-01 |
| API-04 | control socket, window → controller | event line | `event` = event name | Lifecycle notice per window | 1 | same | — |
| API-05 | control socket, controller → window | command | `cmd` = `close_reply` | Close decision | 1 | same | — |
| API-07 | page JS | DOM event / function | `window:close_requested`, `WINDOW.close()` | Page guard | 1 | page | IO-01 |

| API / Operation ID | Message / Status / Variant | Field Path | Location / Direction | Type / Schema | Description | Required / Nullable | Default | Allowed Values / Format / Units | Validation / Failure | Example |
|---|---|---|---|---|---|---|---|---|---|---|
| API-01 | notification | `id` | window → backend | string | `event:<uuid>`; never matched to a reply | required | | prefix `event:` | Replies to it are dropped and logged | `event:4f…` |
| API-01 | notification | `function` | window → backend | string | Event name | required | | `window:ready`, `window:focus`, `window:blur`, `window:resize`, `window:closed` | | `window:focus` |
| API-01 | notification | `data.window_id` | window → backend | string | Window id | required | | `main` in backend mode | | `main` |
| API-01 | `window:resize` | `data.width`, `data.height` | window → backend | integer | Page viewport in CSS pixels | required | | ≥ 0 | | `1024` |
| API-01 | notification | `done` | window → backend | bool | Always `true` | required | `true` | | | `true` |
| API-02 | request | `id` | window → backend | string | UUID | required | | | | |
| API-02 | request | `function` | window → backend | string | `window:close_requested` | required | | | | |
| API-02 | request | `data.window_id` | window → backend | string | Window id | required | | | | `main` |
| API-02 | reply | `data.cancel` | backend → window | bool | `true` keeps the window open | optional | `false` | | Missing/non-bool → `false`. First reply wins; later replies ignored. No reply in 5 s → close | `true` |
| API-03 | message | `id` | backend → window | string | Must start with `server:` | required | | | Otherwise routed as a reply | `server:close` |
| API-03 | message | `type` | backend → window | string | `close` | required | | | | `close` |
| API-04 | event line | `event` | window → controller | string | Event name (same set as API-01 plus `window:close_requested`) | required | | | | `window:close_requested` |
| API-04 | event line | `id` | window → controller | string | `evt<N>`; for `close_requested` the controller echoes it in `close_reply` | required | | | | `evt3` |
| API-04 | event line | `window_id` | window → controller | string | Controller-visible id | required | | `win<N>` | | `win1` |
| API-04 | event line | `data` | window → controller | object | Same as API-01 `data` minus `window_id` | optional | `{}` | | | `{"width":800,"height":600}` |
| API-05 | command | `cmd` | controller → window | string | `close_reply` | required | | | | |
| API-05 | command | `id` | controller → window | string | The `evt<N>` being answered | required | | | Unknown/expired → reply with `error` | `evt3` |
| API-05 | command | `cancel` | controller → window | bool | `true` keeps the window open | optional | `false` | | | `true` |
| API-06 | command param | `params.window_events` | controller → window | bool | Opt in for this window | optional | `false` | | | `true` |
| API-07 | DOM event | `detail.window_id` | window → page | string | Window id | required | | | Listener exceptions → not prevented | `main` |
| API-07 | function | `WINDOW.close()` | page → window | () → Promise<void> | Close without asking | | | | | |

| API / Operation ID | Condition | Status / Error Code | Response / Error Schema | Side Effects / Recovery |
|---|---|---|---|---|
| API-02 | Backend not connected or write fails | — | — | Close proceeds at once |
| API-02 | No reply in 5 s | — | — | Close proceeds; late reply ignored |
| API-05 | Unknown `id` | error | `{"id":"<cmd id>","error":"unknown close request \"evt9\""}` | None |

Ordering: events are sent in the order the page observes them. `window:closed` is the last event for a
window. Close requests are never sent twice concurrently for one window.

### Complete I/O Definitions

| IO ID | Kind | Exact Name / Path / URL or Bounded Template | Description / Purpose | Direction / CRUD | Producer / Consumer | Data Type / Schema | Command / API / Change IDs | Requirements | Tests |
|---|---|---|---|---|---|---|---|---|---|
| IO-01 | configuration | `window_events` in `window.yaml` (`domain.AppConfig.WindowEvents`) | Turn lifecycle events and the close guard on | READ | author / window | bool | API-01..03, API-07, C-06 | R1 | T-01 |

| IO ID | Required / Default | Resolution / Base / Expansion / Override Precedence | Allowed Values / Validation | Failure Behavior | Environment | Permissions / Auth / Secret Handling | Lifetime / Retention / Cleanup | Side Effects |
|---|---|---|---|---|---|---|---|---|
| IO-01 | optional / `false` | YAML only | `true`/`false`; other values fail YAML parsing as today | — | all | none | process lifetime | Enables API-01..03 and API-07 |

### Architecture, Data, State and Interaction Visuals

```text
 BEFORE                                  AFTER
 ──────                                  ─────
 native ✕ ──> window closes              native ✕ ──> infra/window_close_hook_<os>.go
                                                         │ (blocks, calls Go)
                                                         ▼
                                          orchestrator/usecases/make_window_events.go
                                            state machine + 5 s timeout
                                                         │
                                       features.WindowEventSink {Notify, AskClose}
                                     ┌───────────────────┼────────────────────┐
                                     ▼                   ▼                    ▼
                               backend sink        control sink          page sink
                             (socket_server)     (control_socket)     (DOM event + bind)
```

```text
 close state machine (one per window)

        click ✕                    cancel:true
  open ────────────> asking ──────────────────> open
   │                   │
   │                   │ cancel:false / timeout / sink error
   │                   ▼
   └── Close() ──> closing ──> native close ──> closed (send window:closed)
       (type:close, WINDOW.close, controller close)
```

## Expected Code and Documentation Changes

| ID | Path | CRUD | Symbol / Region | Exact Planned Edit | Reason | Change IDs | Requirement IDs | Dependencies | Test / Documentation Impact |
|---|---|---|---|---|---|---|---|---|---|
| F-01 | domain/config.go | UPDATE | `AppConfig` | add `WindowEvents bool yaml:"window_events"` | opt-in | C-06 | R1 | | T-01 |
| F-02 | domain/window_event.go | CREATE | event name constants, `MainWindowID` | | shared vocabulary | C-02 | R5 | | |
| F-03 | features/windowing.go | UPDATE | `Windowing` | add `InterceptClose func(h, onRequest func()) error`, `Close func(h)` | port | C-01 | R2, R4 | | |
| F-04 | features/window_events.go | CREATE | `WindowEventSink{Notify, AskClose}` | | port | C-02 | R2, R5 | | |
| F-05 | features/backend.go | UPDATE | `BackendBridge` | add `Notify func(fn string, data map[string]any) error` | notifications | C-03 | R5 | | T-02 |
| F-06 | features/controlled.go | UPDATE | `ControlledMode`, `WindowCommandExecutor` | add `Events() WindowEventSink`-style closures; `CreateWindow` gains `windowEvents bool` | controller events | C-04 | R2, R5 | | T-08 |
| F-07 | infra/window_close_hook_darwin.go | CREATE | `InstallCloseHook`, `CloseWebviewWindow` | Obj-C runtime hook | C-01 | R2, R6 | webview_go | T-10 |
| F-08 | infra/window_close_hook_linux.go | CREATE | same | GTK `delete-event` | C-01 | R6 | gtk+-3.0 | compile check |
| F-09 | infra/window_close_hook_windows.go | CREATE | same | `SetWindowSubclass` | C-01 | R6 | comctl32 | compile check |
| F-10 | infra/socket_server.go | UPDATE | `Notify`; skip `event:` replies | | C-03 | R5 | | T-02 |
| F-11 | infra/control_socket.go | UPDATE | `ControlEvent`, `SendEvent`, `Cancel` field | | C-04 | R2, R5 | | T-08 |
| F-12 | assets/window_events.js + assets/embed.go | CREATE/UPDATE | page listeners, `WINDOW.close` | | C-02, C-05 | R5, R7 | | T-03 |
| F-13 | orchestrator/usecases/make_window_events.go | CREATE | `MakeWireWindowEvents` | state machine, timeout | C-02 | R2, R3, R5 | | T-04, T-05 |
| F-14 | orchestrator/features/make_window_event_sinks.go | CREATE | backend, control and page sinks | | C-03..C-05 | R2, R4, R7 | | T-06, T-07 |
| F-15 | orchestrator/features/make_windowing.go | UPDATE | wire F-03 to F-07..F-09 | | C-01 | R2 | | |
| F-16 | orchestrator/usecases/make_init_window.go, make_run_server_mode.go, make_run_proxy_mode.go, make_run_controlled_mode.go, orchestrator/features/make_controlled_mode.go | UPDATE | call F-13 when opted in; handle `type:"close"` push and `close_reply` | | C-02..C-06 | R1–R5 | | T-01, T-09 |
| F-17 | docs/api/api-2026-0001-backend-protocol.md, docs/api/api-2026-0004-controlled-mode-protocol.md, docs/manuals/man-2026-0002-window-yaml-reference.md, README.md | UPDATE | new sections | | C-07 | R8 | | |
| F-18 | demos/lifecycle/ | CREATE | Python backend demo that guards close | | C-07 | R8 | | manual walkthrough |

## Alternatives Considered

| Alternative | Advantages | Disadvantages | Why Selected or Rejected | Requirement Impact |
|---|---|---|---|---|
| Notify only (no veto) | No native code | Cannot protect unsaved work | Rejected by owner (UQ-04) | Fails R2 |
| Always on | No config | Every existing backend waits 5 s on close; `server:error` noise | Rejected | Fails R1 |
| Fork/patch `webview_go` C++ | One place | Fork to maintain | Rejected: runtime hooks need no fork | — |
| Package-level map from native window to hook | Simple | Breaks CODE-006 | Rejected: `cgo.Handle` on the window instead | — |

## Risks and Rollback

| Risk | Trigger / Detection | Impact | Mitigation | Rollback Action | Owner |
|---|---|---|---|---|---|
| Linux/Windows hook wrong at run time | First run on those OSes | Close ignored or immediate | Opt-in only; timeout always closes | Turn `window_events` off | Olivier |
| Future `webview_go` adds its own `windowShouldClose:` | Upgrade | Our method replaces theirs | `class_replaceMethod` keeps working; noted in code | Pin version | Olivier |
| Controlled mode off main thread (RM-003) | macOS | Controlled windows may not work at all | Out of scope; protocol tested with fakes | — | Olivier |

## Security Impact

None new: messages travel on the existing per-process sockets. `WINDOW.close()` is only bound when opted in.

## Operational Impact

None.

## Compatibility Impact

None for apps that do not opt in (R1). Backends that opt in and do not handle `window:close_requested`
see the close delayed by up to 5 s.

## Migration Requirements

None.

## Test and Validation Design

| ID | Type | UC / Requirement IDs | Scenario and Purpose | Environment / Data | Exact Procedure or Command | Expected Result | Test File / Evidence Destination |
|---|---|---|---|---|---|---|---|
| T-01 | unit | R1 | Opt-out: nothing installed or bound | fake Windowing | `go test ./orchestrator/usecases -run WindowEvents` | no hook, no binding | make_init_window_test.go |
| T-02 | unit | UC-02, R5 | Backend `Notify` writes `event:` messages; replies to them dropped | net.Pipe | `go test ./infra -run Notify` | JSON line as specified | socket_server_test.go |
| T-03 | unit | UC-02, R5 | Lifecycle binding forwards to sink | fake sink | `go test ./orchestrator/usecases` | Notify called with window id | make_window_events_test.go |
| T-04 | unit | UC-01, R2 | cancel:true keeps open; cancel:false closes | fake sink/window | same | Close called only when allowed | make_window_events_test.go |
| T-05 | unit | UC-01, R3 | Timeout closes; clicks while asking ignored; late reply ignored | short timeout | same | one AskClose, one Close | make_window_events_test.go |
| T-06 | unit | UC-01, R4 | `type:"close"` push closes without asking | fake | `go test ./orchestrator/...` | Close called, no AskClose | make_window_events_test.go |
| T-07 | unit | UC-04, R7 | Page sink reply binding resolves AskClose | fake Windowing | same | answer(cancel) delivered | make_window_event_sinks_test.go |
| T-08 | unit | UC-03, R5 | Control socket writes event lines | net.Pipe / unix socket | `go test ./infra -run Control` | JSON line as specified | control_socket_test.go |
| T-09 | unit | UC-03, R2 | `close_reply` routes to pending request; unknown id errors | fake | `go test ./orchestrator/features` | answer delivered / error reply | make_controlled_mode_test.go |
| T-10 | integration (macOS) | UC-01, R2, R6 | Real NSWindow: `performClose:` is blocked and calls Go; `CloseWebviewWindow` closes it and `Run` returns | macOS GUI session | `go test ./infra -run CloseHook` (darwin only) | as described | window_close_hook_darwin_test.go |

Measurement and validation: NOT APPLICABLE — no measurable performance claim.

## Documentation, Demo and Release Impact

| Artifact | Exact Path or Destination | CRUD | Required Content / Verification | Owner | Release Gate |
|---|---|---|---|---|---|
| API | docs/api/api-2026-0001-backend-protocol.md | UPDATE | API-01..03, API-07 | Olivier | yes |
| API | docs/api/api-2026-0004-controlled-mode-protocol.md | UPDATE | API-04..06 | Olivier | yes |
| Manual | docs/manuals/man-2026-0002-window-yaml-reference.md | UPDATE | IO-01 | Olivier | yes |
| README | README.md | UPDATE | short section | Olivier | yes |
| Demo | demos/lifecycle/ | CREATE | runnable guard-close demo | Olivier | yes |
| Use case | USECASE-2026-0002 rev 2 | UPDATE (later) | SC-09..SC-11 | Olivier | before release |

## Requirements Alignment

| Requirement | User Request | Goal | Use Cases / Internal Constraint | Changes | Files | Tests | Manual / Demo / Release Evidence |
|---|---|---|---|---|---|---|---|
| R1 | UQ-02 | G-01, G-02 | all | C-06 | F-01, F-16 | T-01 | MAN-2026-0002 |
| R2 | UQ-04 | G-01 | UC-01, UC-03, UC-04 | C-01..C-05 | F-03, F-07..F-09, F-13, F-14 | T-04, T-10 | API-2026-0001 |
| R3 | UQ-04 | G-01 | UC-01 | C-02 | F-13 | T-05 | API-2026-0001 |
| R4 | UQ-04 | G-01 | UC-01, UC-04 | C-03, C-05 | F-14, F-16 | T-06, T-07 | API-2026-0001 |
| R5 | UQ-02, UQ-03 | G-02 | UC-02, UC-03 | C-02..C-04 | F-02, F-05, F-06, F-10..F-13 | T-02, T-03, T-08 | API-2026-0001, API-2026-0004 |
| R6 | UQ-04 | G-01 | UC-01 | C-01 | F-07..F-09, F-15 | T-10 + compile checks | — |
| R7 | UQ-04 | G-01 | UC-04 | C-05 | F-12, F-14 | T-07 | API-2026-0001 |
| R8 | — (PHIL-004) | G-01, G-02 | — | C-07 | F-17, F-18 | — | all docs above |

Reverse check: every C-NN and F-NN above maps to at least one requirement.

## Plan Strategy and Estimated Work

One plan is enough. Order: F-01..F-06 (ports) → F-07..F-11 (adapters) → F-12..F-16 (wiring) → tests →
F-17..F-18 (docs, demo). Roughly 600–900 lines including tests.

## Implementation Notes and Deviations

Implemented 2026-12-07 against approved revision 1. Deviations, none of which change an approved contract:

| # | Deviation | Why |
|---|---|---|
| D1 | Native code lives in `infra/window_close_hook.{h,go}` plus `_darwin.m`, `_linux.c`, `_windows.c`, and a `_other.go` stub, instead of three `.go` files | cgo files with `//export` may not define C functions in their preamble |
| D2 | Added unexported `requestNativeClose` / `wvg_request_close` (acts like clicking ✕) | Needed by T-10; Go test files cannot use cgo |
| D3 | T-10 runs from `TestMain` when `WVG_GUI_TESTS=1`, not via `-run CloseHook` | AppKit needs the process main thread, which only `TestMain` has |
| D4 | Page events arriving after the close started are dropped | Observed `window:blur` after `window:closed` on macOS; enforces "window:closed is last" |
| D5 | `infra/webview_adapter.go`: `EvalWebview` and `SendEventWebview` now dispatch to the UI thread | Unplanned bug found while running the demo: [INC-2026-0001](../incidents/inc-2026-0001-server-push-crashes-the-window-on.md) |
| D6 | `demos/lifecycle/client.py` ignores unhandled `event:` notifications and adds `close_window()`; other demo copies unchanged | Avoid `server:error` noise for opted-in backends |

Evidence:

| Test | Result |
|---|---|
| T-01..T-09 (`go test -race` on infra, orchestrator/features, orchestrator/usecases) | PASS; the only race reports are 9 in `TestRunControlledMode_Executor_CreateAndDestroy`, identical on clean HEAD |
| T-10 macOS real window (`WVG_GUI_TESTS=1 go test ./infra`) | PASS; FAILs as expected with the hook forced to allow |
| End-to-end `demos/lifecycle` on macOS (in-process driver: type → ✕ → prompt, window stays → Discard → closed) | PASS |
| Windows: `GOOS=windows` cross-build with mingw; binary imports `SetWindowSubclass` from COMCTL32 | PASS (build only, not run) |
| Linux: `clang -fsyntax-only -Wall -Wextra` of the GTK hook against GTK 3.24 headers | PASS (syntax only, not built or run) |

## Open Questions

1. Should `window:resize` report outer window size instead of the page viewport? Proposed: viewport,
   because that is what a UI program lays out against.
2. Should the 5 s timeout be configurable? Proposed: fixed for now; easy to add later as
   `window_events_close_timeout_ms`.

## Approval

| Revision | Approver | Date | Decision |
|---|---|---|---|
| 1 | Olivier | 2026-12-07 | Approved as written (viewport size for resize, fixed 5 s timeout) |

## Related Documents

- [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md): GOAL-001, the goal this advances.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): RM-004 "Desktop basics", the item this belongs to.
- [USECASE-2026-0002](../use-cases/usecase-2026-0002-connect-an-any-language-backend.md): the backend journey this extends (SC-03, SC-07).
- [API-2026-0001](../api/api-2026-0001-backend-protocol.md): socket protocol that gains API-01..03 and API-07.
- [API-2026-0004](../api/api-2026-0004-controlled-mode-protocol.md): control protocol that gains API-04..06.
- [MAN-2026-0002](../manuals/man-2026-0002-window-yaml-reference.md): where `window_events` is documented.
- [STD-2026-0002](../standards/std-2026-0002-codebase-rules.md), [STD-2026-0003](../standards/std-2026-0003-architecture-rules.md): rules validated above.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-12-07 | Claude (agent, for Olivier) | Initial proposal |
| 2 | 2026-12-07 | Claude (agent, for Olivier) | Status implemented; added implementation notes, deviations D1–D6 and test evidence |
