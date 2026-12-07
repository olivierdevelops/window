---
document_id: GOALS-2026-0001
title: webview_gui Project Goals
document_type: project-goals
status: draft

created_date: 2026-11-19
last_updated: 2026-12-07
document_revision: 3

authors:
  - Olivier
owner: Olivier
reviewers:
  - Olivier

systems:
  - webview_gui
components:
  - window-cli
  - config-loader
  - static-http-server
  - backend-socket-bridge
  - native-features
  - htmlx-compiler
  - window-lang-compiler
  - capyx-compiler
  - capytest-runner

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

scope: "Why webview_gui exists, who it serves, the outcomes it commits to (GOAL-001 to GOAL-004), its non-goals and how each outcome is measured."
reason: "The documentation standard requires one authoritative, approved statement of project outcomes that proposals, plans, tests and releases can map to. None existed; this draft derives the goals from the README and from the 2026-11-19 code review, for Olivier to confirm, edit or reject."

related_documents:
  - ROADMAP-2026-0001
  - USECASE-2026-0001
  - USECASE-2026-0002
  - USECASE-2026-0003
  - USECASE-2026-0004
supersedes: null
superseded_by: null

planning_horizon: "2026-11 to 2027-05 (six months)"

tags:
  - goals
  - strategy

confidentiality: internal
review_cycle: 6-months
next_review_date: 2027-05-19
---

# webview_gui Project Goals

> **Status:** Draft (awaiting approval by Olivier; does not govern any work until approved)
> **Created:** 2026-11-19
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** window-cli, config-loader, static-http-server, backend-socket-bridge, native-features, htmlx-compiler, window-lang-compiler, capyx-compiler, capytest-runner

## Summary

`webview_gui` (the `window` binary) lets people build desktop apps with an HTML/CSS/JS interface and a
backend in any language, from one prebuilt binary, with no build step. This draft states four outcome
goals. GOAL-001 to GOAL-003 restate what the README already promises. GOAL-004 is an enabling security
goal proposed by the 2026-11-19 code review and needs Olivier's explicit confirmation.

## Purpose and Project Vision

```text
                      who                         what they get
  +-------------------------------+     +-----------------------------------+
  | script / backend authors      | --> | a native window for their program |
  | (Python, Node, Rust, Go, ...) |     | without learning Electron/Tauri   |
  +-------------------------------+     +-----------------------------------+
  | app authors who want one file | --> | .htmlx / .window / .capyx / .cs   |
  | and no node_modules           |     | compiled and run in one command   |
  +-------------------------------+     +-----------------------------------+
  | authors who need confidence   | --> | component tests with no browser   |
  +-------------------------------+     +-----------------------------------+

            one binary:  window  +  window.yaml  +  static/  (+ optional backend)
```

The project exists because putting a GUI on an existing program normally means adopting a heavy
toolchain (Node for Electron, Rust and Node for Tauri, Go for Wails). `window` keeps the toolchain
on the maintainer's side: users download one binary and use whatever language they already have.

## Original Sources and Evidence

| Source ID | User / Business / Problem Statement | Source and Date | Interpretation / Constraints |
|---|---|---|---|
| SRC-01 | "Build native desktop apps with **any language** as the backend. Write your UI in HTML/CSS/JS and connect a backend in Python, Node.js, Rust, Go, or any other language over a simple socket protocol." | [README.md](../../README.md), first committed 2026-05-29 | The HTML UI and the language-neutral backend protocol are the core promise; anything that drops either is out of scope. |
| SRC-02 | "Authoring formats (`.htmlx`, `.window`, `.capyx`, `.cs`) transpile or compile into a runnable app in one step." | [README.md](../../README.md) | "One step" means no separate build tool or package install. |
| SRC-03 | "`.capyx` components are isolated, so you can test them with no browser." | [README.md](../../README.md), [MAN-2026-0008](../manuals/man-2026-0008-capyx-testing.md) | Testing must not need Selenium, Chrome or a display. |
| SRC-04 | Code review findings: the local HTTP server listens on every network interface (`net.Listen("tcp", ":0")` and `":%d"` in `infra/http_server.go` and the run modes), and native features are bound to whatever page the window loads (`orchestrator/usecases/make_init_window.go`). | Agent code review in conversation with Olivier, 2026-11-19 | Not a user statement. GOAL-004 derived from it is **proposed**, and Olivier must confirm it is a project goal. |

## Scope and Non-Goals

In scope:

- desktop apps whose interface is rendered by the operating system's webview;
- backends as a subprocess (any language), a WASM module, or no backend (native features only);
- the source formats `.htmlx`, `.window`, `.capyx`, `.cs` and plain HTML;
- macOS, Linux and Windows hosts with their system webview.

Non-goals:

- **A native, GPU-drawn UI toolkit** (for example GPUI). The HTML/JS interface is the product; see the
  2026-11-19 assessment summarised in [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md).
- Bundling a browser engine (the Electron model).
- Mobile platforms.
- Competing with Tauri or Electron on installers, auto-update and code signing within this horizon.

## Goal Catalogue

| Goal ID | Outcome and Beneficiaries | Rationale / Source IDs | Owner | Priority | Scope / Non-Goals | Outcome Status | Review Date |
|---|---|---|---|---|---|---|---|
| GOAL-001 | A backend author with only the `window` binary and their own language runtime can scaffold, run and ship a desktop app with an HTML interface. | The core promise (SRC-01). | Olivier | P1 | Server, url, proxy, wasm and controlled modes; backends over the socket protocol. Not: bundled runtimes for the backend language. | in-progress | 2027-05-19 |
| GOAL-002 | An app author can write an app in a single source format and run it with one command, with no build step and no package install. | SRC-02. | Olivier | P1 | `.htmlx`, `.window`, `.capyx`, `.cs`. Not: a general-purpose web bundler. | in-progress | 2027-05-19 |
| GOAL-003 | An app author can test `.capyx` components and handlers headlessly, with no browser, and see failures clearly. | SRC-03. | Olivier | P2 | `.capytest` runner and Test Bench. Not: end-to-end tests of other formats. | in-progress | 2027-05-19 |
| GOAL-004 | **Proposed (enabling, security).** An app's native capabilities and local server are reachable only by that app: nothing is exposed to the network or to remote pages by default. | SRC-04. Needs owner confirmation. | Olivier | P1 (proposed) | Loopback-only serving, origin-restricted native bindings, opt-in features. Not: sandboxing the backend process. | planned | 2026-12-19 |

## Success and Measurement

| Goal ID | Baseline / Source | Metric or Observable Acceptance Condition | Target / Horizon | Measurement Method | Evidence / Latest Result |
|---|---|---|---|---|---|
| GOAL-001 | Not measured. `--init` and the Python `counter` demo exist; no recorded run on Linux or Windows. | On a clean machine per OS with only the `window` binary and Python 3: `window --init myapp` then `window myapp/window.yaml` opens a window, and `window demos/counter/window.yaml` completes a backend round trip. | All three OSes, 2027-05 (estimate) | Recorded demo walkthrough per OS (DEMO document) | none yet |
| GOAL-002 | 7 `.htmlx`, 34 `.window`, 37 `.capyx` and 5 `.cs` demo sources exist (counted 2026-11-19); there is no recorded pass rate. | Every demo source compiles and opens with `window <file>`, with no other tool installed. | 100 % of demo sources, 2027-02 (estimate) | Scripted compile-only run over `demos/` plus a manual open sample (TEST document) | none yet |
| GOAL-003 | 15 `.capytest` files exist under `demos/capyx/` (counted 2026-11-19). | `window test <file>.capytest` passes for every file on a machine with no browser installed, and a deliberately broken assertion fails with a non-zero exit. | All `.capytest` files, 2027-02 (estimate) | CI job without a browser (TEST document) | none yet |
| GOAL-004 | Fails today per SRC-04: the server binds all interfaces, and native bindings are not origin-checked. Opt-in per feature already holds. | (a) The app's port is not reachable from another host on the LAN. (b) A remote page loaded in url or browser mode cannot call `window.NATIVE.fs` or `window.NATIVE.os`. (c) No native feature is bound unless it is listed in `native_features`. | All three, 2026-12 (estimate) | Automated tests for (b) and (c); a manual LAN probe for (a) (TEST documents) | none yet |

## Roadmap and Delivery Alignment

| Goal ID | Roadmap Document / Revision / Item IDs | Proposals / Plans | Releases | Outcome Evidence | Gaps / Next Review |
|---|---|---|---|---|---|
| GOAL-001 | [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md) rev 1 / RM-003, RM-004 | none yet | none since adoption | none | No per-OS evidence. |
| GOAL-002 | ROADMAP-2026-0001 rev 1 / RM-005 | none yet | none | none | No automated demo pass rate. |
| GOAL-003 | ROADMAP-2026-0001 rev 1 / RM-005 | none yet | none | none | No CI job. |
| GOAL-004 | ROADMAP-2026-0001 rev 1 / RM-001, RM-002 | none yet | none | none | Goal itself awaits confirmation. |

## Constraints, Dependencies and Risks

```text
   GOAL-001 ----depends on----> system webview per OS (WebKit / WebKitGTK / WebView2)
   GOAL-002 ----depends on----> Capy Rust engine via github.com/olivierdevelops/capy/rust/gobind (WebAssembly)
   GOAL-004 ----constrains----> GOAL-001 (remote-URL modes must not gain native access)
```

- Engineering rules live in [docs/standards/](../standards/index.md); they are not repeated here.
- Capy runs as its Rust engine compiled to WebAssembly, through the tagged Go binding
  `github.com/olivierdevelops/capy/rust/gobind` (PROP-2026-0004). Builds are reproducible and get engine
  fixes. The binding embeds a prebuilt `.wasm`, so new engine releases reach `window` only when Capy
  re-tags the binding.
- Risk: GOAL-004 changes default behaviour of url and browser modes. Apps that rely on native features
  from remote pages would break, so the change needs an explicit opt-in path.

## Review, Approval and Baseline Changes

| Date | Revision | Change | Approver | Impact |
|---|---|---|---|---|
| 2026-11-19 | 1 | Initial draft for review | pending (Olivier) | None until approved. Every downstream document records `strategic_alignment: pending` until then. |

Approval needed: Olivier confirms, edits or removes each goal, especially the proposed GOAL-004, then
records an `approval` block and sets the status to `approved` and then `active`.

## Related Documents

- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): the candidate roadmap items that would deliver these goals.
- [Use-case index](../use-cases/index.md): the canonical user journeys (USECASE-2026-0001 to 0005) that make these goals concrete.
- [Standards index](../standards/index.md): the engineering rules that constrain how the goals are pursued.
- [README.md](../../README.md): source SRC-01 to SRC-03, the published product promise.
- [Documentation standard §4.28](../DOCUMENTATION.md): the rules this document follows.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-11-19 | Claude (agent, for Olivier) | Initial draft derived from README.md and the 2026-11-19 code review |
| 2 | 2026-12-07 | Claude (agent, for Olivier) | Capy dependency note: pinned to the last Go commit instead of a local replace; risk that Capy is Rust-only now. |
| 3 | 2026-12-07 | Claude (agent, for Olivier) | Capy dependency note: now the Rust engine through `capy/rust/gobind` (PROP-2026-0004). |
