package applog

import (
	"strings"
	"testing"
)

func TestAppLogLifecycleAndReport(t *testing.T) {
	dir := t.TempDir()
	SetDir(dir)
	defer SetDir("")

	if err := Init("1.1.10"); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	Infof("SNIP", "started capture mode=%s", "gif")
	Warnf("GIF", "fallback SRCCOPY used")
	Errorf("CAPTURE", "simulated error line")

	tail, size, err := ReadTail(4096)
	if err != nil {
		t.Fatalf("ReadTail failed: %v", err)
	}
	if size <= 0 {
		t.Fatalf("expected non-zero log size, got %d", size)
	}
	for _, want := range []string{"[INFO] [SNIP] started capture mode=gif", "[WARN] [GIF]", "[ERROR] [CAPTURE] simulated error line"} {
		if !strings.Contains(tail, want) {
			t.Fatalf("expected log tail to contain %q, got:\n%s", want, tail)
		}
	}

	rep := BuildReport("1.1.10", 4096)
	if rep.Version != "1.1.10" {
		t.Fatalf("unexpected report version: %q", rep.Version)
	}
	if !strings.Contains(rep.Markdown, "诊断反馈报告") || !strings.Contains(rep.Markdown, "simulated error line") {
		t.Fatalf("unexpected markdown report:\n%s", rep.Markdown)
	}

	if err := Clear(); err != nil {
		t.Fatalf("Clear failed: %v", err)
	}
	afterClear, _, err := ReadTail(4096)
	if err != nil {
		t.Fatalf("ReadTail after Clear failed: %v", err)
	}
	if strings.Contains(afterClear, "simulated error line") {
		t.Fatalf("expected old entries cleared, still found in:\n%s", afterClear)
	}
	if !strings.Contains(afterClear, "Diagnostic log cleared by user") {
		t.Fatalf("expected clear marker in log, got:\n%s", afterClear)
	}
}
