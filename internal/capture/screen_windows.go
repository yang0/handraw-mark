//go:build windows

package capture

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"runtime"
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
	procSetProcessDpiAware.Call()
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

// createTopDownDIB32 allocates a 32-bit top-down BGRA DIB section directly accessible
// as a byte slice, avoiding CreateCompatibleBitmap + GetDIBits (which fails on some
// Windows 10/11 drivers, HDR, RDP, or multi-monitor setups).
func createTopDownDIB32(hdc uintptr, w, h int) (uintptr, []byte, error) {
	if w <= 0 || h <= 0 {
		return 0, nil, fmt.Errorf("invalid DIB dimensions %dx%d", w, h)
	}
	byteLen := int64(w) * int64(h) * 4
	if byteLen <= 0 || byteLen > math.MaxInt {
		return 0, nil, fmt.Errorf("DIB dimensions overflow: %dx%d", w, h)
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
	var ptr unsafe.Pointer
	hBmp, _, callErr := procCreateDIBSection.Call(
		hdc,
		uintptr(unsafe.Pointer(&bi)),
		dibRGBColors,
		uintptr(unsafe.Pointer(&ptr)),
		0,
		0,
	)
	if (hBmp == 0 || ptr == nil) && hdc != 0 {
		if hBmp != 0 {
			procDeleteObject.Call(hBmp)
		}
		ptr = nil
		hBmp, _, callErr = procCreateDIBSection.Call(
			0,
			uintptr(unsafe.Pointer(&bi)),
			dibRGBColors,
			uintptr(unsafe.Pointer(&ptr)),
			0,
			0,
		)
	}
	if hBmp == 0 || ptr == nil {
		if hBmp != 0 {
			procDeleteObject.Call(hBmp)
		}
		return 0, nil, fmt.Errorf("CreateDIBSection(%dx%d) failed: %w", w, h, callErr)
	}
	return hBmp, unsafe.Slice((*byte)(ptr), int(byteLen)), nil
}

func bgraToRGBA(pix []byte, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	n := len(img.Pix)
	if len(pix) < n {
		n = len(pix)
	}
	for i := 0; i+3 < n; i += 4 {
		img.Pix[i+0] = pix[i+2]
		img.Pix[i+1] = pix[i+1]
		img.Pix[i+2] = pix[i+0]
		img.Pix[i+3] = 255
	}
	return img
}

// CaptureFullDesktop captures the entire Windows virtual desktop using BitBlt into a 32-bit DIB section.
func CaptureFullDesktop() (*DesktopShot, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	procSetProcessDpiAware.Call()
	bounds := virtualDesktopBounds()
	x, y := bounds.Min.X, bounds.Min.Y
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil, errors.New("desktop screen dimensions unavailable")
	}

	hdcScreen, _, callErr := procGetDC.Call(0)
	if hdcScreen == 0 {
		return nil, fmt.Errorf("GetDC(0) failed: %w", callErr)
	}
	defer procReleaseDC.Call(0, hdcScreen)

	hdcMem, _, callErr := procCreateCompatibleDC.Call(hdcScreen)
	if hdcMem == 0 {
		return nil, fmt.Errorf("CreateCompatibleDC failed: %w", callErr)
	}
	defer procDeleteDC.Call(hdcMem)

	hBmp, pix, err := createTopDownDIB32(hdcScreen, w, h)
	if err != nil {
		return nil, err
	}
	defer procDeleteObject.Call(hBmp)

	oldObj, _, callErr := procSelectObject.Call(hdcMem, hBmp)
	if oldObj == 0 || oldObj == ^uintptr(0) {
		return nil, fmt.Errorf("SelectObject desktop bitmap failed: %w", callErr)
	}
	defer procSelectObject.Call(hdcMem, oldObj)

	ok, _, callErr := procBitBlt.Call(
		hdcMem, 0, 0, uintptr(w), uintptr(h),
		hdcScreen, uintptr(x), uintptr(y),
		srcCopy|captureBlt,
	)
	if ok == 0 {
		// Some Windows 10 display/RDP/mirror drivers reject CAPTUREBLT; retry with plain SRCCOPY.
		ok, _, callErr = procBitBlt.Call(
			hdcMem, 0, 0, uintptr(w), uintptr(h),
			hdcScreen, uintptr(x), uintptr(y),
			srcCopy,
		)
	}
	if ok == 0 {
		return nil, fmt.Errorf("BitBlt desktop capture failed (%dx%d at %d,%d): %w", w, h, x, y, callErr)
	}
	procGdiFlush.Call()

	img := bgraToRGBA(pix, w, h)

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
