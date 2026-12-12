//go:build !windows

package desktop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/yang0/handraw-mark/internal/targets"
)

// AcquireSingleInstance acquires a non-blocking advisory flock so only one GUI process runs at a time.
// The kernel automatically releases the lock when the process exits or crashes.
func AcquireSingleInstance(name string) (release func(), alreadyRunning bool, err error) {
	if name == "" {
		name = "handraw-mark"
	}
	dir := targets.ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return func() {}, false, err
	}
	lockPath := filepath.Join(dir, name+".lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return func() {}, false, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return func() {}, true, nil
		}
		return func() {}, false, err
	}
	_ = f.Truncate(0)
	_, _ = f.Seek(0, 0)
	_, _ = fmt.Fprintf(f, "%d\n", os.Getpid())

	var once sync.Once
	release = func() {
		once.Do(func() {
			_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
			_ = f.Close()
		})
	}
	return release, false, nil
}

// AllowForegroundProcess is a no-op on macOS/Linux.
func AllowForegroundProcess(int) {}
