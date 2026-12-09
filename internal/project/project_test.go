package project

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/yang0/handraw-mark/internal/schema"
)

func makePNG(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	return buf.Bytes()
}

func TestProjectLifecycleAndRoundTripImport(t *testing.T) {
	tmpDir := t.TempDir()
	mgr, err := NewManager(filepath.Join(tmpDir, "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	// Default project auto-created (defaults to en-US "My Project")
	act := mgr.Active()
	if act == nil || act.Name != "My Project" {
		t.Fatalf("expected default project My Project, got %+v", act)
	}

	// Create a named project
	p, err := mgr.CreateProject("手绘风客户端指南", "")
	if err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if p.Name != "手绘风客户端指南" {
		t.Fatalf("unexpected project name: %s", p.Name)
	}

	// Add a plain PNG
	raw1 := makePNG(t, 800, 500, color.RGBA{240, 235, 225, 255})
	it1, err := mgr.AddImageBytes("首页", raw1, schema.SourceMeta{Kind: "web"}, nil, nil)
	if err != nil {
		t.Fatalf("AddImageBytes #1: %v", err)
	}

	// Add a round-trip PNG containing an embedded callout annotation
	doc2 := &schema.Document{
		Canvas: schema.CanvasSpec{Width: 600, Height: 400},
		Annotations: []schema.Annotation{
			{ID: "a1", Type: "text", Label: &schema.LabelSpec{Text: "点这里登录", X: 50, Y: 60}},
		},
	}
	raw2 := makePNG(t, 600, 400, color.RGBA{255, 250, 240, 255})
	marked2, err := schema.EmbedPNG(raw2, doc2, raw2)
	if err != nil {
		t.Fatalf("EmbedPNG: %v", err)
	}
	it2, err := mgr.AddImageBytes("登录页", marked2, schema.SourceMeta{Kind: "image"}, nil, nil)
	if err != nil {
		t.Fatalf("AddImageBytes #2: %v", err)
	}
	if len(it2.Doc.Annotations) != 1 || it2.Doc.Annotations[0].Label.Text != "点这里登录" {
		t.Fatalf("expected embedded annotation to survive import, got %+v", it2.Doc.Annotations)
	}
	if it2.BoardX <= it1.BoardX {
		t.Fatalf("expected second item to auto-place to the right of first item: it1.X=%.0f it2.X=%.0f", it1.BoardX, it2.BoardX)
	}

	// Add and update a sticky Note on the project board
	n, err := mgr.AddNote(ProjectNote{Title: "待办", Text: "补充导出步骤截图", X: 120, Y: 640, Color: "yellow"})
	if err != nil {
		t.Fatalf("AddNote: %v", err)
	}
	n.Text = "已完成 2 张，还差设置页"
	if _, err := mgr.UpdateNote(*n); err != nil {
		t.Fatalf("UpdateNote: %v", err)
	}

	// Crop and scale item 1, and add a rich table with tags & links
	if _, err := mgr.UpdateItemScale(it1.ID, 0.75); err != nil {
		t.Fatalf("UpdateItemScale: %v", err)
	}
	cropped, err := mgr.CropItem(it1.ID, 40, 30, 400, 260)
	if err != nil {
		t.Fatalf("CropItem: %v", err)
	}
	if cropped.Doc.Canvas.Width != 400 || cropped.Doc.Canvas.Height != 260 || cropped.OrigAssetFile == "" {
		t.Fatalf("unexpected cropped item: %+v", cropped)
	}

	tbl, err := mgr.AddTable(ProjectTable{Title: "功能验收表", X: 100, Y: 900})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	if len(tbl.Columns) == 0 || len(tbl.Rows) == 0 {
		t.Fatalf("expected default table cols/rows, got %+v", tbl)
	}

	// Verify project.hmark.json exists and reloads cleanly
	if _, err := os.Stat(filepath.Join(p.Dir, ProjectManifestName)); err != nil {
		t.Fatalf("manifest missing: %v", err)
	}

	mgr2, err := NewManager(filepath.Join(tmpDir, "projects"))
	if err != nil {
		t.Fatalf("reload NewManager: %v", err)
	}
	reloaded := mgr2.Active()
	if reloaded.ID != p.ID || len(reloaded.Items) != 2 || len(reloaded.Notes) != 1 || len(reloaded.Tables) != 1 || reloaded.Notes[0].Text != "已完成 2 张，还差设置页" {
		t.Fatalf("expected reloaded active project with 2 items, 1 note, 1 table, got %+v", reloaded)
	}

	// Test v0.5.0 batch layering, grouping, table scaling, duplication & drag-into-table-cell
	zTop := 42
	grp := "grp-demo"
	tblScale := 1.25
	updated, err := mgr2.ApplyBoardBatch([]BoardObjectPatch{
		{Kind: "item", ID: it1.ID, ZIndex: &zTop, GroupID: &grp},
		{Kind: "note", ID: n.ID, GroupID: &grp},
		{Kind: "table", ID: tbl.ID, Scale: &tblScale},
	})
	if err != nil {
		t.Fatalf("ApplyBoardBatch: %v", err)
	}
	if updated.Items[0].ZIndex != 42 || updated.Items[0].GroupID != grp || updated.Notes[0].GroupID != grp || updated.Tables[0].Scale != 1.25 {
		t.Fatalf("unexpected batch result: item=%+v note=%+v table=%+v", updated.Items[0], updated.Notes[0], updated.Tables[0])
	}

	// Duplicate a note
	dupProj, newNoteID, err := mgr2.DuplicateBoardObject("note", n.ID)
	if err != nil || newNoteID == "" || len(dupProj.Notes) != 2 {
		t.Fatalf("DuplicateBoardObject note failed: err=%v id=%s len=%d", err, newNoteID, len(dupProj.Notes))
	}

	// Drop canvas image into table cell (moving it in) and then extract back to canvas
	afterDropImg, err := mgr2.DropElementIntoTableCell("item", it2.ID, tbl.ID, "r1", "c2", false)
	if err != nil {
		t.Fatalf("DropElementIntoTableCell item: %v", err)
	}
	if len(afterDropImg.Items) != 1 || afterDropImg.Tables[0].Rows[0].Cells["c2"].ImageAsset == "" {
		t.Fatalf("expected item moved into table cell, got items=%d cell=%+v", len(afterDropImg.Items), afterDropImg.Tables[0].Rows[0].Cells["c2"])
	}

	// Drop sticky note into table cell
	afterDropNote, err := mgr2.DropElementIntoTableCell("note", newNoteID, tbl.ID, "r2", "c3", false)
	if err != nil {
		t.Fatalf("DropElementIntoTableCell note: %v", err)
	}
	if len(afterDropNote.Notes) != 1 || afterDropNote.Tables[0].Rows[1].Cells["c3"].BgColor != "yellow" {
		t.Fatalf("expected note moved into table cell with yellow tint, got notes=%d cell=%+v", len(afterDropNote.Notes), afterDropNote.Tables[0].Rows[1].Cells["c3"])
	}

	// Extract cell image back onto board
	afterExtract, extractedItem, err := mgr2.ExtractCellImageToBoard(tbl.ID, "r1", "c2")
	if err != nil || extractedItem == nil || len(afterExtract.Items) != 2 {
		t.Fatalf("ExtractCellImageToBoard failed: err=%v item=%+v", err, extractedItem)
	}

	// Add blank page inserted right after the first item
	firstID := afterExtract.Items[0].ID
	blankItem, err := mgr2.AddBlankPage("草稿白板", 1280, 800, "#FFFDF9", nil, firstID)
	if err != nil {
		t.Fatalf("AddBlankPage: %v", err)
	}
	if blankItem.Doc.Source.Kind != "blank" || blankItem.Doc.Canvas.Width != 1280 || blankItem.Doc.Canvas.Height != 800 {
		t.Fatalf("unexpected blank item metadata: %+v", blankItem)
	}
	actAfterBlank := mgr2.Active()
	if len(actAfterBlank.Items) != 3 || actAfterBlank.Items[1].ID != blankItem.ID {
		t.Fatalf("expected blank page inserted right after first item, got order: %+v", actAfterBlank.Items)
	}
}
