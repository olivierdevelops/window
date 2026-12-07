---
document_id: USECASE-2026-0005
title: Package a macOS .app bundle
document_type: use-case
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
  - mac-app-builder
  - window-cli
  - config-loader

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows
audience:
  - app-authors
  - maintainers

scope: "The journey of turning a working window.yaml app into a double-clickable macOS `.app` bundle with `window --mac-app`, including bundling extra binaries, files, directories, an icon and environment variables, and the behaviour on non-macOS hosts and on errors."
reason: "Distribution is the last step of the app journey and the only packaging path the project offers; its exact bundle layout and its gaps (no signing, static files not copied automatically) need one canonical definition."

related_documents:
  - MAN-2026-0002
  - MAN-2026-0003
  - USECASE-2026-0001
  - USECASE-2026-0002
  - GOALS-2026-0001
  - ROADMAP-2026-0001
supersedes: null
superseded_by: null

actors:
  - app-author
  - end-user
supported_surfaces:
  - cli
availability: supported
version_applicability: "1.2.0 and later (macOS hosts only)"

strategic_alignment:
  status: pending
  reason: "Project goals GOALS-2026-0001 and roadmap ROADMAP-2026-0001 are draft and not yet approved; mappings are recorded once they are."
  owner: Olivier
  resolution_due: 2026-12-19

tags:
  - packaging
  - macos
  - app-bundle
  - distribution

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---

# Package a macOS .app bundle

> **Status:** Draft
> **Created:** 2026-11-19
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later (macOS hosts only)
> **Owner:** Olivier
> **Affected Components:** mac-app-builder, window-cli, config-loader

## Purpose — Why and When to Use This Workflow

An **app author** has an app that runs with `window window.yaml` (USECASE-2026-0001/0002) and wants to give
it to an **end-user** as `My App.app`, which opens on double-click without the end-user installing `window`
or Go. Success: `window --mac-app window.yaml` prints `✓ built <Title>.app` and the bundle launches the app.

Not for: Windows/Linux installers (none exist), App Store or notarised distribution (the bundle is unsigned),
packaging `.capyx`/`.htmlx` sources directly (see Open Questions).

```text
  window.yaml (title "My App", mac_app: {...})
        │  window --mac-app window.yaml        (run in the directory where the bundle should appear)
        ▼
  My App.app/
  ├── Contents/Info.plist            CFBundleExecutable=launch, CFBundleIdentifier=com.window.my-app
  ├── Contents/MacOS/launch          #!/bin/bash: cd to MacOS/, PATH+=MacOS/, export env, exec window window.yaml
  ├── Contents/MacOS/window          copy of the running window binary
  ├── Contents/MacOS/window.yaml     copy of the config
  ├── Contents/MacOS/<mac_app.files / dirs / extra_binaries>
  └── Contents/Resources/<icon>.icns (if mac_app.icon)
```

## Project Goals and Roadmap Alignment

Alignment is **pending** (see front matter). Candidate mapping for review only:

| Qualified Goal / Revision | Qualified Roadmap Item / Revision | Contribution | Acceptance / Evidence |
|---|---|---|---|
| GOALS-2026-0001 / GOAL-001 (candidate, pending approval) | none | SC-01 lets an end-user run the app without any toolchain or the `window` binary installed. | Observed bundle layout 2026-11-19; no automated test yet. |

## Availability and Approved Baseline

| Revision | Availability | Applicable Versions / Environments | Approval Record | Proposal / Contract Baseline | Verified Release / Evidence |
|---|---|---|---|---|---|
| 1 | supported on macOS hosts (1.2.0); refused on other hosts | 1.2.0 and later; builds on macOS only; bundle runs on macOS only | **Not approved.** Status stays `draft` until a human approves this revision and verified release evidence exists. | No approved proposal; `mac_app` fields described in MAN-2026-0002. | SC-01 and SC-04 observed with installed `window` 1.2.0 on macOS, 2026-11-19 (bundle built; launching it by double-click not observed). |

## Actors, Permissions and Preconditions

| Item | Definition |
|---|---|
| Actors | **app-author** (builds the bundle); **end-user** (opens it). |
| Trigger | The app is ready to share. |
| Preconditions | macOS host; the app runs with `window window.yaml`; any `extra_binaries` named without a `/` are on `PATH`. |
| Permissions | Write access to the **current working directory** (the bundle is created there, not next to the config). |
| Note | Paths in `mac_app.files`, `mac_app.dirs` and `mac_app.icon` are relative to the config's directory. |

## Inputs and Interface Contracts

| Field / Resource | Type / Constraints | Required / Default | Description | Exact CMD / API / IO Definition and Revision |
|---|---|---|---|---|
| `window --mac-app [config]` (also `-mac-app`) | path to YAML config | optional; default `./window.yaml` | Builds `<title>.app` in the current directory. | MAN-2026-0003 rev 2; `appio/cli.go`, `infra/mac_app.go` |
| `title` | string | optional; default `App` | Bundle name, `CFBundleName`, `CFBundleDisplayName`; identifier `com.window.<lowercased title, spaces→->`. | MAN-2026-0002 |
| `mac_app.files` | list of relative paths | optional | Copied into `Contents/MacOS/<same path>`. | MAN-2026-0002; `domain/config.go` `MacAppConfig` |
| `mac_app.dirs` | list of relative dirs | optional | Copied recursively into `Contents/MacOS/<dir>`. **Static folders must be listed here or the bundled app cannot find them.** | MAN-2026-0002 |
| `mac_app.extra_binaries` | list; bare name = looked up on `PATH`, else path | optional | Copied into `Contents/MacOS/`, chmod 0755; `Contents/MacOS` is prepended to `PATH` at launch. | MAN-2026-0002 |
| `mac_app.icon` | path to `.icns` | optional | Copied to `Contents/Resources/`; `CFBundleIconFile` set. | MAN-2026-0002 |
| `mac_app.env` | map string → string | optional | Exported by the `launch` script. | MAN-2026-0002 |

## Scenario Catalogue

| Scenario ID | Name / Kind | Trigger / Preconditions | Expected Outcome | Acceptance Criteria | Planned Tests / Evidence |
|---|---|---|---|---|---|
| SC-01 | Build a bundle with static files and env / normal | macOS; config with `mac_app.dirs: [static]`, `env` | `My App.app` with the layout above | stdout prints the `→` progress lines and `✓ built My App.app` / `  open My App.app`; exit 0; `launch` execs `"$DIR/window" window.yaml` after `cd "$DIR"` and the `export` lines | No automated test yet; observed 2026-11-19 |
| SC-02 | Bundle a backend binary / alternate | `mac_app.extra_binaries: [python3]` or a path | Binary copied next to `window` | File present in `Contents/MacOS/`, mode 0755; resolvable on `PATH` at launch | No automated test yet; source only |
| SC-03 | Extra binary not found / error | Bare name not on `PATH` | Build stops, exit 1 | `binary "<name>" not found on PATH: …` printed; partial bundle left on disk | No automated test yet; source only |
| SC-04 | Config missing or invalid / error | Wrong path or bad YAML | Exit 1, nothing created | `reading config: open <path>: no such file or directory` or `parsing config: …` printed (visible without `DEBUG`) | Observed 2026-11-19 |
| SC-05 | Non-macOS host / error | Linux or Windows | Exit 1 | `--mac-app is only supported on macOS` | `infra/mac_app_stub.go`; no automated test yet |
| SC-06 | Rebuild over an existing bundle / boundary | `<title>.app` already exists in cwd | Old bundle deleted, new one written | No prompt; previous bundle contents gone | No automated test yet; source only |
| SC-07 | Forgot to list static files / error (end-user visible) | Config uses `static_dirs` but `mac_app.dirs` omits them | Bundle builds, but the app fails at launch | Build succeeds (exit 0); launching exits because `static_dirs` folder is missing (USECASE-2026-0001 / SC-05) | No automated test yet; inferred from source |

## SC-01 — Normal User Journey

| Step | Actor / Surface | Exact User Action / Input | System Response / Visible State | Next Step / Side Effects |
|---|---|---|---|---|
| 1 | author / editor | Add to `window.yaml`: `mac_app: {dirs: [static], env: {GREETING: hello}}` | n/a | — |
| 2 | author / CLI | `cd myapp && window --mac-app window.yaml` | Progress lines (below); bundle written to `./My App.app`. | Any existing `My App.app` in cwd is removed first. |
| 3 | author / Finder | Send `My App.app` to the end-user | n/a | Unsigned: Gatekeeper may block first launch (not verified). |
| 4 | end-user / Finder | Double-click `My App.app` | `launch` cds into `Contents/MacOS`, exports env, runs `window window.yaml` → server mode window. | Same runtime behaviour as USECASE-2026-0001 / SC-01. |

```text
$ window --mac-app window.yaml
→ copying binary...
→ copying config window.yaml
→ copying dir static
→ writing Info.plist...
→ writing launcher...

✓ built My App.app
  open My App.app
$ cat "My App.app/Contents/MacOS/launch"
#!/bin/bash
DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$DIR"
export PATH="$DIR:$PATH"
export GREETING="hello"

exec "$DIR/window" window.yaml
```

```text
 [app runs via window.yaml] --window --mac-app--> [building]
        |                                            |   config unreadable (SC-04) / not macOS (SC-05) -> exit 1
        |                                            |   extra binary missing (SC-03) -> exit 1, partial bundle
        |                                            v
        |                                     [<Title>.app in cwd] --double-click--> [app window]
        |                                                                  | static dir not bundled (SC-07)
        |                                                                  v
        |                                                           [launch exits, no window]
```

### CLI / API / UI and Other Surface Workflows

CLI only. The bundle's runtime UI is the app's own (see USECASE-2026-0001).

## Alternate, Error, Cancellation and Recovery Scenarios

### SC-02 — Bundle a backend binary

`extra_binaries: [python3]` resolves `python3` on the build machine's `PATH` and copies it into
`Contents/MacOS/`. A script backend (`run_backend_script: python3 main.py`) also needs `main.py` (and
`client.py`) listed in `mac_app.files`. Copying an interpreter binary alone may not make it runnable on
another Mac (its libraries are not copied): unverified.

### SC-03 — Extra binary not found

`binary "<name>" not found on PATH: exec: "<name>": executable file not found in $PATH`, exit 1. Steps that
already ran are not rolled back; delete the partial bundle and retry.

### SC-04 — Config missing or invalid

```text
$ window --mac-app nothere.yaml ; echo "exit=$?"
2026/11/19 12:15:52 reading config: open nothere.yaml: no such file or directory
exit=1
```

Unlike most commands, this error is printed even without `DEBUG=1`.

### SC-05 — Non-macOS host

On Linux/Windows the stub returns `--mac-app is only supported on macOS`; exit 1.

### SC-06 — Rebuild over an existing bundle

`os.RemoveAll("<Title>.app")` runs before writing, so re-running replaces the bundle silently.

### SC-07 — Static files not bundled

The bundled `window.yaml` is copied verbatim; its `entry_path` / `static_dirs` resolve against
`Contents/MacOS/`. If those folders are not listed in `mac_app.dirs`/`files`, the bundled app exits at launch
(silently, since `DEBUG` is not set). Recovery: list them and rebuild.

## Outputs, Postconditions and Side Effects

| Output / Effect | Detail |
|---|---|
| Bundle | `<Title>.app` in the current working directory (layout above). `CFBundleVersion` is always `1.0.0`. |
| Binary | The bundle contains a copy of the exact `window` binary used to build it (symlinks resolved). |
| Destruction | An existing bundle of the same name in cwd is deleted first. |
| Signing | None: no code signing, notarisation or entitlements. |

## Non-Goals, Constraints and Compatibility

- Non-goals: signing/notarisation, DMG/installer creation, Windows/Linux packages, auto-update, universal
  binary creation.
- Constraints: macOS host only; bundle architecture equals the building `window` binary's architecture.
- Bundled runtime inherits server-mode limitations (ROADMAP-2026-0001 / RM-001, RM-002 candidates).

## Acceptance, Tests and Verification

| Scenario ID | Behavior / Acceptance Criterion | Test / Validation Document | Result / Version / Evidence | Demo / Manual |
|---|---|---|---|---|
| SC-01 | Bundle layout, plist and launcher as specified | no automated test yet | Manual observation PASS 2026-11-19 (1.2.0, macOS); double-click launch not observed | MAN-2026-0002, MAN-2026-0003 |
| SC-02 | Extra binary copied, 0755 | no automated test yet | Not verified | MAN-2026-0002 |
| SC-03 | Missing binary → exit 1 | no automated test yet | Not verified | MAN-2026-0002 |
| SC-04 | Missing config → exit 1 with message | no automated test yet | Manual observation PASS 2026-11-19 | MAN-2026-0003 |
| SC-05 | Non-macOS refusal | no automated test yet | Not verified (macOS host only) | MAN-2026-0003 |
| SC-06 | Existing bundle replaced | no automated test yet | Not verified | MAN-2026-0003 |
| SC-07 | Unbundled static dir → app fails at launch | no automated test yet | Not verified | MAN-2026-0002 |

## Delivery and Change Traceability

| Scenario IDs | Proposal / Revision / Local UC IDs | Plan / Tasks | Source / Contract IDs | Release / Update IDs | Behavior Delta / Remaining Gaps |
|---|---|---|---|---|---|
| SC-01..SC-07 | none (pre-standard behaviour) | none | `appio/cli.go` (`--mac-app`), `infra/mac_app.go`, `infra/mac_app_stub.go`, `infra/cert.go` (`CopyFile`, `CopyDir`), `domain/config.go` (`MacAppConfig`) | Shipped before the standard (1.2.0); no `REL-` document | Automated bundle-layout test; auto-include `entry_path`/`static_dirs`; signing; output-location flag. |

## Open Questions

1. Can a `.capyx`/`.htmlx` app be bundled? `BuildMacApp` parses the config as YAML, so passing a `.capyx`
   source would fail with `parsing config`; the workaround (bundling `WINDOW_OUT_DIR` output) is untested.
2. Does an unsigned bundle launch on a fresh Mac without a Gatekeeper override?
3. Should the bundle be written next to the config instead of the current directory?

## Related Use Cases and Reading Order

1. [USECASE-2026-0001](usecase-2026-0001-run-an-html-app-from-window-yaml.md) — the app being packaged.
2. [USECASE-2026-0002](usecase-2026-0002-connect-an-any-language-backend.md) — when the app has a backend to bundle.
3. **This document.**

## Related Documents

| Document | Relevance |
|---|---|
| [MAN-2026-0002 window.yaml reference](../manuals/man-2026-0002-window-yaml-reference.md) | `mac_app` field definitions used in the Inputs table. |
| [MAN-2026-0003 CLI reference](../manuals/man-2026-0003-cli-reference.md) | `--mac-app` command form. |
| GOALS-2026-0001 / ROADMAP-2026-0001 | Draft GOAL-001 and candidate RM-001/RM-002 referenced above. |

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-11-19 | Claude (agent, for Olivier) | Initial draft, grounded in `infra/mac_app.go`, `infra/mac_app_stub.go` and a bundle built with the installed `window` 1.2.0 binary in a scratch directory. |
