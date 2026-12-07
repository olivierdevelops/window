//go:build !windows

package orchusecases

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"webview_gui/domain"
	"webview_gui/features"
)

// vhco:test run_modes.cleanup -- SIGTERM runs cleanup (closes the bridge) and exits 143 (F12, T-B12)
func TestWatchSignals_SIGTERM(t *testing.T) {
	c := MakeCleanup()
	closed := make(chan struct{})
	c.Add(func() { close(closed) })
	codes := make(chan int, 1)
	stop := MakeWatchSignals(c, func(code int) { codes <- code })
	defer stop()

	syscall.Kill(os.Getpid(), syscall.SIGTERM)
	select {
	case code := <-codes:
		if code != 143 {
			t.Errorf("exit = %d, want 143", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("signal not handled")
	}
	select {
	case <-closed:
	default:
		t.Error("cleanup did not run before exit")
	}
}

// vhco:test run_modes.proxy -- with proxy_command, initWindow runs and the command's whole tree is stopped when the window closes (F13, F15, T-B13, T-B15)
func TestRunProxyMode_ProxyCommand(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	r := &runRecorder{}
	cfg := &domain.AppConfig{
		ProxyTarget:  "http://127.0.0.1:19996",
		ProxyCommand: "sleep 300 & echo $! > " + pidFile + "; wait",
	}
	srv := fakeSrvForMode(r, 18092)
	srv.WaitForServer = func(string) error {
		for i := 0; i < 200; i++ { // "server is up" once the script has started
			if _, err := os.Stat(pidFile); err == nil {
				return nil
			}
			time.Sleep(10 * time.Millisecond)
		}
		return nil
	}
	MakeRunProxyMode(fakeWinForMode(r, "h1"), srv, fakeInitWindow(r), MakeCleanup())(cfg)

	if !r.initCalled {
		t.Error("initWindow not called in the proxy_command branch")
	}
	b, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	eventually(t, "proxy command's child still running after the window closed", func() bool {
		return syscall.Kill(pid, 0) != nil
	})
}

// vhco:test controlled.exit -- when the controller exits, we exit with its code and remove the control socket file (F22, T-B22)
func TestRunControlledMode_ControllerExit(t *testing.T) {
	codes := captureExit(t)
	sock := filepath.Join(t.TempDir(), "ctl.sock")
	if err := os.WriteFile(sock, nil, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WINDOW_CONTROL_SOCK_PATH", sock)
	ctrl := features.ControlledMode{
		Events:                newFakeSink().sink(),
		StartManagementSocket: func(string, features.WindowCommandExecutor) error { return nil },
	}
	go MakeRunControlledMode(newCtlWin().windowing(), ctrl, MakeCleanup())(&domain.AppConfig{ControlledScript: "exit 3"})

	select {
	case code := <-codes:
		if code != 3 {
			t.Errorf("exit = %d, want 3", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("controller exit not handled")
	}
	if _, err := os.Stat(sock); !os.IsNotExist(err) {
		t.Errorf("control socket file left behind: %v", err)
	}
}
