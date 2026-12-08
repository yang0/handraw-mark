package layout

import (
	"testing"

	"github.com/yang0/handraw-mark/internal/schema"
)

func TestParseMarkSpec(t *testing.T) {
	cases := []struct {
		raw        string
		kind       string
		target     string
		label      string
		preferDir  string
		color      string
		labelStyle string
		highlight  string
		stepNum    int
	}{
		{
			raw:    "登录:点这里登录",
			kind:   "callout",
			target: "登录",
			label:  "点这里登录",
		},
		{
			raw:    "四格治愈漫画：先选模板@bottom @blue @step=1",
			kind:   "callout",
			target: "四格治愈漫画",
			label:  "先选模板",
			preferDir: "bottom",
			color:     "#2563EB",
			stepNum:   1,
		},
		{
			raw:        "box:100,200,300,80:这里填分镜 @top #1D4ED8 @halo @no-box",
			kind:       "callout",
			target:     "box:100,200,300,80",
			label:      "这里填分镜",
			preferDir:  "top",
			color:      "#1D4ED8",
			labelStyle: "halo",
			highlight:  "none",
		},
		{
			raw:       "css:#home-theme-input:输入剧情 @left @pill @ellipse",
			kind:      "callout",
			target:    "css:#home-theme-input",
			label:     "输入剧情",
			preferDir: "left",
			labelStyle: "pill",
			highlight: "ellipse",
		},
		{
			raw:    "redact:css:#btn-economy:blur",
			kind:   "redact",
			target: "css:#btn-economy",
			label:  "blur",
		},
		{
			raw:    "redact:¥0.44",
			kind:   "redact",
			target: "¥0.44",
			label:  "",
		},
		{
			raw:       "badge:四格治愈漫画:2 @tr @green",
			kind:      "badge",
			target:    "四格治愈漫画",
			label:     "2",
			preferDir: "tr",
			color:     "#2F855A",
		},
		{
			raw:    "rect:带入生图工作台 @orange",
			kind:   "rect",
			target: "带入生图工作台",
			color:  "#D97706",
		},
		{
			raw:    "ellipse:文章 @purple",
			kind:   "ellipse",
			target: "文章",
			color:  "#7C3AED",
		},
		{
			raw:    "highlight:四格治愈漫画",
			kind:   "highlight",
			target: "四格治愈漫画",
		},
	}

	for _, tc := range cases {
		got := ParseMarkSpec(tc.raw)
		if got.Kind != tc.kind || got.Target != tc.target || got.Label != tc.label ||
			got.PreferDir != tc.preferDir || got.Color != tc.color ||
			got.LabelStyle != tc.labelStyle || got.Highlight != tc.highlight ||
			got.StepNumber != tc.stepNum {
			t.Errorf("ParseMarkSpec(%q)\n got:  %+v\n want: kind=%q target=%q label=%q dir=%q color=%q style=%q hl=%q step=%d",
				tc.raw, got, tc.kind, tc.target, tc.label, tc.preferDir, tc.color, tc.labelStyle, tc.highlight, tc.stepNum)
		}
	}
}

func TestPlaceCalloutWithPreferDir(t *testing.T) {
	target := schema.Rect{X: 600, Y: 400, W: 140, H: 40}

	lblTop, _, _ := PlaceCalloutWithOptions(1440, 900, target, "上方说明", 24, nil, nil, PlaceOptions{PreferDir: "top"})
	if lblTop.Y >= target.Y {
		t.Fatalf("expected @top label Y (%v) < target.Y (%v)", lblTop.Y, target.Y)
	}

	lblBottom, _, _ := PlaceCalloutWithOptions(1440, 900, target, "下方说明", 24, nil, nil, PlaceOptions{PreferDir: "bottom"})
	if lblBottom.Y <= target.Y+target.H {
		t.Fatalf("expected @bottom label Y (%v) > target bottom (%v)", lblBottom.Y, target.Y+target.H)
	}

	lblLeft, _, _ := PlaceCalloutWithOptions(1440, 900, target, "左侧说明", 24, nil, nil, PlaceOptions{PreferDir: "left"})
	if lblLeft.X >= target.X {
		t.Fatalf("expected @left label X (%v) < target.X (%v)", lblLeft.X, target.X)
	}

	lblRight, _, _ := PlaceCalloutWithOptions(1440, 900, target, "右侧说明", 24, nil, nil, PlaceOptions{PreferDir: "right"})
	if lblRight.X <= target.X+target.W {
		t.Fatalf("expected @right label X (%v) > target right (%v)", lblRight.X, target.X+target.W)
	}
}

func TestApplyMarksAllKindsAndReplace(t *testing.T) {
	em := &schema.ElementMap{
		ViewportW: 1440,
		ViewportH: 900,
		DPR:       2,
		Elements: []schema.ElementInfo{
			{ID: "btn-economy", Tag: "button", Text: "¥0.44 · 111 积分", Selector: "#btn-economy", Clickable: true, Rect: schema.Rect{X: 1200, Y: 12, W: 160, H: 28}},
			{ID: "btn-comic", Tag: "button", Text: "四格治愈漫画", Selector: "#btn-comic", Clickable: true, Rect: schema.Rect{X: 615, Y: 274, W: 122, H: 31}},
			{ID: "btn-go", Tag: "button", Text: "带入生图工作台", Selector: "#btn-go", Clickable: true, Rect: schema.Rect{X: 1243, Y: 220, W: 145, H: 34}},
		},
	}

	doc := &schema.Document{
		Version: schema.CurrentVersion,
		Canvas:  schema.CanvasSpec{Width: 1440, Height: 900, DevicePixelRatio: 2, Frame: "paper"},
		Theme:   schema.DefaultTheme("balsamiq-warm"),
	}

	matched, unmatched := ApplyMarks(doc, em, []string{
		"redact:css:#btn-economy:blur",
		"四格治愈漫画:点选漫画模板 @bottom @blue @step=1",
		"badge:带入生图工作台",
		"rect:box:100,100,200,60 @green",
		"不存在的按钮:不会匹配",
	}, true)

	if len(matched) != 4 {
		t.Fatalf("expected 4 matched marks, got %d (%+v)", len(matched), matched)
	}
	if len(unmatched) != 1 || unmatched[0] != "不存在的按钮" {
		t.Fatalf("unexpected unmatched: %+v", unmatched)
	}
	if len(doc.Annotations) != 4 {
		t.Fatalf("expected 4 annotations, got %d", len(doc.Annotations))
	}
	if doc.Annotations[0].Type != "redact" || doc.Annotations[0].RedactStyle != "blur" {
		t.Fatalf("unexpected redact annotation: %+v", doc.Annotations[0])
	}
	if doc.Annotations[1].Type != "callout" || doc.Annotations[1].Color != "#2563EB" || doc.Annotations[1].Number != 1 {
		t.Fatalf("unexpected callout annotation: %+v", doc.Annotations[1])
	}
	if doc.Annotations[2].Type != "badge" || doc.Annotations[2].Number != 1 {
		t.Fatalf("unexpected badge annotation: %+v", doc.Annotations[2])
	}
	if doc.Annotations[3].Type != "rect" || doc.Annotations[3].Color != "#2F855A" {
		t.Fatalf("unexpected rect annotation: %+v", doc.Annotations[3])
	}

	// Verify replaceExisting=true replaces instead of stacking
	ApplyMarks(doc, em, []string{"highlight:四格治愈漫画"}, true)
	if len(doc.Annotations) != 1 || doc.Annotations[0].Type != "highlight" {
		t.Fatalf("expected replaceExisting=true to leave 1 highlight annotation, got %+v", doc.Annotations)
	}

	// Verify replaceExisting=false appends
	ApplyMarks(doc, em, []string{"ellipse:带入生图工作台"}, false)
	if len(doc.Annotations) != 2 || doc.Annotations[1].Type != "ellipse" {
		t.Fatalf("expected append to result in 2 annotations, got %+v", doc.Annotations)
	}
}
