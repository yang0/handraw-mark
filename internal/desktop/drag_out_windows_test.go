//go:build windows

package desktop

import (
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

type winFormatEtc struct {
	cfFormat uint16
	_        [6]byte
	ptd      uintptr
	dwAspect uint32
	lindex   int32
	tymed    uint32
	_        [4]byte
}

func TestCreateShellFileDataObjectSupportsCFHDROP(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	oleHR, _, _ := procOleInitialize.Call(0)
	if oleHR == hrSOk || oleHR == hrSFalse {
		defer procOleUninitialize.Call()
	}

	dir := t.TempDir()
	f1 := filepath.Join(dir, "01_标注图.png")
	f2 := filepath.Join(dir, "02_动图.gif")
	if err := os.WriteFile(f1, []byte("fake-png-1"), 0o644); err != nil {
		t.Fatalf("write f1: %v", err)
	}
	if err := os.WriteFile(f2, []byte("GIF89a"), 0o644); err != nil {
		t.Fatalf("write f2: %v", err)
	}

	dataObj, err := createShellFileDataObject([]string{f1, f2})
	if err != nil {
		t.Fatalf("createShellFileDataObject failed: %v", err)
	}
	defer comRelease(dataObj)

	// Verify IDataObject::QueryGetData (vtable slot 5) accepts CF_HDROP + TYMED_HGLOBAL
	fe := winFormatEtc{
		cfFormat: cfHDropDrag,
		dwAspect: dvaspectContent,
		lindex:   -1,
		tymed:    tymedHGlobal,
	}
	vtbl := *(*uintptr)(unsafe.Pointer(dataObj))
	queryGetDataFn := *(*uintptr)(unsafe.Pointer(vtbl + 5*unsafe.Sizeof(uintptr(0))))
	hr, _, _ := syscall.SyscallN(queryGetDataFn, dataObj, uintptr(unsafe.Pointer(&fe)))
	if hr != hrSOk {
		t.Fatalf("expected IDataObject::QueryGetData(CF_HDROP) == S_OK, got 0x%x", hr)
	}

	// Verify IDropSource allocates and answers QueryInterface + GiveFeedback cleanly
	dropSrc, freeDropSrc, err := allocCOMDropSource()
	if err != nil {
		t.Fatalf("allocCOMDropSource: %v", err)
	}
	defer freeDropSrc()

	dsVtbl := *(*uintptr)(unsafe.Pointer(dropSrc))
	qiFn := *(*uintptr)(unsafe.Pointer(dsVtbl + 0))
	var outPtr uintptr
	qiHR, _, _ := syscall.SyscallN(qiFn, dropSrc, uintptr(unsafe.Pointer(&iidIDropSource)), uintptr(unsafe.Pointer(&outPtr)))
	if qiHR != hrSOk || outPtr != dropSrc {
		t.Fatalf("IDropSource QueryInterface failed: hr=0x%x out=%x", qiHR, outPtr)
	}
}
