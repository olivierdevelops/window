---
document_id: STD-2026-0002
title: Codebase Rules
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
  - webview-adapter
  - native-features
  - backend-socket-bridge
  - controlled-mode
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

scope: Code-level conventions for the webview_gui Go module — feature structs of capability functions, where factories live, consumer-owned interfaces, naming, thin infra adapters and package-level state — as practised in the code today.
reason: The .codestyle guide that defined these conventions was deleted from the working tree when CLAUDE.md switched to AGENTS.md, and AGENTS.md does not restate most of them; without this draft the conventions the code follows would have no written home.

related_documents:
  - REF-2026-0001
  - STD-2026-0001
  - STD-2026-0003
  - STD-2026-0004
  - STD-2026-0005
  - GOALS-2026-0001
  - ROADMAP-2026-0001
supersedes: null
superseded_by: null

rule_ids: [CODE-001, CODE-002, CODE-003, CODE-004, CODE-005, CODE-006]
enforcement_level: mandatory once approved; advisory while draft
validation_method: Code review against each rule plus the grep/listing commands in Validation Method; vhco validate . checks snake_case file names.
review_triggers:
  - a new feature struct, factory or run mode is added
  - an infra file grows business or compiler logic
  - AGENTS.md annotation requirements are adopted or dropped

strategic_alignment:
  status: pending
  reason: Project goals GOALS-2026-0001 and roadmap ROADMAP-2026-0001 are draft and not yet approved; mappings are recorded once they are.
  owner: Olivier
  resolution_due: 2026-12-19
use_case_alignment:
  status: not-applicable
  reason: Engineering standards constrain how code is written; they change no user journey.

tags:
  - codebase
  - vhco
  - conventions

confidentiality: internal
review_cycle: on-change
next_review_date: 2027-05-19
---

# Codebase Rules

> **Status:** Draft — not yet approved; these rules do not govern proposals until Olivier approves them and [the standards index](index.md) marks them active.
> **Created:** 2026-11-19
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** webview-adapter, native-features, backend-socket-bridge, controlled-mode, capyx-compiler, htmlx-compiler

## Intent

Make every new piece of Go code in webview_gui look like the existing pieces: capabilities as structs of
functions, wiring in `make_*` factories under `orchestrator/`, adapters as thin wrappers in `infra/`.

## Rationale

These conventions come from `.codestyle` (at `HEAD`; deleted in the working tree) and are visible in the
code: eight feature structs in `features/`, eleven `make_*` factories in `orchestrator/features/`, seven
`make_run_*`/`make_init_*` run-mode builders in `orchestrator/usecases/`. Writing them down keeps agents
and contributors from re-introducing classes, globals or wiring outside the orchestrator.

```text
   features/native_fs.go                 orchestrator/features/make_native_fs.go
   ┌───────────────────────────┐         ┌──────────────────────────────────────┐
   │ type NativeFS struct {    │ ◄─built─│ func MakeNativeFS() features.NativeFS │
   │   ReadFile  func(...)     │   by    │   ReadFile: func(p) { return          │
   │   WriteFile func(...)     │         │      infranative.ReadFile(p) }        │
   │   ReadDir   func(...)     │         └───────────────────┬──────────────────┘
   │   WatchFile func(...)     │                             │ closes over
   │ }   // shape only         │                             v
   └───────────────────────────┘         infra/native/fs.go  (thin adapter, fsnotify)
```

## Scope

All production `.go` files of the module. Test files follow CODE-004 naming only.

## Rules

| Rule ID | Required Behaviour | Prohibited Behaviour | Enforcement |
|---|---|---|---|
| CODE-001 | A feature is a struct whose fields are functions (`features.Windowing`, `features.NativeFS` …) | `FeatureImpl` types, constructors or methods with dependencies inside `features/` | Mandatory once approved |
| CODE-002 | Every factory, wiring file and composed implementation lives in `orchestrator/` as `make_<thing>.go` exporting `Make<Thing>` | Factories or wiring in `features/`, `infra/` or `appio/` | Mandatory once approved |
| CODE-003 | Interfaces and function types are declared next to their consumer | Declaring an interface in the producer's package for consumers to implement against | Mandatory once approved |
| CODE-004 | Files and folders are `snake_case`; features are named as capabilities (nouns: `Windowing`, `NativeOS`), run modes as actions (`MakeRunProxyMode`), domain types as nouns (`AppConfig`, `Message`) | CamelCase or kebab-case file names; verb-named features | Mandatory once approved |
| CODE-005 | `infra/` files adapt one external system (webview, socket, HTTP, fsnotify, zenity, wazero) and hold no orchestration | Business decisions or cross-adapter orchestration in `infra/`; a `models/` folder | Mandatory once approved; see conflict on compilers in [the index](index.md#unresolved-conflicts) |
| CODE-006 | Package-level variables are immutable after init (e.g. compiled `regexp`) | Package-level mutable state used as a dependency (see PHIL-001) | Mandatory once approved |

### CODE-001 — Features are structs of capability functions

- **Intent:** every capability is a first-class, independently mockable value.
- **Rationale:** `.codestyle` "Features as Structs of Capabilities".
- **Scope:** `features/*.go`.
- **Required:** `type X struct { Op func(...) ... }`; only shape types and plain option structs.
- **Prohibited:** methods with receivers that perform work; `XImpl` types.
- **Example:** `features.NativeCanvas{DrawRect, DrawText, Clear, Flush}` with plain `CanvasRect`/`CanvasText`
  option structs.
- **Validation:** `grep -n '^func ' features/*.go` returns nothing (observed 2026-11-19: nothing).
- **Enforcement level:** mandatory once approved. **Owner:** Olivier.
- **Exception process:** request an `EXC-NNN` in [STD-2026-0005](std-2026-0005-exceptions.md).

### CODE-002 — Factories live in the orchestrator

- **Intent:** one place shows how everything is wired.
- **Rationale:** `.codestyle` golden rule 7 ("All `Impl`s live in the orchestrator").
- **Scope:** `orchestrator/**`.
- **Required:** `orchestrator/features/make_<feature>.go` builds feature structs; `orchestrator/usecases/make_run_<mode>.go`
  builds run modes from feature structs.
- **Prohibited:** constructing a feature struct anywhere else in production code.
- **Example:**

  ```text
   orchestrator/app.go
     ├─ orchfeatures.MakeWindowing()      ─┐
     ├─ orchfeatures.MakeStaticServer()   ─┼─► orchusecases.MakeRunServerMode(win, srv, ...)
     └─ orchfeatures.MakeBackendBridge()  ─┘
  ```

- **Validation:** `grep -rn 'features\.[A-Z][A-Za-z]*{' --include='*.go' . | grep -v '^orchestrator/'`
  returns only test files.
- **Enforcement level:** mandatory once approved. **Owner:** Olivier. **Exception process:** as CODE-001.

### CODE-003 — Consumer-owned interfaces

- **Intent:** a module says "I need something shaped like this"; the orchestrator supplies it.
- **Rationale:** `.codestyle` "Protocols: Who Defines What".
- **Required:** a run mode declares its needs through the feature-struct parameters it accepts; a new
  narrow interface is declared in the consuming package.
- **Prohibited:** an `infra` package exporting an interface that callers must implement.
- **Example:** `features.WindowCommandExecutor` is declared in `features/controlled.go` (consumer side) and
  filled in by `MakeRunControlledMode`.
- **Validation:** code review.
- **Enforcement level:** mandatory once approved. **Owner:** Olivier. **Exception process:** as CODE-001.

### CODE-004 — Naming

- **Intent:** names say what kind of thing something is.
- **Rationale:** `.codestyle` Do's; `vhco validate` checks snake_case names.
- **Required / Prohibited:** see table.
- **Example:** `make_native_dialogs.go` → `MakeNativeDialogs() features.NativeDialogs`.
- **Validation:** `vhco validate .` (snake_case part); review for the noun/verb split.
- **Enforcement level:** mandatory once approved. **Owner:** Olivier. **Exception process:** as CODE-001.

### CODE-005 — Infra is a thin adapter

- **Intent:** replacing an external system stays local (ARCH-006 in
  [STD-2026-0003](std-2026-0003-architecture-rules.md)).
- **Rationale:** `.codestyle` "Don't put domain logic in `infra/`. Infra adapts external systems".
- **Required:** one external system per adapter file; DTOs specific to that system stay with it.
- **Prohibited:** orchestration across adapters inside `infra/`.
- **Known deviation:** the authoring-format compilers (`infra/capyx*.go`, `infra/htmlx_*.go`,
  `infra/capytest*.go`, `infra/renderer.go`, about 4,000 lines) are pure text transforms that live in
  `infra/`. Whether they count as "adapters" is an open question in
  [the index](index.md#unresolved-conflicts); no exception is requested until Olivier decides.
- **Validation:** code review.
- **Enforcement level:** mandatory once approved. **Owner:** Olivier. **Exception process:** as CODE-001.

### CODE-006 — No mutable package state

- **Intent:** keep PHIL-001 (closed-world functions) true at package level.
- **Required:** package-level `var` only for values that never change after init.
- **Prohibited:** package-level maps, handles or config read as hidden dependencies.
- **Example:** `var appHeaderRE = regexp.MustCompile(...)` in `infra/capyx.go` — allowed (immutable).
- **Validation:** `grep -rn '^var ' --include='*.go' . | grep -v _test` and review each hit (observed
  2026-11-19: only compiled regular expressions).
- **Enforcement level:** mandatory once approved. **Owner:** Olivier. **Exception process:** as CODE-001.

## Examples

```text
  ✔ DO                                              ✘ DON'T
  ------------------------------------------------  ------------------------------------------------
  features/native_os.go: struct of func fields      features/native_os.go: type NativeOSImpl struct
  orchestrator/features/make_native_os.go           infra/native/os.go building features.NativeOS
  infra/native/os.go: exec.Command wrapper          infra/native/os.go deciding which features run
  var re = regexp.MustCompile(...)                  var currentWindow *infra.WebviewHandle
```

## Validation Method

```sh
grep -n '^func ' features/*.go                                   # CODE-001: expect no output
grep -rn 'features\.[A-Z][A-Za-z]*{' --include='*.go' . \
  | grep -v '^orchestrator/' | grep -v _test.go                  # CODE-002: expect no output
vhco validate .                                                  # CODE-004 snake_case part
grep -rn '^var ' --include='*.go' . | grep -v _test.go           # CODE-006: review each hit
```

AGENTS.md additionally requires `vhco:` annotations on every type, port, use case and adapter. The code has
none (observed 2026-11-19: 0 Go files contain `vhco:`), so that requirement is **not** adopted here; it is
listed as an open conflict in [the index](index.md#unresolved-conflicts).

## Exceptions

None approved. Request one in [STD-2026-0005](std-2026-0005-exceptions.md).

## Owner and Review Triggers

Owner: Olivier. Review when any trigger in `review_triggers` fires, and at least by 2027-05-19.

## Project Goals and Roadmap Alignment

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| GOAL-001 (candidate, pending approval) — any-language desktop app from one binary | pending — ROADMAP-2026-0001 draft | CODE-001, CODE-002, CODE-005 | constrains — keeps the window/backend adapters swappable inside one binary | GOALS-2026-0001 rev 1 (draft) | Map once approved (due 2026-12-19) |
| GOAL-004 (candidate, pending approval) — native capabilities opt-in and safe by default | pending — ROADMAP-2026-0001 draft | CODE-001, CODE-002 | enables — each native capability is a separate struct wired in one factory, so exposure can be gated per capability | GOALS-2026-0001 rev 1 (draft) | Map once approved (due 2026-12-19) |

## Use-Case Alignment

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| not-applicable | — | — | Engineering standards constrain how code is written; they change no user journey. | — |

## Related Documents

- [DOCUMENTATION.md — REF-2026-0001](../DOCUMENTATION.md) — the governing standard; §4.26 defines the required rule fields used here.
- [Standards index](index.md) — status of this draft and the open conflicts on annotations and compilers in `infra/`.
- [STD-2026-0001 Engineering Philosophy](std-2026-0001-engineering-philosophy.md) — PHIL-001, the principle CODE-001/006 implement.
- [STD-2026-0003 Architecture Rules](std-2026-0003-architecture-rules.md) — the layer rules these code conventions sit inside.
- [STD-2026-0004 Quality Expectations](std-2026-0004-quality-expectations.md) — the test expectations for factories and features.
- [STD-2026-0005 Exceptions](std-2026-0005-exceptions.md) — where a deviation from a CODE rule is requested.
- [Project goals index](../goals/index.md) and [roadmaps index](../roadmaps/index.md) — where the pending strategic alignment will be resolved.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-11-19 | Olivier (drafted by Claude agent) | Initial draft extracted from `.codestyle` (HEAD) and the current code |
