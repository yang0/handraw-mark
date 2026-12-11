package capture

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"testing"
)

func TestComposeAnnotatedGIFPreservesFramesAndAppliesOverlay(t *testing.T) {
	pal := color.Palette{
		color.RGBA{255, 255, 255, 255},
		color.RGBA{30, 120, 220, 255},
		color.RGBA{40, 180, 90, 255},
	}
	makeFrame := func(idx uint8) *image.Paletted {
		img := image.NewPaletted(image.Rect(0, 0, 40, 30), pal)
		for i := range img.Pix {
			img.Pix[i] = idx
		}
		return img
	}
	var srcBuf bytes.Buffer
	err := gif.EncodeAll(&srcBuf, &gif.GIF{
		Image:     []*image.Paletted{makeFrame(1), makeFrame(2)},
		Delay:     []int{12, 18},
		LoopCount: 0,
		Config:    image.Config{ColorModel: pal, Width: 40, Height: 30},
	})
	if err != nil {
		t.Fatalf("encode src gif: %v", err)
	}

	// Overlay PNG (transparent everywhere except a bright red mark at (4..12, 4..12))
	overlay := image.NewRGBA(image.Rect(0, 0, 40, 30))
	red := color.RGBA{220, 40, 40, 255}
	for y := 4; y < 12; y++ {
		for x := 4; x < 12; x++ {
			overlay.SetRGBA(x, y, red)
		}
	}
	var ovBuf bytes.Buffer
	if err := png.Encode(&ovBuf, overlay); err != nil {
		t.Fatalf("encode overlay png: %v", err)
	}

	outBytes, err := ComposeAnnotatedGIF(srcBuf.Bytes(), ovBuf.Bytes(), 0, 0)
	if err != nil {
		t.Fatalf("ComposeAnnotatedGIF: %v", err)
	}

	decoded, err := gif.DecodeAll(bytes.NewReader(outBytes))
	if err != nil {
		t.Fatalf("decode output gif: %v", err)
	}
	if len(decoded.Image) != 2 {
		t.Fatalf("expected 2 frames, got %d", len(decoded.Image))
	}
	if decoded.Delay[0] != 12 || decoded.Delay[1] != 18 {
		t.Fatalf("unexpected delays: %v", decoded.Delay)
	}

	// Verify frame 0 has red annotation at (8,8) and blue bg at (30,20)
	r0, g0, b0, _ := decoded.Image[0].At(8, 8).RGBA()
	if r0>>8 < 180 || g0>>8 > 80 {
		t.Fatalf("expected red annotation on frame 0, got rgb(%d,%d,%d)", r0>>8, g0>>8, b0>>8)
	}
	bg0r, bg0g, bg0b, _ := decoded.Image[0].At(30, 20).RGBA()
	if bg0b>>8 < 180 || bg0r>>8 > 80 {
		t.Fatalf("expected blue background on frame 0, got rgb(%d,%d,%d)", bg0r>>8, bg0g>>8, bg0b>>8)
	}

	// Frame 1 delta should change background pixel (30,20) to green while keeping red overlay intact
	canvas := image.NewRGBA(image.Rect(0, 0, 40, 30))
	for _, fr := range decoded.Image {
		b := fr.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				canvas.Set(x, y, fr.At(x, y))
			}
		}
	}
	r1, g1, b1, _ := canvas.At(8, 8).RGBA()
	if r1>>8 < 180 || g1>>8 > 80 {
		t.Fatalf("expected red annotation preserved on frame 1, got rgb(%d,%d,%d)", r1>>8, g1>>8, b1>>8)
	}
	bg1r, bg1g, bg1b, _ := canvas.At(30, 20).RGBA()
	if bg1g>>8 < 150 || bg1b>>8 > 120 {
		t.Fatalf("expected green animated background on frame 1, got rgb(%d,%d,%d)", bg1r>>8, bg1g>>8, bg1b>>8)
	}
}
