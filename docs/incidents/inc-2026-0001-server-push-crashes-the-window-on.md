---
document_id: INC-2026-0001
title: Server push crashes the window on macOS 27 (JavaScript evaluated off the main thread)
document_type: incident
status: mitigated

created_date: 2026-12-07
last_updated: 2026-12-07
document_revision: 1

authors:
  - Claude (agent, for Olivier)
owner: Olivier
reviewers:
  - Olivier

systems:
  - webview_gui
components:
  - webview_adapter

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - development
  - production
audience:
  - webview_gui maintainers

scope: "A window with a backend is killed by WebKit the first time the backend pushes an event, on macOS 27."
reason: "Found while running the demo for PROP-2026-0002; it blocks every server push, so it was fixed in the same change."

related_documents:
  - PROP-2026-0002
  - API-2026-0001
  - ROADMAP-2026-0001
supersedes: null
superseded_by: null

severity: SEV-2
start_time: 2026-12-07T08:38:00+08:00
end_time: null
root_cause_status: confirmed

strategic_alignment:
  status: pending
  mappings:
    - goal_document: GOALS-2026-0001
      goal_revision: 1
      goal_id: GOAL-001
      roadmap_document: ROADMAP-2026-0001
      roadmap_revision: 1
      roadmap_item_id: RM-003
      relationship: advances
      contribution: "Moves JavaScript evaluation onto the UI thread, part of RM-003's 'cross-thread calls dispatched'."
      local_ids: []
use_case_alignment:
  status: pending
  mappings:
    - document_id: USECASE-2026-0002
      document_revision: 1
      scenario_ids: [SC-03]
      relationship: implements
      local_ids: []
      contribution: "Server push (SC-03) works again on macOS 27."

tags:
  - macos
  - threading
  - webkit

confidentiality: internal
review_cycle: on-change
next_review_date: 2027-01-07
---

# Server push crashes the window on macOS 27 (JavaScript evaluated off the main thread)

> **Status:** Mitigated (fixed in the working tree; not yet released)
> **Created:** 2026-12-07
> **Last Updated:** 2026-12-07
> **Affected Versions:** 1.2.0 and later, on macOS 27
> **Owner:** Olivier
> **Affected Components:** webview_adapter (`infra/webview_adapter.go`)

## Incident Summary

On macOS 27, a window whose backend sends any server push (for example the `counter` demo's `timer`)
is killed by WebKit about 1 second after it opens. The process exits with SIGKILL and no Go error.

## Severity

SEV-2: every app that uses server push or `win.SendEvent` from a background goroutine dies on macOS 27.

## Status

Mitigated in the working tree on 2026-12-07; not yet released.

## Discovery Context

While running `demos/lifecycle` for PROP-2026-0002. A clean build of `HEAD` (`a739473`) shows the same
crash with the unchanged `counter` demo, so it was not introduced by that change. The installed
`~/Documents/bin/window` (built 2026-06-06) does not crash; why was not investigated.

## Start Time

First observed 2026-12-07T08:38:00+08:00.

## End Time

Open until a release ships the fix.

## Affected Systems

webview_gui on macOS 27 (Darwin 27.2.0, arm64). Linux and Windows not checked.

## Affected Versions

1.2.0 and later, when built against `webview_go@v0.0.0-20240831120633`.

## Affected Components

`infra/webview_adapter.go`: `EvalWebview`, `SendEventWebview`.

## Customer Impact

Apps with a backend that pushes events, or that are driven by `eval` from a controller, close
unexpectedly on macOS 27.

## Detection

Exit code 137 after about 1 s; crash report in `~/Library/Logs/DiagnosticReports/window-*.ips`.

## Reproduction Steps

```text
1. go build -o window .            (from HEAD a739473)
2. cd demos/counter && DEBUG=1 timeout 6 ../../window window.yaml
3. observe: exits after ~1 s with code 137; one "timer" push in the log
```

## Timeline

| Time (+08:00) | Event |
|---|---|
| 08:38 | `demos/lifecycle` window disappears after `window:ready` |
| 08:39 | Same with `demos/counter` on a clean HEAD build; installed binary unaffected |
| 08:40 | Crash report read: `crashDueToApplicationCallingMainThreadOnlyWebKitAPIFromBackgroundThread` |
| 08:40 | Fix applied; counter runs 6 s with 6 pushes |

## Logs and Evidence

```text
exception: EXC_BREAKPOINT / SIGKILL, termination namespace FOUNDATION
WebKit::crashDueToApplicationCallingMainThreadOnlyWebKitAPIFromBackgroundThread()
-[WKWebView evaluateJavaScript:completionHandler:]
webview::detail::cocoa_wkwebview_engine::eval_impl
webview_eval
runtime.asmcgocall
```

## Source Files

`infra/webview_adapter.go`, called from `orchestrator/usecases/make_init_window.go`
(`bridge.OnServerPush` → `win.SendEvent`) on the socket reader goroutine.

## Root Cause

`webview_eval` is not thread-safe. `SendEventWebview` and `EvalWebview` called it directly from socket
goroutines. WebKit on macOS 27 now terminates apps that call main-thread-only API from another thread.

```text
 socket goroutine ──▶ SendEventWebview ──▶ webview_eval ──▶ WKWebView (background thread) ✗ SIGKILL
```

## Contributing Factors

Controlled mode also runs windows off the main thread (RM-003). No test runs a real window with a push.

## Resolution

Both functions now go through `webview.Dispatch`, which runs the evaluation on the UI thread:

```text
 socket goroutine ──▶ EvalWebview ──▶ Dispatch ──▶ UI thread ──▶ webview_eval ✓
```

## Verifying Tests

| Check | Result |
|---|---|
| `demos/counter`, 6 s, fixed build | PASS: exit 124 (timeout), 6 timer pushes |
| `demos/lifecycle` end-to-end driver (PROP-2026-0002) | PASS |
| `go test ./...` | PASS except pre-existing `node`-dependent `demos/capyx` tests |

## Corrective Actions

Fix in `infra/webview_adapter.go` (this change).

## Preventive Actions

A GUI test that sends a server push into a real window, gated like `WVG_GUI_TESTS=1`. Not added yet.

## Owners

Olivier.

## Remaining Risks

Other direct `WV.*` calls from goroutines (controlled mode's `Navigate`, `Destroy`) may hit the same
check. Tracked by RM-003.

## Lessons Learned

Every call into the webview from a goroutine must be dispatched to the UI thread.

## Related Documents

- [PROP-2026-0002](../proposals/prop-2026-0002-window-lifecycle-events-and-cancellable-close.md): the change during which this was found.
- [API-2026-0001](../api/api-2026-0001-backend-protocol.md): server push, the affected feature.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): RM-003, the main-thread work this belongs to.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-12-07 | Claude (agent, for Olivier) | Recorded and mitigated |
