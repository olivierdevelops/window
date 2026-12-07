package infra

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// demoClientEvalCheck loads a demo client.py by path and checks that
// ResponseWriter.eval() leaves the request open (done=False) while send()
// still closes it.
const demoClientEvalCheck = `
import asyncio, importlib.util, sys
spec = importlib.util.spec_from_file_location("client", sys.argv[1])
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)
sent = []
async def fake_send(name, data, req_id=None, done=True, eval=None):
    sent.append((done, eval))
async def main():
    rw = mod.ResponseWriter("r1", "f", fake_send)
    await rw.eval("document.title='x'")
    await rw.send({"ok": True})
asyncio.run(main())
assert sent[0] == (False, "document.title='x'"), sent
assert sent[1][0] is True, sent
print("OK")
`

// vhco:test backend.python_client -- rw.eval() sends done=False so a later rw.send() still reaches the page (F50)
func TestDemoClients_EvalKeepsRequestOpen(t *testing.T) {
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not on PATH")
	}
	files, err := filepath.Glob(filepath.Join("..", "demos", "*", "client.py"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no demo clients found: %v", err)
	}
	for _, f := range files {
		out, err := exec.Command(py, "-I", "-c", demoClientEvalCheck, f).CombinedOutput()
		if err != nil || !strings.Contains(string(out), "OK") {
			t.Errorf("%s: %v\n%s", f, err, out)
		}
	}
}
