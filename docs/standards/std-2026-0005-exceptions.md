---
document_id: STD-2026-0005
title: Exceptions Register
document_type: standard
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
  - config-loader
  - window-cli
  - capyx-compiler
  - htmlx-compiler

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

scope: The register of requested and approved exceptions to the webview_gui project standards (PHIL, CODE, ARCH, QUAL and GATE rules), each with approver, reason, scope and expiry.
reason: Three current deviations — the top-level layout vs vhco validate, run modes in orchestrator/usecases, and a go.mod replace to a local checkout that no longer builds — would otherwise make the draft rules unsatisfiable from day one; recording them as requested exceptions makes them visible and decidable.

related_documents:
  - REF-2026-0001
  - STD-2026-0001
  - STD-2026-0002
  - STD-2026-0003
  - STD-2026-0004
  - GOALS-2026-0001
  - ROADMAP-2026-0001
supersedes: null
superseded_by: null

rule_ids: [EXC-001, EXC-002, EXC-003]
enforcement_level: an exception applies only once approved and before its expiry
validation_method: Each requested exception is reviewed by its approver; approved rows carry approver, approval date and expiry, and the standards index lists them.
review_triggers:
  - an exception reaches its expiry date
  - the rule an exception covers is revised
  - the deviation an exception covers is removed from the code

strategic_alignment:
  status: pending
  reason: Project goals GOALS-2026-0001 and roadmap ROADMAP-2026-0001 are draft and not yet approved; mappings are recorded once they are.
  owner: Olivier
  resolution_due: 2026-12-19
use_case_alignment:
  status: not-applicable
  reason: Engineering standards constrain how code is written; they change no user journey.

tags:
  - exceptions
  - governance
  - standards

confidentiality: internal
review_cycle: on-change
next_review_date: 2027-05-19
---

# Exceptions Register

> **Status:** Draft — no exception is approved; every row below is **requested** and awaits Olivier's decision.
> **Created:** 2026-11-19
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** config-loader, window-cli, capyx-compiler, htmlx-compiler

## Intent

Give every deliberate deviation from a project rule one row with an owner, a reason, a scope and an end
date, so deviations are decisions rather than drift (REF-2026-0001 §21.2: "An exception names its approver,
reason, scope and expiry").

## Rationale

The draft standards were written to match the code, but three deviations remain that a rule cannot simply
absorb without hiding a real disagreement or a real defect:

```text
   rule                         deviation in the code today                 requested exception
   ---------------------------  ------------------------------------------  -------------------
   ARCH-005 / GATE-004          appio/ assets/ site/ exist, io/ does not;   EXC-001
   (vhco validate layout)       vhco validate reports 4 violations
   AGENTS.md "use cases in      run modes are make_run_* builders in        EXC-002
   features/<f>/" + ARCH-005    orchestrator/usecases/
   GATE-001/002/006             go.mod replace → ../capylang-claude,        EXC-003 (withdrawn 2026-12-07)
   (clean build)                which has no go.mod → build fails
```

## Scope

Exceptions to any rule in STD-2026-0001 … STD-2026-0004. Exceptions to REF-2026-0001 itself are out of
scope; they follow that standard's own process.

## Rules

| Rule ID | Required Behaviour | Prohibited Behaviour | Enforcement |
|---|---|---|---|
| EXC-001 | Requested: the top-level layout of ARCH-005 (`appio/ assets/ domain/ features/ infra/ orchestrator/` + `demos/ docs/ site/`) is accepted even though `vhco validate .` expects exactly `domain/ features/ io/ infra/ orchestrator/` | Adding further top-level folders under cover of this exception | Applies only once approved |
| EXC-002 | Requested: run-mode builders (`make_run_*_mode.go`, `make_init_window.go`) stay in `orchestrator/usecases/` instead of pure use cases under `features/<f>/` (AGENTS.md) or a `usecases/` top-level folder (`.codestyle`) | Putting new pure, surface-blind use cases in `orchestrator/usecases/` | Applies only once approved |
| EXC-003 | **Withdrawn 2026-12-07** — no longer needed: `go.mod` has no local replace | — | — |

### EXC-001 — Top-level layout vs `vhco validate`

| Field | Value |
|---|---|
| Rule excepted | ARCH-005 (as checked by GATE-004 `vhco validate .`); PHIL-002 |
| Requested by / date | Claude agent for Olivier, 2026-11-19 |
| Approver | Olivier (not yet decided) |
| Reason | `appio/` already plays the VHCO `io` role (CLI + config loading); `assets/` holds `//go:embed` files that Go requires near the embedding package; `site/` is the GitHub Pages source deployed by `.github/workflows/pages.yml`. Renaming would churn every import for no behaviour change. |
| Scope | Exactly the folders `appio/`, `assets/`, `site/` and the absence of `io/` |
| Expiry | 2027-05-19 or when `vhco` gains a `dirs`/language configuration that removes the violations (AGENTS.md describes a `.vhco.json` `dirs` mapping; none exists here) |
| Alternative | Add `.vhco.json` with `"dirs": {"io": "appio"}` and exclusions, then drop this exception |

### EXC-002 — Run modes live in `orchestrator/usecases/`

| Field | Value |
|---|---|
| Rule excepted | AGENTS.md five-folder rule ("pure use cases in `features/<feature>/`"); `.codestyle` `usecases/` folder |
| Requested by / date | Claude agent for Olivier, 2026-11-19 |
| Approver | Olivier (not yet decided) |
| Reason | Each run mode composes several features (windowing, static server, backend bridge, native features) and is wired per mode; they are composition, which ARCH-004 places in the orchestrator. |
| Scope | `orchestrator/usecases/make_run_*_mode.go` and `make_init_window.go` |
| Expiry | 2027-05-19, or earlier if a proposal moves pure use cases into `features/` |

### EXC-003 — Local Capy `replace` in `go.mod`

| Field | Value |
|---|---|
| Rule excepted | GATE-001, GATE-002, GATE-006 (clean build, tests, vet) |
| Requested by / date | Claude agent for Olivier, 2026-11-19 |
| Approver | Olivier (not yet decided) |
| Reason | The Capy integration guide documents a local `replace` during co-development of Capy. **Observed 2026-11-19:** the target `../capylang-claude` exists but has no `go.mod`, so build, vet and 7 test packages fail. The exception can cover a working local replace, not a broken one. |
| Scope | The single `replace github.com/olivierdevelops/capy => …` line in `go.mod`, on development branches only |
| Expiry | 2026-12-19 |
| Condition | Before approval the replace must point to a checkout that builds, or be removed in favour of the tagged `v0.20.0`; never present in a release (REF-2026-0001 §32) |
| **Outcome** | **Withdrawn 2026-12-07.** The replace was removed. The tag `v0.20.0` could not be used because its `go.mod` declares `github.com/luowensheng/capy`. `go.mod` now requires `v0.20.1-0.20260913223039-ca4ce021c2dc` (commit `ca4ce02`, the last with Go code) from GitHub via the public Go proxy. Capy moved to Rust in `1c97a6b`, so later tags have no Go package. GATE-001, GATE-002 and GATE-006 pass on a clean checkout (STD-2026-0004, observation 2026-12-07). The same day the pin was replaced by the Rust engine's Go binding `capy/rust/gobind` v0.12.1 (PROP-2026-0004), still with no replace. |

```text
 before                                         after
 go.mod ─replace─▶ ../capylang-claude           go.mod ─require─▶ github.com/olivierdevelops/capy
                   (Rust only, no go.mod)                         @ ca4ce02 (pseudo-version, go.sum pinned)
 builds on: no machine                          builds on: any machine with Go + network
```

## Examples

```text
   requested ──► Olivier reviews ──► approved (approver, date, expiry recorded; index updated)
       │                    │
       │                    └──► rejected ──► code must change to meet the rule
       v
   expiry reached ──► renewed (new row revision) or removed (code fixed)
```

## Validation Method

At every standards review and before a release: every exception cited by a proposal, plan or release is
`approved` here, unexpired, and listed in [the standards index](index.md#approved-exceptions). Requested
rows grant nothing.

## Exceptions

This document is the register; it has no exceptions of its own.

## Owner and Review Triggers

Owner: Olivier. Review when any trigger in `review_triggers` fires, and at least by 2027-05-19.

## Project Goals and Roadmap Alignment

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| GOAL-001 (candidate, pending approval) — any-language desktop app from one binary | pending — ROADMAP-2026-0001 draft | EXC-003 | maintains — bounds the broken local Capy replace so the single binary builds again on a clean checkout | GOALS-2026-0001 rev 1 (draft) | GATE-001 green after EXC-003 is resolved |
| GOAL-002 (candidate, pending approval) — build-step-free authoring formats | pending — ROADMAP-2026-0001 draft | EXC-001, EXC-002 | constrains — records why the compilers' host layout differs from the VHCO tool's default | GOALS-2026-0001 rev 1 (draft) | Decision recorded by Olivier |

## Use-Case Alignment

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| not-applicable | — | — | Engineering standards constrain how code is written; they change no user journey. | — |

## Related Documents

- [DOCUMENTATION.md — REF-2026-0001](../DOCUMENTATION.md) — §21.2 defines what an exception must name.
- [Standards index](index.md) — lists approved exceptions (none yet) and the unresolved conflicts these rows come from.
- [STD-2026-0003 Architecture Rules](std-2026-0003-architecture-rules.md) — ARCH-005, the rule EXC-001 and EXC-002 relax.
- [STD-2026-0004 Quality Expectations](std-2026-0004-quality-expectations.md) — GATE-001/002/004/006, the gates these exceptions affect.
- [STD-2026-0001 Engineering Philosophy](std-2026-0001-engineering-philosophy.md) — PHIL-002, touched by EXC-001.
- [STD-2026-0002 Codebase Rules](std-2026-0002-codebase-rules.md) — the code rules an exception may later cover.
- [Project goals index](../goals/index.md) and [roadmaps index](../roadmaps/index.md) — where the pending strategic alignment will be resolved.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-11-19 | Olivier (drafted by Claude agent) | Initial register with three requested exceptions (EXC-001..003) |
| 2 | 2026-12-07 | Claude (agent, for Olivier) | EXC-003 withdrawn: the local Capy replace was removed and capy pinned to the last Go commit as a pseudo-version. |
| 3 | 2026-12-07 | Claude (agent, for Olivier) | EXC-003 outcome: notes the move to `capy/rust/gobind` (PROP-2026-0004). |
