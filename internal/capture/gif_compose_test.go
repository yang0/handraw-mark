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

func TestComposeAnnotatedGIFWithTrimSpeedAndSegments(t *testing.T) {
	pal := color.Palette{
		color.RGBA{255, 255, 255, 255},
		color.RGBA{20, 40, 120, 255},
		color.RGBA{30, 120, 40, 255},
		color.RGBA{120, 30, 120, 255},
		color.RGBA{20, 110, 120, 255},
	}
	makeFrame := func(idx uint8) *image.Paletted {
		img := image.NewPaletted(image.Rect(0, 0, 32, 24), pal)
		for i := range img.Pix {
			img.Pix[i] = idx
		}
		return img
	}
	var srcBuf bytes.Buffer
	err := gif.EncodeAll(&srcBuf, &gif.GIF{
		Image: []*image.Paletted{makeFrame(1), makeFrame(2), makeFrame(3), makeFrame(4), makeFrame(1)},
		Delay: []int{20, 20, 20, 20, 20},
		Config: image.Config{ColorModel: pal, Width: 32, Height: 24},
	})
	if err != nil {
		t.Fatalf("encode src gif: %v", err)
	}

	makeOv := func(c color.RGBA) []byte {
		ov := image.NewRGBA(image.Rect(0, 0, 32, 24))
		for y := 2; y < 10; y++ {
			for x := 2; x < 10; x++ {
				ov.SetRGBA(x, y, c)
			}
		}
		var b bytes.Buffer
		if err := png.Encode(&b, ov); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}

	ovRed := makeOv(color.RGBA{230, 30, 30, 255})
	ovYellow := makeOv(color.RGBA{240, 220, 20, 255})

	outBytes, err := ComposeAnnotatedGIFWithOptions(srcBuf.Bytes(), GIFComposeOptions{
		TrimStart: 1,
		TrimEnd:   3, // keeps frames 1, 2, 3 -> 3 output frames
		Speed:     2.0,
		Segments: []GIFOverlaySegment{
			{StartFrame: 1, EndFrame: 1, OverlayPNG: ovRed},
			{StartFrame: 2, EndFrame: 3, OverlayPNG: ovYellow},
		},
	})
	if err != nil {
		t.Fatalf("ComposeAnnotatedGIFWithOptions: %v", err)
	}
	dec, err := gif.DecodeAll(bytes.NewReader(outBytes))
	if err != nil {
		t.Fatalf("decode output gif: %v", err)
	}
	if len(dec.Image) != 3 {
		t.Fatalf("expected 3 trimmed frames, got %d", len(dec.Image))
	}
	for i, d := range dec.Delay {
		if d != 10 {
			t.Fatalf("expected 2x speed delay 10 on frame %d, got %d", i, d)
		}
	}
	// Frame 0 of output (= original frame 1) should have red overlay at (5,5)
	r0, g0, _, _ := dec.Image[0].At(5, 5).RGBA()
	if r0>>8 < 180 || g0>>8 > 80 {
		t.Fatalf("expected red segment overlay on output frame 0, got r=%d g=%d", r0>>8, g0>>8)
	}
	// Composite through output frame 2 (= original frame 3) -> should have yellow overlay at (5,5)
	canvas := image.NewRGBA(image.Rect(0, 0, 32, 24))
	for _, fr := range dec.Image {
		b := fr.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				canvas.Set(x, y, fr.At(x, y))
			}
		}
	}
	r2, g2, b2, _ := canvas.At(5, 5).RGBA()
	if r2>>8 < 190 || g2>>8 < 170 || b2>>8 > 90 {
		t.Fatalf("expected yellow segment overlay on output frame 2, got rgb(%d,%d,%d)", r2>>8, g2>>8, b2>>8)
	}
}
