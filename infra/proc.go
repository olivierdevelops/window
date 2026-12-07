package infra

import (
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"strings"
)

// GetRunScriptCMD builds an exec.Cmd to run the given script string. The
// command starts in its own process group (Unix) so StopProcessTree can stop
// everything the script spawned, e.g. the server under `npm run dev`.
func GetRunScriptCMD(script string, runcmd *string) *exec.Cmd {
	var cmd *exec.Cmd
	switch {
	case runcmd != nil && *runcmd != "":
		parts := strings.Fields(*runcmd + " " + script)
		cmd = exec.Command(parts[0], parts[1:]...)
	case runtime.GOOS == "windows":
		cmd = exec.Command("cmd.exe", "/C", script)
	default:
		cmd = exec.Command("sh", "-c", script)
	}
	setOwnProcessGroup(cmd)
	return cmd
}

// WriterWrapper prefixes each write with a tag for log identification.
type WriterWrapper struct {
	Tag string
	w   io.Writer
}

func (w *WriterWrapper) Write(p []byte) (n int, err error) {
	prefix := fmt.Sprintf("[backend] [%s]: ", w.Tag)
	data := append([]byte(prefix), p...)
	w.w.Write(data)
	return len(p), nil
}

func NewWriterWrapper(tag string, w io.Writer) *WriterWrapper {
	return &WriterWrapper{Tag: tag, w: w}
}
