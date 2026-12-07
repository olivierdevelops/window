---
document_id: USECASE-2026-0003
title: Author and run a .capyx app
document_type: use-case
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
  - capyx-compiler
  - window-cli
  - config-loader
  - static-http-server
  - webview-adapter

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows
audience:
  - app-authors
  - maintainers

scope: "The journey of writing a single-file reactive `.capyx` app (components, handlers, capabilities, orchestrator, mount) and running it with `window app.capyx`, including inspecting the generated output and the parse/validation error paths."
reason: "`.capyx` is the project's most distinctive authoring format; its compile-and-run behaviour and its error messages need one canonical definition for proposals, tests and the manual."

related_documents:
  - MAN-2026-0001
  - MAN-2026-0007
  - MAN-2026-0003
  - DEMO-2026-0001
  - USECASE-2026-0001
  - USECASE-2026-0004
  - GOALS-2026-0001
  - ROADMAP-2026-0001
supersedes: null
superseded_by: null

actors:
  - app-author
supported_surfaces:
  - cli
  - ui
availability: supported
version_applicability: "1.2.0 and later"

strategic_alignment:
  status: pending
  reason: "Project goals GOALS-2026-0001 and roadmap ROADMAP-2026-0001 are draft and not yet approved; mappings are recorded once they are."
  owner: Olivier
  resolution_due: 2026-12-19

tags:
  - capyx
  - reactive
  - vhco
  - compiler

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---

# Author and run a .capyx app

> **Status:** Draft
> **Created:** 2026-11-19
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** capyx-compiler, window-cli, config-loader, static-http-server, webview-adapter

## Purpose — Why and When to Use This Workflow

An **app author** wants a small interactive desktop app (a counter, a form, a checklist) in **one file**
with reactive state and no build step, node_modules or framework download. Success means `window app.capyx`
compiles the file and opens a working window, and a mistake in the file produces a pointed error.

Prefer another workflow when: the UI already exists as HTML (USECASE-2026-0001); the app needs a server
process (USECASE-2026-0002); you only want static matched-pair HTML (`.htmlx`, not yet a use case).

```text
 app.capyx ──parse──► components / handlers / capabilities / orchestrator / mounts
             │            │
             │        validate (≥1 component, mounts resolve, handlers exist, ports provided)
             │            │
             ▼            ▼
        line N error   emit window.yaml + static/index.html (signals runtime inlined)
        (exit 1)          │
                          ▼  written to a temp dir (or $WINDOW_OUT_DIR/<name>/)
                     LoadApp ─► server mode (USECASE-2026-0001 SC-01) ─► native window
```

## Project Goals and Roadmap Alignment

Alignment is **pending** (see front matter). Candidate mapping for review only:

| Qualified Goal / Revision | Qualified Roadmap Item / Revision | Contribution | Acceptance / Evidence |
|---|---|---|---|
| GOALS-2026-0001 / GOAL-002 (candidate, pending approval) | none | SC-01..SC-02 are the build-step-free authoring journey that compiles to the same runtime as plain HTML. | `demos/capyx/generate_test.go` `TestCompileAll`, `TestCounterReactivity`. |
| GOALS-2026-0001 / GOAL-003 (candidate, pending approval) | none | The VHCO isolation of units authored here is what USECASE-2026-0004 tests. | See USECASE-2026-0004. |

## Availability and Approved Baseline

| Revision | Availability | Applicable Versions / Environments | Approval Record | Proposal / Contract Baseline | Verified Release / Evidence |
|---|---|---|---|---|---|
| 1 | supported (behaviour exists in 1.2.0) | 1.2.0 and later; macOS, Linux, Windows | **Not approved.** Status stays `draft` until a human approves this revision and verified release evidence exists. | No approved proposal; language described in MAN-2026-0007. | Error paths SC-03, SC-04, SC-06 observed with installed `window` 1.2.0 on macOS, 2026-11-19. SC-01 window not observed (needs a GUI session). |

## Actors, Permissions and Preconditions

| Item | Definition |
|---|---|
| Actor | **app-author**, editing a `.capyx` file and running `window` from a terminal. |
| Trigger | Wanting a reactive single-file app. |
| Preconditions | `window` on `PATH`. No Node.js, Capy CLI or network needed (the signals runtime is embedded). |
| Permissions | Write access to the OS temp dir (or to `WINDOW_OUT_DIR`). |

## Inputs and Interface Contracts

| Field / Resource | Type / Constraints | Required / Default | Description | Exact CMD / API / IO Definition and Revision |
|---|---|---|---|---|
| `window <file>.capyx` | path; extension match is case-insensitive | required | Compiles and runs the file. | MAN-2026-0003 rev 2; `appio/cli.go` `loadCapyx` |
| `app "<title>" <W>x<H>` | header line | optional; default `"Capyx App"` 480×600 | Window title and size. | MAN-2026-0007; `infra/capyx.go` |
| `theme …` | line | optional | Theme variables. | MAN-2026-0007 |
| `component <name> … end` | block of HTML template with `{{ expr }}`, `on:<event>={method}`, `{#if}/{#elif}/{#else}/{/if}`, `{#for item in list}`, `{#match}` | ≥1 required | Dumb view. | MAN-2026-0007; `infra/capyx_template.go` |
| `handler <name> … end` | `state x = …`, `on m() … end` | optional | State + event methods. | MAN-2026-0007 |
| `capability` / `provide` / `orchestrator` blocks | — | optional | Ports, implementations, shared data. | MAN-2026-0007 |
| `mount <component> [use <handler>]` | line | optional; default = last component with same-named handler | What to render. | MAN-2026-0007 |
| `import …` | line | optional | Accepted and ignored (no-op). | `infra/capyx.go` |
| `WINDOW_OUT_DIR` (IO) | env var, directory | optional | Write generated files to `<dir>/<source basename>/` (replaced each run) instead of a temp dir; prints the path. | MAN-2026-0003; `appio/cli.go` `chooseOutputDir` |
| `DEBUG=1` (IO) | env var | optional | Shows compile errors (otherwise suppressed) and the generated-output path. | `appio/cli.go` |

## Scenario Catalogue

| Scenario ID | Name / Kind | Trigger / Preconditions | Expected Outcome | Acceptance Criteria | Planned Tests / Evidence |
|---|---|---|---|---|---|
| SC-01 | Write and run a counter / normal | Valid `counter.capyx` | Window "Counter" 420×300; clicking `+` updates the number | Generated `window.yaml` has `title`, `size`, `entry_path: "./static/index.html"`, `static_dirs: {"/static": ./static/}`; only effects that read a changed field re-run | `TestCompileAll`, `TestCounterReactivity`, `TestTodoListReactivity`, `TestSharedOrchestrator` (demos/capyx/generate_test.go) |
| SC-02 | Inspect generated output / alternate | `WINDOW_OUT_DIR=./out` | Files kept on disk | stderr `window: generated app written to ./out/<name>`; directory holds `window.yaml` and `static/index.html` | No automated test yet |
| SC-03 | Template syntax error / error | e.g. `<p>hi</div>` in a component | Exit 1, no window | With `DEBUG=1`: `transpile <path>: line <N>: component "<name>": </div> does not match <p>`; **without `DEBUG=1` nothing is printed** | No automated test yet; observed 2026-11-19 |
| SC-04 | Validation error / error | `mount` names an unknown component | Exit 1, no window | With `DEBUG=1`: `transpile <path>: mount references unknown component "<name>"` | No automated test yet; observed 2026-11-19 |
| SC-05 | Missing capability provider / error | Handler uses a port nothing provides | Exit 1 | `handler "<h>" needs capability "<C>" but nothing provides it` | No automated test yet; source only |
| SC-06 | File not found / error | Wrong path | Exit 1 | With `DEBUG=1`: `open <path>: no such file or directory` | Observed 2026-11-19 |

## SC-01 — Normal User Journey

| Step | Actor / Surface | Exact User Action / Input | System Response / Visible State | Next Step / Side Effects |
|---|---|---|---|---|
| 1 | author / editor | Write `counter.capyx` (header `app "Counter" 420x300`, `component counter … end`, `handler counter` with `state count = 0` and `on inc()`/`dec()`/`reset()`, `mount counter`) — as in `demos/capyx/counter.capyx` | n/a | — |
| 2 | author / CLI | `window counter.capyx` | Source parsed and validated; `window.yaml` + `static/index.html` (runtime inlined) written to a fresh temp dir `capyx_*`; config loaded; process `chdir`s there; server mode starts. | Temp dir is not deleted on exit. |
| 3 | author / UI | Click `+` three times | The span shows `3`; the paragraph switches to `3 and climbing.` | — |
| 4 | author / UI | Click `reset` | `0` and `back to zero.` | — |
| 5 | author / UI | Close the window | Process exits. | — |

```text
+-- Counter --------------------------- [-][o][x] +
|   Counter                                        |
|      [ - ]    3    [ + ]                         |
|   3 and climbing.                                |
|              ( reset )                           |
+--------------------------------------------------+

 state: count=0 --inc--> 1 --inc--> 2 --inc--> 3 --reset--> 0
                 \--dec--> -1 ("below zero.")
```

### CLI / API / UI and Other Surface Workflows

```text
$ window demos/capyx/counter.capyx                 # opens the window; prints nothing
$ WINDOW_OUT_DIR=./out window demos/capyx/counter.capyx
window: generated app written to out/counter
```

## Alternate, Error, Cancellation and Recovery Scenarios

### SC-02 — Inspect generated output

Set `WINDOW_OUT_DIR`. The directory `<WINDOW_OUT_DIR>/<source basename without extension>` is **deleted and
recreated** on each run. Open `static/index.html` there to see the emitted HTML, scoped CSS and compiled app JS.

### SC-03 — Template syntax error

Observed 2026-11-19 with:

```text
app "Bad" 300x200

component hello
  <div><p>hi</div>
end

mount hello
```

```text
$ window bad.capyx ; echo "exit=$?"
exit=1
$ DEBUG=1 window bad.capyx ; echo "exit=$?"
2026/11/19 12:15:04 transpile /…/bad.capyx: line 3: component "hello": </div> does not match <p>
exit=1
```

Other template errors with the same shape: `<tag> not closed (got "…")`, `{#for} needs `item in list``,
`{#for} not closed with {/for}`, `{#if} not closed with {/if}`, `{#match} not closed with {/match}`,
`unexpected "…" in template`. Top-level errors: `line N: unknown construct "<word>"`,
`component is missing a name`, `bad handler header`, `bad provide header`,
`a .capyx app needs at least one component`.

Note: the reported line is the line of the **block header** (`component hello`, line 3), not the line of the
broken tag.

### SC-04 — Validation error

```text
$ DEBUG=1 window bad2.capyx ; echo "exit=$?"
2026/11/19 12:15:04 transpile /…/bad2.capyx: mount references unknown component "nothere"
exit=1
```

Related: `mount "<c>" needs handler "<h>" (declare `handler <h>`)`.

### SC-05 — Missing capability provider

A handler that declares a port for capability `Store` with no `provide` for it fails validation with
`handler "<h>" needs capability "Store" but nothing provides it`. (Source: `infra/capyx.go` `validate`; not
observed in this revision.)

### SC-06 — File not found

```text
$ DEBUG=1 window missing.capyx ; echo "exit=$?"
2026/11/19 12:15:04 open /…/missing.capyx: no such file or directory
exit=1
```

Recovery for SC-03..SC-06: always re-run with `DEBUG=1` to see the message.

## Outputs, Postconditions and Side Effects

| Output / Effect | Detail |
|---|---|
| Files | `window.yaml`, `static/index.html` in a new temp dir per run (left behind), or in `$WINDOW_OUT_DIR/<name>/` (replaced). |
| Working directory | `chdir` to the generated dir. |
| Runtime | Same as USECASE-2026-0001 / SC-01 (server mode, HTTP on all interfaces, `backend.js` injected). |

## Non-Goals, Constraints and Compatibility

- Non-goals: multi-file imports (`import` is a no-op), server-side logic (use USECASE-2026-0002), hot reload.
- Constraints: compile errors are silent without `DEBUG=1`; temp dirs accumulate.
- Limitations inherited from server mode: RM-001 / RM-002 candidates (see USECASE-2026-0001).

## Acceptance, Tests and Verification

| Scenario ID | Behavior / Acceptance Criterion | Test / Validation Document | Result / Version / Evidence | Demo / Manual |
|---|---|---|---|---|
| SC-01 | All demos compile; reactivity updates only dependent effects | `TestCompileAll`, `TestCounterReactivity`, `TestTodoListReactivity`, `TestSharedOrchestrator` | Not executed in this revision (source build blocked by missing `../capylang-claude/go.mod`) | 25 demos in `demos/capyx/`; MAN-2026-0007 |
| SC-02 | Output dir reported and populated | no automated test yet | Not verified | MAN-2026-0003 |
| SC-03 | Mismatched tag → exit 1 with line + component | no automated test yet | Manual observation PASS 2026-11-19 (1.2.0) | MAN-2026-0007 |
| SC-04 | Unknown mount → exit 1 | no automated test yet | Manual observation PASS 2026-11-19 | MAN-2026-0007 |
| SC-05 | Unprovided capability → exit 1 | no automated test yet | Not verified | MAN-2026-0007 |
| SC-06 | Missing file → exit 1 | no automated test yet | Manual observation PASS 2026-11-19 | MAN-2026-0003 |

## Delivery and Change Traceability

| Scenario IDs | Proposal / Revision / Local UC IDs | Plan / Tasks | Source / Contract IDs | Release / Update IDs | Behavior Delta / Remaining Gaps |
|---|---|---|---|---|---|
| SC-01..SC-06 | none (pre-standard behaviour) | none | `appio/cli.go` (`loadCapyx`, `writeGeneratedFiles`), `infra/capyx.go`, `infra/capyx_template.go`, `infra/capyx_emit.go`, `infra/capyx_expr.go`, `assets/capyx_runtime.js` | Shipped before the standard (1.2.0); no `REL-` document | Compiler error tests; consider printing compile errors without `DEBUG=1`; report the failing template line rather than the block header. |

## Related Use Cases and Reading Order

1. [USECASE-2026-0001](usecase-2026-0001-run-an-html-app-from-window-yaml.md) — the runtime every `.capyx` app compiles into.
2. **This document.**
3. [USECASE-2026-0004](usecase-2026-0004-test-capyx-components-headlessly.md) — testing the components authored here.

## Related Documents

| Document | Relevance |
|---|---|
| [MAN-2026-0007 .capyx reactive apps](../manuals/man-2026-0007-capyx-reactive-apps.md) | Full language reference for every construct in the Inputs table. |
| [MAN-2026-0001 authoring formats](../manuals/man-2026-0001-authoring-formats.md) | How `.capyx` compares to `.htmlx`, `.window`, `.cs`. |
| [MAN-2026-0003 CLI reference](../manuals/man-2026-0003-cli-reference.md) | `WINDOW_OUT_DIR`, `DEBUG` and extension dispatch. |
| [DEMO-2026-0001 demo catalogue](../demos/demo-2026-0001-demo-catalogue.md) | The `demos/capyx/` apps used as SC-01 examples. |
| GOALS-2026-0001 / ROADMAP-2026-0001 | Draft GOAL-002/GOAL-003 referenced above. |

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-11-19 | Claude (agent, for Olivier) | Initial draft, grounded in `infra/capyx*.go`, `appio/cli.go` and observed error output of the installed `window` 1.2.0 binary. |
