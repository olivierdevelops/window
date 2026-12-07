---
document_id: REL-1.3.1
title: Release 1.3.1
document_type: release
status: completed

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
  - http_server
  - run_modes

affected_versions:
  from: "1.3.1"
  to: "1.3.1"

applicable_environments:
  - development
  - production
audience:
  - webview_gui users

scope: "Patch release: the window's local HTTP server binds its port once (PROP-2026-0005)."
reason: "Release record binding version 1.3.1 to tag v1.3.1 and commit 74b6bc87ae9b2967cfee485681ee99236f390bc3."

related_documents:
  - REL-1.3.0
  - PROP-2026-0005
  - MAN-2026-0002
  - MAN-2026-0003
supersedes: null
superseded_by: null

version: "1.3.1"
git_tag: v1.3.1
git_commit: 74b6bc87ae9b2967cfee485681ee99236f390bc3
release_date: 2026-12-07
source_branch: main
previous_version: "1.3.0"
previous_tag: v1.3.0

strategic_alignment:
  status: pending          # GOALS-2026-0001 and ROADMAP-2026-0001 are drafts
  mappings:
    - goal_document: GOALS-2026-0001
      goal_revision: 1
      goal_id: GOAL-001
      roadmap_document: ROADMAP-2026-0001
      roadmap_revision: 1
      roadmap_item_id: RM-003
      relationship: advances
      contribution: "The window always loads its own local server."
      local_ids: [U-01]
use_case_alignment:
  status: pending
  mappings:
    - document_id: USECASE-2026-0001
      document_revision: 1
      scenario_ids: [SC-01]
      relationship: implements
      local_ids: [U-01]
      contribution: "Server mode navigates to the port it actually bound."

tags:
  - release

confidentiality: public
review_cycle: none
next_review_date: 2027-06-07
---

# Release 1.3.1

> **Status:** Completed
> **Created:** 2026-12-07
> **Last Updated:** 2026-12-07
> **Affected Versions:** 1.3.1
> **Owner:** Olivier
> **Affected Components:** local HTTP server, server/proxy/wasm run modes

## Release Identity

```text
Release Version:          1.3.1
Git Tag:                  v1.3.1   (annotated; tag object 814633478f8bd35431a9070bfc14dc51815ed7bb)
Git Commit:               74b6bc87ae9b2967cfee485681ee99236f390bc3
Release Date:             2026-12-07
Source Branch:            main
Previous Version:         1.3.0
Previous Tag:             v1.3.0
Previous Release Commit:  95e773ad34f796f5dca8447e7a6222ad640d908a
Repository:               https://github.com/olivierdevelops/window
Merge into main:          4ab7b66 (from fix-port-race)
```

```text
 v1.3.0 (95e773a) ── 9ec1796 REL-1.3.0 ── 59237f4 fix ── 4ab7b66 merge ── 74b6bc8 release: v1.3.1 ◀── tag v1.3.1
```

Artifact checksums (SHA-256), built from the tagged tree with `go build -trimpath -ldflags='-s -w'`:

| Artifact | SHA-256 |
|---|---|
| `window-1.3.1-darwin-arm64` | `6d9daa34ff3743ca6c86909c7f64e51e9d3b06dc2ec8be0d6be1c1628e5a7c59` |
| `window-1.3.1-darwin-amd64` | `432c266d48f090e5ca75cb448bc11e872d36a71ff2d9709f67dbe2b523710512` |
| `window-1.3.1-windows-amd64.exe` | `9decfb2d497c970aa4bdc7df48059714efdc52f9f72e14a4e46b66e2f7b26143` |

No Linux artifact (Docker is unavailable on the release machine), as in 1.3.0.

## Plan

No separate plan document. PROP-2026-0005 carries its plan strategy and implementation record.

## Project Goals and Roadmap Alignment

| Qualified Goal / Revision | Qualified Roadmap Item / Revision | Proposal Requirement / Plan Task | Released Update IDs | Contribution / Delivery Evidence | Goal Outcome Evidence / Remaining Gap |
|---|---|---|---|---|---|
| GOALS-2026-0001 GOAL-001 @ rev 1 (draft) | ROADMAP-2026-0001 RM-003 @ rev 1 (draft) | PROP-2026-0005 R1–R4 | U-01 | PROP-2026-0005 T-01..T-03 | Goals and roadmap are drafts; alignment stays `pending` |

## Use-Case Alignment

| Canonical Use Case / Revision | Scenario IDs | Proposal UC / Plan Task | Released Update IDs | Tests / Demo / Manual Evidence | Supported Versions / Remaining Gaps |
|---|---|---|---|---|---|
| USECASE-2026-0001 rev 1 | SC-01 | PROP-2026-0005 R1 | U-01 | `TestRunModes_NavigateToBoundPort`, `TestDemo_*`, MAN-2026-0002/0003 | 1.3.1; Windows/Linux not run |

## Project Standards Baseline

| Standards Index | Revision | Applicable Rules | Proposal Validation |
|---|---|---|---|
| `docs/standards/index.md` | 1 (draft standards) | CODE-001, ARCH-003, PHIL-003, QUAL-001, GATE-001…006 | PASS, except GATE-004 (3 layout violations that predate this release) |

## User Requirements

| Requirement | Source | Released Update | Result |
|---|---|---|---|
| PROP-2026-0005 R1–R4 | "fix the freePort race in the integration tests" (2026-12-07) | U-01 | PASS |

## Added

- `DEV_MODE=1` prints `window: serving http://127.0.0.1:<port>` on stderr once the port is bound.

## Changed

- `WINDOW_PORT` unset: the OS picks the port at the moment the server binds it, instead of the app
  choosing one beforehand.

## Fixed

- The window's local server could lose its port to another process between choosing it and binding it.
  The window then loaded that process's page, and the integration tests saw a foreign `403`.
  Server, proxy and wasm modes now bind once and navigate to the bound port.
- A port that is already in use stops the app with `window: listen tcp :<port>: bind: address already in
  use` and exit 1, before any window opens.

## Removed

Nothing.

## Released Updates and Verification

| Update | Inciting User Requirement | What Changed | Do This | Expected Result | Evidence Source |
|---|---|---|---|---|---|
| U-01 | PROP-2026-0005 | Bind-once local server | `DEV_MODE=1 window demos/hello/window.yaml` | `window: serving http://127.0.0.1:<port>`; that URL serves the page | Observed 2026-12-07; `TestDemo_Hello_ServesHTML` PASS |
| U-01 | PROP-2026-0005 R2 | Port in use is fatal | `DEV_MODE=1 WINDOW_PORT=<busy port> window demos/hello/window.yaml` | `window: listen tcp :<port>: bind: address already in use`, exit 1 | Observed 2026-12-07 with port 8080; `TestBinary_PortInUse_ExitsWithError` PASS |

## Tests

| Test | Requirement | Result |
|---|---|---|
| `WVG_GUI_TESTS=1 go test -race -count=1 ./...` on the release state (macOS 27.2 arm64, Go 1.24.1) | all | PASS (10/10 packages) |
| `go vet ./...` | GATE-006 | PASS |
| `go test -count=5 -run 'TestDemo\|TestBinary_ServerMode' .` | PROP-2026-0005 T-03 | PASS 5/5 |
| Windows amd64 cross-build | — | PASS (builds; not run) |

## Validation

PROP-2026-0005: PASS. Platform coverage PARTIAL: macOS tested; Windows built, not run; Linux not built.

## Measured Results

Not applicable: no measurable claim.

## Incidents

None.

## Troubleshooting

None.

## Release Verification Guide and Demo

The two walkthroughs in "Released Updates and Verification" above, run against the release-state binary.
DEMO-2026-0001 is unchanged.

## Manual

MAN-2026-0002 rev 5 (`WINDOW_PORT`, `DEV_MODE`), MAN-2026-0003 rev 6 (`DEV_MODE` output, `WINDOW_PORT`,
version example).

## System

No API or system document changed: `StaticServer.Listen` is an internal port.

## Documentation Impact

| Artifact | Decision | Updated Document or Reason |
|---|---|---|
| Release verification guide / demo | NOT APPLICABLE | Walkthroughs recorded in this document; no demo changed |
| README.md | UPDATED | Version 1.3.1 |
| System documentation | NOT APPLICABLE | No SYS documents exist |
| Architecture documentation | NOT APPLICABLE | Layering unchanged |
| API and CLI reference | UPDATED | MAN-2026-0003 (`DEV_MODE`, `WINDOW_PORT`) |
| Manual | UPDATED | MAN-2026-0002, MAN-2026-0003 |

## Source Changes

| Source | Change | Reason |
|---|---|---|
| `infra/http_server.go` | Modified | Bind before returning; `ResolvePort` returns 0 when unset |
| `features/serving.go` | Modified | `Listen` returns the bound port or the bind error |
| `orchestrator/usecases/make_run_{server,proxy,wasm}_mode.go` | Modified | Use the bound port; `DEV_MODE` line |
| `integration_test.go` | Modified | Read the bound port; port-in-use test |
| `appio/cli.go`, `README.md` | Modified | Version 1.3.1 |

## Known Issues

- `vhco validate .`: 3 top-level layout violations that predate this release.
- Proxy mode still picks `proxy_command`'s `$PORT` before that program binds it (by design; see PROP-2026-0005
  non-goals).

## Limitations

As in REL-1.3.0: Windows and Linux not run; headless `.capytest` needs `node`; the Capy binding embeds
the 2026-09-14 engine.

## Follow-up Work

As in REL-1.3.0, without the `freePort` item, which this release resolves.

## Related Documents

- [REL-1.3.0](rel-1.3.0-release-notes.md): the previous release, which listed this race as a known issue.
- [PROP-2026-0005](../../proposals/prop-2026-0005-bind-the-local-server-port-once.md): the fix.
- [MAN-2026-0003](../../manuals/man-2026-0003-cli-reference.md): `DEV_MODE` and `WINDOW_PORT`.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-12-07 | Claude (agent, for Olivier) | Release record for 1.3.1, tag v1.3.1, commit 74b6bc87ae9b2967cfee485681ee99236f390bc3 |
