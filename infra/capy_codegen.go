package infra

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sync"

	rustbind "github.com/olivierdevelops/capy/rust/gobind"
)

// The Capy engine is Rust compiled to WebAssembly, run in-process on wazero
// (no cgo). Compiling the module costs about half a second, so one Runtime is
// shared for the life of the process and wazero's on-disk compilation cache
// makes later processes start in milliseconds.
var (
	capyOnce    sync.Once
	capyRuntime *rustbind.Runtime
	capyInitErr error
)

func capyEngine(ctx context.Context) (*rustbind.Runtime, error) {
	capyOnce.Do(func() {
		cacheDir := ""
		if base, err := os.UserCacheDir(); err == nil {
			cacheDir = filepath.Join(base, "webview_gui", "capy-wasm")
		}
		// An empty or unusable cache dir falls back to an uncached runtime.
		capyRuntime, capyInitErr = rustbind.NewRuntimeWithCache(ctx, cacheDir)
	})
	return capyRuntime, capyInitErr
}

// NewCapyLibrary validates a Capy library source and returns it ready to run
// scripts. Shared by GenerateCapyApp and the demo tests.
func NewCapyLibrary(librarySrc string) (*rustbind.Library, error) {
	ctx := context.Background()
	rt, err := capyEngine(ctx)
	if err != nil {
		return nil, err
	}
	return rt.NewLibrary(ctx, librarySrc)
}

// outputFileRE reads a library's `output_file "<path>"` directive: where the
// primary output goes when the script writes no file blocks. The Rust engine's
// Go binding does not expose it, so it is read from the library source.
var outputFileRE = regexp.MustCompile(`(?m)^\s*output_file\s+"([^"]+)"`)

// CapyOutputFile returns the library's declared primary output path, or "".
func CapyOutputFile(librarySrc string) string {
	if m := outputFileRE.FindStringSubmatch(librarySrc); m != nil {
		return m[1]
	}
	return ""
}

// GenerateCapyApp compiles a Capy library and runs a .window source through it,
// returning the generated app files (path -> contents): window.yaml, the
// static/ frontend, and any other file blocks the library declares.
//
// The engine runs in a WebAssembly sandbox with no host access, so generation
// cannot touch the environment or filesystem — safe to run on untrusted source.
func GenerateCapyApp(librarySrc, scriptSrc string) (map[string]string, error) {
	lib, err := NewCapyLibrary(librarySrc)
	if err != nil {
		return nil, err
	}
	primary, files, err := lib.RunMulti(context.Background(), scriptSrc)
	if err != nil {
		return nil, err
	}
	if files == nil {
		files = map[string]string{}
	}
	// If the library wrote a primary output, put it at the library's declared
	// output file name.
	if primary != "" {
		if out := CapyOutputFile(librarySrc); out != "" {
			files[out] = primary
		}
	}
	return files, nil
}
