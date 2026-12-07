---
document_id: DEMO-2026-0001
title: "Demos"
document_type: demo
status: draft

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
  - htmlx-compiler
  - window-lang-compiler
  - capyx-compiler
  - backend-socket-bridge
  - native-features
  - controlled-mode
  - browser-mode

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows

audience:
  - app-authors
  - evaluators

scope: "Catalogue of the example apps under `demos/`, what each shows and how to run it. Draft: the walkthroughs have not yet been executed and recorded as the standard requires."

reason: "Gives evaluators one place to find a runnable example for each feature."

related_documents:
  - MAN-2026-0001
  - MAN-2026-0002
  - USECASE-2026-0001
  - GOALS-2026-0001
  - ROADMAP-2026-0001

supersedes: null
superseded_by: null

verified_against_version: null
verification_record: "none: walkthroughs not yet executed and recorded under the standard"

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
  - demo
  - examples

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---
# Demos

> **Status:** Draft
> **Created:** 2026-05-29
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** window-cli, htmlx-compiler, window-lang-compiler, capyx-compiler, backend-socket-bridge, native-features, controlled-mode, browser-mode
> **Document ID:** DEMO-2026-0001 (revision 2)

## Summary

Catalogue of the example apps under `demos/`, what each shows and how to run it. Draft: the walkthroughs have not yet been executed and recorded as the standard requires.

All demos live in `demos/`. Run any with:

```bash
window demos/<name>/window.yaml
```

---

## `hello` — Minimal static app

**Mode:** server (default) · **Backend:** none

The simplest possible app — a static HTML page, no backend, no native features. Good starting point for understanding the project structure.

```
demos/hello/
├── window.yaml
└── static/index.html
```

---

## `counter` — Python backend with pub/sub

**Mode:** server · **Backend:** Python

A counter app demonstrating full bidirectional communication:
- `+` / `−` buttons call `add` / `sub` handlers on the Python backend
- The backend pushes a live clock via `app.publish("timer", {...})`
- Uses the fixed `client.py` (async dispatch, `uuid` IDs)

```
demos/counter/
├── window.yaml
├── main.py          # Python backend
├── client.py        # reusable App / ResponseWriter classes
└── static/
    ├── index.html
    └── app.js       # BACKEND.call + BACKEND.onEvent usage
```

---

## `dashboard` — Chart.js via `js_inject`

**Mode:** server · **Backend:** none · **Features:** `js_inject`

Demonstrates `js_inject`: Chart.js is loaded from CDN and injected before page load. Three live-updating charts simulate CPU, memory, and network data using `setInterval`.

```yaml
js_inject:
  - "https://cdn.jsdelivr.net/npm/chart.js"
```

---

## `file_explorer` — Native file system

**Mode:** server · **Backend:** none · **Features:** `native_features: [fs]`

A two-pane file browser:
- Left: directory listing via `NATIVE.fs.readDir()`
- Right: file preview via `NATIVE.fs.readFile()`
- Navigate up/down, view text file contents, sorted with dirs first

No backend process runs — all file I/O goes through the native Go bindings.

---

## `terminal` — Native OS exec

**Mode:** server · **Backend:** none · **Features:** `native_features: [os]`

A minimal terminal emulator:
- Command input with history (↑/↓ arrows)
- `NATIVE.os.exec(cmd, args)` runs commands and returns stdout/stderr
- Platform badge shows `darwin` / `linux` / `windows` from `NATIVE.os.platform()`

---

## `multiwindow` — Controlled mode

**Mode:** controlled · **Backend:** Python (`controller.py`)

Python drives multiple windows:
1. Opens Window A and Window B simultaneously
2. Waits 2 seconds, then navigates Window A and evals JS in it
3. Closes Window B after 3 more seconds
4. Closes Window A

Demonstrates the full controlled-mode command set: `create_window`, `navigate`, `eval`, `close`.

> Best supported on Linux. macOS has threading constraints with multiple webview instances.

---

## `lifecycle` — Guarded close (window events)

**Mode:** server · **Backend:** Python (`main.py`) · **Key:** `window_events: true`

A one-textarea "editor" whose backend refuses to close the window while there are unsaved changes:

```text
 type text ──▶ set_dirty ──▶ backend: dirty
 click ✕   ──▶ window:close_requested ──▶ backend replies {cancel:true}
                                          + pushes confirm_close ──▶ page shows prompt
 "Discard and close" ──▶ backend sends {"type":"close"} ──▶ window:closed ──▶ window gone
```

The log at the bottom shows every lifecycle event the backend receives (`ready`, `focus`, `blur`,
`resize`, `closed`). Run: `window demos/lifecycle/window.yaml`.

Verified on macOS 2026-12-07 with an in-process driver (type → ✕ → prompt shown, window still open →
Discard → closed). Not yet run on Linux or Windows.

---

## `three` — Three.js 3D game

**Mode:** server · **Backend:** none

A Three.js-powered 3D maze/snake game. Uses locally bundled Three.js. Arrow keys or on-screen buttons for movement.

---

## `browser` — Browser mode overlay

**Mode:** browser · **URL:** YouTube

Injects a custom HTML UI as a closed shadow DOM overlay into an existing web page. The overlay is completely isolated from the host page's CSS and JS. Demonstrates the browser mode and `inject_html:` field.

---

## `simple_py` — Original counter (unmodified)

**Mode:** server · **Backend:** Python

The original counter demo included for reference. The `counter` demo is an improved version of this.

---

## `surla` — Static demo

**Mode:** server · **Backend:** none

A static demo app.

---

## `htmlx/*` — Matched-pair HTML apps (7 demos)

**Format:** `.htmlx` · **Backend:** none (static HTML)

Whole desktop apps written as **real, matched-pair HTML**
(`<tag>…</tag>`). The embedded `assets/htmlx.capy` library parses markup
with Capy sequence closers (nesting validated at transpile time); Go
preprocessors add `<component>` custom tags and compile-time
`{#for}` / `{#if}` / `{#match}` control flow (the same three-brace syntax as `.capyx`).

```bash
window demos/htmlx/hello.htmlx
window demos/htmlx/components.htmlx
window demos/htmlx/control.htmlx
```

| File | Shows |
|------|-------|
| `hello.htmlx` | Minimal app — smallest `.htmlx` |
| `landing.htmlx` | Cards in a responsive grid; badges; buttons |
| `article.htmlx` | Deep inline nesting (`<em>`, `<a>`, `<strong>`, `<blockquote>`) |
| `profile.htmlx` | Lists, badges, a card layout |
| `signup.htmlx` | Self-closing void elements: `<input />`, `<br />`, a `<form>` |
| `components.htmlx` | `<component>` kit: `<card>`, `<stat>`, `<badge>`, void `<avatar/>` |
| `control.htmlx` | Compile-time `{#for}` nav, `{#if}/{#else}` banner, nested `{#for}` + `{#match}` |

Format reference: [`docs/authoring-formats.md`](../manuals/man-2026-0001-authoring-formats.md). Public guide:
[site/htmlx.html](../../site/htmlx.html). Tested by `go test ./demos/htmlx/`.

---

## `capyx/*` — Reactive VHCO apps (36 demos)

**Format:** `.capyx` · **Backend:** none (fine-grained signals runtime)

A whole catalogue of single-file **reactive** apps, run directly from a
`.capyx` source:

```bash
window demos/capyx/counter.capyx
```

They progress small → large: `hello`, `greeter`, `toggle`, `counter`,
`temperature`, `tip_calculator`, `color_picker`, `list_basic`, `star_rating`,
`tabs`, `accordion`, `login_form`, `wordcount`, `theme_demo`, `stopwatch`,
`todo`, `shopping_cart`, `quiz`, `kanban`, `calculator`, `dashboard`,
`two_lists`, `notes`, `orchestrator`. The last three demonstrate VHCO
dependency injection: mounting one component twice, `capability`/`provide`, and
an `orchestrator` shared reactive store.

### Reactive showcase (input-driven)

Twelve focused demos that show components reacting live to user input. Each
ships a matching `.capytest` that drives the real signals runtime headlessly
(`window test demos/capyx/<name>.capytest`):

| Demo | Shows | Reactive features |
| --- | --- | --- |
| `live_preview` | Writing text | `bind:value` textarea → live preview + char/word/line counts, `{#if}/{#else}` empty state |
| `username_picker` | Writing text | live slug from input, nested `{#if}` availability check |
| `text_transformer` | Writing text | one input → many live `{{ }}` transforms (upper/lower/reverse/length) |
| `checklist` | Todo app | add / toggle / remove, `{#for}…{#else}`, "all packed" banner, `class:` strike-through |
| `tag_input` | Todo app | add + de-dupe tags, remove, reactive count |
| `product_tabs` | Tabs | `{#match}` panel switching with `class:active` |
| `setup_wizard` | Tabs / steps | multi-step next/back, conditional summary from earlier input |
| `password_strength` | Conditional on input | nested `{#if}` strength tiers + reactive meter width |
| `signup_form` | Conditional on input | live inline validation messages as you type |
| `shipping_options` | Conditional on input | `<select>` + toggle drive `{#match}` / `{#if}` rendering |
| `search_filter` | Conditional on input | live `{#for}`+`{#if}` filtering with empty state |
| `bmi_check` | Conditional on input | number inputs → computed value + nested `{#if}` category |

Full catalogue: [`demos/capyx/README.md`](../../demos/capyx/README.md). Format
reference: [`docs/capyx-reactive-vhco.md`](../manuals/man-2026-0007-capyx-reactive-apps.md). Tested by
`go test ./demos/capyx/` (compile + mount + reactivity under a Node DOM shim).

---

## Feature matrix

| Demo | Mode | Backend | `native_features` | `js_inject` |
|------|------|---------|------------------|-------------|
| hello | server | — | — | — |
| counter | server | Python | — | — |
| dashboard | server | — | — | chart.js |
| file_explorer | server | — | fs | — |
| terminal | server | — | os | — |
| multiwindow | controlled | Python | — | — |
| three | server | — | — | — |
| browser | browser | Python | — | — |
| simple_py | server | Python | — | — |
| surla | server | — | — | — |

## Creating a new demo

```bash
window --init demos/myapp
# Scaffolds: demos/myapp/window.yaml + demos/myapp/static/index.html
```

Then edit `demos/myapp/window.yaml` and `demos/myapp/static/index.html`.

---

## Project Goals and Roadmap Alignment

Alignment is **pending**: the project goals and roadmap are draft and not yet approved. The mapping below is a candidate and is recorded in front matter once both are approved (owner: Olivier, due 2026-12-19).

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| pending: [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md) (draft rev 1) | pending: [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md) (draft rev 1) | whole document | documents: Gives evaluators one place to find a runnable example for each feature | none (pre-standard document) | review on approval of the goals and roadmap |

## Use-Case Alignment

Alignment is **pending**: the canonical use cases are draft and not yet approved (owner: Olivier, due 2026-12-19).

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| pending: [USECASE-2026-0001](../use-cases/usecase-2026-0001-run-an-html-app-from-window-yaml.md) (draft rev 1) | to be mapped | whole document | documents: the canonical journey most demos exercise | gap: use case not yet approved |

## Related Documents

- [MAN-2026-0001](../manuals/man-2026-0001-authoring-formats.md): explains the source formats the demos use.
- [MAN-2026-0002](../manuals/man-2026-0002-window-yaml-reference.md): explains the window.yaml fields the demos set.
- [USECASE-2026-0001](../use-cases/usecase-2026-0001-run-an-html-app-from-window-yaml.md): the canonical journey most demos exercise.
- [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md): the draft project goals this document will be aligned to.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): the draft roadmap this document will be aligned to.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-05-29 | Olivier | Initial document, created as `docs/demos.md` before the documentation standard was adopted. |
| 2 | 2026-11-19 | Claude (agent, for Olivier) | Migrated to the documentation standard (revision 9): assigned DEMO-2026-0001, moved to `docs/demos/demo-2026-0001-demo-catalogue.md`, added front matter, visible header, summary, alignment tables, related documents and this history. Body content unchanged apart from rewritten relative links. |
| 3 | 2026-12-07 | Claude (agent, for Olivier) | Added the `lifecycle` demo (PROP-2026-0002). |
