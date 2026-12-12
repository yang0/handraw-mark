//go:build darwin

package updater

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func canAutoApplyPlatform() bool {
	exePath, err := os.Executable()
	if err != nil {
		return false
	}
	if resolved, rErr := filepath.EvalSymlinks(exePath); rErr == nil {
		exePath = resolved
	}
	return macAppBundleRoot(exePath) != ""
}

// scheduleSelfReplace replaces the running .app bundle from the downloaded macOS zip,
// ensures executable permissions, clears com.apple.quarantine so macOS 15+/26 Gatekeeper
// on Apple Silicon (M1-M6) does not re-prompt, and relaunches the updated .app bundle.
func scheduleSelfReplace(exePath, stagedZipPath string, _ int) error {
	app := macAppBundleRoot(exePath)
	if app == "" {
		return errors.New("automatic macOS update requires running inside a .app bundle")
	}

	tmp := app + ".new"
	_ = os.RemoveAll(tmp)
	if err := unzipMacAppBundle(stagedZipPath, tmp); err != nil {
		_ = os.RemoveAll(tmp)
		return fmt.Errorf("extract macOS update bundle: %w", err)
	}

	entries, err := os.ReadDir(tmp)
	if err != nil {
		_ = os.RemoveAll(tmp)
		return err
	}
	var inner string
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), ".app") {
			inner = filepath.Join(tmp, e.Name())
			break
		}
	}
	if inner == "" {
		_ = os.RemoveAll(tmp)
		return errors.New("macOS update archive does not contain a .app bundle")
	}

	exeName := filepath.Base(exePath)
	innerExe := filepath.Join(inner, "Contents", "MacOS", exeName)
	if err := os.Chmod(innerExe, 0o755); err != nil {
		_ = os.RemoveAll(tmp)
		return fmt.Errorf("set executable permission on updated binary: %w", err)
	}

	old := app + ".old"
	_ = os.RemoveAll(old)
	if err := os.Rename(app, old); err != nil {
		_ = os.RemoveAll(tmp)
		return fmt.Errorf("backup active .app bundle: %w", err)
	}
	if err := os.Rename(inner, app); err != nil {
		_ = os.Rename(old, app)
		_ = os.RemoveAll(tmp)
		return fmt.Errorf("install updated .app bundle: %w", err)
	}
	_ = os.RemoveAll(tmp)
	_ = os.RemoveAll(old)
	_ = os.Remove(stagedZipPath)

	// Clear quarantine xattr on macOS so Gatekeeper does not re-prompt after self-update.
	_ = exec.Command("xattr", "-dr", "com.apple.quarantine", app).Run()

	targetExe := filepath.Join(app, "Contents", "MacOS", exeName)
	cmd := exec.Command("open", "-n", "--env", "HANDRAW_MARK_UPDATE_RESTART=1", app)
	if err := cmd.Start(); err != nil {
		fallback := exec.Command(targetExe)
		fallback.Dir = filepath.Dir(targetExe)
		fallback.Env = append(os.Environ(), "HANDRAW_MARK_UPDATE_RESTART=1")
		if fErr := fallback.Start(); fErr != nil {
			return fmt.Errorf("relaunch updated .app bundle: %w", fErr)
		}
	}
	return nil
}
