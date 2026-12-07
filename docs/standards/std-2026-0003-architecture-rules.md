---
document_id: STD-2026-0003
title: Architecture Rules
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
  - window-cli
  - config-loader
  - webview-adapter
  - static-http-server
  - backend-socket-bridge
  - native-features
  - wasm-runtime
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

scope: Package layering, the import-direction table, the top-level folder layout and the rule that only the orchestrator composes concrete adapters, as the webview_gui Go code actually implements them today.
reason: The layer rules were spread across the deleted .codestyle, AGENTS.md and the architecture page, and the three disagree with each other and with the code; this standard records one candidate rule set, derived from the real imports, for Olivier to approve.

related_documents:
  - REF-2026-0001
  - ARCH-2026-0001
  - STD-2026-0001
  - STD-2026-0002
  - STD-2026-0004
  - STD-2026-0005
  - GOALS-2026-0001
  - ROADMAP-2026-0001
supersedes: null
superseded_by: null

rule_ids: [ARCH-001, ARCH-002, ARCH-003, ARCH-004, ARCH-005, ARCH-006]
enforcement_level: mandatory once approved; advisory while draft
validation_method: Manual import review with go list plus vhco validate . for the folder rule; see Validation Method.
review_triggers:
  - a new top-level folder or Go package is added
  - an import between internal packages changes direction
  - vhco validate rules change in a new vhco release
  - the webview library behind webview-adapter is replaced

strategic_alignment:
  status: pending
  reason: Project goals GOALS-2026-0001 and roadmap ROADMAP-2026-0001 are draft and not yet approved; mappings are recorded once they are.
  owner: Olivier
  resolution_due: 2026-12-19
use_case_alignment:
  status: not-applicable
  reason: Engineering standards constrain how code is written; they change no user journey.

tags:
  - architecture
  - vhco
  - layering
  - imports

confidentiality: internal
review_cycle: on-change
next_review_date: 2027-05-19
---

# Architecture Rules

> **Status:** Draft — not yet approved; these rules do not govern proposals until Olivier approves them and [the standards index](index.md) marks them active.
> **Created:** 2026-11-19
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** window-cli, config-loader, webview-adapter, static-http-server, backend-socket-bridge, native-features, wasm-runtime, controlled-mode, capyx-compiler, htmlx-compiler

## Intent

Keep every Go package of `webview_gui` in a fixed layer with a fixed set of allowed imports, so that a
reader can tell what a package may touch from its folder alone, and so that the native window library,
the HTTP server or the WASM runtime can be replaced by editing only `infra/` and a few `make_*` files.

## Rationale

The project already follows a VHCO-style layering (see the
[architecture page, ARCH-2026-0001](../architecture/system-overview/arch-2026-0001-package-architecture.md) — relevant because it holds the current import table
this standard formalises). Three sources state the rules and they disagree:

```text
  source                          top-level layout it demands          infra may import domain?
  ------------------------------  -----------------------------------  ------------------------
  .codestyle (deleted, HEAD)      6 folders: domain features usecases   NO  ("infra must not know
                                  io infra orchestrator                      domain")
  AGENTS.md (current)             5 folders: domain features io infra   yes (adapters import
                                  orchestrator                               domain)
  ARCH-2026-0001 architecture     main appio domain features infra      yes
  page                            orchestrator assets
  the code (observed 2026-11-19)  main appio assets domain features     yes (mac_app.go,
                                  infra orchestrator (+ demos docs       socket_server.go)
                                  site)
```

A rule nobody can satisfy gets ignored. This standard therefore codifies the import graph the code
actually has (ARCH-001..004, ARCH-006) and records the folder-layout disagreement as a rule with a
requested exception (ARCH-005, EXC-2026 register [STD-2026-0005](std-2026-0005-exceptions.md)) instead of
silently picking a side.

## Scope

Applies to every Go package in the module `webview_gui` (`main.go` and all folders below the repository
root that contain `.go` files). Does not cover the embedded JavaScript in `assets/`, the generated
`.capyx`/`.htmlx` output, the `site/` marketing pages or the demo apps under `demos/`.

## Rules

| Rule ID | Required Behaviour | Prohibited Behaviour | Enforcement |
|---|---|---|---|
| ARCH-001 | Internal imports follow the direction table below exactly | Any import edge not listed as allowed | Mandatory once approved |
| ARCH-002 | `domain/` imports the standard library only | `domain/` importing any internal package or third-party module | Mandatory once approved |
| ARCH-003 | `features/` declares capability shapes (structs of function fields) and imports only `domain` and `net/http` types | `features/` importing `infra`, `orchestrator`, `appio` or third-party adapters | Mandatory once approved |
| ARCH-004 | Only `orchestrator/` (and `main.go`) combine `features` with `infra`; concrete handles such as `*infra.WebviewHandle` are type-asserted only there | Concrete adapter types or `infra` calls appearing in `features/`; `infra/` importing `features/`, `orchestrator/` or `appio/` | Mandatory once approved |
| ARCH-005 | Top-level code folders are exactly `appio/ assets/ domain/ features/ infra/ orchestrator/` plus `main.go`; non-code folders `demos/ docs/ site/` are allowed | Adding any other top-level code folder (`utils/`, `shared/`, `common/`, `models/` …) without amending this rule | Mandatory once approved; conflicts with `vhco validate` — see EXC-001 |
| ARCH-006 | Replacing an external system (webview library, HTTP server, WASM runtime, dialog library) touches only `infra/` and the matching `orchestrator/features/make_*.go` | A library swap that forces edits in `domain/`, `features/` or `orchestrator/usecases/` | Advisory (design review) |

### The import-direction table (ARCH-001)

Observed with the import scan recorded under Validation Method on 2026-11-19 (production files only,
`_test.go` excluded):

| Package | May import (internal) | Observed today | Must not import |
|---|---|---|---|
| `main` | `appio`, `orchestrator` | `appio`, `orchestrator` | everything else |
| `appio` | `domain`, `infra`, `assets` | `domain`, `infra`, `assets` | `features`, `orchestrator` |
| `orchestrator` | everything below it | `domain`, `orchestrator/features`, `orchestrator/usecases` | `appio`, `main` |
| `orchestrator/features` | `domain`, `features`, `infra`, `infra/native` | same | `appio`, `orchestrator/usecases` |
| `orchestrator/usecases` | `domain`, `features`, `infra`, `infra/wasm`, `assets`, `orchestrator/features` | same | `appio` |
| `features` | `domain` (+ `net/http` types) | `domain`, `net/http` | `infra`, `orchestrator`, `appio` |
| `infra` | `domain` (+ stdlib, third-party) | `domain` (in `mac_app.go`, `socket_server.go`) | `features`, `orchestrator`, `appio` |
| `infra/native`, `infra/wasm` | none (stdlib, third-party) | none | every internal package |
| `domain` | none (stdlib only) | none | every internal package |
| `assets` | none (`embed` only) | none | every internal package |

```text
                         main.go
                        /       \
                   appio/        orchestrator/ ─────────────┐
                  /  |   \        |        \                 │
                 /   |    \   orchestrator/  orchestrator/   │
                /    |     \   usecases/ ──► features/       │
               v     v      v     |    \       |    \        │
           assets/  infra/ ◄──────┼─────\──────┘     \       │
                      |  \        |      \            v      │
                      |   infra/native    \       features/  │
                      |   infra/wasm       \          |      │
                      v                     v         v      │
                   domain/ ◄───────────────────────────────── ┘
                 (stdlib only)

   arrows = "may import"; nothing points upward; only orchestrator/* sees
   both features/ (shapes) and infra/ (concrete adapters)
```

### ARCH-001 — Imports follow the direction table

- **Intent:** one direction of dependency, readable from the table above.
- **Rationale:** cycles and upward imports are what make layered code un-swappable.
- **Scope:** all production `.go` files; test files may additionally import `assets` and test helpers.
- **Required:** each new internal import must appear in the "May import" column.
- **Prohibited:** any edge in the "Must not import" column.
- **Example:** `orchestrator/features/make_windowing.go` imports `infra` and returns a `features.Windowing` —
  allowed. `features/windowing.go` importing `infra` — prohibited.
- **Validation:** the import scan under Validation Method; Go itself rejects cycles at build time.
- **Enforcement level:** mandatory once approved.
- **Owner:** Olivier.
- **Exception process:** add an `EXC-NNN` row to [STD-2026-0005](std-2026-0005-exceptions.md) with approver,
  reason, scope and expiry before merging the edge.

### ARCH-002 — `domain/` is pure

- **Intent:** `domain/` (`config.go`, `message.go`) is the shared vocabulary every layer can import safely.
- **Rationale:** any import in `domain/` is inherited by every package.
- **Scope:** `domain/*.go`.
- **Required:** standard-library imports only; plain types and constants, no I/O.
- **Prohibited:** internal or third-party imports; functions with side effects.
- **Example:** `domain.AppConfig`, `domain.RunMode`, `domain.Message` — data only.
- **Validation:** import scan shows no internal import for `domain` (observed: none).
- **Enforcement level:** mandatory once approved. **Owner:** Olivier.
- **Exception process:** as ARCH-001.

### ARCH-003 — `features/` declares shapes only

- **Intent:** a feature is a struct of function fields (see CODE-001 in
  [STD-2026-0002](std-2026-0002-codebase-rules.md)); it says what is possible, not how.
- **Rationale:** keeps every capability mockable by replacing one closure.
- **Scope:** `features/*.go`.
- **Required:** import `domain` and, where a field type needs it, `net/http`.
- **Prohibited:** importing `infra`, `orchestrator`, `appio` or any concrete adapter library.
- **Example:**

  ```go
  // features/windowing.go — shape only
  type Windowing struct {
      New      func(title string, size *domain.WindowSize, debug bool) (WindowHandle, error)
      Navigate func(h WindowHandle, url string)
      // ...
  }
  type WindowHandle = any // concrete type known only to orchestrator
  ```

- **Validation:** import scan (observed: `domain`, `net/http` only).
- **Enforcement level:** mandatory once approved. **Owner:** Olivier. **Exception process:** as ARCH-001.

### ARCH-004 — Only the orchestrator composes

- **Intent:** the only code that knows both a capability shape and its concrete implementation is
  `orchestrator/` (plus the 10-line `main.go`).
- **Rationale:** this is what makes ARCH-006 (replaceable infra) possible.
- **Scope:** `orchestrator/**`, `infra/**`, `features/**`.
- **Required:** `make_*.go` factories in `orchestrator/features/` close over `infra` functions to build
  feature structs; run modes in `orchestrator/usecases/` receive feature structs as parameters.
- **Prohibited:** `infra/` importing `features/`, `orchestrator/` or `appio/`; type-asserting
  `features.WindowHandle` outside `orchestrator/`.
- **Example:**

  ```text
   orchestrator/features/make_windowing.go
        MakeWindowing() features.Windowing
              │ closes over
              v
        infra.NewWebviewHandle / infra.EvalWebview / ...   (concrete, webview_go)
  ```

- **Validation:** import scan; `grep -rn 'WebviewHandle)' --include='*.go'` must only hit `orchestrator/` and `infra/`.
- **Enforcement level:** mandatory once approved. **Owner:** Olivier. **Exception process:** as ARCH-001.

### ARCH-005 — Fixed top-level layout

- **Intent:** the folder list is the table of contents of the project.
- **Rationale:** `.codestyle` and AGENTS.md both forbid ad-hoc top-level folders; they disagree on *which*
  folders are canonical, and neither matches the code (see Rationale).
- **Scope:** the repository root.
- **Required:** code lives only in `appio/ assets/ domain/ features/ infra/ orchestrator/` and `main.go`;
  `demos/ docs/ site/` hold non-Go-library content (demo apps, documentation, the Pages site).
- **Prohibited:** new top-level folders without amending this rule.
- **Example:**

  ```text
  webview_gui/
  ├── main.go          entry point
  ├── appio/           CLI + config loading   (VHCO "io" role, named appio)
  ├── assets/          embedded JS / YAML / .capy libraries
  ├── domain/          pure data types
  ├── features/        capability shapes
  ├── infra/           OS / library adapters
  ├── orchestrator/    wiring: features/ factories, usecases/ run modes
  ├── demos/  docs/  site/      non-library content
  └── (no utils/, shared/, common/, models/)
  ```

- **Validation:** `vhco validate .` — **observed 2026-11-19: FAIL**, 4 violations (extra `appio`, `assets`,
  `site`; missing `io`). This is the conflict recorded as EXC-001 in
  [STD-2026-0005](std-2026-0005-exceptions.md) and in [the index](index.md#unresolved-conflicts).
- **Enforcement level:** mandatory once approved, with EXC-001 covering the `vhco validate` mismatch.
- **Owner:** Olivier. **Exception process:** as ARCH-001.

### ARCH-006 — Infra is replaceable

- **Intent:** swapping `webview_go`, `wazero`, `zenity` or `net/http` should be an `infra/` + `make_*` change.
- **Rationale:** the earlier review of the project identified the window layer (`webview_go`) as the most
  likely component to be replaced (threading, clipboard, menus); the layering must keep that cheap.
- **Scope:** `infra/**`, `orchestrator/features/make_*.go`.
- **Required:** third-party adapter libraries are imported only in `infra/` (and its subpackages).
- **Prohibited:** third-party adapter imports in `domain/`, `features/` or `orchestrator/usecases/`.
- **Example:** `webview_go` is imported only by `infra/webview_adapter.go`; replacing it touches that file
  and `orchestrator/features/make_windowing.go`.
- **Validation:** `grep -rln 'webview/webview_go\|tetratelabs/wazero\|ncruces/zenity' --include='*.go' .`
  must list only `infra/` files.
- **Enforcement level:** advisory (design review). **Owner:** Olivier. **Exception process:** as ARCH-001.

## Examples

```text
  ALLOWED                                         PROHIBITED
  -------------------------------------------     -------------------------------------------
  orchestrator/usecases/make_run_wasm_mode.go     features/native_fs.go
     import "webview_gui/infra/wasm"   ✔             import "webview_gui/infra/native"  ✘
  appio/cli.go                                    infra/socket_server.go
     import "webview_gui/infra"        ✔             import "webview_gui/features"      ✘
  infra/mac_app.go                                domain/config.go
     import "webview_gui/domain"       ✔             import "gopkg.in/yaml.v3"          ✘
```

## Validation Method

```sh
# 1. internal import edges per package (production files only)
for d in domain features infra infra/native infra/wasm appio assets \
         orchestrator orchestrator/features orchestrator/usecases; do
  printf '%s: ' "$d"
  for f in $d/*.go; do case $f in *_test.go) ;; *) cat "$f";; esac; done \
    | grep -o '"webview_gui/[a-z/]*"' | sort -u | tr '\n' ' '; echo
done
# compare the output against the ARCH-001 table

# 2. folder layout
vhco validate .        # observed 2026-11-19: FAIL (4 violations) — see EXC-001

# 3. adapter libraries only in infra/ (ARCH-006)
grep -rln 'webview/webview_go\|tetratelabs/wazero\|ncruces/zenity' --include='*.go' .
```

Observed import scan on 2026-11-19 matches the "Observed today" column of the ARCH-001 table: no
prohibited edge was found.

## Exceptions

No exception is approved. Requested: EXC-001 (top-level layout vs `vhco validate`) and EXC-002 (run-mode
use cases live in `orchestrator/usecases/`) in [STD-2026-0005](std-2026-0005-exceptions.md).

## Owner and Review Triggers

Owner: Olivier. Review when any trigger in `review_triggers` fires, and at least by 2027-05-19.

## Project Goals and Roadmap Alignment

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| GOAL-001 (candidate, pending approval) — any-language desktop app from one binary | pending — ROADMAP-2026-0001 draft | ARCH-001..006 | constrains — keeps the single binary's adapters swappable without touching backend contracts | GOALS-2026-0001 rev 1 (draft) | Map once goals/roadmap are approved (due 2026-12-19) |
| GOAL-004 (candidate, pending approval) — native capabilities opt-in and safe by default | pending — ROADMAP-2026-0001 draft | ARCH-004, ARCH-006 | constrains — native capabilities are wired only in `orchestrator/` so their exposure is decided in one place | GOALS-2026-0001 rev 1 (draft) | Map once goals/roadmap are approved (due 2026-12-19) |

## Use-Case Alignment

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| not-applicable | — | — | Engineering standards constrain how code is written; they change no user journey. | — |

## Related Documents

- [DOCUMENTATION.md — REF-2026-0001](../DOCUMENTATION.md) — the governing standard; §4.26 defines what a project standard must contain.
- [Standards index](index.md) — lists this draft, its rule IDs and the unresolved layout conflict.
- [Architecture — ARCH-2026-0001](../architecture/system-overview/arch-2026-0001-package-architecture.md) — describes the current package layout that these rules formalise.
- [STD-2026-0001 Engineering Philosophy](std-2026-0001-engineering-philosophy.md) — the closed-world principle (PHIL-001) these layer rules implement.
- [STD-2026-0002 Codebase Rules](std-2026-0002-codebase-rules.md) — code-level rules (CODE-001 feature structs) that ARCH-003 depends on.
- [STD-2026-0004 Quality Expectations](std-2026-0004-quality-expectations.md) — GATE-004 runs `vhco validate .`, the check ARCH-005 relies on.
- [STD-2026-0005 Exceptions](std-2026-0005-exceptions.md) — requested exceptions EXC-001 and EXC-002 to ARCH-005.
- [Project goals index](../goals/index.md) and [roadmaps index](../roadmaps/index.md) — where the pending strategic alignment will be resolved.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-11-19 | Olivier (drafted by Claude agent) | Initial draft extracted from `.codestyle` (HEAD), AGENTS.md, the architecture page and an import scan of the code |
