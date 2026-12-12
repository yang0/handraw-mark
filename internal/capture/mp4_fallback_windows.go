//go:build windows

package capture

import (
	"os/exec"
	"syscall"
)

func hideFFmpegWindow(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
