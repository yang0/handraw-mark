//go:build windows

package desktop

import (
	"encoding/binary"
	"fmt"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/yang0/handraw-mark/internal/applog"
)

const (
	cfDIB         = 8
	cfUnicodeText = 13
	cfHDrop       = 15
	gmemMoveable  = 0x0002
	gmemZeroInit  = 0x0040
)

var (
	clipboardMu                  sync.Mutex
	modUser32Clip                = syscall.NewLazyDLL("user32.dll")
	modKernel32Clip              = syscall.NewLazyDLL("kernel32.dll")
	procOpenClipboard            = modUser32Clip.NewProc("OpenClipboard")
	procCloseClipboard           = modUser32Clip.NewProc("CloseClipboard")
	procEmptyClipboard           = modUser32Clip.NewProc("EmptyClipboard")
	procSetClipData              = modUser32Clip.NewProc("SetClipboardData")
	procRegisterClipboardFormatW = modUser32Clip.NewProc("RegisterClipboardFormatW")
	procGlobalAlloc              = modKernel32Clip.NewProc("GlobalAlloc")
	procGlobalLock               = modKernel32Clip.NewProc("GlobalLock")
	procGlobalUnlock             = modKernel32Clip.NewProc("GlobalUnlock")
	procGlobalFree               = modKernel32Clip.NewProc("GlobalFree")
)

func hideCmdWindow(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

func buildDropFilesPayload(paths []string) []byte {
	var utf16Chars []uint16
	for _, p := range paths {
		if p == "" {
			continue
		}
		utf16Chars = append(utf16Chars, utf16.Encode([]rune(p))...)
		utf16Chars = append(utf16Chars, 0)
	}
	utf16Chars = append(utf16Chars, 0) // double-NUL terminator

	const headerSize = 20 // sizeof(DROPFILES)
	buf := make([]byte, headerSize+len(utf16Chars)*2)
	binary.LittleEndian.PutUint32(buf[0:4], headerSize) // pFiles
	binary.LittleEndian.PutUint32(buf[16:20], 1)        // fWide = TRUE (UTF-16LE)
	for i, ch := range utf16Chars {
		binary.LittleEndian.PutUint16(buf[headerSize+i*2:headerSize+i*2+2], ch)
	}
	return buf
}

// setClipboardFileDropWindows places one or more file paths onto the Windows clipboard
// as native CF_HDROP (identical to Ctrl+C in Windows Explorer), avoiding .NET OLE STA contention.
func setClipboardFileDropWindows(paths []string) error {
	return setClipboardBytesWindows(cfHDrop, buildDropFilesPayload(paths), "CF_HDROP")
}

// setClipboardTextWindows places plain UTF-16 text onto the Windows clipboard as CF_UNICODETEXT.
func setClipboardTextWindows(text string) error {
	chars := utf16.Encode([]rune(text))
	chars = append(chars, 0)
	buf := make([]byte, len(chars)*2)
	for i, ch := range chars {
		binary.LittleEndian.PutUint16(buf[i*2:i*2+2], ch)
	}
	return setClipboardBytesWindows(cfUnicodeText, buf, "CF_UNICODETEXT")
}

// setClipboardPNGWindows writes an image natively to the Windows clipboard using Win32 APIs
// (both registered "PNG" format and standard 24-bit bottom-up CF_DIB) in a single atomic
// OpenClipboard/CloseClipboard transaction on a locked OS thread. This eliminates PowerShell
// cold-start latency (~0.5-2s) and .NET WinForms OLE flush failures.
func setClipboardPNGWindows(imgBytes []byte) error {
	start := time.Now()
	dib, pngOut, w, h, err := buildDIBFromPNG(imgBytes)
	if err != nil {
		applog.Errorf("CLIP", "prepare image clipboard failed: %v", err)
		return fmt.Errorf("clipboard copy failed: %w", err)
	}

	entries := make([]clipboardEntry, 0, 2)
	if pngName, pErr := syscall.UTF16PtrFromString("PNG"); pErr == nil {
		if cfPNG, _, _ := procRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(pngName))); cfPNG != 0 {
			entries = append(entries, clipboardEntry{format: cfPNG, data: pngOut, label: "PNG"})
		}
	}
	entries = append(entries, clipboardEntry{format: cfDIB, data: dib, label: "CF_DIB"})

	if err := setClipboardEntriesWindows(entries); err != nil {
		applog.Errorf("CLIP", "native Win32 image copy failed (%dx%d, %dms): %v", w, h, time.Since(start).Milliseconds(), err)
		return fmt.Errorf("clipboard copy failed: %w", err)
	}
	applog.Infof("CLIP", "native Win32 image copied %dx%d (png=%dB dib=%dB) in %dms", w, h, len(pngOut), len(dib), time.Since(start).Milliseconds())
	return nil
}

type clipboardEntry struct {
	format uintptr
	data   []byte
	label  string
}

func setClipboardBytesWindows(format uintptr, payload []byte, label string) error {
	return setClipboardEntriesWindows([]clipboardEntry{{format: format, data: payload, label: label}})
}

func setClipboardEntriesWindows(entries []clipboardEntry) error {
	if len(entries) == 0 {
		return nil
	}

	// Pre-allocate and populate all HGLOBAL buffers before opening the system clipboard
	// so the clipboard lock is held for microseconds rather than milliseconds.
	handles := make([]uintptr, len(entries))
	transferred := make([]bool, len(entries))
	freeUntransferred := func() {
		for i, h := range handles {
			if h != 0 && !transferred[i] {
				_, _, _ = procGlobalFree.Call(h)
				handles[i] = 0
			}
		}
	}

	for i, ent := range entries {
		if len(ent.data) == 0 {
			freeUntransferred()
			return fmt.Errorf("empty payload for %s", ent.label)
		}
		hMem, _, allocErr := procGlobalAlloc.Call(gmemMoveable|gmemZeroInit, uintptr(len(ent.data)))
		if hMem == 0 {
			freeUntransferred()
			return fmt.Errorf("GlobalAlloc(%s) failed: %w", ent.label, allocErr)
		}
		ptr, _, lockErr := procGlobalLock.Call(hMem)
		if ptr == 0 {
			_, _, _ = procGlobalFree.Call(hMem)
			freeUntransferred()
			return fmt.Errorf("GlobalLock(%s) failed: %w", ent.label, lockErr)
		}
		dst := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), len(ent.data))
		copy(dst, ent.data)
		_, _, _ = procGlobalUnlock.Call(hMem)
		handles[i] = hMem
	}

	clipboardMu.Lock()
	defer clipboardMu.Unlock()

	// Win32 clipboard ownership is thread-affine; pin this goroutine to one OS thread
	// across OpenClipboard -> EmptyClipboard -> SetClipboardData -> CloseClipboard.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	opened := false
	var openErr error
	for i := 0; i < 25; i++ {
		r, _, err := procOpenClipboard.Call(0)
		if r != 0 {
			opened = true
			break
		}
		openErr = err
		wait := time.Duration(10+i*2) * time.Millisecond
		if wait > 40*time.Millisecond {
			wait = 40 * time.Millisecond
		}
		time.Sleep(wait)
	}
	if !opened {
		freeUntransferred()
		return fmt.Errorf("OpenClipboard failed: %w", openErr)
	}
	defer procCloseClipboard.Call()

	if r, _, emptyErr := procEmptyClipboard.Call(); r == 0 {
		freeUntransferred()
		return fmt.Errorf("EmptyClipboard failed: %w", emptyErr)
	}

	for i, ent := range entries {
		r, _, setErr := procSetClipData.Call(ent.format, handles[i])
		if r == 0 {
			freeUntransferred()
			return fmt.Errorf("SetClipboardData(%s) failed: %w", ent.label, setErr)
		}
		// Ownership of handles[i] transferred to the OS clipboard on success; do not GlobalFree.
		transferred[i] = true
	}
	return nil
}
