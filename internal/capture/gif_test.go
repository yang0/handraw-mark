package capture

import (
	"bytes"
	"context"
	"image"
	"image/gif"
	"testing"
	"time"
)

func TestRecordGIFKeepsDurationAndChangedPixels(t *testing.T) {
	size := image.Pt(3, 2)
	pixels := make([]uint32, size.X*size.Y)
	stop := make(chan time.Time, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var encoded bytes.Buffer
	var start time.Time
	grabs := 0
	err := recordGIF(ctx, stop, &encoded, size, func() ([]uint32, error) {
		grabs++
		if grabs == 2 {
			pixels[0] = 0xff000000 // DIB alpha must not create a visible change.
		}
		if grabs == 3 {
			pixels[5] = 0xff0000
			stop <- start.Add(600 * time.Millisecond)
		}
		return pixels, nil
	}, func(at time.Time) { start = at }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	result, err := gif.DecodeAll(&encoded)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Image) != 2 || result.LoopCount != 0 || result.Config.Width != size.X || result.Config.Height != size.Y {
		t.Fatalf("unexpected GIF dimensions, frame count or looping: %+v", result)
	}
	if got := result.Image[1].Bounds(); got != image.Rect(2, 1, 3, 2) {
		t.Fatalf("changed rectangle = %v", got)
	}
	if r, g, b, _ := result.Image[1].At(2, 1).RGBA(); r != 0xffff || g != 0 || b != 0 {
		t.Fatalf("changed pixel was not preserved: %x %x %x", r, g, b)
	}
	if result.Delay[0] < 15 || result.Delay[0]+result.Delay[1] != 60 {
		t.Fatalf("wrong GIF timing %v", result.Delay)
	}
}
