//go:build !windows || nogui

package desktop

const (
	orbCmdSnipRegion = 101
	orbCmdSnipWindow = 102
	orbCmdFullPage   = 103
	orbCmdOpenMain   = 104
	orbCmdHideOrb    = 105
	orbCmdQuit       = 106
	orbCmdGIF        = 107
	orbCmdOpenLogs   = 108
)

func excludeWindowFromCapture(uintptr) bool { return false }

func startNativeWindowDrag(uintptr)          {}
func hideNativeWindow(uintptr)               {}
func showNativeTopmostWindow(uintptr)        {}
func bringNativeWindowToFront(uintptr)       {}
func showOrbContextMenu(uintptr, string) int { return 0 }
