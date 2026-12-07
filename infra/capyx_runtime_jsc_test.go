package infra

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"webview_gui/assets"
)

// capyx_runtime_jsc_test.go — runs the JavaScript tests under infra/testdata
// in JavaScriptCore via `osascript -l JavaScript` (macOS ships it; node is not
// required). Each script prints PASS/FAIL lines and a final DONE sentinel.

// runJSC concatenates the parts into one script, runs it in JavaScriptCore and
// fails the test on any FAIL line or a missing DONE (e.g. a promise that never
// settled). Skips when osascript is unavailable.
func runJSC(t *testing.T, parts ...string) string {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("JavaScriptCore via osascript is only available on macOS")
	}
	osa, err := exec.LookPath("osascript")
	if err != nil {
		t.Skip("osascript not on PATH")
	}
	f := filepath.Join(t.TempDir(), "test.js")
	if err := os.WriteFile(f, []byte(strings.Join(parts, "\n;\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(osa, "-l", "JavaScript", f).CombinedOutput()
	got := string(out)
	if err != nil {
		t.Fatalf("osascript failed: %v\n%s", err, got)
	}
	for _, line := range strings.Split(got, "\n") {
		if strings.HasPrefix(line, "FAIL") {
			t.Error(line)
		}
	}
	if !strings.Contains(got, "\nDONE") && !strings.HasPrefix(got, "DONE") {
		t.Errorf("script did not finish (missing DONE):\n%s", got)
	}
	if testing.Verbose() {
		t.Log(got)
	}
	return got
}

func readTestdata(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// vhco:test capyx.runtime -- disposed effects never run, array mutators, $i, duplicate keys, region disposal, ownKeys tracking and DOM shim semantics (F30–F34, F38)
func TestCapyxRuntimeJS(t *testing.T) {
	runJSC(t,
		readTestdata(t, "jsc_prelude.js"),
		string(assets.CapyxDOMShimJS),
		string(assets.CapyxRuntimeJS),
		readTestdata(t, "capyx_runtime_test.js"),
	)
}

// vhco:test init_window.backend_js -- BACKEND.call: page-chosen event id, type:eval replies, rejection on binding failure, listener removal, error passing, safe console (F24–F28)
func TestBackendJS(t *testing.T) {
	runJSC(t,
		readTestdata(t, "jsc_prelude.js"),
		readTestdata(t, "backend_stub.js"),
		string(assets.BackendJS),
		readTestdata(t, "backend_test.js"),
	)
}

// vhco:test capyx.testkit -- compiled app under the kit: <select> input updates state, async call steps are awaited, bench records one step per click; F30–F32 end to end (F36, F37)
func TestCapyxKitJS(t *testing.T) {
	harnessJS, err := CompileCapyxHarnessJS(readTestdata(t, "capyx_kit_test.capyx"), string(assets.CapyxRuntimeJS))
	if err != nil {
		t.Fatalf("harness: %v", err)
	}
	runJSC(t,
		readTestdata(t, "jsc_prelude.js"),
		string(assets.CapyxDOMShimJS),
		string(assets.CapyxRuntimeJS),
		harnessJS,
		string(assets.CapyxTestkitJS),
		string(assets.CapyxTestbenchJS),
		readTestdata(t, "capyx_kit_test.js"),
	)
}

// vhco:test capyx.runtime -- every demos/capyx/*.capytest suite still passes on the changed runtime, shim and kit (JavaScriptCore, no node)
func TestCapyxDemoSuitesJSC(t *testing.T) {
	suites, _ := filepath.Glob(filepath.Join("..", "demos", "capyx", "*.capytest"))
	if len(suites) == 0 {
		t.Skip("no demo suites")
	}
	for _, sp := range suites {
		sp := sp
		t.Run(filepath.Base(sp), func(t *testing.T) {
			src, err := os.ReadFile(sp)
			if err != nil {
				t.Fatal(err)
			}
			suite, err := ParseCapyTest(string(src))
			if err != nil {
				t.Fatal(err)
			}
			app, err := os.ReadFile(filepath.Join(filepath.Dir(sp), suite.Use))
			if err != nil {
				t.Fatal(err)
			}
			harnessJS, err := CompileCapyxHarnessJS(string(app), string(assets.CapyxRuntimeJS))
			if err != nil {
				t.Fatal(err)
			}
			suiteJSON, err := json.Marshal(suite)
			if err != nil {
				t.Fatal(err)
			}
			driver := "Promise.resolve(CAPYX_TEST_KIT.runSuite(" + string(suiteJSON) + ")).then(function (o) {\n" +
				"  var lines = [];\n" +
				"  o.results.forEach(function (r) {\n" +
				"    var bad = r.steps.filter(function (s) { return !s.ok; }).map(function (s) { return s.op + ': ' + s.message; });\n" +
				"    lines.push((r.ok ? 'PASS ' : 'FAIL ') + r.name + (r.ok ? '' : ': ' + (r.error || '') + ' ' + bad.join('; ')));\n" +
				"  });\n" +
				"  console.log(lines.join('\\n') + '\\nDONE');\n" +
				"});\n"
			runJSC(t,
				readTestdata(t, "jsc_prelude.js"), // timers, which osascript's JSC lacks
				string(assets.CapyxDOMShimJS),
				string(assets.CapyxRuntimeJS),
				harnessJS,
				string(assets.CapyxTestkitJS),
				driver,
			)
		})
	}
}
