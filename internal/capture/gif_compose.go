package capture

import (
	"bytes"
	"compress/flate"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"io"
	"os"
)

// ComposeAnnotatedGIF overlays a transparent annotation/frame PNG on top of every frame
// of rawGIF, preserving original timing, disposal semantics, and loop count.
func ComposeAnnotatedGIF(rawGIF, overlayPNG []byte, offsetX, offsetY int) ([]byte, error) {
	src, err := gif.DecodeAll(bytes.NewReader(rawGIF))
	if err != nil {
		return nil, err
	}
	if len(src.Image) == 0 {
		return nil, errors.New("empty source GIF")
	}
	overlayImg, err := png.Decode(bytes.NewReader(overlayPNG))
	if err != nil {
		return nil, err
	}
	overlayRGBA := imageToRGBA(overlayImg)
	outW := overlayRGBA.Bounds().Dx()
	outH := overlayRGBA.Bounds().Dy()
	if outW <= 0 || outH <= 0 {
		return nil, errors.New("empty annotation overlay")
	}

	gifW, gifH := src.Config.Width, src.Config.Height
	if gifW <= 0 || gifH <= 0 {
		b := src.Image[0].Bounds()
		gifW, gifH = b.Dx(), b.Dy()
	}
	if offsetX < 0 {
		offsetX = 0
	}
	if offsetY < 0 {
		offsetY = 0
	}

	cache, err := os.CreateTemp("", "handraw-gif-compose-*.frames")
	if err != nil {
		return nil, err
	}
	defer os.Remove(cache.Name())
	defer cache.Close()
	compressed, err := flate.NewWriter(cache, flate.BestSpeed)
	if err != nil {
		return nil, err
	}

	accum := image.NewRGBA(image.Rect(0, 0, gifW, gifH))
	prevSnap := make([]byte, len(accum.Pix))
	composed := image.NewRGBA(image.Rect(0, 0, outW, outH))
	outSize := image.Pt(outW, outH)
	prevPixels := make([]uint32, outW*outH)
	curPixels := make([]uint32, outW*outH)
	row := make([]byte, outW*3)

	type composedFrame struct {
		bounds image.Rectangle
		delay  int
	}
	var frames []composedFrame
	var histogram [1 << 15]int

	paper := color.RGBA{R: 255, G: 253, B: 249, A: 255}
	for i, srcFrame := range src.Image {
		var disp byte
		if i < len(src.Disposal) {
			disp = src.Disposal[i]
		}
		if disp == gif.DisposalPrevious {
			copy(prevSnap, accum.Pix)
		}

		// Draw GIF frame onto accumulated logical GIF canvas
		draw.Draw(accum, srcFrame.Bounds(), srcFrame, srcFrame.Bounds().Min, draw.Over)

		// Composite background paper + animated frame at (offsetX, offsetY) + annotation overlay
		draw.Draw(composed, composed.Bounds(), &image.Uniform{C: paper}, image.Point{}, draw.Src)
		dstRect := image.Rect(offsetX, offsetY, offsetX+gifW, offsetY+gifH)
		draw.Draw(composed, dstRect, accum, image.Point{}, draw.Over)
		draw.Draw(composed, composed.Bounds(), overlayRGBA, overlayRGBA.Bounds().Min, draw.Over)

		for y := 0; y < outH; y++ {
			off := y * composed.Stride
			rowIdx := y * outW
			for x := 0; x < outW; x++ {
				p := off + x*4
				curPixels[rowIdx+x] = uint32(composed.Pix[p])<<16 | uint32(composed.Pix[p+1])<<8 | uint32(composed.Pix[p+2])
			}
		}

		bounds := image.Rectangle{Max: outSize}
		if len(frames) > 0 {
			bounds = gifChangedBounds(outSize, prevPixels, curPixels)
		}
		delay := 10
		if i < len(src.Delay) {
			delay = src.Delay[i]
		}
		if bounds.Empty() && len(frames) > 0 {
			frames[len(frames)-1].delay += delay
		} else {
			copy(prevPixels, curPixels)
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					pixel := curPixels[y*outW+x]
					j := (x - bounds.Min.X) * 3
					row[j], row[j+1], row[j+2] = byte(pixel>>16), byte(pixel>>8), byte(pixel)
					if (x+y*3)%7 == 0 || (x == bounds.Min.X && y == bounds.Min.Y) {
						histogram[gifColorKey(row[j], row[j+1], row[j+2])]++
					}
				}
				if _, err := compressed.Write(row[:bounds.Dx()*3]); err != nil {
					return nil, err
				}
			}
			frames = append(frames, composedFrame{bounds: bounds, delay: delay})
		}

		switch disp {
		case gif.DisposalBackground:
			draw.Draw(accum, srcFrame.Bounds(), image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			copy(accum.Pix, prevSnap)
		}
	}

	if err := compressed.Close(); err != nil {
		return nil, err
	}
	if _, err := cache.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	reader := flate.NewReader(cache)
	defer reader.Close()

	palette, indices := gifPalette(&histogram)
	outAnim := gif.GIF{
		Config:    image.Config{ColorModel: palette, Width: outW, Height: outH},
		LoopCount: src.LoopCount,
	}
	for _, fr := range frames {
		indexed := image.NewPaletted(fr.bounds, palette)
		w := fr.bounds.Dx()
		for y := 0; y < fr.bounds.Dy(); y++ {
			if _, err := io.ReadFull(reader, row[:w*3]); err != nil {
				return nil, err
			}
			for x := 0; x < w; x++ {
				o := x * 3
				indexed.Pix[y*w+x] = indices[gifColorKey(row[o], row[o+1], row[o+2])]
			}
		}
		outAnim.Image = append(outAnim.Image, indexed)
		outAnim.Delay = append(outAnim.Delay, fr.delay)
		outAnim.Disposal = append(outAnim.Disposal, gif.DisposalNone)
	}

	var outBuf bytes.Buffer
	if err := gif.EncodeAll(&outBuf, &outAnim); err != nil {
		return nil, err
	}
	return outBuf.Bytes(), nil
}

func imageToRGBA(img image.Image) *image.RGBA {
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba
	}
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	return dst
}
