---
document_id: PROP-2026-0004
title: Run Capy on its Rust engine through the Go binding
document_type: proposal
status: implemented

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
  - capy_codegen

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - development
  - production
audience:
  - webview_gui maintainers
  - authors of .window, .htmlx and .cs apps

scope: "Replace the frozen Go Capy engine with Capy's Rust engine, run as WebAssembly through the tagged Go binding github.com/olivierdevelops/capy/rust/gobind, in infra/capy_codegen.go and the demo tests."
reason: "Capy removed its Go implementation (capy commit 1c97a6b). webview_gui was pinned to the last Go commit, which will get no more fixes; the owner asked to move to the Rust engine's Go wrapper."

related_documents:
  - PROP-2026-0003
  - STD-2026-0005
  - MAN-2026-0004
  - MAN-2026-0006
  - GOALS-2026-0001
supersedes: null
superseded_by: null

approval:
  approved_by: Olivier
  approved_date: 2026-12-07
  approved_revision: 1
  evidence: "Conversation, 2026-12-07: \"move to capy's Go wrapper around the Rust engine\""

strategic_alignment:
  status: pending          # GOALS-2026-0001 and ROADMAP-2026-0001 are drafts
  mappings:
    - goal_document: GOALS-2026-0001
      goal_revision: 1
      goal_id: GOAL-002
      roadmap_document: ROADMAP-2026-0001
      roadmap_revision: 1
      roadmap_item_id: RM-005
      relationship: maintains
      contribution: "The authoring formats keep compiling on a Capy engine that is still maintained."
      local_ids: [G-01, R1, R2]
use_case_alignment:
  status: pending
  mappings:
    - document_id: USECASE-2026-0003
      document_revision: 1
      scenario_ids: [SC-01]
      relationship: maintains
      local_ids: [R1]
      contribution: ".window, .htmlx and .cs sources compile to the same files as before."

tags:
  - dependency
  - capy

confidentiality: internal
review_cycle: on-change
next_review_date: 2027-01-07
---

# Run Capy on its Rust engine through the Go binding

> **Status:** Implemented
> **Created:** 2026-12-07
> **Last Updated:** 2026-12-07
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** `infra/capy_codegen.go`, `demos/{capy,cs,htmlx}` tests, `go.mod`

## Decision Requested

Approve replacing the Go Capy engine (`github.com/olivierdevelops/capy`, pinned at its last Go commit
`ca4ce02`) with the Rust engine's Go binding `github.com/olivierdevelops/capy/rust/gobind` v0.12.1,
including one new on-disk cache directory (IO-01). Approved by the owner's request (see front matter).

## Project Goals and Roadmap Alignment

| Project Goal / Revision | Roadmap Item / Revision | Local Goal / Requirement IDs | Relationship and Specific Contribution | Planned Evidence |
|---|---|---|---|---|
| GOALS-2026-0001 / GOAL-002 @ rev 1 | ROADMAP-2026-0001 / RM-005 @ rev 1 | G-01 / R1, R2 | maintains: authoring formats compile on a maintained engine | T-01..T-04 |

## Original User Request

| ID | What Was Asked or Said | Source and Date | Interpretation Notes |
|---|---|---|---|
| UQ-01 | "move to capy's Go wrapper around the Rust engine" | Conversation with Olivier, 2026-12-07 | Follows the recommendation given after the `ca4ce02` pin; approval recorded from this statement |

## Problem and Evidence

### Current User Journey

```text
 go.mod ──▶ github.com/olivierdevelops/capy @ ca4ce02  (pseudo-version, 2026-09-14)
                │
                └─ upstream deleted this code in 1c97a6b ──▶ no fixes, no new engine features
```

Capy's commit `1c97a6b` ("chore!: remove the Go implementation") makes the repo pure Rust and names
`rust/gobind` as the Go entry point. Its tag `rust/gobind/v0.12.1` is published.

## Goals and Non-Goals

| ID | Goal and Observable Outcome | Problems Solved | How It Solves Them | Success Signal |
|---|---|---|---|---|
| G-01 | `.window`, `.htmlx` and `.cs` compile on the maintained Rust engine with identical output | Frozen engine | Swap the engine behind `GenerateCapyApp` | T-01 byte-identical output |

Non-goals: changing any `.capy` library; exposing new engine features; rebuilding the binding's embedded
`.wasm` from Capy's current `main` (that is a Capy release task).

## Proposed User Journey

```text
 window app.window
   └─ infra.GenerateCapyApp
        └─ rustbind.Runtime (one per process, compiled once; disk cache IO-01)
             └─ capy_core.wasm  (Rust engine, fresh sandboxed instance per call)
                  └─ window.yaml + static/*   — same bytes as before
```

## Requirements

| ID | Requirement | Type | Source and Relevance | Acceptance Criteria | Goal IDs |
|---|---|---|---|---|---|
| R1 | Generated files are identical to the Go engine's for every demo source | compatibility | UQ-01 | T-01: 0 differences over all `demos/capy/*.window`, `demos/cs/*.cs`, `demos/htmlx/*.htmlx` | G-01 |
| R2 | The old module is removed from `go.mod`; no CGo is added | build | UQ-01, GATE-001 | `go.mod` lists only `capy/rust/gobind`; Windows cross-build passes | G-01 |
| R3 | CLI start-up stays fast after the first run | performance | UQ-01 | T-03: warm generate under 0.1 s | G-01 |
| R4 | Generation keeps no host access | security | MAN-2026-0006 §7 | Binding has no host imports (by construction) | G-01 |
| R5 | Docs describe the new engine | docs | QUAL-003 | MAN-2026-0004, MAN-2026-0006 updated | G-01 |

## Use Cases

USECASE-2026-0003 SC-01 (compile and run an authoring-format app): behaviour unchanged.

## Project Standards Baseline

| Standards Index | Revision | Validated At |
|---|---|---|
| docs/standards/index.md | 1 (draft) | 2026-12-07 |

## Project Validation

| Rule | Applicability | Proposal Evidence | Initial Result | Exception or Follow-Up |
|---|---|---|---|---|
| ARCH-006 / CODE-005 | Applies | Only `infra/capy_codegen.go` imports the binding (the demo tests import it too, as before) | PASS | |
| GATE-001/002/006 | Applies | T-02, T-04 | PASS | |
| QUAL-003 | Applies | R5 | PASS | |

## Implementation Design

### Added, Changed and Removed Contracts

| Contract ID | CRUD | Kind | Exact Name | Change | Requirements |
|---|---|---|---|---|---|
| API-01 | UPDATE | Go func (infra) | `GenerateCapyApp(librarySrc, scriptSrc string) (map[string]string, error)` | Signature unchanged; runs on the Rust engine | R1 |
| API-02 | CREATE | Go func (infra) | `NewCapyLibrary(librarySrc string) (*rustbind.Library, error)` | Shared-runtime library constructor | R1, R3 |
| API-03 | CREATE | Go func (infra) | `CapyOutputFile(librarySrc string) string` | Reads `output_file "<path>"` (the binding has no `OutputFile()`) | R1 |

| IO ID | Kind | Path / Name | Read/Write | Lifetime | Notes |
|---|---|---|---|---|---|
| IO-01 | on-disk cache | `os.UserCacheDir()/webview_gui/capy-wasm/` | write on first use, read later | until deleted; rebuilt if missing | ~8 MB; wazero compilation cache; an unusable dir falls back to no cache |

### Architecture, Data, State and Interaction Visuals

```text
 before                                   after
 infra ──▶ capy (Go engine)               infra ──▶ rust/gobind ──▶ wazero ──▶ capy_core.wasm
           NewLibrary / RunMulti /                  rt.NewLibrary(ctx) / lib.RunMulti(ctx)
           OutputFile                                CapyOutputFile(librarySrc)   (regex)
```

## Expected Code and Documentation Changes

| ID | Path | CRUD | Change IDs | Requirement IDs |
|---|---|---|---|---|
| F-01 | infra/capy_codegen.go | UPDATE | API-01..03, IO-01 | R1–R4 |
| F-02 | infra/capy_codegen_test.go | CREATE | T-02 | R1 |
| F-03 | demos/capy, demos/cs, demos/htmlx `generate_test.go` | UPDATE | — | R1 |
| F-04 | go.mod, go.sum | UPDATE | — | R2 |
| F-05 | MAN-2026-0004, MAN-2026-0006, GOALS-2026-0001, STD-2026-0005, docs/standards/index.md | UPDATE | — | R5 |

## Alternatives Considered

| Alternative | Why Rejected |
|---|---|
| Stay on `ca4ce02` | Frozen; the owner chose to move |
| Vendor the Go engine into this repo | Maintaining a second engine here |
| Call the `capy` CLI as a subprocess | Needs an extra binary on every machine; slower |

## Risks and Rollback

| Risk | Trigger / Detection | Impact | Mitigation | Rollback Action | Owner |
|---|---|---|---|---|---|
| Engine output differs | T-01 | Apps change | Byte comparison over every demo | Revert this change (back to the `ca4ce02` pin) | Olivier |
| wazero 1.7 → 1.9 affects `mode: wasm` | full test suite | WASM backends break | `infra/wasm` tests | Revert | Olivier |
| ~0.5 s first-run compile | first `.window` run per machine | One slow start | IO-01 cache | — | Olivier |

## Security Impact

Unchanged or stronger: the engine runs in a WebAssembly sandbox with no host imports (R4).

## Operational Impact

New cache directory IO-01 (~8 MB). Safe to delete.

## Compatibility Impact

None for app authors: identical output (T-01). Go code that imported `github.com/olivierdevelops/capy`
inside this repo now uses `infra.NewCapyLibrary` or the binding directly.

## Migration Requirements

None.

## Test and Validation Design

| ID | Type | Scope | Command | Expected Result |
|---|---|---|---|---|
| T-01 | equivalence | all demo sources | throwaway program dumping `GenerateCapyApp` output, run before and after the swap, then `diff -r` | 0 differences |
| T-02 | unit | `CapyOutputFile`, `GenerateCapyApp` | `go test ./infra -run 'TestCapyOutputFile\|TestGenerateCapyApp_RustEngine'` | PASS |
| T-03 | performance | warm generate | `go test -v -run TestGenerateCapyApp_RustEngine ./infra` (second run) | < 0.1 s |
| T-04 | regression | everything | `WVG_GUI_TESTS=1 go test -race -count=1 ./...`; Windows cross-build | PASS |

## Documentation, Demo and Release Impact

| Artifact | Path | CRUD | Content |
|---|---|---|---|
| Manual | docs/manuals/man-2026-0006-capy-integration.md | UPDATE | Go API, shipped integration, IO-01, sandbox, versioning |
| Manual | docs/manuals/man-2026-0004-using-capy.md | UPDATE | install and embedding snippets |
| README | README.md | NOT APPLICABLE | Does not describe the Capy Go API |

## Requirements Alignment

| Requirement | User Request | Goal | Changes | Files | Tests |
|---|---|---|---|---|---|
| R1 | UQ-01 | G-01 | API-01..03 | F-01, F-03 | T-01, T-02 |
| R2 | UQ-01 | G-01 | — | F-04 | T-04 |
| R3 | UQ-01 | G-01 | IO-01 | F-01 | T-03 |
| R4 | UQ-01 | G-01 | — | F-01 | by construction |
| R5 | UQ-01 | G-01 | — | F-05 | doc check |

## Plan Strategy and Estimated Work

One change: swap the engine behind `GenerateCapyApp`, port the three demo tests, update the docs.

## Open Questions

None.

## Implementation Record

Implemented on branch `capy-rustbind` (from `window-lifecycle-events`), 2026-12-07.

| Test | Environment | Result |
|---|---|---|
| T-01 | macOS 27.2 arm64, Go 1.24.1 | PASS: 131 generated files over 46 sources, 0 differences, 0 errors |
| T-02 | same | PASS |
| T-03 | same | PASS: 0.02–0.03 s warm |
| T-04 | same | PASS: all 10 packages; Windows amd64 cross-build builds. One run showed `TestDemo_Hello_ServesHTML` returning 403. It passed 4/4 when rerun, and it has a known port race (`freePort` then bind) unrelated to Capy |

```text
 test time per package without -race     go engine    rust engine
 demos/cs                                0.29 s       1.40 s    (+ one ~0.5 s engine compile per package)
 demos/capy                              0.30 s       0.97 s
 demos/htmlx                             0.34 s       0.38 s
```

Deviations: the spike (T-01) ran before this document was written; the design did not change after it.
The demo tests for `capy` and `cs` build their own runtime with `rustbind.NewRuntime` so they keep not
importing `infra` (and its CGo webview dependency).

## Approval

| Revision | Approver | Date | Decision |
|---|---|---|---|
| 1 | Olivier | 2026-12-07 | Requested directly ("move to capy's Go wrapper around the Rust engine") |

## Related Documents

- [PROP-2026-0003](prop-2026-0003-fix-the-2026-12-07-audit.md): its record notes the `ca4ce02` pin this replaces.
- [STD-2026-0005](../standards/std-2026-0005-exceptions.md): EXC-003 outcome, the local replace that came before.
- [MAN-2026-0006](../manuals/man-2026-0006-capy-integration.md), [MAN-2026-0004](../manuals/man-2026-0004-using-capy.md): the updated Capy manuals.
- [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md): GOAL-002 depends on Capy.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-12-07 | Claude (agent, for Olivier) | Proposal, approval from the owner's request, and implementation record |
