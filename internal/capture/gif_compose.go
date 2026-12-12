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
	"math"
	"os"
)

// GIFOverlaySegment applies a transparent annotation/frame PNG to an inclusive frame range [StartFrame, EndFrame].
type GIFOverlaySegment struct {
	StartFrame int
	EndFrame   int
	OverlayPNG []byte
	OffsetX    int
	OffsetY    int
}

// GIFComposeOptions controls non-destructive trim, speed adjustment, and per-segment overlays when exporting a GIF.
type GIFComposeOptions struct {
	TrimStart int
	TrimEnd   int     // inclusive; <=0 or >=lastFrame means keep through last frame
	Speed     float64 // default 1.0 (e.g. 0.5, 1.0, 1.5, 2.0)
	Segments  []GIFOverlaySegment
}

// ComposeAnnotatedGIF overlays a single transparent annotation/frame PNG on top of every frame
// of rawGIF, preserving original timing, disposal semantics, and loop count.
func ComposeAnnotatedGIF(rawGIF, overlayPNG []byte, offsetX, offsetY int) ([]byte, error) {
	return ComposeAnnotatedGIFWithOptions(rawGIF, GIFComposeOptions{
		Segments: []GIFOverlaySegment{
			{
				StartFrame: 0,
				EndFrame:   math.MaxInt32,
				OverlayPNG: overlayPNG,
				OffsetX:    offsetX,
				OffsetY:    offsetY,
			},
		},
	})
}

// ComposeAnnotatedGIFWithOptions composites segmented overlays, trim range, and speed onto an animated GIF
// while always accumulating logical GIF canvas frames from frame 0 so delta frames after TrimStart stay intact.
func ComposeAnnotatedGIFWithOptions(rawGIF []byte, opts GIFComposeOptions) ([]byte, error) {
	src, err := gif.DecodeAll(bytes.NewReader(rawGIF))
	if err != nil {
		return nil, err
	}
	totalFrames := len(src.Image)
	if totalFrames == 0 {
		return nil, errors.New("empty source GIF")
	}

	gifW, gifH := src.Config.Width, src.Config.Height
	if gifW <= 0 || gifH <= 0 {
		b := src.Image[0].Bounds()
		gifW, gifH = b.Dx(), b.Dy()
	}

	trimStart := opts.TrimStart
	if trimStart < 0 {
		trimStart = 0
	}
	if trimStart >= totalFrames {
		trimStart = totalFrames - 1
	}
	trimEnd := opts.TrimEnd
	if trimEnd <= 0 || trimEnd >= totalFrames {
		trimEnd = totalFrames - 1
	}
	if trimEnd < trimStart {
		trimEnd = trimStart
	}

	speed := opts.Speed
	if speed <= 0 || math.IsNaN(speed) || math.IsInf(speed, 0) {
		speed = 1.0
	}
	if speed < 0.25 {
		speed = 0.25
	}
	if speed > 4.0 {
		speed = 4.0
	}

	type decodedSegment struct {
		start   int
		end     int
		rgba    *image.RGBA
		offsetX int
		offsetY int
	}

	outW, outH := gifW, gifH
	defaultOffsetX, defaultOffsetY := 0, 0
	var segs []decodedSegment
	for _, seg := range opts.Segments {
		if len(seg.OverlayPNG) == 0 {
			continue
		}
		ovImg, decErr := png.Decode(bytes.NewReader(seg.OverlayPNG))
		if decErr != nil {
			return nil, decErr
		}
		ovRGBA := imageToRGBA(ovImg)
		w, h := ovRGBA.Bounds().Dx(), ovRGBA.Bounds().Dy()
		if w <= 0 || h <= 0 {
			continue
		}
		ox, oy := seg.OffsetX, seg.OffsetY
		if ox < 0 {
			ox = 0
		}
		if oy < 0 {
			oy = 0
		}
		if len(segs) == 0 {
			outW, outH = w, h
			defaultOffsetX, defaultOffsetY = ox, oy
		}
		segs = append(segs, decodedSegment{
			start:   seg.StartFrame,
			end:     seg.EndFrame,
			rgba:    ovRGBA,
			offsetX: ox,
			offsetY: oy,
		})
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
	for i := 0; i <= trimEnd; i++ {
		srcFrame := src.Image[i]
		var disp byte
		if i < len(src.Disposal) {
			disp = src.Disposal[i]
		}
		if disp == gif.DisposalPrevious {
			copy(prevSnap, accum.Pix)
		}

		// Always accumulate logical GIF frame from index 0 so delta frames after TrimStart render cleanly.
		draw.Draw(accum, srcFrame.Bounds(), srcFrame, srcFrame.Bounds().Min, draw.Over)

		if i >= trimStart {
			var activeSeg *decodedSegment
			for sIdx := range segs {
				if i >= segs[sIdx].start && i <= segs[sIdx].end {
					activeSeg = &segs[sIdx]
					break
				}
			}

			ox, oy := defaultOffsetX, defaultOffsetY
			if activeSeg != nil {
				ox, oy = activeSeg.offsetX, activeSeg.offsetY
			}

			draw.Draw(composed, composed.Bounds(), &image.Uniform{C: paper}, image.Point{}, draw.Src)
			dstRect := image.Rect(ox, oy, ox+gifW, oy+gifH)
			draw.Draw(composed, dstRect, accum, image.Point{}, draw.Over)
			if activeSeg != nil && activeSeg.rgba != nil {
				draw.Draw(composed, composed.Bounds(), activeSeg.rgba, activeSeg.rgba.Bounds().Min, draw.Over)
			}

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
			if i < len(src.Delay) && src.Delay[i] > 0 {
				delay = src.Delay[i]
			}
			scaledDelay := int(math.Round(float64(delay) / speed))
			if scaledDelay < 2 {
				scaledDelay = 2
			}
			if bounds.Empty() && len(frames) > 0 {
				frames[len(frames)-1].delay += scaledDelay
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
				frames = append(frames, composedFrame{bounds: bounds, delay: scaledDelay})
			}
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
