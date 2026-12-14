//go:build windows

package capture

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"runtime"
	"time"
	"unsafe"
)

var (
	procCreateDIBSection  = modGdi32.NewProc("CreateDIBSection")
	procStretchBlt        = modGdi32.NewProc("StretchBlt")
	procSetStretchBltMode = modGdi32.NewProc("SetStretchBltMode")
	procSetBrushOrgEx     = modGdi32.NewProc("SetBrushOrgEx")
	procGdiFlush          = modGdi32.NewProc("GdiFlush")
	procGetCursorInfo     = modUser32.NewProc("GetCursorInfo")
	procGetIconInfo       = modUser32.NewProc("GetIconInfo")
	procDrawIconEx        = modUser32.NewProc("DrawIconEx")
)

const (
	cursorShowing = 0x00000001
	diNormal      = 0x0003
)

type gifPoint struct {
	X, Y int32
}

type gifCursorInfo struct {
	CbSize      uint32
	Flags       uint32
	HCursor     uintptr
	PtScreenPos gifPoint
}

type gifIconInfo struct {
	FIcon    uint32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

func drawCursorIntoGIF(hdc uintptr, region image.Rectangle, size image.Point, scaled bool) {
	var ci gifCursorInfo
	ci.CbSize = uint32(unsafe.Sizeof(ci))
	if ok, _, _ := procGetCursorInfo.Call(uintptr(unsafe.Pointer(&ci))); ok == 0 {
		return
	}
	if ci.Flags&cursorShowing == 0 || ci.HCursor == 0 {
		return
	}
	var hotX, hotY int
	var ii gifIconInfo
	if ok, _, _ := procGetIconInfo.Call(ci.HCursor, uintptr(unsafe.Pointer(&ii))); ok != 0 {
		hotX = int(ii.XHotspot)
		hotY = int(ii.YHotspot)
		if ii.HbmMask != 0 {
			procDeleteObject.Call(ii.HbmMask)
		}
		if ii.HbmColor != 0 {
			procDeleteObject.Call(ii.HbmColor)
		}
	}
	px := int(ci.PtScreenPos.X) - hotX
	py := int(ci.PtScreenPos.Y) - hotY
	if px >= region.Max.X || py >= region.Max.Y || px+64 <= region.Min.X || py+64 <= region.Min.Y {
		return
	}
	dx := px - region.Min.X
	dy := py - region.Min.Y
	var cw, ch int
	if scaled {
		dx = dx * size.X / region.Dx()
		dy = dy * size.Y / region.Dy()
		cw = max(16, 32*size.X/region.Dx())
		ch = max(16, 32*size.Y/region.Dy())
	}
	procDrawIconEx.Call(hdc, uintptr(int32(dx)), uintptr(int32(dy)), ci.HCursor, uintptr(cw), uintptr(ch), 0, 0, diNormal)
}

func RecordRegionGIF(ctx context.Context, stop <-chan time.Time, region image.Rectangle, out io.Writer,
	started func(time.Time), encoding func(),
) error {
	if region.Empty() {
		return errors.New("empty GIF capture region")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	desktop := virtualDesktopBounds()
	region = region.Intersect(desktop)
	if region.Empty() {
		return errors.New("GIF capture region is outside the desktop")
	}
	size := gifFrameSize(region)
	screen, _, _ := procGetDC.Call(0)
	if screen == 0 {
		return errors.New("could not open the desktop device context")
	}
	defer procReleaseDC.Call(0, screen)
	memory, _, _ := procCreateCompatibleDC.Call(screen)
	if memory == 0 {
		return errors.New("could not create a GIF capture device context")
	}
	defer procDeleteDC.Call(memory)

	info := bitmapInfo{BmiHeader: bitmapInfoHeader{
		BiSize: uint32(unsafe.Sizeof(bitmapInfoHeader{})), BiWidth: int32(size.X), BiHeight: -int32(size.Y),
		BiPlanes: 1, BiBitCount: 32, BiCompression: biRGB,
	}}
	var pixels unsafe.Pointer
	bitmap, _, callErr := procCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&info)), dibRGBColors,
		uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if bitmap == 0 || pixels == nil {
		if bitmap != 0 {
			procDeleteObject.Call(bitmap)
		}
		pixels = nil
		bitmap, _, callErr = procCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&info)), dibRGBColors,
			uintptr(unsafe.Pointer(&pixels)), 0, 0)
	}
	if bitmap == 0 || pixels == nil {
		if bitmap != 0 {
			procDeleteObject.Call(bitmap)
		}
		return fmt.Errorf("could not create the GIF frame bitmap: %w", callErr)
	}
	defer procDeleteObject.Call(bitmap)
	previous, _, _ := procSelectObject.Call(memory, bitmap)
	if previous == 0 || previous == ^uintptr(0) {
		return errors.New("could not select the GIF frame bitmap")
	}
	defer procSelectObject.Call(memory, previous)

	const halftone = 4
	scaled := size != region.Size()
	if scaled {
		procSetStretchBltMode.Call(memory, halftone)
		procSetBrushOrgEx.Call(memory, 0, 0, 0)
	}
	frame := unsafe.Slice((*uint32)(pixels), size.X*size.Y)
	grab := func() ([]uint32, error) {
		curDesktop := virtualDesktopBounds()
		if !region.In(curDesktop) {
			return nil, errors.New("desktop bounds changed during GIF recording")
		}
		var copied uintptr
		if scaled {
			copied, _, _ = procStretchBlt.Call(memory, 0, 0, uintptr(size.X), uintptr(size.Y),
				screen, uintptr(region.Min.X), uintptr(region.Min.Y), uintptr(region.Dx()), uintptr(region.Dy()), srcCopy|captureBlt)
			if copied == 0 {
				copied, _, _ = procStretchBlt.Call(memory, 0, 0, uintptr(size.X), uintptr(size.Y),
					screen, uintptr(region.Min.X), uintptr(region.Min.Y), uintptr(region.Dx()), uintptr(region.Dy()), srcCopy)
			}
		} else {
			copied, _, _ = procBitBlt.Call(memory, 0, 0, uintptr(size.X), uintptr(size.Y),
				screen, uintptr(region.Min.X), uintptr(region.Min.Y), srcCopy|captureBlt)
			if copied == 0 {
				copied, _, _ = procBitBlt.Call(memory, 0, 0, uintptr(size.X), uintptr(size.Y),
					screen, uintptr(region.Min.X), uintptr(region.Min.Y), srcCopy)
			}
		}
		if copied != 0 {
			drawCursorIntoGIF(memory, region, size, scaled)
		}
		procGdiFlush.Call()
		if copied == 0 {
			return nil, errors.New("could not capture the selected desktop region")
		}
		return frame, nil
	}
	return recordGIF(ctx, stop, out, size, grab, started, encoding)
}
