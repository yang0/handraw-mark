//go:build windows

package capture

import (
	"context"
	"errors"
	"fmt"
	"image"
	"runtime"
	"time"
	"unsafe"
)

var (
	procSetCursorPos      = modUser32.NewProc("SetCursorPos")
	procGetCursorPosS     = modUser32.NewProc("GetCursorPos")
	procSendInput         = modUser32.NewProc("SendInput")
	procGetAsyncKeyState  = modUser32.NewProc("GetAsyncKeyState")
	procSetForegroundWinS = modUser32.NewProc("SetForegroundWindow")
)

type scrollPoint struct {
	X, Y int32
}

const (
	inputMouse      = 0
	mouseEventWheel = 0x0800
	wheelDelta      = 120
	vkEscape        = 0x1B
)

// winMouseInput matches the exact 40-byte Windows x64 INPUT struct (type + padding + MOUSEINPUT).
type winMouseInput struct {
	Type        uint32
	_           uint32
	DX          int32
	DY          int32
	MouseData   uint32
	DwFlags     uint32
	Time        uint32
	_           uint32
	DwExtraInfo uintptr
}

// CaptureScreenRectRGBA captures an exact virtual-desktop rectangle (x, y, w, h) into an *image.RGBA.
func CaptureScreenRectRGBA(x, y, w, h int) (*image.RGBA, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	procSetProcessDpiAware.Call()
	if w <= 0 || h <= 0 {
		return nil, errors.New("invalid capture rectangle")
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
		return nil, fmt.Errorf("SelectObject rect bitmap failed: %w", callErr)
	}
	defer procSelectObject.Call(hdcMem, oldObj)

	ok, _, callErr := procBitBlt.Call(
		hdcMem, 0, 0, uintptr(w), uintptr(h),
		hdcScreen, uintptr(x), uintptr(y),
		srcCopy|captureBlt,
	)
	if ok == 0 {
		ok, _, callErr = procBitBlt.Call(
			hdcMem, 0, 0, uintptr(w), uintptr(h),
			hdcScreen, uintptr(x), uintptr(y),
			srcCopy,
		)
	}
	if ok == 0 {
		return nil, fmt.Errorf("BitBlt rect capture failed (%dx%d at %d,%d): %w", w, h, x, y, callErr)
	}
	procGdiFlush.Call()

	return bgraToRGBA(pix, w, h), nil
}

func sendWheelDown(notches int) {
	if notches <= 0 {
		notches = 4
	}
	delta := int32(-notches * wheelDelta)
	in := winMouseInput{
		Type:      inputMouse,
		MouseData: uint32(delta),
		DwFlags:   mouseEventWheel,
	}
	procSendInput.Call(1, uintptr(unsafe.Pointer(&in)), unsafe.Sizeof(in))
}

func isEscPressed() bool {
	st, _, _ := procGetAsyncKeyState.Call(vkEscape)
	return (st & 0x8001) != 0
}

// CaptureScrollingRegion scrolls ANY Windows window/region under (X, Y, Width, Height) using mouse wheel
// while capturing and pixel-stitching frames into a seamless long PNG.
// Works on browsers, WeChat, QQ, VS Code, Notion, Feishu, Word, PDF readers, Explorer, etc.
func CaptureScrollingRegion(ctx context.Context, opts ScrollOptions, onProgress func(frame int)) (*ScrollResult, error) {
	if opts.Width < 32 || opts.Height < 32 {
		return nil, errors.New("滚动截屏区域过小")
	}
	if opts.MaxFrames <= 0 {
		opts.MaxFrames = 28
	}
	if opts.MaxHeight <= 0 {
		opts.MaxHeight = 22000
	}
	if opts.WheelNotches <= 0 {
		opts.WheelNotches = 4
	}
	if opts.SettleDelayMs <= 0 {
		opts.SettleDelayMs = 300
	}

	// Save the user's current cursor position and restore it once scrolling finishes.
	var origPt scrollPoint
	hasOrigPt := false
	if ok, _, _ := procGetCursorPosS.Call(uintptr(unsafe.Pointer(&origPt))); ok != 0 {
		hasOrigPt = true
		defer procSetCursorPos.Call(uintptr(origPt.X), uintptr(origPt.Y))
	}

	// Bring target window to front if provided.
	if opts.WindowHandle != 0 {
		procSetForegroundWinS.Call(opts.WindowHandle)
		time.Sleep(120 * time.Millisecond)
	}

	// Choose a quiet right-margin scroll coordinate inside the scrollable region (avoids hovering central links),
	// and a park coordinate OUTSIDE the web content viewport so Chrome/Edge dismisses bottom-left URL hover bubbles
	// and CSS tooltips before every frame capture.
	scrollX := opts.X + opts.Width - 28
	if opts.Width < 120 {
		scrollX = opts.X + opts.Width/2
	}
	scrollY := opts.Y + opts.Height/2
	parkX, parkY := opts.X+opts.Width/2, opts.Y-12
	if parkY < 2 {
		if opts.X >= 14 {
			parkX, parkY = opts.X-12, scrollY
		} else {
			parkX, parkY = opts.X+opts.Width-2, opts.Y+2
		}
	}

	// Clear any stale Esc key latch from before capture started and park cursor outside viewport first.
	_, _, _ = procGetAsyncKeyState.Call(vkEscape)
	procSetCursorPos.Call(uintptr(parkX), uintptr(parkY))
	time.Sleep(140 * time.Millisecond)

	first, err := CaptureScreenRectRGBA(opts.X, opts.Y, opts.Width, opts.Height)
	if err != nil {
		return nil, err
	}
	frames := []*image.RGBA{first}
	if onProgress != nil {
		onProgress(1)
	}

	stoppedBy := "max_frames"
	sameStreak := 0
	for step := 1; step < opts.MaxFrames; step++ {
		if ctx.Err() != nil || isEscPressed() {
			stoppedBy = "user_esc"
			break
		}
		// Move briefly into the quiet right edge of the scrollable region to send wheel scroll,
		// then immediately park cursor outside viewport so Chrome/Edge clears any bottom-left URL tooltip.
		procSetCursorPos.Call(uintptr(scrollX), uintptr(scrollY))
		sendWheelDown(opts.WheelNotches)
		time.Sleep(45 * time.Millisecond)
		procSetCursorPos.Call(uintptr(parkX), uintptr(parkY))

		// Sleep in small increments so pressing Esc stops immediately while page & hover UI settle.
		remain := opts.SettleDelayMs - 45
		if remain < 220 {
			remain = 220
		}
		slept := 0
		for slept < remain {
			if ctx.Err() != nil || isEscPressed() {
				stoppedBy = "user_esc"
				break
			}
			chunk := 50
			if remain-slept < chunk {
				chunk = remain - slept
			}
			time.Sleep(time.Duration(chunk) * time.Millisecond)
			slept += chunk
		}
		if stoppedBy == "user_esc" {
			break
		}

		next, err := CaptureScreenRectRGBA(opts.X, opts.Y, opts.Width, opts.Height)
		if err != nil {
			break
		}
		if FramesNearlyIdentical(frames[len(frames)-1], next, 0, 0) {
			sameStreak++
			if sameStreak >= 2 {
				stoppedBy = "bottom"
				break
			}
			// Give lazy-loaded content one slightly longer wheel push before concluding bottom.
			procSetCursorPos.Call(uintptr(scrollX), uintptr(scrollY))
			sendWheelDown(opts.WheelNotches + 2)
			time.Sleep(45 * time.Millisecond)
			procSetCursorPos.Call(uintptr(parkX), uintptr(parkY))
			time.Sleep(240 * time.Millisecond)
			continue
		}
		sameStreak = 0
		frames = append(frames, next)
		if onProgress != nil {
			onProgress(len(frames))
		}
	}
	_ = hasOrigPt

	stitched, err := StitchScrollFrames(frames, opts.MaxHeight)
	if err != nil {
		return nil, err
	}
	pngBytes, err := EncodeRGBAAsPNG(stitched)
	if err != nil {
		return nil, err
	}
	return &ScrollResult{
		PNG:        pngBytes,
		Width:      stitched.Bounds().Dx(),
		Height:     stitched.Bounds().Dy(),
		FrameCount: len(frames),
		StoppedBy:  stoppedBy,
	}, nil
}
