---
document_id: USECASE-2026-0004
title: Test .capyx components without a browser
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
  - capytest-runner
  - capyx-testbench
  - capyx-compiler
  - window-cli

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows
audience:
  - app-authors
  - testers
  - maintainers

scope: "The journey of testing `.capyx` components in isolation: writing a `.capytest` suite and running it headlessly with `window test <suite>.capytest` (CI), and exploring/recording scenarios in the interactive Test Bench with `window test --ui <app>.capyx`, including failing-assertion and error paths."
reason: "Browser-free component testing is a differentiating capability; its commands, output format, exit codes and failure modes need one canonical definition so CI users and the manual agree."

related_documents:
  - MAN-2026-0008
  - MAN-2026-0007
  - MAN-2026-0003
  - USECASE-2026-0003
  - GOALS-2026-0001
  - ROADMAP-2026-0001
supersedes: null
superseded_by: null

actors:
  - app-author
  - tester
  - ci-system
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
  - capytest
  - testing
  - test-bench
  - ci

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---

# Test .capyx components without a browser

> **Status:** Draft
> **Created:** 2026-11-19
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** capytest-runner, capyx-testbench, capyx-compiler, window-cli

## Purpose — Why and When to Use This Workflow

An **app author** or **tester** (including a non-developer) wants to prove a `.capyx` component behaves
correctly, with no Selenium, Playwright or real services. A **CI system** wants a pass/fail exit code.

| Surface | Command | For |
|---|---|---|
| Headless suite runner | `window test <suite>.capytest` (or just `window <suite>.capytest`) | CI; fast terminal feedback |
| Interactive Test Bench | `window test --ui <app>.capyx` | exploring one component by hand; recording a scenario by clicking |

Both run the same kernel (`assets/capyx_testkit.js`): headless under Node with a DOM shim, the bench inside
the real webview. Not for: testing plain HTML apps or subprocess backends (no use case yet).

```text
                      app.capyx ──harness build──► __CAPYX_TEST__ (components, handlers, providers, meta)
                                                        │
                         capyx_testkit.js kernel ◄──────┘  mount isolated · set state · mock · drive · assert
                         │                                   │
      window test suite.capytest                    window test --ui app.capyx
      parse ─► Node + DOM shim ─► results           webview: picker · preview · editors · recorder
      stdout ✓/✗ ─► exit 0 / 1                      "PASS — all steps green" / "FAIL — n step(s) failed"
```

## Project Goals and Roadmap Alignment

Alignment is **pending** (see front matter). Candidate mapping for review only:

| Qualified Goal / Revision | Qualified Roadmap Item / Revision | Contribution | Acceptance / Evidence |
|---|---|---|---|
| GOALS-2026-0001 / GOAL-003 (candidate, pending approval) | none | SC-01..SC-05 are the browser-free component-testing journey. | `TestCapyTestCounterSuite`, `TestCapyTestNotesMocks`, `TestCapyTestDetectsRegressions`, `TestAllCapyTestSuites`, `TestCapyxBenchSmoke`. |

## Availability and Approved Baseline

| Revision | Availability | Applicable Versions / Environments | Approval Record | Proposal / Contract Baseline | Verified Release / Evidence |
|---|---|---|---|---|---|
| 1 | supported (behaviour exists in 1.2.0) | 1.2.0 and later; macOS, Linux, Windows (headless runner needs Node.js) | **Not approved.** Status stays `draft` until a human approves this revision and verified release evidence exists. | No approved proposal; format described in MAN-2026-0008. | Error paths SC-03, SC-04, SC-06 observed with installed `window` 1.2.0 on macOS, 2026-11-19. SC-01/SC-02 not observed: Node.js was not on `PATH` in the verification environment. SC-05 not observed (needs a GUI session). |

## Actors, Permissions and Preconditions

| Item | Definition |
|---|---|
| Actors | **app-author / tester** (writes and runs suites, uses the bench); **ci-system** (runs suites, reads exit code). |
| Trigger | A component was written or changed (USECASE-2026-0003). |
| Preconditions | `window` on `PATH`. Headless runs: **Node.js on `PATH`** (`node`). Bench: none beyond the webview. The suite's `use` path must point at a readable `.capyx`. |
| Permissions | Write access to the OS temp dir (the runner writes `capytest_*/run.js`, removed afterwards). |

## Inputs and Interface Contracts

| Field / Resource | Type / Constraints | Required / Default | Description | Exact CMD / API / IO Definition and Revision |
|---|---|---|---|---|
| `window test <suite>.capytest` | path | required | Headless run; also reachable as `window <suite>.capytest`. | MAN-2026-0003 rev 2; `appio/cli.go` `handleTestCommand`, `runCapyTestSuite` |
| `window test --ui <app>.capyx` (also `-ui`) | path | required | Opens the Test Bench window. | MAN-2026-0003; `appio/cli.go` `loadCapyxBench` |
| `suite "<name>"` | line | optional | Suite title printed above results. | MAN-2026-0008 rev 2; `infra/capytest.go` |
| `use <path>` | line; relative to the suite file | **required** | App under test. | MAN-2026-0008 |
| `scenario "<name>"` + steps | block | ≥1 required | Steps: `mount`, `set`, `mock … returns [seq]`, `click`, `input`, `fire`, `call`, `expect text / no text / state / count / called / class`. Values are JSON; a bare word is a string. | MAN-2026-0008; `infra/capytest.go` |
| Comments | lines starting `#` or `//` | optional | Ignored. | `infra/capytest.go` |
| `node` (IO) | executable on `PATH` | required for headless | Runs the assembled kernel program. | `infra/capytest_run.go` |
| `DEBUG=1` (IO) | env var | optional | Without it, parse/setup errors are not printed (exit status still 1). | `appio/cli.go` |

## Scenario Catalogue

| Scenario ID | Name / Kind | Trigger / Preconditions | Expected Outcome | Acceptance Criteria | Planned Tests / Evidence |
|---|---|---|---|---|---|
| SC-01 | Headless suite passes / normal | `demos/capyx/counter.capytest`, Node on PATH | ✓ per scenario, summary, exit 0 | stdout lists `✓ <scenario>` for all 5 scenarios and `5 passed, 0 failed`; exit status 0 | `TestCapyTestCounterSuite`, `TestAllCapyTestSuites` (15 suites in demos/capyx/) |
| SC-02 | Failing assertion / error | A suite whose expectation is wrong | ✗ per failing scenario with failing step details; exit 1 | Failing scenario printed `✗ <name>` then `      ✗ <op>: <message>` per failing step; summary `N passed, M failed`; exit 1 | `TestCapyTestDetectsRegressions` |
| SC-03 | Suite syntax error / error | Step before any `scenario`, unknown step, bad `mock` | Exit 1, no results | With `DEBUG=1`: `<suite path>: line <N>: <reason>` (e.g. `step "click" before any scenario`); **without `DEBUG=1` nothing is printed** | No automated test yet; observed 2026-11-19 |
| SC-04 | Node.js missing / error | `node` not on PATH | Exit 1 | With `DEBUG=1`: `headless .capytest runs require Node.js on PATH (the interactive bench does not): exec: "node": executable file not found in $PATH`; silent otherwise | Tests skip with `node not on PATH`; observed 2026-11-19 |
| SC-05 | Explore and record in the Test Bench / alternate | `window test --ui counter.capyx` | Bench window; recorded `.capytest` text; Run shows PASS/FAIL | Picker lists every component; each preview click appends a step; **▶ Run scenario** shows `PASS — all steps green` or `FAIL — <n> step(s) failed` and per-step ✓/✗ | `TestCapyxBenchSmoke`, `TestCompileCapyxBenchPage` (infra/capyx_bench_test.go) |
| SC-06 | No path given / error | `window test` | Usage line, exit 1 | stderr `usage: window test <suite.capytest>  \|  window test --ui <app.capyx>` (printed even without `DEBUG`) | Observed 2026-11-19 |
| SC-07 | Suite without `use` / error | Suite lacks `use` | Exit 1 | With `DEBUG=1`: `<suite path>: suite has no `use <app.capyx>`` | No automated test yet; source only |

## SC-01 — Normal User Journey

| Step | Actor / Surface | Exact User Action / Input | System Response / Visible State | Next Step / Side Effects |
|---|---|---|---|---|
| 1 | author / editor | Write `counter.capytest` with `suite`, `use ./counter.capyx`, and scenarios (see `demos/capyx/counter.capytest`) | n/a | — |
| 2 | author or CI / CLI | `window test demos/capyx/counter.capytest` | Suite parsed; `use` path resolved relative to the suite; app compiled in **harness mode**; one Node program assembled (DOM shim + runtime + harness JS + kernel + suite JSON) and run. | Temp dir `capytest_*` created and removed. No window opens. |
| 3 | author / terminal | Read output | Results printed (format below). | — |
| 4 | CI | Read exit status | 0 when `failed == 0`, else 1. | Gate the pipeline. |

```text
  Counter component
  ✓ starts at zero
  ✓ increments on +
  ✓ decrements on -
  ✓ reset returns to zero from any state
  ✓ shows climbing message when positive

  5 passed, 0 failed

```

(Format from `printSuiteResult` in `appio/cli.go` and MAN-2026-0008; not observed in this revision because
Node.js was unavailable.)

```text
 [suite file] --parse--> [parsed] --compile harness--> [kernel program] --node--> [results]
      |  syntax error (SC-03)            |  no `use` (SC-07)        |  node missing (SC-04)       |
      +---------------- exit 1, silent unless DEBUG=1 --------------+                             |
                                                                         failed>0 ? exit 1 (SC-02) : exit 0
```

### CLI / API / UI and Other Surface Workflows

CLI: as above. Equivalent forms: `window test x.capytest` and `window x.capytest`.
UI: SC-05 below. There is no HTTP surface.

## Alternate, Error, Cancellation and Recovery Scenarios

### SC-02 — Failing assertion

```text
suite "Broken"
use ./counter.capyx

scenario "wrong expectation"
    mount counter
    click "+"
    expect state count 5
    expect text "99"
```

Expected output shape (source: `printSuiteResult`):

```text
  Broken
  ✗ wrong expectation
      ✗ expectState: <kernel message>
      ✗ expectText: <kernel message>

  0 passed, 1 failed
```

Exit status 1. The exact kernel messages were not observed in this revision. Recovery: fix the component
or the expectation; reproduce interactively with SC-05.

### SC-03 — Suite syntax error

```text
$ window test bad.capytest ; echo "exit=$?"
exit=1
$ DEBUG=1 window test bad.capytest ; echo "exit=$?"
2026/11/19 12:14:49 /…/bad.capytest: line 3: step "click" before any scenario
exit=1
```

Other parser messages: `unknown step "<op>"`, `unknown expectation "<kind>"`, `mount needs a component name`,
`mock needs Capability.method, got "<x>"`, `mock <C>.<m> must be followed by `returns``,
`mock seq expects a JSON array: …`, `expect count needs a number: …`, `no scenarios found`.

### SC-04 — Node.js missing

```text
$ DEBUG=1 window test demos/capyx/counter.capytest ; echo "exit=$?"
2026/11/19 12:14:53 headless .capytest runs require Node.js on PATH (the interactive bench does not): exec: "node": executable file not found in $PATH
exit=1
```

Without `DEBUG=1` the same run prints nothing and exits 1, which in CI looks like an unexplained failure.
Recovery: install Node.js or use SC-05.

### SC-05 — Explore and record in the Test Bench

| Step | Actor / Surface | Exact User Action / Input | System Response / Visible State |
|---|---|---|---|
| 1 | tester / CLI | `window test --ui demos/capyx/counter.capyx` | Bench page compiled (runtime + kernel + bench inlined) to a temp dir and opened in a window. First component pre-selected. |
| 2 | tester / UI | Pick a component on the left | Isolated preview re-mounted in the centre. |
| 3 | tester / UI | Click `+` in the preview | Step `click "+"` appended to **Recorded scenario (.capytest)**. |
| 4 | tester / UI | Set state / mock a capability on the right (`set`, `mock` buttons) | `set …` / `mock …` steps appended. |
| 5 | tester / UI | **text contains** or **snapshot state as expectations** | `expect …` steps appended. |
| 6 | tester / UI | **▶ Run scenario** | Per-step ✓/✗ list; status `PASS — all steps green` or `FAIL — <n> step(s) failed`; preview re-mounted clean. |
| 7 | tester / UI | Select the recorded text and paste it into a `.capytest` file | The bench has no save-to-disk action; copying is manual. |

```text
+-- Test Bench ---------------------------------------------------------------+
| components   | preview (isolated)            | initial state   count [0 ] set |
| > counter    |   Counter   [-]  1  [+]       | events  [inc] [dec] [reset]    |
|              |   1 and climbing.             | mocks   (none for counter)     |
|              | text: "Counter - 1 + 1 and…"  | [text contains] [snapshot…]    |
|              | state: {count: 1}             |                                |
+-----------------------------------------------------------------------------+
| Recorded scenario (.capytest)            [▶ Run scenario] [Clear]           |
|   mount counter                                                              |
|   click "+"                                                                  |
|   expect state count 1                                                       |
| PASS — all steps green                                                       |
|   ✓ mount   ✓ click   ✓ expectState                                          |
+-----------------------------------------------------------------------------+
```

(Layout from `assets/capyx_testbench.js` and MAN-2026-0008; not observed in this revision.)

### SC-06 — No path given

```text
$ window test ; echo "exit=$?"
2026/11/19 12:14:49 usage: window test <suite.capytest>  |  window test --ui <app.capyx>
exit=1
```

### SC-07 — Suite without `use`

`<suite path>: suite has no `use <app.capyx>`` (with `DEBUG=1`), exit 1. Source only.

## Outputs, Postconditions and Side Effects

| Output / Effect | Detail |
|---|---|
| stdout | Suite name, ✓/✗ per scenario, failing step details, `N passed, M failed`. |
| Exit status | 0 all passed; 1 any failure or any setup/parse error. |
| Files | Headless: temp `capytest_*/run.js`, removed. Bench: temp dir `capyx_*` with `window.yaml` + page, left behind. |
| Isolation | Each scenario mounts in a fresh detached root; mocks replace capability ports; no real I/O. |

## Non-Goals, Constraints and Compatibility

- Non-goals: end-to-end tests across components, tests for subprocess backends, screenshot/visual diffing,
  JUnit/JSON report output.
- Constraints: headless runs require Node.js; setup errors are silent without `DEBUG=1`; the bench cannot
  save files.
- Compatibility: suites are plain text; the same suite runs headlessly and (as recorded text) in the bench.

## Acceptance, Tests and Verification

| Scenario ID | Behavior / Acceptance Criterion | Test / Validation Document | Result / Version / Evidence | Demo / Manual |
|---|---|---|---|---|
| SC-01 | All scenarios ✓, exit 0 | `TestCapyTestCounterSuite`, `TestCapyTestNotesMocks`, `TestAllCapyTestSuites` | Not executed in this revision (source build blocked by missing `../capylang-claude/go.mod`; Node.js not on PATH) | `demos/capyx/*.capytest`; MAN-2026-0008 |
| SC-02 | Wrong expectation fails, exit 1 | `TestCapyTestDetectsRegressions` | Not executed | MAN-2026-0008 |
| SC-03 | Parse error → exit 1 with line number | no automated test yet | Manual observation PASS 2026-11-19 (1.2.0) | MAN-2026-0008 |
| SC-04 | Missing Node → exit 1 with explanation under `DEBUG=1` | test skip path only | Manual observation PASS 2026-11-19 | MAN-2026-0008 |
| SC-05 | Bench builds with 4 inlined scripts; recorder runs | `TestCapyxBenchSmoke`, `TestCompileCapyxBenchPage` | Not executed | MAN-2026-0008 |
| SC-06 | Usage printed, exit 1 | no automated test yet | Manual observation PASS 2026-11-19 | MAN-2026-0003 |
| SC-07 | Missing `use` → exit 1 | no automated test yet | Not verified | MAN-2026-0008 |

## Delivery and Change Traceability

| Scenario IDs | Proposal / Revision / Local UC IDs | Plan / Tasks | Source / Contract IDs | Release / Update IDs | Behavior Delta / Remaining Gaps |
|---|---|---|---|---|---|
| SC-01..SC-07 | none (pre-standard behaviour) | none | `appio/cli.go` (`handleTestCommand`, `runCapyTestSuite`, `printSuiteResult`, `loadCapyxBench`), `infra/capytest.go`, `infra/capytest_run.go`, `infra/capyx_testkit.go`, `assets/capyx_testkit.js`, `assets/capyx_dom_shim.js`, `assets/capyx_testbench.js` | Shipped before the standard (1.2.0); no `REL-` document | Print setup errors without `DEBUG=1`; tests for SC-03/SC-06/SC-07; optional bench save action; machine-readable report for CI. |

## Related Use Cases and Reading Order

1. [USECASE-2026-0003](usecase-2026-0003-author-and-run-a-capyx-app.md) — authoring the components under test.
2. **This document.**

## Related Documents

| Document | Relevance |
|---|---|
| [MAN-2026-0008 capyx testing](../manuals/man-2026-0008-capyx-testing.md) | Full `.capytest` step reference and bench walkthrough behind SC-01..SC-05. |
| [MAN-2026-0007 .capyx reactive apps](../manuals/man-2026-0007-capyx-reactive-apps.md) | Component/handler/capability model that makes isolation possible. |
| [MAN-2026-0003 CLI reference](../manuals/man-2026-0003-cli-reference.md) | `window test` command forms and `DEBUG`. |
| GOALS-2026-0001 / ROADMAP-2026-0001 | Draft GOAL-003 referenced above. |

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-11-19 | Claude (agent, for Olivier) | Initial draft, grounded in `infra/capytest*.go`, `appio/cli.go`, `assets/capyx_testbench.js` and observed error output of the installed `window` 1.2.0 binary. |
