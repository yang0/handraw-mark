package desktop

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func makeTestAnimatedGIF(t *testing.T) []byte {
	t.Helper()
	pal := color.Palette{
		color.RGBA{255, 0, 0, 255},
		color.RGBA{0, 128, 255, 255},
	}
	mkFrame := func(idx uint8) *image.Paletted {
		img := image.NewPaletted(image.Rect(0, 0, 16, 16), pal)
		for i := range img.Pix {
			img.Pix[i] = idx
		}
		return img
	}
	var buf bytes.Buffer
	err := gif.EncodeAll(&buf, &gif.GIF{
		Image: []*image.Paletted{mkFrame(0), mkFrame(1)},
		Delay: []int{10, 15},
	})
	if err != nil {
		t.Fatalf("encode test gif: %v", err)
	}
	return buf.Bytes()
}

func TestLoadLocalImagePreservesAnimatedGIF(t *testing.T) {
	raw := makeTestAnimatedGIF(t)
	p := filepath.Join(t.TempDir(), "anim.gif")
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := loadLocalImageAsPNG(p)
	if err != nil {
		t.Fatalf("loadLocalImageAsPNG failed: %v", err)
	}
	if !isGIFBytes(got) {
		t.Fatalf("expected raw GIF bytes preserved, got magic %q", string(got[:min(8, len(got))]))
	}
	decoded, err := gif.DecodeAll(bytes.NewReader(got))
	if err != nil {
		t.Fatalf("decode returned gif: %v", err)
	}
	if len(decoded.Image) != 2 {
		t.Fatalf("expected 2 frames preserved, got %d", len(decoded.Image))
	}
}

func TestCopyAndReadAnimatedGIFClipboardWindows(t *testing.T) {
	if runtime.GOOS != "windows" || os.Getenv("CI") != "" {
		t.Skip("interactive windows-only clipboard roundtrip test")
	}
	raw := makeTestAnimatedGIF(t)
	if err := CopyImageBytes(raw); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "access is denied") {
			t.Skipf("interactive desktop clipboard unavailable in current session: %v", err)
		}
		t.Fatalf("CopyImageBytes(gif) failed: %v", err)
	}
	imgs, err := ReadClipboardImages("en-US")
	if err != nil {
		t.Fatalf("ReadClipboardImages failed: %v", err)
	}
	if len(imgs) == 0 {
		t.Fatalf("expected at least 1 clipboard image")
	}
	if !isGIFBytes(imgs[0].PNG) {
		t.Fatalf("expected animated GIF bytes from clipboard, got header %q", string(imgs[0].PNG[:min(8, len(imgs[0].PNG))]))
	}
	decoded, err := gif.DecodeAll(bytes.NewReader(imgs[0].PNG))
	if err != nil {
		t.Fatalf("gif.DecodeAll failed: %v", err)
	}
	if len(decoded.Image) != 2 {
		t.Fatalf("expected 2 frames after Windows clipboard round-trip, got %d", len(decoded.Image))
	}
}
