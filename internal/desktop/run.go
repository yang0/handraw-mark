//go:build !nogui

package desktop

import (
	"crypto/rand"
	_ "embed"
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/yang0/handraw-mark/internal/applog"
	"github.com/yang0/handraw-mark/internal/capture"
	"github.com/yang0/handraw-mark/internal/i18n"
	"github.com/yang0/handraw-mark/internal/project"
	"github.com/yang0/handraw-mark/internal/server"
	"github.com/yang0/handraw-mark/internal/targets"
)

//go:embed icon.png
var embeddedAppIcon []byte

//go:embed tray.png
var embeddedTrayIcon []byte

type wailsHost struct {
	app        *application.App
	srv        *server.Server
	addr       string
	version    string
	mainWin    *application.WebviewWindow
	orbWin     *application.WebviewWindow
	snipWin    *application.WebviewWindow
	tray       *application.SystemTray
	hotkeys         *multiHotkeyManager
	quitting        atomic.Bool
	quitOnce        sync.Once
	orbMenuOpen     atomic.Bool
	orbVisible      atomic.Bool
	snipLock        sync.Mutex
	gif             atomic.Pointer[gifRecording]
	saveBoundsForce func()
}

func (h *wailsHost) windowTitle(appName string) string {
	v := strings.TrimPrefix(strings.TrimSpace(h.version), "v")
	if v == "" {
		return appName
	}
	return appName + " v" + v
}

func (h *wailsHost) curNS() i18n.NativeStrings {
	if h.srv != nil && h.srv.Projects() != nil {
		return i18n.Get(h.srv.Projects().Language())
	}
	return i18n.Get(i18n.DefaultLang)
}

func (h *wailsHost) defaultProjectDialogDir() string {
	candidates := []string{}
	if h.srv != nil && h.srv.Projects() != nil {
		if active := h.srv.Projects().Active(); active != nil && active.Dir != "" {
			candidates = append(candidates, filepath.Dir(active.Dir))
		}
		if lp := strings.TrimSpace(h.srv.Projects().Config().UI.LastProjectParent); lp != "" {
			candidates = append(candidates, lp)
		}
		if root := strings.TrimSpace(h.srv.Projects().RootDir()); root != "" {
			candidates = append(candidates, root)
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates, home)
	}
	for _, c := range candidates {
		c = filepath.Clean(c)
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return c
		}
	}
	return ""
}

func (h *wailsHost) OpenFileDialog() (string, error) {
	ns := h.curNS()
	dlg := h.app.Dialog.OpenFile().
		SetTitle(ns.DialogOpenImageTitle).
		AddFilter(ns.DialogOpenImageFilter, "*.png;*.jpg;*.jpeg;*.webp;*.json")
	if h.mainWin != nil {
		dlg.AttachToWindow(h.mainWin)
	}
	res, err := dlg.PromptForSingleSelection()
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "cancel") {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(res), nil
}

func (h *wailsHost) OpenProjectFileDialog() (string, error) {
	ns := h.curNS()
	dlg := h.app.Dialog.OpenFile().
		SetTitle(ns.DialogOpenProjTitle).
		AddFilter(ns.DialogOpenProjFilter, "*.hmark.json;*.json")
	if h.mainWin != nil {
		dlg.AttachToWindow(h.mainWin)
	}
	if dir := h.defaultProjectDialogDir(); dir != "" {
		dlg.SetDirectory(dir)
	}
	res, err := dlg.PromptForSingleSelection()
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "cancel") {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(res), nil
}

func (h *wailsHost) OpenDirectoryDialog() (string, error) {
	ns := h.curNS()
	dlg := h.app.Dialog.OpenFile().
		SetTitle(ns.DialogPickDirTitle).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		CanCreateDirectories(true)
	if h.mainWin != nil {
		dlg.AttachToWindow(h.mainWin)
	}
	if dir := h.defaultProjectDialogDir(); dir != "" {
		dlg.SetDirectory(dir)
	}
	res, err := dlg.PromptForSingleSelection()
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "cancel") {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(res), nil
}

func (h *wailsHost) SaveFileDialog(defaultName string) (string, error) {
	ns := h.curNS()
	dlg := h.app.Dialog.SaveFile().SetFilename(defaultName)
	if strings.HasSuffix(strings.ToLower(defaultName), ".gif") {
		lang := i18n.DefaultLang
		if h.srv != nil && h.srv.Projects() != nil {
			lang = h.srv.Projects().Language()
		}
		dlg.SetMessage(i18n.GIF(lang).Save).AddFilter("GIF (*.gif)", "*.gif")
	} else if strings.HasSuffix(strings.ToLower(defaultName), ".mp4") {
		dlg.SetMessage("保存 MP4 视频").AddFilter("MP4 (*.mp4)", "*.mp4")
	} else {
		dlg.SetMessage(ns.DialogSavePNGTitle).AddFilter(ns.DialogSavePNGFilter, "*.png")
	}
	if h.mainWin != nil {
		dlg.AttachToWindow(h.mainWin)
	}
	res, err := dlg.PromptForSingleSelection()
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "cancel") {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(res), nil
}

func (h *wailsHost) CopyImageBytes(pngBytes []byte) error {
	return CopyImageBytes(pngBytes)
}

func (h *wailsHost) CopyText(text string) error {
	return CopyText(text)
}

func (h *wailsHost) ReadClipboardImages() ([]server.ClipboardImage, error) {
	lang := i18n.DefaultLang
	if h.srv != nil && h.srv.Projects() != nil {
		lang = h.srv.Projects().Language()
	}
	return ReadClipboardImages(lang)
}

func (h *wailsHost) OpenFolder(path string) error {
	return OpenFolder(path)
}

func (h *wailsHost) StartFileDrag(paths []string) (bool, error) {
	var dropped bool
	var dragErr error
	application.InvokeSync(func() {
		dropped, dragErr = StartNativeFileDrag(paths)
	})
	return dropped, dragErr
}

func (h *wailsHost) restoreOrbTopmostLocked() {
	if h.quitting.Load() || !h.orbVisible.Load() || h.gif.Load() != nil {
		return
	}
	if h.orbWin == nil {
		h.createOrbWindowLocked()
	}
	if h.orbWin != nil {
		h.orbWin.Show()
		hwnd := uintptr(h.orbWin.NativeWindow())
		showNativeTopmostWindow(hwnd)
	}
}

func (h *wailsHost) ShowMain(focusItemID string) {
	if h.quitting.Load() {
		return
	}
	application.InvokeSync(func() {
		if h.quitting.Load() {
			return
		}
		if h.mainWin != nil {
			if h.mainWin.IsMinimised() {
				h.mainWin.UnMinimise()
			}
			h.mainWin.Show()
			h.mainWin.Focus()
			bringNativeWindowToFront(uintptr(h.mainWin.NativeWindow()))
		}
		h.restoreOrbTopmostLocked()
	})
	if focusItemID != "" && !h.quitting.Load() {
		h.srv.Emit("focus_item", map[string]any{"itemId": focusItemID})
	}
}

func (h *wailsHost) ShowCaptureModal(mode string) {
	h.ShowMain("")
	h.srv.Emit("open_capture_modal", map[string]any{"mode": mode})
}

func (h *wailsHost) IsOrbVisible() bool {
	return h.orbVisible.Load()
}

func (h *wailsHost) Quit() {
	h.requestQuit("host_quit")
}

func (h *wailsHost) requestQuit(source string) {
	h.quitting.Store(true)
	h.quitOnce.Do(func() {
		go h.performQuit(source)
	})
}

func (h *wailsHost) performQuit(source string) {
	applog.Infof("APP", "开始优雅退出流程 source=%s", source)
	h.abortGIFOnShutdown()
	if h.hotkeys != nil {
		h.hotkeys.Stop()
	}

	var windowsToClose []*application.WebviewWindow
	if h.app != nil {
		application.InvokeSync(func() {
			if h.saveBoundsForce != nil && h.mainWin != nil {
				h.saveBoundsForce()
			}
			if rec := h.gif.Swap(nil); rec != nil && rec.window != nil {
				hwnd := uintptr(rec.window.NativeWindow())
				rec.window.Hide()
				hideNativeWindow(hwnd)
				windowsToClose = append(windowsToClose, rec.window)
			}
			if w := h.snipWin; w != nil {
				h.snipWin = nil
				hwnd := uintptr(w.NativeWindow())
				w.Hide()
				hideNativeWindow(hwnd)
				windowsToClose = append(windowsToClose, w)
			}
			if w := h.orbWin; w != nil {
				h.orbWin = nil
				hwnd := uintptr(w.NativeWindow())
				w.Hide()
				hideNativeWindow(hwnd)
				windowsToClose = append(windowsToClose, w)
			}
			if w := h.mainWin; w != nil {
				h.mainWin = nil
				hwnd := uintptr(w.NativeWindow())
				w.Hide()
				hideNativeWindow(hwnd)
				windowsToClose = append(windowsToClose, w)
			}
		})
	}

	// Close every WebviewWindow while the Wails message loop & windows map are still live
	// so WebView2's ShuttingDown() + WM_CLOSE + DestroyWindow complete before App.cleanup().
	for _, w := range windowsToClose {
		h.closeWindowAndWait(w, 1200*time.Millisecond)
	}

	if h.srv != nil {
		h.srv.MarkShuttingDown()
	}

	if h.app != nil {
		applog.Infof("APP", "所有窗口已释放，请求退出主消息循环")
		h.app.Quit()
	}
}

func (h *wailsHost) closeWindowAndWait(w *application.WebviewWindow, timeout time.Duration) {
	if w == nil || h.app == nil {
		return
	}
	id := w.ID()
	name := w.Name()
	w.Close()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, exists := h.app.Window.GetByID(id); !exists {
			applog.Infof("APP", "窗口已安全关闭 name=%s id=%d", name, id)
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	applog.Warnf("APP", "等待窗口关闭超时，移除引用继续退出 name=%s id=%d", name, id)
	h.app.Window.Remove(id)
}

func (h *wailsHost) createOrbWindowLocked() {
	if h.orbWin != nil {
		return
	}
	cfg := h.srv.Projects().Config()
	orbW, orbH := 262, 64
	orbX, orbY := cfg.OrbX, cfg.OrbY
	if orbX <= 0 && orbY <= 0 {
		if prim := h.app.Screen.GetPrimary(); prim != nil && prim.WorkArea.Width > 0 {
			orbX = prim.WorkArea.X + prim.WorkArea.Width - orbW - 28
			orbY = prim.WorkArea.Y + prim.WorkArea.Height - orbH - 48
		} else {
			orbX = 1120
			orbY = 740
		}
	}
	h.orbWin = h.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       "orb",
		Title:                      "handraw-mark-orb",
		URL:                        h.addr + "/orb.html",
		Width:                      orbW,
		Height:                     orbH,
		Frameless:                  true,
		AlwaysOnTop:                true,
		DisableResize:              true,
		Hidden:                     false,
		EnableFileDrop:             true,
		DefaultContextMenuDisabled: true,
		InitialPosition:            application.WindowXY,
		X:                          orbX,
		Y:                          orbY,
		BackgroundType:             application.BackgroundTypeTransparent,
		BackgroundColour:           application.NewRGBA(0, 0, 0, 0),
		Windows: application.WindowsWindow{
			HiddenOnTaskbar:                   true,
			DisableFramelessWindowDecorations: true,
		},
	})
	h.orbWin.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		files := e.Context().DroppedFiles()
		if len(files) > 0 {
			h.srv.HandleDroppedFiles(files, "orb")
		}
	})
	h.orbWin.OnWindowEvent(events.Common.WindowDidMove, func(*application.WindowEvent) {
		if h.quitting.Load() || h.orbWin == nil || !h.orbVisible.Load() {
			return
		}
		x, y := h.orbWin.Position()
		if x > -10000 && y > -10000 {
			h.srv.Projects().SaveOrbState(true, x, y)
		}
	})
}

func (h *wailsHost) hideOrbInternal() {
	if h.quitting.Load() {
		return
	}
	var x, y int
	application.InvokeSync(func() {
		if h.quitting.Load() {
			return
		}
		if h.orbWin != nil {
			x, y = h.orbWin.Position()
			hwnd := uintptr(h.orbWin.NativeWindow())
			h.orbWin.Hide()
			hideNativeWindow(hwnd)
			h.orbWin.Close()
			h.orbWin = nil
		}
		h.orbVisible.Store(false)
	})
	h.srv.Projects().SaveOrbState(false, x, y)
	h.srv.Emit("orb_visibility", map[string]any{"visible": false})
}

func (h *wailsHost) showOrbInternal() {
	if h.quitting.Load() {
		return
	}
	var x, y int
	application.InvokeSync(func() {
		if h.quitting.Load() {
			return
		}
		h.orbVisible.Store(true)
		h.restoreOrbTopmostLocked()
		if h.orbWin != nil {
			x, y = h.orbWin.Position()
		}
	})
	h.srv.Projects().SaveOrbState(true, x, y)
	h.srv.Emit("orb_visibility", map[string]any{"visible": true})
}

func (h *wailsHost) ToggleOrb() {
	if h.orbVisible.Load() {
		h.hideOrbInternal()
	} else {
		h.showOrbInternal()
	}
}

func (h *wailsHost) HideOrb() {
	h.hideOrbInternal()
}

func (h *wailsHost) StartOrbDrag() {
	if h.quitting.Load() {
		return
	}
	application.InvokeSync(func() {
		if h.quitting.Load() || h.orbWin == nil {
			return
		}
		hwnd := uintptr(h.orbWin.NativeWindow())
		startNativeWindowDrag(hwnd)
	})
}

func (h *wailsHost) ShowOrbMenu() {
	if h.quitting.Load() || !h.orbMenuOpen.CompareAndSwap(false, true) {
		return
	}
	defer h.orbMenuOpen.Store(false)

	var cmd int
	lang := i18n.DefaultLang
	if h.srv != nil && h.srv.Projects() != nil {
		lang = h.srv.Projects().Language()
	}
	application.InvokeSync(func() {
		if h.quitting.Load() || h.orbWin == nil {
			return
		}
		hwnd := uintptr(h.orbWin.NativeWindow())
		cmd = showOrbContextMenu(hwnd, lang)
	})
	switch cmd {
	case orbCmdSnipRegion:
		go func() { _ = h.StartSnip("region:orb") }()
	case orbCmdSnipWindow:
		go func() {
			if _, err := h.srv.PasteClipboardToProject(); err != nil {
				log.Println("paste clipboard failed:", err)
			}
		}()
	case orbCmdFullPage:
		go func() { _ = h.StartSnip("scroll:orb") }()
	case orbCmdGIF:
		go func() { _ = h.StartSnip("gif:orb") }()
	case orbCmdOpenMain:
		h.ShowMain("")
	case orbCmdOpenLogs:
		applog.Infof("LOG", "User opened diagnostic logs from orb menu")
		go func() { _ = OpenFolder(applog.LogPath()) }()
	case orbCmdHideOrb:
		h.HideOrb()
	case orbCmdQuit:
		h.requestQuit("orb_menu")
	}
}

func (h *wailsHost) StartSnip(mode string) error {
	if h.quitting.Load() {
		return errors.New("程序正在退出")
	}
	h.snipLock.Lock()
	defer h.snipLock.Unlock()
	if h.cleanupStaleGIF() != nil {
		gifDebugLog("StartSnip(%s) rejected: active GIF recording open", mode)
		return errors.New("已有正在进行的 GIF 录制")
	}
	fromOrb := false
	if strings.HasSuffix(mode, ":orb") {
		fromOrb = true
		mode = strings.TrimSuffix(mode, ":orb")
	}
	if mode == "" {
		mode = "region"
	}
	applog.Infof("SNIP", "StartSnip mode=%s fromOrb=%v", mode, fromOrb)
	var gifToken string
	var gifLabels *i18n.GIFStrings
	if mode == "gif" && runtime.GOOS != "windows" {
		return errors.New("GIF recording requires the Windows desktop app")
	}
	if runtime.GOOS == "windows" && h.gif.Load() == nil {
		gifToken = rand.Text()
		labels := i18n.GIF(h.srv.Projects().Language())
		gifLabels = &labels
	}

	// Briefly hide the floating orb (and main window in scroll mode) so target windows underneath are exposed cleanly.
	orbWasVisible := h.orbVisible.Load()
	mainWasVisible := false
	application.InvokeSync(func() {
		if orbWasVisible && h.orbWin != nil {
			hwnd := uintptr(h.orbWin.NativeWindow())
			h.orbWin.Hide()
			hideNativeWindow(hwnd)
		}
		if h.mainWin != nil && h.mainWin.IsVisible() && !h.mainWin.IsMinimised() {
			mainWasVisible = true
		}
		if mode == "scroll" && h.mainWin != nil {
			h.mainWin.Hide()
		}
	})
	if orbWasVisible || mode == "scroll" {
		time.Sleep(140 * time.Millisecond)
	}

	shot, err := capture.CaptureFullDesktop()
	if err != nil {
		applog.Errorf("SNIP", "StartSnip(%s): CaptureFullDesktop failed: %v", mode, err)
		if orbWasVisible {
			application.InvokeSync(func() { h.restoreOrbTopmostLocked() })
		}
		return err
	}

	rawWins, _ := targets.ListWindows()
	var filtered []targets.WindowInfo
	for _, w := range rawWins {
		// Exclude our own overlay/orb windows from snap targets
		if strings.Contains(w.Title, "handraw-mark-orb") || strings.Contains(w.Title, "handraw-mark-snip") {
			continue
		}
		if w.Width < 80 || w.Height < 60 {
			continue
		}
		// Convert virtual screen coordinates into frozen-image coordinates
		w.X -= shot.X
		w.Y -= shot.Y
		filtered = append(filtered, w)
	}

	session := &server.SnipSession{
		Mode:        mode,
		GIFLabels:   gifLabels,
		GIFToken:    gifToken,
		SilentAdd:   fromOrb || !mainWasVisible,
		RestoreMain: !fromOrb && mainWasVisible,
		Shot:        shot,
		X:           shot.X,
		Y:           shot.Y,
		Width:       shot.Width,
		Height:      shot.Height,
		Windows:     filtered,
	}
	h.srv.SetSnipSession(session)

	application.InvokeSync(func() {
		h.closeSnipWindow()
		url := h.addr + "/overlay.html?mode=" + mode + "&t=" + time.Now().Format("150405.000")
		if gifToken != "" {
			url += "&selectionId=" + gifToken
		}
		h.snipWin = h.app.Window.NewWithOptions(application.WebviewWindowOptions{
			Name:             "snip-overlay",
			Title:            "handraw-mark-snip",
			URL:              url,
			Frameless:        true,
			AlwaysOnTop:      true,
			DisableResize:    true,
			HideOnEscape:     false,
			InitialPosition:  application.WindowXY,
			X:                shot.X,
			Y:                shot.Y,
			Width:            shot.Width,
			Height:           shot.Height,
			BackgroundColour: application.NewRGBA(20, 18, 16, 255),
			Windows: application.WindowsWindow{
				HiddenOnTaskbar:                   true,
				DisableFramelessWindowDecorations: true,
			},
		})
		h.snipWin.Show()
		window := h.snipWin
		window.SetPhysicalBounds(application.Rect{X: shot.X, Y: shot.Y, Width: shot.Width, Height: shot.Height})
		hwnd := uintptr(window.NativeWindow())
		showNativeTopmostWindow(hwnd)
		bringNativeWindowToFront(hwnd)
		window.OnWindowEvent(events.Windows.WebViewNavigationCompleted, func(*application.WindowEvent) {
			if h.snipWin == window && !h.quitting.Load() {
				window.Focus()
			}
		})
		if mode == "gif" {
			window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
				if h.snipWin == window && !h.quitting.Load() {
					e.Cancel()
					go h.CancelGIFSelection(session)
				}
			})
		}
		h.snipWin.Focus()
	})
	applog.Infof("SNIP", "StartSnip(%s) overlay opened shot=(%d,%d %dx%d) windows=%d token=%s",
		mode, shot.X, shot.Y, shot.Width, shot.Height, len(filtered), gifToken)
	return nil
}

func (h *wailsHost) CloseSnip() {
	application.InvokeSync(func() {
		h.closeSnipWindow()
		h.restoreOrbTopmostLocked()
	})
}

func (h *wailsHost) CloseSnipKeepOrbHidden() {
	application.InvokeSync(h.closeSnipWindow)
}

func (h *wailsHost) closeSnipWindow() {
	if window := h.snipWin; window != nil {
		h.snipWin = nil
		window.Close()
	}
}

func (h *wailsHost) RestoreOrb() {
	application.InvokeSync(func() {
		h.restoreOrbTopmostLocked()
	})
}

func (h *wailsHost) rebuildTrayMenu(lang string) {
	if h.tray == nil || h.app == nil {
		return
	}
	ns := i18n.Get(lang)
	cfg := h.srv.Projects().Config()
	menu := h.app.NewMenu()
	menu.Add(ns.TrayOpenBoard).OnClick(func(*application.Context) { h.ShowMain("") })
	menu.Add(ns.TraySnip + "  (" + cfg.Hotkeys.Region + ")").OnClick(func(*application.Context) {
		go func() { _ = h.StartSnip("region:orb") }()
	})
	menu.Add(ns.TrayPasteClipboard + "  (" + cfg.Hotkeys.Window + ")").OnClick(func(*application.Context) {
		go func() {
			if _, err := h.srv.PasteClipboardToProject(); err != nil {
				log.Println("paste clipboard failed:", err)
			}
		}()
	})
	menu.Add(ns.TrayScrollCapture + "  (" + cfg.Hotkeys.FullPage + ")").OnClick(func(*application.Context) {
		go func() { _ = h.StartSnip("scroll:orb") }()
	})
	if runtime.GOOS == "windows" {
		menu.Add(i18n.GIF(lang).Record).OnClick(func(*application.Context) {
			go func() { _ = h.StartSnip("gif:orb") }()
		})
	}
	menu.AddSeparator()
	menu.Add(ns.TrayToggleOrb + "  (" + cfg.Hotkeys.ToggleOrb + ")").OnClick(func(*application.Context) {
		go h.ToggleOrb()
	})
	menu.Add(ns.TrayOpenLogs).OnClick(func(*application.Context) {
		applog.Infof("LOG", "User opened diagnostic logs from system tray")
		go func() { _ = OpenFolder(applog.LogPath()) }()
	})
	menu.AddSeparator()
	menu.Add(ns.TrayQuit).OnClick(func(*application.Context) {
		h.requestQuit("tray_menu")
	})
	h.tray.SetTooltip(h.windowTitle(ns.AppName))
	h.tray.SetMenu(menu)
}

func (h *wailsHost) SetLanguage(lang string) {
	if h.quitting.Load() {
		return
	}
	ns := i18n.Get(lang)
	application.InvokeSync(func() {
		if h.quitting.Load() {
			return
		}
		if h.mainWin != nil {
			h.mainWin.SetTitle(h.windowTitle(ns.AppName))
		}
		h.rebuildTrayMenu(lang)
	})
}

func (h *wailsHost) SetFullscreen(fullscreen bool) {
	if h.quitting.Load() {
		return
	}
	application.InvokeSync(func() {
		if h.quitting.Load() || h.mainWin == nil {
			return
		}
		if fullscreen {
			if h.orbVisible.Load() && h.orbWin != nil {
				hwnd := uintptr(h.orbWin.NativeWindow())
				h.orbWin.Hide()
				hideNativeWindow(hwnd)
			}
			h.mainWin.Fullscreen()
			h.mainWin.Focus()
		} else {
			h.mainWin.UnFullscreen()
			h.restoreOrbTopmostLocked()
		}
	})
}

func (h *wailsHost) ApplyHotkeys(hk project.HotkeyConfig) []string {
	if h.hotkeys == nil {
		return nil
	}
	return h.hotkeys.Apply([]HotkeyBinding{
		{
			Name: "区域/窗口吸附截屏",
			Spec: hk.Region,
			Action: func() {
				if err := h.StartSnip("region"); err != nil {
					log.Println("snip region failed:", err)
				}
			},
		},
		{
			Name: "剪贴板贴图入库",
			Spec: hk.Window,
			Action: func() {
				if _, err := h.srv.PasteClipboardToProject(); err != nil {
					log.Println("paste clipboard failed:", err)
				}
			},
		},
		{
			Name: "当前窗口滚动截长图",
			Spec: hk.FullPage,
			Action: func() {
				if err := h.StartSnip("scroll"); err != nil {
					log.Println("snip scroll failed:", err)
				}
			},
		},
		{
			Name: "显示/隐藏悬浮球",
			Spec: hk.ToggleOrb,
			Action: func() {
				h.ToggleOrb()
			},
		},
	})
}

// Run launches the Wails v3 desktop workspace, Thunder-style floating orb, system tray, and global hotkeys.
func Run(version string, srv *server.Server, addr string, startOrbOnly bool) error {
	_ = applog.Init(version)
	h := &wailsHost{
		srv:     srv,
		addr:    addr,
		version: strings.TrimPrefix(strings.TrimSpace(version), "v"),
		hotkeys: newMultiHotkeyManager(),
	}

	h.app = application.New(application.Options{
		Name:        "手绘图注",
		Description: "手绘风智能截图标注与项目画布工作台 " + version,
		Icon:        embeddedAppIcon,
		Assets:      application.AssetOptions{Handler: srv.Handler()},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
			WebviewUserDataPath:           filepath.Join(targets.ConfigDir(), "webview2"),
		},
		Mac: application.MacOptions{
			ActivationPolicy: application.ActivationPolicyRegular,
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true,
			ProgramName:                   "handraw-mark",
		},
		OnShutdown: func() {
			h.quitting.Store(true)
			h.abortGIFOnShutdown()
			if h.hotkeys != nil {
				h.hotkeys.Stop()
			}
			if h.srv != nil {
				h.srv.MarkShuttingDown()
			}
			applog.Infof("APP", "Wails OnShutdown 清理完成")
		},
		ErrorHandler:   func(err error) { applog.Errorf("WAILS", "ErrorHandler: %v (quitting=%v)", err, h.quitting.Load()) },
		WarningHandler: func(msg string) { applog.Warnf("WAILS", "WarningHandler: %s (quitting=%v)", msg, h.quitting.Load()) },
	})

	h.app.Event.RegisterApplicationEventHook(events.Mac.ApplicationShouldHandleReopen, func(e *application.ApplicationEvent) {
		h.ShowMain("")
		e.Cancel()
	})

	srv.SetHost(h)

	// 1. Main Workspace Window (Figma Project Board + Balsamiq Focus Editor)
	// Restore remembered window size, position, and maximized state from workspace.json.
	cfg := srv.Projects().Config()
	winW, winH := 1420, 900
	if cfg.Window.Width >= 980 && cfg.Window.Width <= 4096 {
		winW = cfg.Window.Width
	}
	if cfg.Window.Height >= 640 && cfg.Window.Height <= 2400 {
		winH = cfg.Window.Height
	}
	initPos := application.WindowCentered
	winX, winY := 0, 0
	if cfg.Window.HasPos {
		// Verify saved window position intersects at least one currently attached screen
		onScreen := false
		for _, sc := range h.app.Screen.GetAll() {
			wa := sc.WorkArea
			if wa.Width > 0 && wa.Height > 0 &&
				cfg.Window.X+winW > wa.X+80 && cfg.Window.X < wa.X+wa.Width-80 &&
				cfg.Window.Y+60 > wa.Y && cfg.Window.Y < wa.Y+wa.Height-60 {
				onScreen = true
				break
			}
		}
		if onScreen {
			initPos = application.WindowXY
			winX = cfg.Window.X
			winY = cfg.Window.Y
		}
	}

	h.mainWin = h.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            h.windowTitle(i18n.Get(srv.Projects().Language()).AppName),
		URL:              addr + "/",
		Width:            winW,
		Height:           winH,
		MinWidth:         980,
		MinHeight:        640,
		Hidden:           startOrbOnly,
		EnableFileDrop:   true,
		InitialPosition:  initPos,
		X:                winX,
		Y:                winY,
		BackgroundColour: application.NewRGBA(246, 243, 236, 255),
	})
	saveMainWindowBounds := func() {
		if h.mainWin == nil || h.mainWin.IsMinimised() || h.mainWin.IsFullscreen() {
			return
		}
		if h.mainWin.IsMaximised() {
			srv.Projects().SaveWindowState(project.WindowState{Maximized: true})
			return
		}
		w, ht := h.mainWin.Size()
		x, y := h.mainWin.Position()
		if w >= 640 && ht >= 480 && x > -10000 && y > -10000 {
			srv.Projects().SaveWindowState(project.WindowState{
				Width:     w,
				Height:    ht,
				X:         x,
				Y:         y,
				HasPos:    true,
				Maximized: false,
			})
		}
	}
	h.saveBoundsForce = saveMainWindowBounds
	h.mainWin.OnWindowEvent(events.Common.WindowDidResize, func(*application.WindowEvent) {
		if h.quitting.Load() {
			return
		}
		saveMainWindowBounds()
	})
	h.mainWin.OnWindowEvent(events.Common.WindowDidMove, func(*application.WindowEvent) {
		if h.quitting.Load() {
			return
		}
		saveMainWindowBounds()
	})
	h.mainWin.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		if h.quitting.Load() {
			return
		}
		files := e.Context().DroppedFiles()
		if len(files) > 0 {
			srv.HandleDroppedFiles(files, "main")
		}
	})
	// Closing main window hides it to tray while keeping the floating orb active!
	h.mainWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if h.quitting.Load() {
			return
		}
		saveMainWindowBounds()
		h.mainWin.Hide()
		e.Cancel()
	})

	// 2. Desktop Resident Floating Orb (only created while visible; hiding closes HWND cleanly!)
	orbVisible := true
	if cfg.OrbVisible != nil {
		orbVisible = *cfg.OrbVisible
	}
	h.orbVisible.Store(orbVisible)
	if orbVisible {
		h.createOrbWindowLocked()
	}

	// 3. System Tray Menu (localized)
	h.tray = h.app.SystemTray.New()
	h.tray.SetIcon(embeddedTrayIcon)
	h.rebuildTrayMenu(srv.Projects().Language())
	h.tray.OnClick(func() { h.ShowMain("") })

	// 4. Register Global Hotkeys
	if warns := h.ApplyHotkeys(cfg.Hotkeys); len(warns) > 0 {
		for _, w := range warns {
			log.Println("hotkey warning:", w)
		}
	}

	if !startOrbOnly {
		h.mainWin.Show()
		if cfg.Window.Maximized {
			h.mainWin.Maximise()
		}
	}
	if orbVisible && h.orbWin != nil {
		h.orbWin.Show()
	}

	err := h.app.Run()
	applog.Infof("APP", "主消息循环结束 err=%v", err)
	return err
}
