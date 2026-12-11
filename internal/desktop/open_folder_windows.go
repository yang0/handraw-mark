//go:build windows

package desktop

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func buildWindowsExplorerCmdLine(path string, isDir bool) string {
	clean := filepath.Clean(path)
	if abs, err := filepath.Abs(clean); err == nil {
		clean = abs
	}
	// Strip any stray quotes just in case; Windows paths cannot legally contain them.
	clean = strings.ReplaceAll(clean, `"`, "")
	if isDir {
		return fmt.Sprintf(`explorer.exe "%s"`, clean)
	}
	return fmt.Sprintf(`explorer.exe /select,"%s"`, clean)
}

func openFolderPlatform(path string, isDir bool) error {
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CmdLine: buildWindowsExplorerCmdLine(path, isDir),
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
