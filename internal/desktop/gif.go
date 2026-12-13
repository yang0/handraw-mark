//go:build !nogui

package desktop

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/yang0/handraw-mark/internal/capture"
	"github.com/yang0/handraw-mark/internal/i18n"
	"github.com/yang0/handraw-mark/internal/schema"
	"github.com/yang0/handraw-mark/internal/server"
	"github.com/yang0/handraw-mark/internal/targets"
)

const gifControlWidth, gifControlHeight = 368, 62

var gifLogMu sync.Mutex

func gifDebugLog(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	log.Println("GIF:", msg)
	gifLogMu.Lock()
	defer gifLogMu.Unlock()
	dir := targets.ConfigDir()
	_ = os.MkdirAll(dir, 0o755)
	logPath := filepath.Join(dir, "gif-debug.log")
	if info, err := os.Stat(logPath); err == nil && info.Size() > 256*1024 {
		_ = os.Truncate(logPath, 0)
	}
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(f, "%s %s\n", time.Now().Format(time.RFC3339), msg)
	_ = f.Close()
}

// cleanupStaleGIF clears any finished/failed/closed GIF recording state so subsequent
// clicks on the GIF record button can never get permanently stuck.
// If an active recording is still in progress, it brings the recording control pill to front.
func (h *wailsHost) cleanupStaleGIF() *gifRecording {
	rec := h.gif.Load()
	if rec == nil {
		return nil
	}
	rec.mu.Lock()
	phase := rec.phase
	rec.mu.Unlock()
	switch phase {
	case "failed", "saved", "ready", "closed", "":
		gifDebugLog("cleaning up stale GIF session in phase=%q", phase)
		h.closeGIF(rec, true)
		h.gif.CompareAndSwap(rec, nil)
		return nil
	default:
		if rec.window != nil && !h.quitting.Load() {
			application.InvokeAsync(func() {
				if rec.window != nil {
					rec.window.Show()
					bringNativeWindowToFront(uintptr(rec.window.NativeWindow()))
					rec.window.Focus()
				}
			})
		}
		return rec
	}
}

type gifRecording struct {
	id     string
	region image.Rectangle
	window *application.WebviewWindow
	border *gifBorderOverlay
	ctx    context.Context
	cancel context.CancelFunc
	stop   chan time.Time
	lang   string
	labels i18n.GIFStrings

	mu        sync.Mutex
	phase     string
	started   time.Time
	file      string
	savedPath string
	err       error
}

func (h *wailsHost) StartGIF(selection *server.SnipSession, region image.Rectangle) error {
	h.snipLock.Lock()
	defer h.snipLock.Unlock()
	if h.cleanupStaleGIF() != nil || h.quitting.Load() {
		gifDebugLog("StartGIF rejected: another GIF recording is active")
		return errors.New("已有正在进行的 GIF 录制")
	}
	ctx, cancel := context.WithCancel(context.Background())
	lang := h.srv.Projects().Language()
	rec := &gifRecording{
		id: selection.GIFToken, region: region, ctx: ctx, cancel: cancel, stop: make(chan time.Time, 1),
		lang: lang, labels: i18n.GIF(lang), phase: "preparing",
	}
	// A preparing control cannot start recording until the selection is consumed.
	h.gif.Store(rec)
	var openErr error
	application.InvokeSync(func() {
		bounds, overlaps := gifControlBoundsWithFallback(region, h.app.Screen.GetAll(), capture.VirtualDesktopBounds())
		if bounds.Empty() {
			openErr = errors.New("未检测到可用显示器区域")
			gifDebugLog("StartGIF: gifControlBoundsWithFallback empty for region=%v", region)
			return
		}
		rec.window = h.app.Window.NewWithOptions(application.WebviewWindowOptions{
			Name: "gif-recording", Title: rec.labels.Record, URL: h.addr + "/gif.html?id=" + rec.id,
			Width: gifControlWidth, Height: gifControlHeight,
			Frameless: true, AlwaysOnTop: true, DisableResize: true,
			BackgroundType:   application.BackgroundTypeTransparent,
			BackgroundColour: application.NewRGBA(0, 0, 0, 0),
			Windows:          application.WindowsWindow{HiddenOnTaskbar: true, DisableFramelessWindowDecorations: true},
		})
		rec.window.Show()
		rec.window.SetPhysicalBounds(application.Rect{X: bounds.Min.X, Y: bounds.Min.Y, Width: bounds.Dx(), Height: bounds.Dy()})
		hwnd := uintptr(rec.window.NativeWindow())
		showNativeTopmostWindow(hwnd)
		excluded := excludeWindowFromCapture(hwnd)
		if !excluded {
			// On Windows 10 < 2004 or DirectComposition transparent windows, SetWindowDisplayAffinity(0x11)
			// may fail initially or be unsupported. Retry once after DWM commits the surface, and never
			// hard-abort recording even if the control pill overlaps a fullscreen selection.
			gifDebugLog("StartGIF: excludeWindowFromCapture returned false initially (overlaps=%v, region=%v, bounds=%v)", overlaps, region, bounds)
			go func(w *application.WebviewWindow, c context.Context) {
				t := time.NewTimer(180 * time.Millisecond)
				defer t.Stop()
				select {
				case <-c.Done():
					return
				case <-t.C:
					application.InvokeAsync(func() {
						if w != nil {
							excludeWindowFromCapture(uintptr(w.NativeWindow()))
						}
					})
				}
			}(rec.window, ctx)
		}
		if !h.srv.ConsumeGIFSelection(selection) {
			openErr = errors.New("GIF 选区已失效，请重新框选")
			gifDebugLog("StartGIF: ConsumeGIFSelection returned false")
			rec.window.Close()
			return
		}
		h.closeSnipWindow()
		rec.border = openGIFBorder(region)
		rec.window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			rec.mu.Lock()
			allow := rec.phase == "closed" || h.quitting.Load()
			rec.mu.Unlock()
			if !allow {
				e.Cancel()
				h.closeGIF(rec, false)
			}
		})
		rec.mu.Lock()
		rec.phase = "starting"
		rec.mu.Unlock()
		bringNativeWindowToFront(hwnd)
		rec.window.Focus()
	})
	if openErr != nil {
		h.gif.CompareAndSwap(rec, nil)
		cancel()
		return openErr
	}
	gifDebugLog("StartGIF opened control window id=%s region=%v", rec.id, region)
	go func() {
		timer := time.NewTimer(20 * time.Second)
		defer timer.Stop()
		select {
		case <-rec.ctx.Done():
		case <-timer.C:
			gifDebugLog("StartGIF watchdog timeout in starting phase id=%s", rec.id)
			h.closeGIFInPhase(rec, "starting")
		}
	}()
	return nil
}

func (h *wailsHost) CancelGIFSelection(selection *server.SnipSession) {
	h.snipLock.Lock()
	defer h.snipLock.Unlock()
	if h.srv.ConsumeGIFSelection(selection) {
		h.CloseSnip()
	}
}

func gifControlBounds(region image.Rectangle, screens []*application.Screen) (image.Rectangle, bool) {
	// Leave room for the window shadow, and try the display with the largest
	// intersection first so the controls stay near the selected area.
	padded := region.Inset(-10)
	var best, fallback image.Rectangle
	bestArea, fallbackArea := -1, -1
	for _, screen := range screens {
		work := screen.PhysicalWorkArea
		area := image.Rect(work.X, work.Y, work.X+work.Width, work.Y+work.Height)
		scale := max(1, float64(screen.ScaleFactor))
		size := image.Pt(int(math.Ceil(gifControlWidth*scale)), int(math.Ceil(gifControlHeight*scale)))
		if area.Dx() < size.X || area.Dy() < size.Y {
			continue
		}
		intersection := area.Intersect(region)
		score := intersection.Dx() * intersection.Dy()
		at := func(x, y int) image.Rectangle {
			pos := image.Pt(max(area.Min.X, min(x, area.Max.X-size.X)), max(area.Min.Y, min(y, area.Max.Y-size.Y)))
			return image.Rectangle{Min: pos, Max: pos.Add(size)}
		}
		if score > fallbackArea {
			fallback = at(region.Max.X-size.X, region.Max.Y-size.Y)
			fallbackArea = score
		}
		for _, candidate := range []image.Rectangle{
			at(region.Min.X, padded.Max.Y),
			at(region.Min.X, padded.Min.Y-size.Y),
			at(padded.Max.X, region.Min.Y),
			at(padded.Min.X-size.X, region.Min.Y),
		} {
			if score > bestArea && !candidate.Overlaps(padded) {
				best, bestArea = candidate, score
			}
		}
	}
	if !best.Empty() {
		return best, false
	}
	return fallback, true
}

func gifControlBoundsWithFallback(region image.Rectangle, screens []*application.Screen, desktop image.Rectangle) (image.Rectangle, bool) {
	bounds, overlaps := gifControlBounds(region, screens)
	if !bounds.Empty() {
		return bounds, overlaps
	}
	if !desktop.Empty() {
		synth := []*application.Screen{{
			ScaleFactor: 1,
			PhysicalWorkArea: application.Rect{
				X: desktop.Min.X, Y: desktop.Min.Y, Width: desktop.Dx(), Height: desktop.Dy(),
			},
		}}
		bounds, overlaps = gifControlBounds(region, synth)
		if !bounds.Empty() {
			return bounds, overlaps
		}
		pos := image.Pt(
			max(desktop.Min.X, min(region.Min.X, desktop.Max.X-gifControlWidth)),
			max(desktop.Min.Y, min(region.Max.Y+10, desktop.Max.Y-gifControlHeight)),
		)
		return image.Rectangle{Min: pos, Max: pos.Add(image.Pt(gifControlWidth, gifControlHeight))}, true
	}
	if !region.Empty() {
		pos := image.Pt(region.Min.X, region.Max.Y+10)
		return image.Rectangle{Min: pos, Max: pos.Add(image.Pt(gifControlWidth, gifControlHeight))}, true
	}
	return image.Rectangle{}, true
}

func (h *wailsHost) GIFStatus(id string) (server.GIFStatus, bool) {
	rec := h.gif.Load()
	if rec == nil || id != rec.id {
		return server.GIFStatus{}, false
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	state := server.GIFStatus{
		Phase: rec.phase, LimitMS: capture.GIFRecordingLimit.Milliseconds(), Lang: rec.lang, Labels: rec.labels,
		SavedPath: rec.savedPath,
	}
	if rec.phase == "recording" {
		state.ElapsedMS = min(time.Since(rec.started), capture.GIFRecordingLimit).Milliseconds()
	}
	if rec.err != nil {
		state.Error = rec.err.Error()
	}
	return state, true
}

func (h *wailsHost) GIFCommand(id, action string) bool {
	rec := h.gif.Load()
	if rec == nil || id != rec.id {
		return false
	}
	switch action {
	case "begin":
		rec.mu.Lock()
		if rec.phase != "starting" {
			rec.mu.Unlock()
			return false
		}
		rec.phase = "arming"
		rec.mu.Unlock()
		go h.recordGIF(rec)
	case "stop":
		rec.mu.Lock()
		if rec.phase != "recording" {
			rec.mu.Unlock()
			return false
		}
		rec.phase = "encoding"
		rec.stop <- time.Now()
		rec.mu.Unlock()
		rec.border.Close()
	case "drag":
		application.InvokeAsync(func() {
			if rec.window != nil {
				startNativeWindowDrag(uintptr(rec.window.NativeWindow()))
			}
		})
	case "open-dir":
		rec.mu.Lock()
		target := rec.savedPath
		rec.mu.Unlock()
		if target == "" {
			return false
		}
		go func() {
			_ = OpenFolder(target)
			h.closeGIF(rec, true)
		}()
	case "save":
		return h.requestGIFSave(rec)
	case "cancel":
		return h.closeGIF(rec, false)
	default:
		return false
	}
	return true
}

func (h *wailsHost) recordGIF(rec *gifRecording) {
	// Allow the compositor to remove the frozen selection window before grabbing.
	settle := time.NewTimer(180 * time.Millisecond)
	defer settle.Stop()
	select {
	case <-rec.ctx.Done():
		return
	case <-settle.C:
	}
	file, err := os.CreateTemp("", "handraw-recording-*.gif")
	if err != nil {
		rec.fail(err)
		return
	}
	path := file.Name()
	retained := false
	defer func() {
		if !retained {
			os.Remove(path)
		}
	}()
	err = capture.RecordRegionGIF(rec.ctx, rec.stop, rec.region, file, func(started time.Time) {
		rec.mu.Lock()
		defer rec.mu.Unlock()
		if rec.phase == "arming" {
			rec.started, rec.phase = started, "recording"
		}
	}, func() {
		rec.border.Close()
		rec.mu.Lock()
		defer rec.mu.Unlock()
		if rec.phase == "recording" {
			rec.phase = "encoding"
		}
	})
	rec.border.Close()
	err = errors.Join(err, file.Close())
	if err != nil {
		rec.fail(err)
		return
	}
	if autoPath, item, ok := h.autoSaveGIF(rec, path); ok {
		h.finishGIFCollected(rec, autoPath, item)
		return
	}
	rec.mu.Lock()
	if rec.phase == "closed" {
		rec.mu.Unlock()
		return
	}
	rec.phase, rec.file, retained = "ready", path, true
	rec.mu.Unlock()
	h.requestGIFSave(rec)
}

func (h *wailsHost) autoSaveGIF(rec *gifRecording, source string) (string, any, bool) {
	if h.srv == nil || h.srv.Projects() == nil {
		return "", nil, false
	}
	proj := h.srv.Projects().Active()
	if proj == nil || strings.TrimSpace(proj.Dir) == "" {
		return "", nil, false
	}
	exportsDir := filepath.Join(proj.Dir, "exports")
	if err := os.MkdirAll(exportsDir, 0o755); err != nil {
		return "", nil, false
	}
	stamp := rec.started
	if stamp.IsZero() {
		stamp = time.Now()
	}
	dst := uniqueGIFPath(exportsDir, "handraw-"+stamp.Format("20060102-150405"))
	if err := saveGIFFile(rec.ctx, source, dst); err != nil {
		return "", nil, false
	}
	var addedItem any
	if rawGIF, err := os.ReadFile(dst); err == nil && len(rawGIF) > 0 {
		title := "GIF " + stamp.Format("15-04-05")
		if item, addErr := h.srv.Projects().AddImageBytes(title, rawGIF, schema.SourceMeta{
			Kind:        "gif",
			WindowTitle: title,
			CapturedAt:  stamp.Format(time.RFC3339),
		}, nil, nil); addErr == nil && item != nil {
			addedItem = item
		}
	}
	return dst, addedItem, true
}

func (h *wailsHost) finishGIFCollected(rec *gifRecording, savedPath string, item any) {
	rec.mu.Lock()
	if rec.phase == "closed" {
		rec.mu.Unlock()
		return
	}
	rec.phase = "closed"
	rec.savedPath = savedPath
	rec.file = ""
	rec.cancel()
	rec.mu.Unlock()

	rec.border.Close()
	if !h.quitting.Load() {
		application.InvokeSync(func() {
			if rec.window != nil {
				rec.window.Close()
			}
			h.gif.CompareAndSwap(rec, nil)
			h.restoreOrbTopmostLocked()
		})
	}
	if h.srv != nil && h.srv.Projects() != nil {
		h.srv.Emit("item_added", map[string]any{
			"count":   1,
			"item":    item,
			"source":  "gif",
			"path":    savedPath,
			"project": h.srv.Projects().Active(),
		})
	}
}

func uniqueGIFPath(dir, stem string) string {
	cand := filepath.Join(dir, stem+".gif")
	if _, err := os.Stat(cand); os.IsNotExist(err) {
		return cand
	}
	for n := 2; n < 10000; n++ {
		cand = filepath.Join(dir, fmt.Sprintf("%s-%d.gif", stem, n))
		if _, err := os.Stat(cand); os.IsNotExist(err) {
			return cand
		}
	}
	return filepath.Join(dir, fmt.Sprintf("%s-%d.gif", stem, time.Now().UnixNano()))
}

func (rec *gifRecording) fail(err error) {
	rec.border.Close()
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if rec.phase != "closed" {
		rec.phase, rec.err = "failed", err
		gifDebugLog("recording failed: %v", err)
	}
}

func (h *wailsHost) requestGIFSave(rec *gifRecording) bool {
	rec.mu.Lock()
	if (rec.phase != "ready" && rec.phase != "saved") || h.quitting.Load() {
		rec.mu.Unlock()
		return false
	}
	prevPhase := rec.phase
	rec.phase, rec.err = "saving", nil
	source := rec.savedPath
	if source == "" {
		source = rec.file
	}
	rec.mu.Unlock()
	go h.saveGIF(rec, source, prevPhase)
	return true
}

func (h *wailsHost) saveGIF(rec *gifRecording, source, prevPhase string) {
	stamp := rec.started
	if stamp.IsZero() {
		stamp = time.Now()
	}
	dialog := h.app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title: rec.labels.Save, Filename: "handraw-" + stamp.Format("20060102-150405") + ".gif",
		Window: rec.window, CanCreateDirectories: true,
	})
	path, err := dialog.AddFilter("GIF (*.gif)", "*.gif").PromptForSingleSelection()
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "cancel") {
		err = nil
	}
	if err == nil && path != "" {
		if !strings.EqualFold(filepath.Ext(path), ".gif") {
			path += ".gif"
		}
		err = saveGIFFile(rec.ctx, source, path)
		if err == nil {
			h.closeGIF(rec, true)
			return
		}
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if rec.phase == "saving" {
		if prevPhase == "" {
			prevPhase = "ready"
		}
		rec.phase, rec.err = prevPhase, err
	}
}

func saveGIFFile(ctx context.Context, source, path string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.CreateTemp(filepath.Dir(path), ".handraw-gif-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(output.Name())
	_, copyErr := io.Copy(output, input)
	if err := errors.Join(copyErr, output.Close(), ctx.Err()); err != nil {
		return err
	}
	return os.Rename(output.Name(), path)
}

func (h *wailsHost) closeGIFInPhase(rec *gifRecording, phase string) {
	rec.mu.Lock()
	if rec.phase != phase {
		rec.mu.Unlock()
		return
	}
	rec.phase = "closed"
	rec.cancel()
	rec.mu.Unlock()
	h.releaseGIF(rec, "")
}

func (h *wailsHost) closeGIF(rec *gifRecording, saved bool) bool {
	rec.mu.Lock()
	if rec.phase == "closed" || (rec.phase == "saving" && !saved) {
		rec.mu.Unlock()
		return false
	}
	rec.phase = "closed"
	rec.cancel()
	path := rec.file
	rec.mu.Unlock()
	h.releaseGIF(rec, path)
	return true
}

func (h *wailsHost) releaseGIF(rec *gifRecording, path string) {
	rec.border.Close()
	if path != "" {
		os.Remove(path)
	}
	if !h.quitting.Load() {
		application.InvokeAsync(func() {
			rec.window.Close()
			h.gif.CompareAndSwap(rec, nil)
			h.restoreOrbTopmostLocked()
		})
	}
}

func (h *wailsHost) abortGIFOnShutdown() {
	if rec := h.gif.Load(); rec != nil {
		h.closeGIF(rec, true)
	}
}
