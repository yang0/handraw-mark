//go:build !windows

package capture

import "os/exec"

func hideFFmpegWindow(_ *exec.Cmd) {}
