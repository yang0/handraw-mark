//go:build windows

package updater

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// scheduleSelfReplace performs a direct NTFS atomic rename-swap in Go without spawning
// temporary .cmd/.bat helper scripts or cmd.exe, which avoids antivirus false positives.
// On Windows, a running executable cannot be overwritten in-place, but it CAN be renamed.
func swapExecutableFiles(exePath, newExePath string) (string, error) {
	exeDir := filepath.Dir(exePath)
	cleanupOldBackupsInDir(exeDir)

	backupPath := filepath.Join(exeDir, "handraw-mark.prev.exe")
	if _, err := os.Stat(backupPath); err == nil {
		backupPath = filepath.Join(exeDir, fmt.Sprintf("handraw-mark.prev.%d.exe", time.Now().Unix()))
	}

	if err := os.Rename(exePath, backupPath); err != nil {
		return "", fmt.Errorf("move active executable to backup: %w", err)
	}
	if err := os.Rename(newExePath, exePath); err != nil {
		_ = os.Rename(backupPath, exePath)
		return "", fmt.Errorf("install updated executable: %w", err)
	}
	return backupPath, nil
}

func scheduleSelfReplace(exePath, newExePath string, _ int) error {
	if _, err := swapExecutableFiles(exePath, newExePath); err != nil {
		return err
	}
	cmd := exec.Command(exePath)
	cmd.Dir = filepath.Dir(exePath)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("relaunch updated executable: %w", err)
	}
	return nil
}

func cleanupOldBackupsInDir(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := strings.ToLower(ent.Name())
		if name == "handraw-mark.prev.exe" ||
			(strings.HasPrefix(name, "handraw-mark.prev.") && strings.HasSuffix(name, ".exe")) ||
			name == "handraw-mark.download.tmp" {
			_ = os.Remove(filepath.Join(dir, ent.Name()))
		}
	}
}
