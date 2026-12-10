package project

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/yang0/handraw-mark/internal/schema"
)

func encodeSolidPNG(t *testing.T, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func TestSaveItemExportPNGDoesNotOverwriteSameTitle(t *testing.T) {
	mgr, err := NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	p, err := mgr.CreateProject("同名导出测试", "")
	if err != nil {
		t.Fatalf("CreateProject: %v", err)
	}

	rawA := encodeSolidPNG(t, color.RGBA{220, 40, 40, 255})
	rawB := encodeSolidPNG(t, color.RGBA{40, 120, 220, 255})

	itemA, err := mgr.AddImageBytes("屏幕截图", rawA, schema.SourceMeta{Kind: "snip"}, nil, nil)
	if err != nil {
		t.Fatalf("AddImageBytes A: %v", err)
	}
	itemB, err := mgr.AddImageBytes("屏幕截图", rawB, schema.SourceMeta{Kind: "snip"}, nil, nil)
	if err != nil {
		t.Fatalf("AddImageBytes B: %v", err)
	}

	out1, err := mgr.SaveItemExportPNG(itemA.ID, itemA.Doc, rawA, "")
	if err != nil {
		t.Fatalf("SaveItemExportPNG 1: %v", err)
	}
	want1 := filepath.Join(p.Dir, "exports", "屏幕截图.png")
	if out1 != want1 {
		t.Fatalf("expected %q, got %q", want1, out1)
	}
	firstBytes, err := os.ReadFile(out1)
	if err != nil {
		t.Fatalf("ReadFile 1: %v", err)
	}

	// Second item with identical title must NOT overwrite 屏幕截图.png
	out2, err := mgr.SaveItemExportPNG(itemB.ID, itemB.Doc, rawB, "")
	if err != nil {
		t.Fatalf("SaveItemExportPNG 2: %v", err)
	}
	want2 := filepath.Join(p.Dir, "exports", "屏幕截图-2.png")
	if out2 != want2 {
		t.Fatalf("expected %q, got %q", want2, out2)
	}

	// Third export with same title gets -3.png
	out3, err := mgr.SaveItemExportPNG(itemA.ID, itemA.Doc, rawA, "")
	if err != nil {
		t.Fatalf("SaveItemExportPNG 3: %v", err)
	}
	want3 := filepath.Join(p.Dir, "exports", "屏幕截图-3.png")
	if out3 != want3 {
		t.Fatalf("expected %q, got %q", want3, out3)
	}

	// First file must still be completely intact
	afterFirst, err := os.ReadFile(out1)
	if err != nil {
		t.Fatalf("ReadFile 1 after: %v", err)
	}
	if !bytes.Equal(firstBytes, afterFirst) {
		t.Fatalf("first exported PNG was modified/overwritten!")
	}

	// Explicit customPath (Save As) writes directly without suffixing
	custom := filepath.Join(t.TempDir(), "custom-name")
	outCustom, err := mgr.SaveItemExportPNG(itemA.ID, itemA.Doc, rawA, custom)
	if err != nil {
		t.Fatalf("SaveItemExportPNG custom: %v", err)
	}
	if outCustom != custom+".png" {
		t.Fatalf("expected %q, got %q", custom+".png", outCustom)
	}
}
