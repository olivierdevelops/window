# Project Standards — Index

> **Owner:** Olivier
> **Last Updated:** 2026-11-19
> **Governing standard:** [DOCUMENTATION.md — REF-2026-0001, revision 9](../DOCUMENTATION.md) (§4.26 standards, §21 proposal validation)
> **State:** no standard is active yet — all five are **draft** and do not govern proposals until Olivier approves them

This is the canonical entry point for webview_gui's project rules: engineering philosophy, codebase
rules, architecture invariants, quality expectations, validation gates and exceptions. Project
*outcomes* are not defined here — they live in [goals](../goals/index.md) and their sequencing in
[roadmaps](../roadmaps/index.md); standards constrain how those outcomes may be pursued.

```text
   docs/standards/
   ├── index.md                                   ◄── you are here (mandatory)
   ├── std-2026-0001-engineering-philosophy.md    PHIL-001..005
   ├── std-2026-0002-codebase-rules.md            CODE-001..006
   ├── std-2026-0003-architecture-rules.md        ARCH-001..006
   ├── std-2026-0004-quality-expectations.md      QUAL-001..003, GATE-001..006
   └── std-2026-0005-exceptions.md                EXC-001..003 (all requested)
```

## Reading Order

```text
   1. PHIL  why            STD-2026-0001  closed-world functions, design-first, current docs, ASCII
           │
   2. ARCH  where          STD-2026-0003  layers, import table, top-level layout
           │
   3. CODE  how            STD-2026-0002  feature structs, make_* factories, thin infra
           │
   4. QUAL  proof          STD-2026-0004  tests, .capytest, docs, gate commands
           │
   5. EXC   deviations     STD-2026-0005  requested / approved exceptions
```

## Active Standards

None. A standard becomes active only after Olivier records approval of its exact revision (REF-2026-0001
§16, §21.1); this index is then updated.

## Draft Standards

| Document | Title | Revision | Status | Rule IDs | Owner |
|---|---|---|---|---|---|
| [STD-2026-0001](std-2026-0001-engineering-philosophy.md) | Engineering Philosophy | 1 | draft | PHIL-001 … PHIL-005 | Olivier |
| [STD-2026-0002](std-2026-0002-codebase-rules.md) | Codebase Rules | 1 | draft | CODE-001 … CODE-006 | Olivier |
| [STD-2026-0003](std-2026-0003-architecture-rules.md) | Architecture Rules | 1 | draft | ARCH-001 … ARCH-006 | Olivier |
| [STD-2026-0004](std-2026-0004-quality-expectations.md) | Quality Expectations and Validation Gates | 1 | draft | QUAL-001 … QUAL-003, GATE-001 … GATE-006 | Olivier |
| [STD-2026-0005](std-2026-0005-exceptions.md) | Exceptions Register | 1 | draft | EXC-001 … EXC-003 | Olivier |

## Rule-ID Ranges

| Prefix | Meaning | Allocated | Next free | Owning document |
|---|---|---|---|---|
| `PHIL-` | engineering philosophy | 001–005 | 006 | STD-2026-0001 |
| `CODE-` | codebase rules | 001–006 | 007 | STD-2026-0002 |
| `ARCH-` | architecture invariants | 001–006 | 007 | STD-2026-0003 |
| `QUAL-` | quality expectations | 001–003 | 004 | STD-2026-0004 |
| `GATE-` | validation gates (commands) | 001–006 | 007 | STD-2026-0004 |
| `EXC-` | exceptions | 001–003 | 004 | STD-2026-0005 |

IDs are never reused. `GOAL-NNN` and `RM-NNN` belong to [goals](../goals/index.md) and
[roadmaps](../roadmaps/index.md), not to this directory.

## Current Gate State (observed 2026-12-07)

```text
   GATE-001 go build .              PASS   capy via rust/gobind v0.12.1 (PROP-2026-0004); no local replace
   GATE-006 go vet ./...            PASS
   GATE-002 go test ./...           PASS   10/10 packages (capyx tests need node on PATH)
   GATE-003 window test *.capytest  PASS   15/15 with a window built from this tree
   GATE-004 vhco validate .         FAIL   3 layout violations (EXC-001 requested)
   GATE-005 vhco docs check .       PASS for changed docs; 22 errors in unchanged docs
```

Details and evidence: [STD-2026-0004 Validation Method](std-2026-0004-quality-expectations.md#validation-method).

## Recent Changes

| Date | Change |
|---|---|
| 2026-11-19 | Directory created; STD-2026-0001 … 0005 drafted (revision 1) from `.codestyle` (HEAD), AGENTS.md, CLAUDE.md, the architecture page and observed code/commands |
| 2026-12-07 | Capy pinned to its last Go commit; local `replace` removed. EXC-003 withdrawn (STD-2026-0005 rev 2). Gates re-observed (STD-2026-0004 rev 2) |
| 2026-12-07 | Capy moved to the Rust engine's Go binding `capy/rust/gobind` v0.12.1 (PROP-2026-0004); gates still pass |

## Superseded Rules

`.codestyle` (VHCO Architecture & Code Style Guide, committed in `c13e2db` on 2026-05-29) is deleted in the
working tree; CLAUDE.md now points to AGENTS.md. Its rules map to the drafts as follows:

| `.codestyle` section (HEAD) | Now | Note |
|---|---|---|
| Core Philosophy — "a function's scope is defined by its parameters" | PHIL-001 | unchanged |
| Top-Level Structure — exactly six folders | ARCH-005, PHIL-002 | folder list changed to match the code; see conflict 1 |
| Golden Rule 1 — modules don't import each other | ARCH-001 … ARCH-004 | import table taken from the code |
| Golden Rule 2 — no new top-level folders | ARCH-005 | |
| Golden Rules 3–4 — views dumb, view models no display text | not carried over | no Go views/view models exist; `.capyx` components are user code (out of scope) |
| Golden Rule 5 / Protocols — consumer-owned interfaces | CODE-003 | |
| Golden Rule 6 — functions only access parameters | PHIL-001, CODE-006 | |
| Golden Rule 7 — all Impls in orchestrator | CODE-002, ARCH-004 | |
| Golden Rule 8 — infra is replaceable | ARCH-006, CODE-005 | |
| Features as Structs of Capabilities | CODE-001, ARCH-003 | |
| Do's and Don'ts — naming, no models folder, no singletons | CODE-004, CODE-005, CODE-006 | |
| Don't — "infra must not know domain" | **dropped** in favour of ARCH-001 | see conflict 6 |

No rule in these drafts is superseded yet (all are revision 1).

## Approved Exceptions

None.

Requested (not in force): [EXC-001](std-2026-0005-exceptions.md#exc-001--top-level-layout-vs-vhco-validate)
top-level layout vs `vhco validate`; [EXC-002](std-2026-0005-exceptions.md#exc-002--run-modes-live-in-orchestratorusecases)
run modes in `orchestrator/usecases/`.

Withdrawn: [EXC-003](std-2026-0005-exceptions.md#exc-003--local-capy-replace-in-gomod) local Capy `replace`.
It is no longer needed because `go.mod` pins capy and has no replace (2026-12-07).

## Unresolved Conflicts

Reported, not silently resolved (REF-2026-0001 §21.1). Each needs an owner decision.

| # | Conflict | Sources | Effect | Proposed resolution |
|---|---|---|---|---|
| 1 | Required top-level layout differs in all three sources and none matches the code | `.codestyle` (6 folders incl. `usecases/`, `io/`), AGENTS.md (5 folders incl. `io/`), code (`appio/ assets/ domain/ features/ infra/ orchestrator/`) | `vhco validate .` FAIL (4 violations) | Approve ARCH-005 + EXC-001, or add `.vhco.json` `dirs` mapping |
| 2 | Where use cases live | AGENTS.md: pure use cases in `features/<f>/`; `.codestyle`: `usecases/`; code: `orchestrator/usecases/make_run_*` | rule unsatisfiable as written | Approve EXC-002, or propose a refactor |
| 3 | AGENTS.md proposal/report rules contradict REF-2026-0001 | AGENTS.md: `PROPOSAL-YYYY-NNNN`, `docs/proposals/<lifecycle>/`, `docs/implementations/`, `docs/reports/tests/<year>/`, `docs/incidents/open/`, a reference template `docs/proposals/proposal-2026-0002-cuda-…` that does not exist, `xllm` command samples | two competing document rules | AGENTS.md itself says DOCUMENTATION.md wins; edit AGENTS.md to point here and to REF-2026-0001 |
| 4 | AGENTS.md "Project facts" are stale | names module `email_provider`, features `accounts, messages, drafts, approvals`, surfaces `mcp, http` | misleads agents | Replace with webview_gui facts |
| 5 | AGENTS.md requires `vhco-contract.json` and `vhco:` annotations on all code | repository has no `vhco-contract.json`, no `vhco.json`, and 0 Go files with `vhco:` (observed 2026-11-19) | PHIL-003 / CODE rules cannot cite them | Decide: adopt contract + annotations (new proposal) or drop from AGENTS.md |
| 6 | Whether `infra/` may import `domain/` | `.codestyle`: no; architecture page and code: yes (`infra/mac_app.go`, `infra/socket_server.go`) | ARCH-001 follows the code | Confirm on approval of STD-2026-0003 |
| 7 | Authoring-format compilers (~4,000 lines in `infra/capyx*.go`, `htmlx_*.go`, `capytest*.go`, `renderer.go`) vs "infra is a thin adapter" | `.codestyle`, CODE-005 | unclear layer for pure text transforms | Decide: accept in `infra/`, or move to a compiler feature + exception |
| 8 | `.codestyle` deletion and the CLAUDE.md switch are uncommitted | `git status`: ` D .codestyle`, ` M CLAUDE.md`, `?? AGENTS.md` | rule source of record is ambiguous until committed | Commit together with approval of these drafts |
| 9 | `vhco` 1.7.1 `DOC-DIR-001` says standards belong in `governance/` | REF-2026-0001 rev 9 §4.26: "never `docs/governance/`" | tool warning on every STD document | Standard wins; tool lags revision 9 — raise with vhco |
| 10 | `vhco docs check` `DOC-REF-001` wants `components` to be code-model module names (`webview_adapter`, `http_server` …) | corpus uses a shared conceptual vocabulary (`webview-adapter`, `static-http-server` …) | warning on every document's `components` in `vhco docs check .` (reported as error with `--doc`) | Decide corpus-wide: switch vocabulary to model names, or configure the tool |

## Related Documents

- [DOCUMENTATION.md — REF-2026-0001](../DOCUMENTATION.md) — the governing documentation, traceability and release standard; §4.26 defines this directory.
- [Project goals index](../goals/index.md) — the outcomes these standards support or constrain (draft GOALS-2026-0001).
- [Roadmaps index](../roadmaps/index.md) — the sequencing of work these standards govern (draft ROADMAP-2026-0001).
- [Documentation home](../README.md) — entry point to the rest of the corpus.
