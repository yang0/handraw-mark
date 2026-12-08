package capture

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/png"
)

// CropPNG crops a rectangular region (in pixels) out of a PNG image.
func CropPNG(pngBytes []byte, x, y, w, h int) ([]byte, error) {
	if w <= 1 || h <= 1 {
		return nil, errors.New("crop region is too small")
	}
	src, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return nil, err
	}
	sb := src.Bounds()
	rect := image.Rect(sb.Min.X+x, sb.Min.Y+y, sb.Min.X+x+w, sb.Min.Y+y+h).Intersect(sb)
	if rect.Dx() <= 1 || rect.Dy() <= 1 {
		return nil, errors.New("crop region outside image bounds")
	}

	dst := image.NewRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	draw.Draw(dst, dst.Bounds(), src, rect.Min, draw.Src)

	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
