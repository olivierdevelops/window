---
document_id: ROADMAP-2026-0001
title: webview_gui Product Roadmap
document_type: roadmap
status: draft

created_date: 2026-11-19
last_updated: 2026-11-19
document_revision: 1

authors:
  - Olivier
owner: Olivier
reviewers:
  - Olivier

systems:
  - webview_gui
components:
  - static-http-server
  - native-features
  - controlled-mode
  - webview-adapter
  - docs

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows
audience:
  - maintainers
  - contributors

scope: "Candidate roadmap items RM-001 to RM-005 for the next six months: security hardening, windowing fixes, desktop basics and bringing the documentation corpus up to the standard."
reason: "The documentation standard requires that every proposal and plan map to an approved roadmap item. This draft proposes candidate items from the 2026-11-19 code review for Olivier to approve, reorder or reject."

related_documents:
  - GOALS-2026-0001
  - API-2026-0002
  - API-2026-0004
supersedes: null
superseded_by: null

planning_horizon: "2026-11 to 2027-05 (six months)"

tags:
  - roadmap
  - security
  - windowing
  - documentation

confidentiality: internal
review_cycle: quarterly
next_review_date: 2027-02-19
---

# webview_gui Product Roadmap

> **Status:** Draft (candidate items only; roadmap inclusion never authorises coding)
> **Created:** 2026-11-19
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** static-http-server, native-features, controlled-mode, webview-adapter, docs

## Summary

Five candidate items, all in state `candidate`. They come from the 2026-11-19 code review: two
security fixes (RM-001, RM-002), a likely macOS crash in controlled mode (RM-003), missing desktop
basics (RM-004) and the documentation work this standard requires (RM-005). The review also
considered rewriting the project in Rust with GPUI and recommended against it, because GPUI has no
HTML engine and the HTML interface is the product (see "Dependencies, Risks and Deferred Work").

## Purpose, Horizon and Approved Goal Baseline

| Goal Document | Revision | Goal IDs | Approval Record |
|---|---|---|---|
| [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md) | 1 (draft) | GOAL-001 to GOAL-004 | **none yet.** This roadmap cannot be approved until the goal baseline is approved. |

Horizon: 2026-11 to 2027-05. All target horizons below are **estimates**, not commitments.

## Prioritization and Sequencing

```text
  now ─────────────────────────────────────────────────────────────▶ 2027-05

  [RM-001 loopback + token]──┐
                             ├──▶ security baseline (GOAL-004)
  [RM-002 origin-gated NATIVE]┘
           │
           ▼
  [RM-003 main-thread windows] ──▶ [RM-004 clipboard / menus / tray]
                                        (needs a window layer with a real event loop)

  [RM-005 docs corpus to standard] ── runs in parallel, unblocks every approval gate
```

Security first: RM-001 and RM-002 are small, contained and fix exposure that exists today. RM-003
comes before RM-004 because RM-004 probably needs a different window library (for example Wails v3
in Go, or wry and tao in Rust), and that choice should be made once threading is understood.

## Roadmap Item Catalogue

| Item ID | Name / Intended Outcome | Qualified Goal IDs / Revisions | Scope / Non-Goals | Priority / Rationale | Owner | Dependencies | Target Horizon / Confidence | Item State |
|---|---|---|---|---|---|---|---|---|
| RM-001 | **Loopback-only local server.** The app's HTTP server is reachable only from the same machine and requires a per-launch token. | GOALS-2026-0001 / GOAL-004 @ rev 1 (draft) | Server, proxy and wasm modes (`infra/http_server.go`, `orchestrator/usecases/make_run_*_mode.go`). Not: TLS. | P1: today the server listens on `:port` (all interfaces), exposing app files and proxied dev servers to the LAN. | Olivier | none | 2026-12, high confidence | candidate |
| RM-002 | **Native features limited to the app's origin.** `window.NATIVE.*` bindings refuse calls from pages that are not the app's own origin. | GOALS-2026-0001 / GOAL-004 @ rev 1 (draft) | `bindNativeFeatures` in `orchestrator/usecases/make_init_window.go`; url and browser modes; `js_inject`. Not: sandboxing backend processes. | P1: a remote page or a compromised CDN script can currently reach `NATIVE.os.exec`. | Olivier | RM-001 (shared origin and token design) | 2026-12, medium confidence | candidate |
| RM-003 | **Controlled-mode windows on the main thread.** Windows are created and driven from the main thread, with cross-thread calls dispatched. | GOALS-2026-0001 / GOAL-001 @ rev 1 (draft) | `orchestrator/usecases/make_run_controlled_mode.go`, `infra/webview_adapter.go`. Not: a new window library. | P2: `webview.New` and `Run` are called on goroutines; AppKit requires the main thread, so the `multiwindow` demo likely fails on macOS (not yet reproduced). | Olivier | none | 2027-01, medium confidence | candidate |
| RM-004 | **Desktop basics.** A native clipboard replaces the `execCommand` shim, plus application menus and a tray icon. | GOALS-2026-0001 / GOAL-001 @ rev 1 (draft) | The window layer behind `features.Windowing`. Not: installers or auto-update. | P3: expected by users shipping apps; `webview_go` lacks these APIs. | Olivier | RM-003; a window-library decision (ADR) | 2027-04, low confidence | candidate |
| RM-005 | **Documentation corpus to standard.** Migrated manuals and API docs restructured to their templates, the five use cases approved, a demo walkthrough recorded and the first release documented under Part II. | GOALS-2026-0001 / GOAL-001, GOAL-002, GOAL-003 @ rev 1 (draft) | `docs/`. Not: rewriting the content of correct guides. | P2: every approval gate in the standard depends on it. | Olivier | Approved goals and this roadmap | 2027-02, medium confidence | candidate |

## Acceptance and Evidence Plan

| Item ID | Exit / Acceptance Criteria | Verification / Measurement | Evidence Destination | Acceptance Owner |
|---|---|---|---|---|
| RM-001 | Connections from a non-loopback address are refused; a request without the launch token gets 403; all existing run modes still open their window. | Go tests on the server builder, plus a manual LAN probe | `docs/testing/` (TEST) | Olivier |
| RM-002 | A page outside the app origin calling `window.NATIVE.fs.readFile` gets a rejected promise; the app's own page still succeeds; a documented opt-in exists for trusted remote origins. | Go tests on the binding wrapper, plus a browser-mode demo | `docs/testing/`, `docs/demos/` | Olivier |
| RM-003 | The `multiwindow` demo opens, navigates and closes three windows on macOS without a crash; `Eval` and `Navigate` from the control socket take effect. | Manual demo walkthrough on macOS and Linux | `docs/demos/` | Olivier |
| RM-004 | Copy and paste work through the OS clipboard without `execCommand`; a menu and a tray item can be declared in `window.yaml`. | Demo walkthrough per OS | `docs/demos/`, `docs/manuals/` | Olivier |
| RM-005 | `vhco docs check .` reports no errors; USECASE-2026-0001 to 0005 approved; one REL document completed under §34. | `vhco docs check .`, review | `docs/reports/` | Olivier |

## Delivery and Outcome Ledger

| Item ID | Proposal / Revision / Requirements | Plan / Tasks | Tests / Validation | Demo / Manual | Released Updates / Version | Goal Outcome Evidence | Gaps / Next Action |
|---|---|---|---|---|---|---|---|
| RM-001 | none | none | none | none | none | none | Approve item, then write PROP. |
| RM-002 | none | none | none | none | none | none | Approve item, then write PROP. |
| RM-003 | none | none | none | none | none | none | Reproduce on macOS first; record an INC if it crashes. |
| RM-004 | none | none | none | none | none | none | Needs an ADR on the window library. |
| RM-005 | none | none | none | none | none | Docs migrated into the standard layout 2026-11-19 (no proposal; pre-standard housekeeping) | Approve goals and use cases. |

## Dependencies, Risks and Deferred Work

- **Deferred: rewriting in Rust with GPUI.** Considered 2026-11-19 and not recommended. GPUI draws
  native widgets and has no HTML or JS engine, so every run mode, authoring format and demo would be
  lost. Go is not the bottleneck: the window layer is about 60 lines over the system webview. If a
  Rust host is ever wanted, the like-for-like option is wry and tao (the Tauri webview stack), not
  GPUI. Revisit only with a goal that needs non-webview rendering.
- **Risk:** RM-002 changes url and browser mode behaviour for apps that rely on remote pages calling
  native features. Needs an explicit, documented opt-in.
- **Risk:** RM-004 likely requires replacing `webview_go`; the `features.Windowing` interface keeps
  that change inside `infra/webview_adapter.go` and `orchestrator/features/make_windowing.go`.

## Review, Approval and Baseline Changes

| Date | Item IDs | Previous → New Scope / Priority / State | Reason / Source | Approver | Dependent-Work Impact / Rebaseline |
|---|---|---|---|---|---|
| 2026-11-19 | RM-001 to RM-005 | none → candidate | Initial draft from the 2026-11-19 code review | pending (Olivier) | None until approved |

## Related Documents

- [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md): the draft goals each item maps to.
- [API-2026-0002](../api/api-2026-0002-native-features.md): the native-feature API that RM-002 restricts.
- [API-2026-0004](../api/api-2026-0004-controlled-mode-protocol.md): the controlled-mode protocol affected by RM-003.
- [Use-case index](../use-cases/index.md): the journeys whose limitations these items address.
- [Documentation standard §4.29](../DOCUMENTATION.md): the rules this document follows.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-11-19 | Claude (agent, for Olivier) | Initial draft with candidate items RM-001 to RM-005 |
