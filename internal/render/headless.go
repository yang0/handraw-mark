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
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(prep[idx].rawPNG)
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
