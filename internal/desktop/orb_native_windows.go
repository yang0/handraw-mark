//go:build windows && !nogui

package desktop

import (
	"syscall"
	"unsafe"

	"github.com/yang0/handraw-mark/internal/i18n"
)

var (
	procReleaseCapture      = user32HK.NewProc("ReleaseCapture")
	procSendMessageW        = user32HK.NewProc("SendMessageW")
	procCreatePopupMenu     = user32HK.NewProc("CreatePopupMenu")
	procAppendMenuW         = user32HK.NewProc("AppendMenuW")
	procDestroyMenu         = user32HK.NewProc("DestroyMenu")
	procTrackPopupMenu      = user32HK.NewProc("TrackPopupMenu")
	procGetCursorPos        = user32HK.NewProc("GetCursorPos")
	procSetForegroundWindow = user32HK.NewProc("SetForegroundWindow")
	procPostMessageW        = user32HK.NewProc("PostMessageW")
	procShowWindow          = user32HK.NewProc("ShowWindow")
	procSetWindowPos        = user32HK.NewProc("SetWindowPos")
	procIsIconic            = user32HK.NewProc("IsIconic")
)

const (
	wmNCLButtonDown = 0x00A1
	htCaption       = 2

	swHide           = 0
	swShowNoActivate = 4
	swShow           = 5
	swRestore        = 9
	hwndTopmost      = ^uintptr(0) // -1 (HWND_TOPMOST)
	hwndNoTopmost    = ^uintptr(1) // -2 (HWND_NOTOPMOST)
	swpNoSize        = 0x0001
	swpNoMove        = 0x0002
	swpNoActivate    = 0x0010
	swpShowWindow    = 0x0040
	swpHideWindow    = 0x0080

	mfString     = 0x0000
	mfSeparator  = 0x0800
	tpmLeftAlign = 0x0000
	tpmTopAlign  = 0x0000
	tpmReturnCmd = 0x0100
	tpmRightBtn  = 0x0002
	wmNull       = 0x0000
)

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

var procSetWindowDisplayAffinity = user32HK.NewProc("SetWindowDisplayAffinity")

func excludeWindowFromCapture(hwnd uintptr) bool {
	const excludeFromCapture = 0x11
	ok, _, _ := procSetWindowDisplayAffinity.Call(hwnd, excludeFromCapture)
	return ok != 0
}

type winPoint struct {
	X, Y int32
}

// startNativeWindowDrag hands window dragging directly to Windows DWM (zero-latency).
func startNativeWindowDrag(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	procReleaseCapture.Call()
	procSendMessageW.Call(hwnd, wmNCLButtonDown, htCaption, 0)
}

// hideNativeWindow forcefully removes topmost + hides a transparent WebView2 HWND on Windows.
func hideNativeWindow(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	procSetWindowPos.Call(hwnd, hwndNoTopmost, 0, 0, 0, 0, swpHideWindow|swpNoMove|swpNoSize|swpNoActivate)
	procShowWindow.Call(hwnd, swHide)
}

// showNativeTopmostWindow restores visibility + HWND_TOPMOST on Windows without stealing foreground focus.
func showNativeTopmostWindow(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	procShowWindow.Call(hwnd, swShowNoActivate)
	procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpShowWindow|swpNoMove|swpNoSize|swpNoActivate)
}

// bringNativeWindowToFront restores a hidden or minimized window and raises it reliably to the foreground.
func bringNativeWindowToFront(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	iconic, _, _ := procIsIconic.Call(hwnd)
	if iconic != 0 {
		procShowWindow.Call(hwnd, swRestore)
	} else {
		procShowWindow.Call(hwnd, swShow)
	}
	ok, _, _ := procSetForegroundWindow.Call(hwnd)
	if ok == 0 {
		// Fallback Z-order nudge if Windows foreground lock was still active.
		procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpShowWindow|swpNoMove|swpNoSize)
		procSetWindowPos.Call(hwnd, hwndNoTopmost, 0, 0, 0, 0, swpShowWindow|swpNoMove|swpNoSize)
		procSetForegroundWindow.Call(hwnd)
	}
}

// showOrbContextMenu displays a localized native Windows right-click menu outside the small orb bounds.
func showOrbContextMenu(hwnd uintptr, lang string) int {
	if hwnd == 0 {
		return 0
	}
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return 0
	}
	defer procDestroyMenu.Call(hMenu)

	ns := i18n.Get(lang)
	addItem := func(id uintptr, label string) {
		p, _ := syscall.UTF16PtrFromString(label)
		procAppendMenuW.Call(hMenu, mfString, id, uintptr(unsafe.Pointer(p)))
	}
	addSep := func() {
		procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)
	}

	addItem(orbCmdSnipRegion, ns.OrbSnip)
	addItem(orbCmdSnipWindow, ns.OrbPasteClipboard)
	addItem(orbCmdFullPage, ns.OrbScrollCapture)
	addItem(orbCmdGIF, i18n.GIF(lang).Record)
	addSep()
	addItem(orbCmdOpenMain, ns.OrbOpenBoard)
	addItem(orbCmdOpenLogs, ns.TrayOpenLogs)
	addSep()
	addItem(orbCmdHideOrb, ns.OrbHideOrb)
	addItem(orbCmdQuit, ns.OrbQuit)

	var pt winPoint
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(
		hMenu,
		tpmLeftAlign|tpmTopAlign|tpmReturnCmd|tpmRightBtn,
		uintptr(pt.X),
		uintptr(pt.Y),
		0,
		hwnd,
		0,
	)
	procPostMessageW.Call(hwnd, wmNull, 0, 0)
	return int(cmd)
}
