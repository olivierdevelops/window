package appio

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"webview_gui/assets"
	"webview_gui/domain"
	"webview_gui/infra"
)

// ParseCLI parses command-line arguments and returns an AppConfig ready to run,
// or nil if the command was handled internally (--version, --init, --mac-app).
func ParseCLI() *domain.AppConfig {
	var configPath string
	if len(os.Args) <= 1 {
		configPath = "./window.yaml"
	} else {
		configPath = os.Args[1]
	}

	switch configPath {
	case "-v", "--version":
		fmt.Println("1.3.0")
		return nil

	case "run", "open", "start":
		// Convenience alias so `window run <config>` behaves like
		// `window <config>`. With no config given, default to ./window.yaml.
		// We reassign configPath and fall through to the extension-based
		// loader below (Go switch cases don't fall through, so this just
		// continues after the switch).
		if len(os.Args) > 2 {
			configPath = os.Args[2]
		} else {
			configPath = "./window.yaml"
		}

	case "--init", "-i", "-init":
		dir := ""
		var err error
		if len(os.Args) > 2 {
			dir = os.Args[2]
		} else {
			dir, err = os.Getwd()
			if err != nil {
				fatal(err)
			}
		}
		if err := os.MkdirAll(dir, 0755); err != nil {
			fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "window.yaml"), assets.WindowDefaultYAML, 0666); err != nil {
			fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(dir, "static"), 0755); err != nil {
			fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "static", "index.html"), assets.IndexHTML, 0666); err != nil {
			fatal(err)
		}
		return nil

	case "--mac-app", "-mac-app":
		cfg := "./window.yaml"
		if len(os.Args) > 2 {
			cfg = os.Args[2]
		}
		if err := infra.BuildMacApp(cfg); err != nil {
			fatal(err)
		}
		return nil

	case "test":
		// window test <suite.capytest>      → headless run (CI-friendly)
		// window test --ui <app.capyx>       → open the interactive Test Bench
		return handleTestCommand(os.Args[2:])

	case "--build", "--capy":
		// Explicitly transpile a .window source and run it. The bare form
		// `window app.window` (handled below by extension) does the same.
		if len(os.Args) <= 2 {
			fatal("usage: window <app.window>")
		}
		if os.Getenv("DEBUG") != "1" {
			log.SetOutput(&noLog{})
		}
		cfg, err := loadWindowLang(os.Args[2])
		if err != nil {
			fatal(err)
		}
		return cfg
	}

	if os.Getenv("DEBUG") != "1" {
		log.SetOutput(&noLog{})
	}

	ext := strings.ToLower(filepath.Ext(configPath))
	var cfg *domain.AppConfig
	var err error

	switch ext {
	case ".yaml":
		cfg, err = LoadApp(configPath, false)
	case ".json":
		cfg, err = LoadApp(configPath, true)
	case ".window":
		cfg, err = loadWindowLang(configPath)
	case ".htmlx":
		cfg, err = loadHTMLX(configPath)
	case ".capyx":
		cfg, err = loadCapyx(configPath)
	case ".capytest":
		runCapyTestSuite(configPath) // prints results and exits
		return nil
	case ".cs":
		cfg, err = loadCapyScript(configPath)
	default:
		cfg, err = LoadAppForContentView(configPath)
	}

	if err != nil {
		fatal(err)
	}
	return cfg
}

// loadWindowLang transpiles a .window source — window's own declarative app
// language — into a runnable app and returns its config. The Capy engine is
// the transpiler under the hood; the embedded window.capy library defines the
// language. Generated files (window.yaml + static/*) go to a temp dir.
func loadWindowLang(scriptPath string) (*domain.AppConfig, error) {
	return transpileApp(assets.WindowCapyLib, scriptPath)
}

// loadHTMLX transpiles a .htmlx source — matched-pair, angle-bracket HTML
// (`<tag>…</tag>`) parsed by the embedded htmlx.capy library — into a runnable
// window app. Capy's sequence closers validate tag nesting; the wrapped,
// normalized HTML document becomes static/index.html.
func loadHTMLX(scriptPath string) (*domain.AppConfig, error) {
	src, err := os.ReadFile(scriptPath)
	if err != nil {
		return nil, err
	}
	// Expand HTML-native <component name="…">…</component> definitions into the
	// Capy `define` blocks the htmlx grammar consumes, then evaluate compile-time
	// control flow (<for>/<if>/<switch>), then transpile.
	rewritten, err := infra.RewriteHTMLXComponents(string(src))
	if err != nil {
		return nil, fmt.Errorf("transpile %s: %w", scriptPath, err)
	}
	expanded, err := infra.ExpandControlFlow(rewritten)
	if err != nil {
		return nil, fmt.Errorf("transpile %s: %w", scriptPath, err)
	}
	return transpileSource(assets.HtmlxCapyLib, expanded, scriptPath)
}

// loadCapyx transpiles a .capyx source — a single-file reactive VHCO app (dumb
// `component` views, `handler` state/event units, `capability`/`provide`
// boundaries, an optional `orchestrator`, and `mount` lines) — into a runnable
// window app. The fine-grained signals runtime is inlined into the generated
// static/index.html. Generated files go to a temp dir.
func loadCapyx(scriptPath string) (*domain.AppConfig, error) {
	src, err := os.ReadFile(scriptPath)
	if err != nil {
		return nil, err
	}
	files, err := infra.CompileCapyx(string(src), string(assets.CapyxRuntimeJS))
	if err != nil {
		return nil, fmt.Errorf("transpile %s: %w", scriptPath, err)
	}
	dir, err := writeGeneratedFiles("capyx_*", scriptPath, files)
	if err != nil {
		return nil, err
	}
	return LoadApp(filepath.Join(dir, "window.yaml"), false)
}

// loadCapyScript transpiles a .cs source — a tiny JS-like scripting language
// (let/const/fn/if-else/for-in/while/return/log) parsed by the embedded
// capyscript.capy library — into a runnable window app. The compiled
// JavaScript becomes static/app.js and runs inside a console-style window.
func loadCapyScript(scriptPath string) (*domain.AppConfig, error) {
	return transpileApp(assets.CapyScriptLib, scriptPath)
}

// transpileApp runs a source file through a Capy library, writes the generated
// app files (window.yaml + static/*) to a temp dir, and loads the resulting
// app config.
func transpileApp(library []byte, scriptPath string) (*domain.AppConfig, error) {
	src, err := os.ReadFile(scriptPath)
	if err != nil {
		return nil, err
	}
	return transpileSource(library, string(src), scriptPath)
}

// transpileSource runs an in-memory source string through a Capy library,
// writes the generated app files (window.yaml + static/*) to a temp dir, and
// loads the resulting app config.
func transpileSource(library []byte, src, label string) (*domain.AppConfig, error) {
	files, err := infra.GenerateCapyApp(string(library), src)
	if err != nil {
		return nil, fmt.Errorf("transpile %s: %w", label, err)
	}
	dir, err := writeGeneratedFiles("winapp_*", label, files)
	if err != nil {
		return nil, err
	}
	return LoadApp(filepath.Join(dir, "window.yaml"), false)
}

// handleTestCommand implements `window test …`. With --ui it opens the
// interactive Test Bench for a .capyx app (returning a runnable AppConfig);
// otherwise it runs a .capytest suite headlessly and exits with a CI status.
func handleTestCommand(args []string) *domain.AppConfig {
	ui := false
	var path string
	for _, a := range args {
		if a == "--ui" || a == "-ui" {
			ui = true
		} else if path == "" {
			path = a
		}
	}
	if path == "" {
		fatal("usage: window test <suite.capytest>  |  window test --ui <app.capyx>")
	}
	if os.Getenv("DEBUG") != "1" {
		log.SetOutput(&noLog{})
	}
	if ui {
		cfg, err := loadCapyxBench(path)
		if err != nil {
			fatal(err)
		}
		return cfg
	}
	runCapyTestSuite(path)
	return nil
}

// loadCapyxBench compiles a .capyx app into the interactive Test Bench page and
// loads it as a runnable window app.
func loadCapyxBench(scriptPath string) (*domain.AppConfig, error) {
	src, err := os.ReadFile(scriptPath)
	if err != nil {
		return nil, err
	}
	files, err := infra.CompileCapyxBench(string(src),
		string(assets.CapyxRuntimeJS), string(assets.CapyxTestkitJS), string(assets.CapyxTestbenchJS))
	if err != nil {
		return nil, fmt.Errorf("build test bench for %s: %w", scriptPath, err)
	}
	dir, err := materialize(files)
	if err != nil {
		return nil, err
	}
	return LoadApp(filepath.Join(dir, "window.yaml"), false)
}

// runCapyTestSuite parses a .capytest file, runs every scenario headlessly, and
// exits non-zero if any scenario fails.
func runCapyTestSuite(testPath string) {
	src, err := os.ReadFile(testPath)
	if err != nil {
		fatal(err)
	}
	suite, err := infra.ParseCapyTest(string(src))
	if err != nil {
		fatalf("%s: %v", testPath, err)
	}
	capyxPath := suite.Use
	if capyxPath == "" {
		fatalf("%s: suite has no `use <app.capyx>`", testPath)
	}
	if !filepath.IsAbs(capyxPath) {
		capyxPath = filepath.Join(filepath.Dir(testPath), capyxPath)
	}
	capyxSrc, err := os.ReadFile(capyxPath)
	if err != nil {
		fatalf("read app under test %s: %v", capyxPath, err)
	}
	res, err := infra.RunCapyTest(suite, string(capyxSrc),
		string(assets.CapyxRuntimeJS), string(assets.CapyxTestkitJS), string(assets.CapyxDOMShimJS))
	if err != nil {
		fatal(err)
	}
	printSuiteResult(res)
	if res.Failed > 0 {
		os.Exit(1)
	}
}

// printSuiteResult renders a human-readable pass/fail report to stdout.
func printSuiteResult(res *infra.SuiteResult) {
	if res.Name != "" {
		fmt.Printf("\n  %s\n", res.Name)
	}
	for _, sc := range res.Results {
		mark := "✓"
		if !sc.Ok {
			mark = "✗"
		}
		fmt.Printf("  %s %s\n", mark, sc.Name)
		if !sc.Ok {
			for _, st := range sc.Steps {
				if !st.Ok {
					fmt.Printf("      ✗ %s: %s\n", st.Op, st.Message)
				}
			}
			if sc.Error != "" {
				fmt.Printf("      ! %s\n", sc.Error)
			}
		}
	}
	fmt.Printf("\n  %d passed, %d failed\n\n", res.Passed, res.Failed)
}

// materialize writes a generated file map to an output dir and returns it.
func materialize(files map[string]string) (string, error) {
	return writeGeneratedFiles("capyx_*", "testbench", files)
}

// writeGeneratedFiles writes a compiled app's file map (window.yaml + static/*)
// to disk and returns the directory it landed in. By default that is a fresh
// temp dir named with tempPattern. Set WINDOW_OUT_DIR to redirect output to a
// persistent directory for debugging — each compiled source gets its own
// subdirectory there (named after the source file) so generated YAML/HTML can
// be inspected between runs. When DEBUG=1 or WINDOW_OUT_DIR is set, the chosen
// directory is reported on stderr.
func writeGeneratedFiles(tempPattern, label string, files map[string]string) (string, error) {
	dir, persistent, err := chooseOutputDir(tempPattern, label)
	if err != nil {
		return "", err
	}
	for rel, content := range files {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			return "", err
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			return "", err
		}
	}
	if persistent || os.Getenv("DEBUG") == "1" {
		fmt.Fprintln(os.Stderr, "window: generated app written to", dir)
	}
	return dir, nil
}

// chooseOutputDir decides where generated files go. With WINDOW_OUT_DIR set it
// returns <WINDOW_OUT_DIR>/<label> (persistent=true); otherwise a fresh temp
// dir matching tempPattern (persistent=false).
func chooseOutputDir(tempPattern, label string) (string, bool, error) {
	out := os.Getenv("WINDOW_OUT_DIR")
	if out == "" {
		dir, err := os.MkdirTemp("", tempPattern)
		return dir, false, err
	}
	dir := filepath.Join(out, sanitizeLabel(label))
	if err := os.RemoveAll(dir); err != nil {
		return "", true, err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", true, err
	}
	return dir, true, nil
}

// sanitizeLabel turns a source path into a filesystem-safe subdirectory name.
func sanitizeLabel(label string) string {
	base := filepath.Base(label)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	if base == "" || base == "." || base == "/" {
		return "app"
	}
	return base
}

// fatal reports an error on stderr and exits 1. Unlike log.Fatal it is never
// hidden by the silenced log output (noLog), so a failing command always says
// why (PROP-2026-0003 F18). Info logs (log.Print*) stay hidden unless DEBUG=1.
func fatal(v ...any) {
	fmt.Fprintln(os.Stderr, append([]any{"window:"}, v...)...)
	os.Exit(1)
}

// fatalf is fatal with a format string.
func fatalf(format string, v ...any) {
	fmt.Fprintf(os.Stderr, "window: "+format+"\n", v...)
	os.Exit(1)
}

type noLog struct{}

func (*noLog) Write(p []byte) (int, error) { return len(p), nil }
