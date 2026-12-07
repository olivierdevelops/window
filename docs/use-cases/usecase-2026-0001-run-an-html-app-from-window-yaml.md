---
document_id: USECASE-2026-0001
title: Run an HTML app from window.yaml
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
  - window-cli
  - config-loader
  - static-http-server
  - webview-adapter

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

scope: "The journey of scaffolding, editing and running a plain HTML/CSS/JS desktop app with `window --init` and `window window.yaml` in the default server mode, including js_inject, the url mode alternate path, and configuration error paths."
reason: "Running a static HTML app from one config file is the entry journey every other workflow builds on; it needs one canonical behavioural definition that proposals, tests, demos and manuals can reference by scenario ID."

related_documents:
  - MAN-2026-0002
  - MAN-2026-0003
  - DEMO-2026-0001
  - ARCH-2026-0001
  - GOALS-2026-0001
  - ROADMAP-2026-0001
  - USECASE-2026-0002
  - USECASE-2026-0005
supersedes: null
superseded_by: null

actors:
  - app-author
supported_surfaces:
  - cli
  - ui
availability: supported
version_applicability: "1.2.0 and later"

strategic_alignment:
  status: pending
  reason: "Project goals GOALS-2026-0001 and roadmap ROADMAP-2026-0001 are draft and not yet approved; mappings are recorded once they are."
  owner: Olivier
  resolution_due: 2026-12-19

tags:
  - window-yaml
  - server-mode
  - scaffold
  - js-inject

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---

# Run an HTML app from window.yaml

> **Status:** Draft
> **Created:** 2026-11-19
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** window-cli, config-loader, static-http-server, webview-adapter

## Purpose — Why and When to Use This Workflow

An **app author** who has (or wants to write) a frontend in plain HTML/CSS/JS wants it to open as a native
desktop window without a build toolchain. Success means: one `window.yaml`, one `static/` folder, one
command, and a native window showing the page.

Use this workflow when the UI is plain HTML. Use a different one when:

| You want… | Use instead |
|---|---|
| server-side logic in Python/Node/any language, or a WASM module | [USECASE-2026-0002](usecase-2026-0002-connect-an-any-language-backend.md) |
| a single-file reactive app with no hand-written HTML wiring | [USECASE-2026-0003](usecase-2026-0003-author-and-run-a-capyx-app.md) |
| to ship the result as a double-clickable macOS app | [USECASE-2026-0005](usecase-2026-0005-package-a-macos-app-bundle.md) |

```text
  author                         window binary                         OS
  ──────                         ─────────────                         ──
  window --init myapp  ───────►  writes window.yaml + static/index.html
  edit static/*        ───────►  (nothing; plain files)
  window window.yaml   ───────►  parse YAML ─► chdir to config dir
                                 pick port ─► start HTTP server (all interfaces)
                                 open webview ─► navigate http://127.0.0.1:<port>  ──► native window
```

## Project Goals and Roadmap Alignment

Alignment is **pending** (see front matter): the goal and roadmap documents are drafts. The candidate
mapping below is recorded for review only and is not an approved baseline.

| Qualified Goal / Revision | Qualified Roadmap Item / Revision | Contribution | Acceptance / Evidence |
|---|---|---|---|
| GOALS-2026-0001 / GOAL-001 (candidate, pending approval) | none | SC-01..SC-03 are the minimal "desktop app from one prebuilt binary, no toolchain" journey. | SC-01 acceptance criteria; `TestCLI_Init_CreatesScaffold`, `TestBinary_ServerMode_HTTP`. |
| GOALS-2026-0001 / GOAL-004 (candidate, pending approval) | ROADMAP-2026-0001 / RM-001 (candidate) | Records that the server binds every interface today (Limitations); RM-001 would restrict it to loopback with a token. | Observed `TCP *:<port> (LISTEN)` on 2026-11-19; no test yet. |

## Availability and Approved Baseline

| Revision | Availability | Applicable Versions / Environments | Approval Record | Proposal / Contract Baseline | Verified Release / Evidence |
|---|---|---|---|---|---|
| 1 | supported (behaviour exists in 1.2.0) | 1.2.0 and later; macOS, Linux, Windows | **Not approved.** Status stays `draft` until a human approves this revision and verified release evidence exists. | No approved proposal; current contract is described in MAN-2026-0002 (config) and MAN-2026-0003 (CLI). | Partial: observations with the installed `window` 1.2.0 binary on macOS, 2026-11-19 (listed per scenario). No release document yet. |

## Actors, Permissions and Preconditions

| Item | Definition |
|---|---|
| Actor | **app-author** — runs `window` from a terminal; owns the project folder. |
| Trigger | The author wants to see an HTML page as a desktop window. |
| Preconditions | `window` binary on `PATH` (`window --version` prints `1.2.0`). macOS: none beyond the binary. Linux: WebKitGTK runtime. Windows: WebView2 runtime. |
| Permissions | Write access to the target folder (scaffold); permission to open a TCP listening port (the server listens on every interface, see Limitations). |
| Authentication | None. The local HTTP server has no authentication. |

## Inputs and Interface Contracts

| Field / Resource | Type / Constraints | Required / Default | Description | Exact CMD / API / IO Definition and Revision |
|---|---|---|---|---|
| `window --init [dir]` (also `-i`, `-init`) | path | optional; default = current dir | Creates `dir/`, writes `window.yaml` and `static/index.html` from embedded templates. **Overwrites existing files without asking.** | MAN-2026-0003 rev 2; source `appio/cli.go` |
| `window [config]` / `window run\|open\|start [config]` | path, extension selects loader (`.yaml`, `.json`, `.window`, `.htmlx`, `.capyx`, `.capytest`, `.cs`; anything else = view the file) | optional; default `./window.yaml` | Loads config, `chdir`s to the config's directory, runs the configured mode. | MAN-2026-0003 rev 2; `appio/cli.go`, `appio/config_loader.go` |
| `title` | string | optional; empty | Window title. | MAN-2026-0002 rev 2; `domain/config.go` |
| `size.width` / `size.height` | int | optional; default 800×800 | Window size. | MAN-2026-0002; `orchestrator/features/make_windowing.go` |
| `entry_path` | path relative to config dir | optional | File served at `/`. | MAN-2026-0002 |
| `static_dirs` | map URL prefix → directory | optional | Each directory must exist, otherwise the process exits before a window opens. | MAN-2026-0002; `infra/http_server.go` `BuildStaticMux` |
| `files` | map URL path → file | optional | Single-file routes. | MAN-2026-0002 |
| `js_inject` | list of script URLs | optional | Each URL is added as a `<script src>` on every page load. | MAN-2026-0002; `orchestrator/usecases/make_init_window.go` |
| `mode` | `""` (server, default) or `url` for this use case | optional | `url` navigates to `url` directly, with no local server. | MAN-2026-0002 |
| `url` | URL | required when `mode: url` | Page to open. | MAN-2026-0002 |
| `debug_mode` | bool | optional; false | Enables webview developer tools. | MAN-2026-0002 |
| `WINDOW_PORT` (IO) | env var, integer | optional; OS-chosen free port | Fixes the HTTP port. | `infra/http_server.go` `ResolvePort` |
| `DEV_MODE=1` (IO) | env var | optional | Serves over HTTP but never opens a window (used by integration tests). | `orchestrator/usecases/make_run_server_mode.go` |
| `DEBUG=1` (IO) | env var | optional | Without it, **all log output, including fatal error messages, is discarded**. | `appio/cli.go` (`noLog`) |

No approved proposal with typed command/I-O field tables exists for these surfaces yet; that is a
documentation gap tracked under ROADMAP-2026-0001 / RM-005 (candidate).

## Scenario Catalogue

| Scenario ID | Name / Kind | Trigger / Preconditions | Expected Outcome | Acceptance Criteria | Planned Tests / Evidence |
|---|---|---|---|---|---|
| SC-01 | Scaffold, edit and run / normal | Empty or new folder | Native window shows `static/index.html` | `window --init d` exits 0 with no output and creates exactly `d/window.yaml` and `d/static/index.html`; `window d/window.yaml` opens a window whose page is served from `http://127.0.0.1:<port>/` | `TestCLI_Init_CreatesScaffold`, `TestBinary_ServerMode_HTTP`, `TestRunServerMode_NavigatesToLocalHost` (integration_test.go, orchestrator/usecases/make_run_modes_test.go); observed 2026-11-19 |
| SC-02 | Add a CDN library with `js_inject` / alternate | SC-01 done; network access | Library global available in page | Each listed URL is injected as a script on every page load, in list order | `TestMakeInitWindow_JSInjectLoop` (orchestrator/usecases/make_init_window_test.go); demo `demos/dashboard` |
| SC-03 | Open a fixed URL (`mode: url`) / alternate | Config with `mode: url` and `url:` | Window navigates straight to the URL, no local server | No TCP listener is opened; window shows the URL | `TestRunURLMode_NavigatesToConfigURL` |
| SC-04 | Config missing or unreadable / error | Path does not exist or YAML is invalid | Process exits 1 before any window | Exit status 1; with `DEBUG=1` stderr shows `open <path>: no such file or directory` (or the YAML parse error); **without `DEBUG=1` nothing is printed** | `TestLoadApp_NotFound` (appio/config_loader_test.go); observed 2026-11-19 |
| SC-05 | A `static_dirs` folder is missing / error | Config points at a non-existent directory | Process exits 1 before any window | Exit 1; with `DEBUG=1`: `stat ./missingdir/: no such file or directory` | No automated test yet; observed 2026-11-19 |
| SC-06 | Re-run `--init` on an existing project / boundary | Folder already contains edited files | Files are replaced with templates | `window.yaml` and `static/index.html` are overwritten silently, exit 0 | No automated test yet; observed 2026-11-19 |
| SC-07 | Headless serve on a fixed port / alternate (development) | `DEV_MODE=1 WINDOW_PORT=<n>` | HTTP server runs, no window | `GET /` returns 200 with the entry page; unknown static file returns 404 | `TestDemo_Hello_ServesHTML`, `TestDemo_Hello_StaticDir_NotFoundFor404`; observed 2026-11-19 |

## SC-01 — Normal User Journey

| Step | Actor / Surface | Exact User Action / Input | System Response / Visible State | Next Step / Side Effects |
|---|---|---|---|---|
| 1 | author / CLI | `window --init myapp` | No output. Exit 0. Creates `myapp/window.yaml` (commented template, `title: "My App"`, `entry_path: "./static/index.html"`, `static_dirs: {"/static": ./static/}`) and `myapp/static/index.html` (empty HTML5 skeleton). | Files written with mode 0666 (before umask). |
| 2 | author / editor | Edit `myapp/static/index.html` (and add CSS/JS under `static/`) | n/a | Assets are reachable under `/static/…`. |
| 3 | author / CLI | `cd myapp && window` (or `window myapp/window.yaml`) | Config parsed; process `chdir`s to `myapp/`; free port chosen; HTTP server starts; native window opens titled "My App", 800×800. | Server listens on `*:<port>` for the process lifetime. |
| 4 | author / UI | Look at the window | Page from `entry_path` is rendered; relative links to `/static/…` load. `console.*` is forwarded to the Go log (visible only with `DEBUG=1`). | — |
| 5 | author / UI | Close the window | Webview destroyed; process exits. | Port released. |

```text
 [no project] --window --init--> [scaffolded] --edit--> [edited]
                                                           |
                                              window window.yaml
                                                           v
            +---------- YAML error / missing dir (SC-04, SC-05) -- exit 1, silent unless DEBUG=1
            |                                              |
            v                                              v
       [stopped] <------------- close window ------- [window open @ 127.0.0.1:<port>]
```

### CLI / API / UI and Other Surface Workflows

```text
$ window --init myapp
$ echo $?
0
$ find myapp
myapp
myapp/static
myapp/static/index.html
myapp/window.yaml
$ cd myapp && window
```

```text
+-- My App ------------------------------------------------ [-][o][x] +
|                                                                      |
|   (contents of static/index.html, rendered by the system webview)    |
|                                                                      |
+----------------------------------------------------------------------+
   loaded from http://127.0.0.1:<port>/   (server also reachable on LAN)
```

## Alternate, Error, Cancellation and Recovery Scenarios

### SC-02 — Add a CDN library with `js_inject`

| Step | Actor / Surface | Exact User Action / Input | System Response / Visible State | Next Step / Side Effects |
|---|---|---|---|---|
| 1 | author / editor | Add `js_inject: ["https://cdn.jsdelivr.net/npm/chart.js"]` to `window.yaml` | n/a | — |
| 2 | author / CLI | `window window.yaml` | On every page load a `<script src=…>` is appended to `<head>`, in list order. | Requires network; injected scripts run with the same rights as the page, including any `NATIVE.*` APIs (see Limitations). |
| 3 | author / UI | Use the library global (e.g. `Chart`) after it loads | Library works. | Scripts load asynchronously; code must wait for load. |

### SC-03 — Open a fixed URL

```yaml
title: "Docs"
mode: url
url: "https://example.com"
```

`window window.yaml` opens a window navigated to the URL. No HTTP server is started. `backend.js`,
`logFromJS`, `js_inject` and any `native_features` are still installed by `initWindow`, so the **remote
page** receives them (see Limitations).

### SC-04 — Config missing or invalid

```text
$ window nope.yaml ; echo "exit=$?"
exit=1
$ DEBUG=1 window nope.yaml ; echo "exit=$?"
2026/11/19 12:15:21 open /…/nope.yaml: no such file or directory
exit=1
```

Recovery: fix the path or YAML; re-run with `DEBUG=1` to see the reason.

### SC-05 — A `static_dirs` folder is missing

```text
$ DEBUG=1 window baddir.yaml ; echo "exit=$?"
2026/11/19 12:15:21 stat ./missingdir/: no such file or directory
exit=1
```

The check runs while the HTTP mux is built, before the window opens. Paths resolve against the config's
directory because the loader `chdir`s there first.

### SC-06 — Re-running `--init` over an existing project

`window --init myapp` on a folder whose `static/index.html` contained `<h1>mine</h1>` replaced it with the
template skeleton and replaced `window.yaml` too, printing nothing and exiting 0 (observed 2026-11-19).
Recovery: restore from version control. There is no confirmation or `--force` flag.

### SC-07 — Headless serve on a fixed port

```text
$ DEV_MODE=1 WINDOW_PORT=47811 window demos/hello/window.yaml &
$ curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:47811/
200
$ curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:47811/static/nope.css
404
$ lsof -nP -iTCP:47811 -sTCP:LISTEN | tail -1
window  44090 …  TCP *:47811 (LISTEN)
```

Cancellation: stop the process (Ctrl-C / `kill`); there is no window to close.

## Outputs, Postconditions and Side Effects

| Output / Effect | Detail |
|---|---|
| Files | `--init` writes `window.yaml` and `static/index.html` (overwriting). Running writes nothing. |
| Working directory | The process `chdir`s to the config's directory (`appio/config_loader.go`). |
| Network | An HTTP listener on `:<port>`: **all interfaces**, no auth, for the process lifetime (server mode). |
| Window | One native webview window; closing it ends the process. |
| Logs | Discarded unless `DEBUG=1`. |

## Non-Goals, Constraints and Compatibility

- Non-goals: bundling/minifying frontend code, hot reload, multi-window (see controlled mode, not yet
  documented as a use case), app packaging (USECASE-2026-0005).
- **Limitations** (observed in 1.2.0):
  - The HTTP server binds every interface (`*:<port>`), so other machines on the network can fetch the
    app's files. Candidate fix: ROADMAP-2026-0001 / RM-001.
  - `native_features` and `backend.js` are bound to whatever page the window shows, including remote
    pages in `url` mode and CDN scripts from `js_inject`. Candidate fix: ROADMAP-2026-0001 / RM-002.
  - Error messages are suppressed unless `DEBUG=1`.
  - `--init` overwrites without confirmation.
- Compatibility: rendering engine differs per OS (WebKit on macOS, WebKitGTK on Linux, WebView2 on
  Windows); pages must not assume one engine.

## Acceptance, Tests and Verification

| Scenario ID | Behavior / Acceptance Criterion | Test / Validation Document | Result / Version / Evidence | Demo / Manual |
|---|---|---|---|---|
| SC-01 | Scaffold creates two files; server mode navigates to `127.0.0.1:<port>` | `TestCLI_Init_CreatesScaffold`, `TestBinary_ServerMode_HTTP`, `TestRunServerMode_*` | Not executed in this revision (source build currently fails: `go.mod` replace target `../capylang-claude` has no `go.mod`). Manual observation PASS with installed 1.2.0 binary, 2026-11-19. | DEMO-2026-0001 (`demos/hello`); MAN-2026-0002 |
| SC-02 | Each `js_inject` URL injected | `TestMakeInitWindow_JSInjectLoop` | Not executed in this revision | `demos/dashboard`; MAN-2026-0002 |
| SC-03 | `mode: url` navigates without server | `TestRunURLMode_NavigatesToConfigURL`, `TestRunURLMode_CallsInitWindow` | Not executed in this revision | MAN-2026-0002 |
| SC-04 | Missing config exits 1 | `TestLoadApp_NotFound` | Manual observation PASS 2026-11-19 | MAN-2026-0003 |
| SC-05 | Missing static dir exits 1 before window | no automated test yet | Manual observation PASS 2026-11-19 | MAN-2026-0002 |
| SC-06 | `--init` overwrites silently | no automated test yet | Manual observation 2026-11-19 (behaviour confirmed) | MAN-2026-0003 |
| SC-07 | Headless serve returns 200 / 404 | `TestDemo_Hello_ServesHTML`, `TestDemo_Hello_StaticDir_NotFoundFor404` | Manual observation PASS 2026-11-19 | DEMO-2026-0001 |

## Delivery and Change Traceability

| Scenario IDs | Proposal / Revision / Local UC IDs | Plan / Tasks | Source / Contract IDs | Release / Update IDs | Behavior Delta / Remaining Gaps |
|---|---|---|---|---|---|
| SC-01..SC-07 | none (pre-standard behaviour) | none | `appio/cli.go`, `appio/config_loader.go`, `orchestrator/usecases/make_run_server_mode.go`, `make_run_url_mode.go`, `make_init_window.go`, `infra/http_server.go` | Shipped before the standard was adopted (1.2.0); no `REL-` document | Typed CLI/config field tables in an approved proposal; tests for SC-05/SC-06; RM-001/RM-002 candidate changes. |

## Related Use Cases and Reading Order

1. **This document** — the entry journey.
2. [USECASE-2026-0002](usecase-2026-0002-connect-an-any-language-backend.md) — adds a backend to the same app.
3. [USECASE-2026-0003](usecase-2026-0003-author-and-run-a-capyx-app.md) — generates the same `window.yaml` + `static/` from one `.capyx` file.
4. [USECASE-2026-0005](usecase-2026-0005-package-a-macos-app-bundle.md) — ships the app.

## Related Documents

| Document | Relevance |
|---|---|
| [MAN-2026-0002 window.yaml reference](../manuals/man-2026-0002-window-yaml-reference.md) | Field-by-field config contract used in every scenario. |
| [MAN-2026-0003 CLI reference](../manuals/man-2026-0003-cli-reference.md) | `--init`, `run`, default config path and environment variables. |
| [DEMO-2026-0001 demo catalogue](../demos/demo-2026-0001-demo-catalogue.md) | `demos/hello` and `demos/dashboard` exercise SC-01 and SC-02. |
| [ARCH-2026-0001 package architecture](../architecture/system-overview/arch-2026-0001-package-architecture.md) | Explains the CLI → orchestrator → run-mode path traced here. |
| GOALS-2026-0001 / ROADMAP-2026-0001 | Draft goal (GOAL-001, GOAL-004) and candidate items (RM-001, RM-002, RM-005) referenced in alignment and limitations. |

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-11-19 | Claude (agent, for Olivier) | Initial draft, grounded in `appio/`, `orchestrator/usecases/`, `infra/http_server.go` and observations with the installed `window` 1.2.0 binary. |
