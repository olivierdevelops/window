---
document_id: MAN-2026-0003
title: "CLI Reference"
document_type: manual
status: active

created_date: 2026-05-29
last_updated: 2026-12-07
document_revision: 7

authors:
  - Olivier

owner: Olivier
reviewers:
  - Olivier

systems:
  - webview_gui

components:
  - window-cli

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows

audience:
  - app-authors

scope: "Reference for the `window` command: arguments, flags, subcommands (such as `test`), environment variables and how a path is dispatched by file type."

reason: "Users need the exact commands and flags the `window` binary accepts."

related_documents:
  - MAN-2026-0002
  - MAN-2026-0001
  - MAN-2026-0008
  - USECASE-2026-0001
  - USECASE-2026-0005
  - GOALS-2026-0001
  - ROADMAP-2026-0001

supersedes: null
superseded_by: null

strategic_alignment:
  status: pending
  reason: "Project goals GOALS-2026-0001 and roadmap ROADMAP-2026-0001 are draft and not yet approved; mappings are recorded once they are."
  owner: Olivier
  resolution_due: 2026-12-19

use_case_alignment:
  status: pending
  reason: "The canonical use cases USECASE-2026-0001 to 0005 are draft and not yet approved; scenario mappings are recorded once they are."
  owner: Olivier
  resolution_due: 2026-12-19

tags:
  - cli
  - reference

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---
# CLI Reference

> **Status:** Active
> **Created:** 2026-05-29
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** window-cli
> **Document ID:** MAN-2026-0003 (revision 2)

## Summary

Reference for the `window` command: arguments, flags, subcommands (such as `test`), environment variables and how a path is dispatched by file type.

## Usage

```
window [flags | path]
```

## Commands

### Run an app

```bash
window demos/hello/window.yaml       # from YAML config
window demos/hello/window.json       # from JSON config
window demos/htmlx/hello.htmlx         # matched-pair HTML (transpiled)
window demos/capy/counter.window       # .window app language (transpiled)
window demos/capyx/counter.capyx       # reactive VHCO app (compiled)
window demos/cs/fib.cs                 # CapyScript → JavaScript (transpiled)
window /path/to/document.md            # view a single file
window /path/to/image.png              # view a single file
```

**Authoring formats** (`.htmlx`, `.window`, `.capyx`, `.cs`) are transpiled or
compiled into a temp `window.yaml` + `static/` tree, then run like any other app.
See [man-2026-0001-authoring-formats.md](man-2026-0001-authoring-formats.md).

When given a path that is not a recognized config or authoring format,
`webview_gui` creates a minimal single-file viewer config.

### `test` — test components in isolation

Run `.capyx` component tests with no browser and no Selenium.

```bash
window test demos/capyx/counter.capytest   # run a suite headlessly (CI; exits non-zero on failure)
window test --ui demos/capyx/counter.capyx  # open the interactive Test Bench
```

The headless runner needs Node.js on `PATH`; the `--ui` bench runs in the
webview and does not. See [man-2026-0008-capyx-testing.md](man-2026-0008-capyx-testing.md) for the
`.capytest` format and the bench walkthrough.

### `--version` / `-v`

Print the version string and exit.

```bash
$ window --version
1.4.0
```

### `--init [dir]`

Scaffold a new project in the given directory (default: current directory).

```bash
window --init myapp
```

Creates:
```
myapp/
├── window.yaml          # template config with all fields documented
└── static/
    └── index.html       # starter HTML page
```

### `--mac-app [config]` (macOS only)

Build a self-contained `.app` bundle.

```bash
window --mac-app window.yaml
```

Reads the `mac_app:` section of the config and produces `<title>.app/` in the current directory. The bundle contains:
- The running `window` binary (no recompile needed)
- `window.yaml` and all files/dirs listed in `mac_app.files` / `mac_app.dirs`
- Any extra binaries (e.g. `python3`) from `mac_app.extra_binaries`
- An optional `.icns` icon
- `Info.plist` with bundle metadata
- A `launch` shell script that sets `$PATH` and environment variables

```yaml
mac_app:
  icon: icon.icns
  extra_binaries:
    - python3
  files:
    - ./static
    - ./window.yaml
  dirs:
    - ./assets
  env:
    MY_API_KEY: "secret"
```

## Environment variables

| Variable | Effect |
|----------|--------|
| `DEBUG=1` | Enable Go HTTP request logging to stdout; print the generated app directory to stderr |
| `WINDOW_OUT_DIR=<dir>` | When compiling a `.capyx` / `.htmlx` / `.window` / `.cs` source, write the generated `window.yaml` + `static/*` into `<dir>/<source-name>/` (a persistent, inspectable location) instead of an ephemeral temp dir. Handy for debugging the compiler output. |
| `DEV_MODE=1` | Server mode only: start the HTTP server but do not open a window. Prints `window: serving http://127.0.0.1:<port>` on stderr once the port is bound |
| `WINDOW_PORT=<n>` | Use a specific port for the local HTTP server. Unset: the OS picks one when the server binds. A port in use exits 1 with the bind error |

The window's own server binds its port once and keeps it. The window navigates to that exact port, so no
other local program can step in between choosing a port and using it:

```text
 $ DEV_MODE=1 window demos/hello/window.yaml
 window: serving http://127.0.0.1:53817        ◀── stderr; the port is already held

 $ DEV_MODE=1 WINDOW_PORT=8080 window app.yaml   (8080 taken)
 window: listen tcp :8080: bind: address already in use      ◀── exit 1
```
| `WINDOW_SOCK_PATH` | Set by Go; read by backend subprocesses |
| `WINDOW_CONTROL_SOCK_PATH` | Set by Go; read by controlled-mode subprocesses |

## Errors

Fatal errors are **always** printed to stderr as `window: <message>`, and the process exits with
status 1. Examples are a missing `window.yaml`, a port already in use, a bad `static_dirs` entry, or a
compile error in a `.capyx` / `.htmlx` file. `DEBUG=1` only adds the informational logs. It is not
needed to see why the app stopped.

```text
 $ window ./missing.yaml
 window: open ./missing.yaml: no such file or directory      ◀── stderr, exit 1
```

## Exit behaviour

| Event | What is stopped | Exit status |
|---|---|---|
| The user closes the window | backend + `proxy_command` process groups | 0 |
| SIGINT (Ctrl-C) | same | 130 |
| SIGTERM | same | 143 |
| Fatal error | same | 1 |
| Controlled mode: the controller exits | all windows | the controller's status (1 if killed) |
| Proxy mode: `proxy_command` exits | the window | 0 |

```text
 exit path ─▶ cleanup (runs once) ─▶ SIGTERM each child's process group
                                     └─ 3 s grace ─▶ SIGKILL group   (Windows: taskkill /T /F)
                                     └─ remove socket files
```

Children run in their own process group, so grandchildren such as a dev server started by
`sh -c "npm run dev"` are stopped too.

---

## Project Goals and Roadmap Alignment

Alignment is **pending**: the project goals and roadmap are draft and not yet approved. The mapping below is a candidate and is recorded in front matter once both are approved (owner: Olivier, due 2026-12-19).

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| pending: [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md) (draft rev 1) | pending: [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md) (draft rev 1) | whole document | documents: Users need the exact commands and flags the `window` binary accepts | none (pre-standard document) | review on approval of the goals and roadmap |

## Use-Case Alignment

Alignment is **pending**: the canonical use cases are draft and not yet approved (owner: Olivier, due 2026-12-19).

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| pending: [USECASE-2026-0001](../use-cases/usecase-2026-0001-run-an-html-app-from-window-yaml.md) (draft rev 1) | to be mapped | whole document | documents: the canonical journey for `--init` and running an app | gap: use case not yet approved |
| pending: [USECASE-2026-0005](../use-cases/usecase-2026-0005-package-a-macos-app-bundle.md) (draft rev 1) | to be mapped | whole document | documents: the canonical journey for `--mac-app` | gap: use case not yet approved |

## Related Documents

- [MAN-2026-0002](man-2026-0002-window-yaml-reference.md): the configuration file most commands load.
- [MAN-2026-0001](man-2026-0001-authoring-formats.md): the source formats the CLI dispatches by extension.
- [MAN-2026-0008](man-2026-0008-capyx-testing.md): the `window test` workflow in depth.
- [USECASE-2026-0001](../use-cases/usecase-2026-0001-run-an-html-app-from-window-yaml.md): the canonical journey for `--init` and running an app.
- [USECASE-2026-0005](../use-cases/usecase-2026-0005-package-a-macos-app-bundle.md): the canonical journey for `--mac-app`.
- [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md): the draft project goals this document will be aligned to.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): the draft roadmap this document will be aligned to.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-05-29 | Olivier | Initial document, created as `docs/cli.md` before the documentation standard was adopted. |
| 2 | 2026-11-19 | Claude (agent, for Olivier) | Migrated to the documentation standard (revision 9): assigned MAN-2026-0003, moved to `docs/manuals/man-2026-0003-cli-reference.md`, added front matter, visible header, summary, alignment tables, related documents and this history. Body content unchanged apart from rewritten relative links. |
| 3 | 2026-12-07 | Claude (agent, for Olivier) | PROP-2026-0003: added "Errors" (fatal errors always on stderr, API-05); "Exit behaviour" now covers signals, exit statuses and process-tree shutdown. |
| 4 | 2026-12-07 | Claude (agent, for Olivier) | Version example updated to 1.3.0 (REL-1.3.0). |
| 5 | 2026-12-07 | Claude (agent, for Olivier) | PROP-2026-0005: `DEV_MODE` prints the bound URL; `WINDOW_PORT` unset/in-use behaviour; bind-once note. |
| 6 | 2026-12-07 | Claude (agent, for Olivier) | Version example updated to 1.3.1 (REL-1.3.1). |
| 7 | 2026-12-07 | Claude (agent, for Olivier) | Version example updated to 1.4.0 (REL-1.4.0). |
