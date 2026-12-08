package layout

import (
	"testing"

	"github.com/yang0/handraw-mark/internal/schema"
)

func TestMatchElementPrefersClickableButton(t *testing.T) {
	elems := []schema.ElementInfo{
		{Tag: "p", Text: "请点击右上角登录以同步作品", Clickable: false, Rect: schema.Rect{X: 200, Y: 400, W: 300, H: 24}},
		{ID: "btn-login", Tag: "button", Text: "登录", Clickable: true, Rect: schema.Rect{X: 1320, Y: 14, W: 84, H: 34}},
	}
	hit, ok := MatchElement(elems, "登录按钮")
	if !ok {
		t.Fatalf("expected match for 登录按钮")
	}
	if hit.ID != "btn-login" {
		t.Fatalf("expected btn-login, got %+v", hit)
	}
}

func TestPlaceCalloutTopRightLoginButton(t *testing.T) {
	target := schema.Rect{X: 1320, Y: 14, W: 84, H: 34}
	obstacles := []schema.Rect{
		{X: 20, Y: 12, W: 160, H: 36},
		{X: 1180, Y: 14, W: 120, H: 34},
	}
	label, arrow, labelBox := PlaceCallout(1440, 900, target, "点这里登录", 24, obstacles, nil)

	if labelBox.X < 0 || labelBox.Y < 0 || labelBox.X+labelBox.W > 1440 || labelBox.Y+labelBox.H > 900 {
		t.Fatalf("label placed out of bounds: %+v", labelBox)
	}
	if overlapArea(labelBox, target) > 0 {
		t.Fatalf("label overlaps target: label=%+v target=%+v", labelBox, target)
	}
	if label.Text != "点这里登录" {
		t.Fatalf("unexpected label text: %q", label.Text)
	}
	if arrow.Control == nil {
		t.Fatalf("expected curved arrow control point")
	}
}
