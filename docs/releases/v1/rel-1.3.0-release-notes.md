---
document_id: REL-1.3.0
title: Release 1.3.0
document_type: release
status: completed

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
  - window_events
  - socket_server
  - control_socket
  - webview_adapter
  - capy_codegen

affected_versions:
  from: "1.3.0"
  to: "1.3.0"

applicable_environments:
  - development
  - production
audience:
  - webview_gui users
  - backend, controller and app authors

scope: "Everything released in window 1.3.0: window lifecycle events and cancellable close, the 50 audit fixes, the UI-thread eval crash fix, Capy on its Rust engine, and the documentation migration."
reason: "Release record binding version 1.3.0 to tag v1.3.0 and commit 95e773ad34f796f5dca8447e7a6222ad640d908a."

related_documents:
  - PROP-2026-0002
  - PROP-2026-0003
  - PROP-2026-0004
  - INC-2026-0001
  - DEMO-2026-0001
  - API-2026-0001
  - API-2026-0004
  - MAN-2026-0002
  - MAN-2026-0003
  - STD-2026-0004
supersedes: null
superseded_by: null

version: "1.3.0"
git_tag: v1.3.0
git_commit: 95e773ad34f796f5dca8447e7a6222ad640d908a
release_date: 2026-12-07
source_branch: main
previous_version: "1.2.0"
previous_tag: null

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
      contribution: "Backends, controllers and pages learn about window lifecycle and can veto a close; run modes and transport stop crashing, hanging and leaking processes."
      local_ids: [U-01, U-02, U-03]
    - goal_document: GOALS-2026-0001
      goal_revision: 1
      goal_id: GOAL-002
      roadmap_document: ROADMAP-2026-0001
      roadmap_revision: 1
      roadmap_item_id: RM-005
      relationship: advances
      contribution: "Authoring-format compilers fixed; Capy on a maintained engine; the project builds from a clean checkout."
      local_ids: [U-04, U-05]
use_case_alignment:
  status: pending
  mappings:
    - document_id: USECASE-2026-0002
      document_revision: 2
      scenario_ids: [SC-01, SC-02, SC-03, SC-06, SC-07]
      relationship: implements
      local_ids: [U-01, U-02]
      contribution: "Window events over the backend protocol; ordered, lossless replies; clean shutdown."
    - document_id: USECASE-2026-0003
      document_revision: 1
      scenario_ids: [SC-01]
      relationship: implements
      local_ids: [U-04, U-05]
      contribution: ".capyx/.htmlx/.window apps compile correctly on the Rust Capy engine."
    - document_id: USECASE-2026-0004
      document_revision: 1
      scenario_ids: [SC-01]
      relationship: implements
      local_ids: [U-04]
      contribution: ".capytest results match real-DOM behaviour."

tags:
  - release

confidentiality: public
review_cycle: none
next_review_date: 2027-06-07
---

# Release 1.3.0

> **Status:** Completed
> **Created:** 2026-12-07
> **Last Updated:** 2026-12-07
> **Affected Versions:** 1.3.0
> **Owner:** Olivier
> **Affected Components:** window events, socket transport, control socket, webview adapter, Capy codegen

## Release Identity

```text
Release Version:          1.3.0
Git Tag:                  v1.3.0   (annotated; tag object 2c9c0c4ed487670b484ad900d7933ada0b5aa320)
Git Commit:               95e773ad34f796f5dca8447e7a6222ad640d908a
Release Date:             2026-12-07
Source Branch:            main
Previous Version:         1.2.0
Previous Tag:             none (1.2.0 was never tagged)
Previous Release Commit:  c13e2db ("Initial release: webview_gui v1.2.0")
Repository:               https://github.com/olivierdevelops/window
Merge into main:          4d82c6c (from window-lifecycle-events)
```

```text
 REL-1.3.0 ── version 1.3.0 ── tag v1.3.0 ──▶ commit 95e773ad… ──▶ exact source state
                                               (git describe --tags --exact-match → v1.3.0)
```

Artifact checksums (SHA-256), built from the tagged tree with `go build -trimpath -ldflags='-s -w'`:

| Artifact | SHA-256 |
|---|---|
| `window-1.3.0-darwin-arm64` | `ba854a6bf965d05e4fe62bcd93dcb399f4e3f645346df74cb881fff2c618b606` |
| `window-1.3.0-darwin-amd64` | `543eab193f04a02aabfded777fd4e5dc514f05782959cf293027d7ddfd2f910a` |
| `window-1.3.0-windows-amd64.exe` | `5ba712562d5fca104dd9c1947522cd29233b134d40ddff4d95f600723deee13c` |

No Linux artifact: the Linux build in `commands.yaml` needs Docker, which the release machine lacks.

## Plan

No separate plan documents. Each proposal carried its own plan strategy and implementation record:
PROP-2026-0002, PROP-2026-0003 and PROP-2026-0004.

## Project Goals and Roadmap Alignment

| Qualified Goal / Revision | Qualified Roadmap Item / Revision | Proposal Requirement / Plan Task | Released Update IDs | Contribution / Delivery Evidence | Goal Outcome Evidence / Remaining Gap |
|---|---|---|---|---|---|
| GOALS-2026-0001 GOAL-001 @ rev 1 (draft) | ROADMAP-2026-0001 RM-003 @ rev 1 (draft) | PROP-2026-0002 R1–R6; PROP-2026-0003 R1–R3 | U-01, U-02, U-03 | Tests listed below | Goals and roadmap are unapproved drafts; alignment stays `pending` |
| GOALS-2026-0001 GOAL-002 @ rev 1 (draft) | ROADMAP-2026-0001 RM-005 @ rev 1 (draft) | PROP-2026-0003 R4; PROP-2026-0004 R1–R5 | U-04, U-05 | Tests listed below | same |

## Use-Case Alignment

| Canonical Use Case / Revision | Scenario IDs | Proposal UC / Plan Task | Released Update IDs | Tests / Demo / Manual Evidence | Supported Versions / Remaining Gaps |
|---|---|---|---|---|---|
| USECASE-2026-0002 rev 2 | SC-01, SC-02, SC-03, SC-06, SC-07 | PROP-2026-0002, PROP-2026-0003 | U-01, U-02 | `infra/transport_fixes_test.go`, `make_window_events_test.go`, DEMO-2026-0001 lifecycle demo, API-2026-0001 rev 4 | 1.3.0; Windows/Linux not run |
| USECASE-2026-0003 rev 1 | SC-01 | PROP-2026-0003 R4, PROP-2026-0004 R1 | U-04, U-05 | `infra/compilers_groupd_test.go`, `demos/*/generate_test.go`, MAN-2026-0007 rev 3 | 1.3.0 |
| USECASE-2026-0004 rev 1 | SC-01 | PROP-2026-0003 R3 | U-04 | 15/15 `.capytest` suites, `infra/capyx_runtime_jsc_test.go`, MAN-2026-0008 rev 3 | 1.3.0; headless needs `node` |

## Project Standards Baseline

| Standards Index | Revision | Applicable Rules | Proposal Validation |
|---|---|---|---|
| `docs/standards/index.md` | 1 (draft standards) | PHIL-003, CODE-001/005, ARCH-003/006, QUAL-001/003, GATE-001…006 | PASS, except GATE-004 (3 layout violations that predate this release; EXC-001 requested) |

## User Requirements

| Requirement | Source | Released Update | Result |
|---|---|---|---|
| PROP-2026-0002 R1–R6 | "yes, add the close/lifecycle events" (2026-12-07) | U-01 | PASS |
| PROP-2026-0003 R1–R6 | "audit the program for bugs" / "complete it 100%" (2026-12-07) | U-02, U-04 | PASS |
| INC-2026-0001 | Window killed after ~1 s on macOS 27 (found 2026-12-07) | U-03 | PASS |
| PROP-2026-0004 R1–R5 | "move to capy's Go wrapper around the Rust engine" (2026-12-07) | U-05 | PASS |

## Added

- **Window lifecycle events** (`window_events: true`): `window:ready`, `window:focus`, `window:blur`,
  `window:resize`, `window:closed`. They go to the backend, the controller, or the page as DOM events.
- **Cancellable close.** `window:close_requested` asks before closing. Reply `{"cancel": true}` to keep
  the window open; no answer within 5 s closes it. `WINDOW.close()` and the `{"type":"close"}` push close
  without asking.
- Controlled mode: the `close_reply` command and the `window_events` param on `create_window`.
- `CAPYX.batch(fn)` in the `.capyx` runtime.

## Changed

- Windows sockets are `AF_UNIX` files under `%TEMP%`, not named pipes.
- `type:"eval"` messages and replies now run their code.
- Browser mode now navigates to `url` (or `proxy_target`) and re-injects the overlay after each navigation.
- Fatal errors always print to stderr. SIGINT and SIGTERM exit 130 and 143, and every child process
  group is stopped (SIGTERM, then SIGKILL after 3 s).
- Controlled mode exits with the controller's status. Commands on a closed window return
  `window "<id>" not found`.
- Capy runs on its Rust engine (`github.com/olivierdevelops/capy/rust/gobind` v0.12.1, WebAssembly on
  wazero). Output is identical. New cache folder: `<user cache dir>/webview_gui/capy-wasm` (~8 MB).
- wazero 1.7.0 → 1.9.0.

## Fixed

The 50 findings of the 2026-12-07 audit (PROP-2026-0003 F01–F50). Grouped:

```text
 transport   F01–F11   spin on disconnect, dropped/ordered replies, Windows socket, socket cleanup,
                       binding panics, http.get timeout, dialog filters
 run modes   F12–F23   leaked process trees, browser/proxy wiring, controlled-mode closes and exit
                       codes, hidden fatal errors, window size defaults, .app packaging escapes
 bridge/JS   F24–F38, F50  eval replies, reply races, unsettled promises, .capyx runtime bugs,
                       test kit and DOM shim accuracy, Python client eval
 compilers   F35, F39–F49  lone `{` hang, scoped CSS, name shadowing, ${…}, $e, </script>,
                       .htmlx props/escapes/stray directives, empty expect steps
```

Also INC-2026-0001: `Eval` and `SendEvent` run on the UI thread, so WebKit on macOS 27 no longer kills the
app about a second after the first server push.

## Removed

- The local `replace` of the Capy module and the dependency on the Go Capy engine.
- `infra.NewSocketServer` (unused, internal).

## Released Updates and Verification

| Update | Inciting User Requirement | What Changed | Do This | Expected Result | Evidence Source |
|---|---|---|---|---|---|
| U-01 | PROP-2026-0002 | Window events + cancellable close | `window demos/lifecycle/window.yaml`, click ✕ | The backend logs `window:close_requested`; the window stays open while it cancels | DEMO-2026-0001 (lifecycle); `TestMain` close-hook GUI check PASS |
| U-02 | PROP-2026-0003 R1–R2 | Transport, run modes, shutdown | `window ./missing.yaml` | `window: open ./missing.yaml: no such file or directory`, exit 1 | Observed 2026-12-07; `transport_fixes_test.go`, `proc_unix_test.go` PASS |
| U-03 | INC-2026-0001 | UI-thread eval | Run a backend that pushes events | The window stays open | INC-2026-0001 verification |
| U-04 | PROP-2026-0003 R3–R4 | Bridge, runtime, compilers | `window test demos/capyx/<suite>.capytest` for all suites | 15/15 pass | Observed 2026-12-07 with the release-state binary |
| U-05 | PROP-2026-0004 | Capy Rust engine | `window demos/capy/<app>.window` | The app opens; generated files are byte-identical to 1.2.0's engine | PROP-2026-0004 T-01 (131 files, 0 differences) |

## Tests

| Test | Requirement | Result |
|---|---|---|
| `WVG_GUI_TESTS=1 go test -race -count=1 ./...` on the release state (macOS 27.2 arm64, Go 1.24.1) | all | PASS (10/10 packages) |
| `go vet ./...` | GATE-006 | PASS |
| `window test demos/capyx/*.capytest` | GATE-003 | PASS 15/15 |
| Fresh clone + empty module cache `go build` | GATE-001 | PASS |
| Windows amd64 cross-build | PROP-2026-0003 F03, F13 | PASS (builds; not run) |
| `vhco validate .` | GATE-004 | FAIL: 3 violations that predate this release (EXC-001 requested) |

## Validation

Per requirement: PROP-2026-0002 PASS; PROP-2026-0003 PASS; INC-2026-0001 PASS; PROP-2026-0004 PASS.
Platform coverage is PARTIAL:

```text
 macOS   ██████████ built + tested
 Windows ███░░░░░░░ built, not run
 Linux   ░░░░░░░░░░ not built
```

## Measured Results

| Update | Requirement | Metric | Baseline | Expected Threshold | Actual | Result | Test Report and Source |
|---|---|---|---|---|---|---|---|
| U-05 | PROP-2026-0004 R3 | warm library compile + generate | n/a (new engine) | < 0.1 s | 0.02–0.03 s | PASS | PROP-2026-0004 T-03 |

## Incidents

INC-2026-0001 (eval off the UI thread killed the window on macOS 27): resolved in this release.

## Troubleshooting

None recorded. Two test-only problems were fixed during integration: missing JSC timers and a GUI-test
watchdog. Both are in the PROP-2026-0003 implementation record.

## Release Verification Guide and Demo

DEMO-2026-0001 (demo catalogue), including the `demos/lifecycle` walkthrough added by PROP-2026-0002.

## Manual

MAN-2026-0001 rev 3, MAN-2026-0002 rev 4, MAN-2026-0003 rev 4, MAN-2026-0004 rev 3, MAN-2026-0006 rev 3,
MAN-2026-0007 rev 3, MAN-2026-0008 rev 3.

## System

API-2026-0001 rev 4 (backend protocol), API-2026-0004 rev 4 (controlled mode).

## Documentation Impact

| Artifact | Decision | Updated Document or Reason |
|---|---|---|
| Release verification guide / demo | UPDATED | DEMO-2026-0001 (lifecycle demo) |
| README.md | UPDATED | Version 1.3.0; window events |
| System documentation | NOT APPLICABLE | No SYS documents exist |
| Architecture documentation | NOT APPLICABLE | Layering unchanged; ARCH-2026-0001 has stale pre-migration links (follow-up) |
| API and CLI reference | UPDATED | API-2026-0001, API-2026-0004, MAN-2026-0003 |
| Manual | UPDATED | See Manual |

## Source Changes

| Source | Change | Reason |
|---|---|---|
| `infra/window_close_hook*.go`, `orchestrator/usecases/make_window_events.go`, `assets/window_events.js` | Added | Window events (PROP-2026-0002) |
| `infra/socket_server.go`, `infra/control_socket.go`, `infra/proc_*.go` | Modified / Added | Transport and shutdown (PROP-2026-0003 A, B) |
| `orchestrator/usecases/make_run_*_mode.go`, `make_cleanup.go` | Modified / Added | Run modes, signals (PROP-2026-0003 B) |
| `assets/backend.js`, `assets/capyx_*.js` | Modified | Bridge and runtime (PROP-2026-0003 C) |
| `infra/capyx_*.go`, `infra/htmlx_*.go`, `infra/capytest.go`, `assets/htmlx.capy` | Modified | Compilers (PROP-2026-0003 D) |
| `infra/webview_adapter.go` | Modified | UI-thread eval (INC-2026-0001), binding panics |
| `infra/capy_codegen.go`, `go.mod`, `go.sum` | Modified | Capy Rust engine (PROP-2026-0004) |
| `appio/cli.go`, `README.md` | Modified | Version 1.3.0 |

## Known Issues

- `TestDemo_Hello_ServesHTML` can fail with a 403 under heavy load. `freePort` closes the port before the
  server binds it, so another process can take it.
- `vhco validate .`: 3 top-level layout violations that predate this release.

## Limitations

- Windows and Linux were not run. Untested there: the Windows `AF_UNIX` socket, `taskkill /T` shutdown and
  the GTK close hook.
- The Python demo clients use asyncio Unix sockets, which Windows lacks.
- Headless `.capytest` runs need `node` on PATH.
- The Capy binding embeds the engine as of 2026-09-14 (`rust/gobind/v0.12.1`). Newer Capy engine
  releases arrive only when Capy re-tags the binding.

## Follow-up Work

- Run on Windows and Linux; add a Linux release artifact.
- Fix the `freePort` race in the integration tests.
- Approve the draft goals, roadmap and standards so alignment can leave `pending`.
- Update ARCH-2026-0001's stale document links.

## Related Documents

- [PROP-2026-0002](../../proposals/prop-2026-0002-window-lifecycle-events-and-cancellable-close.md): window events.
- [PROP-2026-0003](../../proposals/prop-2026-0003-fix-the-2026-12-07-audit.md): the 50 audit fixes.
- [PROP-2026-0004](../../proposals/prop-2026-0004-run-capy-on-its-rust-engine.md): Capy on the Rust engine.
- [INC-2026-0001](../../incidents/inc-2026-0001-server-push-crashes-the-window-on.md): the UI-thread crash.
- [DEMO-2026-0001](../../demos/demo-2026-0001-demo-catalogue.md): verification walkthroughs.
- [STD-2026-0004](../../standards/std-2026-0004-quality-expectations.md): the gates and their 2026-12-07 results.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-12-07 | Claude (agent, for Olivier) | Release record for 1.3.0, tag v1.3.0, commit 95e773ad34f796f5dca8447e7a6222ad640d908a |
