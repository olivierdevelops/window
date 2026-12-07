"""Lifecycle demo: the backend keeps the window open while there are unsaved changes.

window_events: true makes the window
  * send window:ready / focus / blur / resize / closed as one-way events, and
  * ask window:close_requested before closing; reply {"cancel": true} to keep it open.
"""
import asyncio
from client import App, ResponseWriter

app = App()
state = {"dirty": False}


@app.handle("set_dirty")
async def set_dirty(req: dict, rw: ResponseWriter):
    state["dirty"] = bool(req.get("dirty"))
    await rw.send({"dirty": state["dirty"]})


@app.handle("window:close_requested")
async def close_requested(req: dict, rw: ResponseWriter):
    if state["dirty"]:
        await rw.send({"cancel": True})            # keep the window open
        await app.publish("confirm_close", {})     # let the page ask the user
    else:
        await rw.send({"cancel": False})


@app.handle("discard_and_close")
async def discard_and_close(req: dict, rw: ResponseWriter):
    await rw.send({"ok": True})
    await app.close_window()                       # closes without asking again


# One-way lifecycle events: handle them, but never reply.
for name in ("window:ready", "window:focus", "window:blur", "window:resize", "window:closed"):
    async def log_event(req: dict, rw: ResponseWriter, name=name):
        print(f"[lifecycle] {name} {req}", flush=True)
        await app.publish("lifecycle_log", {"line": f"{name} {req}"})
    app.handle(name)(log_event)


async def main():
    await app.run()
    await asyncio.Event().wait()


if __name__ == "__main__":
    asyncio.run(main())
