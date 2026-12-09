//go:build windows

package main

import (
	"os"
	"syscall"
)

const attachParentProcess = ^uintptr(0) // (DWORD)-1

var (
	modKernel32          = syscall.NewLazyDLL("kernel32.dll")
	procAttachConsole    = modKernel32.NewProc("AttachConsole")
	procGetConsoleWindow = modKernel32.NewProc("GetConsoleWindow")
)

// attachConsoleForCLI attaches a -H windowsgui binary back to its parent
// terminal when invoked explicitly with a CLI subcommand (e.g. --version, help,
// project, capture) without redirected pipes. GUI launches (double-click, open,
// orb, or opening a file/folder path) never spawn or touch a console window.
func attachConsoleForCLI(args []string) {
	if len(args) == 0 {
		return
	}
	switch args[0] {
	case "open", "gui", "orb":
		return
	}
	if _, err := os.Stat(args[0]); err == nil {
		return
	}

	// Preserve existing redirected pipes/files (critical for `handraw-mark mcp` stdio).
	if st, err := os.Stdout.Stat(); err == nil && (st.Mode()&os.ModeCharDevice) == 0 && st.Size() >= 0 {
		// Check whether stdout handle is already valid (pipe or disk file)
		h, _ := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
		if h != 0 && h != syscall.InvalidHandle {
			if ft, _ := syscall.GetFileType(h); ft == syscall.FILE_TYPE_PIPE || ft == syscall.FILE_TYPE_DISK {
				return
			}
		}
	}

	if w, _, _ := procGetConsoleWindow.Call(); w != 0 {
		return
	}
	r, _, _ := procAttachConsole.Call(attachParentProcess)
	if r == 0 {
		return
	}

	if out, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
		os.Stdout = out
		os.Stderr = out
	}
	if in, err := os.OpenFile("CONIN$", os.O_RDONLY, 0); err == nil {
		os.Stdin = in
	}
}
