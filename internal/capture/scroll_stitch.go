package capture

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/png"
)

// ScrollOptions configures universal current-window scrolling long screenshot capture.
type ScrollOptions struct {
	X             int     // Virtual desktop X of capture region
	Y             int     // Virtual desktop Y of capture region
	Width         int     // Width of capture region
	Height        int     // Height of capture region
	WindowHandle  uintptr // Optional HWND to bring to foreground before scrolling
	MaxFrames     int     // Max scroll steps (default 28)
	MaxHeight     int     // Max stitched height in pixels (default 22000)
	WheelNotches  int     // Mouse wheel notches down per step (default 4)
	SettleDelayMs int     // Delay after each wheel scroll in ms (default 300)
	Title         string
}

type ScrollResult struct {
	PNG        []byte
	Width      int
	Height     int
	FrameCount int
	StoppedBy  string // bottom | max_frames | max_height | user_esc
}

// StitchScrollFrames stitches consecutive downward-scrolled RGBA screenshots of the same dimensions
// into one seamless long PNG, automatically ignoring fixed headers/footers and right-edge scrollbars.
func StitchScrollFrames(frames []*image.RGBA, maxHeight int) (*image.RGBA, error) {
	if len(frames) == 0 {
		return nil, errors.New("no frames to stitch")
	}
	if maxHeight <= 0 {
		maxHeight = 22000
	}
	first := frames[0]
	w := first.Bounds().Dx()
	h := first.Bounds().Dy()
	if w <= 0 || h <= 0 {
		return nil, errors.New("invalid frame size")
	}
	if len(frames) == 1 {
		return cloneRGBA(first), nil
	}

	// Detect common fixed top header & fixed bottom footer across the first moving pair
	topStatic, botStatic := 0, 0
	for i := 1; i < len(frames); i++ {
		if frames[i].Bounds().Dx() != w || frames[i].Bounds().Dy() != h {
			continue
		}
		if !FramesNearlyIdentical(frames[i-1], frames[i], 0, 0) {
			topStatic, botStatic = detectStaticMargins(frames[i-1], frames[i])
			break
		}
	}
	if topStatic+botStatic >= h-48 {
		topStatic, botStatic = 0, 0
	}

	type sliceSpec struct {
		frame *image.RGBA
		srcY0 int
		srcY1 int
	}

	// Keep the top header + dynamic content of Frame 0 (footer will be appended once from the last frame)
	bodyBottom := h - botStatic
	slices := []sliceSpec{
		{frame: first, srcY0: 0, srcY1: bodyBottom},
	}
	totalH := bodyBottom
	prev := first

	for i := 1; i < len(frames); i++ {
		curr := frames[i]
		if curr.Bounds().Dx() != w || curr.Bounds().Dy() != h {
			continue
		}
		if FramesNearlyIdentical(prev, curr, topStatic, botStatic) {
			continue
		}
		shift := findScrollShift(prev, curr, topStatic, botStatic)
		if shift <= 0 {
			continue
		}
		srcY0 := bodyBottom - shift
		if srcY0 < topStatic {
			srcY0 = topStatic
		}
		srcY1 := bodyBottom
		if srcY1 <= srcY0 {
			continue
		}
		if totalH+(srcY1-srcY0)+botStatic > maxHeight {
			rem := maxHeight - totalH - botStatic
			if rem > 0 {
				slices = append(slices, sliceSpec{frame: curr, srcY0: srcY0, srcY1: srcY0 + rem})
				totalH += rem
			}
			prev = curr
			break
		}
		slices = append(slices, sliceSpec{frame: curr, srcY0: srcY0, srcY1: srcY1})
		totalH += srcY1 - srcY0
		prev = curr
	}

	// Append the fixed bottom footer once from the last frame
	if botStatic > 0 {
		slices = append(slices, sliceSpec{frame: prev, srcY0: h - botStatic, srcY1: h})
		totalH += botStatic
	}

	out := image.NewRGBA(image.Rect(0, 0, w, totalH))
	dstY := 0
	for _, sl := range slices {
		sh := sl.srcY1 - sl.srcY0
		if sh <= 0 {
			continue
		}
		draw.Draw(out, image.Rect(0, dstY, w, dstY+sh), sl.frame, image.Pt(sl.frame.Bounds().Min.X, sl.frame.Bounds().Min.Y+sl.srcY0), draw.Src)
		dstY += sh
	}
	return out, nil
}

func EncodeRGBAAsPNG(img *image.RGBA) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

// FramesNearlyIdentical returns true when the dynamic band between [topStatic, h-botStatic]
// has negligible pixel difference (indicating scroll reached bottom).
func FramesNearlyIdentical(a, b *image.RGBA, topStatic, botStatic int) bool {
	w := a.Bounds().Dx()
	h := a.Bounds().Dy()
	if b.Bounds().Dx() != w || b.Bounds().Dy() != h || w <= 0 || h <= 0 {
		return false
	}
	y0 := topStatic
	y1 := h - botStatic
	if y1-y0 < 10 {
		y0, y1 = 0, h
	}
	// Exclude far-right 36px scrollbar gutter when comparing
	x0 := min(24, w/12)
	x1 := max(x0+1, w-min(36, w/8))
	stepX := max(1, (x1-x0)/32)
	stepY := max(1, (y1-y0)/40)

	var diffSum int64
	var count int64
	for y := y0; y < y1; y += stepY {
		for x := x0; x < x1; x += stepX {
			diffSum += pixelDiff(a, b, x, y, x, y)
			count++
		}
	}
	if count == 0 {
		return true
	}
	return float64(diffSum)/float64(count*3) < 1.6
}

func detectStaticMargins(a, b *image.RGBA) (topStatic, botStatic int) {
	w := a.Bounds().Dx()
	h := a.Bounds().Dy()
	maxMargin := h * 42 / 100
	x0 := min(24, w/12)
	x1 := max(x0+1, w-min(36, w/8))
	stepX := max(1, (x1-x0)/28)

	rowSimilar := func(y int) bool {
		var sum int64
		var cnt int64
		for x := x0; x < x1; x += stepX {
			sum += pixelDiff(a, b, x, y, x, y)
			cnt++
		}
		if cnt == 0 {
			return true
		}
		return float64(sum)/float64(cnt*3) < 2.2
	}

	for y := 0; y < maxMargin; y++ {
		if !rowSimilar(y) {
			break
		}
		topStatic = y + 1
	}
	// Require a real contiguous static bar (>= 14px) so a thin white border doesn't eat content
	if topStatic < 14 {
		topStatic = 0
	}

	for dy := 0; dy < maxMargin; dy++ {
		y := h - 1 - dy
		if y <= topStatic+48 || !rowSimilar(y) {
			break
		}
		botStatic = dy + 1
	}
	if botStatic < 14 {
		botStatic = 0
	}
	return topStatic, botStatic
}

// findScrollShift finds how many vertical pixels the content moved UP between prev and curr.
func findScrollShift(prev, curr *image.RGBA, topStatic, botStatic int) int {
	w := prev.Bounds().Dx()
	h := prev.Bounds().Dy()
	y0 := topStatic
	y1 := h - botStatic
	bandH := y1 - y0
	if bandH < 48 {
		return 0
	}

	x0 := min(28, w/10)
	x1 := max(x0+1, w-min(40, w/8))
	stepX := max(1, (x1-x0)/36)

	stripH := min(32, max(16, bandH/12))

	// Build 2 candidate anchor strips:
	// 1. Primary: highest-texture strip in the BOTTOM 28% of prev's dynamic band (handles large scroll jumps up to ~75% of viewport!)
	// 2. Fallback: highest-texture strip in the lower 65% (handles pages whose very bottom is blank whitespace)
	pickBestAnchor := func(fromY, toY int) int {
		if toY < fromY {
			return fromY
		}
		bestY := toY
		bestE := int64(-1)
		for ay := toY; ay >= fromY; ay -= 4 {
			e := stripTextureEnergy(prev, ay, stripH, x0, x1, stepX)
			if e > bestE {
				bestE = e
				bestY = ay
			}
		}
		return bestY
	}
	bottomLimit := y1 - stripH - 2
	anchors := []int{
		pickBestAnchor(max(y0+stripH, y1-bandH*28/100), bottomLimit),
		pickBestAnchor(max(y0+stripH, y0+bandH/3), bottomLimit),
	}

	bestShift := -1
	bestScore := 1e9

	for _, anchor := range anchors {
		maxShift := anchor - y0
		if maxShift < 4 {
			continue
		}
		compareAt := func(shift int, rowStep int) float64 {
			var sum int64
			var cnt int64
			for k := 0; k < stripH; k += rowStep {
				py := anchor + k
				cy := anchor - shift + k
				for x := x0; x < x1; x += stepX {
					sum += pixelDiff(prev, curr, x, py, x, cy)
					cnt++
				}
			}
			if cnt == 0 {
				return 1e9
			}
			return float64(sum) / float64(cnt*3)
		}

		candShift := -1
		candScore := 1e9
		// Pass 1: coarse step 2px
		for s := 4; s <= maxShift; s += 2 {
			sc := compareAt(s, 2)
			if sc < candScore {
				candScore = sc
				candShift = s
			}
		}
		// Pass 2: fine refine +-3px at 1px precision
		if candShift > 0 {
			lo := max(1, candShift-3)
			hi := min(maxShift, candShift+3)
			candScore = 1e9
			for s := lo; s <= hi; s++ {
				sc := compareAt(s, 1)
				if sc < candScore {
					candScore = sc
					candShift = s
				}
			}
		}
		if candShift > 0 && candScore < bestScore {
			bestScore = candScore
			bestShift = candShift
		}
		if bestScore < 4.0 {
			break
		}
	}

	// Verify overlap quality; if match is clean (MAD < 16), use exact shift!
	if bestShift > 0 && bestScore < 16.0 {
		return bestShift
	}

	// Fallback if window jumped more than 1 full page in a single scroll step:
	// append full dynamic band so no content is dropped.
	return bandH
}

func stripTextureEnergy(img *image.RGBA, yStart, stripH, x0, x1, stepX int) int64 {
	var energy int64
	for y := yStart; y < yStart+stripH-2; y += 3 {
		for x := x0; x < x1-stepX; x += stepX {
			energy += pixelDiff(img, img, x, y, x+stepX, y)
			energy += pixelDiff(img, img, x, y, x, y+2)
		}
	}
	return energy
}

func pixelDiff(a, b *image.RGBA, ax, ay, bx, by int) int64 {
	ai := a.PixOffset(a.Bounds().Min.X+ax, a.Bounds().Min.Y+ay)
	bi := b.PixOffset(b.Bounds().Min.X+bx, b.Bounds().Min.Y+by)
	dr := int64(a.Pix[ai+0]) - int64(b.Pix[bi+0])
	dg := int64(a.Pix[ai+1]) - int64(b.Pix[bi+1])
	db := int64(a.Pix[ai+2]) - int64(b.Pix[bi+2])
	if dr < 0 {
		dr = -dr
	}
	if dg < 0 {
		dg = -dg
	}
	if db < 0 {
		db = -db
	}
	return dr + dg + db
}
