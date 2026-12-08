package layout

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/yang0/handraw-mark/internal/schema"
)

// MatchElement locates the best UI element matching query (text, aria-label, title, id, or selector).
// Also supports direct box syntax: "box:x,y,w,h".
func MatchElement(elements []schema.ElementInfo, query string) (*schema.ElementInfo, bool) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, false
	}

	// Direct box syntax: box:100,200,80,36
	if strings.HasPrefix(strings.ToLower(q), "box:") {
		parts := strings.Split(strings.TrimSpace(q[4:]), ",")
		if len(parts) == 4 {
			x, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
			y, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
			w, err3 := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
			h, err4 := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
			if err1 == nil && err2 == nil && err3 == nil && err4 == nil && w > 0 && h > 0 {
				return &schema.ElementInfo{
					Text:      "box",
					Clickable: true,
					Rect:      schema.Rect{X: x, Y: y, W: w, H: h},
				}, true
			}
		}
	}

	ql := strings.ToLower(q)
	// Strip common Chinese/English filler suffixes like "按钮" / "button" when matching fallback
	qCore := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(ql, "按钮"), "button"))

	var best *schema.ElementInfo
	bestScore := -1

	for i := range elements {
		el := elements[i]
		if el.Rect.W < 4 || el.Rect.H < 4 {
			continue
		}
		score := scoreElement(el, ql, qCore)
		if score > bestScore {
			bestScore = score
			elCopy := el
			best = &elCopy
		}
	}
	if best == nil || bestScore <= 0 {
		return nil, false
	}
	return best, true
}

func scoreElement(el schema.ElementInfo, ql, qCore string) int {
	text := strings.ToLower(strings.TrimSpace(el.Text))
	aria := strings.ToLower(strings.TrimSpace(el.AriaLabel))
	title := strings.ToLower(strings.TrimSpace(el.Title))
	id := strings.ToLower(strings.TrimSpace(el.ID))
	sel := strings.ToLower(strings.TrimSpace(el.Selector))

	score := 0
	if strings.HasPrefix(ql, "css:") {
		targetSel := strings.TrimSpace(ql[4:])
		if sel == targetSel || ("#"+id) == targetSel {
			return 200
		}
		if strings.Contains(sel, targetSel) {
			return 120
		}
		return 0
	}

	check := func(field string, exactPts, containsPts int) {
		if field == "" {
			return
		}
		if field == ql || (qCore != "" && field == qCore) {
			if exactPts > score {
				score = exactPts
			}
		} else if strings.Contains(field, ql) || (qCore != "" && strings.Contains(field, qCore)) {
			// Shorter fields with exact keyword win over huge paragraphs
			bonus := 0
			if len(field) <= len(ql)+12 {
				bonus = 18
			}
			pts := containsPts + bonus
			if pts > score {
				score = pts
			}
		}
	}

	check(text, 120, 75)
	check(aria, 115, 70)
	check(title, 105, 65)
	check(id, 100, 60)

	// Semantic UI fallback (e.g. "登录" matches "#btn-account" / "账号设置" when already signed in)
	if score == 0 {
		synonyms := semanticSynonyms(qCore)
		if len(synonyms) == 0 {
			synonyms = semanticSynonyms(ql)
		}
		for _, syn := range synonyms {
			if strings.Contains(text, syn) || strings.Contains(aria, syn) || strings.Contains(title, syn) || strings.Contains(id, syn) {
				score = 45
				break
			}
		}
	}

	if score == 0 {
		return 0
	}

	// Strongly prefer clickable controls (buttons, links) over passive labels
	if el.Clickable {
		score += 35
	}
	if el.Tag == "button" || el.Role == "button" {
		score += 15
	}
	// Penalize huge container elements
	if el.Rect.W > 500 || el.Rect.H > 200 {
		score -= 40
	}
	return score
}

// EstimateLabelSize estimates the bounding box of a handwritten label (including sticky-paper padding).
func EstimateLabelSize(text string, fontSize float64) (w, h float64) {
	if fontSize <= 0 {
		fontSize = 24
	}
	lines := strings.Split(text, "\n")
	maxLineW := 0.0
	for _, line := range lines {
		lw := 0.0
		for _, r := range line {
			if r > 127 {
				lw += fontSize * 1.05
			} else {
				lw += fontSize * 0.60
			}
		}
		if lw > maxLineW {
			maxLineW = lw
		}
	}
	if maxLineW < fontSize*2.5 {
		maxLineW = fontSize * 2.5
	}
	padX := 28.0
	padY := 18.0
	lineH := fontSize * 1.38
	w = maxLineW + padX
	h = float64(len(lines))*lineH + padY
	return w, h
}

// PlaceOptions tunes automatic callout label placement.
type PlaceOptions struct {
	PreferDir string // "", "top", "bottom", "left", "right", "tl", "tr", "bl", "br"
}

// PlaceCallout finds the cleanest non-overlapping position for a handwritten label near target
// and computes a natural curved Balsamiq-style arrow pointing to target's nearest edge.
func PlaceCallout(
	canvasW, canvasH float64,
	target schema.Rect,
	text string,
	fontSize float64,
	obstacles []schema.Rect,
	existing []schema.Rect,
) (schema.LabelSpec, schema.ArrowSpec, schema.Rect) {
	return PlaceCalloutWithOptions(canvasW, canvasH, target, text, fontSize, obstacles, existing, PlaceOptions{})
}

// PlaceCalloutWithOptions behaves like PlaceCallout while strongly preferring opts.PreferDir when set.
func PlaceCalloutWithOptions(
	canvasW, canvasH float64,
	target schema.Rect,
	text string,
	fontSize float64,
	obstacles []schema.Rect,
	existing []schema.Rect,
	opts PlaceOptions,
) (schema.LabelSpec, schema.ArrowSpec, schema.Rect) {
	if fontSize <= 0 {
		fontSize = 24
	}
	lw, lh := EstimateLabelSize(text, fontSize)
	tcx := target.X + target.W/2
	tcy := target.Y + target.H/2

	prefX, prefY, hasPref := directionVector(opts.PreferDir)

	type candidate struct {
		dx, dy float64 // direction unit vector from target center
		dist   float64 // gap between target edge and label edge
		bias   float64 // slight preference for natural reading placements
	}

	dirs := []struct {
		dx, dy float64
		bias   float64
	}{
		{-0.65, 1.0, 0},   // bottom-left (great for top-right login buttons!)
		{0.65, 1.0, 2},    // bottom-right
		{0, 1.0, 4},       // directly below
		{-1.0, 0.25, 6},   // left-slightly-down
		{1.0, 0.25, 6},    // right-slightly-down
		{-0.65, -1.0, 10}, // top-left
		{0.65, -1.0, 10},  // top-right
		{0, -1.0, 12},     // directly above
		{-1.0, -0.35, 14}, // left-up
		{1.0, -0.35, 14},  // right-up
		{-1.0, 0, 8},      // directly left
		{1.0, 0, 8},       // directly right
	}
	gaps := []float64{64, 108, 152}

	var candidates []candidate
	for _, d := range dirs {
		mag := math.Hypot(d.dx, d.dy)
		for gi, g := range gaps {
			candidates = append(candidates, candidate{
				dx:   d.dx / mag,
				dy:   d.dy / mag,
				dist: g,
				bias: d.bias + float64(gi)*8,
			})
		}
	}

	margin := 18.0
	bestScore := math.MaxFloat64
	bestRect := schema.Rect{X: margin, Y: margin, W: lw, H: lh}

	for _, c := range candidates {
		// Position label box center along direction vector beyond target half-extents + label half-extents + gap
		cx := tcx + c.dx*(target.W/2+lw/2+c.dist)
		cy := tcy + c.dy*(target.H/2+lh/2+c.dist)
		rx := cx - lw/2
		ry := cy - lh/2

		// Clamp slightly inside viewport if close, then score
		clampedX := math.Max(margin, math.Min(canvasW-margin-lw, rx))
		clampedY := math.Max(margin, math.Min(canvasH-margin-lh, ry))
		clampShift := math.Hypot(clampedX-rx, clampedY-ry)

		candRect := schema.Rect{X: clampedX, Y: clampedY, W: lw, H: lh}

		score := c.bias + clampShift*0.45

		if hasPref {
			dot := c.dx*prefX + c.dy*prefY
			switch {
			case dot >= 0.85:
				score -= 1400
			case dot >= 0.55:
				score -= 700
			case dot >= 0.2:
				score -= 150
			default:
				score += 1800
			}
		}

		// Huge penalty for overlapping the target itself
		if area := overlapArea(candRect, expandRect(target, 10)); area > 0 {
			score += 50000 + area*10
		}
		// Huge penalty for overlapping previously placed annotations
		for _, ex := range existing {
			if area := overlapArea(candRect, expandRect(ex, 12)); area > 0 {
				score += 20000 + area*5
			}
		}
		// Moderate-to-strong penalty for covering other page elements/text (skip huge blank textarea/containers)
		for _, ob := range obstacles {
			if ob.W > 420 && ob.H > 70 {
				continue
			}
			if overlapArea(ob, target) > 0.7*ob.W*ob.H {
				continue // skip the target element itself
			}
			if area := overlapArea(candRect, ob); area > 0 {
				score += 220 + area*0.65
			}
		}

		// When target lives inside a top navbar (y < 70), strongly prefer dropping the label downward
		// into the open workspace instead of colliding horizontally with sibling navbar pills.
		if !hasPref && target.Y < 70 && candRect.Y < 75 {
			score += 900
		}

		// Slight penalty for overly long or overly tiny arrow distance
		fromPt, toPt := computeAnchorPoints(candRect, target)
		arrowLen := math.Hypot(toPt.X-fromPt.X, toPt.Y-fromPt.Y)
		if arrowLen < 50 {
			score += 4000
		} else if arrowLen > 240 {
			score += (arrowLen - 240) * 1.5
		}

		if score < bestScore {
			bestScore = score
			bestRect = candRect
		}
	}

	fromPt, toPt := computeAnchorPoints(bestRect, target)
	ctrlPt := computeCurveControl(fromPt, toPt, canvasW, canvasH)

	label := schema.LabelSpec{
		Text:     text,
		X:        math.Round(bestRect.X),
		Y:        math.Round(bestRect.Y),
		Width:    math.Round(bestRect.W),
		FontSize: fontSize,
		Style:    "sticky-paper",
		Align:    "center",
	}
	arrow := schema.ArrowSpec{
		Style:   "curved",
		From:    schema.Point{X: math.Round(fromPt.X), Y: math.Round(fromPt.Y)},
		To:      schema.Point{X: math.Round(toPt.X), Y: math.Round(toPt.Y)},
		Control: &schema.Point{X: math.Round(ctrlPt.X), Y: math.Round(ctrlPt.Y)},
		Head:    "sketch-open",
	}
	return label, arrow, bestRect
}

func directionVector(dir string) (float64, float64, bool) {
	switch strings.ToLower(strings.TrimSpace(dir)) {
	case "top", "up", "above", "n":
		return 0, -1, true
	case "bottom", "down", "below", "s":
		return 0, 1, true
	case "left", "w":
		return -1, 0, true
	case "right", "e":
		return 1, 0, true
	case "tl", "top-left", "nw":
		m := math.Hypot(0.65, 1.0)
		return -0.65 / m, -1.0 / m, true
	case "tr", "top-right", "ne":
		m := math.Hypot(0.65, 1.0)
		return 0.65 / m, -1.0 / m, true
	case "bl", "bottom-left", "sw":
		m := math.Hypot(0.65, 1.0)
		return -0.65 / m, 1.0 / m, true
	case "br", "bottom-right", "se":
		m := math.Hypot(0.65, 1.0)
		return 0.65 / m, 1.0 / m, true
	default:
		return 0, 0, false
	}
}

func computeAnchorPoints(labelRect, targetRect schema.Rect) (from, to schema.Point) {
	lcx := labelRect.X + labelRect.W/2
	lcy := labelRect.Y + labelRect.H/2
	tcx := targetRect.X + targetRect.W/2
	tcy := targetRect.Y + targetRect.H/2

	from = rayBoxEdge(lcx, lcy, labelRect.W/2+4, labelRect.H/2+4, tcx-lcx, tcy-lcy)
	to = rayBoxEdge(tcx, tcy, targetRect.W/2+7, targetRect.H/2+7, lcx-tcx, lcy-tcy)
	return from, to
}

func rayBoxEdge(cx, cy, hx, hy, dx, dy float64) schema.Point {
	if math.Abs(dx) < 1e-6 && math.Abs(dy) < 1e-6 {
		return schema.Point{X: cx, Y: cy}
	}
	tx := math.MaxFloat64
	if math.Abs(dx) > 1e-6 {
		tx = hx / math.Abs(dx)
	}
	ty := math.MaxFloat64
	if math.Abs(dy) > 1e-6 {
		ty = hy / math.Abs(dy)
	}
	t := math.Min(tx, ty)
	return schema.Point{X: cx + dx*t, Y: cy + dy*t}
}

func computeCurveControl(from, to schema.Point, canvasW, canvasH float64) schema.Point {
	mx := (from.X + to.X) / 2
	my := (from.Y + to.Y) / 2
	dx := to.X - from.X
	dy := to.Y - from.Y
	dist := math.Hypot(dx, dy)
	if dist < 10 {
		return schema.Point{X: mx, Y: my}
	}
	// Perpendicular vector for a gentle natural hand-drawn arc
	nx := -dy / dist
	ny := dx / dist
	bend := math.Min(42, math.Max(14, dist*0.20))

	c1 := schema.Point{X: mx + nx*bend, Y: my + ny*bend}
	c2 := schema.Point{X: mx - nx*bend, Y: my - ny*bend}

	// Pick the bend direction that stays further inside the canvas center
	d1 := math.Hypot(c1.X-canvasW/2, c1.Y-canvasH/2)
	d2 := math.Hypot(c2.X-canvasW/2, c2.Y-canvasH/2)
	if d1 <= d2 {
		return c1
	}
	return c2
}

func expandRect(r schema.Rect, pad float64) schema.Rect {
	return schema.Rect{X: r.X - pad, Y: r.Y - pad, W: r.W + pad*2, H: r.H + pad*2}
}

func overlapArea(a, b schema.Rect) float64 {
	x1 := math.Max(a.X, b.X)
	y1 := math.Max(a.Y, b.Y)
	x2 := math.Min(a.X+a.W, b.X+b.W)
	y2 := math.Min(a.Y+a.H, b.Y+b.H)
	if x2 <= x1 || y2 <= y1 {
		return 0
	}
	return (x2 - x1) * (y2 - y1)
}

// Helper kept exported for tests and rune metrics.
func RuneCount(s string) int {
	return utf8.RuneCountInString(s)
}

func semanticSynonyms(q string) []string {
	switch strings.ToLower(strings.TrimSpace(q)) {
	case "登录", "登陆", "login", "sign in", "signin":
		return []string{"account", "账号", "账户", "auth", "user", "avatar"}
	case "设置", "settings", "setting":
		return []string{"settings", "偏好", "配置", "config"}
	case "搜索", "search":
		return []string{"search", "cmd", "查找", "命令"}
	default:
		return nil
	}
}
