package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"

	"github.com/yang0/handraw-mark/internal/aigen"
	"github.com/yang0/handraw-mark/internal/i18n"
	"github.com/yang0/handraw-mark/internal/schema"
	"github.com/yang0/handraw-mark/internal/targets"
)

const (
	ProjectManifestName = "project.hmark.json"
	CurrentVersion      = 1
)

type HotkeyConfig struct {
	Region    string `json:"region"`    // default: Alt+Shift+A
	Window    string `json:"window"`    // default: Alt+Shift+W
	FullPage  string `json:"fullPage"`  // default: Alt+Shift+F
	ToggleOrb string `json:"toggleOrb"` // default: Alt+Shift+B
}

func DefaultHotkeys() HotkeyConfig {
	return HotkeyConfig{
		Region:    "Alt+Shift+A",
		Window:    "Alt+Shift+W",
		FullPage:  "Alt+Shift+F",
		ToggleOrb: "Alt+Shift+B",
	}
}

type ProjectRef struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Dir        string `json:"dir"`
	ItemCount  int    `json:"itemCount"`
	NoteCount  int    `json:"noteCount"`
	TableCount int    `json:"tableCount"`
	UpdatedAt  string `json:"updatedAt"`
}

type WindowState struct {
	Width     int  `json:"width,omitempty"`
	Height    int  `json:"height,omitempty"`
	X         int  `json:"x,omitempty"`
	Y         int  `json:"y,omitempty"`
	HasPos    bool `json:"hasPos,omitempty"`
	Maximized bool `json:"maximized,omitempty"`
}

type UIState struct {
	Language           string `json:"language,omitempty"`           // default: en-US
	ViewMode           string `json:"viewMode,omitempty"`           // board | focus
	ActiveItemID       string `json:"activeItemId,omitempty"`       // last focused item ID
	SlideRailCollapsed bool   `json:"slideRailCollapsed,omitempty"` // left PPT rail collapsed
	LastProjectParent  string `json:"lastProjectParent,omitempty"`  // last chosen parent directory for New Project
}

type WorkspaceConfig struct {
	ActiveProjectID string        `json:"activeProjectId"`
	RecentProjects  []ProjectRef  `json:"recentProjects,omitempty"`
	Hotkeys         HotkeyConfig  `json:"hotkeys"`
	AIImage         *aigen.Config `json:"aiImage,omitempty"`
	OrbVisible      *bool         `json:"orbVisible,omitempty"`
	OrbX            int           `json:"orbX,omitempty"`
	OrbY            int           `json:"orbY,omitempty"`
	Window          WindowState   `json:"window,omitempty"`
	UI              UIState       `json:"ui,omitempty"`
}

type BoardState struct {
	PanX float64 `json:"panX"`
	PanY float64 `json:"panY"`
	Zoom float64 `json:"zoom"`
}

type ProjectItem struct {
	ID             string          `json:"id"`
	Title          string          `json:"title"`
	AssetFile      string          `json:"assetFile"` // relative path e.g. assets/item-001.png
	OrigAssetFile  string          `json:"origAssetFile,omitempty"`
	BoardX         float64         `json:"boardX"`
	BoardY         float64         `json:"boardY"`
	BoardScale     float64         `json:"boardScale,omitempty"` // default 1.0 (free board resize)
	ZIndex         int             `json:"zIndex,omitempty"`
	GroupID        string          `json:"groupId,omitempty"`
	Doc            schema.Document `json:"doc"`
	CreatedAt      string          `json:"createdAt"`
	UpdatedAt      string          `json:"updatedAt"`
}

type ProjectNote struct {
	ID        string  `json:"id"`
	Title     string  `json:"title,omitempty"`
	Text      string  `json:"text"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Width     float64 `json:"width"`
	Height    float64 `json:"height"`
	Color     string  `json:"color"` // yellow | pink | green | blue | paper
	Font      string  `json:"font"`  // hand | yozai | marker | kai | sans
	FontSize  int     `json:"fontSize,omitempty"` // default 28px on infinite board
	ZIndex    int     `json:"zIndex,omitempty"`
	GroupID   string  `json:"groupId,omitempty"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

type Project struct {
	Version     int            `json:"version"`
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Dir         string         `json:"dir"` // directory holding project.hmark.json
	Board       BoardState     `json:"board"`
	Items       []ProjectItem    `json:"items"`
	Notes       []ProjectNote    `json:"notes"`
	Tables      []ProjectTable   `json:"tables"`
	Sections    []ProjectSection `json:"sections,omitempty"`
	CreatedAt   string           `json:"createdAt"`
	UpdatedAt   string           `json:"updatedAt"`
}

type Manager struct {
	mu      sync.RWMutex
	rootDir string
	cfg     WorkspaceConfig
	active  *Project
}

func DefaultProjectsRoot() string {
	if env := strings.TrimSpace(os.Getenv("HANDRAW_MARK_PROJECTS_DIR")); env != "" {
		return env
	}
	return filepath.Join(targets.ConfigDir(), "projects")
}

func workspaceConfigPath(rootDir string) string {
	return filepath.Join(filepath.Dir(rootDir), "workspace.json")
}

func NewManager(rootDir string) (*Manager, error) {
	if strings.TrimSpace(rootDir) == "" {
		rootDir = DefaultProjectsRoot()
	}
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		return nil, err
	}
	m := &Manager{
		rootDir: rootDir,
		cfg: WorkspaceConfig{
			Hotkeys: DefaultHotkeys(),
		},
	}
	m.loadWorkspaceConfig()
	if err := m.ensureActiveProject(); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Manager) loadWorkspaceConfig() {
	b, err := os.ReadFile(workspaceConfigPath(m.rootDir))
	if err != nil {
		return
	}
	var cfg WorkspaceConfig
	if json.Unmarshal(b, &cfg) == nil {
		if cfg.Hotkeys.Region == "" {
			cfg.Hotkeys = DefaultHotkeys()
		}
		m.cfg = cfg
	}
}

func (m *Manager) saveWorkspaceConfigLocked() error {
	path := workspaceConfigPath(m.rootDir)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(&m.cfg, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, b)
}

func (m *Manager) ensureActiveProject() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.cfg.ActiveProjectID != "" {
		if p, err := m.findAndLoadLocked(m.cfg.ActiveProjectID); err == nil {
			m.active = p
			m.upsertRecentLocked(p)
			return nil
		}
	}

	// Scan existing projects under rootDir
	refs := m.scanProjectsLocked()
	if len(refs) > 0 {
		if p, err := loadProjectFromDir(refs[0].Dir); err == nil {
			m.active = p
			m.cfg.ActiveProjectID = p.ID
			m.upsertRecentLocked(p)
			_ = m.saveWorkspaceConfigLocked()
			return nil
		}
	}

	// Create default starter project localized to active language (defaults to en-US "My Project")
	p, err := m.createProjectLocked(i18n.Get(m.cfg.UI.Language).DefaultProjectName, "")
	if err != nil {
		return err
	}
	m.active = p
	m.cfg.ActiveProjectID = p.ID
	m.upsertRecentLocked(p)
	_ = m.saveWorkspaceConfigLocked()
	return nil
}

func (m *Manager) Active() *Project {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.active == nil {
		return nil
	}
	cp := cloneProject(m.active)
	return cp
}

func (m *Manager) Config() WorkspaceConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.cfg
}

func (m *Manager) UpdateHotkeys(hk HotkeyConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cfg.Hotkeys = hk
	return m.saveWorkspaceConfigLocked()
}

func (m *Manager) AIImageConfig() aigen.Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.cfg.AIImage != nil {
		return m.cfg.AIImage.Normalize()
	}
	return aigen.DefaultConfig()
}

func (m *Manager) UpdateAIImageConfig(cfg aigen.Config) (aigen.Config, error) {
	norm := cfg.Normalize()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cfg.AIImage = &norm
	if err := m.saveWorkspaceConfigLocked(); err != nil {
		return norm, err
	}
	return norm, nil
}

func (m *Manager) SaveOrbState(visible bool, x, y int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cfg.OrbVisible = &visible
	if x != 0 || y != 0 {
		m.cfg.OrbX = x
		m.cfg.OrbY = y
	}
	_ = m.saveWorkspaceConfigLocked()
}

func (m *Manager) ListProjects() []ProjectRef {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.scanProjectsLocked()
}

func (m *Manager) scanProjectsLocked() []ProjectRef {
	seen := map[string]ProjectRef{}

	// Include recent external projects if they still exist
	for _, r := range m.cfg.RecentProjects {
		if p, err := loadProjectFromDir(r.Dir); err == nil {
			seen[p.ID] = ProjectRef{
				ID:         p.ID,
				Name:       p.Name,
				Dir:        p.Dir,
				ItemCount:  len(p.Items),
				NoteCount:  len(p.Notes),
				TableCount: len(p.Tables),
				UpdatedAt:  p.UpdatedAt,
			}
		}
	}

	// Scan workspace projects root
	entries, err := os.ReadDir(m.rootDir)
	if err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			dir := filepath.Join(m.rootDir, e.Name())
			if p, err := loadProjectFromDir(dir); err == nil {
				seen[p.ID] = ProjectRef{
					ID:         p.ID,
					Name:       p.Name,
					Dir:        p.Dir,
					ItemCount:  len(p.Items),
					NoteCount:  len(p.Notes),
					TableCount: len(p.Tables),
					UpdatedAt:  p.UpdatedAt,
				}
			}
		}
	}

	out := make([]ProjectRef, 0, len(seen))
	for _, r := range seen {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].UpdatedAt > out[j].UpdatedAt
	})
	return out
}

func (m *Manager) RootDir() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.rootDir
}

func (m *Manager) SaveWindowState(ws WindowState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if ws.Maximized {
		// Preserve last non-maximized geometry so unmaximizing restores cleanly
		m.cfg.Window.Maximized = true
		if ws.Width > 0 && m.cfg.Window.Width == 0 {
			m.cfg.Window.Width = ws.Width
			m.cfg.Window.Height = ws.Height
		}
	} else {
		m.cfg.Window.Maximized = false
		if ws.Width >= 640 && ws.Height >= 480 {
			m.cfg.Window.Width = ws.Width
			m.cfg.Window.Height = ws.Height
		}
		if ws.HasPos {
			m.cfg.Window.X = ws.X
			m.cfg.Window.Y = ws.Y
			m.cfg.Window.HasPos = true
		}
	}
	_ = m.saveWorkspaceConfigLocked()
}

func (m *Manager) Language() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return i18n.Normalize(m.cfg.UI.Language)
}

func (m *Manager) SaveUIState(language, viewMode, activeItemID *string, slideRailCollapsed *bool, lastProjectParent *string) UIState {
	m.mu.Lock()
	defer m.mu.Unlock()
	if language != nil {
		m.cfg.UI.Language = i18n.Normalize(*language)
	}
	if viewMode != nil {
		v := strings.TrimSpace(*viewMode)
		if v == "board" || v == "focus" {
			m.cfg.UI.ViewMode = v
		}
	}
	if activeItemID != nil {
		m.cfg.UI.ActiveItemID = strings.TrimSpace(*activeItemID)
	}
	if slideRailCollapsed != nil {
		m.cfg.UI.SlideRailCollapsed = *slideRailCollapsed
	}
	if lastProjectParent != nil && strings.TrimSpace(*lastProjectParent) != "" {
		m.cfg.UI.LastProjectParent = strings.TrimSpace(*lastProjectParent)
	}
	if m.cfg.UI.Language == "" {
		m.cfg.UI.Language = i18n.DefaultLang
	}
	_ = m.saveWorkspaceConfigLocked()
	return m.cfg.UI
}

func (m *Manager) CreateProject(name, customDir string) (*Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, err := m.createProjectLocked(name, customDir)
	if err != nil {
		return nil, err
	}
	m.active = p
	m.cfg.ActiveProjectID = p.ID
	m.upsertRecentLocked(p)
	_ = m.saveWorkspaceConfigLocked()
	return cloneProject(p), nil
}

func (m *Manager) createProjectLocked(name, customDir string) (*Project, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "未命名项目"
	}
	nowTime := time.Now()
	id := fmt.Sprintf("proj-%s-%06d", nowTime.Format("20060102-150405"), nowTime.UnixNano()%1000000)
	dir := strings.TrimSpace(customDir)
	if dir == "" {
		slug := sanitizeFileName(name)
		if slug == "" {
			slug = id
		}
		dir = filepath.Join(m.rootDir, slug)
		if _, err := os.Stat(filepath.Join(dir, ProjectManifestName)); err == nil {
			dir = filepath.Join(m.rootDir, slug+"-"+time.Now().Format("150405"))
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dir, "exports"), 0o755); err != nil {
		return nil, err
	}
	now := time.Now().Format(time.RFC3339)
	p := &Project{
		Version:   CurrentVersion,
		ID:        id,
		Name:      name,
		Dir:       dir,
		Board:     BoardState{PanX: 40, PanY: 40, Zoom: 0.45},
		Items:     []ProjectItem{},
		Notes:     []ProjectNote{},
		Tables:    []ProjectTable{},
		Sections:  []ProjectSection{},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := saveProjectFile(p); err != nil {
		return nil, err
	}
	return p, nil
}

// LoadProjectFromDir reads a handraw-mark project from a directory (or project.hmark.json path)
// without modifying workspace.json or changing the active project.
func LoadProjectFromDir(dirOrManifest string) (*Project, error) {
	q := strings.TrimSpace(dirOrManifest)
	if q == "" {
		return nil, errors.New("empty project path")
	}
	if strings.EqualFold(filepath.Base(q), ProjectManifestName) {
		q = filepath.Dir(q)
	}
	return loadProjectFromDir(q)
}

// SwitchProject activates a project by ID, name, folder path, or project.hmark.json path.
func (m *Manager) SwitchProject(idOrPath string) (*Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, err := m.findAndLoadLocked(idOrPath)
	if err != nil {
		return nil, err
	}
	m.active = p
	m.cfg.ActiveProjectID = p.ID
	m.upsertRecentLocked(p)
	_ = m.saveWorkspaceConfigLocked()
	return cloneProject(p), nil
}

func (m *Manager) RenameProject(name string) (*Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("project name cannot be empty")
	}
	m.active.Name = name
	m.active.UpdatedAt = time.Now().Format(time.RFC3339)
	if err := saveProjectFile(m.active); err != nil {
		return nil, err
	}
	m.upsertRecentLocked(m.active)
	_ = m.saveWorkspaceConfigLocked()
	return cloneProject(m.active), nil
}

func (m *Manager) findAndLoadLocked(idOrPath string) (*Project, error) {
	q := strings.TrimSpace(idOrPath)
	if q == "" {
		return nil, errors.New("empty project query")
	}

	// Direct path to project.hmark.json or project folder
	candidateDir := q
	if strings.EqualFold(filepath.Base(q), ProjectManifestName) {
		candidateDir = filepath.Dir(q)
	}
	if st, err := os.Stat(filepath.Join(candidateDir, ProjectManifestName)); err == nil && !st.IsDir() {
		return loadProjectFromDir(candidateDir)
	}

	// Match by ID or Name across known projects
	for _, ref := range m.scanProjectsLocked() {
		if strings.EqualFold(ref.ID, q) || strings.EqualFold(ref.Name, q) {
			return loadProjectFromDir(ref.Dir)
		}
	}
	return nil, fmt.Errorf("未找到项目：%s", q)
}

func (m *Manager) upsertRecentLocked(p *Project) {
	ref := ProjectRef{
		ID:         p.ID,
		Name:       p.Name,
		Dir:        p.Dir,
		ItemCount:  len(p.Items),
		NoteCount:  len(p.Notes),
		TableCount: len(p.Tables),
		UpdatedAt:  p.UpdatedAt,
	}
	next := []ProjectRef{ref}
	for _, r := range m.cfg.RecentProjects {
		if r.ID == p.ID || strings.EqualFold(r.Dir, p.Dir) {
			continue
		}
		next = append(next, r)
		if len(next) >= 20 {
			break
		}
	}
	m.cfg.RecentProjects = next
}

// AddImageFile adds an existing local image file (regular PNG/JPG/WebP or round-trip handraw-mark PNG)
// into the currently active project.
func (m *Manager) AddImageFile(filePath string, dropPos *schema.Point) (*ProjectItem, error) {
	b, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	base := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	src := schema.SourceMeta{
		Kind:       "image",
		ImagePath:  filePath,
		CapturedAt: time.Now().Format(time.RFC3339),
	}
	return m.AddImageBytes(base, b, src, dropPos, nil)
}

// AddImageBytes adds image bytes into the active project, automatically preserving any
// embedded handraw-mark annotations if the PNG was previously exported by handraw-mark.
func (m *Manager) AddImageBytes(title string, data []byte, source schema.SourceMeta, dropPos *schema.Point, overrideDoc *schema.Document) (*ProjectItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}

	var doc *schema.Document
	var rawPNG []byte

	if overrideDoc != nil {
		dc := *overrideDoc
		doc = &dc
	}

	if schema.IsPNG(data) {
		if extractedDoc, extractedRaw, found, err := schema.ExtractPNG(data); err == nil && found && extractedDoc != nil {
			if doc == nil {
				doc = extractedDoc
			}
			if len(extractedRaw) > 0 {
				rawPNG = extractedRaw
			}
		}
	}

	var imgW, imgH int
	assetExt := ".png"
	if len(rawPNG) == 0 {
		if gw, gh, ok := detectGIFDimensions(data); ok {
			rawPNG = data
			imgW, imgH = gw, gh
			assetExt = ".gif"
		} else {
			var err error
			rawPNG, imgW, imgH, err = normalizeToPNG(data)
			if err != nil {
				return nil, err
			}
		}
	} else {
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(rawPNG)); err == nil {
			imgW, imgH = cfg.Width, cfg.Height
		}
	}

	if doc == nil {
		logicalW, logicalH, dpr := inferLogicalSize(imgW, imgH)
		if assetExt == ".gif" {
			logicalW, logicalH, dpr = imgW, imgH, 1
		}
		doc = &schema.Document{
			Version: schema.CurrentVersion,
			Canvas: schema.CanvasSpec{
				Width:            logicalW,
				Height:           logicalH,
				DevicePixelRatio: dpr,
				Frame:            "none",
				Title:            title,
			},
			Source:      source,
			Theme:       schema.DefaultTheme("balsamiq-warm"),
			Annotations: []schema.Annotation{},
		}
	}
	if doc.Canvas.Width <= 0 || doc.Canvas.Height <= 0 {
		logicalW, logicalH, dpr := inferLogicalSize(imgW, imgH)
		doc.Canvas.Width = logicalW
		doc.Canvas.Height = logicalH
		doc.Canvas.DevicePixelRatio = dpr
	}
	doc.Normalize()

	itemIdx := len(m.active.Items) + 1
	itemID := fmt.Sprintf("item-%d-%02d", time.Now().UnixMilli(), itemIdx)
	if strings.TrimSpace(title) == "" {
		title = fmt.Sprintf("截图 %02d", itemIdx)
	}
	assetRel := filepath.ToSlash(filepath.Join("assets", itemID+assetExt))
	assetAbs := filepath.Join(m.active.Dir, filepath.FromSlash(assetRel))
	if err := os.MkdirAll(filepath.Dir(assetAbs), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(assetAbs, rawPNG, 0o644); err != nil {
		return nil, err
	}

	// Normalize initial board display scale (ComfyUI/Figma-style world-space scale ~540px wide)
	// so multi-image boards naturally work at 80%~100% zoom while keeping full 2K/4K pixels lossless!
	initScale := 1.0
	if doc.Canvas.Width > 580 {
		initScale = math.Round((540.0/float64(doc.Canvas.Width))*100) / 100
		if initScale < 0.25 {
			initScale = 0.25
		}
		if initScale > 1.0 {
			initScale = 1.0
		}
	}
	bx, by := nextBoardSlot(m.active.Items, float64(doc.Canvas.Width)*initScale, float64(doc.Canvas.Height)*initScale)
	if dropPos != nil {
		bx = math.Round(dropPos.X)
		by = math.Round(dropPos.Y)
	}

	now := time.Now().Format(time.RFC3339)
	item := ProjectItem{
		ID:         itemID,
		Title:      title,
		AssetFile:  assetRel,
		BoardX:     bx,
		BoardY:     by,
		BoardScale: initScale,
		ZIndex:     m.nextZIndexLocked(),
		Doc:        *doc,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	m.active.Items = append(m.active.Items, item)
	m.active.UpdatedAt = now
	if err := saveProjectFile(m.active); err != nil {
		return nil, err
	}
	m.upsertRecentLocked(m.active)
	_ = m.saveWorkspaceConfigLocked()

	cp := item
	return &cp, nil
}

func parseHexRGBA(raw string, fallback color.RGBA) color.RGBA {
	s := strings.TrimSpace(strings.TrimPrefix(raw, "#"))
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return fallback
	}
	hexVal := func(b byte) (uint8, bool) {
		switch {
		case b >= '0' && b <= '9':
			return b - '0', true
		case b >= 'a' && b <= 'f':
			return b - 'a' + 10, true
		case b >= 'A' && b <= 'F':
			return b - 'A' + 10, true
		default:
			return 0, false
		}
	}
	parseByte := func(hi, lo byte) (uint8, bool) {
		a, ok1 := hexVal(hi)
		b, ok2 := hexVal(lo)
		return (a << 4) | b, ok1 && ok2
	}
	r, okR := parseByte(s[0], s[1])
	g, okG := parseByte(s[2], s[3])
	b, okB := parseByte(s[4], s[5])
	if !okR || !okG || !okB {
		return fallback
	}
	return color.RGBA{R: r, G: g, B: b, A: 255}
}

// AddBlankPage creates a standalone blank canvas page (default 1280x800 warm paper)
// backed by a crisp 1x PNG asset so Focus View, Board artboards, PPT slides, and lossless
// hmMk PNG export all work uniformly.
func (m *Manager) AddBlankPage(title string, width, height int, bgColor string, dropPos *schema.Point, afterItemID string) (*ProjectItem, error) {
	act := m.Active()
	if act == nil {
		return nil, errors.New("no active project")
	}

	if width <= 0 {
		width = 1280
	} else if width < 320 {
		width = 320
	} else if width > 4096 {
		width = 4096
	}
	if height <= 0 {
		height = 800
	} else if height < 240 {
		height = 240
	} else if height > 4096 {
		height = 4096
	}

	col := parseHexRGBA(bgColor, color.RGBA{R: 0xFF, G: 0xFD, B: 0xF9, A: 0xFF})
	rgba := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(rgba, rgba.Bounds(), &image.Uniform{C: col}, image.Point{}, draw.Src)

	var buf bytes.Buffer
	if err := png.Encode(&buf, rgba); err != nil {
		return nil, err
	}

	blankIdx := 1
	for _, it := range act.Items {
		if it.Doc.Source.Kind == "blank" {
			blankIdx++
		}
	}
	finalTitle := strings.TrimSpace(title)
	if finalTitle == "" {
		finalTitle = fmt.Sprintf("空白页 %02d", blankIdx)
	}

	source := schema.SourceMeta{
		Kind:       "blank",
		CapturedAt: time.Now().Format(time.RFC3339),
	}
	doc := schema.Document{
		Version: schema.CurrentVersion,
		Canvas: schema.CanvasSpec{
			Width:            width,
			Height:           height,
			DevicePixelRatio: 1,
			Frame:            "none",
			Title:            finalTitle,
		},
		Source:      source,
		Theme:       schema.DefaultTheme("balsamiq-warm"),
		Annotations: []schema.Annotation{},
	}

	item, err := m.AddImageBytes(finalTitle, buf.Bytes(), source, dropPos, &doc)
	if err != nil {
		return nil, err
	}

	m.InsertItemAfter(item.ID, afterItemID)

	return item, nil
}

// InsertItemAfter moves itemID right after afterItemID in the active project's slide order.
func (m *Manager) InsertItemAfter(itemID, afterItemID string) {
	afterItemID = strings.TrimSpace(afterItemID)
	if afterItemID == "" {
		return
	}
	latest := m.Active()
	if latest == nil {
		return
	}
	order := make([]string, 0, len(latest.Items))
	inserted := false
	for _, it := range latest.Items {
		if it.ID == itemID {
			continue
		}
		order = append(order, it.ID)
		if it.ID == afterItemID {
			order = append(order, itemID)
			inserted = true
		}
	}
	if inserted {
		_, _ = m.ReorderItems(order)
	}
}

func (m *Manager) GetItem(itemID string) (*ProjectItem, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	for i := range m.active.Items {
		if m.active.Items[i].ID == itemID {
			cp := m.active.Items[i]
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("未找到图片项：%s", itemID)
}

func (m *Manager) ReadItemAsset(itemID string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	for _, it := range m.active.Items {
		if it.ID == itemID {
			return os.ReadFile(filepath.Join(m.active.Dir, filepath.FromSlash(it.AssetFile)))
		}
	}
	return nil, fmt.Errorf("未找到图片资源：%s", itemID)
}

func (m *Manager) UpdateItemDoc(itemID string, doc schema.Document) (*ProjectItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	doc.Normalize()
	for i := range m.active.Items {
		if m.active.Items[i].ID == itemID {
			now := time.Now().Format(time.RFC3339)
			m.active.Items[i].Doc = doc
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

func (m *Manager) UpdateItemMeta(itemID string, title *string, boardX, boardY *float64) (*ProjectItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	for i := range m.active.Items {
		if m.active.Items[i].ID == itemID {
			if title != nil && strings.TrimSpace(*title) != "" {
				m.active.Items[i].Title = strings.TrimSpace(*title)
			}
			if boardX != nil {
				m.active.Items[i].BoardX = math.Round(*boardX)
			}
			if boardY != nil {
				m.active.Items[i].BoardY = math.Round(*boardY)
			}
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

func (m *Manager) UpdateBoardState(bs BoardState) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return errors.New("no active project")
	}
	m.active.Board = bs
	return saveProjectFile(m.active)
}

// AutoArrange neatly lays out all artboards on the Figma-style infinite board ("grid" or "row").
func (m *Manager) AutoArrange(mode string) (*Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	const gapX = 64.0
	const gapY = 84.0
	cols := 3
	if mode == "row" {
		cols = len(m.active.Items)
		if cols < 1 {
			cols = 1
		}
	}

	curX, curY := 60.0, 60.0
	rowMaxH := 0.0
	for i := range m.active.Items {
		it := &m.active.Items[i]
		sc := it.BoardScale
		if sc <= 0 {
			sc = 1
		}
		w := float64(it.Doc.Canvas.Width) * sc
		h := float64(it.Doc.Canvas.Height) * sc
		if w <= 0 {
			w = 540
		}
		if h <= 0 {
			h = 360
		}
		if i > 0 && i%cols == 0 {
			curX = 60.0
			curY += rowMaxH + gapY
			rowMaxH = 0
		}
		it.BoardX = math.Round(curX)
		it.BoardY = math.Round(curY)
		curX += w + gapX
		if h > rowMaxH {
			rowMaxH = h
		}
	}
	m.active.UpdatedAt = time.Now().Format(time.RFC3339)
	if err := saveProjectFile(m.active); err != nil {
		return nil, err
	}
	return cloneProject(m.active), nil
}

func (m *Manager) ReorderItems(itemIDs []string) (*Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	byID := make(map[string]ProjectItem, len(m.active.Items))
	for _, it := range m.active.Items {
		byID[it.ID] = it
	}
	seen := make(map[string]bool, len(m.active.Items))
	next := make([]ProjectItem, 0, len(m.active.Items))
	for _, id := range itemIDs {
		if seen[id] {
			continue
		}
		if it, ok := byID[id]; ok {
			next = append(next, it)
			seen[id] = true
		}
	}
	for _, it := range m.active.Items {
		if !seen[it.ID] {
			next = append(next, it)
		}
	}
	m.active.Items = next
	m.active.UpdatedAt = time.Now().Format(time.RFC3339)
	if err := saveProjectFile(m.active); err != nil {
		return nil, err
	}
	m.upsertRecentLocked(m.active)
	return cloneProject(m.active), nil
}

func (m *Manager) DeleteItem(itemID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return errors.New("no active project")
	}
	idx := -1
	for i := range m.active.Items {
		if m.active.Items[i].ID == itemID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("未找到图片项：%s", itemID)
	}
	assetRel := m.active.Items[idx].AssetFile
	m.active.Items = append(m.active.Items[:idx], m.active.Items[idx+1:]...)
	m.active.UpdatedAt = time.Now().Format(time.RFC3339)
	if assetRel != "" {
		// Move deleted asset to assets/.trash/ so Board Undo (Ctrl+Z) can restore deleted images cleanly!
		srcAbs := filepath.Join(m.active.Dir, filepath.FromSlash(assetRel))
		trashDir := filepath.Join(m.active.Dir, "assets", ".trash")
		if err := os.MkdirAll(trashDir, 0o755); err == nil {
			_ = os.Rename(srcAbs, filepath.Join(trashDir, filepath.Base(srcAbs)))
		}
	}
	if err := saveProjectFile(m.active); err != nil {
		return err
	}
	m.upsertRecentLocked(m.active)
	_ = m.saveWorkspaceConfigLocked()
	return nil
}

// RestoreBoardSnapshot restores the active project's board objects (Items, Notes, Tables, Sections)
// for instant, lossless Board Undo / Redo (including reviving soft-deleted image assets from .trash).
func (m *Manager) RestoreBoardSnapshot(snap Project) (*Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	trashDir := filepath.Join(m.active.Dir, "assets", ".trash")
	for _, it := range snap.Items {
		if it.AssetFile == "" {
			continue
		}
		dstAbs := filepath.Join(m.active.Dir, filepath.FromSlash(it.AssetFile))
		if _, err := os.Stat(dstAbs); os.IsNotExist(err) {
			trashed := filepath.Join(trashDir, filepath.Base(dstAbs))
			if _, terr := os.Stat(trashed); terr == nil {
				_ = os.MkdirAll(filepath.Dir(dstAbs), 0o755)
				_ = os.Rename(trashed, dstAbs)
			}
		}
	}

	if snap.Items == nil {
		snap.Items = []ProjectItem{}
	}
	if snap.Notes == nil {
		snap.Notes = []ProjectNote{}
	}
	if snap.Tables == nil {
		snap.Tables = []ProjectTable{}
	}
	if snap.Sections == nil {
		snap.Sections = []ProjectSection{}
	}
	m.active.Items = snap.Items
	m.active.Notes = snap.Notes
	m.active.Tables = snap.Tables
	m.active.Sections = snap.Sections
	m.active.UpdatedAt = time.Now().Format(time.RFC3339)

	if err := saveProjectFile(m.active); err != nil {
		return nil, err
	}
	m.upsertRecentLocked(m.active)
	_ = m.saveWorkspaceConfigLocked()
	return cloneProject(m.active), nil
}

// SaveItemExportPNG embeds round-trip scene metadata + raw asset PNG into renderedPNG
// and writes it to customPath (or the project's exports/ folder if customPath is empty).
func (m *Manager) SaveItemExportPNG(itemID string, doc schema.Document, renderedPNG []byte, customPath string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return "", errors.New("no active project")
	}
	var item *ProjectItem
	for i := range m.active.Items {
		if m.active.Items[i].ID == itemID {
			item = &m.active.Items[i]
			break
		}
	}
	if item == nil {
		return "", fmt.Errorf("未找到图片项：%s", itemID)
	}
	doc.Normalize()
	item.Doc = doc
	item.UpdatedAt = time.Now().Format(time.RFC3339)
	m.active.UpdatedAt = item.UpdatedAt
	_ = saveProjectFile(m.active)

	rawBg, _ := os.ReadFile(filepath.Join(m.active.Dir, filepath.FromSlash(item.AssetFile)))
	finalPNG, err := schema.EmbedPNG(renderedPNG, &doc, rawBg)
	if err != nil {
		return "", err
	}

	outPath := strings.TrimSpace(customPath)
	if outPath == "" {
		exportsDir := filepath.Join(m.active.Dir, "exports")
		_ = os.MkdirAll(exportsDir, 0o755)
		fname := sanitizeFileName(item.Title)
		if fname == "" {
			fname = item.ID
		}
		outPath = UniqueExportPNGPath(exportsDir, fname)
	} else if !strings.EqualFold(filepath.Ext(outPath), ".png") {
		outPath += ".png"
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(outPath, finalPNG, 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

// SaveStandaloneExportPNG writes a standalone PNG (such as a multi-image collage) directly
// into customPath or the active project's exports/ folder without overwriting existing files.
func (m *Manager) SaveStandaloneExportPNG(title string, pngBytes []byte, customPath string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return "", errors.New("no active project")
	}
	outPath := strings.TrimSpace(customPath)
	if outPath == "" {
		exportsDir := filepath.Join(m.active.Dir, "exports")
		_ = os.MkdirAll(exportsDir, 0o755)
		fname := sanitizeFileName(title)
		if fname == "" {
			fname = "collage"
		}
		outPath = UniqueExportPNGPath(exportsDir, fname)
	} else if !strings.EqualFold(filepath.Ext(outPath), ".png") {
		outPath += ".png"
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(outPath, pngBytes, 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

func nextBoardSlot(items []ProjectItem, w, h float64) (float64, float64) {
	if len(items) == 0 {
		return 60, 60
	}
	const gapX = 110.0
	const gapY = 140.0
	const maxRowW = 4600.0

	last := items[len(items)-1]
	lw := float64(last.Doc.Canvas.Width)
	if lw <= 0 {
		lw = 1280
	}
	nx := last.BoardX + lw + gapX
	ny := last.BoardY
	if nx+w > maxRowW {
		// Wrap onto next clean row below all existing items
		maxBottom := 60.0
		for _, it := range items {
			ih := float64(it.Doc.Canvas.Height)
			if ih <= 0 {
				ih = 800
			}
			if b := it.BoardY + ih; b > maxBottom {
				maxBottom = b
			}
		}
		nx = 60
		ny = maxBottom + gapY
	}
	return math.Round(nx), math.Round(ny)
}

func (m *Manager) DeleteProject(id string) (*Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	refs := m.scanProjectsLocked()
	var target *ProjectRef
	for i := range refs {
		if strings.EqualFold(refs[i].ID, id) {
			rc := refs[i]
			target = &rc
			break
		}
	}
	if target == nil {
		return nil, fmt.Errorf("未找到项目：%s", id)
	}

	// Remove from recent list
	nextRecent := make([]ProjectRef, 0, len(m.cfg.RecentProjects))
	for _, r := range m.cfg.RecentProjects {
		if !strings.EqualFold(r.ID, id) {
			nextRecent = append(nextRecent, r)
		}
	}
	m.cfg.RecentProjects = nextRecent

	// Only delete directory if it lives inside our managed workspace projects root;
	// for external user folders, remove from recent list without deleting user's folder.
	rel, relErr := filepath.Rel(m.rootDir, target.Dir)
	if relErr == nil && !strings.HasPrefix(rel, "..") && rel != "." {
		_ = os.RemoveAll(target.Dir)
	}

	if m.active != nil && strings.EqualFold(m.active.ID, id) {
		m.active = nil
		m.cfg.ActiveProjectID = ""
		rem := m.scanProjectsLocked()
		if len(rem) > 0 {
			if p, err := loadProjectFromDir(rem[0].Dir); err == nil {
				m.active = p
				m.cfg.ActiveProjectID = p.ID
			}
		}
		if m.active == nil {
			p, err := m.createProjectLocked(i18n.Get(m.cfg.UI.Language).DefaultProjectName, "")
			if err != nil {
				return nil, err
			}
			m.active = p
			m.cfg.ActiveProjectID = p.ID
		}
		m.upsertRecentLocked(m.active)
	}
	_ = m.saveWorkspaceConfigLocked()
	return cloneProject(m.active), nil
}

// AddNote creates a sticky note on the active project's Figma-style infinite board.
func (m *Manager) AddNote(note ProjectNote) (*ProjectNote, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	now := time.Now()
	if note.ID == "" {
		note.ID = fmt.Sprintf("note-%d", now.UnixNano())
	}
	if note.Width < 160 {
		note.Width = 560
	}
	if note.Height < 120 {
		note.Height = 380
	}
	if note.Color == "" {
		note.Color = "yellow"
	}
	if note.Font == "" {
		note.Font = "marker"
	}
	if note.FontSize <= 0 {
		note.FontSize = 68
	}
	ts := now.Format(time.RFC3339)
	if note.ZIndex == 0 {
		note.ZIndex = m.nextZIndexLocked()
	}
	note.CreatedAt = ts
	note.UpdatedAt = ts

	m.active.Notes = append(m.active.Notes, note)
	m.active.UpdatedAt = ts
	if err := saveProjectFile(m.active); err != nil {
		return nil, err
	}
	m.upsertRecentLocked(m.active)
	_ = m.saveWorkspaceConfigLocked()
	cp := note
	return &cp, nil
}

func (m *Manager) UpdateNote(note ProjectNote) (*ProjectNote, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	for i := range m.active.Notes {
		if m.active.Notes[i].ID == note.ID {
			cur := &m.active.Notes[i]
			cur.Title = note.Title
			cur.Text = note.Text
			cur.X = math.Round(note.X)
			cur.Y = math.Round(note.Y)
			if note.Width >= 140 {
				cur.Width = math.Round(note.Width)
			}
			if note.Height >= 100 {
				cur.Height = math.Round(note.Height)
			}
			if note.Color != "" {
				cur.Color = note.Color
			}
			if note.Font != "" {
				cur.Font = note.Font
			}
			if note.FontSize >= 12 && note.FontSize <= 180 {
				cur.FontSize = note.FontSize
			}
			if note.ZIndex != 0 {
				cur.ZIndex = note.ZIndex
			}
			if note.GroupID != "" || cur.GroupID != "" {
				// Keep existing GroupID unless explicitly patched via ApplyBoardBatch,
				// or update if caller supplied one.
				if note.GroupID != "" {
					cur.GroupID = note.GroupID
				}
			}
			ts := time.Now().Format(time.RFC3339)
			cur.UpdatedAt = ts
			m.active.UpdatedAt = ts
			if err := saveProjectFile(m.active); err != nil {
				return nil, err
			}
			cp := *cur
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("未找到贴纸：%s", note.ID)
}

func (m *Manager) DeleteNote(noteID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return errors.New("no active project")
	}
	idx := -1
	for i := range m.active.Notes {
		if m.active.Notes[i].ID == noteID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("未找到贴纸：%s", noteID)
	}
	m.active.Notes = append(m.active.Notes[:idx], m.active.Notes[idx+1:]...)
	m.active.UpdatedAt = time.Now().Format(time.RFC3339)
	if err := saveProjectFile(m.active); err != nil {
		return err
	}
	m.upsertRecentLocked(m.active)
	_ = m.saveWorkspaceConfigLocked()
	return nil
}

func loadProjectFromDir(dir string) (*Project, error) {
	manifest := filepath.Join(dir, ProjectManifestName)
	b, err := os.ReadFile(manifest)
	if err != nil {
		return nil, err
	}
	var p Project
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, err
	}
	p.Dir = dir
	if p.Items == nil {
		p.Items = []ProjectItem{}
	}
	if p.Notes == nil {
		p.Notes = []ProjectNote{}
	}
	if p.Tables == nil {
		p.Tables = []ProjectTable{}
	}
	if p.Sections == nil {
		p.Sections = []ProjectSection{}
	}
	for i := range p.Items {
		p.Items[i].Doc.Normalize()
	}
	return &p, nil
}

func saveProjectFile(p *Project) error {
	if p.Dir == "" {
		return errors.New("project dir is empty")
	}
	if err := os.MkdirAll(p.Dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(p.Dir, ProjectManifestName), b)
}

func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		// Windows fallback if destination is briefly held
		_ = os.Remove(tmp)
		return os.WriteFile(path, data, 0o644)
	}
	return nil
}

func cloneProject(p *Project) *Project {
	b, _ := json.Marshal(p)
	var cp Project
	_ = json.Unmarshal(b, &cp)
	return &cp
}

var invalidFileChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]+`)

func sanitizeFileName(s string) string {
	s = strings.TrimSpace(invalidFileChars.ReplaceAllString(s, "-"))
	s = strings.Trim(s, " .-")
	if len([]rune(s)) > 48 {
		s = string([]rune(s)[:48])
	}
	return s
}

// SaveItemExportGIF updates doc metadata and writes the composed animated GIF bytes
// to customPath (or the project's exports/ folder if customPath is empty).
func (m *Manager) SaveItemExportGIF(itemID string, doc schema.Document, renderedGIF []byte, customPath string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return "", errors.New("no active project")
	}
	var item *ProjectItem
	for i := range m.active.Items {
		if m.active.Items[i].ID == itemID {
			item = &m.active.Items[i]
			break
		}
	}
	if item == nil {
		return "", fmt.Errorf("未找到图片项：%s", itemID)
	}
	doc.Normalize()
	item.Doc = doc
	item.UpdatedAt = time.Now().Format(time.RFC3339)
	m.active.UpdatedAt = item.UpdatedAt
	_ = saveProjectFile(m.active)

	outPath := strings.TrimSpace(customPath)
	if outPath == "" {
		exportsDir := filepath.Join(m.active.Dir, "exports")
		_ = os.MkdirAll(exportsDir, 0o755)
		fname := sanitizeFileName(item.Title)
		if fname == "" {
			fname = item.ID
		}
		outPath = UniqueExportFilePath(exportsDir, fname, ".gif")
	} else if !strings.EqualFold(filepath.Ext(outPath), ".gif") {
		outPath += ".gif"
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(outPath, renderedGIF, 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

// SaveItemExportMP4 persists the latest annotation document and writes an MP4 video
// to exports/ (with unique filename collision avoidance) or a user-chosen path.
func (m *Manager) SaveItemExportMP4(itemID string, doc schema.Document, mp4Bytes []byte, customPath string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return "", errors.New("no active project")
	}
	var target *ProjectItem
	for i := range m.active.Items {
		if m.active.Items[i].ID == itemID {
			m.active.Items[i].Doc = doc
			m.active.Items[i].UpdatedAt = time.Now().Format(time.RFC3339)
			target = &m.active.Items[i]
			break
		}
	}
	if target == nil {
		return "", fmt.Errorf("未找到图片项：%s", itemID)
	}
	m.active.UpdatedAt = time.Now().Format(time.RFC3339)
	if err := saveProjectFile(m.active); err != nil {
		return "", err
	}

	outPath := strings.TrimSpace(customPath)
	if outPath == "" {
		exportsDir := filepath.Join(m.active.Dir, "exports")
		_ = os.MkdirAll(exportsDir, 0o755)
		fname := sanitizeFileName(target.Title)
		if fname == "" {
			fname = target.ID
		}
		outPath = UniqueExportFilePath(exportsDir, fname, ".mp4")
	} else if !strings.EqualFold(filepath.Ext(outPath), ".mp4") {
		outPath += ".mp4"
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(outPath, mp4Bytes, 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

// UniqueExportFilePath picks a non-colliding file path under dir by appending
// -2, -3, ... when <stem><ext> already exists.
func UniqueExportFilePath(dir, stem, ext string) string {
	clean := sanitizeFileName(stem)
	if clean == "" {
		clean = "export"
	}
	if ext != "" && !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	cand := filepath.Join(dir, clean+ext)
	if _, err := os.Stat(cand); os.IsNotExist(err) {
		return cand
	}
	for n := 2; n < 10000; n++ {
		cand = filepath.Join(dir, fmt.Sprintf("%s-%d%s", clean, n, ext))
		if _, err := os.Stat(cand); os.IsNotExist(err) {
			return cand
		}
	}
	return filepath.Join(dir, fmt.Sprintf("%s-%d%s", clean, time.Now().UnixNano(), ext))
}

// UniqueExportPNGPath picks a non-colliding .png path under dir by appending
// -2, -3, ... when <stem>.png already exists.
func UniqueExportPNGPath(dir, stem string) string {
	return UniqueExportFilePath(dir, stem, ".png")
}

func detectGIFDimensions(data []byte) (int, int, bool) {
	if !bytes.HasPrefix(data, []byte("GIF87a")) && !bytes.HasPrefix(data, []byte("GIF89a")) {
		return 0, 0, false
	}
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil || len(g.Image) == 0 {
		return 0, 0, false
	}
	w, h := g.Config.Width, g.Config.Height
	if w <= 0 || h <= 0 {
		b := g.Image[0].Bounds()
		w, h = b.Dx(), b.Dy()
	}
	if w <= 0 || h <= 0 {
		return 0, 0, false
	}
	return w, h, true
}

func normalizeToPNG(data []byte) ([]byte, int, int, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, fmt.Errorf("decode image: %w", err)
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if schema.IsPNG(data) {
		clean, err := schema.StripPNGMetadata(data)
		if err == nil {
			return clean, w, h, nil
		}
		return data, w, h, nil
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, 0, 0, err
	}
	return buf.Bytes(), w, h, nil
}

func inferLogicalSize(w, h int) (int, int, float64) {
	if w >= 2000 && w%2 == 0 && h%2 == 0 {
		return w / 2, h / 2, 2
	}
	return w, h, 1
}
