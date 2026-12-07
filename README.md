# webview_gui

Build native desktop apps with **any language** as the backend. Write your UI in HTML/CSS/JS and connect a backend in Python, Node.js, Rust, Go, or any other language over a simple socket protocol. Alternatively, ship a WebAssembly module as a zero-dependency backend, or use built-in native OS capabilities without a backend at all.

`webview_gui` is a single binary — `window` — that reads a `window.yaml` config and opens a native webview window.

---

## Quick start

```bash
# Scaffold a new project
window --init myapp
cd myapp

# Edit static/index.html, then run
window window.yaml
```

Or run any demo:

```bash
window demos/hello/window.yaml           # static HTML
window demos/htmlx/hello.htmlx           # matched-pair HTML app
window demos/capy/counter.window           # .window app language
window demos/capyx/counter.capyx         # reactive VHCO app
window demos/dashboard/window.yaml       # Chart.js via js_inject
window demos/file_explorer/window.yaml   # native file system
window demos/terminal/window.yaml        # native OS exec
window demos/counter/window.yaml         # Python backend
window demos/lifecycle/window.yaml       # backend guards the close (unsaved changes)

window test demos/capyx/counter.capytest    # test components headlessly (no browser/Selenium)
window test --ui demos/capyx/counter.capyx  # interactive component Test Bench
```

Authoring formats (`.htmlx`, `.window`, `.capyx`, `.cs`) transpile or compile
into a runnable app in one step — see [docs/manuals/man-2026-0001-authoring-formats.md](docs/manuals/man-2026-0001-authoring-formats.md).
`.capyx` components are isolated, so you can test them with no browser — see
[docs/manuals/man-2026-0008-capyx-testing.md](docs/manuals/man-2026-0008-capyx-testing.md).

---

## Features

### Any-language backends

Connect a backend subprocess over a Unix socket using newline-delimited JSON. `webview_gui` provides a ready-made Python client library (`client.py`) but the protocol is simple enough to implement in any language.

```yaml
run_backend_script: python3 main.py
```

```python
from client import App, ResponseWriter
import asyncio

app = App()

@app.handle("greet")
async def greet(req, rw):
    await rw.send({"message": f"Hello, {req['name']}!"})

asyncio.run(app.run())
```

```js
// Frontend
BACKEND.call("greet", { name: "World" }, ({ data }) => {
  console.log(data.message) // Hello, World!
})
```

See [docs/api/api-2026-0001-backend-protocol.md](docs/api/api-2026-0001-backend-protocol.md) for the full protocol.

---

### Native OS capabilities

Expose file system, OS, dialog, and canvas APIs to the frontend — no backend process needed.

```yaml
native_features:
  - fs       # NATIVE.fs.readFile / writeFile / readDir / watchFile
  - os       # NATIVE.os.exec / getEnv / platform / info
  - dialogs  # NATIVE.dialogs.openFile (files or folders) / saveFile / showMessage / confirm
  - canvas   # NATIVE.canvas.drawRect / drawText / clear
```

```js
const entries = await window.NATIVE.fs.readDir("/home/user/Documents")
const result  = await window.NATIVE.os.exec("git", ["log", "--oneline"])
const [path]  = await window.NATIVE.dialogs.openFile({ title: "Open…" })
await window.NATIVE.canvas.drawRect({ canvas_id: "c", x:10, y:10, w:100, h:50, color:"#7c7cff", fill:true })
```

See [docs/api/api-2026-0002-native-features.md](docs/api/api-2026-0002-native-features.md).

---

### JS library injection

Load any JS library from CDN before your page — no HTML changes required.

```yaml
js_inject:
  - "https://cdn.jsdelivr.net/npm/chart.js"
  - "https://cdnjs.cloudflare.com/ajax/libs/three.js/r128/three.min.js"
```

Libraries are injected via `webview.Init()` so they survive SPA navigation.

---

### WASM backend

Compile your backend to WebAssembly and ship it as a single binary — no subprocess, no socket, no runtime dependencies.

```yaml
mode: wasm
wasm_backend: ./app.wasm
```

The WASM module exposes two exports — `alloc` and `handle` — and receives `BACKEND.call()` requests as JSON. Powered by [wazero](https://wazero.io/) (pure Go, no CGo).

See [docs/api/api-2026-0005-wasm-backend-contract.md](docs/api/api-2026-0005-wasm-backend-contract.md).

---

### Controlled mode

Let the backend drive the window manager — create, navigate, and close windows programmatically.

```yaml
mode: controlled
controlled_script: python3 controller.py
```

```python
wm = WindowManager()
await wm.connect()
win = await wm.create_window("App", "https://example.com", 800, 600)
await asyncio.sleep(2)
await wm.eval(win, "document.body.style.background = 'navy'")
await wm.close(win)
```

See [docs/api/api-2026-0004-controlled-mode-protocol.md](docs/api/api-2026-0004-controlled-mode-protocol.md).

---

### Window lifecycle events

Let the connected program follow its window and **stop it from closing** — e.g. an editor with unsaved
changes. Opt in per app:

```yaml
window_events: true
```

```text
 window ── window:ready / focus / blur / resize ──▶ backend   (one-way)
 user ✕ ── window:close_requested ────────────────▶ backend
        ◀─ {"cancel": true}  → stays open (no reply in 5 s → closes)
 backend ─ {"type": "close"} ─▶ window closes ── window:closed ──▶ backend
```

```python
@app.handle("window:close_requested")
async def close_requested(req, rw):
    await rw.send({"cancel": state["dirty"]})
```

Works in controlled mode too (`create_window` param `"window_events": true`, `close_reply` command), and
without a backend (cancelable `window:close_requested` DOM event, `WINDOW.close()`). Native close hooks
for macOS, Linux (GTK) and Windows. See
[docs/api/api-2026-0001-backend-protocol.md](docs/api/api-2026-0001-backend-protocol.md#window-lifecycle-events-window_events-true).

---

### Proxy mode

Forward requests to an existing dev server and open a native window pointing at it.

```yaml
mode: proxy
proxy_target: "http://localhost:${PORT}"
proxy_command: "npm run dev"     # optional: start the server first
```

---

### Browser mode

Inject a custom HTML overlay into any web page via a closed shadow DOM.

```yaml
mode: browser
url: "https://example.com"
inject_html: ./overlay.html
```

---

### macOS `.app` bundles

Package your app for distribution — no Go toolchain required on the target machine.

```bash
window --mac-app window.yaml
# → MyApp.app/
```

---

## Configuration

A minimal `window.yaml`:

```yaml
title: "My App"
entry_path: ./static/index.html
static_dirs:
  "/static": ./static/
```

Full reference: [docs/manuals/man-2026-0002-window-yaml-reference.md](docs/manuals/man-2026-0002-window-yaml-reference.md)

---

## Run modes

| `mode` | Description |
|--------|-------------|
| _(empty)_ | Local HTTP server + optional backend subprocess |
| `url` | Navigate to a fixed URL |
| `proxy` | Reverse-proxy to another server |
| `browser` | Inject HTML overlay into an existing page |
| `controlled` | Backend subprocess drives window management |
| `wasm` | WASM module is the backend |

---

## Demos

| Demo | What it shows |
|------|--------------|
| `hello` | Minimal static app |
| `htmlx/*` | Matched-pair HTML apps — 7 `.htmlx` demos (components, control flow) |
| `capy/*` | `.window` app language — 34 declarative apps |
| `capyx/*` | Reactive VHCO apps — 25 `.capyx` demos, with `.capytest` isolation tests |
| `cs/*` | CapyScript — `.cs` → JavaScript |
| `counter` | Python backend, bidirectional calls, server push |
| `dashboard` | `js_inject` with Chart.js — live charts |
| `file_explorer` | `native_features: [fs]` — no backend needed |
| `terminal` | `native_features: [os]` — run shell commands |
| `multiwindow` | Controlled mode — Python opens/navigates/closes windows |
| `three` | Three.js 3D scene |
| `browser` | Browser mode overlay via shadow DOM |

Full descriptions: [docs/demos/demo-2026-0001-demo-catalogue.md](docs/demos/demo-2026-0001-demo-catalogue.md)

---

## Building from source

Requires Go 1.24+ and a C compiler (for `webview_go`).

```bash
git clone https://github.com/your-org/webview_gui
cd webview_gui
go build -o window .
```

Build tasks live in [`commands.perch`](commands.perch) (run with `perch`):

```text
  perch                    list every command
  perch doctor             which toolchains are present (go, mingw-w64, podman, bman)
  perch install            build for this machine ──► bman add ──► ~/Documents/bin/window
  perch installed          path + version of the global install
  perch build_all          windows (mingw-w64) + mac + linux (podman) ──► ./builds/
  perch ci                 go vet + go test -race
```

**macOS:** Xcode command-line tools required.  
**Linux:** `libgtk-3-dev libwebkit2gtk-4.0-dev` (or `libwebkit2gtk-4.1-dev`).  
**Windows:** WebView2 Runtime required (ships with Edge/Windows 11).

---

## Project structure

```
webview_gui/
├── main.go                    10-line entry point
├── appio/                     CLI + config loading
├── domain/                    Pure data types
├── features/                  Capability interfaces (structs of functions)
├── infra/                     OS implementations
│   ├── native/                fs, os, dialogs
│   └── wasm/                  wazero runtime
├── orchestrator/              Wiring
│   ├── features/              Factory functions
│   └── usecases/              Run-mode functions
├── assets/                    Embedded JS + YAML
└── demos/                     Example apps
```

Architecture details: [docs/architecture/system-overview/arch-2026-0001-package-architecture.md](docs/architecture/system-overview/arch-2026-0001-package-architecture.md)

---

## Documentation

Start at **[docs/README.md](docs/README.md)**: the index of manuals, API docs, use cases, goals, roadmap
and standards. The docs follow the [Documentation, Traceability and Release Standard](docs/DOCUMENTATION.md).

| Document | Contents |
|----------|----------|
| [docs/manuals/man-2026-0001-authoring-formats.md](docs/manuals/man-2026-0001-authoring-formats.md) | `.htmlx`, `.cs`, `<component>`, control flow, `.capyx` overview |
| [docs/manuals/man-2026-0008-capyx-testing.md](docs/manuals/man-2026-0008-capyx-testing.md) | Test `.capyx` components in isolation — `.capytest` format, headless runner, interactive Test Bench (no browser/Selenium) |
| [docs/manuals/man-2026-0002-window-yaml-reference.md](docs/manuals/man-2026-0002-window-yaml-reference.md) | Full `window.yaml` reference |
| [docs/api/api-2026-0001-backend-protocol.md](docs/api/api-2026-0001-backend-protocol.md) | Socket IPC protocol, Python client, JS API |
| [docs/api/api-2026-0002-native-features.md](docs/api/api-2026-0002-native-features.md) | `NATIVE.fs`, `NATIVE.os`, `NATIVE.dialogs`, `NATIVE.canvas` |
| [docs/api/api-2026-0004-controlled-mode-protocol.md](docs/api/api-2026-0004-controlled-mode-protocol.md) | Controlled mode command protocol |
| [docs/api/api-2026-0005-wasm-backend-contract.md](docs/api/api-2026-0005-wasm-backend-contract.md) | WASM module contract, TinyGo example |
| [docs/demos/demo-2026-0001-demo-catalogue.md](docs/demos/demo-2026-0001-demo-catalogue.md) | Demo descriptions and feature matrix |
| [docs/manuals/man-2026-0003-cli-reference.md](docs/manuals/man-2026-0003-cli-reference.md) | CLI flags and environment variables |
| [docs/architecture/system-overview/arch-2026-0001-package-architecture.md](docs/architecture/system-overview/arch-2026-0001-package-architecture.md) | Package structure, VHCO layers, data flow |

---

## Version

`1.4.0`
