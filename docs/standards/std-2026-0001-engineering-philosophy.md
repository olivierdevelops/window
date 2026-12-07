---
document_id: STD-2026-0001
title: Engineering Philosophy
document_type: standard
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
  - docs
  - window-cli
  - capyx-compiler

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

scope: The project-wide engineering principles behind webview_gui — closed-world functions, a self-describing structure, design-before-code, docs that describe the current state, and ASCII-first documentation — that the codebase, architecture and quality standards refine.
reason: The principles lived in the deleted .codestyle, in AGENTS.md (a generic template copied into this repository) and in a one-line CLAUDE.md instruction; this draft gathers them in one owned place so they can be approved, contradicted or excepted explicitly.

related_documents:
  - REF-2026-0001
  - STD-2026-0002
  - STD-2026-0003
  - STD-2026-0004
  - STD-2026-0005
  - GOALS-2026-0001
  - ROADMAP-2026-0001
supersedes: null
superseded_by: null

rule_ids: [PHIL-001, PHIL-002, PHIL-003, PHIL-004, PHIL-005]
enforcement_level: mandatory once approved; advisory while draft
validation_method: Code and document review against each rule's validation line; PHIL-002 and PHIL-004 additionally use vhco validate . and vhco docs check .
review_triggers:
  - CLAUDE.md or AGENTS.md changes
  - the VHCO pattern or the vhco tool changes major behaviour
  - a proposal requests an exception to a PHIL rule

strategic_alignment:
  status: pending
  reason: Project goals GOALS-2026-0001 and roadmap ROADMAP-2026-0001 are draft and not yet approved; mappings are recorded once they are.
  owner: Olivier
  resolution_due: 2026-12-19
use_case_alignment:
  status: not-applicable
  reason: Engineering standards constrain how code is written; they change no user journey.

tags:
  - philosophy
  - vhco
  - documentation

confidentiality: internal
review_cycle: on-change
next_review_date: 2027-05-19
---

# Engineering Philosophy

> **Status:** Draft — not yet approved; these rules do not govern proposals until Olivier approves them and [the standards index](index.md) marks them active.
> **Created:** 2026-11-19
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** docs, window-cli, capyx-compiler

## Intent

State the few principles every other webview_gui standard derives from, so that a reviewer can reject a
change for violating a principle even when no narrower rule covers the case.

```text
                       PHIL-001  closed-world functions
                                  │
           ┌──────────────────────┼───────────────────────┐
           v                      v                       v
   PHIL-002 self-describing   PHIL-003 design      PHIL-004 docs describe
   structure                  before code          the current state
           │                      │                       │
           v                      v                       v
   STD-2026-0003 ARCH-*    STD-2026-0004 GATE-*    PHIL-005 ASCII-first docs
   STD-2026-0002 CODE-*    proposals (REF §4.2)    STD-2026-0004 QUAL-003
```

## Rationale

- `.codestyle` (deleted in the working tree, still at `HEAD`) opened with one principle — *"A function's
  scope is defined by its parameters. It has access to nothing else."* — and built every VHCO rule on it.
- AGENTS.md, which CLAUDE.md now declares authoritative, adds the working loop: contract first, validate
  continuously, test, keep README and `docs/` current.
- CLAUDE.md adds one documentation rule: **"ALWAYS USE LOTS OF ASCII VISUALS IN DOCUMENTS"**.

Recording them here gives each principle an ID, an owner and an exception path. AGENTS.md is partly a
generic template (its "Project facts" describe an unrelated `email_provider` project), so only the
principles that apply to this repository are extracted; the rest is listed as a conflict in
[the index](index.md#unresolved-conflicts).

## Scope

All Go code, embedded assets, documentation under `docs/` and the top-level `README.md` of webview_gui.
Apps that *users* build with `window` (demos, `.capyx` files) are out of scope except where a rule says so.

## Rules

| Rule ID | Required Behaviour | Prohibited Behaviour | Enforcement |
|---|---|---|---|
| PHIL-001 | A function reaches only what it receives as parameters (closures built by the orchestrator count as parameters) | Hidden globals, service locators, ambient context, package-level mutable state used as a dependency | Mandatory once approved |
| PHIL-002 | The folder a file lives in tells what it may do (layers in STD-2026-0003) | Grab-bag folders (`utils/`, `shared/`, `common/`, `models/`) | Mandatory once approved |
| PHIL-003 | A change to a user-facing contract (CLI flag, `window.yaml` key, `NATIVE.*`/`BACKEND.*` API, socket protocol, authoring-format syntax) is designed and approved before it is coded | Coding a new contract item first and documenting it afterwards | Mandatory once approved |
| PHIL-004 | `README.md` and `docs/` describe the project as it is now; every change updates them | Docs that describe a past or planned state as current | Mandatory once approved |
| PHIL-005 | Documents explain structure, flows and states with ASCII visuals — lots of them | Mermaid or image-only diagrams for content a reader must review | Mandatory once approved |

### PHIL-001 — Closed-world functions

- **Intent:** every function is testable from its signature alone.
- **Rationale:** the core `.codestyle` principle; it is why features are structs of closures (CODE-001).
- **Scope:** all Go packages.
- **Required:** dependencies arrive as parameters or as closures built in `orchestrator/`.
- **Prohibited:** reading package-level mutable state or singletons as a hidden dependency.
- **Example:**

  ```go
  // ✔ the run mode receives its capabilities
  func MakeRunControlledMode(win features.Windowing, ctrl features.ControlledMode) func(*domain.AppConfig)

  // ✘ the run mode reaches for a global
  var globalWindow *infra.WebviewHandle
  func runControlled(cfg *domain.AppConfig) { globalWindow.WV.Navigate(cfg.URL) }
  ```

- **Validation:** code review; tests that construct the function with fakes prove it.
- **Enforcement level:** mandatory once approved. **Owner:** Olivier.
- **Exception process:** request an `EXC-NNN` in [STD-2026-0005](std-2026-0005-exceptions.md).

### PHIL-002 — Self-describing structure

- **Intent:** a newcomer understands the system from its folder list.
- **Rationale:** `.codestyle` "Top-Level Structure" and AGENTS.md "five folders" both state it; the exact
  folder list is defined in ARCH-005 of [STD-2026-0003](std-2026-0003-architecture-rules.md).
- **Required / Prohibited:** see the table.
- **Example:** `orchestrator/features/make_native_fs.go` — the path alone says "wiring that builds the
  NativeFS feature".
- **Validation:** `vhco validate .` (observed 2026-11-19: FAIL, see EXC-001).
- **Enforcement level:** mandatory once approved. **Owner:** Olivier. **Exception process:** as PHIL-001.

### PHIL-003 — Design before code

- **Intent:** the human approves the contract before the agent implements it.
- **Rationale:** AGENTS.md loop step 1–2 and DOCUMENTATION.md §4.2.1–4.2.4 / §24 (implementation only from
  approved contract items).
- **Required:** a proposal (`docs/proposals/`, REF-2026-0001 §12.1) with typed I/O tables for any new or
  changed CLI flag, config key, JS API, socket message or authoring-format construct.
- **Prohibited:** shipping an undeclared contract item.
- **Example:**

  ```text
   idea ──► PROP draft ──► human approves rev N ──► PLAN ──► code ──► TEST ──► docs
                 ▲                                        │
                 └──────── missing contract item ◄────────┘  (revise + re-approve first)
  ```

- **Validation:** release gate (REF-2026-0001 §34); reviewer checks each changed surface maps to an
  approved proposal row.
- **Note:** AGENTS.md also requires a hand-authored `vhco-contract.json`; none exists in this repository
  (observed 2026-11-19). Recorded as a conflict in [the index](index.md#unresolved-conflicts), not as a rule.
- **Enforcement level:** mandatory once approved. **Owner:** Olivier. **Exception process:** as PHIL-001.

### PHIL-004 — Docs describe the current state

- **Intent:** a reader of `README.md` + `docs/` gets a correct picture of the shipped behaviour.
- **Rationale:** AGENTS.md golden rule 9 and step 6; DOCUMENTATION.md §2.5 ("outdated information is more
  dangerous than missing information").
- **Required:** each change updates the affected manual/API/architecture page and README in the same change.
- **Prohibited:** leaving a page `active` after it stops being true; describing planned behaviour as current.
- **Validation:** `vhco docs check .` (GATE-005 in [STD-2026-0004](std-2026-0004-quality-expectations.md))
  plus reviewer reading.
- **Enforcement level:** mandatory once approved. **Owner:** Olivier. **Exception process:** as PHIL-001.

### PHIL-005 — ASCII-first documentation

- **Intent:** diagrams are reviewable as plain text in a diff, a terminal or an agent context.
- **Rationale:** CLAUDE.md: "ALWAYS USE LOTS OF ASCII VISUALS IN DOCUMENTS"; the owner's documentation
  preference excludes mermaid.
- **Required:** layouts, flows, sequences and state machines drawn as ASCII inside fenced `text` blocks.
- **Prohibited:** mermaid blocks; images as the only source of a diagram that must be reviewed.
- **Example:**

  ```text
   .capyx ──compile──► window.yaml + static/index.html ──► window ──► native webview
  ```

- **Validation:** `grep -rn '```mermaid' docs/` returns nothing; reviewer judges "lots".
- **Enforcement level:** mandatory once approved. **Owner:** Olivier. **Exception process:** as PHIL-001.

## Examples

```text
  Reviewer question                               Rule that answers it
  ----------------------------------------------  --------------------
  "Where does this new helper go?"                PHIL-002 → ARCH-005
  "Can this run mode read the config global?"     PHIL-001
  "Can I add the --watch flag and doc it later?"  PHIL-003 (no)
  "The page still says v1.1 behaviour — ok?"      PHIL-004 (no)
  "Can I paste a mermaid diagram?"                PHIL-005 (no)
```

## Validation Method

Per-rule validation lines above. Mechanical parts: `vhco validate .` (PHIL-002), `vhco docs check .`
(PHIL-004), `grep -rn '```mermaid' docs/` (PHIL-005). The rest is human review.

## Exceptions

None approved. Request one by adding an `EXC-NNN` row to [STD-2026-0005](std-2026-0005-exceptions.md).

## Owner and Review Triggers

Owner: Olivier. Review when any trigger in `review_triggers` fires, and at least by 2027-05-19.

## Project Goals and Roadmap Alignment

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| GOAL-001 (candidate, pending approval) — any-language desktop app from one binary | pending — ROADMAP-2026-0001 draft | PHIL-001, PHIL-002 | constrains — closed-world, layered code keeps the single binary maintainable | GOALS-2026-0001 rev 1 (draft) | Map once approved (due 2026-12-19) |
| GOAL-002 (candidate, pending approval) — build-step-free authoring formats | pending — ROADMAP-2026-0001 draft | PHIL-003, PHIL-004 | constrains — authoring-format syntax changes are designed and documented before release | GOALS-2026-0001 rev 1 (draft) | Map once approved (due 2026-12-19) |
| GOAL-003 (candidate, pending approval) — browser-free component testing | pending — ROADMAP-2026-0001 draft | PHIL-001 | enables — closed-world handlers/components are what make isolated `.capytest` runs possible | GOALS-2026-0001 rev 1 (draft) | Map once approved (due 2026-12-19) |

## Use-Case Alignment

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| not-applicable | — | — | Engineering standards constrain how code is written; they change no user journey. | — |

## Related Documents

- [DOCUMENTATION.md — REF-2026-0001](../DOCUMENTATION.md) — the governing standard; §2 principles and §4.26 standards rules overlap PHIL-003/004.
- [Standards index](index.md) — reading order, status of this draft and the AGENTS.md conflicts.
- [STD-2026-0002 Codebase Rules](std-2026-0002-codebase-rules.md) — code-level rules derived from PHIL-001.
- [STD-2026-0003 Architecture Rules](std-2026-0003-architecture-rules.md) — the folder and import rules behind PHIL-002.
- [STD-2026-0004 Quality Expectations](std-2026-0004-quality-expectations.md) — gates that check PHIL-002 and PHIL-004 mechanically.
- [STD-2026-0005 Exceptions](std-2026-0005-exceptions.md) — where exceptions to these principles are requested.
- [Project goals index](../goals/index.md) and [roadmaps index](../roadmaps/index.md) — where the pending strategic alignment will be resolved.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-11-19 | Olivier (drafted by Claude agent) | Initial draft extracted from `.codestyle` (HEAD), AGENTS.md and CLAUDE.md |
