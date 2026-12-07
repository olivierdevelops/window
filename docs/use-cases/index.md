# How webview_gui Should Be Used — Canonical Use Cases

> **Owner:** Olivier
> **Last Updated:** 2026-11-19
> **Standard:** DOCUMENTATION.md revision 9, §4.31 and §14
> **State:** every use case below is `draft`, awaiting human approval. Availability says what 1.2.0
> already does; a use case becomes `active` only after approval **and** verified release evidence.

This is the central usage catalogue. Each user outcome has exactly one owning `USECASE-YYYY-NNNN` document.
Scenarios are cited as `USECASE-2026-0001 / SC-01`. Proposals, plans, tests, demos, manuals and releases
link here. They never redefine a journey.

## Reading order

```text
  USECASE-2026-0001  run an HTML app            (entry journey: window.yaml → native window)
        │
        ├──► USECASE-2026-0002  add a backend   (socket subprocess · built-ins · WASM)
        │
        ├──► USECASE-2026-0003  author .capyx   (one file → same runtime as 0001)
        │          │
        │          └──► USECASE-2026-0004  test .capyx components   (headless · Test Bench)
        │
        └──► USECASE-2026-0005  package a macOS .app                 (ship 0001/0002)
```

## Catalogue by actor and outcome

### App author: get a desktop app running

| Use Case | Revision | Status | Availability | Surfaces | Versions | Scenarios | Delivery / Evidence |
|---|---|---|---|---|---|---|---|
| [USECASE-2026-0001 Run an HTML app from window.yaml](usecase-2026-0001-run-an-html-app-from-window-yaml.md) | 1 | draft | supported | cli, ui | 1.2.0+ | SC-01..SC-07 | Tests: `integration_test.go`, `orchestrator/usecases/make_run_modes_test.go`, `make_init_window_test.go`, `appio/config_loader_test.go`. Manual observations 2026-11-19. Manuals: MAN-2026-0002, MAN-2026-0003. Demo: DEMO-2026-0001. Release: none yet. |
| [USECASE-2026-0002 Connect an any-language backend](usecase-2026-0002-connect-an-any-language-backend.md) | 1 | draft | supported (Windows unverified) | cli, ui, ipc | 1.2.0+ | SC-01..SC-08 | Tests: `infra/socket_server_test.go`, `infra/handlers_test.go`, `make_init_window_test.go`. API: API-2026-0001, API-2026-0005. Demo: `demos/counter`. Release: none yet. |

### App author: write and verify reactive apps

| Use Case | Revision | Status | Availability | Surfaces | Versions | Scenarios | Delivery / Evidence |
|---|---|---|---|---|---|---|---|
| [USECASE-2026-0003 Author and run a .capyx app](usecase-2026-0003-author-and-run-a-capyx-app.md) | 1 | draft | supported | cli, ui | 1.2.0+ | SC-01..SC-06 | Tests: `demos/capyx/generate_test.go`. Manual observations of error paths 2026-11-19. Manuals: MAN-2026-0007, MAN-2026-0001. Release: none yet. |
| [USECASE-2026-0004 Test .capyx components without a browser](usecase-2026-0004-test-capyx-components-headlessly.md) | 1 | draft | supported (headless needs Node.js) | cli, ui | 1.2.0+ | SC-01..SC-07 | Tests: `infra/capytest_run_test.go`, `infra/capyx_bench_test.go`, `TestAllCapyTestSuites`. Suites: 15 `demos/capyx/*.capytest`. Manual: MAN-2026-0008. Release: none yet. |

### App author: ship to end users

| Use Case | Revision | Status | Availability | Surfaces | Versions | Scenarios | Delivery / Evidence |
|---|---|---|---|---|---|---|---|
| [USECASE-2026-0005 Package a macOS .app bundle](usecase-2026-0005-package-a-macos-app-bundle.md) | 1 | draft | supported on macOS hosts | cli | 1.2.0+ | SC-01..SC-07 | No automated tests. Manual observation 2026-11-19. Manuals: MAN-2026-0002, MAN-2026-0003. Release: none yet. |

## Surface → scenario lookup

| Surface / entry point | Scenarios |
|---|---|
| `window --init [dir]` | 0001 / SC-01, SC-06 |
| `window [config.yaml\|.json]`, `window run\|open\|start` | 0001 / SC-01..SC-05, SC-07; 0002 / SC-01..SC-08 |
| `window app.capyx` | 0003 / SC-01..SC-06 |
| `window test suite.capytest`, `window suite.capytest` | 0004 / SC-01..SC-04, SC-06, SC-07 |
| `window test --ui app.capyx` | 0004 / SC-05 |
| `window --mac-app [config]` | 0005 / SC-01..SC-07 |
| `BACKEND.call` / `BACKEND.onEvent` (page JS) | 0002 / SC-01..SC-05, SC-07 |
| Socket NDJSON (backend process) | 0002 / SC-01..SC-03, SC-06, SC-07 |
| Env: `DEBUG`, `WINDOW_PORT`, `DEV_MODE`, `WINDOW_OUT_DIR`, `WINDOW_SOCK_PATH` | 0001 / SC-04, SC-07; 0003 / SC-02; 0002 / SC-01 |

## Cross-cutting limitations recorded in these journeys

| Limitation (1.2.0) | Where recorded | Candidate roadmap item |
|---|---|---|
| Local HTTP server listens on every interface (`*:<port>`) | 0001, 0002 | ROADMAP-2026-0001 / RM-001 |
| Native features and the backend bridge are bound regardless of page origin | 0001, 0002 | ROADMAP-2026-0001 / RM-002 |
| Error messages are printed only with `DEBUG=1` (except `--mac-app` and `window test` usage) | 0001, 0003, 0004 | none yet |
| `window --init` overwrites existing files without asking | 0001 / SC-06 | none yet |

## Journeys not yet documented

These capabilities exist in 1.2.0 but have no canonical use case yet. Until they do, proposals touching
them cannot satisfy the use-case gate (§16).

| Capability | Current reference | Notes |
|---|---|---|
| Native `fs` / `os` / `dialogs` / `canvas` (`native_features`) | API-2026-0002 | Origin-unrestricted binding (RM-002). |
| Device capabilities: camera, mic, speech, screen, input | API-2026-0003 | JS wrappers over Web APIs. |
| Proxy mode (`mode: proxy`, `proxy_target`, `proxy_command`) | MAN-2026-0002 | Wraps an existing dev server. |
| Browser overlay mode (`mode: browser`, `inject_html`) | MAN-2026-0002 | Injects a shadow-DOM overlay into a remote page. |
| Controlled mode (`mode: controlled`, backend drives windows) | API-2026-0004 | Windows created off the main thread (RM-003). |
| `.htmlx` matched-pair HTML authoring | MAN-2026-0001 | Compile-time components and control flow. |
| `.window` declarative app language | MAN-2026-0001, MAN-2026-0004 | 34 demos in `demos/capy/`. |
| `.cs` CapyScript | MAN-2026-0001 | Compiles to `static/app.js`. |
| View a single file (`window notes.md`, any unrecognised extension) | MAN-2026-0003 | `LoadAppForContentView` renders the file. |
