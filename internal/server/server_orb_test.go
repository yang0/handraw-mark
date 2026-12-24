package server

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yang0/handraw-mark/internal/capture"
	"github.com/yang0/handraw-mark/internal/project"
	"github.com/yang0/handraw-mark/internal/schema"
	"github.com/yang0/handraw-mark/web"
)

type spyOrbHost struct {
	nopHost
	startedModes []string
	shownMain    []string
	clipImages   []ClipboardImage
	copiedBytes  []byte
	draggedPaths []string
}

func (h *spyOrbHost) StartFileDrag(paths []string) (bool, error) {
	h.draggedPaths = append([]string(nil), paths...)
	return true, nil
}

func (h *spyOrbHost) CopyImageBytes(b []byte) error {
	h.copiedBytes = append([]byte(nil), b...)
	return nil
}

func (h *spyOrbHost) StartSnip(mode string) error {
	h.startedModes = append(h.startedModes, mode)
	return nil
}

func (h *spyOrbHost) ShowMain(focusItemID string) {
	h.shownMain = append(h.shownMain, focusItemID)
}

func (h *spyOrbHost) ReadClipboardImages() ([]ClipboardImage, error) {
	return h.clipImages, nil
}

func makeTinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.SetRGBA(x, y, color.RGBA{200, 80, 60, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func TestOrbSnipAndPasteDoNotOpenMainWindow(t *testing.T) {
	mgr, err := project.NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if _, err := mgr.CreateProject("悬浮球静默收录测试", ""); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}

	pngData := makeTinyPNG(t)
	srv := New(web.FS, mgr)
	spy := &spyOrbHost{
		clipImages: []ClipboardImage{{Title: "Clip1", PNG: pngData}},
	}
	srv.SetHost(spy)

	// 1. /api/snip/start with source="orb" appends :orb marker cleanly
	req := httptest.NewRequest(http.MethodPost, "/api/snip/start", bytes.NewReader([]byte(`{"mode":"scroll","source":"orb"}`)))
	rec := httptest.NewRecorder()
	srv.handleSnipStart(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("snip start status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(spy.startedModes) != 1 || spy.startedModes[0] != "scroll:orb" {
		t.Fatalf("expected startedMode scroll:orb, got %#v", spy.startedModes)
	}

	// 2. /api/orb/paste adds clipboard image without calling ShowMain
	req = httptest.NewRequest(http.MethodPost, "/api/orb/paste", bytes.NewReader([]byte(`{}`)))
	rec = httptest.NewRecorder()
	srv.handleOrbPaste(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("orb paste status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(spy.shownMain) != 0 {
		t.Fatalf("expected ShowMain NOT called on orb paste, got %#v", spy.shownMain)
	}

	// 3. /api/snip/commit with action="add" adds image without calling ShowMain
	srv.SetSnipSession(&SnipSession{
		Mode:      "region",
		SilentAdd: true,
		Shot:      &capture.DesktopShot{Width: 16, Height: 16, PNG: pngData},
		Width:     16,
		Height:    16,
	})
	body, _ := json.Marshal(map[string]any{
		"x": 0, "y": 0, "w": 12, "h": 12, "title": "OrbSnip", "action": "add",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/snip/commit", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	srv.handleSnipCommit(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("snip commit add status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(spy.shownMain) != 0 {
		t.Fatalf("expected ShowMain NOT called on silent snip add, got %#v", spy.shownMain)
	}
	if len(mgr.Active().Items) != 2 {
		t.Fatalf("expected 2 items added silently, got %d", len(mgr.Active().Items))
	}

	// 4. Canceling a scroll capture started from orb (RestoreMain=false) does NOT open main window
	srv.SetSnipSession(&SnipSession{Mode: "scroll", SilentAdd: true, RestoreMain: false})
	req = httptest.NewRequest(http.MethodPost, "/api/snip/cancel", nil)
	rec = httptest.NewRecorder()
	srv.handleSnipCancel(rec, req)
	if rec.Code != http.StatusOK || len(spy.shownMain) != 0 {
		t.Fatalf("expected ShowMain NOT called when orb scroll canceled, got %#v", spy.shownMain)
	}

	// 5. Canceling a scroll capture started from visible main window (RestoreMain=true) restores main window
	srv.SetSnipSession(&SnipSession{Mode: "scroll", SilentAdd: false, RestoreMain: true})
	req = httptest.NewRequest(http.MethodPost, "/api/snip/cancel", nil)
	rec = httptest.NewRecorder()
	srv.handleSnipCancel(rec, req)
	if rec.Code != http.StatusOK || len(spy.shownMain) != 1 {
		t.Fatalf("expected ShowMain called once when visible main scroll canceled, got %#v", spy.shownMain)
	}

	// 6. GET /api/clipboard returns PNG dataUrl entries from Host.ReadClipboardImages
	req = httptest.NewRequest(http.MethodGet, "/api/clipboard", nil)
	rec = httptest.NewRecorder()
	srv.handleClipboard(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/clipboard status=%d body=%s", rec.Code, rec.Body.String())
	}
	var clipResp struct {
		OK     bool                `json:"ok"`
		Images []map[string]string `json:"images"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &clipResp); err != nil {
		t.Fatalf("unmarshal clipResp: %v", err)
	}
	if !clipResp.OK || len(clipResp.Images) != 1 || clipResp.Images[0]["title"] != "Clip1" {
		t.Fatalf("unexpected clipResp: %#v", clipResp)
	}
}

func makeTinyAnimatedGIF(t *testing.T) []byte {
	t.Helper()
	pal := color.Palette{
		color.RGBA{220, 40, 40, 255},
		color.RGBA{40, 120, 220, 255},
	}
	mkFrame := func(idx uint8) *image.Paletted {
		im := image.NewPaletted(image.Rect(0, 0, 16, 16), pal)
		for i := range im.Pix {
			im.Pix[i] = idx
		}
		return im
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, &gif.GIF{
		Image: []*image.Paletted{mkFrame(0), mkFrame(1)},
		Delay: []int{10, 12},
	}); err != nil {
		t.Fatalf("gif.EncodeAll: %v", err)
	}
	return buf.Bytes()
}

func TestClipboardAnimatedGIFCopyAndRead(t *testing.T) {
	mgr, err := project.NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if _, err := mgr.CreateProject("GIF 剪贴板测试", ""); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	rawGIF := makeTinyAnimatedGIF(t)
	item, err := mgr.AddImageBytes("demo-anim", rawGIF, schema.SourceMeta{Kind: "gif"}, nil, nil)
	if err != nil {
		t.Fatalf("AddImageBytes(gif): %v", err)
	}

	srv := New(web.FS, mgr)
	spy := &spyOrbHost{clipImages: []ClipboardImage{{Title: "ClipGIF", PNG: rawGIF}}}
	srv.SetHost(spy)

	// 1. Copy unannotated GIF -> copies raw multi-frame GIF bytes directly
	body1, _ := json.Marshal(map[string]any{
		"itemId":         item.ID,
		"format":         "gif",
		"hasAnnotations": false,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/clipboard", bytes.NewReader(body1))
	rec := httptest.NewRecorder()
	srv.handleClipboard(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/clipboard (raw gif) status=%d body=%s", rec.Code, rec.Body.String())
	}
	dec1, err := gif.DecodeAll(bytes.NewReader(spy.copiedBytes))
	if err != nil || len(dec1.Image) != 2 {
		t.Fatalf("expected 2-frame raw GIF copied to clipboard, err=%v frames=%d", err, len(dec1.Image))
	}

	// 2. Copy annotated GIF -> composites transparent overlay onto every frame and stays multi-frame animated
	ovImg := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			ovImg.SetRGBA(x, y, color.RGBA{255, 255, 0, 255})
		}
	}
	var ovBuf bytes.Buffer
	if err := png.Encode(&ovBuf, ovImg); err != nil {
		t.Fatalf("encode overlay png: %v", err)
	}
	overlayPNG := ovBuf.Bytes()
	body2, _ := json.Marshal(map[string]any{
		"itemId":           item.ID,
		"format":           "gif",
		"hasAnnotations":   true,
		"overlayPngBase64": "data:image/png;base64," + base64.StdEncoding.EncodeToString(overlayPNG),
	})
	req = httptest.NewRequest(http.MethodPost, "/api/clipboard", bytes.NewReader(body2))
	rec = httptest.NewRecorder()
	srv.handleClipboard(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/clipboard (annotated gif) status=%d body=%s", rec.Code, rec.Body.String())
	}
	dec2, err := gif.DecodeAll(bytes.NewReader(spy.copiedBytes))
	if err != nil || len(dec2.Image) != 2 {
		t.Fatalf("expected 2-frame annotated GIF copied to clipboard, err=%v frames=%d", err, len(dec2.Image))
	}

	// 3. GET /api/clipboard emits data:image/gif;base64,... when clipboard contains a GIF
	req = httptest.NewRequest(http.MethodGet, "/api/clipboard", nil)
	rec = httptest.NewRecorder()
	srv.handleClipboard(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/clipboard (gif) status=%d body=%s", rec.Code, rec.Body.String())
	}
	var clipResp struct {
		OK     bool                `json:"ok"`
		Images []map[string]string `json:"images"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &clipResp); err != nil {
		t.Fatalf("unmarshal clipResp: %v", err)
	}
	if !clipResp.OK || len(clipResp.Images) != 1 || !strings.HasPrefix(clipResp.Images[0]["dataUrl"], "data:image/gif;base64,") {
		t.Fatalf("expected data:image/gif;base64,... from GET /api/clipboard, got %#v", clipResp)
	}
}

func TestSyncActivateBringsMainToFrontAndShutdown(t *testing.T) {
	tmpDir := t.TempDir()
	mgr, err := project.NewManager(filepath.Join(tmpDir, "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	srv := New(web.FS, mgr)
	spy := &spyOrbHost{}
	srv.SetHost(spy)

	released := false
	srv.SetReleaseInstanceLock(func() { released = true })

	// 1. Plain activation brings main window to front
	req := httptest.NewRequest(http.MethodPost, "/api/sync/activate", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	srv.handleSyncActivate(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("activate status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(spy.shownMain) != 1 || spy.shownMain[0] != "" {
		t.Fatalf("expected ShowMain(\"\"), got %#v", spy.shownMain)
	}

	// 2. Activation with openPath opens the image and focuses its item ID
	imgPath := filepath.Join(tmpDir, "opened.png")
	if err := os.WriteFile(imgPath, makeTinyPNG(t), 0o644); err != nil {
		t.Fatalf("write png: %v", err)
	}
	body, _ := json.Marshal(map[string]any{"openPath": imgPath})
	req = httptest.NewRequest(http.MethodPost, "/api/sync/activate", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	srv.handleSyncActivate(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("activate with openPath status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(spy.shownMain) != 2 || spy.shownMain[1] == "" {
		t.Fatalf("expected ShowMain(<itemId>) after openPath, got %#v", spy.shownMain)
	}

	// 3. MarkShuttingDown invokes release callback and returns 503 for subsequent activations
	srv.MarkShuttingDown()
	if !released {
		t.Fatalf("expected SetReleaseInstanceLock callback to run on MarkShuttingDown")
	}
	req = httptest.NewRequest(http.MethodPost, "/api/sync/activate", strings.NewReader(`{}`))
	rec = httptest.NewRecorder()
	srv.handleSyncActivate(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 after MarkShuttingDown, got %d", rec.Code)
	}
}

func TestDragOutStagesAnnotatedPNGAndGIF(t *testing.T) {
	tmpDir := t.TempDir()
	mgr, err := project.NewManager(filepath.Join(tmpDir, "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	pngItem, err := mgr.AddImageBytes("登录按钮说明", makeTinyPNG(t), schema.SourceMeta{Kind: "image"}, nil, nil)
	if err != nil {
		t.Fatalf("AddImageBytes(png): %v", err)
	}
	gifItem, err := mgr.AddImageBytes("操作动图", makeTinyAnimatedGIF(t), schema.SourceMeta{Kind: "gif"}, nil, nil)
	if err != nil {
		t.Fatalf("AddImageBytes(gif): %v", err)
	}

	srv := New(web.FS, mgr)
	spy := &spyOrbHost{}
	srv.SetHost(spy)

	renderedPNG := makeTinyPNG(t)
	body, _ := json.Marshal(map[string]any{
		"items": []map[string]any{
			{
				"itemId":    pngItem.ID,
				"pngBase64": "data:image/png;base64," + base64.StdEncoding.EncodeToString(renderedPNG),
			},
			{
				"itemId": gifItem.ID,
			},
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/drag-out", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.handleDragOut(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/drag-out status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(spy.draggedPaths) != 2 {
		t.Fatalf("expected 2 staged drag files, got %#v", spy.draggedPaths)
	}
	if filepath.Dir(spy.draggedPaths[0]) != filepath.Dir(spy.draggedPaths[1]) {
		t.Fatalf("staged drag files must share one directory for SHCreateDataObject: %#v", spy.draggedPaths)
	}
	if filepath.Base(spy.draggedPaths[0]) != "登录按钮说明.png" {
		t.Fatalf("unexpected png drag filename: %s", filepath.Base(spy.draggedPaths[0]))
	}
	if filepath.Base(spy.draggedPaths[1]) != "操作动图.gif" {
		t.Fatalf("unexpected gif drag filename: %s", filepath.Base(spy.draggedPaths[1]))
	}
	gifBytes, err := os.ReadFile(spy.draggedPaths[1])
	if err != nil {
		t.Fatalf("read staged gif: %v", err)
	}
	dec, err := gif.DecodeAll(bytes.NewReader(gifBytes))
	if err != nil || len(dec.Image) != 2 {
		t.Fatalf("expected 2-frame staged gif, err=%v frames=%d", err, len(dec.Image))
	}
}

func TestUploadItemSupportsAfterItemID(t *testing.T) {
	mgr, err := project.NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	first, err := mgr.AddImageBytes("第一页", makeTinyPNG(t), schema.SourceMeta{Kind: "image"}, nil, nil)
	if err != nil {
		t.Fatalf("AddImageBytes first: %v", err)
	}
	third, err := mgr.AddImageBytes("第三页", makeTinyPNG(t), schema.SourceMeta{Kind: "image"}, nil, nil)
	if err != nil {
		t.Fatalf("AddImageBytes third: %v", err)
	}

	srv := New(web.FS, mgr)
	body, _ := json.Marshal(map[string]any{
		"name":        "粘贴独立图片.png",
		"base64":      "data:image/png;base64," + base64.StdEncoding.EncodeToString(makeTinyPNG(t)),
		"afterItemId": first.ID,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/items/upload", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.handleUploadItem(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/items/upload status=%d body=%s", rec.Code, rec.Body.String())
	}

	items := mgr.Active().Items
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	if items[0].ID != first.ID || items[1].Title != "粘贴独立图片" || items[2].ID != third.ID {
		t.Fatalf("unexpected slide order after upload with afterItemId: %q, %q, %q", items[0].Title, items[1].Title, items[2].Title)
	}
}

func TestShutdownClosesSSEClientsQuickly(t *testing.T) {
	mgr, err := project.NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	srv := New(web.FS, mgr)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	addr, err := srv.Listen(ctx, 0)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}

	resp, err := http.Get(addr + "/api/events")
	if err != nil {
		t.Fatalf("GET /api/events: %v", err)
	}
	defer resp.Body.Close()

	readDone := make(chan string, 1)
	go func() {
		raw, _ := io.ReadAll(resp.Body)
		readDone <- string(raw)
	}()

	// Give handleEvents a moment to flush the initial connected frame.
	time.Sleep(40 * time.Millisecond)

	start := time.Now()
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer shutCancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		t.Fatalf("Shutdown returned error: %v", err)
	}

	select {
	case body := <-readDone:
		if !strings.Contains(body, `"type":"connected"`) {
			t.Fatalf("expected connected SSE frame, got %q", body)
		}
		if !strings.Contains(body, `"type":"server_shutdown"`) {
			t.Fatalf("expected server_shutdown SSE frame, got %q", body)
		}
	case <-time.After(1500 * time.Millisecond):
		t.Fatalf("SSE reader did not terminate after Shutdown")
	}

	if elapsed := time.Since(start); elapsed > 1200*time.Millisecond {
		t.Fatalf("expected Shutdown to finish promptly instead of blocking for %v", elapsed)
	}
}

type orderSpyHost struct {
	nopHost
	events     []string
	copiedData []byte
	copyErr    error
}

func (h *orderSpyHost) CopyImageBytes(b []byte) error {
	h.events = append(h.events, "copy")
	h.copiedData = append([]byte(nil), b...)
	return h.copyErr
}

func (h *orderSpyHost) CloseSnip() {
	h.events = append(h.events, "close_snip")
}

func TestSnipCommitCopyCopiesBeforeClosingOverlay(t *testing.T) {
	mgr, err := project.NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	srv := New(web.FS, mgr)
	spy := &orderSpyHost{}
	srv.SetHost(spy)

	pngBytes := makeTinyPNG(t)
	srv.SetSnipSession(&SnipSession{
		Mode:   "region",
		Shot:   &capture.DesktopShot{PNG: pngBytes, Width: 16, Height: 16},
		Width:  16,
		Height: 16,
	})

	// 1. Copy error must return 500 without closing overlay or clearing session so user can retry.
	spy.copyErr = http.ErrAbortHandler
	body := `{"x":0,"y":0,"w":12,"h":12,"action":"copy"}`
	req := httptest.NewRequest(http.MethodPost, "/api/snip/commit", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.handleSnipCommit(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on copy error, got %d body=%s", rec.Code, rec.Body.String())
	}
	if len(spy.events) != 1 || spy.events[0] != "copy" {
		t.Fatalf("expected only [copy] when copy fails, got %v", spy.events)
	}

	// 2. Retry succeeds with annotatedPngBase64: copies annotated PNG before CloseSnip.
	spy.copyErr = nil
	spy.events = nil
	annotatedPNG := makeTinyPNG(t)
	copyPayload, _ := json.Marshal(map[string]any{
		"x":                  0,
		"y":                  0,
		"w":                  12,
		"h":                  12,
		"action":             "copy",
		"annotatedPngBase64": "data:image/png;base64," + base64.StdEncoding.EncodeToString(annotatedPNG),
	})
	req = httptest.NewRequest(http.MethodPost, "/api/snip/commit", bytes.NewReader(copyPayload))
	rec = httptest.NewRecorder()
	srv.handleSnipCommit(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on copy retry, got %d body=%s", rec.Code, rec.Body.String())
	}
	if len(spy.events) != 2 || spy.events[0] != "copy" || spy.events[1] != "close_snip" {
		t.Fatalf("expected [copy close_snip], got %v", spy.events)
	}
	if !bytes.Equal(spy.copiedData, annotatedPNG) {
		t.Fatalf("expected annotatedPngBase64 bytes copied verbatim")
	}

	// 3. Adding to project with quick overlay annotations preserves them as editable vector annotations.
	srv.SetSnipSession(&SnipSession{
		Mode:   "region",
		Shot:   &capture.DesktopShot{PNG: pngBytes, Width: 16, Height: 16},
		Width:  16,
		Height: 16,
	})
	addPayload, _ := json.Marshal(map[string]any{
		"x":      0,
		"y":      0,
		"w":      12,
		"h":      12,
		"title":  "QuickAnnotated",
		"action": "add",
		"annotations": []map[string]any{
			{
				"id":    "snip-a-1",
				"type":  "rect",
				"rect":  map[string]any{"x": 2, "y": 2, "w": 8, "h": 6},
				"color": "#C93B2B",
			},
		},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/snip/commit", bytes.NewReader(addPayload))
	rec = httptest.NewRecorder()
	srv.handleSnipCommit(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on annotated snip add, got %d body=%s", rec.Code, rec.Body.String())
	}
	items := mgr.Active().Items
	if len(items) == 0 {
		t.Fatalf("expected item added to project")
	}
	last := items[len(items)-1]
	if len(last.Doc.Annotations) != 1 || last.Doc.Annotations[0].Type != "rect" {
		t.Fatalf("expected 1 preserved vector annotation on added item, got %#v", last.Doc)
	}
}
