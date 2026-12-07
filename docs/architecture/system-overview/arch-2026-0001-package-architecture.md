---
document_id: ARCH-2026-0001
title: "Architecture"
document_type: architecture
status: active

created_date: 2026-05-29
last_updated: 2026-12-07
document_revision: 3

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
  - backend-socket-bridge
  - native-features
  - wasm-runtime
  - controlled-mode
  - webview-adapter

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows

audience:
  - contributors
  - maintainers

scope: "How the `window` binary is structured: the VHCO package layers (domain, features, infra, orchestrator, appio), what each package owns, which imports are allowed, and how a run mode is wired from config to webview."

reason: "Contributors need one place that explains where code goes and which package may import which, so changes keep the closed-world layering intact."

related_documents:
  - STD-2026-0003
  - MAN-2026-0003
  - API-2026-0001
  - API-2026-0004
  - PROP-2026-0002
  - PROP-2026-0004
  - PROP-2026-0005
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
  - architecture
  - vhco
  - packages

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---
# Architecture

> **Status:** Active
> **Created:** 2026-05-29
> **Last Updated:** 2026-12-07
> **Affected Versions:** 1.2.0 and later (this revision describes 1.3.1)
> **Owner:** Olivier
> **Affected Components:** window-cli, config-loader, static-http-server, backend-socket-bridge, native-features, wasm-runtime, controlled-mode, webview-adapter
> **Document ID:** ARCH-2026-0001 (revision 3)

## Summary

How the `window` binary is structured: the VHCO package layers (domain, features, infra, orchestrator, appio), what each package owns, which imports are allowed, and how a run mode is wired from config to webview.

`webview_gui` follows the **VHCO** (Vertical Hierarchy, Closed-world Operations) pattern. Every package has a single, fixed responsibility and may only import packages *below* it in the hierarchy.

```text
main.go
  ├── appio/               ← CLI, config loading, source-format dispatch
  └── orchestrator/        ← wiring: builds features, runs use cases
        ├── app.go         ← Run(cfg): cleanup + signals, dispatch by mode
        ├── features/      ← factory functions (make_*.go) → feature structs
        └── usecases/      ← run modes, init window, window events, cleanup
              uses ↓
  features/                ← capability shapes (structs of functions)
  domain/                  ← pure data types, no logic
  infra/                   ← OS / library implementations, no domain logic
        ├── native/        ← fs, os, dialogs (native capabilities)
        └── wasm/          ← wazero runtime for `mode: wasm` backends
  assets/                  ← embedded JS, Capy libraries, templates
```

```text
 third-party dependencies, and the only package that imports each
 ────────────────────────────────────────────────────────────────
 webview_go (CGo)                    → infra/webview_adapter.go, window_close_hook.go
 capy/rust/gobind (wasm on wazero)   → infra/capy_codegen.go
 wazero                              → infra/wasm/
 fsnotify, zenity                    → infra/native/
```

## Layer rules

| Layer | May import | Must not import |
|-------|-----------|-----------------|
| `main` | `appio`, `orchestrator` | everything else |
| `appio` | `domain`, `infra`, `assets` | `features`, `orchestrator` |
| `orchestrator` | everything below | — |
| `features` | `domain`, `net/http` | `infra`, `orchestrator` |
| `infra` | `domain`, stdlib, third-party | `features`, `orchestrator`, `appio` |
| `domain` | stdlib only | everything above |

Observed with `go list -f '{{.Imports}}'` on 2026-12-07: every package keeps these rules.
`orchestrator/usecases` imports `orchestrator/features`, a sibling inside the same layer.

## Package tour

### `domain/`
Pure value types shared across the whole app. No business logic.

| File | Contents |
|------|----------|
| `config.go` | `AppConfig`, `WindowSize`, `RunMode` constants, `NativeFeature` constants, `MacAppConfig` |
| `message.go` | `Message` — the NDJSON envelope of the backend socket protocol (`id`, `function`, `data`, `done`, `type`, `code`) |
| `window_event.go` | Window event names (`window:ready`, `…:close_requested`, …), `IsPageLifecycleEvent` |

### `features/`
Each file defines a **capability struct**: a struct whose fields are function values. No implementations live here; the orchestrator wires them in.

| File | Struct | Capabilities |
|------|--------|-------------|
| `windowing.go` | `Windowing` | `New`, `Destroy`, `Navigate`, `Eval`, `Bind`, `Init`, `Run`, `SetTitle`, `SendEvent`, `InterceptClose`, `Close` |
| `backend.go` | `BackendBridge` | `Start`, `HandleRequest`, `OnServerPush`, `Notify`, `Close` |
| `serving.go` | `StaticServer` | `BuildMux`, `Listen` (binds, returns the bound port), `ResolvePort`, `WaitForServer` |
| `window_events.go` | `WindowEventSink` | `Notify(name, windowID, data)`, `AskClose(windowID, answer) → forget` |
| `controlled.go` | `ControlledMode`, `WindowCommandExecutor` | `StartManagementSocket`, `Events`; executor: `CreateWindow`, `DestroyWindow`, `NavigateWindow`, `EvalWindow` |
| `native_fs.go` | `NativeFS` | `ReadFile`, `WriteFile`, `ReadDir`, `WatchFile` |
| `native_os.go` | `NativeOS` | `Exec`, `GetEnv`, `Platform`, `OSInfo` |
| `native_dialogs.go` | `NativeDialogs` | `OpenFile`, `SaveFile`, `ShowMessage` |
| `native_canvas.go` | `NativeCanvas` | `DrawRect`, `DrawText`, `Clear`, `Flush` |

`WindowHandle` is defined as `type WindowHandle = any`. The concrete type (`*infra.WebviewHandle`) is only known to orchestrator code, which type-asserts when needed.

### `infra/`
Concrete implementations. Each file is independent and has no domain logic.

**Window and transport**

| File | Provides |
|------|----------|
| `webview_adapter.go` | `WebviewHandle` and thin wrappers around `webview_go`. `Eval`/`SendEvent` go through `Dispatch` to the UI thread (INC-2026-0001); bound Go functions recover from panics and return them as errors |
| `window_close_hook.go` (darwin, linux, windows) + `window_close_hook.h` | `InstallCloseHook`, `CloseWebviewWindow` — intercept the native close button and call back into Go on the UI thread |
| `window_close_hook_darwin.m` / `_linux.c` / `_windows.c` | the native hooks: `windowShouldClose:` (Cocoa), `delete-event` (GTK), a `WM_CLOSE` window subclass (Win32) |
| `window_close_hook_other.go` | the same names, returning "unsupported" elsewhere |
| `socket_server.go` | `SocketServer`, `StartSocketServer` — NDJSON over a Unix socket (`AF_UNIX` under `%TEMP%` on Windows) to the backend process; one ordered, unbounded reply queue per request; pending calls fail with `backend disconnected` |
| `control_socket.go` | `ControlSocket`, `StartControlSocket` — controlled-mode commands; replies go to the sending connection, events to the newest |
| `http_server.go` | `BuildStaticMux`, `ListenAndServe` (binds before returning; PROP-2026-0005), `ResolvePort`, `WaitForServer`, `GetFreePort` (proxy `$PORT` only) |
| `handlers.go` | `HandlerRegistry`, `BuiltinHandlers` — in-process `BACKEND.call` handlers when there is no backend script (`echo`, `time`, `uuid`, `random`, `math`, `sysinfo`, `reverse`, `store.*`, `http.get`) |
| `log.go` | `LogMiddleware` — HTTP request logging |

**Processes and packaging**

| File | Provides |
|------|----------|
| `proc.go` | `GetRunScriptCMD` (starts scripts in their own process group), `WriterWrapper` |
| `proc_unix.go` / `proc_windows.go` | `StopProcessTree` — SIGTERM to the group, SIGKILL after the grace period / `taskkill /T /F` |
| `mac_app.go` (darwin) / `mac_app_stub.go` | `BuildMacApp` — `.app` bundle builder / "macOS only" stub |
| `cert.go` | `EnsureLocalCert`, `TrustCert`, `CopyFile`, `CopyDir` |
| `renderer.go` | `StringToHTML`, `RenderToHTML` — Markdown → HTML |

**Authoring-format compilers**

| File | Provides |
|------|----------|
| `capy_codegen.go` | `GenerateCapyApp`, `NewCapyLibrary`, `CapyOutputFile` — `.window` / `.htmlx` / `.cs` through a Capy library on the Rust engine (PROP-2026-0004) |
| `htmlx_components.go` | `RewriteHTMLXComponents` — `<component>` → Capy `define` blocks |
| `htmlx_controlflow.go` | `ExpandControlFlow` — compile-time `{#for}/{#if}/{#match}` |
| `capyx.go` | `CompileCapyx` — `.capyx` → `window.yaml` + `static/index.html` |
| `capyx_template.go`, `capyx_expr.go`, `capyx_emit.go` | `.capyx` template parser, expression rewriting (scopes, `${…}`), JS/CSS emission |
| `capytest.go` | `ParseCapyTest` — `.capytest` suites |
| `capytest_run.go` | `RunCapyTest` — runs a suite headlessly under `node` with the DOM shim and test kit |

**Subpackages**

| File | Provides |
|------|----------|
| `native/fs.go` | `ReadFile`, `WriteFile`, `ReadDir`, `WatchFile` (fsnotify) |
| `native/os.go` | `ExecCommand`, `GetEnv`, `Platform`, `GetOSInfo` |
| `native/dialogs.go` | `OpenFile`, `SaveFile`, `ShowMessage` (zenity) |
| `wasm/runtime.go` | `Runtime`, `Load` — wazero loader and `Handle` dispatcher for `mode: wasm` |

### `orchestrator/`
The only code that knows about both `features` and `infra`. All `make_*.go` files follow one pattern: build a feature struct by closing over infra functions.

```text
orchestrator/
├── app.go                          Run(cfg) — cleanup, signal watch, dispatch by mode
├── features/
│   ├── make_windowing.go           MakeWindowing()           (+ trustScript)
│   ├── make_backend_bridge.go      MakeBackendBridge()
│   ├── make_static_server.go       MakeStaticServer()
│   ├── make_controlled_mode.go     MakeControlledMode()
│   ├── make_window_event_sinks.go  MakeBackendEventSink(), MakePageEventSink()
│   ├── make_native_fs.go           MakeNativeFS()
│   ├── make_native_os.go           MakeNativeOS()
│   ├── make_native_dialogs.go      MakeNativeDialogs()
│   ├── make_native_canvas.go       MakeNativeCanvas(win, h)
│   └── window_size.go              windowDimensions — per-side 800 px defaults
└── usecases/
    ├── make_cleanup.go             Cleanup, MakeCleanup, MakeWatchSignals, fatal
    ├── make_init_window.go         MakeInitWindow(win, bridge) → init fn
    ├── make_window_events.go       MakeWireWindowEvents — close state machine
    ├── make_run_server_mode.go     MakeRunServerMode(…)
    ├── make_run_url_mode.go        MakeRunURLMode(…)
    ├── make_run_proxy_mode.go      MakeRunProxyMode(…)
    ├── make_run_browser_mode.go    MakeRunBrowserMode(…)
    ├── make_run_controlled_mode.go MakeRunControlledMode(…)
    └── make_run_wasm_mode.go       MakeRunWASMMode(…)
```

```text
 Run(cfg)
   ├─ win, srv, bridge, ctrl := Make*()
   ├─ cleanup := MakeCleanup(); cleanup.Add(bridge.Close)
   ├─ MakeWatchSignals(cleanup)          SIGINT → 130, SIGTERM → 143
   ├─ initWindow := MakeInitWindow(win, bridge)
   └─ switch cfg.Mode
        browser → MakeRunBrowserMode     proxy → MakeRunProxyMode
        url     → MakeRunURLMode         controlled → MakeRunControlledMode
        wasm    → MakeRunWASMMode        default → MakeRunServerMode
```

### `appio/`
CLI argument handling and config loading. Talks to `infra` for `BuildMacApp` and the compilers, and to `domain` for `AppConfig`.

| File | Responsibility |
|------|---------------|
| `cli.go` | `ParseCLI()` — `--version`, `--init`, `--mac-app`, `test`; dispatches `.htmlx`, `.window`, `.capyx`, `.cs` to the compilers; fatal errors always on stderr |
| `config_loader.go` | `LoadApp()`, `LoadAppForContentView()` |

### `assets/`
All embedded static files. `embed.go` declares a Go variable for each.

| Asset | Used by |
|-------|---------|
| `backend.js` | Injected into every window: `BACKEND.call` / `onEvent`, `console` forwarding |
| `window_events.js` | `window_events: true`: `WINDOW.close()`, page-side close question |
| `browser.js` | Browser mode — shadow-DOM overlay template |
| `window.capy` | `.window` — declarative app language |
| `htmlx.capy` | `.htmlx` — matched-pair HTML app language |
| `capyscript.capy` | `.cs` — CapyScript → JavaScript |
| `capyx_runtime.js` | `.capyx` — fine-grained signals runtime (`CAPYX.batch`, …) |
| `capyx_dom_shim.js`, `capyx_testkit.js`, `capyx_testbench.js` | `.capytest` — headless DOM, step interpreter, component test bench |
| `native_fs.js`, `native_os.js`, `native_dialogs.js`, `native_canvas.js` | `native_features: [fs, os, dialogs, canvas]` — `window.NATIVE.*` |
| `native_camera.js`, `native_mic.js`, `native_speech.js`, `native_screen.js`, `native_input.js` | `native_features: [camera, mic, speech, screen, input]` — device capabilities |
| `window_default.yaml`, `default_index.html` | Templates written by `--init` |

## Request lifecycle (server mode with a backend)

```text
 page                               Go (UI thread / bridge)                 backend process
 ────                               ───────────────────────                 ───────────────
 BACKEND.call("f", {x:1}, cb)
   id = "backend:result:<uuid>"
   addEventListener(id)             ← listening before the call is sent
   __CALL_BACKEND("f", {x:1}, id) ─▶ HandleRequest ── {"id":…,"function":"f"} ─▶ handler
                                     per-request queue (ordered, unbounded) ◀── reply(s) … done:true
                    ◀─ SendEvent(id, envelope) via Dispatch (UI thread)
   type:"eval" → run code; else cb({data, err}); done → remove listener, resolve
 backend exits ────────────────────▶ every pending id gets {"error":"backend disconnected", done:true}
```

With no `run_backend_script`, `__CALL_BACKEND` is served in-process by `infra.BuiltinHandlers` and
returns the result directly.

## Window lifecycle and close

`window_events: true` (PROP-2026-0002) wires one close state machine per window. Its events go to a
**sink**: the backend, the controller, or the page itself.

```text
                 user clicks ✕
                 (InstallCloseHook)
   ┌──────┐  ───────────────────▶  ┌────────┐  cancel:true      ┌──────┐
   │ open │                        │ asking │ ────────────────▶ │ open │
   └──────┘                        └────────┘                   └──────┘
      │ closeNow()                    │ allow / 5 s timeout / send error
      │ (WINDOW.close, type:"close",  ▼  (forget() drops a late answer)
      │  controller close)       ┌─────────┐   window:closed   ┌───────────────┐
      └────────────────────────▶ │ closing │ ────────────────▶ │ native close  │
                                 └─────────┘   (last event)    │ (UI thread)   │
                                                               └───────────────┘

 sink                      when                         answers close via
 MakeBackendEventSink      run_backend_script set       reply {"cancel": bool}
 MakePageEventSink         no backend                   DOM event preventDefault()
 controlled-mode sink      controlled windows           close_reply command
```

## Shutdown and cleanup

```text
 mode returns ─┐
 fatal(...)  ──┼─▶ cleanup.Run() (once) ─┬─ bridge.Close: conn + listener, StopProcessTree(backend), rm socket
 SIGINT/TERM ──┘                         ├─ proxy_command: StopProcessTree
                                         └─ controlled: controller group, rm control socket
 StopProcessTree: SIGTERM process group ─ 3 s ─▶ SIGKILL group      (Windows: taskkill /T /F)
 exit status: 0 · 1 fatal · 130 SIGINT · 143 SIGTERM · controller's own status in controlled mode
```

## Local server port

Server, proxy and wasm modes bind the window's HTTP port once (PROP-2026-0005). `ResolvePort` returns
`WINDOW_PORT` or 0. `Listen` binds immediately and returns the port it holds, and the window navigates
to exactly that port. `DEV_MODE=1` prints `window: serving http://127.0.0.1:<port>`.

## Authoring-format pipeline

```text
 .window ────────────────────────────────▶ GenerateCapyApp(window.capy)     ┐
 .cs     ────────────────────────────────▶ GenerateCapyApp(capyscript.capy) ├─▶ window.yaml + static/*
 .htmlx  ─▶ RewriteHTMLXComponents ─▶ ExpandControlFlow ─▶ GenerateCapyApp(htmlx.capy) ┘   (temp dir)
 .capyx  ─▶ CompileCapyx (template → expr → emit, inlines capyx_runtime.js) ─────────────▶   │
 .capytest ─▶ ParseCapyTest ─▶ RunCapyTest (node + dom shim + test kit) ─▶ results       LoadApp
```

## Trust script
A JavaScript snippet (`trustScript` in `make_windowing.go`) is injected via `webview.Init()` before every page load. It:
- Polyfills `navigator.clipboard` using `execCommand` (no permission prompts), keeping focus and selection on paste
- Patches `navigator.permissions.query` to return `granted` for clipboard
- Intercepts Ctrl/Cmd+C/V/X and routes them through the clipboard polyfill
- Sets `window.isSecureContext = true`
- Polyfills `crypto.randomUUID` if absent

---

## Project Goals and Roadmap Alignment

Alignment is **pending**: the project goals and roadmap are draft and not yet approved. The mapping below is a candidate and is recorded in front matter once both are approved (owner: Olivier, due 2026-12-19).

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| pending: [GOALS-2026-0001](../../goals/goals-2026-0001-project-goals.md) (draft rev 1) | pending: [ROADMAP-2026-0001](../../roadmaps/roadmap-2026-0001-product-roadmap.md) (draft rev 1) | whole document | documents: Contributors need one place that explains where code goes and which package may import which, so changes keep the closed-world layering intact | none (pre-standard document) | review on approval of the goals and roadmap |

## Use-Case Alignment

Alignment is **pending**: the canonical use cases are draft and not yet approved (owner: Olivier, due 2026-12-19).

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| none identified yet | not applicable | whole document | no canonical use case covers this content yet | gap: see the "Journeys not yet documented" table in the use-case index |

## Related Documents

- [STD-2026-0003](../../standards/std-2026-0003-architecture-rules.md): the draft normative version of the layer import rules described here.
- [MAN-2026-0003](../../manuals/man-2026-0003-cli-reference.md): the CLI entry point that the appio layer implements.
- [API-2026-0001](../../api/api-2026-0001-backend-protocol.md): the backend socket protocol implemented by infra/socket_server.go.
- [API-2026-0004](../../api/api-2026-0004-controlled-mode-protocol.md): the controlled-mode protocol implemented by infra/control_socket.go.
- [PROP-2026-0002](../../proposals/prop-2026-0002-window-lifecycle-events-and-cancellable-close.md): the window lifecycle and close design.
- [PROP-2026-0004](../../proposals/prop-2026-0004-run-capy-on-its-rust-engine.md): Capy on the Rust engine.
- [PROP-2026-0005](../../proposals/prop-2026-0005-bind-the-local-server-port-once.md): bind-once local server.
- [GOALS-2026-0001](../../goals/goals-2026-0001-project-goals.md): the draft project goals this document will be aligned to.
- [ROADMAP-2026-0001](../../roadmaps/roadmap-2026-0001-product-roadmap.md): the draft roadmap this document will be aligned to.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-05-29 | Olivier | Initial document, created as `docs/architecture.md` before the documentation standard was adopted. |
| 2 | 2026-11-19 | Claude (agent, for Olivier) | Migrated to the documentation standard (revision 9): assigned ARCH-2026-0001, moved to `docs/architecture/system-overview/arch-2026-0001-package-architecture.md`, added front matter, visible header, summary, alignment tables, related documents and this history. Body content unchanged apart from rewritten relative links. |
| 3 | 2026-12-07 | Claude (agent, for Olivier) | Brought up to date with 1.3.1: every current file in the package tables (window events, close hooks, process-tree shutdown, compilers, Capy on the Rust engine, device-capability assets), third-party import map, `Run` wiring, and new sections for the request lifecycle, window close state machine, shutdown, local server port and authoring-format pipeline. |
