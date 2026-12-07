---
document_id: PROP-2026-0005
title: Bind the local server port once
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
  - http_server
  - run_modes

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - development
  - production
audience:
  - webview_gui maintainers

scope: "How server, proxy and wasm modes choose and bind the window's local HTTP port, the DEV_MODE startup line, and the integration-test helpers that start demo servers."
reason: "The port was chosen by binding and closing a socket, then bound again later. Another process could take it in between: the integration tests saw a foreign 403, and the app could navigate its window to another program's page."

related_documents:
  - REL-1.3.0
  - MAN-2026-0002
  - MAN-2026-0003
  - ROADMAP-2026-0001
supersedes: null
superseded_by: null

approval:
  approved_by: Olivier
  approved_date: 2026-12-07
  approved_revision: 1
  evidence: "Conversation, 2026-12-07: \"fix the freePort race in the integration tests\" (the app shares the same race; fixing the tests requires the server to report its bound port)"

strategic_alignment:
  status: pending          # GOALS-2026-0001 and ROADMAP-2026-0001 are drafts
  mappings:
    - goal_document: GOALS-2026-0001
      goal_revision: 1
      goal_id: GOAL-001
      roadmap_document: ROADMAP-2026-0001
      roadmap_revision: 1
      roadmap_item_id: RM-003
      relationship: advances
      contribution: "The window always loads its own server; tests are deterministic."
      local_ids: [G-01, R1, R2, R3]
use_case_alignment:
  status: pending
  mappings:
    - document_id: USECASE-2026-0001
      document_revision: 1
      scenario_ids: [SC-01]
      relationship: implements
      local_ids: [R1]
      contribution: "Server mode navigates to the port it actually bound."

tags:
  - bugfix
  - testing

confidentiality: internal
review_cycle: on-change
next_review_date: 2027-01-07
---

# Bind the local server port once

> **Status:** Implemented
> **Created:** 2026-12-07
> **Last Updated:** 2026-12-07
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** `infra/http_server.go`, `features/serving.go`, run modes, `integration_test.go`

## Decision Requested

Approve binding the window's local HTTP port exactly once (contract API-01), printing the bound URL in
`DEV_MODE` (API-02), and changing the integration tests to read that URL instead of choosing a port.

## Project Goals and Roadmap Alignment

| Project Goal / Revision | Roadmap Item / Revision | Local Goal / Requirement IDs | Relationship and Specific Contribution | Planned Evidence |
|---|---|---|---|---|
| GOALS-2026-0001 / GOAL-001 @ rev 1 | ROADMAP-2026-0001 / RM-003 @ rev 1 | G-01 / R1–R3 | advances: the window always loads its own server | T-01..T-03 |

## Original User Request

| ID | What Was Asked or Said | Source and Date | Interpretation Notes |
|---|---|---|---|
| UQ-01 | "fix the freePort race in the integration tests" | Conversation with Olivier, 2026-12-07 | The race is in the app's port selection too; the test can only identify its server if the server reports the bound port |

## Problem and Evidence

### Current User Journey

```text
 test / app                           OS                       other process
 ──────────                           ──                       ─────────────
 listen(:0) → port 54321, close ──▶   54321 free
                                      54321 ◀──────────────── binds 54321
 window: listen(:54321)          ──▶  EADDRINUSE → exit 1   (or, before F18, silent)
 test:   dial 54321              ──▶  connects to the OTHER process → GET / → 403
 app:    navigate :54321         ──▶  window shows the other process's page
```

Evidence: `TestDemo_Hello_ServesHTML` failed once with `status 403` during the 1.3.0 verification; it
passed 4/4 on rerun (REL-1.3.0 Known Issues).

## Goals and Non-Goals

| ID | Goal and Observable Outcome | Problems Solved | How It Solves Them | Success Signal |
|---|---|---|---|---|
| G-01 | The port the window navigates to is the port its own server holds | TOCTOU between choose and bind | Bind once; use the listener's port | T-01, T-02 |

Non-goals: loopback-only binding (RM-001); the `proxy_command` target's `$PORT`. A separate program must
bind that one, so a choose-then-bind gap remains for it.

## Proposed User Journey

```text
 window: listen(WINDOW_PORT or :0) ──▶ holds port P from the start
         serve on that listener; navigate to http://127.0.0.1:P
         DEV_MODE=1 ──▶ stderr: "window: serving http://127.0.0.1:P"
 test:   start with DEV_MODE=1, no WINDOW_PORT ──▶ read P from stderr ──▶ GET
```

## Requirements

| ID | Requirement | Type | Source and Relevance | Acceptance Criteria | Goal IDs |
|---|---|---|---|---|---|
| R1 | Server, proxy and wasm modes bind once and navigate to the bound port | functional | UQ-01 | T-02 | G-01 |
| R2 | A bind failure is reported on stderr and exits 1, before any window opens | functional | F18 | T-01 | G-01 |
| R3 | `DEV_MODE=1` prints the bound URL on stderr | functional | UQ-01 | T-03 | G-01 |
| R4 | Integration tests never choose a port themselves | testing | UQ-01 | `freePort` removed from `integration_test.go` | G-01 |

## Use Cases

USECASE-2026-0001 SC-01 (server mode navigates to `127.0.0.1:<port>`): unchanged for users, now race-free.

## Project Standards Baseline

| Standards Index | Revision | Validated At |
|---|---|---|
| docs/standards/index.md | 1 (draft) | 2026-12-07 |

## Project Validation

| Rule | Applicability | Proposal Evidence | Initial Result | Exception or Follow-Up |
|---|---|---|---|---|
| CODE-001 / ARCH-003 | Applies | `StaticServer.Listen` stays a function field | PASS | |
| PHIL-003 | Applies | API-01, API-02 below, before code | PASS | |
| QUAL-001 | Applies | T-01..T-03 | PASS (planned) | |

## Implementation Design

### Added, Changed and Removed Contracts

| Contract ID | CRUD | Kind | Exact Name | Change | Requirements |
|---|---|---|---|---|---|
| API-01 | UPDATE | port (features) | `StaticServer.Listen func(addr string, handler http.Handler, onFail func()) (int, error)` | Binds before returning; returns the bound port or the bind error. Was `func(addr, handler, onFail)` with no result | R1, R2 |
| API-02 | UPDATE | CLI output | `DEV_MODE=1` | Adds stderr line `window: serving http://127.0.0.1:<port>` | R3 |
| API-03 | UPDATE | Go func (infra) | `ResolvePort()` | Returns `WINDOW_PORT`, or 0 (bind picks), no longer a pre-chosen free port | R1 |

| IO ID | Kind | Name | Change |
|---|---|---|---|
| IO-01 | env var | `WINDOW_PORT` | Unchanged meaning; unset now means "the OS picks at bind time" |

### Architecture, Data, State and Interaction Visuals

```text
 before:  ResolvePort ─(listen+close)─▶ P ──▶ Listen(":P") goroutine ──▶ bind later (may fail / be stolen)
 after:   ResolvePort ─▶ WINDOW_PORT or 0 ──▶ Listen(":0") ─ net.Listen now ─▶ P held ─▶ Serve(ln) goroutine
                                                          └─ error ─▶ fatal: "window: …" exit 1
```

## Expected Code and Documentation Changes

| ID | Path | CRUD | Change IDs | Requirement IDs |
|---|---|---|---|---|
| F-01 | infra/http_server.go (+ test) | UPDATE | API-01, API-03 | R1, R2 |
| F-02 | features/serving.go | UPDATE | API-01 | R1 |
| F-03 | orchestrator/usecases/make_run_server_mode.go, make_run_proxy_mode.go, make_run_wasm_mode.go (+ tests) | UPDATE | API-01, API-02 | R1–R3 |
| F-04 | integration_test.go | UPDATE | — | R4 |
| F-05 | MAN-2026-0002, MAN-2026-0003 | UPDATE | API-02, IO-01 | R3 |

## Alternatives Considered

| Alternative | Why Rejected |
|---|---|
| Retry the test on a new port when the child exits | Still cannot tell whose server answered before our child exits |
| Pass a pre-bound listener to the child (`ExtraFiles`) | Test-only plumbing; leaves the app's own race |

## Risks and Rollback

| Risk | Trigger / Detection | Impact | Mitigation | Rollback Action | Owner |
|---|---|---|---|---|---|
| Something parses DEV_MODE output | scripts using DEV_MODE | One extra stderr line | stderr only | Revert API-02 | Olivier |

## Security Impact

Removes a path where a local process could get its page loaded into the window (with native bindings).

## Operational Impact

None.

## Compatibility Impact

`WINDOW_PORT` behaves as before. `DEV_MODE` gains one stderr line.

## Migration Requirements

None.

## Test and Validation Design

| ID | Type | Scope | Command | Expected Result |
|---|---|---|---|---|
| T-01 | unit | infra `ListenAndServe` | `go test ./infra -run TestListenAndServe` | port 0 → bound port > 0 that accepts connections; port in use → error |
| T-02 | unit | run modes | `go test ./orchestrator/usecases` | modes navigate to the port `Listen` returned |
| T-03 | integration | demos | `go test -count=5 -run TestDemo .` | PASS 5/5; tests read the URL from stderr |

## Documentation, Demo and Release Impact

| Artifact | Path | CRUD | Content |
|---|---|---|---|
| Manual | docs/manuals/man-2026-0003-cli-reference.md | UPDATE | `DEV_MODE` prints the URL |
| Manual | docs/manuals/man-2026-0002-window-yaml-reference.md | UPDATE | `WINDOW_PORT` unset → OS picks at bind |

## Requirements Alignment

| Requirement | User Request | Goal | Changes | Files | Tests |
|---|---|---|---|---|---|
| R1 | UQ-01 | G-01 | API-01, API-03 | F-01..F-03 | T-01, T-02 |
| R2 | UQ-01 | G-01 | API-01 | F-01, F-03 | T-01 |
| R3 | UQ-01 | G-01 | API-02 | F-03 | T-03 |
| R4 | UQ-01 | G-01 | — | F-04 | T-03 |

## Plan Strategy and Estimated Work

One change set: infra + port + three run modes + tests + two manuals.

## Open Questions

None.

## Implementation Record

Implemented on branch `fix-port-race`, 2026-12-07, as designed (no deviations).

| Test | Command | Result |
|---|---|---|
| T-01 | `go test ./infra -run 'TestListenAndServe\|TestResolvePort'` | PASS |
| T-02 | `go test ./orchestrator/usecases -run 'TestRunModes_NavigateToBoundPort\|TestRunServerMode_BindErrorIsFatal'` | PASS |
| T-03 | `go test -count=5 -run 'TestDemo\|TestBinary_ServerMode' .` | PASS 5/5 (7 tests per run) |
| R2 end to end | `TestBinary_PortInUse_ExitsWithError` | PASS: exit 1, `address already in use`, no serving line |
| Regression | `WVG_GUI_TESTS=1 go test -race -count=1 ./...` | PASS (10/10 packages, macOS 27.2 arm64) |

```text
 integration_test.go   freePort(t) + WINDOW_PORT=<guess>   ──▶   removed
                       startDemoServer → port from "window: serving http://127.0.0.1:<port>"
```

`GetFreePort` stays only for proxy mode's `$PORT`. That port is for `proxy_command`'s own server,
which a separate program must bind (non-goal).

## Approval

| Revision | Approver | Date | Decision |
|---|---|---|---|
| 1 | Olivier | 2026-12-07 | Requested ("fix the freePort race in the integration tests") |

## Related Documents

- [REL-1.3.0](../releases/v1/rel-1.3.0-release-notes.md): lists this race as a known issue.
- [MAN-2026-0002](../manuals/man-2026-0002-window-yaml-reference.md), [MAN-2026-0003](../manuals/man-2026-0003-cli-reference.md): `WINDOW_PORT` and `DEV_MODE`.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): RM-001 (loopback-only) stays separate.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-12-07 | Claude (agent, for Olivier) | Initial proposal |
| 2 | 2026-12-07 | Claude (agent, for Olivier) | Implemented; added implementation record |
