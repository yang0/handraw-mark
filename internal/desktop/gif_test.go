//go:build !nogui

package desktop

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestGIFControlsUsePhysicalMonitorBounds(t *testing.T) {
	screens := []*application.Screen{
		{ScaleFactor: 1, PhysicalWorkArea: application.Rect{Width: 1920, Height: 1032}},
		{ScaleFactor: 1.5, PhysicalWorkArea: application.Rect{X: -2560, Y: -120, Width: 2560, Height: 1392}},
	}
	region := image.Rect(-2200, 100, -1400, 750)
	bounds, overlaps := gifControlBounds(region, screens)
	if overlaps || bounds.Overlaps(region) || bounds.Min.X >= 0 || bounds.Dx() != gifControlWidth*3/2 {
		t.Fatalf("control position = %v, overlaps = %v", bounds, overlaps)
	}
	region = image.Rect(-2560, -120, 1920, 1400)
	bounds, overlaps = gifControlBounds(region, screens)
	if bounds.Empty() || !overlaps || !bounds.Overlaps(region) {
		t.Fatalf("fullscreen position = %v, overlaps = %v", bounds, overlaps)
	}
}

func TestUniqueGIFPathAvoidsOverwrite(t *testing.T) {
	dir := t.TempDir()
	p1 := uniqueGIFPath(dir, "handraw-20261211-010203")
	if filepath.Base(p1) != "handraw-20261211-010203.gif" {
		t.Fatalf("first path = %q", p1)
	}
	if err := os.WriteFile(p1, []byte("gif1"), 0o644); err != nil {
		t.Fatal(err)
	}
	p2 := uniqueGIFPath(dir, "handraw-20261211-010203")
	if filepath.Base(p2) != "handraw-20261211-010203-2.gif" {
		t.Fatalf("second path = %q", p2)
	}
}
