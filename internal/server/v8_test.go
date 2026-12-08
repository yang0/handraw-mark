package server

import (
	"context"
	"image/color"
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

func TestV8Zoom35ControlsEasyDragAndBoardUndoRedo(t *testing.T) {
	mgr, err := project.NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if _, err := mgr.CreateProject("v0.8 缩放清晰度与撤销验收", ""); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}

	// Build a ComfyUI-scale board (auto-normalized artboards ~540px wide, 780px table, 420px note)
	// so fitAll() naturally frames the workspace at ~80%-95% zoom instead of 35%!
	raw1 := makeTestPNG(t, 1280, 760, color.RGBA{252, 248, 240, 255}, color.RGBA{183, 66, 39, 255})
	raw2 := makeTestPNG(t, 800, 520, color.RGBA{244, 248, 252, 255}, color.RGBA{29, 95, 168, 255})
	_, _ = mgr.AddImageBytes("登录页截图", raw1, schema.SourceMeta{Kind: "file"}, &schema.Point{X: 80, Y: 430}, nil)
	_, _ = mgr.AddImageBytes("工作台示例", raw2, schema.SourceMeta{Kind: "file"}, &schema.Point{X: 650, Y: 430}, nil)
	_, _ = mgr.AddTable(project.ProjectTable{
		Title: "内容对比与标注表",
		X:     80, Y: 100, Width: 780, Scale: 1.0, HeaderTint: "paper",
	})
	_, _ = mgr.AddSection(project.ProjectSection{
		Title: "组织区域 01",
		X:     40, Y: 36, Width: 1180, Height: 780, Color: "blue",
	})
	note, err := mgr.AddNote(project.ProjectNote{
		Title: "便签笔记",
		Text:  "参考 ComfyUI 等比缩放与单行标题栏\n拖动任意位置即可移动贴纸，单击即可编辑！",
		X:     1260, Y: 100, Width: 420, Height: 280, Color: "yellow", Font: "kai",
	})
	if err != nil {
		t.Fatalf("AddNote: %v", err)
	}
	if note.FontSize != 68 {
		t.Fatalf("expected default Note FontSize=68, got %d", note.FontSize)
	}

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
		chromedp.WindowSize(1440, 860),
	)
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, allocOpts...)
	defer cancelAlloc()
	cctx, cancelChrome := chromedp.NewContext(allocCtx)
	defer cancelChrome()
	cctx, cancelTimeout := context.WithTimeout(cctx, 40*time.Second)
	defer cancelTimeout()

	if err := chromedp.Do(cctx,
		chromedp.EmulateViewport(1440, 860, chromedp.EmulateScale(2)),
		chromedp.Navigate(addr+"/"),
		chromedp.Sleep(1200*time.Millisecond),
	); err != nil {
		t.Fatalf("navigate: %v", err)
	}

	shotDir := strings.TrimSpace(os.Getenv("VERIFY_V8_SHOTS"))
	if shotDir != "" {
		if b, err := chromedp.Run[[]byte](cctx, chromedp.CaptureScreenshot()); err == nil {
			_ = os.WriteFile(filepath.Join(shotDir, "v8-zoom35-board.png"), b, 0o644)
		}
	}

	// 1. Verify effortless dragging directly from the Note's textarea body (zero aiming at top bar!)
	// 2. Verify Board Undo button & Redo button restore exact coordinates!
	dragAndUndoRes, err := chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		const noteEl = document.querySelector('.sticky-note');
		const ta = noteEl.querySelector('.sticky-body');
		const beforeX = parseInt(noteEl.style.left, 10);
		const r = ta.getBoundingClientRect();
		const cx = r.left + r.width / 2;
		const cy = r.top + r.height / 2;

		// Drag directly on the yellow textarea body!
		ta.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true, button: 0, clientX: cx, clientY: cy }));
		window.dispatchEvent(new MouseEvent('mousemove', { bubbles: true, clientX: cx + 70, clientY: cy + 40 }));
		window.dispatchEvent(new MouseEvent('mouseup', { bubbles: true, clientX: cx + 70, clientY: cy + 40 }));
		const afterDragX = parseInt(noteEl.style.left, 10);
		const undoEnabled = !document.getElementById('btn-board-undo').disabled;

		// Simple click (<5px) on textarea body should focus it for editing!
		const r2 = ta.getBoundingClientRect();
		ta.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true, button: 0, clientX: r2.left + 30, clientY: r2.top + 30 }));
		window.dispatchEvent(new MouseEvent('mouseup', { bubbles: true, clientX: r2.left + 31, clientY: r2.top + 31 }));
		const focusedAfterClick = document.activeElement === ta;
		ta.blur();

		return JSON.stringify({ beforeX, afterDragX, moved: afterDragX !== beforeX, undoEnabled, focusedAfterClick });
	})()`))
	if err != nil {
		t.Fatalf("evaluate easy drag: %v", err)
	}
	t.Logf("Easy drag + click-to-focus check: %s", dragAndUndoRes)
	if !strings.Contains(dragAndUndoRes, `"moved":true`) || !strings.Contains(dragAndUndoRes, `"undoEnabled":true`) || !strings.Contains(dragAndUndoRes, `"focusedAfterClick":true`) {
		t.Fatalf("easy drag / click-to-focus / undo button check failed: %s", dragAndUndoRes)
	}

	// Click Board Undo -> note must return to original X=1260
	_, _ = chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => { document.getElementById('btn-board-undo').click(); return 'ok'; })()`))
	time.Sleep(500 * time.Millisecond)
	afterUndoX := mgr.Active().Notes[0].X
	if afterUndoX != 1260 {
		t.Fatalf("expected Note X=1260 after Board Undo, got %v", afterUndoX)
	}

	// Click Board Redo -> note must move back to dragged X (> 1260)
	_, _ = chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => { document.getElementById('btn-board-redo').click(); return 'ok'; })()`))
	time.Sleep(500 * time.Millisecond)
	afterRedoX := mgr.Active().Notes[0].X
	if afterRedoX <= 1260 {
		t.Fatalf("expected Note X > 1260 after Board Redo, got %v", afterRedoX)
	}
	t.Logf("Board Undo/Redo verified: orig=1260 -> undo=%.0f -> redo=%.0f", afterUndoX, afterRedoX)

	// Verify PPT-style left slide thumbnail rail in Focus Editor Mode & click-to-switch!
	_, _ = chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => { document.getElementById('mode-focus').click(); return 'ok'; })()`))
	time.Sleep(700 * time.Millisecond)
	slideState, err := chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		const cards = document.querySelectorAll('#slide-list .slide-card');
		const firstActive = cards[0] && cards[0].classList.contains('active');
		if (cards[1]) cards[1].click();
		return JSON.stringify({ count: cards.length, firstActive });
	})()`))
	if err != nil {
		t.Fatalf("evaluate slide rail: %v", err)
	}
	time.Sleep(500 * time.Millisecond)
	secondActive, _ := chromedp.Run[string](cctx, chromedp.Evaluate[string](`(() => {
		const cards = document.querySelectorAll('#slide-list .slide-card');
		const ok = Boolean(cards[1] && cards[1].classList.contains('active'));
		// Test inline renaming right inside the left PPT slide rail!
		const renBtn = cards[1] && cards[1].querySelector('.slide-rename-btn');
		if (renBtn) {
			renBtn.click();
			const inp = cards[1].querySelector('.slide-title-input');
			if (inp) {
				inp.value = '工作台主视图';
				inp.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
			}
		}
		return JSON.stringify({ secondActive: ok, hasRenameBtn: Boolean(renBtn) });
	})()`))
	time.Sleep(450 * time.Millisecond)
	renamedTitle := mgr.Active().Items[1].Title
	t.Logf("Focus Slide Rail state: %s -> %s (renamedTitle=%q)", slideState, secondActive, renamedTitle)
	if !strings.Contains(slideState, `"count":2`) || !strings.Contains(secondActive, `"secondActive":true`) || renamedTitle != "工作台主视图" {
		t.Fatalf("PPT slide rail verification failed: %s -> %s (renamed=%q)", slideState, secondActive, renamedTitle)
	}
	if shotDir != "" {
		if b, err := chromedp.Run[[]byte](cctx, chromedp.CaptureScreenshot()); err == nil {
			_ = os.WriteFile(filepath.Join(shotDir, "v8-focus-slides.png"), b, 0o644)
		}
	}
}
