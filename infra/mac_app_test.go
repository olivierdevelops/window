//go:build darwin

package infra

import (
	"encoding/xml"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// vhco:test mac_app.build -- plist strings are XML-escaped and still parse (F21, T-B21)
func TestPlistEscape(t *testing.T) {
	got := plistEscape(`R&D <beta> "x"`)
	if strings.ContainsAny(strings.ReplaceAll(got, "&amp;", ""), "<>") || !strings.Contains(got, "&amp;") {
		t.Errorf("plistEscape = %q", got)
	}
	var v struct {
		S string `xml:"string"`
	}
	if err := xml.Unmarshal([]byte("<dict><string>"+got+"</string></dict>"), &v); err != nil || v.S != `R&D <beta> "x"` {
		t.Errorf("round trip = %q, %v", v.S, err)
	}
}

// vhco:test mac_app.build -- the .app name has no path separators and the bundle id is an ASCII slug (F21, T-B21)
func TestMacBundleNames(t *testing.T) {
	for in, want := range map[string]string{
		"My App":       "My App",
		"a/b":          "a-b",
		"../../etc":    "-..-etc",
		"x:y\\z":       "x-y-z",
		"":             "App",
		"...":          "App",
		"Café R&D/2.0": "Café R&D-2.0",
	} {
		if got := macBundleFileName(in); got != want {
			t.Errorf("macBundleFileName(%q) = %q, want %q", in, got, want)
		}
		if strings.ContainsAny(macBundleFileName(in), "/\\") {
			t.Errorf("macBundleFileName(%q) has a separator", in)
		}
	}
	for in, want := range map[string]string{
		"My App":       "my-app",
		"R&D / Tools!": "r-d-tools",
		"Café":         "caf",
		"日本":           "app",
	} {
		if got := macBundleIDSlug(in); got != want {
			t.Errorf("macBundleIDSlug(%q) = %q, want %q", in, got, want)
		}
	}
}

// vhco:test mac_app.build -- extra_binaries with a '/' resolve against the config dir; bare names use PATH (F21, T-B21)
func TestResolveExtraBinary(t *testing.T) {
	look := func(name string) (string, error) {
		if name == "python3" {
			return "/usr/bin/python3", nil
		}
		return "", exec.ErrNotFound
	}
	cases := []struct{ in, want string }{
		{"/opt/bin/tool", "/opt/bin/tool"},
		{"bin/tool", "/cfg/dir/bin/tool"},
		{"./tool", "/cfg/dir/tool"},
		{"python3", "/usr/bin/python3"},
	}
	for _, c := range cases {
		got, err := resolveExtraBinary(c.in, "/cfg/dir", look)
		if err != nil || got != c.want {
			t.Errorf("resolveExtraBinary(%q) = %q, %v, want %q", c.in, got, err, c.want)
		}
	}
	if _, err := resolveExtraBinary("missing", "/cfg/dir", look); !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("missing binary: err = %v", err)
	}
}

// vhco:test mac_app.build -- env values are single-quoted so bash expands nothing; bad names are rejected (F21, T-B21)
func TestLauncherEnvLines(t *testing.T) {
	lines, err := launcherEnvLines(map[string]string{
		"B": `$(rm -rf ~) "$HOME" it's`,
		"A": "plain",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "export A='plain'\nexport B='$(rm -rf ~) \"$HOME\" it'\\''s'\n"
	if lines != want {
		t.Errorf("lines = %q, want %q", lines, want)
	}
	// bash must read the value back verbatim.
	out, err := exec.Command("bash", "-c", lines+`printf %s "$B"`).Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `$(rm -rf ~) "$HOME" it's` {
		t.Errorf("bash read %q", out)
	}
	if _, err := launcherEnvLines(map[string]string{"BAD NAME": "x"}); err == nil {
		t.Error("invalid env name accepted")
	}
}
