package project

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yang0/handraw-mark/internal/schema"
)

// TransferRequest copies or moves one or more board cards (image/GIF items, notes, tables)
// from a source project (or the same project) into the currently active project.
type TransferRequest struct {
	SourceProjectID  string        `json:"sourceProjectId"`
	SourceProjectDir string        `json:"sourceProjectDir,omitempty"`
	ItemIDs          []string      `json:"itemIds,omitempty"`
	NoteIDs          []string      `json:"noteIds,omitempty"`
	TableIDs         []string      `json:"tableIds,omitempty"`
	Mode             string        `json:"mode"` // "copy" | "cut"
	DropPos          *schema.Point `json:"dropPos,omitempty"`
	AfterItemID      string        `json:"afterItemId,omitempty"`
}

// TransferResult describes the newly pasted objects in the active project.
type TransferResult struct {
	Project       *Project `json:"project"`
	AddedItemIDs  []string `json:"addedItemIds"`
	AddedNoteIDs  []string `json:"addedNoteIds"`
	AddedTableIDs []string `json:"addedTableIds"`
	Moved         bool     `json:"moved"`
	Count         int      `json:"count"`
}

func transferRandHex(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func uniqueTransferID(prefix string, used map[string]bool) string {
	for i := 0; i < 64; i++ {
		cand := fmt.Sprintf("%s-%s", prefix, transferRandHex(4))
		if !used[cand] {
			used[cand] = true
			return cand
		}
	}
	cand := fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
	used[cand] = true
	return cand
}

func copyAssetFile(srcAbs, dstAbs string) error {
	data, err := os.ReadFile(srcAbs)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dstAbs), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dstAbs, data, 0o644)
}

func deepCloneJSON[T any](in T) (T, error) {
	var out T
	raw, err := json.Marshal(in)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, err
	}
	return out, nil
}

// TransferFromProject copies or moves selected items, notes, and tables from a source project
// into the currently active project, preserving raw PNG/GIF assets, vector annotations,
// table cell images, relative board coordinates, and slide order.
func (m *Manager) TransferFromProject(req TransferRequest) (*TransferResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}

	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode != "cut" {
		mode = "copy"
	}

	wantItems := make(map[string]bool, len(req.ItemIDs))
	for _, id := range req.ItemIDs {
		if id = strings.TrimSpace(id); id != "" {
			wantItems[id] = true
		}
	}
	wantNotes := make(map[string]bool, len(req.NoteIDs))
	for _, id := range req.NoteIDs {
		if id = strings.TrimSpace(id); id != "" {
			wantNotes[id] = true
		}
	}
	wantTables := make(map[string]bool, len(req.TableIDs))
	for _, id := range req.TableIDs {
		if id = strings.TrimSpace(id); id != "" {
			wantTables[id] = true
		}
	}
	if len(wantItems) == 0 && len(wantNotes) == 0 && len(wantTables) == 0 {
		return nil, errors.New("未选择要粘贴的卡片")
	}

	// Resolve source project (same project or external project by ID / Dir).
	sameProject := false
	var src *Project
	if (req.SourceProjectID != "" && req.SourceProjectID == m.active.ID) ||
		(req.SourceProjectDir != "" && strings.EqualFold(filepath.Clean(req.SourceProjectDir), filepath.Clean(m.active.Dir))) ||
		(req.SourceProjectID == "" && req.SourceProjectDir == "") {
		sameProject = true
		src = m.active
	} else {
		var err error
		if req.SourceProjectID != "" {
			src, err = m.findAndLoadLocked(req.SourceProjectID)
		}
		if (src == nil || err != nil) && strings.TrimSpace(req.SourceProjectDir) != "" {
			src, err = loadProjectFromDir(req.SourceProjectDir)
		}
		if src == nil || err != nil {
			return nil, errors.New("源项目不存在或无法读取")
		}
	}

	// Collect matched objects in source order so slide sequence stays intact.
	var srcItems []ProjectItem
	for _, it := range src.Items {
		if wantItems[it.ID] {
			srcItems = append(srcItems, it)
		}
	}
	var srcNotes []ProjectNote
	for _, n := range src.Notes {
		if wantNotes[n.ID] {
			srcNotes = append(srcNotes, n)
		}
	}
	var srcTables []ProjectTable
	for _, t := range src.Tables {
		if wantTables[t.ID] {
			srcTables = append(srcTables, t)
		}
	}
	totalMatched := len(srcItems) + len(srcNotes) + len(srcTables)
	if totalMatched == 0 {
		return nil, errors.New("源项目中已找不到所选卡片")
	}

	// Compute source group origin (minX, minY) so relative board spacing is preserved.
	minX, minY := math.MaxFloat64, math.MaxFloat64
	for _, it := range srcItems {
		if it.BoardX < minX {
			minX = it.BoardX
		}
		if it.BoardY < minY {
			minY = it.BoardY
		}
	}
	for _, n := range srcNotes {
		if n.X < minX {
			minX = n.X
		}
		if n.Y < minY {
			minY = n.Y
		}
	}
	for _, t := range srcTables {
		if t.X < minX {
			minX = t.X
		}
		if t.Y < minY {
			minY = t.Y
		}
	}
	if minX == math.MaxFloat64 {
		minX, minY = 0, 0
	}

	// Determine destination delta (dx, dy) & max existing Z-index.
	maxZ := 0
	maxRight := 0.0
	hasExisting := false
	for _, it := range m.active.Items {
		hasExisting = true
		if it.ZIndex > maxZ {
			maxZ = it.ZIndex
		}
		sc := it.BoardScale
		if sc <= 0 {
			sc = 1
		}
		w := float64(it.Doc.Canvas.Width)
		if w <= 0 {
			w = 800
		}
		if r := it.BoardX + w*sc; r > maxRight {
			maxRight = r
		}
	}
	for _, n := range m.active.Notes {
		hasExisting = true
		if n.ZIndex > maxZ {
			maxZ = n.ZIndex
		}
		w := n.Width
		if w <= 0 {
			w = 340
		}
		if r := n.X + w; r > maxRight {
			maxRight = r
		}
	}
	for _, t := range m.active.Tables {
		hasExisting = true
		if t.ZIndex > maxZ {
			maxZ = t.ZIndex
		}
		sc := t.Scale
		if sc <= 0 {
			sc = 1
		}
		w := t.Width
		if w <= 0 {
			w = 960
		}
		if r := t.X + w*sc; r > maxRight {
			maxRight = r
		}
	}

	var dx, dy float64
	if req.DropPos != nil {
		dx = req.DropPos.X - minX
		dy = req.DropPos.Y - minY
	} else if sameProject {
		if mode == "copy" {
			dx, dy = 48, 48
		} else {
			dx, dy = 0, 0
		}
	} else if hasExisting {
		dx = (maxRight + 100) - minX
		dy = 60 - minY
	} else {
		dx = 60 - minX
		dy = 60 - minY
	}

	usedItemIDs := make(map[string]bool, len(m.active.Items))
	for _, it := range m.active.Items {
		usedItemIDs[it.ID] = true
	}
	usedNoteIDs := make(map[string]bool, len(m.active.Notes))
	for _, n := range m.active.Notes {
		usedNoteIDs[n.ID] = true
	}
	usedTableIDs := make(map[string]bool, len(m.active.Tables))
	for _, t := range m.active.Tables {
		usedTableIDs[t.ID] = true
	}
	groupRemap := map[string]string{}
	remapGroup := func(gid string) string {
		if gid == "" {
			return ""
		}
		if mapped, ok := groupRemap[gid]; ok {
			return mapped
		}
		mapped := "grp-" + transferRandHex(4)
		groupRemap[gid] = mapped
		return mapped
	}

	now := time.Now().Format(time.RFC3339)
	dstAssetsDir := filepath.Join(m.active.Dir, "assets")
	if err := os.MkdirAll(dstAssetsDir, 0o755); err != nil {
		return nil, err
	}

	var (
		newItems      []ProjectItem
		newNotes      []ProjectNote
		newTables     []ProjectTable
		addedItemIDs  []string
		addedNoteIDs  []string
		addedTableIDs []string
		writtenAssets []string
	)
	rollbackWritten := func() {
		for _, p := range writtenAssets {
			_ = os.Remove(p)
		}
	}

	// 1. Copy image/GIF items + assets + annotations
	for _, it := range srcItems {
		cloned, err := deepCloneJSON(it)
		if err != nil {
			rollbackWritten()
			return nil, err
		}
		newID := uniqueTransferID("item", usedItemIDs)
		cloned.ID = newID
		cloned.BoardX = math.Round(it.BoardX + dx)
		cloned.BoardY = math.Round(it.BoardY + dy)
		maxZ++
		cloned.ZIndex = maxZ
		cloned.GroupID = remapGroup(it.GroupID)
		cloned.CreatedAt = now
		cloned.UpdatedAt = now

		if it.AssetFile != "" {
			ext := filepath.Ext(it.AssetFile)
			if ext == "" {
				ext = ".png"
			}
			newAssetRel := filepath.ToSlash(filepath.Join("assets", newID+ext))
			srcAbs := filepath.Join(src.Dir, filepath.FromSlash(it.AssetFile))
			dstAbs := filepath.Join(m.active.Dir, filepath.FromSlash(newAssetRel))
			if err := copyAssetFile(srcAbs, dstAbs); err != nil {
				rollbackWritten()
				return nil, fmt.Errorf("复制图片资源失败 (%s): %w", it.Title, err)
			}
			writtenAssets = append(writtenAssets, dstAbs)
			cloned.AssetFile = newAssetRel
		}
		if it.OrigAssetFile != "" {
			srcOrig := filepath.Join(src.Dir, filepath.FromSlash(it.OrigAssetFile))
			if _, err := os.Stat(srcOrig); err == nil {
				ext := filepath.Ext(it.OrigAssetFile)
				if ext == "" {
					ext = ".png"
				}
				newOrigRel := filepath.ToSlash(filepath.Join("assets", newID+"-orig"+ext))
				dstOrig := filepath.Join(m.active.Dir, filepath.FromSlash(newOrigRel))
				if cErr := copyAssetFile(srcOrig, dstOrig); cErr == nil {
					writtenAssets = append(writtenAssets, dstOrig)
					cloned.OrigAssetFile = newOrigRel
				}
			} else {
				cloned.OrigAssetFile = ""
			}
		}

		newItems = append(newItems, cloned)
		addedItemIDs = append(addedItemIDs, newID)
	}

	// 2. Copy notes
	for _, n := range srcNotes {
		cloned, err := deepCloneJSON(n)
		if err != nil {
			rollbackWritten()
			return nil, err
		}
		newID := uniqueTransferID("note", usedNoteIDs)
		cloned.ID = newID
		cloned.X = math.Round(n.X + dx)
		cloned.Y = math.Round(n.Y + dy)
		maxZ++
		cloned.ZIndex = maxZ
		cloned.GroupID = remapGroup(n.GroupID)
		cloned.CreatedAt = now
		cloned.UpdatedAt = now
		newNotes = append(newNotes, cloned)
		addedNoteIDs = append(addedNoteIDs, newID)
	}

	// 3. Copy tables + cell images
	for _, tbl := range srcTables {
		cloned, err := deepCloneJSON(tbl)
		if err != nil {
			rollbackWritten()
			return nil, err
		}
		newID := uniqueTransferID("tbl", usedTableIDs)
		cloned.ID = newID
		cloned.X = math.Round(tbl.X + dx)
		cloned.Y = math.Round(tbl.Y + dy)
		maxZ++
		cloned.ZIndex = maxZ
		cloned.GroupID = remapGroup(tbl.GroupID)
		cloned.CreatedAt = now
		cloned.UpdatedAt = now

		for ri := range cloned.Rows {
			for colID, cell := range cloned.Rows[ri].Cells {
				if cell.ImageAsset == "" {
					continue
				}
				srcCellAbs := filepath.Join(src.Dir, filepath.FromSlash(cell.ImageAsset))
				if _, err := os.Stat(srcCellAbs); err != nil {
					continue
				}
				ext := filepath.Ext(cell.ImageAsset)
				if ext == "" {
					ext = ".png"
				}
				newCellRel := filepath.ToSlash(filepath.Join("assets", fmt.Sprintf("cell-%s-%s%s", newID, transferRandHex(3), ext)))
				dstCellAbs := filepath.Join(m.active.Dir, filepath.FromSlash(newCellRel))
				if err := copyAssetFile(srcCellAbs, dstCellAbs); err == nil {
					writtenAssets = append(writtenAssets, dstCellAbs)
					cell.ImageAsset = newCellRel
					cloned.Rows[ri].Cells[colID] = cell
				}
			}
		}

		newTables = append(newTables, cloned)
		addedTableIDs = append(addedTableIDs, newID)
	}

	// Insert new items at AfterItemID (for left slide rail paste) or append.
	if len(newItems) > 0 {
		inserted := false
		if req.AfterItemID != "" {
			for idx, it := range m.active.Items {
				if it.ID == req.AfterItemID {
					head := append([]ProjectItem{}, m.active.Items[:idx+1]...)
					tail := append([]ProjectItem{}, m.active.Items[idx+1:]...)
					m.active.Items = append(append(head, newItems...), tail...)
					inserted = true
					break
				}
			}
		}
		if !inserted {
			m.active.Items = append(m.active.Items, newItems...)
		}
	}
	if len(newNotes) > 0 {
		m.active.Notes = append(m.active.Notes, newNotes...)
	}
	if len(newTables) > 0 {
		m.active.Tables = append(m.active.Tables, newTables...)
	}

	// If cutting inside the SAME project, remove old IDs right before saving so the manifest updates atomically.
	removeOldFrom := func(target *Project) {
		trashDir := filepath.Join(target.Dir, "assets", ".trash")
		if len(wantItems) > 0 {
			kept := make([]ProjectItem, 0, len(target.Items))
			for _, it := range target.Items {
				if wantItems[it.ID] {
					if it.AssetFile != "" {
						_ = os.MkdirAll(trashDir, 0o755)
						srcAbs := filepath.Join(target.Dir, filepath.FromSlash(it.AssetFile))
						_ = os.Rename(srcAbs, filepath.Join(trashDir, filepath.Base(srcAbs)))
					}
					continue
				}
				kept = append(kept, it)
			}
			target.Items = kept
		}
		if len(wantNotes) > 0 {
			kept := make([]ProjectNote, 0, len(target.Notes))
			for _, n := range target.Notes {
				if wantNotes[n.ID] {
					continue
				}
				kept = append(kept, n)
			}
			target.Notes = kept
		}
		if len(wantTables) > 0 {
			kept := make([]ProjectTable, 0, len(target.Tables))
			for _, t := range target.Tables {
				if wantTables[t.ID] {
					continue
				}
				kept = append(kept, t)
			}
			target.Tables = kept
		}
		target.UpdatedAt = now
	}

	if mode == "cut" && sameProject {
		removeOldFrom(m.active)
	}

	m.active.UpdatedAt = now
	if err := saveProjectFile(m.active); err != nil {
		rollbackWritten()
		return nil, err
	}

	// Only remove from the source project AFTER destination project has safely saved to disk.
	if mode == "cut" && !sameProject {
		removeOldFrom(src)
		if err := saveProjectFile(src); err == nil {
			m.upsertRecentLocked(src)
		}
	}

	m.upsertRecentLocked(m.active)
	_ = m.saveWorkspaceConfigLocked()

	return &TransferResult{
		Project:       cloneProject(m.active),
		AddedItemIDs:  addedItemIDs,
		AddedNoteIDs:  addedNoteIDs,
		AddedTableIDs: addedTableIDs,
		Moved:         mode == "cut",
		Count:         len(addedItemIDs) + len(addedNoteIDs) + len(addedTableIDs),
	}, nil
}
