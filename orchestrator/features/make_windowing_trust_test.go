package orchfeatures

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// trustPasteStub is a minimal page for trustScript: one focused <input> and a
// clipboard that execCommand('paste') writes into the focused textarea.
const trustPasteStub = `
globalThis.window = globalThis;
globalThis.navigator = {};
globalThis.crypto = { randomUUID: function () { return "u"; } };
function El(tag) { this.tagName = tag.toUpperCase(); this.value = ""; this.style = {}; this.selectionStart = 0; this.selectionEnd = 0; this.events = []; }
El.prototype.focus = function () { document.activeElement = this; };
El.prototype.select = function () {};
El.prototype.setSelectionRange = function (s, e) { this.selectionStart = s; this.selectionEnd = e; };
El.prototype.dispatchEvent = function (ev) { this.events.push(ev.type); };
globalThis.Event = function (type) { this.type = type; };
var keydown = [];
var body = new El("body");
body.appendChild = function () {};
body.removeChild = function (n) { if (document.activeElement === n) document.activeElement = body; };
globalThis.document = {
  body: body,
  activeElement: body,
  createElement: function (t) { return new El(t); },
  addEventListener: function (ev, fn) { if (ev === "keydown") keydown.push(fn); },
  execCommand: function (cmd) {
    if (cmd !== "paste") return false;
    var a = document.activeElement;
    if (!a || a.tagName !== "TEXTAREA") return false;
    a.value = "PASTE";
    return true;
  },
};
window.getSelection = function () { return { rangeCount: 0, toString: function () { return ""; } }; };
`

const trustPasteCheck = `
var input = new El("input");
input.value = "hello";
input.focus();
input.setSelectionRange(2, 2);
keydown.forEach(function (fn) { fn({ key: "v", metaKey: true, ctrlKey: false }); });
Promise.resolve().then(function () {}).then(function () {
  var out = [];
  out.push(document.activeElement === input ? "PASS focus" : "FAIL focus: lost to " + document.activeElement.tagName);
  out.push(input.value === "hePASTEllo" ? "PASS value" : "FAIL value: " + input.value);
  out.push(input.selectionStart === 7 && input.selectionEnd === 7 ? "PASS caret" : "FAIL caret: " + input.selectionStart + "," + input.selectionEnd);
  console.log(out.join("\n") + "\nDONE");
});
`

// vhco:test windowing.trust_script -- Cmd/Ctrl+V paste keeps focus in the input and inserts at the original caret (F29)
func TestTrustScript_PasteKeepsFocusAndCaret(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("JavaScriptCore via osascript is only available on macOS")
	}
	osa, err := exec.LookPath("osascript")
	if err != nil {
		t.Skip("osascript not on PATH")
	}
	f := filepath.Join(t.TempDir(), "trust.js")
	src := trustPasteStub + "\n;\n" + trustScript + "\n;\n" + trustPasteCheck
	if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(osa, "-l", "JavaScript", f).CombinedOutput()
	got := string(out)
	if err != nil {
		t.Fatalf("osascript: %v\n%s", err, got)
	}
	for _, line := range strings.Split(got, "\n") {
		if strings.HasPrefix(line, "FAIL") {
			t.Error(line)
		}
	}
	if !strings.Contains(got, "DONE") {
		t.Errorf("script did not finish:\n%s", got)
	}
}
