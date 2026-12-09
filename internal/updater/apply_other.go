//go:build !windows

package updater

import "errors"

func scheduleSelfReplace(exePath, newExePath string, pid int) error {
	return errors.New("automatic binary replacement is currently supported on Windows; please download from GitHub Releases")
}

func cleanupOldBackupsInDir(dir string) {}
