//go:build !nogui

package desktop

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yang0/handraw-mark/internal/project"
	"github.com/yang0/handraw-mark/internal/server"
	"github.com/yang0/handraw-mark/web"
)

func TestRequestQuitIsIdempotentAndCleansUpState(t *testing.T) {
	mgr, err := project.NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	srv := server.New(web.FS, mgr)
	var releaseCount atomic.Int32
	srv.SetReleaseInstanceLock(func() {
		releaseCount.Add(1)
	})

	tmpGIF := filepath.Join(t.TempDir(), "recording.gif")
	if err := os.WriteFile(tmpGIF, []byte("GIF89a"), 0o644); err != nil {
		t.Fatalf("write temp gif: %v", err)
	}
	var canceled atomic.Bool
	rec := &gifRecording{
		id:     "quit-test",
		phase:  "recording",
		file:   tmpGIF,
		cancel: func() { canceled.Store(true) },
	}

	h := &wailsHost{
		srv:     srv,
		hotkeys: newMultiHotkeyManager(),
	}
	h.gif.Store(rec)

	var wg sync.WaitGroup
	for _, src := range []string{"orb_menu", "tray_menu", "host_quit"} {
		wg.Add(1)
		go func(s string) {
			defer wg.Done()
			h.requestQuit(s)
		}(src)
	}
	wg.Wait()

	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if canceled.Load() && releaseCount.Load() == 1 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	if !h.quitting.Load() {
		t.Fatalf("expected h.quitting to be true")
	}
	if !canceled.Load() {
		t.Fatalf("expected active GIF recording to be canceled during quit")
	}
	if _, err := os.Stat(tmpGIF); !os.IsNotExist(err) {
		t.Fatalf("expected aborted GIF temp file to be removed, stat err=%v", err)
	}
	if got := releaseCount.Load(); got != 1 {
		t.Fatalf("expected single-instance lock release once, got %d", got)
	}
	if err := h.StartSnip("region"); err == nil {
		t.Fatalf("expected StartSnip to reject calls once quitting started")
	}
	// Calling ShowOrbMenu or HideOrb while quitting must return cleanly without invoking Wails.
	h.ShowOrbMenu()
	h.HideOrb()
	h.ShowMain("")
}
