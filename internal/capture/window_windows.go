//go:build windows

package capture

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/yang0/handraw-mark/internal/targets"
)

var (
	modUser32              = windows.NewLazySystemDLL("user32.dll")
	modGdi32               = windows.NewLazySystemDLL("gdi32.dll")
	procGetWindowRect      = modUser32.NewProc("GetWindowRect")
	procGetWindowDC        = modUser32.NewProc("GetWindowDC")
	procReleaseDC          = modUser32.NewProc("ReleaseDC")
	procPrintWindow        = modUser32.NewProc("PrintWindow")
	procSetProcessDpiAware = modUser32.NewProc("SetProcessDPIAware")

	procCreateCompatibleDC = modGdi32.NewProc("CreateCompatibleDC")
	procSelectObject       = modGdi32.NewProc("SelectObject")
	procDeleteObject       = modGdi32.NewProc("DeleteObject")
	procDeleteDC           = modGdi32.NewProc("DeleteDC")
)

type rectWin struct {
	Left, Top, Right, Bottom int32
}

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type bitmapInfo struct {
	BmiHeader bitmapInfoHeader
	BmiColors [1]uint32
}

const (
	pwRenderFullContent = 0x00000002
	biRGB               = 0
	dibRGBColors        = 0
)

// CaptureWindow captures a visible Windows application window using PrintWindow
// (PW_RENDERFULLCONTENT), which supports hardware-accelerated WebView2 / Electron / D3D apps.
func CaptureWindow(win targets.WindowInfo) (*CaptureResult, error) {
	if win.Handle == 0 {
		return nil, errors.New("invalid window handle")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	procSetProcessDpiAware.Call()

	var r rectWin
	ok, _, _ := procGetWindowRect.Call(win.Handle, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return nil, fmt.Errorf("GetWindowRect failed for %q", win.Title)
	}
	w := int(r.Right - r.Left)
	h := int(r.Bottom - r.Top)
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("window %q has empty dimensions (%dx%d)", win.Title, w, h)
	}

	hdcWin, _, callErr := procGetWindowDC.Call(win.Handle)
	if hdcWin == 0 {
		return nil, fmt.Errorf("GetWindowDC failed: %w", callErr)
	}
	defer procReleaseDC.Call(win.Handle, hdcWin)

	hdcMem, _, callErr := procCreateCompatibleDC.Call(hdcWin)
	if hdcMem == 0 {
		return nil, fmt.Errorf("CreateCompatibleDC failed: %w", callErr)
	}
	defer procDeleteDC.Call(hdcMem)

	hBmp, pix, err := createTopDownDIB32(hdcWin, w, h)
	if err != nil {
		return nil, err
	}
	defer procDeleteObject.Call(hBmp)

	oldObj, _, callErr := procSelectObject.Call(hdcMem, hBmp)
	if oldObj == 0 || oldObj == ^uintptr(0) {
		return nil, fmt.Errorf("SelectObject window bitmap failed: %w", callErr)
	}
	defer procSelectObject.Call(hdcMem, oldObj)

	printed, _, _ := procPrintWindow.Call(win.Handle, hdcMem, pwRenderFullContent)
	if printed == 0 {
		// Retry with standard flag 0
		printed, _, _ = procPrintWindow.Call(win.Handle, hdcMem, 0)
		if printed == 0 {
			return nil, fmt.Errorf("PrintWindow failed for %q", win.Title)
		}
	}
	procGdiFlush.Call()

	// BGRA -> RGBA (force opaque alpha because PrintWindow alpha can be 0 on GDI surfaces)
	img := bgraToRGBA(pix, w, h)

	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}

	return &CaptureResult{
		PNG:        out.Bytes(),
		Width:      w,
		Height:     h,
		DPR:        1,
		SourceKind: "window",
		PageTitle:  win.Title,
	}, nil
}
