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
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/yang0/handraw-mark/internal/project"
	"github.com/yang0/handraw-mark/web"
)

func makeColorPNG(w, h int, c color.RGBA) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			px := c
			// Draw a subtle warm border + diagonal sketch stripes so thumbnails look vivid
			if x < 12 || y < 12 || x >= w-12 || y >= h-12 {
				px = color.RGBA{255, 250, 240, 255}
			} else if ((x + y) / 20) % 2 == 0 {
				px = color.RGBA{
					R: uint8(min(255, int(c.R)+18)),
					G: uint8(min(255, int(c.G)+18)),
					B: uint8(min(255, int(c.B)+18)),
					A: 255,
				}
			}
			img.SetRGBA(x, y, px)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func TestV7AIConfigTableImportAndBatchSplice(t *testing.T) {
	// 1. Spin up a mock OpenAI-compatible image server that records received prompts
	var mu sync.Mutex
	var receivedPrompts []string
	palette := []color.RGBA{
		{235, 165, 95, 255},
		{110, 175, 230, 255},
		{125, 195, 130, 255},
	}
	mockAI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/v1/models" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]string{
					{"id": "gpt-image-2.6"},
					{"id": "gpt-image-1"},
					{"id": "dall-e-3"},
				},
			})
			return
		}
		if r.URL.Path == "/v1/images/generations" {
			var req struct {
				Model  string `json:"model"`
				Prompt string `json:"prompt"`
				Size   string `json:"size"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			mu.Lock()
			idx := len(receivedPrompts)
			receivedPrompts = append(receivedPrompts, req.Prompt)
			mu.Unlock()
			c := palette[idx%len(palette)]
			b64 := base64.StdEncoding.EncodeToString(makeColorPNG(256, 256, c))
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]string{{"b64_json": b64}},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer mockAI.Close()

	// 2. Start Handraw-Mark server backed by temp project dir
	mgr, err := project.NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	srv := New(web.FS, mgr)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	baseURL, err := srv.Listen(ctx, 0)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}

	postJSON := func(path string, body any) map[string]any {
		t.Helper()
		b, _ := json.Marshal(body)
		resp, err := http.Post(baseURL+path, "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatalf("POST %s: %v", path, err)
		}
		defer resp.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		if resp.StatusCode != 200 {
			t.Fatalf("POST %s HTTP %d: %+v", path, resp.StatusCode, out)
		}
		return out
	}

	// 3. Test AI Config save + test endpoint API
	cfgRes := postJSON("/api/ai/config", map[string]any{
		"baseUrl":     mockAI.URL + "/v1",
		"apiKey":      "test-key",
		"model":       "gpt-image-2.6",
		"defaultSize": "1024x1024",
		"styleSuffix": "手绘绘本风",
	})
	if cfgRes["ok"] != true {
		t.Fatalf("save aiConfig failed: %+v", cfgRes)
	}
	testRes := postJSON("/api/ai/test", map[string]any{})
	if testRes["ok"] != true {
		t.Fatalf("ai test failed: %+v", testRes)
	}

	// 4. Verify full UI flow in Headless Chrome when VERIFY_V7_SHOTS is set (or always run E2E API+UI!)
	shotDir := strings.TrimSpace(os.Getenv("VERIFY_V7_SHOTS"))
	allocOpts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", "new"),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.WindowSize(1440, 920),
	)
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, allocOpts...)
	defer cancelAlloc()
	cctx, cancelChrome := chromedp.NewContext(allocCtx)
	defer cancelChrome()
	cctx, cancelTimeout := context.WithTimeout(cctx, 40*time.Second)
	defer cancelTimeout()

	if err := chromedp.Do(cctx,
		chromedp.EmulateViewport(1440, 920, chromedp.EmulateScale(2)),
		chromedp.Navigate(baseURL+"/"),
		chromedp.Sleep(1200*time.Millisecond),
	); err != nil {
		t.Fatalf("navigate board: %v", err)
	}

	// Step A: Open AI Settings modal & click Test Connection
	aiTestState, err := chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		document.getElementById('btn-ai-settings').click();
		document.getElementById('ai-cfg-test').click();
		return document.getElementById('ai-config-modal').classList.contains('open') ? 'open' : 'closed';
	})()`))
	if err != nil || aiTestState != "open" {
		t.Fatalf("open ai config modal failed: %v %s", err, aiTestState)
	}
	time.Sleep(600 * time.Millisecond)
	if shotDir != "" {
		if b, err := chromedp.Run[[]byte](cctx, chromedp.CaptureScreenshot()); err == nil {
			_ = os.WriteFile(filepath.Join(shotDir, "v7-ai-config.png"), b, 0o644)
		}
	}

	// Step B: Close AI config, open Table Import modal via Board right-click context menu, paste 3-row TSV, and import
	_, err = chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		document.getElementById('ai-cfg-close').click();
		const vp = document.getElementById('board-viewport');
		vp.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, button: 2, clientX: 240, clientY: 220 }));
		const items = Array.from(document.querySelectorAll('#ctx-menu .ctx-item'));
		const impBtn = items.find(el => (el.textContent || '').includes('导入 Excel'));
		if (!impBtn) throw new Error('import menu item not found');
		impBtn.click();
		const ta = document.getElementById('imp-paste-area');
		ta.value = "角色\t场景\t光线氛围\n戴草帽的柴犬\t暖阳咖啡馆写代码\t午后金色逆光\n橘猫插画师\t手账画室涂鸦\t柔和自然窗光\n小狐狸探险家\t秋日银杏林\t温暖电影色调";
		ta.dispatchEvent(new Event('input', { bubbles: true }));
		document.getElementById('imp-tbl-title').value = '角色插画批量生图表';
		return 'pasted';
	})()`))
	if err != nil {
		t.Fatalf("paste into table import modal: %v", err)
	}
	time.Sleep(600 * time.Millisecond)
	if shotDir != "" {
		if b, err := chromedp.Run[[]byte](cctx, chromedp.CaptureScreenshot()); err == nil {
			_ = os.WriteFile(filepath.Join(shotDir, "v7-table-import.png"), b, 0o644)
		}
	}

	// Confirm import -> creates rich Canvas Table on board
	_, err = chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		document.getElementById('imp-tbl-confirm').click();
		return 'confirmed';
	})()`))
	if err != nil {
		t.Fatalf("confirm table import: %v", err)
	}
	time.Sleep(700 * time.Millisecond)

	// Step C: Click "批量生图" on the imported Canvas Table header & run batch generation!
	_, err = chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		const btn = document.querySelector('.ab-btn-ai');
		if (!btn) return 'no-btn';
		btn.click();
		return 'opened';
	})()`))
	if err != nil {
		t.Fatalf("open batch gen modal: %v", err)
	}
	time.Sleep(450 * time.Millisecond)
	_, err = chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		document.getElementById('bg-start').click();
		return 'started';
	})()`))
	if err != nil {
		t.Fatalf("start batch gen: %v", err)
	}
	time.Sleep(1800 * time.Millisecond)

	uiState, err := chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		const doneBadges = document.querySelectorAll('#bg-task-list .bg-badge.done').length;
		const thumbs = document.querySelectorAll('#bg-task-list .bg-thumb').length;
		const tpl = document.getElementById('bg-template').value;
		return JSON.stringify({ doneBadges, thumbs, tpl });
	})()`))
	if err != nil {
		t.Fatalf("check batch UI state: %v", err)
	}
	t.Logf("Batch UI state: %s", uiState)
	if !strings.Contains(uiState, `"doneBadges":3`) || !strings.Contains(uiState, `"thumbs":3`) {
		t.Fatalf("expected 3 completed batch rows with thumbnails, got %s", uiState)
	}
	if shotDir != "" {
		if b, err := chromedp.Run[[]byte](cctx, chromedp.CaptureScreenshot()); err == nil {
			_ = os.WriteFile(filepath.Join(shotDir, "v7-batch-gen.png"), b, 0o644)
		}
	}

	// Close modal and capture the Canvas Table now filled with all 3 generated images!
	_, _ = chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		document.getElementById('bg-close').click();
		return 'closed';
	})()`))
	time.Sleep(500 * time.Millisecond)
	if shotDir != "" {
		if b, err := chromedp.Run[[]byte](cctx, chromedp.CaptureScreenshot()); err == nil {
			_ = os.WriteFile(filepath.Join(shotDir, "v7-board-result.png"), b, 0o644)
		}
	}

	mu.Lock()
	promptsCopy := append([]string(nil), receivedPrompts...)
	mu.Unlock()
	if len(promptsCopy) != 3 {
		t.Fatalf("expected 3 concatenated prompts sent to AI server, got %d: %+v", len(promptsCopy), promptsCopy)
	}
	t.Logf("Concatenated prompts sent to AI endpoint: %+v", promptsCopy)
	joinedAll := strings.Join(promptsCopy, " | ")
	if !strings.Contains(joinedAll, "戴草帽的柴犬，暖阳咖啡馆写代码，午后金色逆光，手绘绘本风") {
		t.Fatalf("expected multi-cell concatenated prompt with style suffix, got %+v", promptsCopy)
	}

	// Verify table persisted with 4 columns (3 original + AI 成图) and 3 populated cell images
	active := mgr.Active()
	if len(active.Tables) != 1 {
		t.Fatalf("expected 1 table in project, got %d", len(active.Tables))
	}
	tbl := active.Tables[0]
	if len(tbl.Columns) != 4 {
		t.Fatalf("expected 4 columns after batch generation, got %d", len(tbl.Columns))
	}
	aiColID := tbl.Columns[3].ID
	for i, r := range tbl.Rows {
		if r.Cells[aiColID].ImageAsset == "" {
			t.Fatalf("row %d missing generated ImageAsset in AI 成图 column", i)
		}
	}
}
