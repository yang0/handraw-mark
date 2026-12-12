package schema

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strings"
)

const CurrentVersion = 1

type GIFEditSpec struct {
	TrimStart int     `json:"trimStart,omitempty"`
	TrimEnd   int     `json:"trimEnd,omitempty"` // inclusive; <=0 means last frame
	Speed     float64 `json:"speed,omitempty"`   // default 1.0 (0.5 | 1 | 1.5 | 2)
}

// Document is the editable vector annotation scene stored in .hmark.json
// and embedded losslessly inside exported PNG files (hmMk chunk).
type Document struct {
	Version     int          `json:"version"`
	Canvas      CanvasSpec   `json:"canvas"`
	Source      SourceMeta   `json:"source,omitempty"`
	Theme       ThemeSpec    `json:"theme"`
	GIFEdit     *GIFEditSpec `json:"gifEdit,omitempty"`
	Annotations []Annotation `json:"annotations"`
}

type CanvasSpec struct {
	Width            int     `json:"width"`
	Height           int     `json:"height"`
	DevicePixelRatio float64 `json:"devicePixelRatio,omitempty"`
	Frame            string  `json:"frame,omitempty"`   // none | paper | browser
	Padding          int     `json:"padding,omitempty"` // extra margin around screenshot when framed
	Title            string  `json:"title,omitempty"`   // optional window title for browser frame
}

type SourceMeta struct {
	Kind        string `json:"kind,omitempty"` // web | window | image | blank
	TargetID    string `json:"targetId,omitempty"`
	URL         string `json:"url,omitempty"`
	WindowTitle string `json:"windowTitle,omitempty"`
	ImagePath   string `json:"imagePath,omitempty"`
	CapturedAt  string `json:"capturedAt,omitempty"`
}

type ThemeSpec struct {
	Preset       string  `json:"preset,omitempty"`       // balsamiq-warm | marker-red | ink-sketch | clean-doc
	FontFamily   string  `json:"fontFamily,omitempty"`   // hand | yozai | marker | kai | system
	DefaultColor string  `json:"defaultColor,omitempty"` // e.g. #C93B2B
	Roughness    float64 `json:"roughness,omitempty"`    // Rough.js roughness (default 1.5)
	StrokeWidth  float64 `json:"strokeWidth,omitempty"`  // default 3
}

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Rect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type ArrowSpec struct {
	Style   string `json:"style,omitempty"` // curved | straight | elbow
	From    Point  `json:"from"`
	To      Point  `json:"to"`
	Control *Point `json:"control,omitempty"`
	Head    string `json:"head,omitempty"` // sketch-open | sketch-filled | none
}

type LabelSpec struct {
	Text       string  `json:"text"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Width      float64 `json:"width,omitempty"`
	FontSize   float64 `json:"fontSize,omitempty"`
	FontFamily string  `json:"fontFamily,omitempty"` // hand | yozai | marker | kai | system
	Style      string  `json:"style,omitempty"`      // sticky-paper | halo | pill | plain
	Align      string  `json:"align,omitempty"`      // left | center | right
}

type Annotation struct {
	ID          string     `json:"id"`
	Type        string     `json:"type"` // callout | arrow | pen | text | note | rect | ellipse | badge | highlight | redact
	TargetBox   *Rect      `json:"targetBox,omitempty"`
	Rect        *Rect      `json:"rect,omitempty"`
	Highlight   string     `json:"highlight,omitempty"` // none | round-rect | rect | ellipse | underline
	Arrow       *ArrowSpec `json:"arrow,omitempty"`
	Points      []Point    `json:"points,omitempty"` // freehand brush/pen stroke points
	Label       *LabelSpec `json:"label,omitempty"`
	Number      int        `json:"number,omitempty"`
	Center      *Point     `json:"center,omitempty"`
	Radius      float64    `json:"radius,omitempty"`
	RedactStyle string     `json:"redactStyle,omitempty"` // mosaic | blur | ink-bar
	Color       string     `json:"color,omitempty"`
	Fill        string     `json:"fill,omitempty"`
	StrokeWidth float64    `json:"strokeWidth,omitempty"`
	Roughness   float64    `json:"roughness,omitempty"`
	Seed        int        `json:"seed,omitempty"`
	Opacity     float64    `json:"opacity,omitempty"`
	GroupID     string     `json:"groupId,omitempty"`
	ImageData   string     `json:"imageData,omitempty"` // data URL or sticker asset path for type="sticker"
	StartFrame  *int       `json:"startFrame,omitempty"` // optional inclusive start frame for animated GIFs
	EndFrame    *int       `json:"endFrame,omitempty"`   // optional inclusive end frame for animated GIFs
}

// ElementInfo describes a captured UI element (from DOM or OS UI Automation)
// used for automated targeting and collision-avoiding annotation layout.
type ElementInfo struct {
	ID        string `json:"id,omitempty"`
	Tag       string `json:"tag,omitempty"`
	Role      string `json:"role,omitempty"`
	Text      string `json:"text,omitempty"`
	AriaLabel string `json:"ariaLabel,omitempty"`
	Title     string `json:"title,omitempty"`
	Selector  string `json:"selector,omitempty"`
	Clickable bool   `json:"clickable,omitempty"`
	Rect      Rect   `json:"rect"`
}

type ElementMap struct {
	URL        string        `json:"url,omitempty"`
	Title      string        `json:"title,omitempty"`
	ViewportW  int           `json:"viewportW"`
	ViewportH  int           `json:"viewportH"`
	DPR        float64       `json:"dpr"`
	Elements   []ElementInfo `json:"elements"`
}

// DefaultTheme returns the default Balsamiq-warm hand-drawn theme.
func DefaultTheme(preset string) ThemeSpec {
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case "marker-red":
		return ThemeSpec{
			Preset:       "marker-red",
			FontFamily:   "marker",
			DefaultColor: "#D93829",
			Roughness:    1.8,
			StrokeWidth:  5.0,
		}
	case "ink-sketch":
		return ThemeSpec{
			Preset:       "ink-sketch",
			FontFamily:   "marker",
			DefaultColor: "#1E1B18",
			Roughness:    1.6,
			StrokeWidth:  4.2,
		}
	case "clean-doc":
		return ThemeSpec{
			Preset:       "clean-doc",
			FontFamily:   "marker",
			DefaultColor: "#B74227",
			Roughness:    1.1,
			StrokeWidth:  4.2,
		}
	default:
		return ThemeSpec{
			Preset:       "balsamiq-warm",
			FontFamily:   "marker",
			DefaultColor: "#C93B2B",
			Roughness:    1.5,
			StrokeWidth:  4.8,
		}
	}
}

// Normalize fills default fields and deterministic seeds on a Document.
func (d *Document) Normalize() {
	if d.Version == 0 {
		d.Version = CurrentVersion
	}
	if d.Canvas.DevicePixelRatio <= 0 {
		d.Canvas.DevicePixelRatio = 2
	}
	if d.Canvas.Frame == "" {
		d.Canvas.Frame = "none"
	}
	def := DefaultTheme(d.Theme.Preset)
	if d.Theme.Preset == "" {
		d.Theme.Preset = def.Preset
	}
	if d.Theme.FontFamily == "" {
		d.Theme.FontFamily = def.FontFamily
	}
	if d.Theme.DefaultColor == "" {
		d.Theme.DefaultColor = def.DefaultColor
	}
	if d.Theme.Roughness <= 0 {
		d.Theme.Roughness = def.Roughness
	}
	if d.Theme.StrokeWidth <= 0 {
		d.Theme.StrokeWidth = def.StrokeWidth
	}
	if d.Annotations == nil {
		d.Annotations = []Annotation{}
	}
	for i := range d.Annotations {
		a := &d.Annotations[i]
		if a.ID == "" {
			a.ID = fmt.Sprintf("ann-%d", i+1)
		}
		if a.Color == "" {
			a.Color = d.Theme.DefaultColor
		}
		if a.StrokeWidth <= 0 {
			a.StrokeWidth = d.Theme.StrokeWidth
		}
		if a.Roughness <= 0 {
			a.Roughness = d.Theme.Roughness
		}
		if a.Seed == 0 {
			a.Seed = 1000 + rand.Intn(89999)
		}
		if a.Opacity <= 0 {
			a.Opacity = 1
		}
		if a.Arrow != nil {
			if a.Arrow.Style == "" {
				a.Arrow.Style = "curved"
			}
			if a.Arrow.Head == "" {
				a.Arrow.Head = "sketch-filled"
			}
		}
		if a.Label != nil {
			if a.Label.FontSize <= 0 {
				a.Label.FontSize = 24
			}
			if a.Label.FontFamily == "" {
				a.Label.FontFamily = d.Theme.FontFamily
			}
			if a.Label.Style == "" {
				a.Label.Style = "sticky-paper"
			}
		}
	}
}

func LoadDocumentFile(path string) (*Document, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc Document
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("parse hmark document %s: %w", path, err)
	}
	doc.Normalize()
	return &doc, nil
}

func SaveDocumentFile(path string, doc *Document) error {
	doc.Normalize()
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
