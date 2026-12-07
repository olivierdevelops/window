---
document_id: REL-1.4.0
title: Release 1.4.0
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
  - native_dialogs

affected_versions:
  from: "1.4.0"
  to: "1.4.0"

applicable_environments:
  - development
  - production
audience:
  - webview_gui users

scope: "Minor release: the dialogs native feature gains a folder picker and a native confirm (PROP-2026-0006)."
reason: "Release record binding version 1.4.0 to tag v1.4.0 and commit e5a6da76811e758b1f7fb5a8ae5139a085910294."

related_documents:
  - REL-1.3.1
  - PROP-2026-0006
  - API-2026-0002
  - MAN-2026-0003
supersedes: null
superseded_by: null

version: "1.4.0"
git_tag: v1.4.0
git_commit: e5a6da76811e758b1f7fb5a8ae5139a085910294
release_date: 2026-12-07
source_branch: main
previous_version: "1.3.1"
previous_tag: v1.3.1

strategic_alignment:
  status: pending          # GOALS-2026-0001 and ROADMAP-2026-0001 are drafts
  mappings:
    - goal_document: GOALS-2026-0001
      goal_revision: 1
      goal_id: GOAL-001
      roadmap_document: ROADMAP-2026-0001
      roadmap_revision: 1
      roadmap_item_id: RM-004
      relationship: advances
      contribution: "Folder picker and native confirm, two desktop basics, without a window-library change."
      local_ids: [U-01, U-02]
use_case_alignment:
  status: pending
  mappings:
    - document_id: USECASE-2026-0001
      document_revision: 1
      scenario_ids: [SC-01]
      relationship: extends
      local_ids: [U-01, U-02]
      contribution: "HTML apps run from window.yaml can pick folders and ask native questions."

tags:
  - release

confidentiality: public
review_cycle: none
next_review_date: 2027-06-07
---

# Release 1.4.0

> **Status:** Completed
> **Created:** 2026-12-07
> **Last Updated:** 2026-12-07
> **Affected Versions:** 1.4.0
> **Owner:** Olivier
> **Affected Components:** `dialogs` native feature

## Release Identity

```text
Release Version:          1.4.0
Git Tag:                  v1.4.0   (annotated; tag object b4fd08b4bfd0a089cf7d992856942beba2d4dd9b)
Git Commit:               e5a6da76811e758b1f7fb5a8ae5139a085910294
Release Date:             2026-12-07
Source Branch:            main
Previous Version:         1.3.1
Previous Tag:             v1.3.1
Previous Release Commit:  74b6bc87ae9b2967cfee485681ee99236f390bc3
Repository:               https://github.com/olivierdevelops/window
Merge into main:          eb69d7e (from native-dialogs)
```

```text
 v1.3.1 (74b6bc8) ── 072b781 REL-1.3.1 ── ec1340c/3e14965 ARCH docs ── 96e95ea dialogs ── eb69d7e merge ── e5a6da7 release: v1.4.0 ◀── tag v1.4.0
```

Artifact checksums (SHA-256), built from the tagged tree with `go build -trimpath -ldflags='-s -w'`:

| Artifact | SHA-256 |
|---|---|
| `window-1.4.0-darwin-arm64` | `5d38760cd787ebd192a54d66157519fa60179a618dce6a494435f7170f99de62` |
| `window-1.4.0-darwin-amd64` | `4af94532fde36d21ceda52220cbea8483c95e134c8d609a283e1eadd5db251ed` |
| `window-1.4.0-windows-amd64.exe` | `fc6486fdb354957a4fd99ede14025af930b6183510db568d1b3e1a2f6eb630f1` |

No Linux artifact (no Linux build was run on the release machine), as in 1.3.x.

## Plan

No separate plan document. PROP-2026-0006 carries its plan strategy and implementation record.

## Project Goals and Roadmap Alignment

| Qualified Goal / Revision | Qualified Roadmap Item / Revision | Proposal Requirement / Plan Task | Released Update IDs | Contribution / Delivery Evidence | Goal Outcome Evidence / Remaining Gap |
|---|---|---|---|---|---|
| GOALS-2026-0001 GOAL-001 @ rev 1 (draft) | ROADMAP-2026-0001 RM-004 @ rev 1 (draft) | PROP-2026-0006 R1–R3 | U-01, U-02 | PROP-2026-0006 T-01..T-05 | Goals and roadmap are drafts; alignment stays `pending`. Clipboard, menus and tray (rest of RM-004) remain |

## Use-Case Alignment

| Canonical Use Case / Revision | Scenario IDs | Proposal UC / Plan Task | Released Update IDs | Tests / Demo / Manual Evidence | Supported Versions / Remaining Gaps |
|---|---|---|---|---|---|
| USECASE-2026-0001 rev 1 | SC-01 | PROP-2026-0006 R1, R2 | U-01, U-02 | `TestFileDialogOptions_Directory`, `TestConfirmOptions`, `TestConfirmResult`; ace selftest step 9.5; API-2026-0002 rev 3 | 1.4.0; buttons not pressed by an automated test |

## Project Standards Baseline

| Standards Index | Revision | Applicable Rules | Proposal Validation |
|---|---|---|---|
| `docs/standards/index.md` | 1 (draft standards) | CODE-001, ARCH-003, PHIL-003, QUAL-001, GATE-001…006 | PASS, except GATE-004 (3 layout violations that predate this release) |

## User Requirements

| Requirement | Source | Released Update | Result |
|---|---|---|---|
| PROP-2026-0006 R1 | ace M1 item 9.5 ("complete it all in 1 shot", 2026-12-07) | U-01 | PASS |
| PROP-2026-0006 R2 | same | U-02 | PASS |
| PROP-2026-0006 R3 | compatibility | U-01 | PASS |

## Added

- `NATIVE.dialogs.confirm({title, message, ok, cancel, extra, default_cancel})` returns `"ok"`, `"cancel"` or
  `"extra"`. Closing the dialog counts as `"cancel"`. A webview page has no working `window.confirm()`.
- `NATIVE.dialogs.openFile({directory: true})` opens a folder picker.

## Changed

Nothing.

## Fixed

Nothing.

## Removed

Nothing.

## Released Updates and Verification

| Update | Inciting User Requirement | What Changed | Do This | Expected Result | Evidence Source |
|---|---|---|---|---|---|
| U-01 | PROP-2026-0006 R1 | Folder picker | In a page with `native_features: [dialogs]`: `await NATIVE.dialogs.openFile({directory: true})` | A native folder chooser; resolves to `["/chosen/folder"]` | `TestFileDialogOptions_Directory` PASS; binding present in the ace selftest (agent-code-editor, branch build) |
| U-02 | PROP-2026-0006 R2 | Native confirm | `await NATIVE.dialogs.confirm({message: "Save?", ok: "Save", extra: "Don't Save"})` | A native question with three buttons; resolves to the pressed one | `TestConfirmOptions`, `TestConfirmResult` PASS; binding present in the ace selftest |

Not done before release: pressing each button in the real dialog by hand. No automated test can answer an OS
dialog. This is the manual check named in PROP-2026-0006 and remains open (see Known Issues).

## Tests

| Test | Requirement | Result |
|---|---|---|
| `WVG_GUI_TESTS=1 go test -race -count=1 ./...` on the release state (macOS 27.2 arm64, Go 1.24.1) | all | PASS (10/10 packages) |
| `go vet ./...` | GATE-006 | PASS |
| `go test ./infra/native` | PROP-2026-0006 T-01..T-03 | PASS |
| agent-code-editor `ACE_WINDOW_BIN=<branch build> python3 tools/selftest.py` | PROP-2026-0006 T-04 | PASS (16/16 steps) |
| Windows amd64 cross-build | — | PASS (builds; not run) |

## Validation

PROP-2026-0006: PASS, with the manual button check outstanding. Platform coverage PARTIAL: macOS tested; Windows
built, not run; Linux not built.

## Measured Results

Not applicable: no measurable claim.

## Incidents

None.

## Troubleshooting

None.

## Release Verification Guide and Demo

The two walkthroughs in "Released Updates and Verification" above. DEMO-2026-0001 is unchanged.

## Manual

API-2026-0002 rev 3 (the `dialogs` reference: folder mode, `confirm` fields and results). MAN-2026-0003 rev 7
(version example).

## System

No system document changed.

## Documentation Impact

| Artifact | Decision | Updated Document or Reason |
|---|---|---|
| Release verification guide / demo | NOT APPLICABLE | Walkthroughs recorded in this document; no demo changed |
| README.md | UPDATED | `dialogs` line lists `confirm` and folders; version 1.4.0 |
| System documentation | NOT APPLICABLE | No SYS documents exist |
| Architecture documentation | NOT APPLICABLE | Layering unchanged: one more function field on an existing port |
| API and CLI reference | UPDATED | API-2026-0002 rev 3; MAN-2026-0003 rev 7 |
| Manual | UPDATED | MAN-2026-0003 |

## Source Changes

| Source | Change | Reason |
|---|---|---|
| `features/native_dialogs.go` | Modified | `Directory` option, `Confirm` port field, `ConfirmDialogOptions` |
| `infra/native/dialogs.go` (+ test) | Modified | zenity `Directory()`; `Confirm` with labels and result mapping |
| `orchestrator/features/make_native_dialogs.go` | Modified | Wiring |
| `orchestrator/usecases/make_init_window.go` | Modified | `__native_dialogs_confirm` binding |
| `assets/native_dialogs.js` | Modified | `NATIVE.dialogs.confirm` |
| `appio/cli.go`, `README.md` | Modified | Version 1.4.0 |

## Known Issues

- The dialogs' buttons have not been pressed by hand on any OS for this release (PROP-2026-0006 manual check).
- `vhco validate .`: 3 top-level layout violations that predate this release.
- `perch-commands` (commands.perch replacing commands.yaml) is pushed but not merged; this release still ships
  `commands.yaml`.

## Limitations

As in REL-1.3.1: Windows and Linux not run; headless `.capytest` needs `node`; the Capy binding embeds the
2026-09-14 engine.

## Follow-up Work

- Press each dialog button by hand on macOS, Windows and Linux.
- The rest of RM-004: clipboard, application menus, tray.

## Related Documents

- [REL-1.3.1](rel-1.3.1-release-notes.md): the previous release.
- [PROP-2026-0006](../../proposals/prop-2026-0006-native-confirm-and-folder-dialogs.md): the change.
- [API-2026-0002](../../api/api-2026-0002-native-features.md): the `NATIVE.dialogs` reference.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-12-07 | Claude (agent, for Olivier) | Release record for 1.4.0, tag v1.4.0, commit e5a6da76811e758b1f7fb5a8ae5139a085910294 |
