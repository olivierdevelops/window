---
document_id: API-2026-0002
title: "Native Features"
document_type: api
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
  - native-features

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows

audience:
  - app-authors

scope: "The `window.NATIVE` JavaScript API for file system, OS, dialogs and canvas capabilities enabled through `native_features`, with no backend process."

reason: "Frontend authors need the exact functions, arguments and return values of each native feature."

related_documents:
  - API-2026-0003
  - MAN-2026-0002
  - ROADMAP-2026-0001
  - GOALS-2026-0001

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
  - api
  - native
  - fs
  - os
  - dialogs
  - canvas

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---
# Native Features

> **Status:** Active
> **Created:** 2026-05-29
> **Last Updated:** 2026-12-07
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** native-features
> **Document ID:** API-2026-0002 (revision 3)

## Summary

The `window.NATIVE` JavaScript API for file system, OS, dialogs and canvas capabilities enabled through `native_features`, with no backend process.

Enable native OS capabilities in the frontend without a backend subprocess by adding them to `native_features` in `window.yaml`.

```yaml
native_features:
  - fs
  - os
  - dialogs
  - canvas
```

Each feature binds Go functions into the webview and injects a JS wrapper that exposes them under `window.NATIVE.*`.

All `NATIVE.*` functions return **Promises**.

---

## `fs` — File System

```yaml
native_features:
  - fs
```

### API

```js
// Read a file as a UTF-8 string
const text = await window.NATIVE.fs.readFile("/path/to/file.txt")

// Write a file (perm defaults to 0o644 = 420)
await window.NATIVE.fs.writeFile("/path/to/file.txt", "hello", 420)

// List a directory → [{name, is_dir, size}]
const entries = await window.NATIVE.fs.readDir("/path/to/dir")
entries.forEach(e => console.log(e.name, e.is_dir, e.size))

// Watch a file for changes
window.NATIVE.fs.watchFile("/path/to/file.txt", (newContent) => {
  console.log("file changed:", newContent)
})
```

### `readDir` entry shape

```ts
{
  name: string    // filename only, no path
  is_dir: boolean
  size: number    // bytes (0 for directories)
}
```

### File watch events

`watchFile` internally calls `__native_fs_watchFile(path)` and registers a listener for the `CustomEvent` `native:fs:watch:<path>` dispatched by Go when the file is written or created. The event detail is `{ content: string }`.

---

## `os` — Operating System

```yaml
native_features:
  - os
```

### API

```js
// Execute a command and get stdout/stderr
const r = await window.NATIVE.os.exec("echo", ["hello", "world"])
console.log(r.stdout)  // "hello world\n"
console.log(r.stderr)  // ""
console.log(r.error)   // undefined if success, error string if failed

// Read an environment variable
const home = await window.NATIVE.os.getEnv("HOME")

// Get the current platform
const plat = await window.NATIVE.os.platform()
// → "darwin" | "linux" | "windows"

// Get OS + architecture info
const info = await window.NATIVE.os.info()
// → { os: "darwin", arch: "arm64" }
```

### `exec` result shape

```ts
{
  stdout: string
  stderr: string
  error?: string   // present only when the process exits non-zero
}
```

---

## `dialogs` — Native OS Dialogs

Uses [zenity](https://github.com/ncruces/zenity) (pure Go, no external deps at runtime).

```yaml
native_features:
  - dialogs
```

### API

```js
// Open file picker → string[] of selected paths
const paths = await window.NATIVE.dialogs.openFile({
  title: "Choose a file",
  multi: false,          // true to allow multiple selection
  filters: ["*.txt", "*.md"],
})

// Folder picker (1.4+) → string[] with the chosen folder; filters are ignored
const [dir] = await window.NATIVE.dialogs.openFile({ title: "Open Folder", directory: true })

// Save file dialog → string path or empty string if cancelled
const savePath = await window.NATIVE.dialogs.saveFile({
  title: "Save as…",
})

// Show a notification/dialog
await window.NATIVE.dialogs.showMessage({
  title: "Done",
  message: "File saved successfully.",
  kind: "info",    // "info" | "warn" | "error"
})

// Ask a question (1.4+) → "ok" | "cancel" | "extra"   (closing the dialog = "cancel")
const answer = await window.NATIVE.dialogs.confirm({
  title: "Unsaved changes",
  message: "Save changes to main.go?",
  ok: "Save",            // optional; OS default "OK"
  extra: "Don't Save",   // optional third button
  cancel: "Cancel",      // optional; OS default "Cancel"
  default_cancel: false, // true makes Cancel the default button
})
```

`confirm` options:

| Field | Type | Default | Meaning |
|---|---|---|---|
| `title` | string | `""` | Dialog title |
| `message` | string | `""` | The question |
| `ok` | string | OS default | Affirmative button label |
| `cancel` | string | OS default | Cancel button label |
| `extra` | string | none | Third button, shown only when set |
| `default_cancel` | bool | `false` | Make Cancel the default button |

Results: `"ok"`, `"cancel"` (also Escape or closing the dialog) or `"extra"`. The promise rejects only when the OS
dialog itself fails. A webview page has no working `window.confirm()`; use this instead.

---

## `canvas` — 2D Drawing Primitives

Exposes a command-driven 2D drawing API targeting an HTML5 `<canvas>` element. Useful when the backend (or Go side) needs to draw without JS charting libraries.

```yaml
native_features:
  - canvas
```

Your HTML must include a `<canvas>` with a known `id`:

```html
<canvas id="myCanvas" width="600" height="400"></canvas>
```

### API

```js
// Draw a filled or stroked rectangle
await window.NATIVE.canvas.drawRect({
  canvas_id: "myCanvas",
  x: 10, y: 10, w: 200, h: 100,
  color: "#7c7cff",
  fill: true,           // false → strokeRect
})

// Draw text
await window.NATIVE.canvas.drawText({
  canvas_id: "myCanvas",
  x: 10, y: 150,
  text: "Hello canvas",
  font: "20px sans-serif",   // CSS font string (default: "16px sans-serif")
  color: "#ffffff",
})

// Clear the entire canvas
await window.NATIVE.canvas.clear("myCanvas")

// flush() is a no-op in the current implementation (canvas draws immediately)
await window.NATIVE.canvas.flush("myCanvas")
```

### Backend-driven drawing

A backend subprocess can also issue canvas commands by calling the bound Go functions through the socket protocol. Each draw call is translated to a `window.Eval()` that runs the HTML5 Canvas 2D API directly.

---

## Using multiple features together

```yaml
native_features:
  - fs
  - os
  - dialogs
```

```js
document.getElementById("open-btn").onclick = async () => {
  const [path] = await window.NATIVE.dialogs.openFile({ title: "Open file" })
  if (!path) return
  const content = await window.NATIVE.fs.readFile(path)
  document.getElementById("editor").value = content
}

document.getElementById("run-btn").onclick = async () => {
  const r = await window.NATIVE.os.exec("wc", ["-l", "/tmp/file.txt"])
  document.getElementById("output").textContent = r.stdout
}
```

## When `NATIVE` is available

The bindings are registered via `webview.Init()`, which runs before the page's JS. You can use `NATIVE` immediately in inline `<script>` blocks or after `DOMContentLoaded`. If you're not sure when a library has loaded, poll:

```js
function waitForNative(fn) {
  if (window.NATIVE) { fn(); return; }
  setTimeout(() => waitForNative(fn), 50);
}
waitForNative(() => {
  window.NATIVE.os.platform().then(p => console.log("running on", p));
});
```

---

## Project Goals and Roadmap Alignment

Alignment is **pending**: the project goals and roadmap are draft and not yet approved. The mapping below is a candidate and is recorded in front matter once both are approved (owner: Olivier, due 2026-12-19).

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| pending: [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md) (draft rev 1) | pending: [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md) (draft rev 1) | whole document | documents: Frontend authors need the exact functions, arguments and return values of each native feature | none (pre-standard document) | review on approval of the goals and roadmap |

## Use-Case Alignment

Alignment is **pending**: the canonical use cases are draft and not yet approved (owner: Olivier, due 2026-12-19).

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| none identified yet | not applicable | whole document | no canonical use case covers this content yet | gap: see the "Journeys not yet documented" table in the use-case index |

## Related Documents

- [API-2026-0003](api-2026-0003-device-capabilities.md): the device capabilities that share the `window.NATIVE` namespace.
- [MAN-2026-0002](../manuals/man-2026-0002-window-yaml-reference.md): the `native_features` field that enables these APIs.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): candidate item RM-002 restricts these APIs to the app's own origin.
- [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md): the draft project goals this document will be aligned to.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): the draft roadmap this document will be aligned to.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-05-29 | Olivier | Initial document, created as `docs/native-features.md` before the documentation standard was adopted. |
| 2 | 2026-11-19 | Claude (agent, for Olivier) | Migrated to the documentation standard (revision 9): assigned API-2026-0002, moved to `docs/api/api-2026-0002-native-features.md`, added front matter, visible header, summary, alignment tables, related documents and this history. Body content unchanged apart from rewritten relative links. |
| 3 | 2026-12-07 | Claude (agent, for Olivier) | `dialogs`: folder picker (`openFile({directory: true})`) and `confirm` with typed options and results (PROP-2026-0006). |
