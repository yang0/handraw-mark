//go:build !windows

package desktop

import "os/exec"

func hideCmdWindow(_ *exec.Cmd) {}
