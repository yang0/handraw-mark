package project

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yang0/handraw-mark/internal/capture"
	"github.com/yang0/handraw-mark/internal/schema"
)

type CellTag struct {
	Text  string `json:"text"`
	Color string `json:"color"` // red | orange | yellow | green | blue | purple | gray
}

type CellLink struct {
	Title string `json:"title,omitempty"`
	URL   string `json:"url"`
}

type TableCell struct {
	Text       string     `json:"text,omitempty"`
	Links      []CellLink `json:"links,omitempty"`
	ImageAsset string     `json:"imageAsset,omitempty"` // relative e.g. assets/cell-xxx.png
	Tag        *CellTag   `json:"tag,omitempty"`
	BgColor    string     `json:"bgColor,omitempty"` // none | yellow | red | green | blue | purple
}

type TableColumn struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Width float64 `json:"width,omitempty"`
}

type TableRow struct {
	ID     string               `json:"id"`
	Height float64              `json:"height,omitempty"`
	Cells  map[string]TableCell `json:"cells"`
}

type ProjectTable struct {
	ID         string        `json:"id"`
	Title      string        `json:"title"`
	X          float64       `json:"x"`
	Y          float64       `json:"y"`
	Width      float64       `json:"width,omitempty"`
	Height     float64       `json:"height,omitempty"`
	Scale      float64       `json:"scale,omitempty"` // default 1.0 (free visual scaling on canvas)
	ZIndex     int           `json:"zIndex,omitempty"`
	GroupID    string        `json:"groupId,omitempty"`
	HeaderTint string        `json:"headerTint,omitempty"` // paper | red | blue | green | purple
	Columns    []TableColumn `json:"columns"`
	Rows       []TableRow    `json:"rows"`
	CreatedAt  string        `json:"createdAt"`
	UpdatedAt  string        `json:"updatedAt"`
}

// ReloadActive reloads workspace.json and the active project from disk (used by Live Bridge when external AI edits).
func (m *Manager) ReloadActive() (*Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loadWorkspaceConfig()
	if m.cfg.ActiveProjectID != "" {
		if p, err := m.findAndLoadLocked(m.cfg.ActiveProjectID); err == nil {
			m.active = p
			return cloneProject(p), nil
		}
	}
	if m.active != nil {
		if p, err := loadProjectFromDir(m.active.Dir); err == nil {
			m.active = p
			return cloneProject(p), nil
		}
	}
	return nil, errors.New("reload active project failed")
}

// UpdateItemScale updates the display scale of an image artboard on the Figma infinite canvas.
func (m *Manager) UpdateItemScale(itemID string, scale float64) (*ProjectItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	if scale < 0.08 {
		scale = 0.08
	}
	if scale > 20.0 {
		scale = 20.0
	}
	for i := range m.active.Items {
		if m.active.Items[i].ID == itemID {
			m.active.Items[i].BoardScale = math.Round(scale*100) / 100
			now := time.Now().Format(time.RFC3339)
			m.active.Items[i].UpdatedAt = now
			m.active.UpdatedAt = now
			if err := saveProjectFile(m.active); err != nil {
				return nil, err
			}
			cp := m.active.Items[i]
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("未找到图片项：%s", itemID)
}

// CropItem crops an item's image to (x, y, w, h) in logical canvas coordinates,
// backs up the original image once for non-destructive restore, and shifts annotations to stay aligned.
func (m *Manager) CropItem(itemID string, x, y, w, h int) (*ProjectItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	if w < 16 || h < 16 {
		return nil, errors.New("裁剪区域太小")
	}

	var item *ProjectItem
	for i := range m.active.Items {
		if m.active.Items[i].ID == itemID {
			item = &m.active.Items[i]
			break
		}
	}
	if item == nil {
		return nil, fmt.Errorf("未找到图片项：%s", itemID)
	}

	assetAbs := filepath.Join(m.active.Dir, filepath.FromSlash(item.AssetFile))
	rawBytes, err := os.ReadFile(assetAbs)
	if err != nil {
		return nil, err
	}

	// Preserve uncropped original once
	if item.OrigAssetFile == "" {
		origRel := filepath.ToSlash(filepath.Join("assets", item.ID+".orig.png"))
		origAbs := filepath.Join(m.active.Dir, filepath.FromSlash(origRel))
		if err := os.WriteFile(origAbs, rawBytes, 0o644); err == nil {
			item.OrigAssetFile = origRel
		}
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(rawBytes))
	if err != nil {
		return nil, err
	}
	scaleX := float64(cfg.Width) / math.Max(1, float64(item.Doc.Canvas.Width))
	scaleY := float64(cfg.Height) / math.Max(1, float64(item.Doc.Canvas.Height))

	px := int(math.Round(float64(x) * scaleX))
	py := int(math.Round(float64(y) * scaleY))
	pw := int(math.Round(float64(w) * scaleX))
	ph := int(math.Round(float64(h) * scaleY))

	cropped, err := capture.CropPNG(rawBytes, px, py, pw, ph)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(assetAbs, cropped, 0o644); err != nil {
		return nil, err
	}

	// Update logical canvas dimensions and shift existing annotations cleanly
	item.Doc.Canvas.Width = w
	item.Doc.Canvas.Height = h
	shiftAnnotations(item.Doc.Annotations, -float64(x), -float64(y))
	item.Doc.Normalize()

	now := time.Now().Format(time.RFC3339)
	item.UpdatedAt = now
	m.active.UpdatedAt = now
	if err := saveProjectFile(m.active); err != nil {
		return nil, err
	}
	cp := *item
	return &cp, nil
}

// RestoreItemCrop restores the original uncropped image backed up before the first crop.
func (m *Manager) RestoreItemCrop(itemID string) (*ProjectItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	var item *ProjectItem
	for i := range m.active.Items {
		if m.active.Items[i].ID == itemID {
			item = &m.active.Items[i]
			break
		}
	}
	if item == nil {
		return nil, fmt.Errorf("未找到图片项：%s", itemID)
	}
	if item.OrigAssetFile == "" {
		return nil, errors.New("该图片未裁剪过，无需复原")
	}
	origAbs := filepath.Join(m.active.Dir, filepath.FromSlash(item.OrigAssetFile))
	origBytes, err := os.ReadFile(origAbs)
	if err != nil {
		return nil, err
	}
	assetAbs := filepath.Join(m.active.Dir, filepath.FromSlash(item.AssetFile))
	if err := os.WriteFile(assetAbs, origBytes, 0o644); err != nil {
		return nil, err
	}
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(origBytes)); err == nil {
		lw, lh, dpr := inferLogicalSize(cfg.Width, cfg.Height)
		item.Doc.Canvas.Width = lw
		item.Doc.Canvas.Height = lh
		item.Doc.Canvas.DevicePixelRatio = dpr
	}
	item.BoardScale = 1
	now := time.Now().Format(time.RFC3339)
	item.UpdatedAt = now
	m.active.UpdatedAt = now
	if err := saveProjectFile(m.active); err != nil {
		return nil, err
	}
	cp := *item
	return &cp, nil
}

func shiftAnnotations(anns []schema.Annotation, dx, dy float64) {
	for i := range anns {
		a := &anns[i]
		if a.TargetBox != nil {
			a.TargetBox.X += dx
			a.TargetBox.Y += dy
		}
		if a.Rect != nil {
			a.Rect.X += dx
			a.Rect.Y += dy
		}
		if a.Label != nil {
			a.Label.X += dx
			a.Label.Y += dy
		}
		if a.Center != nil {
			a.Center.X += dx
			a.Center.Y += dy
		}
		if a.Arrow != nil {
			a.Arrow.From.X += dx
			a.Arrow.From.Y += dy
			a.Arrow.To.X += dx
			a.Arrow.To.Y += dy
			if a.Arrow.Control != nil {
				a.Arrow.Control.X += dx
				a.Arrow.Control.Y += dy
			}
		}
		for j := range a.Points {
			a.Points[j].X += dx
			a.Points[j].Y += dy
		}
	}
}

// AddTable creates a FigJam/Miro-style rich table on the active project's infinite canvas.
func (m *Manager) AddTable(tbl ProjectTable) (*ProjectTable, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	now := time.Now()
	if tbl.ID == "" {
		tbl.ID = fmt.Sprintf("tbl-%d", now.UnixNano())
	}
	if strings.TrimSpace(tbl.Title) == "" {
		tbl.Title = "内容整理表"
	}
	if tbl.Width < 420 {
		tbl.Width = 960
	}
	if tbl.HeaderTint == "" {
		tbl.HeaderTint = "paper"
	}
	if len(tbl.Columns) == 0 {
		tbl.Columns = []TableColumn{
			{ID: "c1", Name: "页面 / 模块", Width: 220},
			{ID: "c2", Name: "视觉截图 / 示例", Width: 260},
			{ID: "c3", Name: "说明、链接与类型标注", Width: 440},
		}
	}
	if len(tbl.Rows) == 0 {
		tbl.Rows = []TableRow{
			{
				ID: "r1",
				Cells: map[string]TableCell{
					"c1": {Text: "首页登录入口", Tag: &CellTag{Text: "核心功能", Color: "blue"}, BgColor: "blue"},
					"c2": {Text: "拖入图片或点右下角插图"},
					"c3": {Text: "右上角登录按钮标注说明", Links: []CellLink{{Title: "手绘风官网", URL: "https://handraw-style.com"}}},
				},
			},
			{
				ID: "r2",
				Cells: map[string]TableCell{
					"c1": {Text: "待优化细节", Tag: &CellTag{Text: "待处理", Color: "red"}, BgColor: "red"},
					"c2": {Text: ""},
					"c3": {Text: "补充说明或贴参考链接"},
				},
			},
		}
	}
	ts := now.Format(time.RFC3339)
	if tbl.Scale <= 0 {
		tbl.Scale = 1
	}
	if tbl.ZIndex == 0 {
		tbl.ZIndex = m.nextZIndexLocked()
	}
	tbl.CreatedAt = ts
	tbl.UpdatedAt = ts

	m.active.Tables = append(m.active.Tables, tbl)
	m.active.UpdatedAt = ts
	if err := saveProjectFile(m.active); err != nil {
		return nil, err
	}
	m.upsertRecentLocked(m.active)
	_ = m.saveWorkspaceConfigLocked()
	cp := tbl
	return &cp, nil
}

func (m *Manager) UpdateTable(tbl ProjectTable) (*ProjectTable, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	for i := range m.active.Tables {
		if m.active.Tables[i].ID == tbl.ID {
			tbl.X = math.Round(tbl.X)
			tbl.Y = math.Round(tbl.Y)
			if tbl.Width >= 320 {
				tbl.Width = math.Round(tbl.Width)
			}
			if tbl.Height >= 140 {
				tbl.Height = math.Round(tbl.Height)
			}
			for ci := range tbl.Columns {
				if tbl.Columns[ci].Width >= 60 {
					tbl.Columns[ci].Width = math.Round(tbl.Columns[ci].Width)
				}
			}
			for ri := range tbl.Rows {
				if tbl.Rows[ri].Height >= 56 {
					tbl.Rows[ri].Height = math.Round(tbl.Rows[ri].Height)
				}
			}
			if tbl.Scale > 0 {
				if tbl.Scale < 0.08 {
					tbl.Scale = 0.08
				}
				if tbl.Scale > 20.0 {
					tbl.Scale = 20.0
				}
				tbl.Scale = math.Round(tbl.Scale*1000) / 1000
			} else if m.active.Tables[i].Scale > 0 {
				tbl.Scale = m.active.Tables[i].Scale
			}
			if tbl.ZIndex == 0 {
				tbl.ZIndex = m.active.Tables[i].ZIndex
			}
			if tbl.GroupID == "" {
				tbl.GroupID = m.active.Tables[i].GroupID
			}
			tbl.CreatedAt = m.active.Tables[i].CreatedAt
			ts := time.Now().Format(time.RFC3339)
			tbl.UpdatedAt = ts
			m.active.Tables[i] = tbl
			m.active.UpdatedAt = ts
			if err := saveProjectFile(m.active); err != nil {
				return nil, err
			}
			cp := tbl
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("未找到表格：%s", tbl.ID)
}

func (m *Manager) DeleteTable(tableID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return errors.New("no active project")
	}
	idx := -1
	for i := range m.active.Tables {
		if m.active.Tables[i].ID == tableID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("未找到表格：%s", tableID)
	}
	m.active.Tables = append(m.active.Tables[:idx], m.active.Tables[idx+1:]...)
	m.active.UpdatedAt = time.Now().Format(time.RFC3339)
	if err := saveProjectFile(m.active); err != nil {
		return err
	}
	m.upsertRecentLocked(m.active)
	_ = m.saveWorkspaceConfigLocked()
	return nil
}

// SaveAssetImage stores an uploaded image (e.g. for a table cell) inside the active project's assets/ folder.
func (m *Manager) SaveAssetImage(prefix string, data []byte) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return "", errors.New("no active project")
	}
	pngBytes, _, _, err := normalizeToPNG(data)
	if err != nil {
		return "", err
	}
	if prefix == "" {
		prefix = "cell"
	}
	rel := filepath.ToSlash(filepath.Join("assets", fmt.Sprintf("%s-%d.png", prefix, time.Now().UnixNano())))
	abs := filepath.Join(m.active.Dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(abs, pngBytes, 0o644); err != nil {
		return "", err
	}
	return rel, nil
}

// ReadAsset reads a relative path inside the active project's assets/ folder safely.
func (m *Manager) ReadAsset(relPath string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	clean := filepath.Clean(filepath.FromSlash(relPath))
	if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
		return nil, errors.New("invalid asset path")
	}
	return os.ReadFile(filepath.Join(m.active.Dir, clean))
}

func (m *Manager) nextZIndexLocked() int {
	if m.active == nil {
		return 1
	}
	maxZ := 0
	for _, it := range m.active.Items {
		if it.ZIndex > maxZ {
			maxZ = it.ZIndex
		}
	}
	for _, n := range m.active.Notes {
		if n.ZIndex > maxZ {
			maxZ = n.ZIndex
		}
	}
	for _, t := range m.active.Tables {
		if t.ZIndex > maxZ {
			maxZ = t.ZIndex
		}
	}
	if maxZ == 0 {
		maxZ = len(m.active.Items) + len(m.active.Notes) + len(m.active.Tables)
	}
	return maxZ + 1
}

// BoardObjectPatch updates position, scale, size, layer zIndex, or groupId of any board object.
type BoardObjectPatch struct {
	Kind    string   `json:"kind"` // item | note | table
	ID      string   `json:"id"`
	X       *float64 `json:"x,omitempty"`
	Y       *float64 `json:"y,omitempty"`
	Width   *float64 `json:"width,omitempty"`
	Height  *float64 `json:"height,omitempty"`
	Scale   *float64 `json:"scale,omitempty"`
	ZIndex  *int     `json:"zIndex,omitempty"`
	GroupID *string  `json:"groupId,omitempty"`
}

// ApplyBoardBatch atomically applies multiple board object updates (multi-drag, layering, grouping, alignment).
func (m *Manager) ApplyBoardBatch(patches []BoardObjectPatch) (*Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	ts := time.Now().Format(time.RFC3339)
	changed := false
	for _, p := range patches {
		switch p.Kind {
		case "item":
			for i := range m.active.Items {
				if m.active.Items[i].ID == p.ID {
					it := &m.active.Items[i]
					if p.X != nil {
						it.BoardX = math.Round(*p.X)
					}
					if p.Y != nil {
						it.BoardY = math.Round(*p.Y)
					}
					if p.Scale != nil {
						sc := *p.Scale
						if sc < 0.08 {
							sc = 0.08
						}
						if sc > 20.0 {
							sc = 20.0
						}
						it.BoardScale = math.Round(sc*1000) / 1000
					}
					if p.ZIndex != nil {
						it.ZIndex = *p.ZIndex
					}
					if p.GroupID != nil {
						it.GroupID = *p.GroupID
					}
					it.UpdatedAt = ts
					changed = true
					break
				}
			}
		case "note":
			for i := range m.active.Notes {
				if m.active.Notes[i].ID == p.ID {
					n := &m.active.Notes[i]
					if p.X != nil {
						n.X = math.Round(*p.X)
					}
					if p.Y != nil {
						n.Y = math.Round(*p.Y)
					}
					if p.Width != nil && *p.Width >= 140 {
						n.Width = math.Round(*p.Width)
					}
					if p.Height != nil && *p.Height >= 100 {
						n.Height = math.Round(*p.Height)
					}
					if p.ZIndex != nil {
						n.ZIndex = *p.ZIndex
					}
					if p.GroupID != nil {
						n.GroupID = *p.GroupID
					}
					n.UpdatedAt = ts
					changed = true
					break
				}
			}
		case "table":
			for i := range m.active.Tables {
				if m.active.Tables[i].ID == p.ID {
					t := &m.active.Tables[i]
					if p.X != nil {
						t.X = math.Round(*p.X)
					}
					if p.Y != nil {
						t.Y = math.Round(*p.Y)
					}
					if p.Width != nil && *p.Width >= 360 {
						t.Width = math.Round(*p.Width)
					}
					if p.Scale != nil {
						sc := *p.Scale
						if sc < 0.08 {
							sc = 0.08
						}
						if sc > 20.0 {
							sc = 20.0
						}
						t.Scale = math.Round(sc*1000) / 1000
					}
					if p.ZIndex != nil {
						t.ZIndex = *p.ZIndex
					}
					if p.GroupID != nil {
						t.GroupID = *p.GroupID
					}
					t.UpdatedAt = ts
					changed = true
					break
				}
			}
		case "section":
			for i := range m.active.Sections {
				if m.active.Sections[i].ID == p.ID {
					s := &m.active.Sections[i]
					if p.X != nil {
						s.X = math.Round(*p.X)
					}
					if p.Y != nil {
						s.Y = math.Round(*p.Y)
					}
					if p.Width != nil && *p.Width >= 180 {
						s.Width = math.Round(*p.Width)
					}
					if p.Height != nil && *p.Height >= 120 {
						s.Height = math.Round(*p.Height)
					}
					if p.ZIndex != nil {
						s.ZIndex = *p.ZIndex
					}
					s.UpdatedAt = ts
					changed = true
					break
				}
			}
		}
	}
	if changed {
		m.active.UpdatedAt = ts
		if err := saveProjectFile(m.active); err != nil {
			return nil, err
		}
		m.upsertRecentLocked(m.active)
		_ = m.saveWorkspaceConfigLocked()
	}
	return cloneProject(m.active), nil
}

// DuplicateBoardObject clones an item, note, or table on the board with a slight offset.
func (m *Manager) DuplicateBoardObject(kind, id string) (*Project, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, "", errors.New("no active project")
	}
	now := time.Now()
	ts := now.Format(time.RFC3339)
	newZ := m.nextZIndexLocked()

	switch kind {
	case "item":
		for _, it := range m.active.Items {
			if it.ID == id {
				cp := it
				cp.ID = fmt.Sprintf("item-%d-%02d", now.UnixMilli(), len(m.active.Items)+1)
				cp.Title = it.Title + " 副本"
				cp.BoardX += 48
				cp.BoardY += 48
				cp.ZIndex = newZ
				cp.GroupID = ""
				cp.CreatedAt = ts
				cp.UpdatedAt = ts
				// Copy underlying PNG asset so deleting one never breaks the other
				if it.AssetFile != "" {
					if raw, err := os.ReadFile(filepath.Join(m.active.Dir, filepath.FromSlash(it.AssetFile))); err == nil {
						newRel := filepath.ToSlash(filepath.Join("assets", cp.ID+".png"))
						_ = os.WriteFile(filepath.Join(m.active.Dir, filepath.FromSlash(newRel)), raw, 0o644)
						cp.AssetFile = newRel
						cp.OrigAssetFile = ""
					}
				}
				m.active.Items = append(m.active.Items, cp)
				m.active.UpdatedAt = ts
				if err := saveProjectFile(m.active); err != nil {
					return nil, "", err
				}
				m.upsertRecentLocked(m.active)
				_ = m.saveWorkspaceConfigLocked()
				return cloneProject(m.active), cp.ID, nil
			}
		}
	case "note":
		for _, n := range m.active.Notes {
			if n.ID == id {
				cp := n
				cp.ID = fmt.Sprintf("note-%d", now.UnixNano())
				cp.X += 36
				cp.Y += 36
				cp.ZIndex = newZ
				cp.GroupID = ""
				cp.CreatedAt = ts
				cp.UpdatedAt = ts
				m.active.Notes = append(m.active.Notes, cp)
				m.active.UpdatedAt = ts
				if err := saveProjectFile(m.active); err != nil {
					return nil, "", err
				}
				m.upsertRecentLocked(m.active)
				_ = m.saveWorkspaceConfigLocked()
				return cloneProject(m.active), cp.ID, nil
			}
		}
	case "table":
		for _, t := range m.active.Tables {
			if t.ID == id {
				cp := t
				cp.ID = fmt.Sprintf("tbl-%d", now.UnixNano())
				cp.Title = t.Title + " 副本"
				cp.X += 48
				cp.Y += 48
				cp.ZIndex = newZ
				cp.GroupID = ""
				cp.CreatedAt = ts
				cp.UpdatedAt = ts
				// Deep copy columns and rows
				cp.Columns = append([]TableColumn(nil), t.Columns...)
				cp.Rows = make([]TableRow, len(t.Rows))
				for ri, r := range t.Rows {
					cells := make(map[string]TableCell, len(r.Cells))
					for k, c := range r.Cells {
						cellCopy := c
						if c.Tag != nil {
							tg := *c.Tag
							cellCopy.Tag = &tg
						}
						if len(c.Links) > 0 {
							cellCopy.Links = append([]CellLink(nil), c.Links...)
						}
						cells[k] = cellCopy
					}
					cp.Rows[ri] = TableRow{ID: r.ID, Cells: cells}
				}
				m.active.Tables = append(m.active.Tables, cp)
				m.active.UpdatedAt = ts
				if err := saveProjectFile(m.active); err != nil {
					return nil, "", err
				}
				m.upsertRecentLocked(m.active)
				_ = m.saveWorkspaceConfigLocked()
				return cloneProject(m.active), cp.ID, nil
			}
		}
	}
	return nil, "", fmt.Errorf("未找到画布对象：%s/%s", kind, id)
}

// DropElementIntoTableCell embeds an existing canvas image (item) or sticky note (note)
// into a target table cell. When keepOriginal is false, the source board element is removed cleanly
// (with item image copied into a dedicated cell asset so files are never lost).
func (m *Manager) DropElementIntoTableCell(kind, sourceID, tableID, rowID, colID string, keepOriginal bool) (*Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}

	var tbl *ProjectTable
	for i := range m.active.Tables {
		if m.active.Tables[i].ID == tableID {
			tbl = &m.active.Tables[i]
			break
		}
	}
	if tbl == nil {
		return nil, fmt.Errorf("未找到表格：%s", tableID)
	}
	var row *TableRow
	for i := range tbl.Rows {
		if tbl.Rows[i].ID == rowID {
			row = &tbl.Rows[i]
			break
		}
	}
	if row == nil {
		return nil, fmt.Errorf("未找到表格行：%s", rowID)
	}
	if row.Cells == nil {
		row.Cells = map[string]TableCell{}
	}
	cell := row.Cells[colID]
	ts := time.Now().Format(time.RFC3339)

	switch kind {
	case "item":
		idx := -1
		for i := range m.active.Items {
			if m.active.Items[i].ID == sourceID {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, fmt.Errorf("未找到图片项：%s", sourceID)
		}
		srcItem := m.active.Items[idx]
		rawBytes, err := os.ReadFile(filepath.Join(m.active.Dir, filepath.FromSlash(srcItem.AssetFile)))
		if err != nil {
			return nil, err
		}
		cellRel := filepath.ToSlash(filepath.Join("assets", fmt.Sprintf("cell-%d.png", time.Now().UnixNano())))
		cellAbs := filepath.Join(m.active.Dir, filepath.FromSlash(cellRel))
		if err := os.WriteFile(cellAbs, rawBytes, 0o644); err != nil {
			return nil, err
		}
		cell.ImageAsset = cellRel
		if strings.TrimSpace(cell.Text) == "" && strings.TrimSpace(srcItem.Title) != "" {
			cell.Text = srcItem.Title
		}
		row.Cells[colID] = cell
		if !keepOriginal {
			if srcItem.AssetFile != "" {
				_ = os.Remove(filepath.Join(m.active.Dir, filepath.FromSlash(srcItem.AssetFile)))
			}
			m.active.Items = append(m.active.Items[:idx], m.active.Items[idx+1:]...)
		}

	case "note":
		idx := -1
		for i := range m.active.Notes {
			if m.active.Notes[i].ID == sourceID {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, fmt.Errorf("未找到贴纸：%s", sourceID)
		}
		srcNote := m.active.Notes[idx]
		combined := strings.TrimSpace(srcNote.Text)
		if t := strings.TrimSpace(srcNote.Title); t != "" {
			if combined != "" {
				combined = t + "\n" + combined
			} else {
				combined = t
			}
			if cell.Tag == nil {
				tagColor := mapNoteColorToTableColor(srcNote.Color)
				cell.Tag = &CellTag{Text: t, Color: tagColor}
			}
		}
		if strings.TrimSpace(cell.Text) != "" && combined != "" {
			cell.Text = strings.TrimSpace(cell.Text) + "\n" + combined
		} else if combined != "" {
			cell.Text = combined
		}
		if mapped := mapNoteColorToTableColor(srcNote.Color); mapped != "" && mapped != "gray" {
			cell.BgColor = mapped
		}
		row.Cells[colID] = cell
		if !keepOriginal {
			m.active.Notes = append(m.active.Notes[:idx], m.active.Notes[idx+1:]...)
		}

	default:
		return nil, fmt.Errorf("不支持拖入表格的元素类型：%s", kind)
	}

	tbl.UpdatedAt = ts
	m.active.UpdatedAt = ts
	if err := saveProjectFile(m.active); err != nil {
		return nil, err
	}
	m.upsertRecentLocked(m.active)
	_ = m.saveWorkspaceConfigLocked()
	return cloneProject(m.active), nil
}

// ExtractCellImageToBoard copies a table cell's embedded image back out onto the canvas as a standalone ProjectItem.
func (m *Manager) ExtractCellImageToBoard(tableID, rowID, colID string) (*Project, *ProjectItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, nil, errors.New("no active project")
	}
	var tbl *ProjectTable
	for i := range m.active.Tables {
		if m.active.Tables[i].ID == tableID {
			tbl = &m.active.Tables[i]
			break
		}
	}
	if tbl == nil {
		return nil, nil, fmt.Errorf("未找到表格：%s", tableID)
	}
	var cell TableCell
	found := false
	for i := range tbl.Rows {
		if tbl.Rows[i].ID == rowID {
			cell = tbl.Rows[i].Cells[colID]
			found = true
			break
		}
	}
	if !found || cell.ImageAsset == "" {
		return nil, nil, errors.New("该单元格没有图片")
	}
	raw, err := os.ReadFile(filepath.Join(m.active.Dir, filepath.FromSlash(cell.ImageAsset)))
	if err != nil {
		return nil, nil, err
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, nil, err
	}
	lw, lh, dpr := inferLogicalSize(cfg.Width, cfg.Height)
	now := time.Now()
	ts := now.Format(time.RFC3339)
	itemID := fmt.Sprintf("item-%d-%02d", now.UnixMilli(), len(m.active.Items)+1)
	title := strings.TrimSpace(cell.Text)
	if idx := strings.IndexByte(title, '\n'); idx > 0 {
		title = title[:idx]
	}
	if title == "" {
		title = "表格取出图片"
	}
	assetRel := filepath.ToSlash(filepath.Join("assets", itemID+".png"))
	if err := os.WriteFile(filepath.Join(m.active.Dir, filepath.FromSlash(assetRel)), raw, 0o644); err != nil {
		return nil, nil, err
	}
	scale := tbl.Scale
	if scale <= 0 {
		scale = 1
	}
	tw := tbl.Width
	if tw <= 0 {
		tw = 960
	}
	doc := schema.Document{
		Version: schema.CurrentVersion,
		Canvas: schema.CanvasSpec{
			Width:            lw,
			Height:           lh,
			DevicePixelRatio: dpr,
			Frame:            "none",
			Title:            title,
		},
		Source:      schema.SourceMeta{Kind: "image", CapturedAt: ts},
		Theme:       schema.DefaultTheme("balsamiq-warm"),
		Annotations: []schema.Annotation{},
	}
	doc.Normalize()
	item := ProjectItem{
		ID:        itemID,
		Title:     title,
		AssetFile: assetRel,
		BoardX:    math.Round(tbl.X + tw*scale + 80),
		BoardY:    math.Round(tbl.Y),
		ZIndex:    m.nextZIndexLocked(),
		Doc:       doc,
		CreatedAt: ts,
		UpdatedAt: ts,
	}
	m.active.Items = append(m.active.Items, item)
	m.active.UpdatedAt = ts
	if err := saveProjectFile(m.active); err != nil {
		return nil, nil, err
	}
	m.upsertRecentLocked(m.active)
	_ = m.saveWorkspaceConfigLocked()
	cp := item
	return cloneProject(m.active), &cp, nil
}

func mapNoteColorToTableColor(noteColor string) string {
	switch strings.ToLower(strings.TrimSpace(noteColor)) {
	case "yellow":
		return "yellow"
	case "pink":
		return "red"
	case "green":
		return "green"
	case "blue":
		return "blue"
	default:
		return "gray"
	}
}
