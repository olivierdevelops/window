//go:build windows

package infra

import (
	"os/exec"
	"strconv"
	"time"
)

// setOwnProcessGroup is a no-op on Windows: taskkill /T walks the tree.
func setOwnProcessGroup(cmd *exec.Cmd) {}

// StopProcessTree kills a started command and every process it spawned with
// `taskkill /T /F`. Windows has no SIGTERM equivalent for console programs,
// so grace is unused. Safe to call when the process has already exited.
func StopProcessTree(cmd *exec.Cmd, grace time.Duration) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	pid := strconv.Itoa(cmd.Process.Pid)
	// taskkill fails when the process is already gone; that is not an error.
	_ = exec.Command("taskkill", "/T", "/F", "/PID", pid).Run()
	_ = cmd.Process.Kill()
	return nil
}
