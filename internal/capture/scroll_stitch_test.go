package capture

import (
	"image"
	"image/color"
	"testing"
)

// TestStitchScrollFramesWithFixedHeaderFooter synthesizes a 1400px tall document
// with a 50px fixed top navbar and 40px fixed bottom status bar, slices it into
// 4 overlapping 420px viewport frames (with a moving right-edge scrollbar!),
// and verifies StitchScrollFrames reconstructs the exact document height and pixels!
func TestStitchScrollFramesWithFixedHeaderFooter(t *testing.T) {
	const (
		vw      = 360
		vh      = 420
		headerH = 50
		footerH = 40
		bodyH   = vh - headerH - footerH // 330px visible scrolling body
		docH    = 990                    // total scrolling body height
	)

	// Build unique textured scrolling document body
	doc := image.NewRGBA(image.Rect(0, 0, vw, docH))
	for y := 0; y < docH; y++ {
		for x := 0; x < vw; x++ {
			// Unique row-dependent pattern + horizontal stripes so every row has distinct RGB signature
			r := uint8((y*7 + x*3) % 251)
			g := uint8((y*13 + (x/12)*19) % 241)
			b := uint8((y*5 + (y/24)*37 + x) % 233)
			if (y/30)%2 == 0 && x > 40 && x < vw-50 {
				r = uint8((int(r) + 80) % 255)
			}
			doc.SetRGBA(x, y, color.RGBA{r, g, b, 255})
		}
	}

	makeFrame := func(scrollY int, thumbY int) *image.RGBA {
		f := image.NewRGBA(image.Rect(0, 0, vw, vh))
		// Fixed top header
		for y := 0; y < headerH; y++ {
			for x := 0; x < vw; x++ {
				f.SetRGBA(x, y, color.RGBA{45, 55, 72, 255})
			}
		}
		// Scrolling body
		for y := 0; y < bodyH; y++ {
			sy := scrollY + y
			for x := 0; x < vw; x++ {
				f.SetRGBA(x, headerH+y, doc.RGBAAt(x, sy))
			}
		}
		// Moving right-edge scrollbar thumb (should NOT confuse overlap matcher!)
		for y := headerH; y < vh-footerH; y++ {
			for x := vw - 14; x < vw; x++ {
				c := color.RGBA{230, 230, 230, 255}
				if y >= headerH+thumbY && y < headerH+thumbY+50 {
					c = color.RGBA{120, 120, 120, 255}
				}
				f.SetRGBA(x, y, c)
			}
		}
		// Fixed bottom footer
		for y := vh - footerH; y < vh; y++ {
			for x := 0; x < vw; x++ {
				f.SetRGBA(x, y, color.RGBA{240, 236, 228, 255})
			}
		}
		return f
	}

	// Simulate scrolling down by 190, 210, 260 (final scrollY = 660 => 660+330 = 990)
	frames := []*image.RGBA{
		makeFrame(0, 0),
		makeFrame(190, 60),
		makeFrame(400, 130),
		makeFrame(660, 220),
	}

	stitched, err := StitchScrollFrames(frames, 10000)
	if err != nil {
		t.Fatalf("StitchScrollFrames failed: %v", err)
	}

	expectedH := headerH + docH + footerH // 50 + 990 + 40 = 1080
	gotH := stitched.Bounds().Dy()
	if gotH != expectedH {
		t.Fatalf("expected stitched height %d, got %d", expectedH, gotH)
	}

	// Verify top header, middle body row, and bottom footer pixels match exact ground truth
	if got := stitched.RGBAAt(100, 10); got != (color.RGBA{45, 55, 72, 255}) {
		t.Fatalf("header pixel mismatch: %+v", got)
	}
	if got, want := stitched.RGBAAt(120, headerH+500), doc.RGBAAt(120, 500); got != want {
		t.Fatalf("stitched body pixel at y=500 mismatch: got %+v want %+v", got, want)
	}
	if got := stitched.RGBAAt(100, expectedH-10); got != (color.RGBA{240, 236, 228, 255}) {
		t.Fatalf("footer pixel mismatch: %+v", got)
	}
}
