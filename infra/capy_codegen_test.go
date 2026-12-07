package infra

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"webview_gui/assets"
)

// vhco:test capy.codegen -- the library's output_file directive is read from its source (the Rust engine binding does not expose it)
func TestCapyOutputFile(t *testing.T) {
	cases := map[string]string{
		"output_file \"static/app.js\"\n":                "static/app.js",
		"# comment\n  output_file \"static/index.html\"": "static/index.html",
		"# output_file \"commented/out\"\n":              "",
		"no directive here":                              "",
	}
	for src, want := range cases {
		if got := CapyOutputFile(src); got != want {
			t.Errorf("CapyOutputFile(%q) = %q, want %q", src, got, want)
		}
	}
	for name, want := range map[string]string{
		"htmlx.capy":      "static/index.html",
		"capyscript.capy": "static/app.js",
	} {
		b, err := os.ReadFile(filepath.Join("..", "assets", name))
		if err != nil {
			t.Fatal(err)
		}
		if got := CapyOutputFile(string(b)); got != want {
			t.Errorf("%s: output_file = %q, want %q", name, got, want)
		}
	}
}

// vhco:test capy.codegen -- a .cs script compiles on the Rust engine: the primary output lands at the library's output_file next to window.yaml
func TestGenerateCapyApp_RustEngine(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "demos", "cs", "fib.cs"))
	if err != nil {
		t.Fatal(err)
	}
	files, err := GenerateCapyApp(string(assets.CapyScriptLib), string(src))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := files["window.yaml"]; !ok {
		t.Errorf("no window.yaml in %v", keys(files))
	}
	if js := files["static/app.js"]; !strings.Contains(js, "function") {
		t.Errorf("static/app.js missing or not JavaScript: %q", js)
	}

	if _, err := GenerateCapyApp("this is not a capy library {{{", "x"); err == nil {
		t.Error("broken library: want an error")
	}
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
