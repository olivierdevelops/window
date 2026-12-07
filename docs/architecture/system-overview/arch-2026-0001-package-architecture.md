---
document_id: ARCH-2026-0001
title: "Architecture"
document_type: architecture
status: active

created_date: 2026-05-29
last_updated: 2026-11-19
document_revision: 2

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
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** window-cli, config-loader, static-http-server, backend-socket-bridge, native-features, wasm-runtime, controlled-mode, webview-adapter
> **Document ID:** ARCH-2026-0001 (revision 2)

## Summary

How the `window` binary is structured: the VHCO package layers (domain, features, infra, orchestrator, appio), what each package owns, which imports are allowed, and how a run mode is wired from config to webview.

`webview_gui` follows the **VHCO** (Vertical Hierarchy, Closed-world Operations) pattern. Every package has a single, fixed responsibility and may only import packages *below* it in the hierarchy.

```
main.go
  └── appio/           ← CLI + config loading
  └── orchestrator/    ← wiring: builds features, runs use-cases
        ├── features/  ← factory functions (make_*.go)
        └── usecases/  ← run-mode functions (make_run_*.go)
              uses ↓
  └── features/        ← capability shapes (structs of functions)
  └── domain/          ← pure data types, no logic
  └── infra/           ← OS implementations, no domain logic
        ├── native/    ← fs, os, dialogs (native capabilities)
        └── wasm/      ← wazero WASM runtime
  └── assets/          ← embedded JS + YAML templates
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

## Package tour

### `domain/`
Pure value types shared across the whole app. No business logic.

| File | Contents |
|------|----------|
| `config.go` | `AppConfig`, `WindowSize`, `RunMode` constants, `NativeFeature` constants, `MacAppConfig` |
| `message.go` | `Message` — the IPC envelope used by the backend socket protocol |

### `features/`
Each file defines a **capability struct** — a struct whose fields are function values. No implementations live here; the orchestrator wires them in.

| Struct | Capabilities |
|--------|-------------|
| `Windowing` | `New`, `Destroy`, `Navigate`, `Eval`, `Bind`, `Init`, `Run`, `SetTitle`, `SendEvent` |
| `BackendBridge` | `Start`, `HandleRequest`, `OnServerPush`, `Close` |
| `StaticServer` | `BuildMux`, `Listen`, `ResolvePort`, `WaitForServer` |
| `NativeFS` | `ReadFile`, `WriteFile`, `ReadDir`, `WatchFile` |
| `NativeOS` | `Exec`, `GetEnv`, `Platform`, `OSInfo` |
| `NativeDialogs` | `OpenFile`, `SaveFile`, `ShowMessage` |
| `NativeCanvas` | `DrawRect`, `DrawText`, `Clear`, `Flush` |
| `ControlledMode` | `StartManagementSocket` |

`WindowHandle` is defined as `type WindowHandle = any`. The concrete type (`*infra.WebviewHandle`) is only known to orchestrator code, which type-asserts when needed.

### `infra/`
Concrete implementations. Each file is independent and has no domain knowledge.

| File | Provides |
|------|----------|
| `webview_adapter.go` | `WebviewHandle`, thin wrappers around `webview_go` |
| `http_server.go` | `BuildStaticMux`, `ListenAndServe`, `ResolvePort`, `WaitForServer` |
| `socket_server.go` | `SocketServer` — Unix socket IPC with subprocess backends |
| `control_socket.go` | `ControlSocket` — management socket for controlled mode |
| `proc.go` | `GetRunScriptCMD`, `WriterWrapper` — subprocess launching |
| `log.go` | `LogMiddleware` — HTTP request logging |
| `cert.go` | `EnsureLocalCert`, `TrustCert`, `CopyFile`, `CopyDir` |
| `renderer.go` | `StringToHTML`, `RenderToHTML` — Markdown → HTML |
| `htmlx_components.go` | `RewriteHTMLXComponents` — `<component>` → Capy `define` blocks |
| `htmlx_controlflow.go` | `ExpandControlFlow` — compile-time `{#for}/{#if}/{#match}` |
| `capyx*.go` | `.capyx` reactive VHCO compiler |
| `mac_app.go` (darwin) | `BuildMacApp` — `.app` bundle builder |
| `native/fs.go` | `ReadFile`, `WriteFile`, `ReadDir`, `WatchFile` (fsnotify) |
| `native/os.go` | `ExecCommand`, `GetEnv`, `Platform`, `GetOSInfo` |
| `native/dialogs.go` | `OpenFile`, `SaveFile`, `ShowMessage` (zenity) |
| `wasm/runtime.go` | `Runtime` — wazero WASM loader and `Handle` dispatcher |

### `orchestrator/`
The only code that knows about both `features` and `infra`. All `make_*.go` files follow one pattern: build a feature struct by closing over infra functions.

```
orchestrator/
├── app.go                        Run(cfg) — dispatches by mode
├── features/
│   ├── make_windowing.go         MakeWindowing()
│   ├── make_backend_bridge.go    MakeBackendBridge()
│   ├── make_static_server.go     MakeStaticServer()
│   ├── make_controlled_mode.go   MakeControlledMode()
│   ├── make_native_fs.go         MakeNativeFS()
│   ├── make_native_os.go         MakeNativeOS()
│   ├── make_native_dialogs.go    MakeNativeDialogs()
│   └── make_native_canvas.go     MakeNativeCanvas(win, h)
└── usecases/
    ├── make_init_window.go       MakeInitWindow(win, bridge) → init fn
    ├── make_run_server_mode.go   MakeRunServerMode(…)
    ├── make_run_url_mode.go      MakeRunURLMode(…)
    ├── make_run_proxy_mode.go    MakeRunProxyMode(…)
    ├── make_run_browser_mode.go  MakeRunBrowserMode(…)
    ├── make_run_controlled_mode.go MakeRunControlledMode(…)
    └── make_run_wasm_mode.go     MakeRunWASMMode(…)
```

### `appio/`
CLI argument handling and config loading. Talks to `infra` for `BuildMacApp`, talks to `domain` for `AppConfig`.

| File | Responsibility |
|------|---------------|
| `cli.go` | `ParseCLI()` — flags, `--version`, `--init`, `--mac-app`; dispatches `.htmlx`, `.window`, `.capyx`, `.cs` to transpilers |
| `config_loader.go` | `LoadApp()`, `LoadAppForContentView()` |

### `assets/`
All embedded static files. `embed.go` declares Go variables for each asset.

| Asset | Used by |
|-------|---------|
| `htmlx.capy` | `.htmlx` — matched-pair HTML app language |
| `window.capy` | `.window` — declarative app language |
| `capyscript.capy` | `.cs` — CapyScript → JavaScript |
| `capyx_runtime.js` | `.capyx` — fine-grained signals runtime |
| `backend.js` | Injected into every window — provides `BACKEND` class and `console` forwarding |
| `browser.js` | Browser mode — shadow-DOM overlay template |
| `native_fs.js` | `native_features: [fs]` — exposes `window.NATIVE.fs.*` |
| `native_os.js` | `native_features: [os]` — exposes `window.NATIVE.os.*` |
| `native_dialogs.js` | `native_features: [dialogs]` — exposes `window.NATIVE.dialogs.*` |
| `native_canvas.js` | `native_features: [canvas]` — exposes `window.NATIVE.canvas.*` |
| `window_default.yaml` | Template written by `--init` |
| `default_index.html` | Template index written by `--init` |

## Request lifecycle (server mode)

```
User clicks button
  → JS: BACKEND.call("myFunc", {x: 1}, callback)
  → JS calls __CALL_BACKEND("myFunc", {x:1})  [bound by Go]
  → Go: BackendBridge.HandleRequest → writes JSON to Unix socket
  → Backend process reads line, calls handler, writes response
  → Go: reads response, calls win.SendEvent(h, eventID, data)
  → JS: CustomEvent fires on eventID, BACKEND calls callback({data})
```

## Trust script
A JavaScript snippet (`trustScript` in `make_windowing.go`) is injected via `webview.Init()` before every page load. It:
- Polyfills `navigator.clipboard` using `execCommand` (no permission prompts)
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
- [GOALS-2026-0001](../../goals/goals-2026-0001-project-goals.md): the draft project goals this document will be aligned to.
- [ROADMAP-2026-0001](../../roadmaps/roadmap-2026-0001-product-roadmap.md): the draft roadmap this document will be aligned to.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-05-29 | Olivier | Initial document, created as `docs/architecture.md` before the documentation standard was adopted. |
| 2 | 2026-11-19 | Claude (agent, for Olivier) | Migrated to the documentation standard (revision 9): assigned ARCH-2026-0001, moved to `docs/architecture/system-overview/arch-2026-0001-package-architecture.md`, added front matter, visible header, summary, alignment tables, related documents and this history. Body content unchanged apart from rewritten relative links. |
