package capture

import (
	"compress/flate"
	"context"
	"image"
	"image/color"
	"image/gif"
	"io"
	"os"
	"sort"
	"time"
)

const (
	GIFRecordingLimit = 30 * time.Second
	gifFrameInterval  = 100 * time.Millisecond
	gifMaxEdge        = 960
)

type gifFrame struct {
	bounds image.Rectangle
	at     time.Duration
}

func gifFrameSize(region image.Rectangle) image.Point {
	w, h := region.Dx(), region.Dy()
	scale := max(w, h)
	if scale <= gifMaxEdge {
		return image.Pt(w, h)
	}
	return image.Pt(max(1, w*gifMaxEdge/scale), max(1, h*gifMaxEdge/scale))
}

// recordGIF holds only two raw frames in memory. Changed rectangles are cached
// on disk so the final palette can represent the whole recording.
func recordGIF(ctx context.Context, stop <-chan time.Time, out io.Writer, size image.Point,
	grab func() ([]uint32, error), started func(time.Time), encoding func(),
) error {
	cache, err := os.CreateTemp("", "handraw-gif-*.frames")
	if err != nil {
		return err
	}
	defer os.Remove(cache.Name())
	defer cache.Close()
	compressed, err := flate.NewWriter(cache, flate.BestSpeed)
	if err != nil {
		return err
	}

	previous := make([]uint32, size.X*size.Y)
	row := make([]byte, size.X*3)
	var frames []gifFrame
	var histogram [1 << 15]int
	captureFrame := func(at time.Duration) error {
		pixels, err := grab()
		if err != nil {
			return err
		}
		bounds := image.Rectangle{Max: size}
		if len(frames) > 0 {
			bounds = gifChangedBounds(size, previous, pixels)
		}
		if bounds.Empty() {
			return nil
		}
		copy(previous, pixels)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				pixel := pixels[y*size.X+x]
				i := (x - bounds.Min.X) * 3
				row[i], row[i+1], row[i+2] = byte(pixel>>16), byte(pixel>>8), byte(pixel)
				if (x+y*3)%7 == 0 || (x == bounds.Min.X && y == bounds.Min.Y) {
					histogram[gifColorKey(row[i], row[i+1], row[i+2])]++
				}
			}
			if _, err := compressed.Write(row[:bounds.Dx()*3]); err != nil {
				return err
			}
		}
		frames = append(frames, gifFrame{bounds, at})
		return nil
	}

	if err := ctx.Err(); err != nil {
		return err
	}
	if err := captureFrame(0); err != nil {
		return err
	}
	begin := time.Now()
	started(begin)
	ticker := time.NewTicker(gifFrameInterval)
	defer ticker.Stop()
	limit := time.NewTimer(GIFRecordingLimit)
	defer limit.Stop()

	var duration time.Duration
recording:
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case end := <-stop:
			duration = min(end.Sub(begin), GIFRecordingLimit)
			break recording
		case <-limit.C:
			duration = GIFRecordingLimit
			break recording
		case <-ticker.C:
			// A ready tick and a ready stop can be selected in either order.
			// Check the stop again before accepting a newer frame timestamp.
			now := time.Now()
			select {
			case end := <-stop:
				duration = min(end.Sub(begin), GIFRecordingLimit)
				break recording
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
			at := now.Sub(begin)
			if at < GIFRecordingLimit {
				if err := captureFrame(at); err != nil {
					return err
				}
			}
		}
	}
	ticker.Stop()
	encoding()
	if err := compressed.Close(); err != nil {
		return err
	}
	if _, err := cache.Seek(0, io.SeekStart); err != nil {
		return err
	}
	reader := flate.NewReader(cache)
	defer reader.Close()
	palette, indices := gifPalette(&histogram)
	animation := gif.GIF{Config: image.Config{ColorModel: palette, Width: size.X, Height: size.Y}}
	previousEnd := 0
	for i, frame := range frames {
		if err := ctx.Err(); err != nil {
			return err
		}
		indexed := image.NewPaletted(frame.bounds, palette)
		width := frame.bounds.Dx()
		for y := 0; y < frame.bounds.Dy(); y++ {
			if _, err := io.ReadFull(reader, row[:width*3]); err != nil {
				return err
			}
			for x := 0; x < width; x++ {
				offset := x * 3
				indexed.Pix[y*width+x] = indices[gifColorKey(row[offset], row[offset+1], row[offset+2])]
			}
		}
		end := duration
		if i+1 < len(frames) {
			end = frames[i+1].at
		}
		endCS := max(previousEnd+2, int((end+5*time.Millisecond)/(10*time.Millisecond)))
		animation.Image = append(animation.Image, indexed)
		animation.Delay = append(animation.Delay, endCS-previousEnd)
		animation.Disposal = append(animation.Disposal, gif.DisposalNone)
		previousEnd = endCS
	}
	return gif.EncodeAll(gifContextWriter{ctx, out}, &animation)
}

type gifContextWriter struct {
	ctx context.Context
	io.Writer
}

func (w gifContextWriter) Write(p []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	return w.Writer.Write(p)
}

func gifChangedBounds(size image.Point, previous, current []uint32) image.Rectangle {
	bounds := image.Rectangle{Min: size}
	for y := 0; y < size.Y; y++ {
		for x := 0; x < size.X; x++ {
			i := y*size.X + x
			if (previous[i]^current[i])&0xffffff != 0 {
				bounds.Min.X = min(bounds.Min.X, x)
				bounds.Min.Y = min(bounds.Min.Y, y)
				bounds.Max.X = max(bounds.Max.X, x+1)
				bounds.Max.Y = y + 1
			}
		}
	}
	return bounds
}

func gifColorKey(r, g, b byte) int {
	return int(r>>3)<<10 | int(g>>3)<<5 | int(b>>3)
}

type gifColor struct {
	rgb   [3]int
	count int
}

func gifColorFromKey(key int) [3]int {
	expand := func(value int) int { return value<<3 | value>>2 }
	return [3]int{expand(key >> 10), expand(key >> 5 & 31), expand(key & 31)}
}

// gifPalette uses weighted median cuts on the sampled 5-bit RGB histogram.
func gifPalette(histogram *[1 << 15]int) (color.Palette, []byte) {
	var samples []gifColor
	for key, count := range histogram {
		if count > 0 {
			samples = append(samples, gifColor{gifColorFromKey(key), count})
		}
	}
	palette := make(color.Palette, 0, 256)
	var split func([]gifColor, int)
	split = func(samples []gifColor, slots int) {
		var total int
		var weighted [3]int
		low, high := samples[0].rgb, samples[0].rgb
		for _, sample := range samples {
			total += sample.count
			for channel, value := range sample.rgb {
				weighted[channel] += value * sample.count
				low[channel] = min(low[channel], value)
				high[channel] = max(high[channel], value)
			}
		}
		if slots == 1 || len(samples) == 1 {
			palette = append(palette, color.RGBA{R: byte(weighted[0] / total), G: byte(weighted[1] / total), B: byte(weighted[2] / total), A: 255})
			return
		}
		channel := 0
		for i := 1; i < 3; i++ {
			if high[i]-low[i] > high[channel]-low[channel] {
				channel = i
			}
		}
		sort.Slice(samples, func(i, j int) bool { return samples[i].rgb[channel] < samples[j].rgb[channel] })
		var seen int
		mid := 1
		for mid < len(samples)-1 {
			seen += samples[mid-1].count
			if seen >= total/2 {
				break
			}
			mid++
		}
		half := max(slots/2, slots-(len(samples)-mid))
		half = min(half, mid)
		split(samples[:mid], half)
		split(samples[mid:], slots-half)
	}
	split(samples, min(256, len(samples)))
	indices := make([]byte, len(histogram))
	for key := range indices {
		rgb := gifColorFromKey(key)
		indices[key] = byte(palette.Index(color.RGBA{R: byte(rgb[0]), G: byte(rgb[1]), B: byte(rgb[2]), A: 255}))
	}
	return palette, indices
}
