//go:build windows

package capture

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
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

	procCreateCompatibleDC     = modGdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = modGdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject           = modGdi32.NewProc("SelectObject")
	procDeleteObject           = modGdi32.NewProc("DeleteObject")
	procDeleteDC               = modGdi32.NewProc("DeleteDC")
	procGetDIBits              = modGdi32.NewProc("GetDIBits")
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

	hdcWin, _, _ := procGetWindowDC.Call(win.Handle)
	if hdcWin == 0 {
		return nil, errors.New("GetWindowDC failed")
	}
	defer procReleaseDC.Call(win.Handle, hdcWin)

	hdcMem, _, _ := procCreateCompatibleDC.Call(hdcWin)
	if hdcMem == 0 {
		return nil, errors.New("CreateCompatibleDC failed")
	}
	defer procDeleteDC.Call(hdcMem)

	hBmp, _, _ := procCreateCompatibleBitmap.Call(hdcWin, uintptr(w), uintptr(h))
	if hBmp == 0 {
		return nil, errors.New("CreateCompatibleBitmap failed")
	}
	defer procDeleteObject.Call(hBmp)

	oldObj, _, _ := procSelectObject.Call(hdcMem, hBmp)
	defer procSelectObject.Call(hdcMem, oldObj)

	printed, _, _ := procPrintWindow.Call(win.Handle, hdcMem, pwRenderFullContent)
	if printed == 0 {
		// Retry with standard flag 0
		printed, _, _ = procPrintWindow.Call(win.Handle, hdcMem, 0)
		if printed == 0 {
			return nil, fmt.Errorf("PrintWindow failed for %q", win.Title)
		}
	}

	bi := bitmapInfo{
		BmiHeader: bitmapInfoHeader{
			BiSize:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			BiWidth:       int32(w),
			BiHeight:      -int32(h), // top-down DIB
			BiPlanes:      1,
			BiBitCount:    32,
			BiCompression: biRGB,
		},
	}

	buf := make([]byte, w*h*4)
	lines, _, _ := procGetDIBits.Call(
		hdcMem,
		hBmp,
		0,
		uintptr(h),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&bi)),
		dibRGBColors,
	)
	if lines == 0 {
		return nil, errors.New("GetDIBits failed")
	}

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(buf); i += 4 {
		// BGRA -> RGBA (force opaque alpha because PrintWindow alpha can be 0 on GDI surfaces)
		img.Pix[i+0] = buf[i+2]
		img.Pix[i+1] = buf[i+1]
		img.Pix[i+2] = buf[i+0]
		img.Pix[i+3] = 255
	}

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
