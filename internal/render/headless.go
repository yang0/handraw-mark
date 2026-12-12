package render

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/yang0/handraw-mark/internal/capture"
	"github.com/yang0/handraw-mark/internal/schema"
	"github.com/yang0/handraw-mark/internal/stickers"
)

// BatchRenderItem pairs one editable Document with its raw base screenshot PNG.
type BatchRenderItem struct {
	Doc        *schema.Document
	RawBasePNG []byte
}

// RenderHeadlessPNG renders doc over rawBasePNG using the exact same embedded
// Rough.js + handwritten font canvas engine as the desktop editor, and embeds
// the editable scene JSON + raw base PNG losslessly inside the output PNG.
func RenderHeadlessPNG(parentCtx context.Context, webFS fs.FS, doc *schema.Document, rawBasePNG []byte) ([]byte, error) {
	out, err := RenderBatchHeadlessPNG(parentCtx, webFS, []BatchRenderItem{{Doc: doc, RawBasePNG: rawBasePNG}})
	if err != nil {
		return nil, err
	}
	return out[0], nil
}

// RenderBatchHeadlessPNG renders multiple documents sequentially inside ONE shared
// ephemeral HTTP server + headless Chromium instance, avoiding cold-start overhead
// when batch-exporting a multi-slide tutorial project.
func RenderBatchHeadlessPNG(parentCtx context.Context, webFS fs.FS, items []BatchRenderItem) ([][]byte, error) {
	if len(items) == 0 {
		return nil, nil
	}

	type prepared struct {
		docCopy schema.Document
		docJSON []byte
		rawPNG  []byte
	}
	prep := make([]prepared, len(items))
	for i, it := range items {
		if it.Doc == nil {
			return nil, fmt.Errorf("item %d: document is nil", i)
		}
		if len(it.RawBasePNG) == 0 {
			return nil, fmt.Errorf("item %d: raw base PNG is empty", i)
		}
		dc := *it.Doc
		dc.Normalize()
		jb, err := json.Marshal(&dc)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i, err)
		}
		prep[i] = prepared{docCopy: dc, docJSON: jb, rawPNG: it.RawBasePNG}
	}

	var mu sync.RWMutex
	curIdx := 0

	mux := http.NewServeMux()
	mux.HandleFunc("/__render/doc.json", func(w http.ResponseWriter, r *http.Request) {
		mu.RLock()
		idx := curIdx
		mu.RUnlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(prep[idx].docJSON)
	})
	mux.HandleFunc("/__render/base.png", func(w http.ResponseWriter, r *http.Request) {
		mu.RLock()
		idx := curIdx
		mu.RUnlock()
		raw := prep[idx].rawPNG
		ct := http.DetectContentType(raw)
		if !strings.HasPrefix(ct, "image/") {
			ct = "image/png"
		}
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(raw)
	})
	mux.HandleFunc("/api/stickers/file/", func(w http.ResponseWriter, r *http.Request) {
		trimmed := strings.TrimPrefix(r.URL.Path, "/api/stickers/file/")
		parts := strings.Split(trimmed, "/")
		if len(parts) != 2 {
			http.NotFound(w, r)
			return
		}
		b, err := stickers.ReadCustomFile(parts[0], parts[1])
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
	mux.Handle("/", http.FileServer(http.FS(webFS)))

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen ephemeral render server: %w", err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	baseRenderURL := fmt.Sprintf("http://%s/render.html", ln.Addr().String())

	timeout := time.Duration(35+15*(len(items)-1)) * time.Second
	if timeout > 3*time.Minute {
		timeout = 3 * time.Minute
	}
	ctx, cancel := context.WithTimeout(parentCtx, timeout)
	defer cancel()

	allocOpts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("no-default-browser-check", true),
	)
	if browserPath := capture.FindBrowser(); browserPath != "" {
		allocOpts = append(allocOpts, chromedp.ExecPath(browserPath))
	}

	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, allocOpts...)
	defer allocCancel()
	tabCtx, tabCancel := chromedp.NewContext(allocCtx)
	defer tabCancel()

	results := make([][]byte, len(items))
	const prefix = "data:image/png;base64,"

	for i := range prep {
		mu.Lock()
		curIdx = i
		mu.Unlock()

		url := fmt.Sprintf("%s?idx=%d&t=%d", baseRenderURL, i, time.Now().UnixNano())
		if err := chromedp.Do(tabCtx, chromedp.Navigate(url)); err != nil {
			return nil, fmt.Errorf("item %d navigate headless renderer: %w", i, err)
		}
		if _, err := chromedp.Run(tabCtx, chromedp.Poll[bool](
			`window.__renderDone === true`,
			chromedp.WithPollingInterval(50*time.Millisecond),
			chromedp.WithPollingTimeout(25*time.Second),
		)); err != nil {
			return nil, fmt.Errorf("item %d wait headless render: %w", i, err)
		}

		renderErr, _ := chromedp.Run(tabCtx, chromedp.Evaluate[string](`window.__renderError || ''`))
		if renderErr != "" {
			return nil, fmt.Errorf("item %d renderer JS error: %s", i, renderErr)
		}

		dataURL, err := chromedp.Run(tabCtx, chromedp.Evaluate[string](`window.__renderDataURL || ''`))
		if err != nil {
			return nil, fmt.Errorf("item %d read rendered PNG dataURL: %w", i, err)
		}
		if !strings.HasPrefix(dataURL, prefix) {
			return nil, fmt.Errorf("item %d renderer did not produce PNG data URL", i)
		}
		renderedPNG, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(dataURL, prefix))
		if err != nil {
			return nil, fmt.Errorf("item %d decode rendered PNG: %w", i, err)
		}

		embedded, err := schema.EmbedPNG(renderedPNG, &prep[i].docCopy, prep[i].rawPNG)
		if err != nil {
			return nil, fmt.Errorf("item %d embed metadata: %w", i, err)
		}
		results[i] = embedded
	}

	return results, nil
}

func startSingleDocRenderServer(webFS fs.FS, docJSON, rawAsset []byte) (string, func(), error) {
	mux := http.NewServeMux()
	mux.HandleFunc("/__render/doc.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(docJSON)
	})
	mux.HandleFunc("/__render/base.png", func(w http.ResponseWriter, r *http.Request) {
		ct := http.DetectContentType(rawAsset)
		if !strings.HasPrefix(ct, "image/") {
			ct = "image/png"
		}
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(rawAsset)
	})
	mux.HandleFunc("/api/stickers/file/", func(w http.ResponseWriter, r *http.Request) {
		trimmed := strings.TrimPrefix(r.URL.Path, "/api/stickers/file/")
		parts := strings.Split(trimmed, "/")
		if len(parts) != 2 {
			http.NotFound(w, r)
			return
		}
		b, err := stickers.ReadCustomFile(parts[0], parts[1])
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
	mux.Handle("/", http.FileServer(http.FS(webFS)))

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, fmt.Errorf("listen ephemeral render server: %w", err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	cleanup := func() {
		shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}
	return fmt.Sprintf("http://%s/render.html", ln.Addr().String()), cleanup, nil
}

func activeAnnotationSignature(anns []schema.Annotation, frameIdx int) string {
	var b strings.Builder
	for i, a := range anns {
		if a.StartFrame != nil && frameIdx < *a.StartFrame {
			continue
		}
		if a.EndFrame != nil && frameIdx > *a.EndFrame {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%d", i)
	}
	return b.String()
}

// RenderHeadlessGIFOverlays renders transparent dpr=1 Rough.js overlay PNGs for each unique
// active-annotation segment across a GIF's trimmed frame range using one shared headless Chromium tab.
func RenderHeadlessGIFOverlays(parentCtx context.Context, webFS fs.FS, doc *schema.Document, rawGIF []byte, totalFrames int) ([]capture.GIFOverlaySegment, error) {
	if doc == nil {
		return nil, fmt.Errorf("document is nil")
	}
	if len(rawGIF) == 0 {
		return nil, fmt.Errorf("raw GIF is empty")
	}
	if totalFrames <= 0 {
		totalFrames = 1
	}

	dc := *doc
	dc.Normalize()

	hasFrame := dc.Canvas.Frame != "" && !strings.EqualFold(dc.Canvas.Frame, "none")
	if !hasFrame && len(dc.Annotations) == 0 {
		return nil, nil
	}

	trimStart := 0
	trimEnd := totalFrames - 1
	if dc.GIFEdit != nil {
		if dc.GIFEdit.TrimStart > 0 {
			trimStart = dc.GIFEdit.TrimStart
		}
		if dc.GIFEdit.TrimEnd > 0 && dc.GIFEdit.TrimEnd < totalFrames {
			trimEnd = dc.GIFEdit.TrimEnd
		}
	}
	if trimStart >= totalFrames {
		trimStart = totalFrames - 1
	}
	if trimEnd < trimStart {
		trimEnd = trimStart
	}

	type segSpan struct {
		start    int
		end      int
		sig      string
		repFrame int
	}
	var spans []segSpan
	for f := trimStart; f <= trimEnd; f++ {
		sig := activeAnnotationSignature(dc.Annotations, f)
		if len(spans) > 0 && spans[len(spans)-1].sig == sig {
			spans[len(spans)-1].end = f
		} else {
			spans = append(spans, segSpan{start: f, end: f, sig: sig, repFrame: f})
		}
	}

	type uniqueJob struct {
		sig      string
		repFrame int
	}
	seen := make(map[string]bool)
	var jobs []uniqueJob
	for _, sp := range spans {
		if sp.sig == "" && !hasFrame {
			continue
		}
		if !seen[sp.sig] {
			seen[sp.sig] = true
			jobs = append(jobs, uniqueJob{sig: sp.sig, repFrame: sp.repFrame})
		}
	}
	if len(jobs) == 0 {
		return nil, nil
	}

	docJSON, err := json.Marshal(&dc)
	if err != nil {
		return nil, err
	}
	baseRenderURL, cleanup, err := startSingleDocRenderServer(webFS, docJSON, rawGIF)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	timeout := time.Duration(35+10*len(jobs)) * time.Second
	if timeout > 3*time.Minute {
		timeout = 3 * time.Minute
	}
	ctx, cancel := context.WithTimeout(parentCtx, timeout)
	defer cancel()

	allocOpts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("no-default-browser-check", true),
	)
	if browserPath := capture.FindBrowser(); browserPath != "" {
		allocOpts = append(allocOpts, chromedp.ExecPath(browserPath))
	}
	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, allocOpts...)
	defer allocCancel()
	tabCtx, tabCancel := chromedp.NewContext(allocCtx)
	defer tabCancel()

	type renderedOverlay struct {
		png     []byte
		offsetX int
		offsetY int
	}
	renderedBySig := make(map[string]renderedOverlay, len(jobs))
	const prefix = "data:image/png;base64,"

	for _, job := range jobs {
		url := fmt.Sprintf("%s?skipBg=1&dpr=1&frameIndex=%d&t=%d", baseRenderURL, job.repFrame, time.Now().UnixNano())
		if err := chromedp.Do(tabCtx, chromedp.Navigate(url)); err != nil {
			return nil, fmt.Errorf("navigate GIF overlay renderer (frame %d): %w", job.repFrame, err)
		}
		if _, err := chromedp.Run(tabCtx, chromedp.Poll[bool](
			`window.__renderDone === true`,
			chromedp.WithPollingInterval(50*time.Millisecond),
			chromedp.WithPollingTimeout(25*time.Second),
		)); err != nil {
			return nil, fmt.Errorf("wait GIF overlay render (frame %d): %w", job.repFrame, err)
		}
		renderErr, _ := chromedp.Run(tabCtx, chromedp.Evaluate[string](`window.__renderError || ''`))
		if renderErr != "" {
			return nil, fmt.Errorf("GIF overlay JS error (frame %d): %s", job.repFrame, renderErr)
		}
		dataURL, err := chromedp.Run(tabCtx, chromedp.Evaluate[string](`window.__renderDataURL || ''`))
		if err != nil || !strings.HasPrefix(dataURL, prefix) {
			return nil, fmt.Errorf("GIF overlay did not produce PNG data URL (frame %d)", job.repFrame)
		}
		pngBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(dataURL, prefix))
		if err != nil {
			return nil, fmt.Errorf("decode GIF overlay PNG (frame %d): %w", job.repFrame, err)
		}
		var meta struct {
			OffsetX int `json:"offsetX"`
			OffsetY int `json:"offsetY"`
		}
		if metaJSON, mErr := chromedp.Run(tabCtx, chromedp.Evaluate[string](`JSON.stringify(window.__renderMeta || {})`)); mErr == nil {
			_ = json.Unmarshal([]byte(metaJSON), &meta)
		}
		renderedBySig[job.sig] = renderedOverlay{
			png:     pngBytes,
			offsetX: meta.OffsetX,
			offsetY: meta.OffsetY,
		}
	}

	out := make([]capture.GIFOverlaySegment, 0, len(spans))
	for _, sp := range spans {
		ov, ok := renderedBySig[sp.sig]
		if !ok {
			continue
		}
		out = append(out, capture.GIFOverlaySegment{
			StartFrame: sp.start,
			EndFrame:   sp.end,
			OverlayPNG: ov.png,
			OffsetX:    ov.offsetX,
			OffsetY:    ov.offsetY,
		})
	}
	return out, nil
}

// RenderHeadlessGIFMP4 renders an animated GIF with trim, speed, and segmented hand-drawn
// annotations directly to H.264 MP4 via Chromium WebCodecs (zero ffmpeg dependency).
// Returns (nil, nil) if WebCodecs H.264 is unavailable in the local Chromium binary so callers
// can gracefully fall back to GIF composition + ffmpeg.
func RenderHeadlessGIFMP4(parentCtx context.Context, webFS fs.FS, doc *schema.Document, rawGIF []byte) ([]byte, error) {
	if doc == nil {
		return nil, fmt.Errorf("document is nil")
	}
	if len(rawGIF) == 0 {
		return nil, fmt.Errorf("raw GIF is empty")
	}
	dc := *doc
	dc.Normalize()
	docJSON, err := json.Marshal(&dc)
	if err != nil {
		return nil, err
	}

	baseRenderURL, cleanup, err := startSingleDocRenderServer(webFS, docJSON, rawGIF)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(parentCtx, 90*time.Second)
	defer cancel()

	allocOpts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("no-default-browser-check", true),
	)
	if browserPath := capture.FindBrowser(); browserPath != "" {
		allocOpts = append(allocOpts, chromedp.ExecPath(browserPath))
	}
	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, allocOpts...)
	defer allocCancel()
	tabCtx, tabCancel := chromedp.NewContext(allocCtx)
	defer tabCancel()

	url := fmt.Sprintf("%s?mode=mp4&t=%d", baseRenderURL, time.Now().UnixNano())
	if err := chromedp.Do(tabCtx, chromedp.Navigate(url)); err != nil {
		return nil, fmt.Errorf("navigate headless MP4 renderer: %w", err)
	}
	if _, err := chromedp.Run(tabCtx, chromedp.Poll[bool](
		`window.__renderDone === true`,
		chromedp.WithPollingInterval(80*time.Millisecond),
		chromedp.WithPollingTimeout(75*time.Second),
	)); err != nil {
		return nil, fmt.Errorf("wait headless MP4 render: %w", err)
	}
	renderErr, _ := chromedp.Run(tabCtx, chromedp.Evaluate[string](`window.__renderError || ''`))
	if renderErr != "" {
		return nil, fmt.Errorf("headless MP4 JS error: %s", renderErr)
	}
	b64, err := chromedp.Run(tabCtx, chromedp.Evaluate[string](`window.__renderMP4Base64 || ''`))
	if err != nil {
		return nil, fmt.Errorf("read headless MP4 base64: %w", err)
	}
	if strings.TrimSpace(b64) == "" {
		return nil, nil
	}
	mp4Bytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil {
		return nil, fmt.Errorf("decode headless MP4 base64: %w", err)
	}
	return mp4Bytes, nil
}
