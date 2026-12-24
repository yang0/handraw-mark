//go:build !windows

package desktop

import (
	"errors"
	"os/exec"
)

func hideCmdWindow(_ *exec.Cmd) {}

func setClipboardFileDropWindows(_ []string) error {
	return errors.New("windows only")
}

func setClipboardTextWindows(_ string) error {
	return errors.New("windows only")
}

func setClipboardPNGWindows(_ []byte) error {
	return errors.New("windows only")
}
