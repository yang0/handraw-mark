//go:build windows

package desktop

import (
	"fmt"
	"sync"
	"syscall"
	"unsafe"
)

var (
	kernel32SI               = syscall.NewLazyDLL("kernel32.dll")
	user32SI                 = syscall.NewLazyDLL("user32.dll")
	procCreateMutexW         = kernel32SI.NewProc("CreateMutexW")
	procReleaseMutex         = kernel32SI.NewProc("ReleaseMutex")
	procCloseHandle          = kernel32SI.NewProc("CloseHandle")
	procAllowSetForegroundW  = user32SI.NewProc("AllowSetForegroundWindow")
)

const (
	errAlreadyExists = syscall.Errno(183)
	asfwAny          = ^uintptr(0) // ASFW_ANY (-1)
)

// AcquireSingleInstance acquires a per-user Windows named Mutex so only one GUI process runs at a time.
// The OS automatically releases the Mutex if the owning process exits or crashes.
func AcquireSingleInstance(name string) (release func(), alreadyRunning bool, err error) {
	if name == "" {
		name = "HandrawMarkSingleInstance"
	}
	mutexName, err := syscall.UTF16PtrFromString("Local\\" + name)
	if err != nil {
		return func() {}, false, err
	}
	handle, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(mutexName)))
	if handle == 0 {
		return func() {}, false, fmt.Errorf("CreateMutexW failed: %w", callErr)
	}
	if callErr == errAlreadyExists {
		_, _, _ = procCloseHandle.Call(handle)
		return func() {}, true, nil
	}

	var once sync.Once
	release = func() {
		once.Do(func() {
			_, _, _ = procReleaseMutex.Call(handle)
			_, _, _ = procCloseHandle.Call(handle)
		})
	}
	return release, false, nil
}

// AllowForegroundProcess grants foreground window activation permission to an already-running
// desktop instance so its window pops to the front instead of merely flashing in the taskbar.
func AllowForegroundProcess(pid int) {
	if pid > 0 {
		_, _, _ = procAllowSetForegroundW.Call(uintptr(pid))
	} else {
		_, _, _ = procAllowSetForegroundW.Call(asfwAny)
	}
}
