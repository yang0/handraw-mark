package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/yang0/handraw-mark/internal/applog"
	"github.com/yang0/handraw-mark/internal/capture"
	"github.com/yang0/handraw-mark/internal/i18n"
	"github.com/yang0/handraw-mark/internal/project"
	"github.com/yang0/handraw-mark/internal/render"
	"github.com/yang0/handraw-mark/internal/schema"
	"github.com/yang0/handraw-mark/internal/targets"
	"github.com/yang0/handraw-mark/internal/updater"
)

// ClipboardImage represents an image read from the OS clipboard ready to save into the active project.
type ClipboardImage struct {
	Title string
	PNG   []byte
}

// Host abstracts native desktop windows, file dialogs, floating orb, snip overlay, and clipboard.
type Host interface {
	OpenFileDialog() (string, error)
	OpenProjectFileDialog() (string, error)
	OpenDirectoryDialog() (string, error)
	SaveFileDialog(defaultName string) (string, error)
	CopyImageBytes(pngBytes []byte) error
	CopyText(text string) error
	ReadClipboardImages() ([]ClipboardImage, error)
	OpenFolder(path string) error
	StartFileDrag(paths []string) (bool, error)
	ShowMain(focusItemID string)
	ShowCaptureModal(mode string)
	StartSnip(mode string) error
	CloseSnip()
	CloseSnipKeepOrbHidden()
	RestoreOrb()
	SetFullscreen(fullscreen bool)
	SetLanguage(lang string)
	ToggleOrb()
	HideOrb()
	StartOrbDrag()
	ShowOrbMenu()
	IsOrbVisible() bool
	ApplyHotkeys(hk project.HotkeyConfig) []string
	Quit()
}

type nopHost struct{}

func (nopHost) OpenFileDialog() (string, error)            { return "", errors.New("desktop dialog unavailable") }
func (nopHost) OpenProjectFileDialog() (string, error)     { return "", errors.New("desktop dialog unavailable") }
func (nopHost) OpenDirectoryDialog() (string, error)       { return "", errors.New("desktop dialog unavailable") }
func (nopHost) SaveFileDialog(string) (string, error)      { return "", errors.New("desktop dialog unavailable") }
func (nopHost) CopyImageBytes([]byte) error                { return errors.New("clipboard unavailable") }
func (nopHost) CopyText(string) error                      { return errors.New("clipboard unavailable") }
func (nopHost) ReadClipboardImages() ([]ClipboardImage, error) {
	return nil, errors.New("clipboard unavailable")
}
func (nopHost) OpenFolder(string) error                    { return errors.New("open folder unavailable") }
func (nopHost) StartFileDrag([]string) (bool, error)       { return false, errors.New("native file drag unavailable") }
func (nopHost) ShowMain(string)                            {}
func (nopHost) ShowCaptureModal(string)                    {}
func (nopHost) StartSnip(string) error                     { return errors.New("desktop snip overlay unavailable in web mode") }
func (nopHost) CloseSnip()                                 {}
func (nopHost) CloseSnipKeepOrbHidden()                    {}
func (nopHost) RestoreOrb()                                {}
func (nopHost) SetFullscreen(bool)                         {}
func (nopHost) SetLanguage(string)                         {}
func (nopHost) ToggleOrb()                                 {}
func (nopHost) HideOrb()                                   {}
func (nopHost) StartOrbDrag()                              {}
func (nopHost) ShowOrbMenu()                               {}
func (nopHost) IsOrbVisible() bool                         { return false }
func (nopHost) ApplyHotkeys(project.HotkeyConfig) []string { return nil }
func (nopHost) Quit()                                      {}

type SnipSession struct {
	Mode        string               `json:"mode"` // region | window | scroll | gif
	GIFLabels   *i18n.GIFStrings     `json:"gifLabels,omitempty"`
	GIFToken    string               `json:"-"`
	SilentAdd   bool                 `json:"silentAdd"`
	RestoreMain bool                 `json:"-"`
	Shot        *capture.DesktopShot `json:"-"`
	X           int                  `json:"x"`
	Y           int                  `json:"y"`
	Width       int                  `json:"width"`
	Height      int                  `json:"height"`
	Windows     []targets.WindowInfo `json:"windows"`
}

type Server struct {
	mu           sync.RWMutex
	webFS        fs.FS
	host         Host
	projects     *project.Manager
	updater      *updater.Updater
	version      string
	initialFocus string // optional item ID to focus immediately on launch

	snip *SnipSession

	eventsMu sync.Mutex
	clients  map[chan string]struct{}

	dropMu      sync.Mutex
	recentDrops map[string]time.Time

	shuttingDown          bool
	stopCh                chan struct{}
	stopOnce              sync.Once
	onReleaseInstanceLock func()

	mux     *http.ServeMux
	httpSrv *http.Server
}

// SetReleaseInstanceLock registers a cleanup callback invoked right before an auto-update
// restarts the application so the newly launched process can acquire the single-instance lock.
func (s *Server) SetReleaseInstanceLock(fn func()) {
	s.mu.Lock()
	s.onReleaseInstanceLock = fn
	s.mu.Unlock()
}

// MarkShuttingDown marks the server as exiting, terminates SSE event streams,
// and releases any single-instance lock.
func (s *Server) MarkShuttingDown() {
	s.mu.Lock()
	s.shuttingDown = true
	release := s.onReleaseInstanceLock
	s.onReleaseInstanceLock = nil
	s.mu.Unlock()
	s.stopOnce.Do(func() {
		if s.stopCh != nil {
			close(s.stopCh)
		}
	})
	if release != nil {
		release()
	}
}

// Shutdown marks the server shutting down and gracefully stops the HTTP server within ctx.
func (s *Server) Shutdown(ctx context.Context) error {
	s.MarkShuttingDown()
	if s.httpSrv == nil {
		return nil
	}
	err := s.httpSrv.Shutdown(ctx)
	if err != nil {
		_ = s.httpSrv.Close()
	}
	return err
}

func New(webFS fs.FS, mgr *project.Manager) *Server {
	if mgr == nil {
		var err error
		mgr, err = project.NewManager("")
		if err != nil {
			panic(err)
		}
	}
	s := &Server{
		webFS:       webFS,
		host:        nopHost{},
		projects:    mgr,
		clients:     make(map[chan string]struct{}),
		recentDrops: make(map[string]time.Time),
		stopCh:      make(chan struct{}),
	}
	s.mux = http.NewServeMux()
	s.registerRoutes()
	return s
}

func (s *Server) Projects() *project.Manager { return s.projects }

func (s *Server) SetHost(h Host) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if h != nil {
		s.host = h
	}
}

// StartUpdater initializes the GitHub Releases auto-updater and runs periodic background checks.
func (s *Server) StartUpdater(ctx context.Context, version string) {
	u := updater.New(version, func(st updater.Status) {
		s.Emit("update_status", st)
	})
	s.mu.Lock()
	s.version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	s.updater = u
	s.mu.Unlock()
	u.StartBackground(ctx)
}

func (s *Server) updaterStatus() updater.Status {
	s.mu.RLock()
	u := s.updater
	s.mu.RUnlock()
	if u == nil {
		return updater.Status{State: "idle"}
	}
	return u.Status()
}

func (s *Server) Handler() http.Handler { return s.mux }

// Emit pushes a real-time SSE JSON event to both the Figma Project Board and the Floating Orb.
func (s *Server) Emit(eventType string, payload any) {
	data, err := json.Marshal(map[string]any{
		"type":    eventType,
		"payload": payload,
	})
	if err != nil {
		return
	}
	msg := string(data)
	s.eventsMu.Lock()
	defer s.eventsMu.Unlock()
	for ch := range s.clients {
		select {
		case ch <- msg:
		default:
		}
	}
}

// OpenPath loads either a project directory / project.hmark.json (switching active project)
// or an image file (adding it into the active project and focusing it in the editor).
func (s *Server) OpenPath(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		absPath = path
	}
	st, err := os.Stat(absPath)
	if err != nil {
		return err
	}
	if st.IsDir() || strings.EqualFold(filepath.Base(absPath), project.ProjectManifestName) {
		p, err := s.projects.SwitchProject(absPath)
		if err != nil {
			return err
		}
		s.mu.Lock()
		s.initialFocus = ""
		s.mu.Unlock()
		s.Emit("project_changed", p)
		return nil
	}

	item, err := s.projects.AddImageFile(absPath, nil)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.initialFocus = item.ID
	s.mu.Unlock()
	s.Emit("item_added", map[string]any{"item": item, "project": s.projects.Active()})
	return nil
}

// markDropIfFresh deduplicates simultaneous Wails native WindowFilesDropped and WebView2 HTML5 drop events.
func (s *Server) markDropIfFresh(name string, size int64) bool {
	key := strings.ToLower(strings.TrimSpace(filepath.Base(name))) + fmt.Sprintf("|%d", size)
	now := time.Now()
	s.dropMu.Lock()
	defer s.dropMu.Unlock()
	for k, t := range s.recentDrops {
		if now.Sub(t) > 3*time.Second {
			delete(s.recentDrops, k)
		}
	}
	if prev, ok := s.recentDrops[key]; ok && now.Sub(prev) < 2*time.Second {
		return false
	}
	s.recentDrops[key] = now
	return true
}

// HandleDroppedFiles imports one or more OS-dragged image files into the active project.
func (s *Server) HandleDroppedFiles(paths []string, source string) (int, *project.ProjectItem) {
	appendDropLog("native_window_files_dropped", map[string]any{"source": source, "paths": paths})
	added := 0
	var last *project.ProjectItem
	for _, p := range paths {
		ext := strings.ToLower(filepath.Ext(p))
		if ext == ".json" {
			if strings.EqualFold(filepath.Base(p), project.ProjectManifestName) {
				if proj, err := s.projects.SwitchProject(p); err == nil {
					s.Emit("project_changed", proj)
				}
			}
			continue
		}
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			if !s.markDropIfFresh(filepath.Base(p), st.Size()) {
				continue
			}
		}
		// Decode by actual image magic bytes (works for .png/.jpg/.jfif/.webp/.gif/.bmp AND extensionless WeChat temp files!)
		if it, err := s.projects.AddImageFile(p, nil); err == nil {
			added++
			last = it
			appendDropLog("native_drop_ok", map[string]any{"path": p, "itemId": it.ID})
		} else {
			appendDropLog("native_drop_err", map[string]any{"path": p, "error": err.Error()})
		}
	}
	if added > 0 {
		s.Emit("item_added", map[string]any{
			"count":   added,
			"item":    last,
			"source":  source,
			"project": s.projects.Active(),
		})
	}
	return added, last
}

// SetSnipSession stores the frozen desktop screenshot + visible windows for overlay.html.
func (s *Server) SetSnipSession(sess *SnipSession) {
	s.mu.Lock()
	s.snip = sess
	s.mu.Unlock()
}

func (s *Server) Listen(ctx context.Context, port int) (string, error) {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", err
	}
	s.httpSrv = &http.Server{Handler: s.mux}
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = s.httpSrv.Shutdown(shutCtx)
	}()
	go func() { _ = s.httpSrv.Serve(ln) }()
	return "http://" + ln.Addr().String(), nil
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/api/events", s.handleEvents)
	s.mux.HandleFunc("/api/workspace", s.handleWorkspace)
	s.mux.HandleFunc("/api/projects", s.handleCreateProject)
	s.mux.HandleFunc("/api/projects/pick-dir", s.handlePickProjectDir)
	s.mux.HandleFunc("/api/projects/switch", s.handleSwitchProject)
	s.mux.HandleFunc("/api/ui/state", s.handleUIState)
	s.mux.HandleFunc("/api/projects/delete", s.handleDeleteProject)
	s.mux.HandleFunc("/api/projects/open-dir", s.handleOpenProjectDir)
	s.mux.HandleFunc("/api/projects/open-file", s.handleOpenProjectFile)
	s.mux.HandleFunc("/api/projects/reveal", s.handleRevealProject)
	s.mux.HandleFunc("/api/projects/rename", s.handleRenameProject)
	s.mux.HandleFunc("/api/projects/arrange", s.handleArrangeProject)
	s.mux.HandleFunc("/api/projects/board-state", s.handleBoardState)
	s.mux.HandleFunc("/api/hotkeys", s.handleHotkeys)

	s.mux.HandleFunc("/api/notes", s.handleAddNote)
	s.mux.HandleFunc("/api/notes/update", s.handleUpdateNote)
	s.mux.HandleFunc("/api/notes/delete", s.handleDeleteNote)

	s.mux.HandleFunc("/api/orb/start-drag", s.handleOrbStartDrag)
	s.mux.HandleFunc("/api/orb/menu", s.handleOrbMenu)
	s.mux.HandleFunc("/api/orb/hide", s.handleOrbHide)
	s.mux.HandleFunc("/api/orb/paste", s.handleOrbPaste)

	s.mux.HandleFunc("/api/items/", s.handleItemAsset)
	s.mux.HandleFunc("/api/items/upload", s.handleUploadItem)
	s.mux.HandleFunc("/api/items/blank", s.handleAddBlankPage)
	s.mux.HandleFunc("/api/items/open-dialog", s.handleOpenImageDialog)
	s.mux.HandleFunc("/api/items/update-doc", s.handleUpdateItemDoc)
	s.mux.HandleFunc("/api/items/update-meta", s.handleUpdateItemMeta)
	s.mux.HandleFunc("/api/items/reorder", s.handleReorderItems)
	s.mux.HandleFunc("/api/items/delete", s.handleDeleteItem)
	s.mux.HandleFunc("/api/items/export", s.handleExportItem)
	s.mux.HandleFunc("/api/items/export-all", s.handleExportAll)
	s.mux.HandleFunc("/api/board/transfer", s.handleTransferBoardObjects)

	s.mux.HandleFunc("/api/clipboard", s.handleClipboard)
	s.mux.HandleFunc("/api/clipboard/text", s.handleClipboardText)
	s.mux.HandleFunc("/api/targets", s.handleTargets)
	s.mux.HandleFunc("/api/windows", s.handleWindows)
	s.mux.HandleFunc("/api/capture", s.handleCapture)

	s.mux.HandleFunc("/api/snip/start", s.handleSnipStart)
	s.mux.HandleFunc("/api/snip/meta", s.handleSnipMeta)
	s.mux.HandleFunc("/api/snip/screen.png", s.handleSnipScreen)
	s.mux.HandleFunc("/api/snip/commit", s.handleSnipCommit)
	s.mux.HandleFunc("/api/snip/cancel", s.handleSnipCancel)
	s.mux.HandleFunc("/api/gif", s.handleGIF)

	s.mux.HandleFunc("/api/host/action", s.handleHostAction)
	s.mux.HandleFunc("/api/update/status", s.handleUpdateStatus)
	s.mux.HandleFunc("/api/update/check", s.handleUpdateCheck)
	s.mux.HandleFunc("/api/update/apply", s.handleUpdateApply)
	s.registerDiagnosticRoutes()
	s.registerExtendedRoutes()
	s.mux.Handle("/", http.FileServer(http.FS(s.webFS)))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan string, 16)
	s.eventsMu.Lock()
	s.clients[ch] = struct{}{}
	s.eventsMu.Unlock()
	defer func() {
		s.eventsMu.Lock()
		delete(s.clients, ch)
		s.eventsMu.Unlock()
	}()

	_, _ = fmt.Fprintf(w, "data: {\"type\":\"connected\"}\n\n")
	flusher.Flush()

	ctx := r.Context()
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			_, _ = fmt.Fprintf(w, "data: {\"type\":\"server_shutdown\"}\n\n")
			flusher.Flush()
			return
		case <-ticker.C:
			_, _ = fmt.Fprintf(w, ": ping\n\n")
			flusher.Flush()
		case msg := <-ch:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		}
	}
}

func (s *Server) workspacePayload() map[string]any {
	s.mu.RLock()
	host := s.host
	focusID := s.initialFocus
	ver := s.version
	s.mu.RUnlock()

	upd := s.updaterStatus()
	if ver == "" && upd.CurrentVersion != "" {
		ver = upd.CurrentVersion
	}
	cfg := s.projects.Config()
	lang := s.projects.Language()
	ui := cfg.UI
	ui.Language = lang
	_, hasGIFHost := host.(gifHost)
	return map[string]any{
		"project":             s.projects.Active(),
		"projects":            s.projects.ListProjects(),
		"hotkeys":             cfg.Hotkeys,
		"aiConfig":            s.projects.AIImageConfig(),
		"orbVisible":          host.IsOrbVisible(),
		"gifSupported":        hasGIFHost && runtime.GOOS == "windows",
		"initialFocus":        focusID,
		"uiState":             ui,
		"language":            lang,
		"version":             ver,
		"defaultProjectsRoot": s.projects.RootDir(),
		"update":              upd,
	}
}

func (s *Server) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.updaterStatus())
}

func (s *Server) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.RLock()
	u := s.updater
	s.mu.RUnlock()
	if u == nil {
		writeJSON(w, http.StatusOK, updater.Status{State: "idle"})
		return
	}
	st, _ := u.Check(r.Context())
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleUpdateApply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.RLock()
	u := s.updater
	host := s.host
	s.mu.RUnlock()
	if u == nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "updater unavailable"})
		return
	}
	st := u.Status()
	if !st.HasUpdate || st.DownloadURL == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "no downloadable update available", "status": st})
		return
	}
	go func() {
		_ = u.DownloadAndApply(context.Background(), func() {
			s.MarkShuttingDown()
			if host != nil {
				host.Quit()
			}
		})
	}()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "status": u.Status()})
}

func (s *Server) handleWorkspace(w http.ResponseWriter, r *http.Request) {
	payload := s.workspacePayload()
	// Consume one-shot initialFocus after first read
	s.mu.Lock()
	s.initialFocus = ""
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Name            string `json:"name"`
		Dir             string `json:"dir"`
		ParentDir       string `json:"parentDir"`
		CreateSubfolder *bool  `json:"createSubfolder,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	targetDir := strings.TrimSpace(req.Dir)
	parentDir := strings.TrimSpace(req.ParentDir)
	if targetDir == "" && parentDir != "" {
		useSub := true
		if req.CreateSubfolder != nil {
			useSub = *req.CreateSubfolder
		}
		if useSub {
			sub := sanitizeFolderSlug(req.Name)
			if sub == "" {
				sub = "project-" + time.Now().Format("20060102-150405")
			}
			targetDir = filepath.Join(parentDir, sub)
			if _, err := os.Stat(filepath.Join(targetDir, project.ProjectManifestName)); err == nil {
				targetDir = filepath.Join(parentDir, sub+"-"+time.Now().Format("150405"))
			}
		} else {
			targetDir = parentDir
		}
	}
	p, err := s.projects.CreateProject(req.Name, targetDir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if parentDir != "" {
		s.projects.SaveUIState(nil, nil, nil, nil, &parentDir)
	}
	s.Emit("project_changed", p)
	writeJSON(w, http.StatusOK, s.workspacePayload())
}

func sanitizeFolderSlug(name string) string {
	s := strings.TrimSpace(name)
	for _, ch := range []string{"<", ">", ":", "\"", "/", "\\", "|", "?", "*"} {
		s = strings.ReplaceAll(s, ch, "-")
	}
	s = strings.Trim(s, ". -_")
	return s
}

func (s *Server) handlePickProjectDir(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	dir, err := host.OpenDirectoryDialog()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if strings.TrimSpace(dir) == "" {
		writeJSON(w, http.StatusOK, map[string]any{"canceled": true})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "dir": dir})
}

func (s *Server) handleUIState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Language           *string `json:"language,omitempty"`
		ViewMode           *string `json:"viewMode,omitempty"`
		ActiveItemID       *string `json:"activeItemId,omitempty"`
		SlideRailCollapsed *bool   `json:"slideRailCollapsed,omitempty"`
		LastProjectParent  *string `json:"lastProjectParent,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	ui := s.projects.SaveUIState(req.Language, req.ViewMode, req.ActiveItemID, req.SlideRailCollapsed, req.LastProjectParent)
	if req.Language != nil {
		s.mu.RLock()
		host := s.host
		s.mu.RUnlock()
		host.SetLanguage(ui.Language)
		s.Emit("language_changed", map[string]any{"language": ui.Language})
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "uiState": ui, "language": ui.Language})
}

func (s *Server) handleSwitchProject(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		IDOrPath string `json:"idOrPath"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	p, err := s.projects.SwitchProject(req.IDOrPath)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", p)
	writeJSON(w, http.StatusOK, s.workspacePayload())
}

func (s *Server) handleOpenProjectDir(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	dir, err := host.OpenDirectoryDialog()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if dir == "" {
		writeJSON(w, http.StatusOK, map[string]any{"canceled": true})
		return
	}
	// If folder already has project.hmark.json, open it; otherwise create a new project inside it
	var p *project.Project
	if _, statErr := os.Stat(filepath.Join(dir, project.ProjectManifestName)); statErr == nil {
		p, err = s.projects.SwitchProject(dir)
	} else {
		p, err = s.projects.CreateProject(filepath.Base(dir), dir)
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", p)
	writeJSON(w, http.StatusOK, s.workspacePayload())
}

func (s *Server) handleOpenProjectFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	chosen, err := host.OpenProjectFileDialog()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if chosen == "" {
		writeJSON(w, http.StatusOK, map[string]any{"canceled": true})
		return
	}
	p, err := s.projects.SwitchProject(chosen)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", p)
	writeJSON(w, http.StatusOK, s.workspacePayload())
}

func (s *Server) handleDeleteProject(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	p, err := s.projects.DeleteProject(req.ID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", p)
	writeJSON(w, http.StatusOK, s.workspacePayload())
}

func (s *Server) handleAddNote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var note project.ProjectNote
	if err := json.NewDecoder(r.Body).Decode(&note); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	created, err := s.projects.AddNote(note)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "note": created, "savedAt": time.Now().Format("15:04:05")})
}

func (s *Server) handleUpdateNote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var note project.ProjectNote
	if err := json.NewDecoder(r.Body).Decode(&note); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	updated, err := s.projects.UpdateNote(note)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "note": updated, "savedAt": time.Now().Format("15:04:05")})
}

func (s *Server) handleDeleteNote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if err := s.projects.DeleteNote(req.ID); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "savedAt": time.Now().Format("15:04:05")})
}

func (s *Server) handleOrbStartDrag(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	host.StartOrbDrag()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleOrbMenu(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	go host.ShowOrbMenu()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleOrbHide(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	host.HideOrb()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// PasteClipboardToProject reads one or more images from the OS clipboard and saves them into the active project.
func (s *Server) PasteClipboardToProject() (int, error) {
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	imgs, err := host.ReadClipboardImages()
	if err != nil {
		return 0, err
	}
	var lastItem *project.ProjectItem
	added := 0
	for _, ci := range imgs {
		if len(ci.PNG) == 0 {
			continue
		}
		title := strings.TrimSpace(ci.Title)
		if title == "" {
			title = "剪贴板贴图 " + time.Now().Format("15-04-05")
		}
		item, addErr := s.projects.AddImageBytes(title, ci.PNG, schema.SourceMeta{
			Kind:        "clipboard",
			WindowTitle: title,
			CapturedAt:  time.Now().Format(time.RFC3339),
		}, nil, nil)
		if addErr == nil && item != nil {
			lastItem = item
			added++
		}
	}
	if added == 0 {
		return 0, errors.New("剪贴板里当前没有可导入的图片")
	}
	s.Emit("item_added", map[string]any{
		"count":   added,
		"item":    lastItem,
		"source":  "orb",
		"project": s.projects.Active(),
	})
	return added, nil
}

func (s *Server) handleOrbPaste(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	added, err := s.PasteClipboardToProject()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "count": added, "project": s.projects.Active()})
}

func (s *Server) handleRevealProject(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	p := s.projects.Active()
	if p == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "no active project"})
		return
	}
	var req struct {
		Sub  string `json:"sub"`
		Path string `json:"path"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req)
	}

	dir := p.Dir
	switch strings.TrimSpace(strings.ToLower(req.Sub)) {
	case "exports":
		dir = filepath.Join(p.Dir, "exports")
		_ = os.MkdirAll(dir, 0o755)
	case "assets":
		dir = filepath.Join(p.Dir, "assets")
		_ = os.MkdirAll(dir, 0o755)
	}

	target := dir
	if req.Path != "" && filepath.IsAbs(req.Path) {
		cleanReq := filepath.Clean(req.Path)
		cleanDir := filepath.Clean(dir)
		if strings.EqualFold(filepath.Dir(cleanReq), cleanDir) {
			if st, err := os.Stat(cleanReq); err == nil && !st.IsDir() {
				target = cleanReq
			}
		}
	}

	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	if err := host.OpenFolder(target); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error(), "dir": dir})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "dir": dir, "target": target})
}

func (s *Server) handleRenameProject(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	p, err := s.projects.RenameProject(req.Name)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", p)
	writeJSON(w, http.StatusOK, s.workspacePayload())
}

func (s *Server) handleArrangeProject(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Mode string `json:"mode"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	p, err := s.projects.AutoArrange(req.Mode)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", p)
	writeJSON(w, http.StatusOK, s.workspacePayload())
}

func (s *Server) handleBoardState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var bs project.BoardState
	if err := json.NewDecoder(r.Body).Decode(&bs); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	_ = s.projects.UpdateBoardState(bs)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleHotkeys(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, s.projects.Config().Hotkeys)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var hk project.HotkeyConfig
	if err := json.NewDecoder(r.Body).Decode(&hk); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if err := s.projects.UpdateHotkeys(hk); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	warnings := host.ApplyHotkeys(hk)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "hotkeys": hk, "warnings": warnings})
}

// GET /api/items/{id}/asset
func (s *Server) handleItemAsset(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/api/items/")
	parts := strings.Split(trimmed, "/")
	if len(parts) != 2 || parts[1] != "asset" {
		http.NotFound(w, r)
		return
	}
	b, err := s.projects.ReadItemAsset(parts[0])
	if err != nil {
		http.NotFound(w, r)
		return
	}
	contentType := "image/png"
	if len(b) >= 4 && string(b[:4]) == "GIF8" {
		contentType = "image/gif"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}

func (s *Server) handleUploadItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Name        string   `json:"name"`
		Base64      string   `json:"base64"`
		BoardX      *float64 `json:"boardX,omitempty"`
		BoardY      *float64 `json:"boardY,omitempty"`
		AfterItemID string   `json:"afterItemId,omitempty"`
		Source      string   `json:"source,omitempty"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 80<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	data, err := decodeDataURLOrBase64(req.Base64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if req.Source == "orb" || req.Source == "main" {
		if !s.markDropIfFresh(req.Name, int64(len(data))) {
			// Already imported moments ago via native WindowFilesDropped; return current workspace cleanly
			writeJSON(w, http.StatusOK, s.workspacePayload())
			return
		}
	}
	title := strings.TrimSuffix(filepath.Base(req.Name), filepath.Ext(req.Name))
	var dropPos *schema.Point
	if req.BoardX != nil && req.BoardY != nil {
		dropPos = &schema.Point{X: *req.BoardX, Y: *req.BoardY}
	}
	item, err := s.projects.AddImageBytes(title, data, schema.SourceMeta{
		Kind:       "image",
		ImagePath:  req.Name,
		CapturedAt: time.Now().Format(time.RFC3339),
	}, dropPos, nil)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if req.AfterItemID != "" {
		s.projects.InsertItemAfter(item.ID, req.AfterItemID)
	}
	s.Emit("item_added", map[string]any{"count": 1, "item": item, "source": req.Source, "project": s.projects.Active()})
	res := s.workspacePayload()
	res["addedItem"] = item
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAddBlankPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Title       string   `json:"title"`
		Width       int      `json:"width"`
		Height      int      `json:"height"`
		BgColor     string   `json:"bgColor"`
		BoardX      *float64 `json:"boardX"`
		BoardY      *float64 `json:"boardY"`
		AfterItemID string   `json:"afterItemId"`
	}
	if r.Body != nil {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if len(strings.TrimSpace(string(body))) > 0 {
			if err := json.Unmarshal(body, &req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
		}
	}
	var dropPos *schema.Point
	if req.BoardX != nil && req.BoardY != nil {
		dropPos = &schema.Point{X: *req.BoardX, Y: *req.BoardY}
	}
	item, err := s.projects.AddBlankPage(req.Title, req.Width, req.Height, req.BgColor, dropPos, req.AfterItemID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("item_added", map[string]any{"count": 1, "item": item, "source": "blank", "project": s.projects.Active()})
	res := s.workspacePayload()
	res["addedItem"] = item
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleOpenImageDialog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	chosen, err := host.OpenFileDialog()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if chosen == "" {
		writeJSON(w, http.StatusOK, map[string]any{"canceled": true})
		return
	}
	if strings.EqualFold(filepath.Base(chosen), project.ProjectManifestName) {
		p, err := s.projects.SwitchProject(chosen)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.Emit("project_changed", p)
		writeJSON(w, http.StatusOK, s.workspacePayload())
		return
	}
	item, err := s.projects.AddImageFile(chosen, nil)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("item_added", map[string]any{"count": 1, "item": item, "project": s.projects.Active()})
	res := s.workspacePayload()
	res["addedItem"] = item
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleUpdateItemDoc(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ItemID string          `json:"itemId"`
		Doc    schema.Document `json:"doc"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	item, err := s.projects.UpdateItemDoc(req.ItemID, req.Doc)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "item": item})
}

func (s *Server) handleUpdateItemMeta(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ItemID string   `json:"itemId"`
		Title  *string  `json:"title,omitempty"`
		BoardX *float64 `json:"boardX,omitempty"`
		BoardY *float64 `json:"boardY,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	item, err := s.projects.UpdateItemMeta(req.ItemID, req.Title, req.BoardX, req.BoardY)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "item": item})
}

func (s *Server) handleReorderItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ItemIDs []string `json:"itemIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	proj, err := s.projects.ReorderItems(req.ItemIDs)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", proj)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "project": proj})
}

func (s *Server) handleDeleteItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ItemID string `json:"itemId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if err := s.projects.DeleteItem(req.ItemID); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", s.projects.Active())
	writeJSON(w, http.StatusOK, s.workspacePayload())
}

func (s *Server) handleExportItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	type gifSegmentReq struct {
		StartFrame       int    `json:"startFrame"`
		EndFrame         int    `json:"endFrame"`
		OverlayPNGBase64 string `json:"overlayPngBase64"`
		OffsetX          int    `json:"offsetX,omitempty"`
		OffsetY          int    `json:"offsetY,omitempty"`
	}
	var req struct {
		ItemID           string              `json:"itemId"`
		Title            string              `json:"title,omitempty"`
		Doc              schema.Document     `json:"doc"`
		PNGBase64        string              `json:"pngBase64"`
		MP4Base64        string              `json:"mp4Base64,omitempty"`
		OverlayPNGBase64 string              `json:"overlayPngBase64,omitempty"`
		OffsetX          int                 `json:"offsetX,omitempty"`
		OffsetY          int                 `json:"offsetY,omitempty"`
		Segments         []gifSegmentReq     `json:"segments,omitempty"`
		GIFEdit          *schema.GIFEditSpec `json:"gifEdit,omitempty"`
		Format           string              `json:"format,omitempty"`
		SaveAs           bool                `json:"saveAs"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 120<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	isMP4Export := strings.EqualFold(strings.TrimSpace(req.Format), "mp4")
	isGIFExport := !isMP4Export && strings.EqualFold(strings.TrimSpace(req.Format), "gif")
	if !isMP4Export && !isGIFExport {
		if it, err := s.projects.GetItem(req.ItemID); err == nil && strings.HasSuffix(strings.ToLower(it.AssetFile), ".gif") && (req.OverlayPNGBase64 != "" || len(req.Segments) > 0) {
			isGIFExport = true
		}
	}

	customPath := ""
	if req.SaveAs {
		s.mu.RLock()
		host := s.host
		s.mu.RUnlock()
		ext := ".png"
		if isMP4Export {
			ext = ".mp4"
		} else if isGIFExport {
			ext = ".gif"
		}
		defaultName := "handraw-marked" + ext
		if it, err := s.projects.GetItem(req.ItemID); err == nil && it.Title != "" {
			defaultName = it.Title + ext
		}
		if chosen, err := host.SaveFileDialog(defaultName); err == nil {
			if chosen == "" {
				writeJSON(w, http.StatusOK, map[string]any{"canceled": true})
				return
			}
			customPath = chosen
		}
	}

	if isMP4Export {
		var mp4Bytes []byte
		if req.MP4Base64 != "" {
			var err error
			mp4Bytes, err = decodeDataURLOrBase64(req.MP4Base64)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
		} else {
			rawGIF, err := s.projects.ReadItemAsset(req.ItemID)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
			editSpec := req.GIFEdit
			if editSpec == nil {
				editSpec = req.Doc.GIFEdit
			}
			opts := capture.GIFComposeOptions{}
			if editSpec != nil {
				opts.TrimStart = editSpec.TrimStart
				opts.TrimEnd = editSpec.TrimEnd
				opts.Speed = editSpec.Speed
			}
			for _, seg := range req.Segments {
				var ovBytes []byte
				if seg.OverlayPNGBase64 != "" {
					ovBytes, err = decodeDataURLOrBase64(seg.OverlayPNGBase64)
					if err != nil {
						writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
						return
					}
				}
				opts.Segments = append(opts.Segments, capture.GIFOverlaySegment{
					StartFrame: seg.StartFrame,
					EndFrame:   seg.EndFrame,
					OverlayPNG: ovBytes,
					OffsetX:    seg.OffsetX,
					OffsetY:    seg.OffsetY,
				})
			}
			composedGIF := rawGIF
			if len(opts.Segments) > 0 || opts.TrimStart > 0 || opts.TrimEnd > 0 || (opts.Speed > 0 && opts.Speed != 1) {
				composedGIF, err = capture.ComposeAnnotatedGIFWithOptions(rawGIF, opts)
				if err != nil {
					writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
					return
				}
			}
			mp4Bytes, err = capture.ConvertGIFToMP4ViaFFmpeg(composedGIF)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
		}
		outPath, err := s.projects.SaveItemExportMP4(req.ItemID, req.Doc, mp4Bytes, customPath)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": outPath, "format": "mp4"})
		return
	}

	if isGIFExport {
		rawGIF, err := s.projects.ReadItemAsset(req.ItemID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		editSpec := req.GIFEdit
		if editSpec == nil {
			editSpec = req.Doc.GIFEdit
		}
		opts := capture.GIFComposeOptions{}
		if editSpec != nil {
			opts.TrimStart = editSpec.TrimStart
			opts.TrimEnd = editSpec.TrimEnd
			opts.Speed = editSpec.Speed
		}
		if len(req.Segments) > 0 {
			for _, seg := range req.Segments {
				var ovBytes []byte
				if seg.OverlayPNGBase64 != "" {
					ovBytes, err = decodeDataURLOrBase64(seg.OverlayPNGBase64)
					if err != nil {
						writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
						return
					}
				}
				opts.Segments = append(opts.Segments, capture.GIFOverlaySegment{
					StartFrame: seg.StartFrame,
					EndFrame:   seg.EndFrame,
					OverlayPNG: ovBytes,
					OffsetX:    seg.OffsetX,
					OffsetY:    seg.OffsetY,
				})
			}
		} else {
			overlayRaw := req.OverlayPNGBase64
			if overlayRaw == "" {
				overlayRaw = req.PNGBase64
			}
			if overlayRaw != "" {
				overlayBytes, decErr := decodeDataURLOrBase64(overlayRaw)
				if decErr != nil {
					writeJSON(w, http.StatusBadRequest, map[string]any{"error": decErr.Error()})
					return
				}
				opts.Segments = append(opts.Segments, capture.GIFOverlaySegment{
					StartFrame: 0,
					EndFrame:   1 << 30,
					OverlayPNG: overlayBytes,
					OffsetX:    req.OffsetX,
					OffsetY:    req.OffsetY,
				})
			}
		}
		composedGIF, err := capture.ComposeAnnotatedGIFWithOptions(rawGIF, opts)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		outPath, err := s.projects.SaveItemExportGIF(req.ItemID, req.Doc, composedGIF, customPath)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": outPath, "format": "gif"})
		return
	}

	pngBytes, err := decodeDataURLOrBase64(req.PNGBase64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	var outPath string
	if strings.TrimSpace(req.ItemID) == "" {
		title := strings.TrimSpace(req.Title)
		if title == "" {
			title = strings.TrimSpace(req.Doc.Canvas.Title)
		}
		outPath, err = s.projects.SaveStandaloneExportPNG(title, pngBytes, customPath)
	} else {
		outPath, err = s.projects.SaveItemExportPNG(req.ItemID, req.Doc, pngBytes, customPath)
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": outPath, "format": "png"})
}

func (s *Server) handleTransferBoardObjects(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req project.TransferRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	res, err := s.projects.TransferFromProject(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", map[string]any{"project": res.Project})
	payload := s.workspacePayload()
	payload["transfer"] = map[string]any{
		"addedItemIds":  res.AddedItemIDs,
		"addedNoteIds":  res.AddedNoteIDs,
		"addedTableIds": res.AddedTableIDs,
		"moved":         res.Moved,
		"count":         res.Count,
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleExportAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	p := s.projects.Active()
	if p == nil || len(p.Items) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "当前项目暂无图片可导出"})
		return
	}

	var exported []string
	for i, it := range p.Items {
		rawBg, err := s.projects.ReadItemAsset(it.ID)
		if err != nil {
			continue
		}
		doc := it.Doc
		outBytes, err := render.RenderHeadlessPNG(r.Context(), s.webFS, &doc, rawBg)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": fmt.Sprintf("导出 %s 失败: %v", it.Title, err)})
			return
		}
		exportsDir := filepath.Join(p.Dir, "exports")
		_ = os.MkdirAll(exportsDir, 0o755)
		outPath := project.UniqueExportPNGPath(exportsDir, fmt.Sprintf("%02d-%s", i+1, sanitizeExportTitle(it.Title)))
		if err := os.WriteFile(outPath, outBytes, 0o644); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		exported = append(exported, outPath)
	}
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	_ = host.OpenFolder(filepath.Join(p.Dir, "exports"))
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"count":    len(exported),
		"dir":      filepath.Join(p.Dir, "exports"),
		"exported": exported,
	})
}

func sanitizeExportTitle(s string) string {
	s = strings.TrimSpace(s)
	repl := strings.NewReplacer("/", "-", "\\", "-", ":", "-", "*", "-", "?", "-", "\"", "-", "<", "-", ">", "-", "|", "-")
	s = repl.Replace(s)
	if s == "" {
		return "shot"
	}
	return s
}

// handleClipboardText copies plain UTF-8 text (e.g. active/recent project directory path)
// into the OS clipboard so Wails WebView and browser sessions can copy reliably.
func (s *Server) handleClipboardText(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	txt := strings.TrimSpace(req.Text)
	if txt == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "复制文本不能为空"})
		return
	}
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	if err := host.CopyText(txt); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleClipboard(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.mu.RLock()
		host := s.host
		s.mu.RUnlock()
		imgs, err := host.ReadClipboardImages()
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		out := make([]map[string]any, 0, len(imgs))
		for _, ci := range imgs {
			if len(ci.PNG) == 0 {
				continue
			}
			mime := "image/png"
			if len(ci.PNG) >= 6 && (string(ci.PNG[:6]) == "GIF87a" || string(ci.PNG[:6]) == "GIF89a") {
				mime = "image/gif"
			}
			out = append(out, map[string]any{
				"title":   ci.Title,
				"dataUrl": "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(ci.PNG),
			})
		}
		if len(out) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "剪贴板里当前没有图片"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "images": out})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	type clipGIFSegmentReq struct {
		StartFrame       int    `json:"startFrame"`
		EndFrame         int    `json:"endFrame"`
		OverlayPNGBase64 string `json:"overlayPngBase64"`
		OffsetX          int    `json:"offsetX,omitempty"`
		OffsetY          int    `json:"offsetY,omitempty"`
	}
	var req struct {
		ItemID           string              `json:"itemId,omitempty"`
		PNGBase64        string              `json:"pngBase64,omitempty"`
		OverlayPNGBase64 string              `json:"overlayPngBase64,omitempty"`
		OffsetX          int                 `json:"offsetX,omitempty"`
		OffsetY          int                 `json:"offsetY,omitempty"`
		Segments         []clipGIFSegmentReq `json:"segments,omitempty"`
		GIFEdit          *schema.GIFEditSpec `json:"gifEdit,omitempty"`
		Format           string              `json:"format,omitempty"`
		HasAnnotations   *bool               `json:"hasAnnotations,omitempty"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 80<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	isGIFCopy := strings.EqualFold(strings.TrimSpace(req.Format), "gif")
	if !isGIFCopy && req.ItemID != "" {
		if it, err := s.projects.GetItem(req.ItemID); err == nil && strings.HasSuffix(strings.ToLower(it.AssetFile), ".gif") {
			isGIFCopy = true
		}
	}

	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()

	if isGIFCopy && req.ItemID != "" {
		rawGIF, err := s.projects.ReadItemAsset(req.ItemID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		finalGIF := rawGIF
		hasEdit := req.GIFEdit != nil && (req.GIFEdit.TrimStart > 0 || req.GIFEdit.TrimEnd > 0 || (req.GIFEdit.Speed > 0 && req.GIFEdit.Speed != 1))
		needCompose := len(req.Segments) > 0 || req.OverlayPNGBase64 != "" || hasEdit
		if len(req.Segments) == 0 && !hasEdit && req.HasAnnotations != nil && !*req.HasAnnotations && req.OffsetX == 0 && req.OffsetY == 0 {
			needCompose = false
		}
		if needCompose {
			opts := capture.GIFComposeOptions{}
			if req.GIFEdit != nil {
				opts.TrimStart = req.GIFEdit.TrimStart
				opts.TrimEnd = req.GIFEdit.TrimEnd
				opts.Speed = req.GIFEdit.Speed
			}
			if len(req.Segments) > 0 {
				for _, seg := range req.Segments {
					var ovBytes []byte
					if seg.OverlayPNGBase64 != "" {
						ovBytes, err = decodeDataURLOrBase64(seg.OverlayPNGBase64)
						if err != nil {
							writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
							return
						}
					}
					opts.Segments = append(opts.Segments, capture.GIFOverlaySegment{
						StartFrame: seg.StartFrame,
						EndFrame:   seg.EndFrame,
						OverlayPNG: ovBytes,
						OffsetX:    seg.OffsetX,
						OffsetY:    seg.OffsetY,
					})
				}
			} else if req.OverlayPNGBase64 != "" {
				overlayBytes, decErr := decodeDataURLOrBase64(req.OverlayPNGBase64)
				if decErr != nil {
					writeJSON(w, http.StatusBadRequest, map[string]any{"error": decErr.Error()})
					return
				}
				opts.Segments = append(opts.Segments, capture.GIFOverlaySegment{
					StartFrame: 0,
					EndFrame:   1 << 30,
					OverlayPNG: overlayBytes,
					OffsetX:    req.OffsetX,
					OffsetY:    req.OffsetY,
				})
			}
			composedGIF, err := capture.ComposeAnnotatedGIFWithOptions(rawGIF, opts)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
			finalGIF = composedGIF
		}
		if err := host.CopyImageBytes(finalGIF); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "format": "gif"})
		return
	}

	pngData, err := decodeDataURLOrBase64(req.PNGBase64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if err := host.CopyImageBytes(pngData); err != nil {
		applog.Errorf("CLIP", "POST /api/clipboard png copy failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "format": "png"})
}

func (s *Server) handleTargets(w http.ResponseWriter, r *http.Request) {
	list, _ := targets.LoadRegistry()
	writeJSON(w, http.StatusOK, map[string]any{"targets": list})
}

func (s *Server) handleWindows(w http.ResponseWriter, r *http.Request) {
	wins, _ := targets.ListWindows()
	writeJSON(w, http.StatusOK, map[string]any{"windows": wins})
}

func (s *Server) handleCapture(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Query       string `json:"query"`
		WindowTitle string `json:"windowTitle"`
		Width       int    `json:"width"`
		Height      int    `json:"height"`
		WaitMs      int    `json:"waitMs"`
		ClickText   string `json:"clickText"`
		FullPage    bool   `json:"fullPage"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	var capRes *capture.CaptureResult
	var err error
	title := strings.TrimSpace(req.Query)

	if strings.TrimSpace(req.WindowTitle) != "" {
		wins, _ := targets.ListWindows()
		var matched *targets.WindowInfo
		q := strings.ToLower(strings.TrimSpace(req.WindowTitle))
		for i := range wins {
			if strings.Contains(strings.ToLower(wins[i].Title), q) {
				wc := wins[i]
				matched = &wc
				break
			}
		}
		if matched == nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "未找到匹配的窗口：" + req.WindowTitle})
			return
		}
		title = matched.Title
		capRes, err = capture.CaptureWindow(*matched)
	} else {
		disc := targets.Discover(req.Query)
		if !disc.Matched {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "未识别目标：" + req.Query})
			return
		}
		switch disc.Method {
		case "registry_web_app":
			url, cleanup, lErr := capture.LaunchWebApp(r.Context(), disc.LaunchWebCmd, 25*time.Second)
			if lErr != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": lErr.Error()})
				return
			}
			defer cleanup()
			capRes, err = capture.CaptureWeb(r.Context(), capture.WebOptions{
				URL: url, Width: req.Width, Height: req.Height, WaitMs: req.WaitMs, ClickText: req.ClickText, FullPage: req.FullPage,
			})
		case "url", "registry_web":
			capRes, err = capture.CaptureWeb(r.Context(), capture.WebOptions{
				URL: disc.ResolvedURL, Width: req.Width, Height: req.Height, WaitMs: req.WaitMs, ClickText: req.ClickText, FullPage: req.FullPage,
			})
		case "open_window":
			title = disc.Window.Title
			capRes, err = capture.CaptureWindow(*disc.Window)
		default:
			err = fmt.Errorf("暂不支持直接抓取类型：%s", disc.Method)
		}
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	if capRes.PageTitle != "" {
		title = capRes.PageTitle
	}
	if req.FullPage && title != "" {
		title += "（整页）"
	}

	doc := &schema.Document{
		Version: schema.CurrentVersion,
		Canvas: schema.CanvasSpec{
			Width:            capRes.Width,
			Height:           capRes.Height,
			DevicePixelRatio: capRes.DPR,
			Frame:            "none",
			Title:            title,
		},
		Source: schema.SourceMeta{
			Kind:        capRes.SourceKind,
			URL:         capRes.SourceURL,
			WindowTitle: capRes.PageTitle,
			CapturedAt:  time.Now().Format(time.RFC3339),
		},
		Theme:       schema.DefaultTheme("balsamiq-warm"),
		Annotations: []schema.Annotation{},
	}
	doc.Normalize()

	item, err := s.projects.AddImageBytes(title, capRes.PNG, doc.Source, nil, doc)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	s.Emit("item_added", map[string]any{"count": 1, "item": item, "source": "capture", "project": s.projects.Active()})
	res := s.workspacePayload()
	res["addedItem"] = item
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleSnipStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Mode   string `json:"mode"`   // region | window | scroll | gif
		Source string `json:"source"` // orb | main
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Mode == "" {
		req.Mode = "region"
	}
	startMode := req.Mode
	if strings.EqualFold(strings.TrimSpace(req.Source), "orb") && !strings.HasSuffix(startMode, ":orb") {
		startMode += ":orb"
	}
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	if err := host.StartSnip(startMode); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleSnipMeta(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	sess := s.snip
	s.mu.RUnlock()
	if sess == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "no active snip session"})
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

func (s *Server) handleSnipScreen(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	sess := s.snip
	s.mu.RUnlock()
	if sess == nil || sess.Shot == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(sess.Shot.PNG)
}

func (s *Server) handleSnipCommit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		X                  int                 `json:"x"`
		Y                  int                 `json:"y"`
		W                  int                 `json:"w"`
		H                  int                 `json:"h"`
		Title              string              `json:"title"`
		Action             string              `json:"action"` // add | edit | copy
		SelectionID        string              `json:"selectionId,omitempty"`
		WindowHandle       uintptr             `json:"windowHandle,omitempty"`
		AnnotatedPNGBase64 string              `json:"annotatedPngBase64,omitempty"`
		Annotations        []schema.Annotation `json:"annotations,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	s.mu.RLock()
	sess := s.snip
	host := s.host
	s.mu.RUnlock()
	if sess == nil || sess.Shot == nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "no active snip session"})
		return
	}

	if sess.Mode == "gif" || req.Action == "gif" {
		if req.Action != "gif" || req.SelectionID == "" || sess.GIFToken == "" || req.SelectionID != sess.GIFToken {
			writeJSON(w, http.StatusConflict, map[string]any{"error": "no matching GIF selection"})
			return
		}
		s.startGIF(w, host, sess, req.X, req.Y, req.W, req.H)
		return
	}

	if req.Action == "scroll" {
		// Universal Current-Window Scrolling Long Screenshot!
		absX := sess.X + req.X
		absY := sess.Y + req.Y
		wPx := req.W
		hPx := req.H
		title := strings.TrimSpace(req.Title)
		if title == "" {
			title = "滚动长图 " + time.Now().Format("15-04-05")
		}
		winHandle := req.WindowHandle
		restoreMain := sess.RestoreMain

		host.CloseSnipKeepOrbHidden()
		s.SetSnipSession(nil)

		go func() {
			defer host.RestoreOrb()
			// Let the overlay finish closing so the target window is completely unobstructed
			time.Sleep(240 * time.Millisecond)
			scrollCtx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			s.Emit("scroll_capture_progress", map[string]any{"status": "running", "frames": 0, "title": title})
			res, err := capture.CaptureScrollingRegion(scrollCtx, capture.ScrollOptions{
				X:             absX,
				Y:             absY,
				Width:         wPx,
				Height:        hPx,
				WindowHandle:  winHandle,
				MaxFrames:     28,
				MaxHeight:     22000,
				WheelNotches:  4,
				SettleDelayMs: 300,
				Title:         title,
			}, func(frame int) {
				s.Emit("scroll_capture_progress", map[string]any{"status": "running", "frames": frame, "title": title})
			})
			if err != nil || res == nil || len(res.PNG) == 0 {
				msg := "滚动截屏失败"
				if err != nil {
					msg += "：" + err.Error()
				}
				s.Emit("scroll_capture_progress", map[string]any{"status": "error", "error": msg})
				if restoreMain {
					host.ShowMain("")
				}
				return
			}
			item, addErr := s.projects.AddImageBytes(title, res.PNG, schema.SourceMeta{
				Kind:        "scroll",
				WindowTitle: title,
				CapturedAt:  time.Now().Format(time.RFC3339),
			}, nil, nil)
			if addErr != nil {
				s.Emit("scroll_capture_progress", map[string]any{"status": "error", "error": addErr.Error()})
				if restoreMain {
					host.ShowMain("")
				}
				return
			}
			s.Emit("item_added", map[string]any{
				"count":     1,
				"item":      item,
				"source":    "scroll",
				"frames":    res.FrameCount,
				"height":    res.Height,
				"stoppedBy": res.StoppedBy,
				"project":   s.projects.Active(),
			})
			if restoreMain {
				host.ShowMain("")
			}
		}()

		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "scrolling": true})
		return
	}

	if req.Action == "copy" {
		var copyBytes []byte
		if strings.TrimSpace(req.AnnotatedPNGBase64) != "" {
			decoded, decErr := decodeDataURLOrBase64(req.AnnotatedPNGBase64)
			if decErr != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": decErr.Error()})
				return
			}
			copyBytes = decoded
		} else {
			if req.WindowHandle != 0 {
				if wRes, wErr := capture.CaptureWindow(targets.WindowInfo{Handle: req.WindowHandle, Title: req.Title}); wErr == nil && len(wRes.PNG) > 0 {
					copyBytes = wRes.PNG
				}
			}
			if len(copyBytes) == 0 {
				var cropErr error
				copyBytes, cropErr = capture.CropPNG(sess.Shot.PNG, req.X, req.Y, req.W, req.H)
				if cropErr != nil {
					writeJSON(w, http.StatusBadRequest, map[string]any{"error": cropErr.Error()})
					return
				}
			}
		}
		// Copy to OS clipboard BEFORE closing the snip overlay so the moment the overlay
		// disappears, the image is guaranteed to already be in the clipboard for immediate Ctrl+V.
		if err := host.CopyImageBytes(copyBytes); err != nil {
			applog.Errorf("CLIP", "snip copy failed: %v", err)
			s.Emit("clipboard_copied", map[string]any{"source": "snip", "ok": false, "error": err.Error()})
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		host.CloseSnip()
		s.SetSnipSession(nil)
		s.Emit("clipboard_copied", map[string]any{"source": "snip", "ok": true})
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "copied": true})
		return
	}

	var cropped []byte
	var err error
	if req.WindowHandle != 0 && len(req.Annotations) == 0 {
		// Try crisp PrintWindow first for clean window isolation; fall back to desktop crop.
		if wRes, wErr := capture.CaptureWindow(targets.WindowInfo{Handle: req.WindowHandle, Title: req.Title}); wErr == nil && len(wRes.PNG) > 0 {
			cropped = wRes.PNG
		}
	}
	if len(cropped) == 0 {
		cropped, err = capture.CropPNG(sess.Shot.PNG, req.X, req.Y, req.W, req.H)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
	}

	host.CloseSnip()
	s.SetSnipSession(nil)

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "截屏 " + time.Now().Format("15-04-05")
	}
	srcMeta := schema.SourceMeta{
		Kind:        "window",
		WindowTitle: title,
		CapturedAt:  time.Now().Format(time.RFC3339),
	}
	var overrideDoc *schema.Document
	if len(req.Annotations) > 0 && req.W > 0 && req.H > 0 {
		overrideDoc = &schema.Document{
			Version: schema.CurrentVersion,
			Canvas: schema.CanvasSpec{
				Width:            req.W,
				Height:           req.H,
				DevicePixelRatio: 1,
				Frame:            "none",
				Title:            title,
			},
			Source:      srcMeta,
			Theme:       schema.DefaultTheme("balsamiq-warm"),
			Annotations: req.Annotations,
		}
	}
	item, err := s.projects.AddImageBytes(title, cropped, srcMeta, nil, overrideDoc)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	s.Emit("item_added", map[string]any{"count": 1, "item": item, "source": "snip", "project": s.projects.Active()})
	if req.Action == "edit" {
		host.ShowMain(item.ID)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "item": item})
}

func (s *Server) handleSnipCancel(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	sess := s.snip
	host := s.host
	s.mu.RUnlock()
	token := r.URL.Query().Get("selectionId")
	if sess != nil && sess.Mode == "gif" {
		if recorder, ok := host.(gifHost); ok && r.Method == http.MethodPost && token != "" && token == sess.GIFToken {
			recorder.CancelGIFSelection(sess)
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	if token != "" && sess == nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	restoreMain := sess != nil && sess.Mode == "scroll" && sess.RestoreMain
	host.CloseSnip()
	s.SetSnipSession(nil)
	if restoreMain {
		host.ShowMain("")
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleHostAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Action     string `json:"action"`
		ItemID     string `json:"itemId,omitempty"`
		Mode       string `json:"mode,omitempty"`
		Fullscreen bool   `json:"fullscreen,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()

	switch req.Action {
	case "show-main":
		host.ShowMain(req.ItemID)
	case "open-fullpage-modal":
		host.ShowCaptureModal("fullpage")
	case "open-window-modal":
		host.ShowCaptureModal("window")
	case "toggle-orb":
		host.ToggleOrb()
	case "set-fullscreen":
		host.SetFullscreen(req.Fullscreen)
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "unknown action: " + req.Action})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "orbVisible": host.IsOrbVisible()})
}

func decodeDataURLOrBase64(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if idx := strings.Index(s, ","); idx >= 0 && strings.HasPrefix(s[:idx], "data:") {
		s = s[idx+1:]
	}
	return base64.StdEncoding.DecodeString(s)
}
