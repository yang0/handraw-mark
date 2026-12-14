//go:build windows

package capture

import (
	"bytes"
	"image/png"
	"testing"
)

func TestCreateTopDownDIB32AndBGRAToRGBA(t *testing.T) {
	hBmp, pix, err := createTopDownDIB32(0, 4, 3)
	if err != nil {
		t.Fatalf("createTopDownDIB32 failed: %v", err)
	}
	defer procDeleteObject.Call(hBmp)

	if len(pix) != 4*3*4 {
		t.Fatalf("unexpected pixel buffer len: got %d want %d", len(pix), 4*3*4)
	}
	// Write a BGRA pixel (B=0x11, G=0x22, R=0x33, A=0x00) at pixel 0.
	pix[0], pix[1], pix[2], pix[3] = 0x11, 0x22, 0x33, 0x00

	img := bgraToRGBA(pix, 4, 3)
	if img.Pix[0] != 0x33 || img.Pix[1] != 0x22 || img.Pix[2] != 0x11 || img.Pix[3] != 0xFF {
		t.Fatalf("unexpected RGBA pixel 0: got %x want 332211ff", img.Pix[:4])
	}
}

func TestCaptureFullDesktopAndRect(t *testing.T) {
	bounds := VirtualDesktopBounds()
	if bounds.Empty() {
		t.Skip("headless session without virtual desktop")
	}
	shot, err := CaptureFullDesktop()
	if err != nil {
		t.Fatalf("CaptureFullDesktop failed: %v", err)
	}
	if shot.Width != bounds.Dx() || shot.Height != bounds.Dy() {
		t.Fatalf("unexpected desktop shot dimensions: got %dx%d want %dx%d", shot.Width, shot.Height, bounds.Dx(), bounds.Dy())
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(shot.PNG))
	if err != nil {
		t.Fatalf("CaptureFullDesktop PNG decode failed: %v", err)
	}
	if cfg.Width != shot.Width || cfg.Height != shot.Height {
		t.Fatalf("PNG dimensions mismatch: got %dx%d want %dx%d", cfg.Width, cfg.Height, shot.Width, shot.Height)
	}

	rectImg, err := CaptureScreenRectRGBA(bounds.Min.X, bounds.Min.Y, 64, 48)
	if err != nil {
		t.Fatalf("CaptureScreenRectRGBA failed: %v", err)
	}
	if rectImg.Bounds().Dx() != 64 || rectImg.Bounds().Dy() != 48 {
		t.Fatalf("unexpected rect capture dimensions: %v", rectImg.Bounds())
	}
}
