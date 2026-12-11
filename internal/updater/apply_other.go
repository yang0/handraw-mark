//go:build !windows && !darwin

package updater

import "errors"

func canAutoApplyPlatform() bool { return false }

func scheduleSelfReplace(exePath, newExePath string, pid int) error {
	return errors.New("automatic binary replacement is supported on Windows and macOS .app bundles; please download from GitHub Releases")
}
