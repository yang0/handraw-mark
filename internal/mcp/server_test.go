package mcp

import (
	"context"
	"encoding/json"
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
	if len(tools) < 15 {
		t.Fatalf("expected at least 15 MCP tools, got %d", len(tools))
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
