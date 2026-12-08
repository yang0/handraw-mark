//go:build windows

package updater

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

const createNoWindow = 0x08000000

// scheduleSelfReplace spawns a silent detached cmd script that waits for the current PID
// to exit, backs up the old executable to handraw-mark.prev.exe, moves the downloaded binary
// into place, relaunches the app, and removes the temporary helper script.
func scheduleSelfReplace(exePath, newExePath string, pid int) error {
	backupPath := filepath.Join(filepath.Dir(exePath), "handraw-mark.prev.exe")
	scriptPath := filepath.Join(os.TempDir(), fmt.Sprintf("handraw-mark-update-%d.cmd", pid))

	script := fmt.Sprintf(`@echo off
setlocal
set "PID=%d"
set "CUR=%s"
set "NEW=%s"
set "BAK=%s"
set /a TRIES=0
:waitloop
tasklist /FI "PID eq %%PID%%" 2>nul | find "%%PID%%" >nul
if not errorlevel 1 (
  set /a TRIES+=1
  if %%TRIES%% LSS 40 (
    ping -n 2 127.0.0.1 >nul
    goto waitloop
  )
)
if exist "%%BAK%%" del /f /q "%%BAK%%" >nul 2>&1
move /y "%%CUR%%" "%%BAK%%" >nul 2>&1
move /y "%%NEW%%" "%%CUR%%" >nul 2>&1
if errorlevel 1 (
  if not exist "%%CUR%%" if exist "%%BAK%%" move /y "%%BAK%%" "%%CUR%%" >nul 2>&1
  goto cleanup
)
start "" "%%CUR%%"
:cleanup
del /f /q "%%~f0" >nul 2>&1
`, pid, exePath, newExePath, backupPath)

	if err := os.WriteFile(scriptPath, []byte(script), 0o600); err != nil {
		return err
	}
	cmd := exec.Command("cmd.exe", "/C", scriptPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	return cmd.Start()
}
