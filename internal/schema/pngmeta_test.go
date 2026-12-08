package schema

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func makeTestPNG(t *testing.T, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 12))
	for y := 0; y < 12; y++ {
		for x := 0; x < 16; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestEmbedAndExtractPNG(t *testing.T) {
	rawBg := makeTestPNG(t, color.RGBA{R: 240, G: 235, B: 225, A: 255})
	rendered := makeTestPNG(t, color.RGBA{R: 200, G: 60, B: 40, A: 255})

	doc := &Document{
		Canvas: CanvasSpec{Width: 1440, Height: 900},
		Annotations: []Annotation{
			{
				ID:   "ann-1",
				Type: "callout",
				Arrow: &ArrowSpec{
					Style: "curved",
					From:  Point{X: 100, Y: 100},
					To:    Point{X: 300, Y: 80},
				},
				Label: &LabelSpec{Text: "点这里登录", X: 60, Y: 110},
				Seed:  12345,
			},
		},
	}

	embedded, err := EmbedPNG(rendered, doc, rawBg)
	if err != nil {
		t.Fatalf("EmbedPNG failed: %v", err)
	}

	// Standard Go image/png decoder must still decode the exported PNG cleanly.
	decodedImg, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("standard png.Decode failed: %v", err)
	}
	if decodedImg.Bounds().Dx() != 16 || decodedImg.Bounds().Dy() != 12 {
		t.Fatalf("unexpected decoded bounds: %v", decodedImg.Bounds())
	}

	gotDoc, gotRaw, found, err := ExtractPNG(embedded)
	if err != nil {
		t.Fatalf("ExtractPNG failed: %v", err)
	}
	if !found {
		t.Fatalf("expected embedded metadata to be found")
	}
	if len(gotDoc.Annotations) != 1 || gotDoc.Annotations[0].Label.Text != "点这里登录" {
		t.Fatalf("unexpected extracted doc: %+v", gotDoc)
	}
	if !bytes.Equal(gotRaw, rawBg) {
		t.Fatalf("extracted raw base PNG did not match original")
	}

	// Re-embedding should replace old chunks without duplicating them.
	gotDoc.Annotations[0].Label.Text = "点击登录账号"
	reembedded, err := EmbedPNG(embedded, gotDoc, gotRaw)
	if err != nil {
		t.Fatalf("re-embed failed: %v", err)
	}
	gotDoc2, gotRaw2, found2, err := ExtractPNG(reembedded)
	if err != nil || !found2 {
		t.Fatalf("ExtractPNG after re-embed failed: found=%v err=%v", found2, err)
	}
	if gotDoc2.Annotations[0].Label.Text != "点击登录账号" {
		t.Fatalf("expected updated label, got %q", gotDoc2.Annotations[0].Label.Text)
	}
	if !bytes.Equal(gotRaw2, rawBg) {
		t.Fatalf("raw base PNG drifted after re-embed")
	}
}
