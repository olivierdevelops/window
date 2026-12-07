---
document_id: PROP-2026-0006
title: Native confirm and folder-picker dialogs
document_type: proposal
status: implemented

created_date: 2026-12-07
last_updated: 2026-12-07
document_revision: 2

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
  from: "1.3.1"
  to: null

applicable_environments:
  - development
  - production
audience:
  - webview_gui maintainers
  - app-authors

scope: "The `dialogs` native feature: a folder-picking mode for `NATIVE.dialogs.openFile` and a new `NATIVE.dialogs.confirm` with up to three labelled buttons."
reason: "A webview page has no working `window.confirm()`, and the file picker cannot choose folders. Apps built on window (first: the ace editor) need both for 'Save before closing?' and 'Open Folder…'."

related_documents:
  - API-2026-0002
  - ROADMAP-2026-0001
  - GOALS-2026-0001
supersedes: null
superseded_by: null

approval:
  approved_by: Olivier
  approved_date: 2026-12-07
  approved_revision: 1
  evidence: "Conversation, 2026-12-07: \"commit it and start M1\" then \"complete it all in 1 shot\"; M1 of the ace feature checklist includes 9.5 (native dialogs: open folder, save as, confirm), filed against window."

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
      contribution: "Two more desktop basics (folder picker, native confirm) without a new window library."
      local_ids: [G-01, R1, R2]
use_case_alignment:
  status: pending
  mappings:
    - document_id: USECASE-2026-0001
      document_revision: 1
      scenario_ids: [SC-01]
      relationship: extends
      local_ids: [R1, R2]
      contribution: "HTML apps run from window.yaml can ask native questions and pick folders."

tags:
  - native
  - dialogs

confidentiality: internal
review_cycle: on-change
next_review_date: 2027-01-07
---

# Native confirm and folder-picker dialogs

> **Status:** Implemented
> **Created:** 2026-12-07
> **Last Updated:** 2026-12-07
> **Affected Versions:** 1.3.1 and later
> **Owner:** Olivier
> **Affected Components:** `features/native_dialogs.go`, `infra/native/dialogs.go`, `orchestrator/features/make_native_dialogs.go`, `orchestrator/usecases/make_init_window.go`, `assets/native_dialogs.js`

## Decision Requested

Approve two additions to the `dialogs` native feature: `openFile({directory: true})` picks folders (API-01), and
`NATIVE.dialogs.confirm(opts)` asks a question with up to three labelled buttons and returns which one was pressed
(API-02).

## Project Goals and Roadmap Alignment

| Project Goal / Revision | Roadmap Item / Revision | Local Goal / Requirement IDs | Relationship and Specific Contribution | Planned Evidence |
|---|---|---|---|---|
| GOALS-2026-0001 / GOAL-001 @ rev 1 | ROADMAP-2026-0001 / RM-004 @ rev 1 | G-01 / R1, R2 | advances: desktop basics that zenity already supports, no window-library change | T-01..T-04 |

## Original User Request

| ID | What Was Asked or Said | Source and Date | Interpretation Notes |
|---|---|---|---|
| UQ-01 | "commit it and start M1" / "complete it all in 1 shot" | Conversation with Olivier, 2026-12-07 | M1 of the ace checklist includes item 9.5: native dialogs for open folder, save as and confirm. Save-as exists; the other two are missing in window, so they are filed here (window stays a generic UI layer) |

## Problem and Evidence

### Current User Journey

```text
 page: if (confirm("Save changes?")) …   ──▶ WKWebView without a UI delegate: no dialog, returns false
 page: NATIVE.dialogs.openFile({…})      ──▶ files only; no way to choose a folder
 page: NATIVE.dialogs.showMessage({…})   ──▶ one OK button; cannot ask a question
```

Evidence: ace 0.1.0 had to replace `confirm()`/`prompt()` with its own in-page modal, and could not offer
"Open Folder…" (agent-code-editor `docs/feature-checklist.md` item 9.5).

## Goals and Non-Goals

| ID | Goal and Observable Outcome | Problems Solved | How It Solves Them | Success Signal |
|---|---|---|---|---|
| G-01 | A page can ask a native yes/no/other question and pick a folder | No confirm; no folder picker | zenity `Question` with labels; zenity `Directory()` | T-01..T-04 |

Non-goals: making the built-in `window.confirm()` work (needs a WKUIDelegate in webview_go); custom icons;
non-modal dialogs.

## Proposed User Journey

```text
 page: await NATIVE.dialogs.confirm({message:"Save changes?", ok:"Save", extra:"Don't Save", cancel:"Cancel"})
         ──▶ native question box ──▶ "ok" | "extra" | "cancel"   (closing the box = "cancel")
 page: await NATIVE.dialogs.openFile({title:"Open Folder", directory:true})
         ──▶ native folder picker ──▶ ["/Users/me/code/project"]
```

## Requirements

| ID | Requirement | Type | Source and Relevance | Acceptance Criteria | Goal IDs |
|---|---|---|---|---|---|
| R1 | `openFile` with `directory: true` opens a folder picker; `filters` are ignored then | functional | UQ-01 | T-01, T-04 | G-01 |
| R2 | `confirm` shows a question with OK/Cancel and an optional third button; empty labels keep OS defaults; returns `"ok"`, `"cancel"` or `"extra"`; dismissing is `"cancel"`, not an error | functional | UQ-01 | T-02, T-03, T-04 | G-01 |
| R3 | Existing calls keep their behaviour (`directory` defaults to false) | compatibility | API-2026-0002 | T-05 | G-01 |

## Use Cases

USECASE-2026-0001 SC-01: an HTML app run from `window.yaml` with `native_features: [dialogs]` gains the two calls.

## Project Standards Baseline

| Standards Index | Revision | Validated At |
|---|---|---|
| docs/standards/index.md | 1 (draft) | 2026-12-07 |

## Project Validation

| Rule | Applicability | Proposal Evidence | Initial Result | Exception or Follow-Up |
|---|---|---|---|---|
| CODE-001 / ARCH-003 | Applies | `NativeDialogs.Confirm` is a function field on the existing port struct | PASS | |
| PHIL-003 | Applies | API-01, API-02 below, before code | PASS | |
| QUAL-001 | Applies | T-01..T-05 | PASS (planned) | |

## Implementation Design

### Added, Changed and Removed Contracts

| Contract ID | CRUD | Kind | Exact Name | Change | Requirements |
|---|---|---|---|---|---|
| API-01 | UPDATE | JS API + port field | `NATIVE.dialogs.openFile({directory})`, `features.FileDialogOptions.Directory bool` (`json:"directory"`) | Adds the folder mode | R1, R3 |
| API-02 | CREATE | JS API + port | `NATIVE.dialogs.confirm(opts) → Promise<"ok"\|"cancel"\|"extra">`; `features.NativeDialogs.Confirm func(ConfirmDialogOptions) (string, error)` | New | R2 |
| API-03 | CREATE | Go type | `features.ConfirmDialogOptions{Title, Message, OK, Cancel, Extra string; DefaultCancel bool}` (json `title`, `message`, `ok`, `cancel`, `extra`, `default_cancel`) | New | R2 |
| API-04 | CREATE | JS binding | `__native_dialogs_confirm(opts)` | Bound only when `dialogs` is enabled, like the other three | R2 |

Typed fields of `confirm(opts)`:

| Field | Type | Default | Meaning |
|---|---|---|---|
| `title` | string | `""` | Dialog title |
| `message` | string | `""` | The question |
| `ok` | string | OS default ("OK") | Label of the affirmative button |
| `cancel` | string | OS default ("Cancel") | Label of the cancel button |
| `extra` | string | none | Third button; omitted when empty |
| `default_cancel` | bool | false | Cancel is the default button |

| Result | Meaning |
|---|---|
| `"ok"` | Affirmative button |
| `"cancel"` | Cancel button, Escape, or the dialog closed |
| `"extra"` | Third button |
| rejected promise | zenity/OS failure (message text) |

No new IO (no paths, env vars or subprocesses beyond zenity's existing OS dialog calls).

### Architecture, Data, State and Interaction Visuals

```text
 page ── NATIVE.dialogs.confirm(opts) ──▶ __native_dialogs_confirm ──▶ NativeDialogs.Confirm
                                                                         └─▶ infra/native.Confirm
                                                                               zenity.Question(msg, Title, QuestionIcon,
                                                                                 OKLabel?, CancelLabel?, ExtraButton?, DefaultCancel?)
                                                                               nil → "ok" · ErrCanceled → "cancel" · ErrExtraButton → "extra"
 page ── openFile({directory:true}) ──▶ … ──▶ zenity.SelectFile(Title, Directory())
```

## Expected Code and Documentation Changes

| ID | Path | CRUD | Change IDs | Requirement IDs |
|---|---|---|---|---|
| F-01 | features/native_dialogs.go | UPDATE | API-01..API-03 | R1, R2 |
| F-02 | infra/native/dialogs.go (+ test) | UPDATE | API-01, API-02 | R1–R3 |
| F-03 | orchestrator/features/make_native_dialogs.go | UPDATE | API-01, API-02 | R1, R2 |
| F-04 | orchestrator/usecases/make_init_window.go | UPDATE | API-04 | R2 |
| F-05 | assets/native_dialogs.js | UPDATE | API-02 | R2 |
| F-06 | docs/api/api-2026-0002-native-features.md, README.md | UPDATE | API-01, API-02 | R1, R2 |

## Alternatives Considered

| Alternative | Why Rejected |
|---|---|
| Make `window.confirm()` work | Needs a WKUIDelegate inside webview_go (C++), per platform; RM-004's window-library decision is still open |
| A separate `NATIVE.dialogs.openFolder()` | One more binding for the same zenity call; a flag on `openFile` keeps the surface small |
| Return a boolean from `confirm` | Cannot express three-button questions ("Save / Don't Save / Cancel") |

## Risks and Rollback

| Risk | Trigger / Detection | Impact | Mitigation | Rollback Action | Owner |
|---|---|---|---|---|---|
| zenity's macOS `Question` ignores a label | manual check | wrong button text | labels are tested at the option level; manual check before release | revert F-01..F-05 | Olivier |

## Security Impact

None new: the dialogs are modal OS prompts that only return the user's choice. They remain available to any page the
window loads, like the existing dialogs (RM-002 restricts `NATIVE.*` to the app's origin).

## Operational Impact

None.

## Compatibility Impact

Additive. `directory` defaults to false; existing `openFile`, `saveFile`, `showMessage` calls are unchanged.

## Migration Requirements

None.

## Test and Validation Design

| ID | Type | Scope | Command | Expected Result |
|---|---|---|---|---|
| T-01 | unit | folder mode | `go test ./infra/native -run TestFileDialogOptions_Directory` | title + directory option, filter dropped; without `directory` the filter is kept |
| T-02 | unit | confirm options | `go test ./infra/native -run TestConfirmOptions` | labels only when set; 2 options by default, 6 with all set |
| T-03 | unit | confirm result | `go test ./infra/native -run TestConfirmResult` | nil→ok, ErrCanceled→cancel, ErrExtraButton→extra, other errors returned |
| T-04 | in-window | bindings present | agent-code-editor `ACE_WINDOW_BIN=<dev build> python3 tools/selftest.py` | step "9.5 native dialogs bound (open, folder, confirm)" PASS |
| T-05 | regression | everything | `WVG_GUI_TESTS=1 go test -race -count=1 ./...` | PASS |

A native dialog needs a person to answer it, so no automated test presses its buttons. The manual check before a
release: run a page that calls both functions and press each button once.

## Documentation, Demo and Release Impact

| Artifact | Path | CRUD | Content |
|---|---|---|---|
| API | docs/api/api-2026-0002-native-features.md | UPDATE | `directory` flag, `confirm` with typed fields and results |
| README | README.md | UPDATE | `dialogs` line lists `confirm` |

## Requirements Alignment

| Requirement | User Request | Goal | Changes | Files | Tests |
|---|---|---|---|---|---|
| R1 | UQ-01 | G-01 | API-01 | F-01..F-03, F-06 | T-01, T-04 |
| R2 | UQ-01 | G-01 | API-02..API-04 | F-01..F-06 | T-02..T-04 |
| R3 | UQ-01 | G-01 | API-01 | F-01, F-02 | T-05 |

## Plan Strategy and Estimated Work

One change set on branch `native-dialogs`: port, infra, wiring, JS, tests, API doc.

## Open Questions

None.

## Implementation Record

Implemented on branch `native-dialogs`, 2026-12-07, as designed. One test deviation: T-01 first compared the
directory option with `reflect`; func values cannot be compared reliably, so it checks the observable difference
(filter dropped vs kept) instead.

| Test | Command | Result |
|---|---|---|
| T-01..T-03 | `go test ./infra/native` | PASS |
| T-04 | ace selftest with the branch build of window | PASS (16/16 steps); with window 1.3.1 the step reports SKIP and ace falls back to its in-page dialog |
| T-05 | `WVG_GUI_TESTS=1 go test -race -count=1 ./...` | PASS (10/10 packages, macOS 27.2 arm64) |

## Approval

| Revision | Approver | Date | Decision |
|---|---|---|---|
| 1 | Olivier | 2026-12-07 | Requested as part of M1 ("complete it all in 1 shot") |

## Related Documents

- [API-2026-0002](../api/api-2026-0002-native-features.md): the `NATIVE.dialogs` reference this extends.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): RM-004 desktop basics.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-12-07 | Claude (agent, for Olivier) | Initial proposal |
| 2 | 2026-12-07 | Claude (agent, for Olivier) | Implemented; added implementation record |
