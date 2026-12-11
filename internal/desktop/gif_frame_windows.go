//go:build windows && !nogui

package desktop

import (
	"image"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var (
	gdi32GIF                     = syscall.NewLazyDLL("gdi32.dll")
	kernel32GIF                  = syscall.NewLazyDLL("kernel32.dll")
	procGetModuleHandleW         = kernel32GIF.NewProc("GetModuleHandleW")
	procRegisterClassExW         = user32HK.NewProc("RegisterClassExW")
	procCreateWindowExW          = user32HK.NewProc("CreateWindowExW")
	procDestroyWindow            = user32HK.NewProc("DestroyWindow")
	procDefWindowProcW           = user32HK.NewProc("DefWindowProcW")
	procSetLayeredWindowAttrs    = user32HK.NewProc("SetLayeredWindowAttributes")
	procTranslateMessage         = user32HK.NewProc("TranslateMessage")
	procDispatchMessageW         = user32HK.NewProc("DispatchMessageW")
	procPostQuitMessage          = user32HK.NewProc("PostQuitMessage")
	procBeginPaint               = user32HK.NewProc("BeginPaint")
	procEndPaint                 = user32HK.NewProc("EndPaint")
	procFillRect                 = user32HK.NewProc("FillRect")
	procGetClientRect            = user32HK.NewProc("GetClientRect")
	procCreateSolidBrush         = gdi32GIF.NewProc("CreateSolidBrush")
	procCreatePen                = gdi32GIF.NewProc("CreatePen")
	procSelectObjectGIF          = gdi32GIF.NewProc("SelectObject")
	procDeleteObjectGIF          = gdi32GIF.NewProc("DeleteObject")
	procGetStockObject           = gdi32GIF.NewProc("GetStockObject")
	procRectangle                = gdi32GIF.NewProc("Rectangle")
)

const (
	wsPopup           = 0x80000000
	wsExTopmost       = 0x00000008
	wsExTransparent   = 0x00000020
	wsExToolWindow    = 0x00000080
	wsExLayered       = 0x00080000
	wsExNoActivate    = 0x08000000
	lwaColorKey       = 0x00000001
	wmDestroy         = 0x0002
	wmPaint           = 0x000F
	wmClose           = 0x0010
	wmEraseBkgnd      = 0x0014
	psSolid           = 0
	nullBrushStockObj = 5

	gifBorderChromaKey = 0x00FF00FF // magenta transparent key
	gifBorderColorRef  = 0x00304BC9 // RGB(201, 75, 48) Handraw vermilion
)

type gifWndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type gifWinRect struct {
	Left, Top, Right, Bottom int32
}

type gifPaintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     gifWinRect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type gifWinMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
}

var (
	gifBorderClassOnce sync.Once
	gifBorderClassName *uint16
	gifBorderWndProc   uintptr
)

func initGIFBorderClass() {
	gifBorderClassOnce.Do(func() {
		gifBorderClassName, _ = syscall.UTF16PtrFromString("HandrawMarkGIFBorderOverlay")
		gifBorderWndProc = syscall.NewCallback(func(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
			switch msg {
			case wmEraseBkgnd:
				return 1
			case wmPaint:
				var ps gifPaintStruct
				hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
				if hdc != 0 {
					var rc gifWinRect
					procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
					keyBrush, _, _ := procCreateSolidBrush.Call(gifBorderChromaKey)
					if keyBrush != 0 {
						procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), keyBrush)
						procDeleteObjectGIF.Call(keyBrush)
					}
					pen, _, _ := procCreatePen.Call(psSolid, 2, gifBorderColorRef)
					nullBrush, _, _ := procGetStockObject.Call(nullBrushStockObj)
					if pen != 0 {
						oldPen, _, _ := procSelectObjectGIF.Call(hdc, pen)
						oldBrush, _, _ := procSelectObjectGIF.Call(hdc, nullBrush)
						procRectangle.Call(hdc, 1, 1, uintptr(rc.Right-1), uintptr(rc.Bottom-1))
						procSelectObjectGIF.Call(hdc, oldBrush)
						procSelectObjectGIF.Call(hdc, oldPen)
						procDeleteObjectGIF.Call(pen)
					}
					procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
				}
				return 0
			case wmClose:
				procDestroyWindow.Call(hwnd)
				return 0
			case wmDestroy:
				procPostQuitMessage.Call(0)
				return 0
			}
			r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
			return r
		})
		hInst, _, _ := procGetModuleHandleW.Call(0)
		wc := gifWndClassEx{
			CbSize:        uint32(unsafe.Sizeof(gifWndClassEx{})),
			LpfnWndProc:   gifBorderWndProc,
			HInstance:     hInst,
			LpszClassName: gifBorderClassName,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})
}

type gifBorderOverlay struct {
	mu     sync.Mutex
	hwnd   uintptr
	closed bool
	ready  chan struct{}
}

func openGIFBorder(region image.Rectangle) *gifBorderOverlay {
	if region.Empty() {
		return nil
	}
	initGIFBorderClass()
	outer := region.Inset(-3)
	b := &gifBorderOverlay{ready: make(chan struct{})}
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		hInst, _, _ := procGetModuleHandleW.Call(0)
		exStyle := uintptr(wsExLayered | wsExTransparent | wsExTopmost | wsExToolWindow | wsExNoActivate)
		hwnd, _, _ := procCreateWindowExW.Call(
			exStyle,
			uintptr(unsafe.Pointer(gifBorderClassName)),
			0,
			wsPopup,
			uintptr(int32(outer.Min.X)),
			uintptr(int32(outer.Min.Y)),
			uintptr(int32(outer.Dx())),
			uintptr(int32(outer.Dy())),
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			close(b.ready)
			return
		}
		procSetLayeredWindowAttrs.Call(hwnd, gifBorderChromaKey, 0, lwaColorKey)
		excludeWindowFromCapture(hwnd)
		procShowWindow.Call(hwnd, swShowNoActivate)
		procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpShowWindow)

		b.mu.Lock()
		if b.closed {
			b.mu.Unlock()
			procDestroyWindow.Call(hwnd)
			close(b.ready)
			return
		}
		b.hwnd = hwnd
		b.mu.Unlock()
		close(b.ready)

		var msg gifWinMsg
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}()
	<-b.ready
	return b
}

func (b *gifBorderOverlay) Close() {
	if b == nil {
		return
	}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.closed = true
	hwnd := b.hwnd
	b.hwnd = 0
	b.mu.Unlock()
	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmClose, 0, 0)
	}
}
