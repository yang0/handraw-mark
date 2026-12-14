package server

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image/color"
	"net/http"
	"net/http/httptest"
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

func TestStandaloneExportPNGNoOverwrite(t *testing.T) {
	mgr, err := project.NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if _, err := mgr.CreateProject("拼图导出测试", ""); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	srv := New(web.FS, mgr)

	raw := makeTestPNG(t, 120, 80, color.RGBA{255, 253, 249, 255}, color.RGBA{183, 66, 39, 255})
	b64 := "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw)

	exportOnce := func() string {
		payload, _ := json.Marshal(map[string]any{
			"itemId":    "",
			"title":     "横拼-3张",
			"pngBase64": b64,
			"saveAs":    false,
		})
		req := httptest.NewRequest(http.MethodPost, "/api/items/export", bytes.NewReader(payload))
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("export status=%d body=%s", rec.Code, rec.Body.String())
		}
		var out struct {
			OK   bool   `json:"ok"`
			Path string `json:"path"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode export resp: %v", err)
		}
		if !out.OK || out.Path == "" {
			t.Fatalf("unexpected export response: %+v", out)
		}
		if _, err := os.Stat(out.Path); err != nil {
			t.Fatalf("exported file missing at %s: %v", out.Path, err)
		}
		return out.Path
	}

	p1 := exportOnce()
	p2 := exportOnce()
	if p1 == p2 {
		t.Fatalf("expected unique filenames on duplicate collage export, both wrote %q", p1)
	}
}

func TestCollageStudioHorizontalVerticalGridE2E(t *testing.T) {
	mgr, err := project.NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if _, err := mgr.CreateProject("多图拼图验收", ""); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}

	raw1 := makeTestPNG(t, 640, 480, color.RGBA{252, 230, 223, 255}, color.RGBA{183, 66, 39, 255})
	raw2 := makeTestPNG(t, 760, 420, color.RGBA{219, 234, 254, 255}, color.RGBA{37, 99, 235, 255})
	raw3 := makeTestPNG(t, 720, 460, color.RGBA{220, 252, 231, 255}, color.RGBA{31, 122, 77, 255})
	raw4 := makeTestPNG(t, 600, 460, color.RGBA{254, 243, 199, 255}, color.RGBA{217, 119, 6, 255})
	_, _ = mgr.AddImageBytes("截图一", raw1, schema.SourceMeta{Kind: "file"}, &schema.Point{X: 80, Y: 100}, nil)
	_, _ = mgr.AddImageBytes("截图二", raw2, schema.SourceMeta{Kind: "file"}, &schema.Point{X: 780, Y: 100}, nil)
	_, _ = mgr.AddImageBytes("截图三", raw3, schema.SourceMeta{Kind: "file"}, &schema.Point{X: 80, Y: 620}, nil)
	_, _ = mgr.AddImageBytes("截图四", raw4, schema.SourceMeta{Kind: "file"}, &schema.Point{X: 860, Y: 620}, nil)

	srv := New(web.FS, mgr)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	addr, err := srv.Listen(ctx, 0)
	if err != nil {
		t.Fatalf("Listen: %v", err)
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
	cctx, cancelTimeout := context.WithTimeout(cctx, 35*time.Second)
	defer cancelTimeout()

	if err := chromedp.Do(cctx,
		chromedp.EmulateViewport(1440, 900, chromedp.EmulateScale(2)),
		chromedp.Navigate(addr+"/"),
		chromedp.Sleep(900*time.Millisecond),
	); err != nil {
		t.Fatalf("navigate: %v", err)
	}

	// Select all 3 artboards via Ctrl+A and verify #sel-collage becomes visible, then open modal.
	openResJSON, err := chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'a', ctrlKey: true, bubbles: true }));
		const b = document.getElementById('sel-collage');
		const visible = !!(b && getComputedStyle(b).display !== 'none');
		if (visible) b.click();
		return JSON.stringify({ visible });
	})()`))
	if err != nil {
		t.Fatalf("select and open collage: %v", err)
	}
	if !strings.Contains(openResJSON, `"visible":true`) {
		t.Fatalf("expected #sel-collage visible after Ctrl+A, got %s", openResJSON)
	}
	time.Sleep(550 * time.Millisecond)

	shotDir := strings.TrimSpace(os.Getenv("VERIFY_COLLAGE_SHOTS"))
	if shotDir != "" {
		if b, err := chromedp.Run[[]byte](cctx, chromedp.CaptureScreenshot()); err == nil {
			_ = os.WriteFile(filepath.Join(shotDir, "collage-horizontal.png"), b, 0o644)
		}
	}

	// Inspect horizontal mode, reorder first thumbnail, switch to vertical, then switch to grid.
	checkJSON, err := chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		const modalOpen = document.getElementById('collage-modal').classList.contains('open');
		const c = document.getElementById('col-preview-canvas');
		const horizW = c.width, horizH = c.height;
		const firstEl1 = document.querySelector('#col-order-strip .collage-thumb');
		const firstBefore = firstEl1 ? firstEl1.title : '';

		// Click right-arrow on thumbnail #1 to swap with #2
		const nextBtn = firstEl1 && firstEl1.querySelector('.collage-thumb-btn:last-child');
		if (nextBtn) nextBtn.click();
		const firstEl2 = document.querySelector('#col-order-strip .collage-thumb');
		const firstAfter = firstEl2 ? firstEl2.title : '';

		// Switch to vertical
		document.querySelector('#col-mode-seg button[data-mode="vertical"]').click();
		const vertW = c.width, vertH = c.height;

		// Switch to grid
		document.querySelector('#col-mode-seg button[data-mode="grid"]').click();
		const gridW = c.width, gridH = c.height;
		const colsShown = getComputedStyle(document.getElementById('col-grid-cols-group')).display !== 'none';
		const gridActive = document.querySelector('#col-mode-seg button[data-mode="grid"]').classList.contains('active');
		const horizActive = document.querySelector('#col-mode-seg button[data-mode="horizontal"]').classList.contains('active');
		const meta = document.getElementById('col-meta-pill').textContent;

		// Verify symmetric 2x2 grid has exact crosshair alignment (identical cell width/height, straight vertical & horizontal seams)
		const layout4 = window.HandrawCollage.computeLayout([
			{ width: 640, height: 480 },
			{ width: 760, height: 420 },
			{ width: 720, height: 460 },
			{ width: 600, height: 460 },
		], { mode: 'grid', columns: 2, fit: 'normalize', gap: 12, outerPadding: true });
		const t = layout4.tiles;
		const seamOK = t.length === 4
			&& t[0].x === t[2].x
			&& t[1].x === t[3].x
			&& t[0].w === t[1].w && t[1].w === t[2].w && t[2].w === t[3].w
			&& t[0].h === t[1].h && t[1].h === t[2].h && t[2].h === t[3].h
			&& (t[1].x - (t[0].x + t[0].w)) === 12
			&& (t[3].x - (t[2].x + t[2].w)) === 12
			&& (t[2].y - (t[0].y + t[0].h)) === 12;

		return JSON.stringify({ modalOpen, horizW, horizH, firstBefore, firstAfter, vertW, vertH, gridW, gridH, colsShown, gridActive, horizActive, seamOK, meta });
	})()`))
	if err != nil {
		t.Fatalf("evaluate collage controls: %v", err)
	}
	t.Logf("Collage UI state: %s", checkJSON)

	var st struct {
		ModalOpen   bool   `json:"modalOpen"`
		HorizW      int    `json:"horizW"`
		HorizH      int    `json:"horizH"`
		FirstBefore string `json:"firstBefore"`
		FirstAfter  string `json:"firstAfter"`
		VertW       int    `json:"vertW"`
		VertH       int    `json:"vertH"`
		GridW       int    `json:"gridW"`
		GridH       int    `json:"gridH"`
		ColsShown   bool   `json:"colsShown"`
		GridActive  bool   `json:"gridActive"`
		HorizActive bool   `json:"horizActive"`
		SeamOK      bool   `json:"seamOK"`
		Meta        string `json:"meta"`
	}
	if err := json.Unmarshal([]byte(checkJSON), &st); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	if !st.ModalOpen {
		t.Fatalf("expected #collage-modal to be open")
	}
	if !st.GridActive || st.HorizActive {
		t.Fatalf("expected grid pill active and horizontal inactive, got gridActive=%v horizActive=%v", st.GridActive, st.HorizActive)
	}
	if !st.SeamOK {
		t.Fatalf("expected justified 2x2 grid to have exact aligned edges and uniform 12px gaps")
	}
	if !(st.HorizW > st.HorizH) {
		t.Fatalf("expected horizontal collage wider than tall, got %dx%d", st.HorizW, st.HorizH)
	}
	if !(st.VertH > st.VertW) {
		t.Fatalf("expected vertical collage taller than wide, got %dx%d", st.VertW, st.VertH)
	}
	if !st.ColsShown || st.GridW <= 0 || st.GridH <= 0 {
		t.Fatalf("expected grid controls visible and valid canvas, got colsShown=%v %dx%d", st.ColsShown, st.GridW, st.GridH)
	}
	if st.FirstBefore == "" || st.FirstAfter == "" || st.FirstBefore == st.FirstAfter {
		t.Fatalf("expected thumbnail reorder to swap first item: before=%q after=%q", st.FirstBefore, st.FirstAfter)
	}
	if !strings.Contains(st.Meta, "4 张") {
		t.Fatalf("unexpected meta pill: %q", st.Meta)
	}

	if shotDir != "" {
		time.Sleep(180 * time.Millisecond)
		if b, err := chromedp.Run[[]byte](cctx, chromedp.CaptureScreenshot()); err == nil {
			_ = os.WriteFile(filepath.Join(shotDir, "collage-grid.png"), b, 0o644)
		}
	}

	// Click "生成拼图加入画布" and verify a 4th item is added to the project
	_, err = chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		document.getElementById('col-add-board').click();
		return 'ok';
	})()`))
	if err != nil {
		t.Fatalf("click col-add-board: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if len(mgr.Active().Items) == 5 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	active := mgr.Active()
	if len(active.Items) != 5 {
		t.Fatalf("expected 5 items in project (4 original + 1 stitched collage), got %d", len(active.Items))
	}
	newest := active.Items[len(active.Items)-1]
	if !strings.Contains(newest.Title, "宫格拼图") {
		t.Fatalf("expected new collage card titled with 宫格拼图, got %q", newest.Title)
	}
	if newest.BoardX <= 860 {
		t.Fatalf("expected new collage card placed to the right of source cards (BoardX > 860), got BoardX=%.0f", newest.BoardX)
	}
	t.Logf("New collage item added cleanly: id=%s title=%q pos=(%.0f,%.0f)", newest.ID, newest.Title, newest.BoardX, newest.BoardY)
}
