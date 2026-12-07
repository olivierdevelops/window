---
document_id: MAN-2026-0002
title: "window.yaml Reference"
document_type: manual
status: active

created_date: 2026-05-29
last_updated: 2026-12-07
document_revision: 5

authors:
  - Olivier

owner: Olivier
reviewers:
  - Olivier

systems:
  - webview_gui

components:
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

scope: "Reference for every `window.yaml` field: window size and title, entry path, static directories, run modes, backend scripts, native features and JS injection."

reason: "Every app is driven by window.yaml; authors need the complete list of fields, defaults and effects."

related_documents:
  - MAN-2026-0003
  - API-2026-0001
  - API-2026-0002
  - API-2026-0004
  - API-2026-0005
  - USECASE-2026-0001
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
  - configuration
  - window-yaml

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---
# window.yaml Reference

> **Status:** Active
> **Created:** 2026-05-29
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** config-loader
> **Document ID:** MAN-2026-0002 (revision 2)

## Summary

Reference for every `window.yaml` field: window size and title, entry path, static directories, run modes, backend scripts, native features and JS injection.

Every `webview_gui` app is driven by a YAML (or JSON) config file. The binary loads this file, starts an HTTP server, and opens a native webview window.

## Minimal example

```yaml
title: "My App"
entry_path: ./static/index.html
static_dirs:
  "/static": ./static/
```

## Full reference

```yaml
# ── Identity ─────────────────────────────────────────────────────────────────

title: "My App"          # Window title bar text (default: "")
debug_mode: false         # Enable webview DevTools inspector (default: false)

# ── Window size ───────────────────────────────────────────────────────────────

size:
  width: 1024             # Pixels (default: 800)
  height: 768             # Pixels (default: 800)
# Each side defaults on its own: size: {width: 1024} opens 1024 x 800.
# A zero or negative value also means 800.

# ── Static content ────────────────────────────────────────────────────────────

entry_path: ./static/index.html   # Served at GET /
html: "<h1>Hello</h1>"            # Inline HTML for GET /  (overrides entry_path)

static_dirs:                       # Map URL prefix → local directory
  "/static": ./static/
  "/assets": ./other/assets/

files:                             # Map URL path → local file
  "/favicon.ico": ./static/favicon.ico

# ── Run mode ─────────────────────────────────────────────────────────────────

mode: ""               # (default) local server + optional backend subprocess
# mode: url            # Navigate to a fixed URL
# mode: proxy          # Reverse-proxy to another server
# mode: browser        # Inject HTML overlay into an existing page
# mode: controlled     # Backend subprocess drives window management
# mode: wasm           # WASM module is the backend

# ── Backend subprocess (server / url / proxy modes) ──────────────────────────

run_backend_script: python3 main.py
# The subprocess receives WINDOW_SOCK_PATH env var pointing to a Unix socket.
# See docs/backend-protocol.md for the wire protocol.

# ── Window lifecycle events ──────────────────────────────────────────────────

window_events: true      # default false
# Sends window:ready / focus / blur / resize / closed to the backend, and asks
# window:close_requested before closing: reply {"cancel": true} to keep the
# window open; no reply within 5 s closes it. Without a backend, the page gets
# a cancelable "window:close_requested" DOM event instead. WINDOW.close()
# closes without asking. See docs/api/api-2026-0001-backend-protocol.md.

# ── URL mode ──────────────────────────────────────────────────────────────────

url: "https://example.com"

# ── Proxy mode ────────────────────────────────────────────────────────────────

proxy_target: "http://localhost:${PORT}"   # env vars expanded
proxy_command: "npm run dev"               # optional: start target server

# ── Browser mode (overlay injection) ─────────────────────────────────────────

inject_html: ./overlay.html
# HTML injected into an existing page via a closed shadow DOM.
# Requires url: (or proxy_target:, env vars expanded); the window navigates
# there. The overlay is re-injected after every navigation, once the DOM is
# ready. run_backend_script, native_features and window_events work here too.

# ── Controlled mode ───────────────────────────────────────────────────────────

controlled_script: python3 controller.py
# Subprocess receives WINDOW_CONTROL_SOCK_PATH env var.
# See docs/controlled-mode.md for the command protocol.

# ── WASM backend ─────────────────────────────────────────────────────────────

wasm_backend: ./app.wasm
# Must export: alloc(size i32) i32, handle(...) i64
# See docs/wasm-backend.md for the module contract.

# ── Native OS capabilities ────────────────────────────────────────────────────

native_features:
  - fs       # window.NATIVE.fs.*      — file read/write/watch
  - os       # window.NATIVE.os.*      — exec, env, platform info
  - dialogs  # window.NATIVE.dialogs.* — open/save/message dialogs
  - canvas   # window.NATIVE.canvas.*  — 2D canvas drawing primitives
# See docs/native-features.md

# ── JS library injection ──────────────────────────────────────────────────────

js_inject:
  - "https://cdn.jsdelivr.net/npm/chart.js"
  - "https://cdnjs.cloudflare.com/ajax/libs/three.js/r128/three.min.js"
# Each entry becomes: <script src="..."> injected on every page load/navigation.

# ── macOS app bundle ──────────────────────────────────────────────────────────

mac_app:
  icon: ./icon.icns
  extra_binaries:
    - python3
  files:
    - ./static
  dirs:
    - ./assets
  env:
    MY_VAR: "value"
# Used by: window --mac-app window.yaml
```

## Environment variables

| Variable | Description |
|----------|-------------|
| `WINDOW_PORT` | Fixed port for the local HTTP server. Unset: the OS picks a free port at the moment the server binds it. A port in use is a fatal error |
| `DEBUG=1` | Enable Go-side request logging to stdout |
| `DEV_MODE=1` | Server mode only: skip opening window (serve only); prints `window: serving http://127.0.0.1:<port>` on stderr |

## Mode decision tree

```
mode unset/""  →  start local HTTP server, open window at http://127.0.0.1:<port>
mode: url      →  open window directly at cfg.url (no local server)
mode: proxy    →  reverse-proxy cfg.proxy_target, optionally start proxy_command first
mode: browser  →  open window at cfg.url (else proxy_target), inject cfg.inject_html as shadow DOM overlay
mode: controlled → start cfg.controlled_script, accept window commands on control socket
mode: wasm     →  load cfg.wasm_backend via wazero, start local server, open window
```

## Notes

- All file paths in `window.yaml` are relative to the directory containing the file. The binary `chdir`s to that directory on startup.
- `html:` and `entry_path:` are mutually exclusive for the root path. `html:` takes precedence.
- `static_dirs` entries that don't end in `/` get a trailing slash appended automatically.
- `proxy_target` supports `${ENV_VAR}` substitution. If `port` is `0` or missing, a free port is chosen and exported as `$PORT`.
- Every mode wires the same window features: `run_backend_script`, `native_features`, `js_inject` and
  `window_events` apply in server, url, proxy (with or without `proxy_command`), browser and wasm modes.
- Subprocesses (`run_backend_script`, `proxy_command`, `controlled_script`) are stopped with their whole
  process tree when the app exits. See [MAN-2026-0003](man-2026-0003-cli-reference.md) "Exit behaviour".

---

## Project Goals and Roadmap Alignment

Alignment is **pending**: the project goals and roadmap are draft and not yet approved. The mapping below is a candidate and is recorded in front matter once both are approved (owner: Olivier, due 2026-12-19).

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| pending: [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md) (draft rev 1) | pending: [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md) (draft rev 1) | whole document | documents: Every app is driven by window.yaml; authors need the complete list of fields, defaults and effects | none (pre-standard document) | review on approval of the goals and roadmap |

## Use-Case Alignment

Alignment is **pending**: the canonical use cases are draft and not yet approved (owner: Olivier, due 2026-12-19).

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| pending: [USECASE-2026-0001](../use-cases/usecase-2026-0001-run-an-html-app-from-window-yaml.md) (draft rev 1) | to be mapped | whole document | documents: the canonical journey that starts from a window.yaml | gap: use case not yet approved |

## Related Documents

- [MAN-2026-0003](man-2026-0003-cli-reference.md): the CLI that loads this configuration.
- [API-2026-0001](../api/api-2026-0001-backend-protocol.md): the protocol used when `run_backend_script` is set.
- [API-2026-0002](../api/api-2026-0002-native-features.md): the APIs enabled by `native_features`.
- [API-2026-0004](../api/api-2026-0004-controlled-mode-protocol.md): the protocol used when `mode: controlled`.
- [API-2026-0005](../api/api-2026-0005-wasm-backend-contract.md): the contract used when `mode: wasm`.
- [USECASE-2026-0001](../use-cases/usecase-2026-0001-run-an-html-app-from-window-yaml.md): the canonical journey that starts from a window.yaml.
- [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md): the draft project goals this document will be aligned to.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): the draft roadmap this document will be aligned to.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-05-29 | Olivier | Initial document, created as `docs/configuration.md` before the documentation standard was adopted. |
| 2 | 2026-11-19 | Claude (agent, for Olivier) | Migrated to the documentation standard (revision 9): assigned MAN-2026-0002, moved to `docs/manuals/man-2026-0002-window-yaml-reference.md`, added front matter, visible header, summary, alignment tables, related documents and this history. Body content unchanged apart from rewritten relative links. |
| 3 | 2026-12-07 | Claude (agent, for Olivier) | Added `window_events` (PROP-2026-0002 rev 1). |
| 4 | 2026-12-07 | Claude (agent, for Olivier) | PROP-2026-0003: per-side size defaults (F19), browser mode navigates and re-injects (F14), all modes wire window features (F14, F15), subprocess tree shutdown (F13). |
| 5 | 2026-12-07 | Claude (agent, for Olivier) | PROP-2026-0005: `WINDOW_PORT` unset → the OS picks at bind time; `DEV_MODE` prints the bound URL. |
