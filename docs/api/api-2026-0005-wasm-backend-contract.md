---
document_id: API-2026-0005
title: "WASM Backend"
document_type: api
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
  - wasm-runtime

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows

audience:
  - backend-authors

scope: "The WebAssembly backend contract: the `alloc` and `handle` exports, JSON request/response handling, and a TinyGo example."

reason: "Authors shipping a WASM backend need the exact module contract the wazero runtime expects."

related_documents:
  - API-2026-0001
  - USECASE-2026-0002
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
  - api
  - wasm
  - backend

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---
# WASM Backend

> **Status:** Active
> **Created:** 2026-05-29
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** wasm-runtime
> **Document ID:** API-2026-0005 (revision 2)

## Summary

The WebAssembly backend contract: the `alloc` and `handle` exports, JSON request/response handling, and a TinyGo example.

Instead of a subprocess communicating over a socket, `webview_gui` can load a WebAssembly binary as the backend. The WASM module handles all `BACKEND.call()` requests synchronously. No subprocess, no socket, no IPC overhead.

```yaml
mode: wasm
wasm_backend: ./app.wasm
entry_path: ./static/index.html
static_dirs:
  "/static": ./static/
```

## Module contract

The WASM module must export exactly two functions:

### `alloc(size i32) i32`

Allocate `size` bytes in the module's linear memory and return the pointer. Go uses this to write function names and request data into the module before calling `handle`.

```wat
(func (export "alloc") (param $size i32) (result i32)
  ;; your allocator here — e.g. bump allocator or malloc
)
```

### `handle(fn_ptr i32, fn_len i32, data_ptr i32, data_len i32) i64`

Called once per `BACKEND.call()`. Parameters:

| Param | Type | Description |
|-------|------|-------------|
| `fn_ptr` | `i32` | Pointer to function name bytes in linear memory |
| `fn_len` | `i32` | Length of function name |
| `data_ptr` | `i32` | Pointer to JSON-encoded request data |
| `data_len` | `i32` | Length of JSON data |
| return | `i64` | Packed `resp_ptr << 32 \| resp_len` — pointer and length of JSON response |

The function name and data are UTF-8 / JSON strings. The response must be JSON-encoded and written into linear memory at `resp_ptr`.

### `init()` (optional)

If exported, called once when the module is loaded. Use for global initialization.

## TinyGo example

```go
package main

import (
    "encoding/json"
    "unsafe"
)

var buf [1 << 20]byte // 1 MB response buffer
var heap [1 << 20]byte
var heapOffset uintptr

//export alloc
func alloc(size int32) uintptr {
    ptr := uintptr(unsafe.Pointer(&heap[heapOffset]))
    heapOffset += uintptr(size)
    return ptr
}

//export handle
func handle(fnPtr, fnLen, dataPtr, dataLen int32) int64 {
    fn := string(unsafe.Slice((*byte)(unsafe.Pointer(uintptr(fnPtr))), fnLen))
    dataBytes := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(dataPtr))), dataLen)

    var req map[string]any
    json.Unmarshal(dataBytes, &req)

    var resp map[string]any
    switch fn {
    case "add":
        v, _ := req["value"].(float64)
        resp = map[string]any{"value": v + 1}
    case "sub":
        v, _ := req["value"].(float64)
        resp = map[string]any{"value": v - 1}
    default:
        resp = map[string]any{"error": "unknown function: " + fn}
    }

    b, _ := json.Marshal(resp)
    copy(buf[:], b)
    ptr := uintptr(unsafe.Pointer(&buf[0]))
    return int64(ptr)<<32 | int64(len(b))
}

func main() {} // required for TinyGo
```

Compile:

```bash
tinygo build -o app.wasm -target wasi ./main.go
```

## Rust example (sketch)

```rust
#[no_mangle]
pub extern "C" fn alloc(size: i32) -> *mut u8 {
    let mut v = Vec::with_capacity(size as usize);
    let ptr = v.as_mut_ptr();
    std::mem::forget(v);
    ptr
}

#[no_mangle]
pub extern "C" fn handle(fn_ptr: i32, fn_len: i32, data_ptr: i32, data_len: i32) -> i64 {
    // read fn name + data from linear memory, return packed response pointer
    todo!()
}
```

## Runtime details

- The WASM runtime is [wazero](https://wazero.io/) — pure Go, no CGo, no external runtimes required.
- WASI `preview1` is instantiated automatically so the module can write to stdout/stderr.
- `handle()` is called synchronously from the Go goroutine serving `__CALL_BACKEND`.
- Server-push events (`BACKEND.onEvent`) are **not** supported in WASM mode — use `BACKEND.call` polling or `setInterval` instead.
- The response event fires immediately (no round-trip latency).

## Frontend JS

The same `BACKEND` object works in WASM mode:

```js
BACKEND.call("add", { value: 3 }, ({ data }) => {
  console.log(data.value) // 4
})
```

No other frontend changes are needed when switching from socket to WASM mode.

---

## Project Goals and Roadmap Alignment

Alignment is **pending**: the project goals and roadmap are draft and not yet approved. The mapping below is a candidate and is recorded in front matter once both are approved (owner: Olivier, due 2026-12-19).

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| pending: [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md) (draft rev 1) | pending: [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md) (draft rev 1) | whole document | documents: Authors shipping a WASM backend need the exact module contract the wazero runtime expects | none (pre-standard document) | review on approval of the goals and roadmap |

## Use-Case Alignment

Alignment is **pending**: the canonical use cases are draft and not yet approved (owner: Olivier, due 2026-12-19).

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| pending: [USECASE-2026-0002](../use-cases/usecase-2026-0002-connect-an-any-language-backend.md) (draft rev 1) | to be mapped | whole document | documents: the canonical backend journey, where WASM is an alternate path | gap: use case not yet approved |

## Related Documents

- [API-2026-0001](api-2026-0001-backend-protocol.md): the subprocess backend protocol this replaces.
- [USECASE-2026-0002](../use-cases/usecase-2026-0002-connect-an-any-language-backend.md): the canonical backend journey, where WASM is an alternate path.
- [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md): the draft project goals this document will be aligned to.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): the draft roadmap this document will be aligned to.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-05-29 | Olivier | Initial document, created as `docs/wasm-backend.md` before the documentation standard was adopted. |
| 2 | 2026-11-19 | Claude (agent, for Olivier) | Migrated to the documentation standard (revision 9): assigned API-2026-0005, moved to `docs/api/api-2026-0005-wasm-backend-contract.md`, added front matter, visible header, summary, alignment tables, related documents and this history. Body content unchanged apart from rewritten relative links. |
