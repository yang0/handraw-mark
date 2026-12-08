package layout

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/yang0/handraw-mark/internal/schema"
)

// ParsedMark is the structured result of parsing a CLI/MCP mark instruction.
//
// Supported syntax examples:
//
//	"登录:点这里登录"                                  // callout (default)
//	"四格治愈漫画:① 先选模板 @bottom @blue @step=1"     // callout with direction, color, step badge
//	"box:100,200,240,60:这里输入剧情 @top #2563EB"       // explicit box target + hex color
//	"css:#home-theme-input:写一句话分镜 @bottom @halo"  // CSS selector + halo label style
//	"badge:四格治愈漫画:1"                              // standalone numbered circle badge
//	"rect:四格治愈漫画 @green"                          // hand-drawn rounded rect highlight
//	"ellipse:带入生图工作台 @red"                      // hand-drawn circle/oval highlight
//	"highlight:四格治愈漫画"                            // translucent yellow highlighter
//	"redact:css:#btn-economy"                          // mosaic privacy redaction
//	"redact:css:#btn-economy:blur"                     // blur or ink-bar redaction
type ParsedMark struct {
	Kind       string // callout | badge | rect | ellipse | highlight | redact
	Target     string // query, "box:x,y,w,h", or "css:#sel"
	Label      string // display label (or badge number, or redact style)
	PreferDir  string // top | bottom | left | right | tl | tr | bl | br
	Color      string // optional hex color override
	LabelStyle string // sticky-paper | halo | pill | plain
	Highlight  string // round-rect | rect | ellipse | underline | none
	StepNumber int    // optional corner badge number for callouts (@step=N)
}

var namedColors = map[string]string{
	"red":    "#C93B2B",
	"blue":   "#2563EB",
	"green":  "#2F855A",
	"orange": "#D97706",
	"amber":  "#D97706",
	"purple": "#7C3AED",
	"pink":   "#DB2777",
	"ink":    "#1E1B18",
	"black":  "#1E1B18",
	"yellow": "#F5C431",
}

// ParseMarkSpec parses a single mark string used by both CLI and MCP.
func ParseMarkSpec(raw string) ParsedMark {
	s := strings.TrimSpace(raw)
	pm := ParsedMark{Kind: "callout"}
	if s == "" {
		return pm
	}

	// 1. Optional leading annotation kind prefix (callout:, badge:, rect:, ellipse:, highlight:, redact:)
	lower := strings.ToLower(s)
	for _, kind := range []string{"callout", "badge", "rect", "ellipse", "highlight", "redact"} {
		if strings.HasPrefix(lower, kind+":") {
			pm.Kind = kind
			s = strings.TrimSpace(s[len(kind)+1:])
			break
		}
		if strings.HasPrefix(lower, kind+"：") {
			pm.Kind = kind
			s = strings.TrimSpace(s[len(kind)+len("："):])
			break
		}
	}

	// 2. Extract trailing/inline modifier tokens (@dir, @color, @style, @step=N, #RRGGBB)
	// Do this carefully so CSS selectors like "css:#btn-id" are never mistaken for hex colors!
	target, label := splitTargetAndLabel(s)
	if label != "" {
		label = extractModifiers(label, &pm)
	} else {
		// For label-less kinds like "rect:四格治愈漫画 @green" or "redact:积分 @blur"
		target = extractModifiers(target, &pm)
	}
	pm.Target = strings.TrimSpace(target)
	pm.Label = strings.TrimSpace(label)
	return pm
}

func splitTargetAndLabel(s string) (target, label string) {
	s = strings.TrimSpace(s)
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "box:") || strings.HasPrefix(lower, "css:") {
		first := strings.IndexByte(s, ':')
		rest := s[first+1:]
		if idx, sepLen := findFirstColon(rest); idx >= 0 {
			return strings.TrimSpace(s[:first+1+idx]), strings.TrimSpace(rest[idx+sepLen:])
		}
		return s, ""
	}
	if idx, sepLen := findFirstColon(s); idx >= 0 {
		return strings.TrimSpace(s[:idx]), strings.TrimSpace(s[idx+sepLen:])
	}
	return s, ""
}

func findFirstColon(s string) (idx int, sepLen int) {
	idx = strings.IndexAny(s, ":：")
	if idx < 0 {
		return -1, 0
	}
	if strings.HasPrefix(s[idx:], "：") {
		return idx, len("：")
	}
	return idx, 1
}

// extractModifiers peels off @modifier and hex-color tokens from s while keeping normal text intact.
func extractModifiers(s string, pm *ParsedMark) string {
	// Support both space-separated ("文字 @bottom @blue") and directly attached trailing "@bottom"
	tokens := strings.Fields(s)
	var kept []string

	for _, tok := range tokens {
		// Handle suffix attached directly to text without space, e.g. "先选模板@bottom"
		if !strings.HasPrefix(tok, "@") && strings.Contains(tok, "@") {
			at := strings.LastIndexByte(tok, '@')
			prefix := tok[:at]
			mod := tok[at:]
			if applyModifierToken(mod, pm) {
				if prefix != "" {
					kept = append(kept, prefix)
				}
				continue
			}
		}
		if applyModifierToken(tok, pm) {
			continue
		}
		kept = append(kept, tok)
	}
	return strings.Join(kept, " ")
}

func applyModifierToken(tok string, pm *ParsedMark) bool {
	t := strings.TrimSpace(tok)
	if t == "" {
		return false
	}
	if strings.HasPrefix(t, "#") && isHexColor(t) {
		pm.Color = strings.ToUpper(t)
		return true
	}
	if !strings.HasPrefix(t, "@") {
		return false
	}
	body := strings.ToLower(strings.TrimPrefix(t, "@"))
	if body == "" {
		return false
	}

	// Direction hints
	switch body {
	case "top", "up", "above", "n":
		pm.PreferDir = "top"
		return true
	case "bottom", "down", "below", "s":
		pm.PreferDir = "bottom"
		return true
	case "left", "w":
		pm.PreferDir = "left"
		return true
	case "right", "e":
		pm.PreferDir = "right"
		return true
	case "tl", "top-left", "nw":
		pm.PreferDir = "tl"
		return true
	case "tr", "top-right", "ne":
		pm.PreferDir = "tr"
		return true
	case "bl", "bottom-left", "sw":
		pm.PreferDir = "bl"
		return true
	case "br", "bottom-right", "se":
		pm.PreferDir = "br"
		return true
	}

	// Label styles
	switch body {
	case "sticky", "sticky-paper":
		pm.LabelStyle = "sticky-paper"
		return true
	case "halo":
		pm.LabelStyle = "halo"
		return true
	case "pill":
		pm.LabelStyle = "pill"
		return true
	case "plain":
		pm.LabelStyle = "plain"
		return true
	}

	// Target highlight styles
	switch body {
	case "round-rect":
		pm.Highlight = "round-rect"
		return true
	case "rect-box":
		pm.Highlight = "rect"
		return true
	case "ellipse", "circle":
		pm.Highlight = "ellipse"
		return true
	case "underline":
		pm.Highlight = "underline"
		return true
	case "no-box", "nobox":
		pm.Highlight = "none"
		return true
	}

	// Step badge number (@step=1 or @1..@99)
	if strings.HasPrefix(body, "step=") {
		if n, err := strconv.Atoi(strings.TrimPrefix(body, "step=")); err == nil && n > 0 {
			pm.StepNumber = n
			return true
		}
	}
	if n, err := strconv.Atoi(body); err == nil && n > 0 && n <= 99 {
		pm.StepNumber = n
		return true
	}

	// Named colors (@blue, @red, ...)
	if hex, ok := namedColors[body]; ok {
		pm.Color = hex
		return true
	}
	if strings.HasPrefix(body, "#") && isHexColor(body) {
		pm.Color = strings.ToUpper(body)
		return true
	}
	return false
}

func isHexColor(s string) bool {
	if !strings.HasPrefix(s, "#") {
		return false
	}
	hex := s[1:]
	if len(hex) != 3 && len(hex) != 6 {
		return false
	}
	for i := 0; i < len(hex); i++ {
		c := hex[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// ApplyMarks resolves all mark strings against em (or explicit box: coordinates) and appends
// hand-drawn annotations to doc. If replaceExisting is true, existing annotations are cleared first.
func ApplyMarks(
	doc *schema.Document,
	em *schema.ElementMap,
	marks []string,
	replaceExisting bool,
) (matched []map[string]any, unmatched []string) {
	if doc == nil {
		return nil, nil
	}
	doc.Normalize()
	if replaceExisting {
		doc.Annotations = nil
	}

	var obstacles []schema.Rect
	var elements []schema.ElementInfo
	if em != nil {
		elements = em.Elements
		for _, el := range em.Elements {
			obstacles = append(obstacles, el.Rect)
		}
	}

	var placedBoxes []schema.Rect
	nextBadgeNum := 1
	for _, existing := range doc.Annotations {
		if existing.Label != nil && existing.Label.Text != "" {
			w, h := EstimateLabelSize(existing.Label.Text, existing.Label.FontSize)
			placedBoxes = append(placedBoxes, schema.Rect{X: existing.Label.X, Y: existing.Label.Y, W: w, H: h})
		}
		if existing.Type == "badge" && existing.Number >= nextBadgeNum {
			nextBadgeNum = existing.Number + 1
		}
	}

	for idx, rawMark := range marks {
		pm := ParseMarkSpec(rawMark)
		if pm.Target == "" {
			continue
		}

		elem, ok := MatchElement(elements, pm.Target)
		if !ok || elem == nil {
			unmatched = append(unmatched, pm.Target)
			continue
		}

		color := doc.Theme.DefaultColor
		if pm.Color != "" {
			color = pm.Color
		}
		seed := 3000 + (len(doc.Annotations)+idx)*137
		annID := fmt.Sprintf("mark-%d", len(doc.Annotations)+1)

		switch pm.Kind {
		case "redact":
			style := strings.ToLower(strings.TrimSpace(pm.Label))
			if style != "blur" && style != "ink-bar" && style != "mosaic" {
				style = "mosaic"
			}
			r := expandRect(elem.Rect, 4)
			doc.Annotations = append(doc.Annotations, schema.Annotation{
				ID:          annID,
				Type:        "redact",
				Rect:        &r,
				RedactStyle: style,
				Color:       color,
				StrokeWidth: doc.Theme.StrokeWidth,
				Roughness:   doc.Theme.Roughness,
				Seed:        seed,
				Opacity:     1,
			})

		case "rect":
			r := expandRect(elem.Rect, 5)
			doc.Annotations = append(doc.Annotations, schema.Annotation{
				ID:          annID,
				Type:        "rect",
				Rect:        &r,
				Color:       color,
				StrokeWidth: doc.Theme.StrokeWidth,
				Roughness:   doc.Theme.Roughness,
				Seed:        seed,
				Opacity:     1,
			})

		case "ellipse":
			r := expandRect(elem.Rect, 8)
			doc.Annotations = append(doc.Annotations, schema.Annotation{
				ID:          annID,
				Type:        "ellipse",
				Rect:        &r,
				Color:       color,
				StrokeWidth: doc.Theme.StrokeWidth,
				Roughness:   doc.Theme.Roughness,
				Seed:        seed,
				Opacity:     1,
			})

		case "highlight":
			hlColor := "#F5C431"
			if pm.Color != "" {
				hlColor = pm.Color
			}
			r := expandRect(elem.Rect, 3)
			doc.Annotations = append(doc.Annotations, schema.Annotation{
				ID:          annID,
				Type:        "highlight",
				Rect:        &r,
				Color:       hlColor,
				StrokeWidth: doc.Theme.StrokeWidth,
				Roughness:   doc.Theme.Roughness,
				Seed:        seed,
				Opacity:     1,
			})

		case "badge":
			num := pm.StepNumber
			if num <= 0 && pm.Label != "" {
				if parsedNum, err := strconv.Atoi(strings.TrimSpace(pm.Label)); err == nil && parsedNum > 0 {
					num = parsedNum
				}
			}
			if num <= 0 {
				num = nextBadgeNum
			}
			if num >= nextBadgeNum {
				nextBadgeNum = num + 1
			}
			cx, cy := badgeCenterForRect(elem.Rect, pm.PreferDir, float64(doc.Canvas.Width), float64(doc.Canvas.Height))
			doc.Annotations = append(doc.Annotations, schema.Annotation{
				ID:          annID,
				Type:        "badge",
				Center:      &schema.Point{X: math.Round(cx), Y: math.Round(cy)},
				Radius:      18,
				Number:      num,
				Color:       color,
				StrokeWidth: doc.Theme.StrokeWidth,
				Roughness:   doc.Theme.Roughness,
				Seed:        seed,
				Opacity:     1,
			})

		default: // "callout"
			labelText := pm.Label
			if labelText == "" {
				labelText = pm.Target
			}
			fontSize := 24.0
			if doc.Canvas.Width >= 1400 {
				fontSize = 25.0
			}
			lbl, arr, lblRect := PlaceCalloutWithOptions(
				float64(doc.Canvas.Width),
				float64(doc.Canvas.Height),
				elem.Rect,
				labelText,
				fontSize,
				obstacles,
				placedBoxes,
				PlaceOptions{PreferDir: pm.PreferDir},
			)
			lbl.FontFamily = doc.Theme.FontFamily
			if pm.LabelStyle != "" {
				lbl.Style = pm.LabelStyle
			}
			placedBoxes = append(placedBoxes, lblRect)

			hl := "round-rect"
			if pm.Highlight != "" {
				hl = pm.Highlight
			}
			tBox := elem.Rect
			doc.Annotations = append(doc.Annotations, schema.Annotation{
				ID:          annID,
				Type:        "callout",
				TargetBox:   &tBox,
				Highlight:   hl,
				Arrow:       &arr,
				Label:       &lbl,
				Number:      pm.StepNumber,
				Color:       color,
				StrokeWidth: doc.Theme.StrokeWidth,
				Roughness:   doc.Theme.Roughness,
				Seed:        seed,
				Opacity:     1,
			})
		}

		matched = append(matched, map[string]any{
			"kind":     pm.Kind,
			"query":    pm.Target,
			"matched":  elem.Text,
			"selector": elem.Selector,
			"rect":     elem.Rect,
			"label":    pm.Label,
			"dir":      pm.PreferDir,
			"color":    color,
		})
	}

	doc.Normalize()
	return matched, unmatched
}

func badgeCenterForRect(r schema.Rect, preferDir string, canvasW, canvasH float64) (float64, float64) {
	var cx, cy float64
	switch strings.ToLower(strings.TrimSpace(preferDir)) {
	case "tr", "right":
		cx, cy = r.X+r.W+2, r.Y-2
	case "br", "bottom":
		cx, cy = r.X+r.W+2, r.Y+r.H+2
	case "bl":
		cx, cy = r.X-2, r.Y+r.H+2
	case "top":
		cx, cy = r.X+r.W/2, r.Y-18
	default: // tl / left / default
		cx, cy = r.X-2, r.Y-2
	}
	if canvasW > 40 {
		cx = math.Max(22, math.Min(canvasW-22, cx))
	}
	if canvasH > 40 {
		cy = math.Max(22, math.Min(canvasH-22, cy))
	}
	return cx, cy
}
