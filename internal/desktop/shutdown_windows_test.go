//go:build windows && !nogui

package desktop

import (
	"testing"
	"time"
)

func TestHotkeyStopBoundedWhenWorkerDoesNotClose(t *testing.T) {
	m := newMultiHotkeyManager()
	m.Stop() // idempotent when never started

	m.done = make(chan struct{}) // intentionally never closed
	start := time.Now()
	m.Stop()
	if elapsed := time.Since(start); elapsed < 1200*time.Millisecond || elapsed > 3*time.Second {
		t.Fatalf("expected bounded stop wait around 1.5s, got %v", elapsed)
	}
}
