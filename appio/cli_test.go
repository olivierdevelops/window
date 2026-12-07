package appio

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// vhco:test cli.parse -- a fatal error (missing config) reaches stderr and exits 1 even with info logs silenced (F18, T-B18)
func TestParseCLI_FatalReachesStderr(t *testing.T) {
	if os.Getenv("APPIO_FATAL_CHILD") == "1" {
		os.Args = []string{"window", "/nonexistent/dir/window.yaml"}
		ParseCLI()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestParseCLI_FatalReachesStderr$")
	cmd.Env = append(os.Environ(), "APPIO_FATAL_CHILD=1", "DEBUG=")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 1 {
		t.Fatalf("exit = %v, want status 1", err)
	}
	if !strings.Contains(stderr.String(), "window.yaml") {
		t.Errorf("stderr = %q, want the error", stderr.String())
	}
}
