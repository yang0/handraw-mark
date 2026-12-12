package desktop

import (
	"fmt"
	"testing"
	"time"
)

func TestAcquireSingleInstanceLockLifecycle(t *testing.T) {
	lockName := fmt.Sprintf("HandrawMarkTestLock_%d", time.Now().UnixNano())

	release1, already1, err := AcquireSingleInstance(lockName)
	if err != nil {
		t.Fatalf("first AcquireSingleInstance error: %v", err)
	}
	if already1 {
		t.Fatalf("expected first AcquireSingleInstance to succeed, got alreadyRunning=true")
	}

	release2, already2, err := AcquireSingleInstance(lockName)
	if err != nil {
		t.Fatalf("second AcquireSingleInstance error: %v", err)
	}
	if !already2 {
		release2()
		release1()
		t.Fatalf("expected second AcquireSingleInstance to report alreadyRunning=true")
	}
	release2()

	// Release first lock -> third acquire must succeed cleanly
	release1()

	release3, already3, err := AcquireSingleInstance(lockName)
	if err != nil {
		t.Fatalf("third AcquireSingleInstance error: %v", err)
	}
	defer release3()
	if already3 {
		t.Fatalf("expected third AcquireSingleInstance after release to succeed")
	}
}
