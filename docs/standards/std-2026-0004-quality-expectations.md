---
document_id: STD-2026-0004
title: Quality Expectations and Validation Gates
document_type: standard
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
  - window-cli
  - capytest-runner
  - capyx-compiler
  - docs

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows
audience:
  - contributors
  - coding-agents
  - reviewers
  - release-managers

scope: The test, documentation and validation expectations for webview_gui and the exact commands that gate a change or release — go build, go vet, go test, window test for .capytest suites, vhco validate and vhco docs check — with the results observed on 2026-11-19.
reason: AGENTS.md demands green tests and green vhco validation but names commands for another project; this draft names the commands that exist here and records that most of them currently fail, so the gates are honest before anyone relies on them.

related_documents:
  - REF-2026-0001
  - STD-2026-0001
  - STD-2026-0002
  - STD-2026-0003
  - STD-2026-0005
  - GOALS-2026-0001
  - ROADMAP-2026-0001
supersedes: null
superseded_by: null

rule_ids: [QUAL-001, QUAL-002, QUAL-003, GATE-001, GATE-002, GATE-003, GATE-004, GATE-005, GATE-006]
enforcement_level: mandatory once approved; advisory while draft
validation_method: Run the gate commands listed under Validation Method from the repository root and record each result as PASS, PARTIAL, FAIL or NOT APPLICABLE.
review_triggers:
  - a gate command is added, renamed or removed
  - the go.mod replace directive for Capy changes
  - a new authoring format or test runner ships
  - a release is prepared (REF-2026-0001 §34)

strategic_alignment:
  status: pending
  reason: Project goals GOALS-2026-0001 and roadmap ROADMAP-2026-0001 are draft and not yet approved; mappings are recorded once they are.
  owner: Olivier
  resolution_due: 2026-12-19
use_case_alignment:
  status: not-applicable
  reason: Engineering standards constrain how code is written; they change no user journey.

tags:
  - quality
  - testing
  - gates
  - capytest

confidentiality: internal
review_cycle: on-change
next_review_date: 2027-05-19
---

# Quality Expectations and Validation Gates

> **Status:** Draft — not yet approved; these rules do not govern proposals until Olivier approves them and [the standards index](index.md) marks them active.
> **Created:** 2026-11-19
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** window-cli, capytest-runner, capyx-compiler, docs

## Intent

Define what "done" means for a webview_gui change — tests written and passing, `.capyx` components covered
by isolation tests, docs current — and the exact commands that prove it.

## Rationale

AGENTS.md says a change is done only when tests pass, `vhco validate .` is green and README + `docs/` are
current, but its command examples (`xllm …`, `email_provider`) belong to other projects. DOCUMENTATION.md
§21.2 requires proposals to record a standards baseline with PASS/FAIL per rule, which needs named,
runnable gates. On 2026-11-19 every code gate except one package's tests failed, which a reviewer must know
before treating "green" as meaningful:

```text
  gate       command                                   observed 2026-11-19   cause
  ---------  ----------------------------------------  -------------------   ----------------------------
  GATE-001   go build .                                FAIL                  go.mod replace → ../capylang-
  GATE-006   go vet ./...                              FAIL                  claude has no go.mod
  GATE-002   go test ./...                             FAIL                  same; only infra/native ok
  GATE-003   window test demos/capyx/*.capytest        FAIL (0 / 15)         installed window 1.2.0 exits
                                                                             1, no output; cannot rebuild
  GATE-004   vhco validate .                           FAIL (4 violations)   layout conflict, see EXC-001
  GATE-005   vhco docs check .                         FAIL (findings)       docs/ migration in progress
```

## Scope

Every change to the Go module, the embedded assets, the authoring-format compilers, the demos that carry
`.capytest` suites and `docs/`. Release-specific gates beyond these are defined by REF-2026-0001 §34.

## Rules

| Rule ID | Required Behaviour | Prohibited Behaviour | Enforcement |
|---|---|---|---|
| QUAL-001 | Every new or changed `make_*` factory, run mode and infra adapter gets a Go test in the same change | Merging behaviour with no test, or with a failing test | Mandatory once approved |
| QUAL-002 | Every `.capyx` demo whose handlers hold logic ships a `.capytest` suite next to it | Shipping handler logic that is only verified by clicking in a window | Mandatory once approved |
| QUAL-003 | A change updates the affected `docs/` page and README (PHIL-004) and leaves `vhco docs check .` with no new error | Docs drift; new `error` findings | Mandatory once approved |
| GATE-001 | `go build .` succeeds on a clean checkout | A `go.mod` that only builds on one machine | Blocking once approved (see EXC-003) |
| GATE-002 | `go test ./...` passes | Red tests at merge | Blocking once approved |
| GATE-003 | `window test <suite>.capytest` passes for every suite under `demos/capyx/` | A failing or skipped suite at merge | Blocking once approved |
| GATE-004 | `vhco validate .` passes, or every violation is covered by an approved exception | Unexplained violations | Blocking once approved (see EXC-001, EXC-002) |
| GATE-005 | `vhco docs check .` has no `error` findings for changed documents | New errors in changed docs | Blocking for docs changes once approved |
| GATE-006 | `go vet ./...` reports nothing | New vet findings | Blocking once approved |

### QUAL-001 — Tests for every factory, run mode and adapter

- **Intent:** behaviour is proven, not assumed.
- **Rationale:** AGENTS.md golden rule 8; `.codestyle` "test feature struct construction with mock infra".
- **Scope:** `orchestrator/**`, `infra/**`, `appio/**`.
- **Required:** a `_test.go` in the same package exercising the new behaviour with fakes.
- **Prohibited:** merging with a test that is red or skipped without an exception.
- **Current gap (observed 2026-11-19):** `orchestrator/features/` has tests for `make_controlled_mode`,
  `make_native_canvas`, `make_native_fs`, `make_native_os`, but none for `make_windowing`,
  `make_backend_bridge`, `make_static_server`, `make_native_dialogs`.
- **Validation:** GATE-002; reviewer checks the test exists.
- **Enforcement level:** mandatory once approved. **Owner:** Olivier.
- **Exception process:** request an `EXC-NNN` in [STD-2026-0005](std-2026-0005-exceptions.md).

### QUAL-002 — `.capyx` components ship isolation tests

- **Intent:** use the project's own browser-free test runner for its own demos.
- **Rationale:** the `.capytest` format exists so components can be tested with no browser or Selenium.
- **Scope:** `demos/capyx/` and any future first-party `.capyx` app.
- **Required:** `<name>.capytest` beside `<name>.capyx` when handlers hold logic.
- **Current state (observed 2026-11-19):** 37 `.capyx` files, 15 `.capytest` suites.
- **Example:**

  ```text
   demos/capyx/
   ├── counter.capyx       ─┐
   ├── counter.capytest    ─┘  window test demos/capyx/counter.capytest
   ├── accordion.capyx         (no suite — fine if it has no handler logic)
  ```

- **Validation:** GATE-003.
- **Enforcement level:** mandatory once approved. **Owner:** Olivier. **Exception process:** as QUAL-001.

### QUAL-003 — Docs stay current

- **Intent:** enforce PHIL-004 at change time.
- **Required:** the manual/API/architecture page for a changed surface and the README are updated in the
  same change; new docs follow REF-2026-0001 templates.
- **Validation:** GATE-005 plus reviewer reading.
- **Enforcement level:** mandatory once approved. **Owner:** Olivier. **Exception process:** as QUAL-001.

### GATE-001 … GATE-006 — the gate commands

Each gate: **intent** — a mechanical, reproducible yes/no; **rationale** — §21.2 baselines need named
commands; **scope** — the repository root; **required** — exit status 0 (GATE-004/005: no unexcepted
violations / no new errors); **prohibited** — merging or releasing on a red gate without an approved
exception; **validation** — run the command (below); **enforcement** — blocking once approved;
**owner** — Olivier; **exception process** — `EXC-NNN` in [STD-2026-0005](std-2026-0005-exceptions.md).

## Examples

```text
   change ──► GATE-001 build ──► GATE-006 vet ──► GATE-002 go test ──► GATE-003 capytest
                                                                          │
              GATE-005 docs check ◄── GATE-004 vhco validate ◄────────────┘
                     │
                     v
               ready for review        (any red gate → fix, or request EXC-NNN)
```

## Validation Method

Run from the repository root; record each result as PASS, PARTIAL, FAIL or NOT APPLICABLE.

```sh
go build -o /tmp/window-check .                          # GATE-001
go vet ./...                                             # GATE-006
go test ./...                                            # GATE-002
for t in demos/capyx/*.capytest; do window test "$t"; done   # GATE-003 (window built from this tree)
vhco validate .                                          # GATE-004
vhco docs check .                                        # GATE-005
```

Observed on 2026-11-19 (macOS, Go 1.24.1, vhco 1.7.1):

| Gate | Result | Evidence |
|---|---|---|
| GATE-001 | FAIL | `reading ../capylang-claude/go.mod: open …/capylang-claude/go.mod: no such file or directory` — the `replace github.com/olivierdevelops/capy => …/capylang-claude` target no longer contains a Go module |
| GATE-006 | FAIL | same error |
| GATE-002 | FAIL | `[setup failed]` for `infra`, `orchestrator`, `orchestrator/features`, `orchestrator/usecases`, `demos/capyx`, `demos/cs`, `demos/htmlx`; `ok webview_gui/infra/native` |
| GATE-003 | FAIL | `window test` with the installed `~/Documents/bin/window` (reports 1.2.0) exits 1 with no output for all 15 suites; a binary from this tree cannot be built (GATE-001) |
| GATE-004 | FAIL | 4 violations: extra top-level folders `appio`, `assets`, `site`; missing `io` |
| GATE-005 | FAIL | `docs/` is being migrated to REF-2026-0001 in this change; findings remain open (see the migration report in the index) |

Observed on 2026-12-07 (macOS 27.2, Go 1.24.1, branch `window-lifecycle-events`, after capy was pinned):

| Gate | Result | Evidence |
|---|---|---|
| GATE-001 | PASS | `go build .` on this tree and on a fresh `git clone`. capy resolves from the public Go proxy as `v0.20.1-0.20260913223039-ca4ce021c2dc` (commit `ca4ce02`, the last with Go code) |
| GATE-006 | PASS | `go vet ./...` reports nothing |
| GATE-002 | PASS | `go test -race -count=1 ./...`: all 10 packages `ok` (a `node` on PATH is needed for the capyx tests) |
| GATE-003 | PASS | 15/15 `demos/capyx/*.capytest` with a `window` built from this tree (needs `node` on PATH) |
| GATE-004 | FAIL | 3 violations: extra top-level folders `appio`, `site`; missing `io` (EXC-001 requested) |
| GATE-005 | PASS for changed docs | no `error` findings in the documents changed on this branch; 22 errors remain in unchanged documents |

```text
            2026-11-19   2026-12-07
 GATE-001   FAIL         PASS
 GATE-006   FAIL         PASS
 GATE-002   FAIL         PASS
 GATE-003   FAIL 0/15    PASS 15/15
 GATE-004   FAIL (4)     FAIL (3)
 GATE-005   FAIL         PASS for changed docs
```

## Exceptions

None approved. Requested: EXC-001, EXC-002 (affect GATE-004) and EXC-003 (affected GATE-001/002/006; withdrawn 2026-12-07, no longer needed) in
[STD-2026-0005](std-2026-0005-exceptions.md).

## Owner and Review Triggers

Owner: Olivier. Review when any trigger in `review_triggers` fires, and at least by 2027-05-19.

## Project Goals and Roadmap Alignment

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| GOAL-003 (candidate, pending approval) — browser-free component testing | pending — ROADMAP-2026-0001 draft | QUAL-002, GATE-003 | verifies — the project's own demos are held to the isolation-test promise it makes to users | GOALS-2026-0001 rev 1 (draft) | GATE-003 green on all suites |
| GOAL-001 (candidate, pending approval) — any-language desktop app from one binary | pending — ROADMAP-2026-0001 draft | GATE-001, GATE-002 | verifies — the single binary builds and its tests pass on a clean checkout | GOALS-2026-0001 rev 1 (draft) | GATE-001/002 green |

## Use-Case Alignment

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| not-applicable | — | — | Engineering standards constrain how code is written; they change no user journey. | — |

## Related Documents

- [DOCUMENTATION.md — REF-2026-0001](../DOCUMENTATION.md) — §21.2 (standards baseline per proposal) and §34 (release gate) consume these gates.
- [Standards index](index.md) — lists these gates and the current red state.
- [STD-2026-0001 Engineering Philosophy](std-2026-0001-engineering-philosophy.md) — PHIL-004, which QUAL-003 enforces.
- [STD-2026-0002 Codebase Rules](std-2026-0002-codebase-rules.md) — the factories and adapters QUAL-001 requires tests for.
- [STD-2026-0003 Architecture Rules](std-2026-0003-architecture-rules.md) — ARCH-005, checked by GATE-004.
- [STD-2026-0005 Exceptions](std-2026-0005-exceptions.md) — requested exceptions EXC-001..003 that touch these gates.
- [Project goals index](../goals/index.md) and [roadmaps index](../roadmaps/index.md) — where the pending strategic alignment will be resolved.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-11-19 | Olivier (drafted by Claude agent) | Initial draft; gate commands and results observed on 2026-11-19 |
| 2 | 2026-12-07 | Claude (agent, for Olivier) | Added the 2026-12-07 gate observation: GATE-001/002/003/006 pass after capy was pinned; EXC-003 withdrawn. |
