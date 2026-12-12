package project

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yang0/handraw-mark/internal/schema"
)

func makeSamplePNGBytes(t *testing.T) []byte {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, 32, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 32; x++ {
			im.SetRGBA(x, y, color.RGBA{220, 90, 50, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeSampleGIFBytes(t *testing.T) []byte {
	t.Helper()
	pal := color.Palette{color.RGBA{240, 40, 40, 255}, color.RGBA{40, 120, 240, 255}}
	f0 := image.NewPaletted(image.Rect(0, 0, 20, 20), pal)
	f1 := image.NewPaletted(image.Rect(0, 0, 20, 20), pal)
	for i := range f1.Pix {
		f1.Pix[i] = 1
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, &gif.GIF{
		Image: []*image.Paletted{f0, f1},
		Delay: []int{10, 10},
	}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestTransferFromProjectCopyAndCut(t *testing.T) {
	mgr, err := NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	projA, err := mgr.CreateProject("项目A", "")
	if err != nil {
		t.Fatalf("CreateProject A: %v", err)
	}
	itemPNG, err := mgr.AddImageBytes("卡片PNG", makeSamplePNGBytes(t), schema.SourceMeta{Kind: "snip"}, &schema.Point{X: 100, Y: 200}, nil)
	if err != nil {
		t.Fatalf("AddImageBytes png: %v", err)
	}
	// Attach an annotation to ensure vector docs migrate intact
	doc := itemPNG.Doc
	doc.Annotations = []schema.Annotation{{ID: "a1", Type: "badge", Color: "#C93B2B", Number: 1}}
	if _, err := mgr.UpdateItemDoc(itemPNG.ID, doc); err != nil {
		t.Fatalf("UpdateItemDoc: %v", err)
	}
	itemGIF, err := mgr.AddImageBytes("卡片GIF", makeSampleGIFBytes(t), schema.SourceMeta{Kind: "gif"}, &schema.Point{X: 300, Y: 260}, nil)
	if err != nil {
		t.Fatalf("AddImageBytes gif: %v", err)
	}
	noteA, err := mgr.AddNote(ProjectNote{Title: "备注", Text: "跨项目便签", X: 140, Y: 420, Width: 300, Height: 200})
	if err != nil {
		t.Fatalf("AddNote: %v", err)
	}

	// Create Project B and switch to it
	projB, err := mgr.CreateProject("项目B", "")
	if err != nil {
		t.Fatalf("CreateProject B: %v", err)
	}
	if mgr.Active().ID != projB.ID {
		t.Fatalf("expected active project B")
	}

	// 1. Copy 2 items + 1 note from Project A -> Project B at dropPos (500, 300)
	resCopy, err := mgr.TransferFromProject(TransferRequest{
		SourceProjectID:  projA.ID,
		SourceProjectDir: projA.Dir,
		ItemIDs:          []string{itemPNG.ID, itemGIF.ID},
		NoteIDs:          []string{noteA.ID},
		Mode:             "copy",
		DropPos:          &schema.Point{X: 500, Y: 300},
	})
	if err != nil {
		t.Fatalf("TransferFromProject copy failed: %v", err)
	}
	if resCopy.Count != 3 || len(resCopy.AddedItemIDs) != 2 || len(resCopy.AddedNoteIDs) != 1 || resCopy.Moved {
		t.Fatalf("unexpected copy result: %+v", resCopy)
	}
	// Verify relative positions preserved & GIF asset preserved verbatim as .gif with 2 frames
	bItems := resCopy.Project.Items
	if len(bItems) != 2 || bItems[0].Title != "卡片PNG" || bItems[1].Title != "卡片GIF" {
		t.Fatalf("unexpected items in B: %+v", bItems)
	}
	if len(bItems[0].Doc.Annotations) != 1 || bItems[0].Doc.Annotations[0].ID != "a1" {
		t.Fatalf("expected annotations copied intact, got %+v", bItems[0].Doc.Annotations)
	}
	if bItems[1].BoardX-bItems[0].BoardX != 200 || bItems[1].BoardY-bItems[0].BoardY != 60 {
		t.Fatalf("relative board spacing not preserved: item0=(%.0f,%.0f) item1=(%.0f,%.0f)", bItems[0].BoardX, bItems[0].BoardY, bItems[1].BoardX, bItems[1].BoardY)
	}
	if !strings.HasSuffix(strings.ToLower(bItems[1].AssetFile), ".gif") {
		t.Fatalf("expected .gif asset preserved, got %q", bItems[1].AssetFile)
	}
	gifBytes, err := os.ReadFile(filepath.Join(projB.Dir, filepath.FromSlash(bItems[1].AssetFile)))
	if err != nil {
		t.Fatalf("read copied gif: %v", err)
	}
	dec, err := gif.DecodeAll(bytes.NewReader(gifBytes))
	if err != nil || len(dec.Image) != 2 {
		t.Fatalf("expected 2-frame animated gif in destination, err=%v frames=%d", err, len(dec.Image))
	}

	// Verify Project A still untouched after copy
	reloadedA, err := loadProjectFromDir(projA.Dir)
	if err != nil || len(reloadedA.Items) != 2 || len(reloadedA.Notes) != 1 {
		t.Fatalf("source project A should be untouched after copy: err=%v items=%d notes=%d", err, len(reloadedA.Items), len(reloadedA.Notes))
	}

	// 2. Cut itemGIF + noteA from Project A -> Project B inserted right after bItems[0]
	resCut, err := mgr.TransferFromProject(TransferRequest{
		SourceProjectID:  projA.ID,
		SourceProjectDir: projA.Dir,
		ItemIDs:          []string{itemGIF.ID},
		NoteIDs:          []string{noteA.ID},
		Mode:             "cut",
		AfterItemID:      bItems[0].ID,
	})
	if err != nil {
		t.Fatalf("TransferFromProject cut failed: %v", err)
	}
	if !resCut.Moved || resCut.Count != 2 {
		t.Fatalf("unexpected cut result: %+v", resCut)
	}
	// Inserted at index 1 (right after bItems[0])
	if len(resCut.Project.Items) != 3 || resCut.Project.Items[1].ID != resCut.AddedItemIDs[0] {
		t.Fatalf("expected cut item inserted at index 1 after %s, got order %+v", bItems[0].ID, resCut.Project.Items)
	}
	// Verify Project A now has itemGIF & noteA removed
	reloadedA, err = loadProjectFromDir(projA.Dir)
	if err != nil || len(reloadedA.Items) != 1 || reloadedA.Items[0].ID != itemPNG.ID || len(reloadedA.Notes) != 0 {
		t.Fatalf("expected itemGIF and noteA removed from A after cut: err=%v items=%+v notes=%d", err, reloadedA.Items, len(reloadedA.Notes))
	}
}
