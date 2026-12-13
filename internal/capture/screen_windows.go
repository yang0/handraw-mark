//go:build windows

package capture

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"unsafe"
)

var (
	procGetDC            = modUser32.NewProc("GetDC")
	procGetSystemMetrics = modUser32.NewProc("GetSystemMetrics")
	procBitBlt           = modGdi32.NewProc("BitBlt")
)

const (
	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCXVirtualScreen = 78
	smCYVirtualScreen = 79
	srcCopy           = 0x00CC0020
	captureBlt        = 0x40000000
)

// DesktopShot holds a frozen full-desktop screenshot and its virtual screen bounds.
type DesktopShot struct {
	PNG    []byte
	X      int
	Y      int
	Width  int
	Height int
}

func virtualDesktopBounds() image.Rectangle {
	vx, _, _ := procGetSystemMetrics.Call(smXVirtualScreen)
	vy, _, _ := procGetSystemMetrics.Call(smYVirtualScreen)
	vw, _, _ := procGetSystemMetrics.Call(smCXVirtualScreen)
	vh, _, _ := procGetSystemMetrics.Call(smCYVirtualScreen)

	x, y := int(int32(vx)), int(int32(vy))
	return image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x+int(int32(vw)), y+int(int32(vh)))}
}

// VirtualDesktopBounds returns the combined physical pixel bounds of all active monitors.
func VirtualDesktopBounds() image.Rectangle {
	return virtualDesktopBounds()
}

// CaptureFullDesktop captures the entire Windows virtual desktop using BitBlt.
func CaptureFullDesktop() (*DesktopShot, error) {
	procSetProcessDpiAware.Call()
	bounds := virtualDesktopBounds()
	x, y := bounds.Min.X, bounds.Min.Y
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil, errors.New("desktop screen dimensions unavailable")
	}

	hdcScreen, _, _ := procGetDC.Call(0)
	if hdcScreen == 0 {
		return nil, errors.New("GetDC(0) failed")
	}
	defer procReleaseDC.Call(0, hdcScreen)

	hdcMem, _, _ := procCreateCompatibleDC.Call(hdcScreen)
	if hdcMem == 0 {
		return nil, errors.New("CreateCompatibleDC failed")
	}
	defer procDeleteDC.Call(hdcMem)

	hBmp, _, _ := procCreateCompatibleBitmap.Call(hdcScreen, uintptr(w), uintptr(h))
	if hBmp == 0 {
		return nil, errors.New("CreateCompatibleBitmap failed")
	}
	defer procDeleteObject.Call(hBmp)

	oldObj, _, _ := procSelectObject.Call(hdcMem, hBmp)
	defer procSelectObject.Call(hdcMem, oldObj)

	ok, _, _ := procBitBlt.Call(
		hdcMem, 0, 0, uintptr(w), uintptr(h),
		hdcScreen, uintptr(x), uintptr(y),
		srcCopy|captureBlt,
	)
	if ok == 0 {
		// Some Windows 10 display/RDP/mirror drivers reject CAPTUREBLT; retry with plain SRCCOPY.
		ok, _, _ = procBitBlt.Call(
			hdcMem, 0, 0, uintptr(w), uintptr(h),
			hdcScreen, uintptr(x), uintptr(y),
			srcCopy,
		)
	}
	if ok == 0 {
		return nil, errors.New("BitBlt desktop capture failed")
	}

	bi := bitmapInfo{
		BmiHeader: bitmapInfoHeader{
			BiSize:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			BiWidth:       int32(w),
			BiHeight:      -int32(h),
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
		return nil, errors.New("GetDIBits desktop capture failed")
	}

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(buf); i += 4 {
		img.Pix[i+0] = buf[i+2]
		img.Pix[i+1] = buf[i+1]
		img.Pix[i+2] = buf[i+0]
		img.Pix[i+3] = 255
	}

	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}

	return &DesktopShot{
		PNG:    out.Bytes(),
		X:      x,
		Y:      y,
		Width:  w,
		Height: h,
	}, nil
}
