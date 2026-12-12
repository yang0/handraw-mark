//go:build windows

package desktop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var (
	ole32Drag                = syscall.NewLazyDLL("ole32.dll")
	shell32Drag              = syscall.NewLazyDLL("shell32.dll")
	kernel32Drag             = syscall.NewLazyDLL("kernel32.dll")
	user32Drag               = syscall.NewLazyDLL("user32.dll")
	procOleInitialize        = ole32Drag.NewProc("OleInitialize")
	procOleUninitialize      = ole32Drag.NewProc("OleUninitialize")
	procDoDragDrop           = ole32Drag.NewProc("DoDragDrop")
	procILCreateFromPathW    = shell32Drag.NewProc("ILCreateFromPathW")
	procILFindLastID         = shell32Drag.NewProc("ILFindLastID")
	procILFree               = shell32Drag.NewProc("ILFree")
	procSHCreateDataObject   = shell32Drag.NewProc("SHCreateDataObject")
	procGlobalAllocDrag      = kernel32Drag.NewProc("GlobalAlloc")
	procGlobalFreeDrag       = kernel32Drag.NewProc("GlobalFree")
	procReleaseCaptureDrag   = user32Drag.NewProc("ReleaseCapture")
	procGetAsyncKeyStateDrag = user32Drag.NewProc("GetAsyncKeyState")
)

const (
	hrSOk                   = uintptr(0x00000000)
	hrSFalse                = uintptr(0x00000001)
	hrENoInterface          = uintptr(0x80004002)
	dragDropSDrop           = uintptr(0x00040100)
	dragDropSCancel         = uintptr(0x00040101)
	dragDropSUseDefCursors  = uintptr(0x00040102)
	dropEffectCopy          = uintptr(1)
	mkLButton               = uintptr(0x0001)
	vkLButton               = uintptr(0x01)
	gmemFixedZeroInit       = uintptr(0x0040)
	cfHDropDrag             = uint16(15)
	dvaspectContent         = uint32(1)
	tymedHGlobal            = uint32(1)
)

type winGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	iidIUnknown    = winGUID{0x00000000, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIDropSource = winGUID{0x00000121, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIDataObject = winGUID{0x0000010E, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
)

type comDropSourceMem struct {
	vtbl     uintptr
	refCount int32
}

var (
	dropSourceVtblOnce sync.Once
	dropSourceVtblPtr  uintptr
	cbDSQueryInterface uintptr
	cbDSAddRef         uintptr
	cbDSRelease        uintptr
	cbDSQueryContinue  uintptr
	cbDSGiveFeedback   uintptr
)

func initDropSourceVtbl() uintptr {
	dropSourceVtblOnce.Do(func() {
		cbDSQueryInterface = syscall.NewCallback(func(this, riid, ppv uintptr) uintptr {
			if ppv == 0 {
				return hrENoInterface
			}
			if riid != 0 {
				g := *(*winGUID)(unsafe.Pointer(riid))
				if g == iidIUnknown || g == iidIDropSource {
					*(*uintptr)(unsafe.Pointer(ppv)) = this
					obj := (*comDropSourceMem)(unsafe.Pointer(this))
					atomic.AddInt32(&obj.refCount, 1)
					return hrSOk
				}
			}
			*(*uintptr)(unsafe.Pointer(ppv)) = 0
			return hrENoInterface
		})
		cbDSAddRef = syscall.NewCallback(func(this uintptr) uintptr {
			obj := (*comDropSourceMem)(unsafe.Pointer(this))
			return uintptr(atomic.AddInt32(&obj.refCount, 1))
		})
		cbDSRelease = syscall.NewCallback(func(this uintptr) uintptr {
			obj := (*comDropSourceMem)(unsafe.Pointer(this))
			return uintptr(atomic.AddInt32(&obj.refCount, -1))
		})
		cbDSQueryContinue = syscall.NewCallback(func(this, fEscapePressed, grfKeyState uintptr) uintptr {
			if fEscapePressed != 0 {
				return dragDropSCancel
			}
			if (grfKeyState & mkLButton) == 0 {
				return dragDropSDrop
			}
			return hrSOk
		})
		cbDSGiveFeedback = syscall.NewCallback(func(this, dwEffect uintptr) uintptr {
			return dragDropSUseDefCursors
		})

		vtblMem, _, _ := procGlobalAllocDrag.Call(gmemFixedZeroInit, 5*unsafe.Sizeof(uintptr(0)))
		if vtblMem != 0 {
			slots := (*[5]uintptr)(unsafe.Pointer(vtblMem))
			slots[0] = cbDSQueryInterface
			slots[1] = cbDSAddRef
			slots[2] = cbDSRelease
			slots[3] = cbDSQueryContinue
			slots[4] = cbDSGiveFeedback
			dropSourceVtblPtr = vtblMem
		}
	})
	return dropSourceVtblPtr
}

func allocCOMDropSource() (uintptr, func(), error) {
	vtbl := initDropSourceVtbl()
	if vtbl == 0 {
		return 0, nil, errors.New("allocate IDropSource vtable failed")
	}
	mem, _, _ := procGlobalAllocDrag.Call(gmemFixedZeroInit, unsafe.Sizeof(comDropSourceMem{}))
	if mem == 0 {
		return 0, nil, errors.New("allocate IDropSource failed")
	}
	obj := (*comDropSourceMem)(unsafe.Pointer(mem))
	obj.vtbl = vtbl
	obj.refCount = 1
	return mem, func() {
		_, _, _ = procGlobalFreeDrag.Call(mem)
	}, nil
}

func comRelease(obj uintptr) {
	if obj == 0 {
		return
	}
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	releaseFn := *(*uintptr)(unsafe.Pointer(vtbl + 2*unsafe.Sizeof(uintptr(0))))
	_, _, _ = syscall.SyscallN(releaseFn, obj)
}

// createShellFileDataObject asks Windows Shell (SHCreateDataObject) to construct a standard
// full-featured IDataObject containing CF_HDROP, Shell IDList, and drag preview metadata
// for one or more files residing in the same directory.
func createShellFileDataObject(paths []string) (uintptr, error) {
	if len(paths) == 0 {
		return 0, errors.New("no files provided for drag-out")
	}
	absPaths := make([]string, 0, len(paths))
	var commonDir string
	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return 0, err
		}
		if st, err := os.Stat(abs); err != nil || st.IsDir() {
			return 0, fmt.Errorf("drag file missing: %s", abs)
		}
		dir := filepath.Dir(abs)
		if commonDir == "" {
			commonDir = dir
		} else if !filepath.IsAbs(dir) || dir != commonDir {
			return 0, errors.New("all dragged files must reside in the same staging folder")
		}
		absPaths = append(absPaths, abs)
	}

	dirPtr, err := syscall.UTF16PtrFromString(commonDir)
	if err != nil {
		return 0, err
	}
	folderPIDL, _, _ := procILCreateFromPathW.Call(uintptr(unsafe.Pointer(dirPtr)))
	if folderPIDL == 0 {
		return 0, fmt.Errorf("ILCreateFromPathW failed for dir: %s", commonDir)
	}
	defer procILFree.Call(folderPIDL)

	fullPIDLs := make([]uintptr, 0, len(absPaths))
	childPIDLs := make([]uintptr, 0, len(absPaths))
	defer func() {
		for _, pidl := range fullPIDLs {
			procILFree.Call(pidl)
		}
	}()

	for _, abs := range absPaths {
		pPtr, err := syscall.UTF16PtrFromString(abs)
		if err != nil {
			return 0, err
		}
		pidl, _, _ := procILCreateFromPathW.Call(uintptr(unsafe.Pointer(pPtr)))
		if pidl == 0 {
			return 0, fmt.Errorf("ILCreateFromPathW failed for file: %s", abs)
		}
		fullPIDLs = append(fullPIDLs, pidl)
		child, _, _ := procILFindLastID.Call(pidl)
		if child == 0 {
			return 0, fmt.Errorf("ILFindLastID failed for file: %s", abs)
		}
		childPIDLs = append(childPIDLs, child)
	}

	var dataObj uintptr
	hr, _, _ := procSHCreateDataObject.Call(
		folderPIDL,
		uintptr(len(childPIDLs)),
		uintptr(unsafe.Pointer(&childPIDLs[0])),
		0,
		uintptr(unsafe.Pointer(&iidIDataObject)),
		uintptr(unsafe.Pointer(&dataObj)),
	)
	if hr != hrSOk || dataObj == 0 {
		return 0, fmt.Errorf("SHCreateDataObject failed: hr=0x%x", hr)
	}
	return dataObj, nil
}

func isLeftMouseButtonDown() bool {
	st, _, _ := procGetAsyncKeyStateDrag.Call(vkLButton)
	return (st & 0x8000) != 0
}

// StartNativeFileDrag initiates a genuine Windows OLE DoDragDrop session carrying CF_HDROP
// file paths so any external desktop/web app (handraw-client, WeChat, Obsidian, Chrome,
// Explorer, etc.) accepts the drop as real local image/GIF file(s).
// Must be invoked on an STA thread (e.g. Wails UI thread via application.InvokeSync).
func StartNativeFileDrag(paths []string) (bool, error) {
	if !isLeftMouseButtonDown() {
		return false, nil
	}
	oleHR, _, _ := procOleInitialize.Call(0)
	if oleHR == hrSOk || oleHR == hrSFalse {
		defer procOleUninitialize.Call()
	}

	dataObj, err := createShellFileDataObject(paths)
	if err != nil {
		return false, err
	}
	defer comRelease(dataObj)

	dropSrc, freeDropSrc, err := allocCOMDropSource()
	if err != nil {
		return false, err
	}
	defer freeDropSrc()

	// Release WebView2 mouse capture before OLE DoDragDrop takes over input capture.
	_, _, _ = procReleaseCaptureDrag.Call()

	var effect uint32
	hr, _, _ := procDoDragDrop.Call(
		dataObj,
		dropSrc,
		dropEffectCopy,
		uintptr(unsafe.Pointer(&effect)),
	)
	return hr == dragDropSDrop && effect != 0, nil
}
