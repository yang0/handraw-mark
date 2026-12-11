package render

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/yang0/handraw-mark/internal/schema"
	"github.com/yang0/handraw-mark/web"
)

func makeSolidPNG(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode solid png: %v", err)
	}
	return buf.Bytes()
}

func TestRenderHeadlessPNGPreservesStickers(t *testing.T) {
	basePNG := makeSolidPNG(t, 200, 200, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	stickerPNG := makeSolidPNG(t, 40, 40, color.RGBA{R: 220, G: 30, B: 30, A: 255})
	stickerDataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(stickerPNG)

	doc := &schema.Document{
		Version: 1,
		Canvas: schema.CanvasSpec{
			Width:            200,
			Height:           200,
			DevicePixelRatio: 1,
			Frame:            "none",
		},
		Annotations: []schema.Annotation{
			{
				ID:        "st-1",
				Type:      "sticker",
				Rect:      &schema.Rect{X: 80, Y: 80, W: 40, H: 40},
				ImageData: stickerDataURL,
			},
		},
	}

	outBytes, err := RenderHeadlessPNG(context.Background(), web.FS, doc, basePNG)
	if err != nil {
		t.Fatalf("RenderHeadlessPNG failed: %v", err)
	}

	decoded, err := png.Decode(bytes.NewReader(outBytes))
	if err != nil {
		t.Fatalf("decode rendered png: %v", err)
	}

	// Center pixel (100, 100) must be bright red from the sticker rather than white background.
	r, g, b, a := decoded.At(100, 100).RGBA()
	r8, g8, b8, a8 := uint8(r>>8), uint8(g>>8), uint8(b>>8), uint8(a>>8)
	if r8 < 180 || g8 > 80 || b8 > 80 || a8 < 200 {
		t.Fatalf("expected red sticker pixel at (100,100), got rgba(%d,%d,%d,%d) — sticker was dropped during headless render", r8, g8, b8, a8)
	}
}
