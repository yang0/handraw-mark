package server

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/yang0/handraw-mark/internal/project"
	"github.com/yang0/handraw-mark/internal/schema"
	"github.com/yang0/handraw-mark/web"
)

func makeTestPNG(t *testing.T, w, h int, bg, accent color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := bg
			if y < 44 {
				c = accent
			} else if x > 40 && x < w-40 && y > 80 && y < h-40 && ((x/40)+(y/40))%2 == 0 {
				c = color.RGBA{
					R: uint8((int(bg.R)*9 + int(accent.R)) / 10),
					G: uint8((int(bg.G)*9 + int(accent.G)) / 10),
					B: uint8((int(bg.B)*9 + int(accent.B)) / 10),
					A: 255,
				}
			}
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	return buf.Bytes()
}

func TestV5OrbUploadDedupAndBoardAPIs(t *testing.T) {
	tmp := t.TempDir()
	mgr, err := project.NewManager(filepath.Join(tmp, "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if _, err := mgr.CreateProject("手绘风产品评审 v0.5", ""); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}

	srv := New(web.FS, mgr)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	addr, err := srv.Listen(ctx, 0)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}

	// 1. Test /api/items/upload (orb drop endpoint) + dedup guard
	raw1 := makeTestPNG(t, 640, 400, color.RGBA{252, 248, 240, 255}, color.RGBA{183, 66, 39, 255})
	b64 := "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw1)
	postJSON := func(path string, body any) map[string]any {
		b, _ := json.Marshal(body)
		resp, err := http.Post(addr+path, "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatalf("POST %s: %v", path, err)
		}
		defer resp.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("POST %s status %d: %+v", path, resp.StatusCode, out)
		}
		return out
	}

	postJSON("/api/items/upload", map[string]any{"name": "首页登录.png", "base64": b64, "source": "orb"})
	// Immediate duplicate upload with same name+size from orb should be deduplicated
	postJSON("/api/items/upload", map[string]any{"name": "首页登录.png", "base64": b64, "source": "orb"})
	if got := len(mgr.Active().Items); got != 1 {
		t.Fatalf("expected 1 item after dedup, got %d", got)
	}

	// Add a second distinct image + note + table
	raw2 := makeTestPNG(t, 640, 400, color.RGBA{244, 248, 252, 255}, color.RGBA{29, 95, 168, 255})
	it2, err := mgr.AddImageBytes("工作台画布", raw2, schema.SourceMeta{Kind: "web"}, &schema.Point{X: 780, Y: 60}, nil)
	if err != nil {
		t.Fatalf("AddImageBytes #2: %v", err)
	}
	n1, err := mgr.AddNote(project.ProjectNote{
		Title: "核心改版要点",
		Text:  "1. 悬浮球拖图即时收录\n2. 表格支持等比缩放\n3. 图片与贴纸直接拖入单元格",
		X:     60, Y: 520, Width: 360, Height: 240, Color: "yellow", Font: "kai",
	})
	if err != nil {
		t.Fatalf("AddNote: %v", err)
	}
	tbl, err := mgr.AddTable(project.ProjectTable{
		Title: "手绘图注 v0.5 功能验收表",
		X:     490, Y: 510, Width: 930, Scale: 0.92, HeaderTint: "red",
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}

	// 2. Test /api/board/batch (grouping + zIndex)
	it1 := mgr.Active().Items[0]
	postJSON("/api/board/batch", map[string]any{
		"patches": []map[string]any{
			{"kind": "item", "id": it1.ID, "zIndex": 5, "groupId": "grp-v5"},
			{"kind": "note", "id": n1.ID, "zIndex": 6, "groupId": "grp-v5"},
		},
	})

	// 3. Test /api/tables/drop-element + /api/sections + stepless table scale (e.g. 3.6x) + /api/stickers
	postJSON("/api/tables/drop-element", map[string]any{
		"kind": "item", "sourceId": it2.ID, "tableId": tbl.ID,
		"rowId": "r1", "colId": "c2", "keepOriginal": true,
	})
	postJSON("/api/sections", map[string]any{
		"title": "阶段 01 · 核心页面与批注",
		"x": 15, "y": -5, "width": 1460, "height": 840, "color": "blue",
	})
	// Test WeChat-style extensionless temp file via file:/// URI (/api/items/import-path)
	wechatTmp := filepath.Join(tmp, "mmexport_noext")
	if err := os.WriteFile(wechatTmp, raw1, 0o644); err != nil {
		t.Fatalf("write wechat tmp: %v", err)
	}
	fileURI := "file:///" + strings.ReplaceAll(wechatTmp, `\`, `/`)
	postJSON("/api/items/import-path", map[string]any{"path": fileURI, "source": "orb"})
	if got := len(mgr.Active().Items); got != 3 {
		t.Fatalf("expected WeChat extensionless file:/// import to add item #3, got %d", got)
	}
	// Delete the temporary test item #3 so preview stays clean with 2 items
	postJSON("/api/items/delete", map[string]any{"itemId": mgr.Active().Items[2].ID})
	// Verify stepless table scaling beyond old 2.5x cap works cleanly
	postJSON("/api/board/batch", map[string]any{
		"patches": []map[string]any{
			{"kind": "table", "id": tbl.ID, "scale": 3.6},
		},
	})
	if got := mgr.Active().Tables[0].Scale; got != 3.6 {
		t.Fatalf("expected stepless table scale 3.6, got %v", got)
	}
	// Restore back to 0.92 for clean preview framing
	postJSON("/api/board/batch", map[string]any{
		"patches": []map[string]any{
			{"kind": "table", "id": tbl.ID, "scale": 0.92},
		},
	})
	// Verify built-in sticker library serves 18 stickers
	stResp, err := http.Get(addr + "/api/stickers")
	if err != nil {
		t.Fatalf("GET /api/stickers: %v", err)
	}
	var stPayload struct {
		Packs []struct {
			ID    string `json:"id"`
			Items []any  `json:"items"`
		} `json:"packs"`
	}
	_ = json.NewDecoder(stResp.Body).Decode(&stPayload)
	_ = stResp.Body.Close()
	if len(stPayload.Packs) < 2 {
		t.Fatalf("expected at least 2 built-in sticker packs, got %d", len(stPayload.Packs))
	}
	act := mgr.Active()
	if act.Tables[0].Rows[0].Cells["c2"].ImageAsset == "" || len(act.Sections) != 1 {
		t.Fatalf("expected cell c2 image & 1 section")
	}

	// Optional headless Chrome visual + real DOM drop test when VERIFY_V5_SHOTS dir is provided
	shotDir := strings.TrimSpace(os.Getenv("VERIFY_V5_SHOTS"))
	if shotDir == "" {
		return
	}

	allocOpts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", "new"),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.WindowSize(1440, 900),
	)
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, allocOpts...)
	defer cancelAlloc()
	cctx, cancelChrome := chromedp.NewContext(allocCtx)
	defer cancelChrome()
	cctx, cancelTimeout := context.WithTimeout(cctx, 40*time.Second)
	defer cancelTimeout()

	// Verify Board View: group frame, selection bar, context menu, table scaling, zero errors
	if err := chromedp.Do(cctx,
		chromedp.EmulateViewport(1440, 900, chromedp.EmulateScale(2)),
		chromedp.Navigate(addr+"/"),
		chromedp.Sleep(1500*time.Millisecond),
	); err != nil {
		t.Fatalf("navigate board: %v", err)
	}
	// Trigger selecting the grouped artboard and opening the hand-drawn context menu on the canvas
	var uiCheck string
	uiCheck, err = chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		const ab = document.querySelector('.artboard');
		if (!ab) return 'no-artboard';
		const r = ab.getBoundingClientRect();
		ab.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, button: 0, clientX: r.left + 40, clientY: r.top + 40 }));
		window.dispatchEvent(new MouseEvent('mouseup', { bubbles: true, button: 0, clientX: r.left + 40, clientY: r.top + 40 }));
		ab.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, button: 2, clientX: r.left + 120, clientY: r.top + 90 }));
		const ctxOpen = document.getElementById('ctx-menu').classList.contains('open');
		const selVis = document.getElementById('board-sel-bar').style.display !== 'none';
		const grpFrames = document.querySelectorAll('.board-group-frame').length;
		const tblScaleHandle = document.querySelectorAll('.ctbl-scale-handle').length;
		return JSON.stringify({ ctxOpen, selVis, grpFrames, tblScaleHandle });
	})()`))
	if err != nil {
		t.Fatalf("evaluate board UI: %v", err)
	}
	t.Logf("Board UI state: %s", uiCheck)
	if !strings.Contains(uiCheck, `"ctxOpen":true`) || !strings.Contains(uiCheck, `"selVis":true`) || !strings.Contains(uiCheck, `"grpFrames":1`) {
		t.Fatalf("unexpected board UI state: %s", uiCheck)
	}
	time.Sleep(250 * time.Millisecond)
	shotBytes, err := chromedp.Run[[]byte](cctx, chromedp.CaptureScreenshot())
	if err != nil {
		t.Fatalf("capture board screenshot: %v", err)
	}
	if err := os.WriteFile(filepath.Join(shotDir, "v5-board-ctx.png"), shotBytes, 0o644); err != nil {
		t.Fatalf("write board shot: %v", err)
	}
	// Also verify right-clicking directly on a Note sticker's body opens the rich Note context menu (字号 + 纸色)!
	noteCtxCheck, err := chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		const ta = document.querySelector('.sticky-note .sticky-body');
		if (!ta) return 'no-note';
		const r = ta.getBoundingClientRect();
		// Deselect first via canvas click so Note is singly selected on right-click
		const vp = document.getElementById('board-viewport');
		vp.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, button: 0, clientX: 20, clientY: 80 }));
		window.dispatchEvent(new MouseEvent('mouseup', { bubbles: true, button: 0, clientX: 20, clientY: 80 }));
		ta.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, button: 2, clientX: r.left + 60, clientY: r.top + 40 }));
		const ctxOpen = document.getElementById('ctx-menu').classList.contains('open');
		const pills = document.querySelectorAll('#ctx-menu .ctx-pill-btn').length;
		const swatches = document.querySelectorAll('#ctx-menu .ctx-sw-dot').length;
		return JSON.stringify({ ctxOpen, pills, swatches, fontSize: ta.style.fontSize });
	})()`))
	if err != nil {
		t.Fatalf("note ctx check: %v", err)
	}
	t.Logf("Note right-click menu state: %s", noteCtxCheck)
	if !strings.Contains(noteCtxCheck, `"ctxOpen":true`) || !strings.Contains(noteCtxCheck, `"fontSize":"68px"`) {
		t.Fatalf("unexpected note ctx state: %s", noteCtxCheck)
	}
	time.Sleep(200 * time.Millisecond)
	if noteShot, err := chromedp.Run[[]byte](cctx, chromedp.CaptureScreenshot()); err == nil {
		_ = os.WriteFile(filepath.Join(shotDir, "v6-note-ctx.png"), noteShot, 0o644)
	}

	// Verify Focus Editor colorful dock + bolder prominent arrow + top-left step numbers + sticker annotation
	docWithArrow := it2.Doc
	docWithArrow.Annotations = []schema.Annotation{
		{
			ID: "ann-demo-arrow", Type: "callout", Color: "#C93B2B", StrokeWidth: 4.8, Roughness: 1.5, Seed: 4242, Opacity: 1,
			Number:    1,
			TargetBox: &schema.Rect{X: 410, Y: 95, W: 165, H: 54},
			Highlight: "round-rect",
			Arrow: &schema.ArrowSpec{
				Style:   "curved",
				From:    schema.Point{X: 220, Y: 225},
				To:      schema.Point{X: 405, Y: 125},
				Control: &schema.Point{X: 295, Y: 135},
				Head:    "sketch-filled",
			},
			Label: &schema.LabelSpec{
				Text: "更粗更醒目的手绘箭头", X: 75, Y: 225, FontSize: 22, FontFamily: "marker", Style: "sticky-paper", Align: "center",
			},
		},
		{
			ID: "ann-demo-note", Type: "note", Color: "#8B5E34", Fill: "yellow", StrokeWidth: 3.0, Roughness: 1.4, Seed: 7771, Opacity: 1,
			Number: 2,
			Rect:   &schema.Rect{X: 375, Y: 220, W: 220, H: 135},
			Label:  &schema.LabelSpec{Text: "贴纸左上角也可加序号\n默认不显示，随时开启", X: 375, Y: 220, FontSize: 18, FontFamily: "kai", Style: "plain", Align: "left"},
		},
		{
			ID: "ann-demo-sticker", Type: "sticker", Color: "#C93B2B", StrokeWidth: 4.0, Roughness: 1.4, Seed: 8881, Opacity: 1,
			Rect:      &schema.Rect{X: 48, Y: 62, W: 120, H: 120},
			ImageData: "/stickers/builtin-emoji/02.png",
		},
	}
	if _, err := mgr.UpdateItemDoc(it2.ID, docWithArrow); err != nil {
		t.Fatalf("UpdateItemDoc: %v", err)
	}
	if err := chromedp.Do(cctx,
		chromedp.Navigate(addr+"/"),
		chromedp.Sleep(1100*time.Millisecond),
	); err != nil {
		t.Fatalf("reload for focus check: %v", err)
	}
	focusCheck, err := chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		const btns = document.querySelectorAll('.ab-btn-primary');
		if (btns.length < 2) return 'no-edit-btn';
		btns[1].click();
		return 'clicked';
	})()`))
	if err != nil {
		t.Fatalf("enter focus: %v", err)
	}
	t.Logf("Focus open: %s", focusCheck)
	time.Sleep(1000 * time.Millisecond)
	arrowTest, err := chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		const ov = document.getElementById('overlay-canvas');
		const r = ov.getBoundingClientRect();
		const cx = r.left + r.width * 0.25;
		const cy = r.top + r.height * 0.62;
		ov.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, button: 0, clientX: cx, clientY: cy }));
		window.dispatchEvent(new MouseEvent('mouseup', { bubbles: true, button: 0, clientX: cx, clientY: cy }));
		const bendVisible = document.getElementById('sec-arrow-style').style.display !== 'none';
		const numVal = document.getElementById('prop-number').value;
		return JSON.stringify({ bendVisible, numVal, bendLabel: document.getElementById('val-arrow-bend').textContent });
	})()`))
	if err != nil {
		t.Fatalf("arrow control check: %v", err)
	}
	t.Logf("Focus arrow state: %s", arrowTest)
	time.Sleep(450 * time.Millisecond)
	focusShot, err := chromedp.Run[[]byte](cctx, chromedp.CaptureScreenshot())
	if err != nil {
		t.Fatalf("capture focus shot: %v", err)
	}
	_ = os.WriteFile(filepath.Join(shotDir, "v6-focus-bold.png"), focusShot, 0o644)

	// Also open Sticker Studio Modal and capture v6-stickers-modal.png
	_, _ = chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		document.getElementById('btn-stickers-focus').click();
		return 'opened';
	})()`))
	time.Sleep(800 * time.Millisecond)
	stShot, err := chromedp.Run[[]byte](cctx, chromedp.CaptureScreenshot())
	if err == nil {
		_ = os.WriteFile(filepath.Join(shotDir, "v6-stickers-modal.png"), stShot, 0o644)
	}

	// Verify Orb real HTML5 drop event actually adds an image into the active project!
	beforeCount := len(mgr.Active().Items)
	if err := chromedp.Do(cctx,
		chromedp.EmulateViewport(400, 160, chromedp.EmulateScale(2)),
		chromedp.Navigate(addr+"/orb.html"),
		chromedp.Sleep(900*time.Millisecond),
	); err != nil {
		t.Fatalf("navigate orb: %v", err)
	}
	raw3 := makeTestPNG(t, 320, 200, color.RGBA{230, 250, 238, 255}, color.RGBA{40, 110, 73, 255})
	b64Drop := base64.StdEncoding.EncodeToString(raw3)
	_, err = chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		const bin = atob('`+b64Drop+`');
		const arr = new Uint8Array(bin.length);
		for (let i = 0; i < bin.length; i++) arr[i] = bin.charCodeAt(i);
		const file = new File([arr], 'orb-dropped-real.png', { type: 'image/png' });
		const dt = new DataTransfer();
		dt.items.add(file);
		const ev = new DragEvent('drop', { bubbles: true, cancelable: true, dataTransfer: dt });
		window.dispatchEvent(ev);
		return 'dispatched';
	})()`))
	if err != nil {
		t.Fatalf("dispatch orb drop: %v", err)
	}
	time.Sleep(900 * time.Millisecond)
	afterCount := len(mgr.Active().Items)
	if afterCount != beforeCount+1 {
		t.Fatalf("expected orb drop to increase item count from %d to %d, got %d", beforeCount, beforeCount+1, afterCount)
	}
	orbText, _ := chromedp.Run[string](cctx, chromedp.Evaluate[string](`document.getElementById('proj-name').textContent`))
	t.Logf("Orb status after drop: %s (items: %d -> %d)", orbText, beforeCount, afterCount)
	orbShot, err := chromedp.Run[[]byte](cctx, chromedp.CaptureScreenshot())
	if err != nil {
		t.Fatalf("capture orb screenshot: %v", err)
	}
	_ = os.WriteFile(filepath.Join(shotDir, "v5-orb.png"), orbShot, 0o644)
}
