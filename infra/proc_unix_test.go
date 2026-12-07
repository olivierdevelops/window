//go:build !windows

package infra

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// vhco:test proc.stop_process_tree -- SIGTERM to the script's process group also stops grandchildren (F13, T-B13)
func TestStopProcessTree_KillsGrandchildren(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	cmd := GetRunScriptCMD("sleep 300 & echo $! > "+pidFile+"; wait", nil)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := make(chan struct{})
	go func() { cmd.Wait(); close(waited) }()

	var pid int
	for i := 0; i < 200 && pid == 0; i++ {
		if b, err := os.ReadFile(pidFile); err == nil {
			pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
		}
		if pid == 0 {
			time.Sleep(10 * time.Millisecond)
		}
	}
	if pid == 0 {
		t.Fatal("script did not report the grandchild pid")
	}
	if err := syscall.Kill(pid, 0); err != nil {
		t.Fatalf("grandchild not running before stop: %v", err)
	}

	if err := StopProcessTree(cmd, 2*time.Second); err != nil {
		t.Fatal(err)
	}
	<-waited
	gone := false
	for i := 0; i < 200 && !gone; i++ {
		gone = syscall.Kill(pid, 0) != nil
		if !gone {
			time.Sleep(10 * time.Millisecond)
		}
	}
	if !gone {
		syscall.Kill(pid, syscall.SIGKILL)
		t.Fatalf("grandchild sleep (pid %d) survived StopProcessTree", pid)
	}

	// Already exited: still safe.
	if err := StopProcessTree(cmd, time.Second); err != nil {
		t.Errorf("second stop: %v", err)
	}
}

// vhco:test backend_bridge.close -- SocketServer.Close stops the backend's whole process tree, and returns well before the grace period (PROP-2026-0003 F12/F13 integration)
func TestSocketServer_CloseStopsBackendTree(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	cmd := GetRunScriptCMD("sleep 300 & echo $! > "+pidFile+"; wait", nil)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var pid int
	for i := 0; i < 200 && pid == 0; i++ {
		if b, err := os.ReadFile(pidFile); err == nil {
			pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
		}
		if pid == 0 {
			time.Sleep(10 * time.Millisecond)
		}
	}
	if pid == 0 {
		t.Fatal("script did not report the grandchild pid")
	}

	ss := &SocketServer{cmd: cmd}
	start := time.Now()
	ss.Close()
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("Close took %v; the leader should be reaped, not waited out", d)
	}
	gone := false
	for i := 0; i < 200 && !gone; i++ {
		gone = syscall.Kill(pid, 0) != nil
		if !gone {
			time.Sleep(10 * time.Millisecond)
		}
	}
	if !gone {
		syscall.Kill(pid, syscall.SIGKILL)
		t.Fatal("grandchild survived SocketServer.Close")
	}
}
