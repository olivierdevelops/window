//go:build darwin

package infra

import (
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
	"webview_gui/domain"
)

// BuildMacApp bundles the running binary into a macOS .app for the given config.
func BuildMacApp(configPath string) error {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("reading config: %w", err)
	}
	var cfg domain.AppConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("parsing config: %w", err)
	}
	if cfg.Title == "" {
		cfg.Title = "App"
	}

	baseDir := filepath.Dir(configPath)
	appName := cfg.Title
	appBundle := macBundleFileName(appName) + ".app"
	macOS := filepath.Join(appBundle, "Contents", "MacOS")
	resources := filepath.Join(appBundle, "Contents", "Resources")

	if err := os.RemoveAll(appBundle); err != nil {
		return err
	}
	for _, dir := range []string{macOS, resources} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	fmt.Println("→ copying binary...")
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolving executable: %w", err)
	}
	self, err = filepath.EvalSymlinks(self)
	if err != nil {
		return fmt.Errorf("resolving symlinks: %w", err)
	}
	binaryDst := filepath.Join(macOS, "window")
	if err := CopyFile(self, binaryDst); err != nil {
		return err
	}
	if err := os.Chmod(binaryDst, 0755); err != nil {
		return err
	}

	fmt.Printf("→ copying config %s\n", filepath.Base(configPath))
	if err := CopyFile(configPath, filepath.Join(macOS, filepath.Base(configPath))); err != nil {
		return err
	}

	for _, bin := range cfg.MacApp.ExtraBinaries {
		src, err := resolveExtraBinary(bin, baseDir, exec.LookPath)
		if err != nil {
			return err
		}
		dst := filepath.Join(macOS, filepath.Base(bin))
		fmt.Printf("→ copying binary %s\n", filepath.Base(bin))
		if err := CopyFile(src, dst); err != nil {
			return err
		}
		if err := os.Chmod(dst, 0755); err != nil {
			return err
		}
	}

	for _, f := range cfg.MacApp.Files {
		src := filepath.Join(baseDir, f)
		dst := filepath.Join(macOS, f)
		fmt.Printf("→ copying file %s\n", f)
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		if err := CopyFile(src, dst); err != nil {
			return err
		}
	}

	for _, d := range cfg.MacApp.Dirs {
		src := filepath.Join(baseDir, d)
		dst := filepath.Join(macOS, d)
		fmt.Printf("→ copying dir %s\n", d)
		if err := CopyDir(src, dst); err != nil {
			return err
		}
	}

	if cfg.MacApp.Icon != "" {
		src := filepath.Join(baseDir, cfg.MacApp.Icon)
		dst := filepath.Join(resources, filepath.Base(cfg.MacApp.Icon))
		fmt.Printf("→ copying icon %s\n", cfg.MacApp.Icon)
		if err := CopyFile(src, dst); err != nil {
			return err
		}
	}

	fmt.Println("→ writing Info.plist...")
	bundleID := "com.window." + macBundleIDSlug(appName)
	iconKey := ""
	if cfg.MacApp.Icon != "" {
		iconKey = fmt.Sprintf(`
    <key>CFBundleIconFile</key>
    <string>%s</string>`, plistEscape(strings.TrimSuffix(filepath.Base(cfg.MacApp.Icon), ".icns")))
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
  "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleName</key>
    <string>%s</string>
    <key>CFBundleDisplayName</key>
    <string>%s</string>
    <key>CFBundleIdentifier</key>
    <string>%s</string>
    <key>CFBundleVersion</key>
    <string>1.0.0</string>
    <key>CFBundleExecutable</key>
    <string>launch</string>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>NSHighResolutionCapable</key>
    <true/>%s
</dict>
</plist>`, plistEscape(appName), plistEscape(appName), plistEscape(bundleID), iconKey)

	if err := os.WriteFile(filepath.Join(appBundle, "Contents", "Info.plist"), []byte(plist), 0644); err != nil {
		return err
	}

	fmt.Println("→ writing launcher...")
	envLines, err := launcherEnvLines(cfg.MacApp.Env)
	if err != nil {
		return err
	}
	launcher := fmt.Sprintf(`#!/bin/bash
DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$DIR"
export PATH="$DIR:$PATH"
%s
exec "$DIR/window" %s
`, envLines, shellSingleQuote(filepath.Base(configPath)))

	launchPath := filepath.Join(macOS, "launch")
	if err := os.WriteFile(launchPath, []byte(launcher), 0755); err != nil {
		return err
	}

	fmt.Printf("\n✓ built %s\n", appBundle)
	fmt.Printf("  open %s\n", shellSingleQuote(appBundle))
	return nil
}

// plistEscape escapes a string for an Info.plist <string> element, so a title
// such as "R&D <beta>" stays valid XML (F21).
func plistEscape(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

// macBundleFileName turns a title into a safe .app file name: path
// separators, ':' and control characters become '-', and leading dots are
// dropped, so the bundle is never created (or RemoveAll'd) anywhere but in
// the current directory (F21).
func macBundleFileName(title string) string {
	name := strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == ':' || r < 0x20 || r == 0x7f {
			return '-'
		}
		return r
	}, title)
	name = strings.TrimSpace(strings.TrimLeft(name, ". "))
	if name == "" {
		return "App"
	}
	return name
}

// macBundleIDSlug makes the last part of a CFBundleIdentifier: lower-case
// ASCII letters, digits and single '-' (Apple allows only [A-Za-z0-9.-]).
func macBundleIDSlug(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	slug := strings.TrimSuffix(b.String(), "-")
	if slug == "" {
		return "app"
	}
	return slug
}

// resolveExtraBinary finds an extra_binaries entry: absolute paths as given,
// paths with a separator relative to the config dir (like files, dirs and
// icon), bare names on PATH (F21).
func resolveExtraBinary(bin, baseDir string, lookPath func(string) (string, error)) (string, error) {
	switch {
	case filepath.IsAbs(bin):
		return bin, nil
	case strings.ContainsRune(bin, '/'):
		return filepath.Join(baseDir, bin), nil
	default:
		src, err := lookPath(bin)
		if err != nil {
			return "", fmt.Errorf("binary %q not found on PATH: %w", bin, err)
		}
		return src, nil
	}
}

// shellSingleQuote quotes s for bash so nothing in it is expanded:
// it's → 'it'\”s' (F21).
func shellSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// envNameRe matches a valid shell variable name.
var envNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// launcherEnvLines renders mac_app.env as `export NAME='value'` lines in a
// stable order. Values are single-quoted, so $VAR, $(cmd) and backticks stay
// literal; a name that is not a shell identifier is an error.
func launcherEnvLines(env map[string]string) (string, error) {
	keys := make([]string, 0, len(env))
	for k := range env {
		if !envNameRe.MatchString(k) {
			return "", fmt.Errorf("mac_app.env: %q is not a valid variable name", k)
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "export %s=%s\n", k, shellSingleQuote(env[k]))
	}
	return b.String(), nil
}
