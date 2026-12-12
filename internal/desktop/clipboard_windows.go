//go:build windows

package desktop

import (
	"encoding/binary"
	"fmt"
	"os/exec"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

const (
	cfUnicodeText = 13
	cfHDrop       = 15
	gmemMoveable  = 0x0002
	gmemZeroInit  = 0x0040
)

var (
	modUser32Clip       = syscall.NewLazyDLL("user32.dll")
	modKernel32Clip     = syscall.NewLazyDLL("kernel32.dll")
	procOpenClipboard   = modUser32Clip.NewProc("OpenClipboard")
	procCloseClipboard  = modUser32Clip.NewProc("CloseClipboard")
	procEmptyClipboard  = modUser32Clip.NewProc("EmptyClipboard")
	procSetClipData     = modUser32Clip.NewProc("SetClipboardData")
	procGlobalAlloc     = modKernel32Clip.NewProc("GlobalAlloc")
	procGlobalLock      = modKernel32Clip.NewProc("GlobalLock")
	procGlobalUnlock    = modKernel32Clip.NewProc("GlobalUnlock")
	procGlobalFree      = modKernel32Clip.NewProc("GlobalFree")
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

func setClipboardBytesWindows(format uintptr, payload []byte, label string) error {
	hMem, _, allocErr := procGlobalAlloc.Call(gmemMoveable|gmemZeroInit, uintptr(len(payload)))
	if hMem == 0 {
		return fmt.Errorf("GlobalAlloc failed: %w", allocErr)
	}
	ptr, _, lockErr := procGlobalLock.Call(hMem)
	if ptr == 0 {
		_, _, _ = procGlobalFree.Call(hMem)
		return fmt.Errorf("GlobalLock failed: %w", lockErr)
	}
	dst := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), len(payload))
	copy(dst, payload)
	_, _, _ = procGlobalUnlock.Call(hMem)

	opened := false
	var openErr error
	for i := 0; i < 12; i++ {
		r, _, err := procOpenClipboard.Call(0)
		if r != 0 {
			opened = true
			break
		}
		openErr = err
		time.Sleep(40 * time.Millisecond)
	}
	if !opened {
		_, _, _ = procGlobalFree.Call(hMem)
		return fmt.Errorf("OpenClipboard failed: %w", openErr)
	}
	defer procCloseClipboard.Call()

	_, _, _ = procEmptyClipboard.Call()
	r, _, setErr := procSetClipData.Call(format, hMem)
	if r == 0 {
		_, _, _ = procGlobalFree.Call(hMem)
		return fmt.Errorf("SetClipboardData(%s) failed: %w", label, setErr)
	}
	// Ownership of hMem transfers to the OS clipboard on success; do not GlobalFree.
	return nil
}
