---
document_id: MAN-2026-0008
title: "Testing `.capyx` components in isolation — no browser, no Selenium"
document_type: manual
status: active

created_date: 2026-05-31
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
  - capytest-runner
  - capyx-testbench

affected_versions:
  from: "1.2.0"
  to: null

applicable_environments:
  - macos
  - linux
  - windows

audience:
  - app-authors

scope: "How to test `.capyx` components in isolation with `.capytest` files and the headless runner, and interactively with the Test Bench, without a browser or Selenium."

reason: "Authors need to verify components without launching a browser; this explains the `.capytest` format and both test workflows."

related_documents:
  - MAN-2026-0007
  - USECASE-2026-0004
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
  - capyx
  - testing
  - capytest

confidentiality: public
review_cycle: on-release
next_review_date: 2027-05-19
---
# Testing `.capyx` components in isolation — no browser, no Selenium

> **Status:** Active
> **Created:** 2026-05-31
> **Last Updated:** 2026-11-19
> **Affected Versions:** 1.2.0 and later
> **Owner:** Olivier
> **Affected Components:** capytest-runner, capyx-testbench
> **Document ID:** MAN-2026-0008 (revision 2)

## Summary

How to test `.capyx` components in isolation with `.capytest` files and the headless runner, and interactively with the Test Bench, without a browser or Selenium.

Because a `.capyx` app is built from **isolated VHCO units** — dumb
`component` views, `handler` state/event units, and `capability` ports that are
the only seam to the outside world — every component can be tested *on its own*:
mounted alone, with its initial state set to anything, its capabilities replaced
by mocks, driven by events, and asserted on. No real services, no running
backend, and **no browser automation** (no Selenium, no Playwright, no
`window` even needs to open for the headless runner).

Two surfaces, one engine:

| Surface | Command | For |
|---|---|---|
| **Headless suite runner** | `window test suite.capytest` | CI, fast feedback, pass/fail in the terminal |
| **Interactive Test Bench** | `window test --ui app.capyx` | exploring a component by hand; non-devs; recording tests by clicking |

Both run the *same* kernel ([`assets/capyx_testkit.js`](../../assets/capyx_testkit.js)).
The headless runner executes it under a tiny Node DOM shim; the bench runs it in
the real webview. Either way, mounting + mocking + assertions are identical.

---

## 1. Why this works — the harness build

The normal build auto-mounts your app. The **harness build** instead exposes
every component render function, handler factory, capability provider, and an
introspection *meta* on `globalThis.__CAPYX_TEST__`. The kernel uses that to:

- **mount one component in a fresh, detached root** — no siblings, no shared
  DOM. True isolation.
- **override initial state** — start the component in any scenario you want.
- **replace capabilities with recording mocks** — the handler's ports are
  swapped for canned implementations that record every call; the handler never
  touches the real world.
- **drive + assert** — click/input/fire/call, then assert on rendered text,
  handler state, element counts, or mock call counts.

Mutating one field still re-runs only the effects that read it (the same
fine-grained reactivity as production), so what you test is what ships.

---

## 2. The `.capytest` format

A suite names the app under test and lists scenarios. Each scenario is a
sequence of plain-English steps — readable and diff-friendly enough for a
non-developer to edit:

```capytest
suite "Counter component"
use ./counter.capyx

scenario "increments on +"
    mount counter
    click "+"
    click "+"
    expect state count 2
    expect text "2"

scenario "reset returns to zero from any state"
    mount counter
    set count 42
    click "reset"
    expect state count 0
    expect text "back to zero"
```

### Steps

| Step | Meaning |
|---|---|
| `mount <component> [use <handler>]` | mount one component in isolation (handler defaults to the same name) |
| `set <field> <json>` | set a handler state field (before *or* after mount) |
| `mock <Cap>.<method> returns <json>` | canned return for a capability method |
| `mock <Cap>.<method> returns seq [a, b, …]` | a different value per call (sequence) |
| `click "<text>"` / `click .selector` | click the matching element (text prefers buttons/links) |
| `input "<text>" <json>` / `input .sel <json>` | set an input's value and fire `input`, then `change` (so `<select>` models update too) |
| `fire <event> <target>` | dispatch any DOM event |
| `call <method> [jsonArgsArray]` | invoke a handler event method directly; a returned promise is awaited before the next step |
| `expect text "<substr>"` | rendered text contains the substring |
| `expect no text "<substr>"` | rendered text does **not** contain it |
| `expect state <field> <json>` | handler state field equals (deep) |
| `expect count <selector> <n>` | exactly `n` matching elements |
| `expect called <Cap>.<method> [<n>]` | the mock was called (n times) |
| `expect class <selector> "<class>"` | some matching element has the class |

Values are JSON (`5`, `"hi"`, `true`, `[]`, `{"id":1}`); a bare unquoted word is
taken as a string.

Every `expect` needs its argument. A step that is missing one is a parse error,
not a silent pass:

```text
 expect text            ─▶ error: expect text needs the text to look for, e.g. `expect text "Saved"`
 expect state           ─▶ error: expect state needs a field and value, e.g. `expect state count 3`
```

The headless DOM matches a browser where tests can see it. Events bubble,
`preventDefault()` is honoured, `querySelectorAll` never returns the element
itself, and `classList` changes show up in `class`. A suite whose steps return
promises finishes before its result is printed.

> **Tip — mock before mount.** A handler's `mount()` lifecycle often calls a
> capability (e.g. `items = store.seed()`). Put the `mock` step *before*
> `mount` so the lifecycle sees it. The kernel buffers pre-mount mocks for you.

### Mocking a capability — worked example

`notes.capyx` declares `capability Store { fn seed(); fn next(items) }` and the
handler's `mount()` calls `store.seed()`. Test the view against any data with no
real store:

```capytest
suite "Notes with a mocked Store"
use ./notes.capyx

scenario "renders notes from a mocked store"
    mock Store.seed returns [{"id":10,"text":"Mocked note"}]
    mount notes
    expect text "Mocked note"
    expect count li 1
    expect called Store.seed 1

scenario "reload re-reads the store"
    mock Store.seed returns seq [[{"id":1,"text":"first"}], [{"id":2,"text":"second"}]]
    mount notes
    expect text "first"
    click "reload from store"
    expect text "second"
    expect called Store.seed 2
```

---

## 3. Running headlessly

```sh
window test demos/capyx/counter.capytest
```

```
  Counter component
  ✓ starts at zero
  ✓ increments on +
  ✓ decrements on -
  ✓ reset returns to zero from any state
  ✓ shows climbing message when positive

  5 passed, 0 failed
```

Exit code is non-zero if any scenario fails, so it drops straight into CI. The
headless runner needs **Node.js** on `PATH` (it executes the kernel under a DOM
shim); the interactive bench does not.

You can also drive the same pipeline from Go — see
[`infra/capytest_run_test.go`](../../infra/capytest_run_test.go), which parses a
suite, compiles the app in harness mode, and asserts the structured results.

---

## 4. The interactive Test Bench

```sh
window test --ui demos/capyx/counter.capyx
```

A window opens with:

- **left** — a picker listing every component in the app;
- **center** — a **live, isolated preview** of the selected component, plus
  live readouts of the rendered text and the handler's state;
- **right** — an **initial-state editor** (one field per state value), **event
  buttons** (one per handler `on` method), and **capability mock editors** (a
  JSON return box per method of each injected capability), plus one-click
  **assertions**;
- **bottom** — the **recorded scenario** as `.capytest` text, a **Run** button
  that executes it and shows per-step ✓/✗, and a pass/fail status line.

The workflow for a non-developer: pick a component, click its buttons in the
preview (each click is recorded), set state or mock a service from the side
panel, then hit **“text contains …”** or **“snapshot state as expectations”** to
record what *should* be true. Press **Run** to verify, and copy the generated
`.capytest` into your repo so CI re-runs it forever.

---

## 5. How the pieces fit

```
app.capyx ──CompileCapyxHarness──▶ __CAPYX_TEST__ registry + meta
                                      │
            capyx_testkit.js (kernel) ┤  mountIsolated · mocks · drivers · assert · runScenario
                                      │
   ┌──────────────────────────────────┴───────────────────────────────┐
   ▼                                                                    ▼
window test suite.capytest                                  window test --ui app.capyx
  (Go: parse .capytest → Node DOM shim → results)             (webview: capyx_testbench.js UI)
```

- [`infra/capyx_testkit.go`](../../infra/capyx_testkit.go) — the harness build +
  introspection meta + bench page assembler.
- [`infra/capytest.go`](../../infra/capytest.go) — the `.capytest` parser.
- [`infra/capytest_run.go`](../../infra/capytest_run.go) — the headless Node runner.
- [`assets/capyx_testkit.js`](../../assets/capyx_testkit.js) — the shared kernel.
- [`assets/capyx_testbench.js`](../../assets/capyx_testbench.js) — the bench UI.

## See also

- [`capyx-reactive-vhco.md`](man-2026-0007-capyx-reactive-apps.md) — the `.capyx` model the
  isolation builds on.
- [`authoring-formats.md`](man-2026-0001-authoring-formats.md) — `.capyx` vs `.htmlx` vs
  `.cs`.
- [`cli.md`](man-2026-0003-cli-reference.md) — the full `window` command reference.

---

## Project Goals and Roadmap Alignment

Alignment is **pending**: the project goals and roadmap are draft and not yet approved. The mapping below is a candidate and is recorded in front matter once both are approved (owner: Olivier, due 2026-12-19).

| Project Goal / Definition Revision | Roadmap Item / Definition Revision | Local Requirement / UC / Change / Task / Update IDs | Relationship and Specific Contribution | Parent Document / Revision | Evidence or Planned Verification |
|---|---|---|---|---|---|
| pending: [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md) (draft rev 1) | pending: [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md) (draft rev 1) | whole document | documents: Authors need to verify components without launching a browser; this explains the `.capytest` format and both test workflows | none (pre-standard document) | review on approval of the goals and roadmap |

## Use-Case Alignment

Alignment is **pending**: the canonical use cases are draft and not yet approved (owner: Olivier, due 2026-12-19).

| Canonical Use Case / Revision | Scenario IDs | Local Requirement / UC / Task / Test / Update IDs | Relationship / Specific Contribution | Evidence / Gap |
|---|---|---|---|---|
| pending: [USECASE-2026-0004](../use-cases/usecase-2026-0004-test-capyx-components-headlessly.md) (draft rev 1) | to be mapped | whole document | documents: the canonical journey for headless component testing | gap: use case not yet approved |

## Related Documents

- [MAN-2026-0007](man-2026-0007-capyx-reactive-apps.md): the `.capyx` units these tests exercise.
- [USECASE-2026-0004](../use-cases/usecase-2026-0004-test-capyx-components-headlessly.md): the canonical journey for headless component testing.
- [GOALS-2026-0001](../goals/goals-2026-0001-project-goals.md): the draft project goals this document will be aligned to.
- [ROADMAP-2026-0001](../roadmaps/roadmap-2026-0001-product-roadmap.md): the draft roadmap this document will be aligned to.

## Change History

| Revision | Date | Author | Change |
|---|---|---|---|
| 1 | 2026-05-31 | Olivier | Initial document, created as `docs/capyx-testing.md` before the documentation standard was adopted. |
| 2 | 2026-11-19 | Claude (agent, for Olivier) | Migrated to the documentation standard (revision 9): assigned MAN-2026-0008, moved to `docs/manuals/man-2026-0008-capyx-testing.md`, added front matter, visible header, summary, alignment tables, related documents and this history. Body content unchanged apart from rewritten relative links. |
| 3 | 2026-12-07 | Claude (agent, for Olivier) | PROP-2026-0003: `input` fires `change` too and `call` awaits promises (F37); `expect` steps need their argument (F46); headless DOM semantics (F38); async suites awaited. |
