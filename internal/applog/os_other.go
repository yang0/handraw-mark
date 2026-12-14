//go:build !windows

package applog

import (
	"os/exec"
	"runtime"
	"strings"
)

func osVersionString() string {
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("sw_vers", "-productVersion").Output(); err == nil {
			if v := strings.TrimSpace(string(out)); v != "" {
				return "macOS " + v
			}
		}
		return "macOS"
	}
	return runtime.GOOS
}

func displaySummary() string {
	return runtime.GOOS + "/" + runtime.GOARCH
}
