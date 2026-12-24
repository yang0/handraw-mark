package desktop

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func makeTestColorPNG(t *testing.T) []byte {
	t.Helper()
	// Odd width (3x2) intentionally tests 4-byte DIB row stride padding (3*3=9 -> padded to 12).
	img := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	img.SetNRGBA(0, 0, color.NRGBA{R: 220, G: 30, B: 40, A: 255})  // top-left: red
	img.SetNRGBA(1, 0, color.NRGBA{R: 255, G: 255, B: 255, A: 0}) // top-mid: fully transparent -> white on DIB
	img.SetNRGBA(2, 0, color.NRGBA{R: 20, G: 200, B: 60, A: 255}) // top-right: green
	img.SetNRGBA(0, 1, color.NRGBA{R: 30, G: 80, B: 230, A: 255}) // bottom-left: blue
	img.SetNRGBA(1, 1, color.NRGBA{R: 0, G: 0, B: 0, A: 128})     // bottom-mid: 50% black over white -> ~127 gray
	img.SetNRGBA(2, 1, color.NRGBA{R: 240, G: 210, B: 30, A: 255}) // bottom-right: yellow
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestBuildDIBFromPNGPixelLayoutAndAlpha(t *testing.T) {
	raw := makeTestColorPNG(t)
	dib, pngOut, w, h, err := buildDIBFromPNG(raw)
	if err != nil {
		t.Fatalf("buildDIBFromPNG failed: %v", err)
	}
	if w != 3 || h != 2 {
		t.Fatalf("unexpected dimensions %dx%d", w, h)
	}
	if !bytes.Equal(pngOut, raw) {
		t.Fatalf("expected PNG bytes preserved verbatim")
	}
	const headerSize = 40
	const stride = 12 // (3*3 + 3) &^ 3
	if len(dib) != headerSize+stride*h {
		t.Fatalf("unexpected DIB size=%d want=%d", len(dib), headerSize+stride*h)
	}
	if got := binary.LittleEndian.Uint32(dib[0:4]); got != headerSize {
		t.Fatalf("biSize=%d want=%d", got, headerSize)
	}
	if got := int32(binary.LittleEndian.Uint32(dib[4:8])); got != 3 {
		t.Fatalf("biWidth=%d want=3", got)
	}
	if got := int32(binary.LittleEndian.Uint32(dib[8:12])); got != 2 {
		t.Fatalf("biHeight=%d want=2 (bottom-up)", got)
	}
	if got := binary.LittleEndian.Uint16(dib[14:16]); got != 24 {
		t.Fatalf("biBitCount=%d want=24", got)
	}

	// Bottom-up DIB: row 0 in DIB is y=1 (bottom of image), row 1 in DIB is y=0 (top of image).
	checkBGR := func(dibRow, x int, wantR, wantG, wantB uint8) {
		t.Helper()
		off := headerSize + dibRow*stride + x*3
		b, g, r := dib[off], dib[off+1], dib[off+2]
		if r != wantR || g != wantG || b != wantB {
			t.Fatalf("dibRow=%d x=%d got RGB(%d,%d,%d) want RGB(%d,%d,%d)", dibRow, x, r, g, b, wantR, wantG, wantB)
		}
	}
	// Bottom row (y=1 -> dibRow=0)
	checkBGR(0, 0, 30, 80, 230)   // blue
	checkBGR(0, 1, 127, 127, 127) // 50% black composited on white
	checkBGR(0, 2, 240, 210, 30)  // yellow
	// Top row (y=0 -> dibRow=1)
	checkBGR(1, 0, 220, 30, 40)   // red
	checkBGR(1, 1, 255, 255, 255) // transparent -> white
	checkBGR(1, 2, 20, 200, 60)   // green
}

func TestCopyAndReadPNGClipboardWindows(t *testing.T) {
	if runtime.GOOS != "windows" || os.Getenv("CI") != "" {
		t.Skip("interactive windows-only clipboard roundtrip test")
	}
	raw := makeTestColorPNG(t)
	start := time.Now()
	if err := CopyImageBytes(raw); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "access is denied") {
			t.Skipf("interactive desktop clipboard unavailable in current session: %v", err)
		}
		t.Fatalf("CopyImageBytes(png) failed: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 800*time.Millisecond {
		t.Fatalf("expected fast native Win32 clipboard copy, took %v", elapsed)
	}

	imgs, err := ReadClipboardImages("en-US")
	if err != nil {
		t.Fatalf("ReadClipboardImages failed: %v", err)
	}
	if len(imgs) == 0 {
		t.Fatalf("expected at least 1 clipboard image")
	}
	decoded, err := png.Decode(bytes.NewReader(imgs[0].PNG))
	if err != nil {
		t.Fatalf("png.Decode clipboard image failed: %v", err)
	}
	b := decoded.Bounds()
	if b.Dx() != 3 || b.Dy() != 2 {
		t.Fatalf("unexpected decoded clipboard image bounds %dx%d", b.Dx(), b.Dy())
	}
	checkCorner := func(x, y int, wantR, wantG, wantB uint8) {
		t.Helper()
		r16, g16, b16, _ := decoded.At(b.Min.X+x, b.Min.Y+y).RGBA()
		r, g, bl := uint8(r16>>8), uint8(g16>>8), uint8(b16>>8)
		if r != wantR || g != wantG || bl != wantB {
			t.Fatalf("pixel (%d,%d) got RGB(%d,%d,%d) want RGB(%d,%d,%d)", x, y, r, g, bl, wantR, wantG, wantB)
		}
	}
	checkCorner(0, 0, 220, 30, 40)  // top-left red (catches upside-down or BGR swap!)
	checkCorner(2, 0, 20, 200, 60)  // top-right green
	checkCorner(0, 1, 30, 80, 230)  // bottom-left blue
	checkCorner(2, 1, 240, 210, 30) // bottom-right yellow
}
