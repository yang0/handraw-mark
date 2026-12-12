package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/gif"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/yang0/handraw-mark/internal/project"
	"github.com/yang0/handraw-mark/web"
)

func TestMCPInitializeAndTools(t *testing.T) {
	mgr, err := project.NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	srv := NewServer("0.9.4", web.FS, mgr)

	initResp := srv.Handle(context.Background(), rpcRequest{JSONRPC: "2.0", ID: 1, Method: "initialize"})
	if initResp == nil || initResp.Error != nil {
		t.Fatalf("initialize failed: %+v", initResp)
	}

	listResp := srv.Handle(context.Background(), rpcRequest{JSONRPC: "2.0", ID: 2, Method: "tools/list"})
	if listResp == nil || listResp.Error != nil {
		t.Fatalf("tools/list failed: %+v", listResp)
	}
	listMap := listResp.Result.(map[string]any)
	tools := listMap["tools"].([]map[string]any)
	if len(tools) < 21 {
		t.Fatalf("expected at least 21 MCP tools, got %d", len(tools))
	}
	toolNames := make(map[string]bool, len(tools))
	for _, tl := range tools {
		if n, ok := tl["name"].(string); ok {
			toolNames[n] = true
		}
	}
	for _, want := range []string{"add_blank_page", "add_media_file", "transfer_cards", "get_gif_info", "edit_gif_timeline", "export_media"} {
		if !toolNames[want] {
			t.Fatalf("expected MCP tool %q in tools/list", want)
		}
	}

	// Test calling add_note & add_table via MCP tools/call
	noteParams, _ := json.Marshal(map[string]any{
		"name":      "add_note",
		"arguments": map[string]any{"title": "AI 笔记", "text": "由 MCP 自动写入", "color": "blue"},
	})
	noteResp := srv.Handle(context.Background(), rpcRequest{JSONRPC: "2.0", ID: 3, Method: "tools/call", Params: noteParams})
	if noteResp == nil || noteResp.Error != nil {
		t.Fatalf("add_note MCP call failed: %+v", noteResp)
	}

	tblParams, _ := json.Marshal(map[string]any{
		"name":      "add_table",
		"arguments": map[string]any{"title": "AI 整理表", "headerTint": "blue"},
	})
	tblResp := srv.Handle(context.Background(), rpcRequest{JSONRPC: "2.0", ID: 4, Method: "tools/call", Params: tblParams})
	if tblResp == nil || tblResp.Error != nil {
		t.Fatalf("add_table MCP call failed: %+v", tblResp)
	}

	act := mgr.Active()
	if len(act.Notes) != 1 || len(act.Tables) != 1 {
		t.Fatalf("expected 1 note and 1 table from MCP calls, got notes=%d tables=%d", len(act.Notes), len(act.Tables))
	}
}

func TestMCPSequenceAnnotateExportAndDelete(t *testing.T) {
	const htmlPage = `<!doctype html>
<html>
<head><meta charset="utf-8"><title>漫画工坊</title></head>
<body style="font-family:sans-serif;padding:40px;background:#faf7f0">
  <button id="btn-economy" style="float:right">¥9.99 · 积分</button>
  <h1>漫画推文</h1>
  <textarea id="story-input" placeholder="输入剧情" style="width:420px;height:70px"></textarea><br>
  <button id="btn-next" style="margin-top:16px;padding:8px 18px">进入工作台</button>
  <p id="status-msg"></p>
  <script>
    document.getElementById('btn-next').addEventListener('click', () => {
      document.getElementById('status-msg').textContent = '工作台已就绪：' + document.getElementById('story-input').value;
    });
  </script>
</body>
</html>`

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(htmlPage))
	}))
	defer ts.Close()

	tmpDir := t.TempDir()
	mgr, err := project.NewManager(filepath.Join(tmpDir, "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	srv := NewServer("0.9.4", web.FS, mgr)

	// 1. Test capture_sequence with box:, css:, redact:, @bottom
	seqOutDir := filepath.Join(tmpDir, "seq")
	seqArgs, _ := json.Marshal(map[string]any{
		"url":    ts.URL,
		"outDir": seqOutDir,
		"frame":  "paper",
		"width":  1000,
		"height": 640,
		"waitMs": 200,
		"steps": []map[string]any{
			{
				"type":  "snap",
				"name":  "01-home",
				"title": "第一步 首页",
				"marks": []string{
					"redact:css:#btn-economy:blur",
					"css:#story-input:写剧情 @bottom @blue @step=1",
				},
			},
			{"type": "fill", "target": "css:#story-input", "value": "橘猫四格漫画", "waitMs": 150},
			{"type": "click", "target": "进入工作台", "waitMs": 200},
			{
				"type":  "snap",
				"name":  "02-ready",
				"title": "第二步 工作台",
				"marks": []string{"box:40,120,200,50:手工框选说明 @right"},
			},
		},
	})
	res, isErr := srv.callTool(context.Background(), "capture_sequence", seqArgs)
	if isErr {
		t.Fatalf("capture_sequence returned error: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(seqOutDir, "01-home.png")); err != nil {
		t.Fatalf("expected 01-home.png: %v", err)
	}
	if _, err := os.Stat(filepath.Join(seqOutDir, "02-ready.png")); err != nil {
		t.Fatalf("expected 02-ready.png: %v", err)
	}

	act := mgr.Active()
	if len(act.Items) != 2 {
		t.Fatalf("expected 2 project items, got %d", len(act.Items))
	}
	firstItemID := act.Items[0].ID
	if len(act.Items[0].Doc.Annotations) != 2 {
		t.Fatalf("expected 2 annotations on first item (redact + css callout), got %d", len(act.Items[0].Doc.Annotations))
	}
	if len(act.Items[1].Doc.Annotations) != 1 {
		t.Fatalf("expected 1 box annotation on second item, got %d", len(act.Items[1].Doc.Annotations))
	}

	// 2. Test annotate_item in-place update (item count stays 2, annotations replaced)
	annArgs, _ := json.Marshal(map[string]any{
		"itemId":    firstItemID,
		"itemTitle": "第一步 首页（已更新）",
		"marks":     []string{"box:50,50,180,40:原地更新的标注 @bottom"},
	})
	annRes, isErr := srv.callTool(context.Background(), "annotate_item", annArgs)
	if isErr {
		t.Fatalf("annotate_item returned error: %+v", annRes)
	}
	act = mgr.Active()
	if len(act.Items) != 2 {
		t.Fatalf("annotate_item should update in-place, got %d items", len(act.Items))
	}
	if act.Items[0].Title != "第一步 首页（已更新）" || len(act.Items[0].Doc.Annotations) != 1 {
		t.Fatalf("unexpected updated item: title=%q anns=%d", act.Items[0].Title, len(act.Items[0].Doc.Annotations))
	}

	// 3. Test export_project batch PNG export
	expDir := filepath.Join(tmpDir, "exported")
	expArgs, _ := json.Marshal(map[string]any{
		"outDir": expDir,
		"prefix": "ep01_",
	})
	expRes, isErr := srv.callTool(context.Background(), "export_project", expArgs)
	if isErr {
		t.Fatalf("export_project returned error: %+v", expRes)
	}
	entries, err := os.ReadDir(expDir)
	if err != nil || len(entries) != 2 {
		t.Fatalf("expected 2 exported slides in %s, got %d (err=%v)", expDir, len(entries), err)
	}

	// 4. Test delete_item
	delArgs, _ := json.Marshal(map[string]any{"itemId": firstItemID})
	delRes, isErr := srv.callTool(context.Background(), "delete_item", delArgs)
	if isErr {
		t.Fatalf("delete_item returned error: %+v", delRes)
	}
	if len(mgr.Active().Items) != 1 {
		t.Fatalf("expected 1 item after delete_item, got %d", len(mgr.Active().Items))
	}
}

func makeSampleAnimatedGIF(t *testing.T, w, h, frames int) []byte {
	t.Helper()
	pal := color.Palette{
		color.RGBA{R: 250, G: 247, B: 240, A: 255},
		color.RGBA{R: 201, G: 59, B: 43, A: 255},
		color.RGBA{R: 43, G: 108, B: 176, A: 255},
		color.RGBA{R: 30, G: 27, B: 24, A: 255},
	}
	g := &gif.GIF{LoopCount: 0}
	for f := 0; f < frames; f++ {
		img := image.NewPaletted(image.Rect(0, 0, w, h), pal)
		barX := 20 + f*18
		for y := 60; y < 120; y++ {
			for x := barX; x < barX+40 && x < w; x++ {
				img.SetColorIndex(x, y, uint8(1+(f%2)))
			}
		}
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, 10) // 100ms per frame
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatalf("gif.EncodeAll: %v", err)
	}
	return buf.Bytes()
}

func TestMCPTransferCardsAndBlankPage(t *testing.T) {
	tmpDir := t.TempDir()
	mgr, err := project.NewManager(filepath.Join(tmpDir, "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	srv := NewServer("1.1.5", web.FS, mgr)

	srcProj := mgr.Active()

	// Create a blank page and a note in source project via MCP
	blankArgs, _ := json.Marshal(map[string]any{
		"title":   "封面空白页",
		"width":   800,
		"height":  500,
		"bgColor": "#FFFDF9",
	})
	blankRes, isErr := srv.callTool(context.Background(), "add_blank_page", blankArgs)
	if isErr {
		t.Fatalf("add_blank_page failed: %+v", blankRes)
	}
	noteArgs, _ := json.Marshal(map[string]any{"title": "要点便签", "text": "迁移测试"})
	if res, isErr := srv.callTool(context.Background(), "add_note", noteArgs); isErr {
		t.Fatalf("add_note failed: %+v", res)
	}

	srcProj = mgr.Active()
	if len(srcProj.Items) != 1 || len(srcProj.Notes) != 1 {
		t.Fatalf("expected 1 item + 1 note in source project, got %d items, %d notes", len(srcProj.Items), len(srcProj.Notes))
	}
	srcItemID := srcProj.Items[0].ID
	srcNoteID := srcProj.Notes[0].ID
	srcProjID := srcProj.ID

	// Create and switch to destination project
	createArgs, _ := json.Marshal(map[string]any{"name": "目标项目"})
	if res, isErr := srv.callTool(context.Background(), "create_project", createArgs); isErr {
		t.Fatalf("create_project failed: %+v", res)
	}

	// Copy item + note from source project to active destination project
	copyArgs, _ := json.Marshal(map[string]any{
		"sourceProjectId": srcProjID,
		"itemIds":         []string{srcItemID},
		"noteIds":         []string{srcNoteID},
		"mode":            "copy",
		"dropPos":         map[string]any{"x": 240, "y": 180},
	})
	copyRes, isErr := srv.callTool(context.Background(), "transfer_cards", copyArgs)
	if isErr {
		t.Fatalf("transfer_cards copy failed: %+v", copyRes)
	}
	cm := copyRes.(map[string]any)
	if cm["count"].(int) != 2 || cm["moved"].(bool) {
		t.Fatalf("unexpected copy result: %+v", cm)
	}
	if len(mgr.Active().Items) != 1 || len(mgr.Active().Notes) != 1 {
		t.Fatalf("expected 1 item + 1 note copied into dest project")
	}

	// Cut item from source project -> source should have 0 items afterward
	cutArgs, _ := json.Marshal(map[string]any{
		"sourceProjectId": srcProjID,
		"itemIds":         []string{srcItemID},
		"mode":            "cut",
	})
	cutRes, isErr := srv.callTool(context.Background(), "transfer_cards", cutArgs)
	if isErr {
		t.Fatalf("transfer_cards cut failed: %+v", cutRes)
	}
	cutM := cutRes.(map[string]any)
	if cutM["count"].(int) != 1 || !cutM["moved"].(bool) {
		t.Fatalf("unexpected cut result: %+v", cutM)
	}
	if len(mgr.Active().Items) != 2 {
		t.Fatalf("expected 2 items in dest project after cut, got %d", len(mgr.Active().Items))
	}

	// Switch back to source and confirm item was removed while note stayed
	swArgs, _ := json.Marshal(map[string]any{"idOrPath": srcProjID})
	if res, isErr := srv.callTool(context.Background(), "switch_project", swArgs); isErr {
		t.Fatalf("switch_project failed: %+v", res)
	}
	if len(mgr.Active().Items) != 0 || len(mgr.Active().Notes) != 1 {
		t.Fatalf("expected 0 items and 1 note left in source project, got %d items %d notes", len(mgr.Active().Items), len(mgr.Active().Notes))
	}
}

func TestMCPGIFTimelineAndExportMedia(t *testing.T) {
	tmpDir := t.TempDir()
	mgr, err := project.NewManager(filepath.Join(tmpDir, "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	srv := NewServer("1.1.5", web.FS, mgr)

	gifPath := filepath.Join(tmpDir, "demo.gif")
	if err := os.WriteFile(gifPath, makeSampleAnimatedGIF(t, 320, 200, 12), 0o644); err != nil {
		t.Fatalf("write sample gif: %v", err)
	}

	// 1. Import GIF via add_media_file
	addArgs, _ := json.Marshal(map[string]any{"filePath": gifPath, "title": "录屏演示"})
	addRes, isErr := srv.callTool(context.Background(), "add_media_file", addArgs)
	if isErr {
		t.Fatalf("add_media_file failed: %+v", addRes)
	}
	addMap := addRes.(map[string]any)
	if !addMap["isGif"].(bool) {
		t.Fatalf("expected isGif=true")
	}
	itemID := mgr.Active().Items[0].ID

	// 2. Inspect GIF via get_gif_info
	infoArgs, _ := json.Marshal(map[string]any{"itemId": itemID})
	infoRes, isErr := srv.callTool(context.Background(), "get_gif_info", infoArgs)
	if isErr {
		t.Fatalf("get_gif_info failed: %+v", infoRes)
	}
	infoMap := infoRes.(map[string]any)
	if infoMap["frameCount"].(int) != 12 || infoMap["width"].(int) != 320 || infoMap["height"].(int) != 200 {
		t.Fatalf("unexpected gif info: %+v", infoMap)
	}

	// 3. Add two segmented annotations via annotate_item (with startFrame / endFrame)
	ann1Args, _ := json.Marshal(map[string]any{
		"itemId":     itemID,
		"marks":      []string{"box:20,40,120,50:前半段重点 @bottom"},
		"startFrame": 1,
		"endFrame":   5,
	})
	ann1Res, isErr := srv.callTool(context.Background(), "annotate_item", ann1Args)
	if isErr {
		t.Fatalf("annotate_item #1 failed: %+v", ann1Res)
	}
	ann1IDs := ann1Res.(map[string]any)["annotationIds"].([]string)
	if len(ann1IDs) != 1 {
		t.Fatalf("expected 1 annotation id, got %v", ann1IDs)
	}

	ann2Args, _ := json.Marshal(map[string]any{
		"itemId":       itemID,
		"replaceMarks": false,
		"marks":        []string{"box:140,60,120,50:后半段收尾 @top @blue"},
		"startFrame":   6,
		"endFrame":     10,
	})
	ann2Res, isErr := srv.callTool(context.Background(), "annotate_item", ann2Args)
	if isErr {
		t.Fatalf("annotate_item #2 failed: %+v", ann2Res)
	}
	ann2IDs := ann2Res.(map[string]any)["annotationIds"].([]string)
	if len(ann2IDs) != 2 {
		t.Fatalf("expected 2 total annotations, got %v", ann2IDs)
	}

	// 4. Trim + speed + update annotation timing via edit_gif_timeline
	tlArgs, _ := json.Marshal(map[string]any{
		"itemId":    itemID,
		"trimStart": 2,
		"trimEnd":   9,
		"speed":     2.0,
		"annotationTimings": []map[string]any{
			{"annotationId": ann1IDs[0], "fullClip": true},
		},
	})
	tlRes, isErr := srv.callTool(context.Background(), "edit_gif_timeline", tlArgs)
	if isErr {
		t.Fatalf("edit_gif_timeline failed: %+v", tlRes)
	}
	tlMap := tlRes.(map[string]any)
	if tlMap["updatedAnnotations"].(int) != 1 {
		t.Fatalf("expected 1 updated annotation timing, got %+v", tlMap)
	}

	// Verify updated info reflects trim [2..9] and speed 2.0
	infoRes2, isErr := srv.callTool(context.Background(), "get_gif_info", infoArgs)
	if isErr {
		t.Fatalf("get_gif_info #2 failed: %+v", infoRes2)
	}
	infoMap2 := infoRes2.(map[string]any)
	if infoMap2["effectiveTrimStart"].(int) != 2 || infoMap2["effectiveTrimEnd"].(int) != 9 || infoMap2["effectiveSpeed"].(float64) != 2.0 {
		t.Fatalf("unexpected edited gif info: %+v", infoMap2)
	}

	// 5. Export animated GIF via export_media
	gifOut := filepath.Join(tmpDir, "exported.gif")
	expGIFArgs, _ := json.Marshal(map[string]any{
		"itemId":  itemID,
		"format":  "gif",
		"outPath": gifOut,
	})
	expGIFRes, isErr := srv.callTool(context.Background(), "export_media", expGIFArgs)
	if isErr {
		t.Fatalf("export_media gif failed: %+v", expGIFRes)
	}
	gifBytes, err := os.ReadFile(gifOut)
	if err != nil {
		t.Fatalf("read exported gif: %v", err)
	}
	decGIF, err := gif.DecodeAll(bytes.NewReader(gifBytes))
	if err != nil {
		t.Fatalf("decode exported gif: %v", err)
	}
	if len(decGIF.Image) == 0 || len(decGIF.Image) > 8 {
		t.Fatalf("expected 1..8 trimmed frames in exported GIF, got %d", len(decGIF.Image))
	}

	// 6. Export MP4 video via export_media
	mp4Out := filepath.Join(tmpDir, "exported.mp4")
	expMP4Args, _ := json.Marshal(map[string]any{
		"itemId":  itemID,
		"format":  "mp4",
		"outPath": mp4Out,
	})
	expMP4Res, isErr := srv.callTool(context.Background(), "export_media", expMP4Args)
	if isErr {
		t.Fatalf("export_media mp4 failed: %+v", expMP4Res)
	}
	mp4Bytes, err := os.ReadFile(mp4Out)
	if err != nil {
		t.Fatalf("read exported mp4: %v", err)
	}
	if len(mp4Bytes) < 100 || string(mp4Bytes[4:8]) != "ftyp" {
		t.Fatalf("exported mp4 does not start with valid ISO BMFF ftyp header (len=%d)", len(mp4Bytes))
	}
	t.Logf("MCP export_media verified: gif=%d bytes (%d frames), mp4=%d bytes (encoder=%v)",
		len(gifBytes), len(decGIF.Image), len(mp4Bytes), expMP4Res.(map[string]any)["encoder"])
}
