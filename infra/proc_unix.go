//go:build !windows

package infra

import (
	"errors"
	"os/exec"
	"syscall"
	"time"
)

// setOwnProcessGroup makes the command the leader of a new process group, so
// the whole tree can be signalled through -pgid.
func setOwnProcessGroup(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
}

// StopProcessTree stops a started command and everything it spawned: SIGTERM
// to its process group, then SIGKILL once grace has passed. A command started
// without its own group gets the signals on its pid only. It is safe to call
// when the process (or the whole group) has already exited.
func StopProcessTree(cmd *exec.Cmd, grace time.Duration) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	target := cmd.Process.Pid
	if cmd.SysProcAttr != nil && cmd.SysProcAttr.Setpgid {
		target = -target
	}
	if err := syscall.Kill(target, syscall.SIGTERM); err != nil {
		if errors.Is(err, syscall.ESRCH) {
			return nil // already gone
		}
		return err
	}
	deadline := time.Now().Add(grace)
	for time.Now().Before(deadline) {
		// Signal 0 only checks existence. An unreaped zombie leader still
		// counts, so a caller that never Waits pays the full grace period.
		if err := syscall.Kill(target, 0); errors.Is(err, syscall.ESRCH) {
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := syscall.Kill(target, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	return nil
}
