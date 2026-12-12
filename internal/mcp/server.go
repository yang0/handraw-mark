package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/gif"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/yang0/handraw-mark/internal/aigen"
	"github.com/yang0/handraw-mark/internal/capture"
	"github.com/yang0/handraw-mark/internal/layout"
	"github.com/yang0/handraw-mark/internal/project"
	"github.com/yang0/handraw-mark/internal/render"
	"github.com/yang0/handraw-mark/internal/schema"
	"github.com/yang0/handraw-mark/internal/server"
	"github.com/yang0/handraw-mark/internal/targets"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Server struct {
	version string
	webFS   fs.FS
	mgr     *project.Manager
}

func NewServer(version string, webFS fs.FS, mgr *project.Manager) *Server {
	return &Server{version: version, webFS: webFS, mgr: mgr}
}

// ServeStdio runs a standard MCP JSON-RPC 2.0 server over stdin/stdout so any AI agent
// (Claude Code, Antigravity, Cursor, Codex, Windsurf) can invoke 手绘图注 natively.
func (s *Server) ServeStdio(ctx context.Context, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 1024*1024), 16*1024*1024)
	enc := json.NewEncoder(out)

	for scanner.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\uFEFF"))
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "parse error"}})
			continue
		}
		resp := s.Handle(ctx, req)
		if req.ID == nil && resp == nil {
			continue
		}
		if resp != nil {
			_ = enc.Encode(resp)
		}
	}
	return scanner.Err()
}

func (s *Server) Handle(ctx context.Context, req rpcRequest) *rpcResponse {
	switch req.Method {
	case "initialize":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo": map[string]any{
					"name":    "handraw-mark",
					"title":   "手绘图注",
					"version": s.version,
				},
			},
		}
	case "notifications/initialized", "initialized":
		return nil
	case "ping":
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": toolDefinitions()}}
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: err.Error()}}
		}
		res, isErr := s.callTool(ctx, p.Name, p.Arguments)
		text, _ := json.MarshalIndent(res, "", "  ")
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": string(text)}},
				"isError": isErr,
			},
		}
	default:
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "method not found: " + req.Method},
		}
	}
}

func (s *Server) callTool(ctx context.Context, name string, rawArgs json.RawMessage) (any, bool) {
	// Always reload latest workspace state from disk before mutating so we stay in sync with open GUI.
	_, _ = s.mgr.ReloadActive()

	switch name {
	case "list_projects":
		return map[string]any{
			"active":   s.mgr.Active(),
			"projects": s.mgr.ListProjects(),
		}, false

	case "create_project":
		var a struct {
			Name string `json:"name"`
			Dir  string `json:"dir"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		p, err := s.mgr.CreateProject(a.Name, a.Dir)
		if err != nil {
			return map[string]any{"error": err.Error()}, true
		}
		live := server.NotifyLiveInstance()
		return map[string]any{"ok": true, "project": p, "liveSynced": live}, false

	case "switch_project":
		var a struct {
			IDOrPath string `json:"idOrPath"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		p, err := s.mgr.SwitchProject(a.IDOrPath)
		if err != nil {
			return map[string]any{"error": err.Error()}, true
		}
		live := server.NotifyLiveInstance()
		return map[string]any{"ok": true, "project": p, "liveSynced": live}, false

	case "get_project":
		return s.mgr.Active(), false

	case "discover_target":
		var a struct {
			Query string `json:"query"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		return targets.Discover(a.Query), false

	case "list_windows":
		wins, err := targets.ListWindows()
		if err != nil {
			return map[string]any{"error": err.Error()}, true
		}
		return wins, false

	case "add_note":
		var a struct {
			Title string  `json:"title"`
			Text  string  `json:"text"`
			Color string  `json:"color"`
			Font  string  `json:"font"`
			X     float64 `json:"x"`
			Y     float64 `json:"y"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		if a.X == 0 && a.Y == 0 {
			a.X, a.Y = 80, 1060
		}
		n, err := s.mgr.AddNote(project.ProjectNote{
			Title: a.Title, Text: a.Text, Color: a.Color, Font: a.Font, X: a.X, Y: a.Y, Width: 380, Height: 260,
		})
		if err != nil {
			return map[string]any{"error": err.Error()}, true
		}
		live := server.NotifyLiveInstance()
		return map[string]any{"ok": true, "note": n, "liveSynced": live}, false

	case "add_table":
		var a struct {
			Title      string                `json:"title"`
			HeaderTint string                `json:"headerTint"`
			X          float64               `json:"x"`
			Y          float64               `json:"y"`
			Columns    []project.TableColumn `json:"columns"`
			Rows       []project.TableRow    `json:"rows"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		if a.X == 0 && a.Y == 0 {
			a.X, a.Y = 80, 1380
		}
		t, err := s.mgr.AddTable(project.ProjectTable{
			Title: a.Title, HeaderTint: a.HeaderTint, X: a.X, Y: a.Y, Width: 960, Columns: a.Columns, Rows: a.Rows,
		})
		if err != nil {
			return map[string]any{"error": err.Error()}, true
		}
		live := server.NotifyLiveInstance()
		return map[string]any{"ok": true, "table": t, "liveSynced": live}, false

	case "crop_item":
		var a struct {
			ItemID string `json:"itemId"`
			X      int    `json:"x"`
			Y      int    `json:"y"`
			W      int    `json:"w"`
			H      int    `json:"h"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		it, err := s.mgr.CropItem(a.ItemID, a.X, a.Y, a.W, a.H)
		if err != nil {
			return map[string]any{"error": err.Error()}, true
		}
		live := server.NotifyLiveInstance()
		return map[string]any{"ok": true, "item": it, "liveSynced": live}, false

	case "generate_image":
		var a struct {
			Prompt string `json:"prompt"`
			Title  string `json:"title"`
			Size   string `json:"size"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		imgBytes, err := aigen.GenerateImage(ctx, aigen.DefaultConfig(), a.Prompt, a.Size)
		if err != nil {
			return map[string]any{"error": err.Error()}, true
		}
		if strings.TrimSpace(a.Title) == "" {
			a.Title = "AI 生成配图"
		}
		it, err := s.mgr.AddImageBytes(a.Title, imgBytes, schema.SourceMeta{
			Kind: "ai", CapturedAt: time.Now().Format(time.RFC3339),
		}, nil, nil)
		if err != nil {
			return map[string]any{"error": err.Error()}, true
		}
		live := server.NotifyLiveInstance()
		return map[string]any{"ok": true, "item": it, "liveSynced": live}, false

	case "capture_and_annotate":
		return s.toolCaptureAndAnnotate(ctx, rawArgs)

	case "capture_sequence":
		return s.toolCaptureSequence(ctx, rawArgs)

	case "annotate_item":
		return s.toolAnnotateItem(ctx, rawArgs)

	case "delete_item":
		return s.toolDeleteItem(rawArgs)

	case "export_project":
		return s.toolExportProject(ctx, rawArgs)

	case "add_blank_page":
		return s.toolAddBlankPage(rawArgs)

	case "add_media_file":
		return s.toolAddMediaFile(rawArgs)

	case "transfer_cards":
		return s.toolTransferCards(rawArgs)

	case "get_gif_info":
		return s.toolGetGIFInfo(rawArgs)

	case "edit_gif_timeline":
		return s.toolEditGIFTimeline(rawArgs)

	case "export_media":
		return s.toolExportMedia(ctx, rawArgs)

	default:
		return map[string]any{"error": "unknown tool: " + name}, true
	}
}

func (s *Server) toolCaptureAndAnnotate(ctx context.Context, rawArgs json.RawMessage) (any, bool) {
	var a struct {
		Target    string              `json:"target"`
		URL       string              `json:"url"`
		Window    string              `json:"window"`
		FullPage  bool                `json:"fullPage"`
		Click     string              `json:"click"`
		Steps     []capture.WebAction `json:"steps"`
		Marks     []string            `json:"marks"`
		Frame     string              `json:"frame"`
		Preset    string              `json:"preset"`
		Font      string              `json:"font"`
		Color     string              `json:"color"`
		Title     string              `json:"title"`
		ItemTitle string              `json:"itemTitle"`
		ItemID    string              `json:"itemId"`
		Width     int                 `json:"width"`
		Height    int                 `json:"height"`
		WaitMs    int                 `json:"waitMs"`
		OutPath   string              `json:"outPath"`
	}
	_ = json.Unmarshal(rawArgs, &a)
	if a.Frame == "" {
		a.Frame = "paper"
	}
	if a.Preset == "" {
		a.Preset = "balsamiq-warm"
	}

	var capRes *capture.CaptureResult
	var err error
	if a.Window != "" {
		wins, _ := targets.ListWindows()
		ql := strings.ToLower(a.Window)
		for i := range wins {
			if strings.Contains(strings.ToLower(wins[i].Title), ql) {
				capRes, err = capture.CaptureWindow(wins[i])
				break
			}
		}
		if capRes == nil && err == nil {
			return map[string]any{"error": "未找到窗口: " + a.Window}, true
		}
	} else if a.URL != "" {
		capRes, err = capture.CaptureWeb(ctx, capture.WebOptions{
			URL: a.URL, Width: a.Width, Height: a.Height, WaitMs: a.WaitMs,
			FullPage: a.FullPage, ClickText: a.Click, Steps: a.Steps,
		})
	} else if a.Target != "" {
		disc := targets.Discover(a.Target)
		if !disc.Matched {
			return map[string]any{"error": "未识别目标: " + a.Target}, true
		}
		switch disc.Method {
		case "registry_web_app":
			u, cleanup, lErr := capture.LaunchWebApp(ctx, disc.LaunchWebCmd, 25*time.Second)
			if lErr != nil {
				return map[string]any{"error": lErr.Error()}, true
			}
			defer cleanup()
			capRes, err = capture.CaptureWeb(ctx, capture.WebOptions{
				URL: u, Width: a.Width, Height: a.Height, WaitMs: a.WaitMs,
				FullPage: a.FullPage, ClickText: a.Click, Steps: a.Steps,
			})
		case "url", "registry_web":
			capRes, err = capture.CaptureWeb(ctx, capture.WebOptions{
				URL: disc.ResolvedURL, Width: a.Width, Height: a.Height, WaitMs: a.WaitMs,
				FullPage: a.FullPage, ClickText: a.Click, Steps: a.Steps,
			})
		case "open_window":
			capRes, err = capture.CaptureWindow(*disc.Window)
		}
	} else {
		return map[string]any{"error": "请提供 target、url 或 window 之一"}, true
	}
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}

	pageTitle := strings.TrimSpace(a.Title)
	if pageTitle == "" {
		pageTitle = capRes.PageTitle
	}
	cardTitle := strings.TrimSpace(a.ItemTitle)
	if cardTitle == "" {
		cardTitle = pageTitle
	}

	doc := &schema.Document{
		Version: schema.CurrentVersion,
		Canvas:  schema.CanvasSpec{Width: capRes.Width, Height: capRes.Height, DevicePixelRatio: capRes.DPR, Frame: a.Frame, Title: pageTitle},
		Source:  schema.SourceMeta{Kind: capRes.SourceKind, URL: capRes.SourceURL, WindowTitle: capRes.PageTitle, CapturedAt: time.Now().Format(time.RFC3339)},
		Theme:   schema.DefaultTheme(a.Preset),
	}
	if a.Font != "" {
		doc.Theme.FontFamily = a.Font
	}
	if a.Color != "" {
		doc.Theme.DefaultColor = a.Color
	}
	matched, unmatched := layout.ApplyMarks(doc, capRes.Elements, a.Marks, true)

	var item *project.ProjectItem
	if strings.TrimSpace(a.ItemID) != "" {
		item, err = s.mgr.UpdateItemDoc(strings.TrimSpace(a.ItemID), *doc)
		if err == nil && cardTitle != "" && cardTitle != item.Title {
			if updated, uErr := s.mgr.UpdateItemMeta(item.ID, &cardTitle, nil, nil); uErr == nil && updated != nil {
				item = updated
			}
		}
	}
	if item == nil {
		item, err = s.mgr.AddImageBytes(cardTitle, capRes.PNG, doc.Source, nil, doc)
		if err != nil {
			return map[string]any{"error": err.Error()}, true
		}
	}

	outPath := a.OutPath
	if outPath != "" {
		rendered, rErr := render.RenderHeadlessPNG(ctx, s.webFS, doc, capRes.PNG)
		if rErr != nil {
			return map[string]any{"error": rErr.Error()}, true
		}
		_ = os.MkdirAll(filepath.Dir(outPath), 0o755)
		if wErr := os.WriteFile(outPath, rendered, 0o644); wErr != nil {
			return map[string]any{"error": wErr.Error()}, true
		}
	}

	live := server.NotifyLiveInstance()
	return map[string]any{
		"ok":          true,
		"itemId":      item.ID,
		"title":       item.Title,
		"annotations": len(doc.Annotations),
		"matched":     matched,
		"unmatched":   unmatched,
		"actionLogs":  capRes.ActionLogs,
		"outPath":     outPath,
		"liveSynced":  live,
	}, false
}

func (s *Server) toolCaptureSequence(ctx context.Context, rawArgs json.RawMessage) (any, bool) {
	var a struct {
		Target       string              `json:"target"`
		URL          string              `json:"url"`
		Steps        []capture.WebAction `json:"steps"`
		OutDir       string              `json:"outDir"`
		Frame        string              `json:"frame"`
		Preset       string              `json:"preset"`
		Font         string              `json:"font"`
		Color        string              `json:"color"`
		Width        int                 `json:"width"`
		Height       int                 `json:"height"`
		WaitMs       int                 `json:"waitMs"`
		SaveRaw      bool                `json:"saveRaw"`
		SaveElements bool                `json:"saveElements"`
		AddToProject *bool               `json:"addToProject"`
	}
	_ = json.Unmarshal(rawArgs, &a)
	if a.Frame == "" {
		a.Frame = "paper"
	}
	if a.Preset == "" {
		a.Preset = "balsamiq-warm"
	}
	addToProj := true
	if a.AddToProject != nil {
		addToProj = *a.AddToProject
	}

	var seq *capture.SequenceResult
	var err error
	if a.URL != "" {
		seq, err = capture.CaptureWebSequence(ctx, capture.WebOptions{
			URL: a.URL, Width: a.Width, Height: a.Height, WaitMs: a.WaitMs, Steps: a.Steps,
		})
	} else if a.Target != "" {
		disc := targets.Discover(a.Target)
		if !disc.Matched {
			return map[string]any{"error": "未识别目标: " + a.Target}, true
		}
		switch disc.Method {
		case "registry_web_app":
			u, cleanup, lErr := capture.LaunchWebApp(ctx, disc.LaunchWebCmd, 25*time.Second)
			if lErr != nil {
				return map[string]any{"error": lErr.Error()}, true
			}
			defer cleanup()
			seq, err = capture.CaptureWebSequence(ctx, capture.WebOptions{
				URL: u, Width: a.Width, Height: a.Height, WaitMs: a.WaitMs, Steps: a.Steps,
			})
		case "url", "registry_web":
			seq, err = capture.CaptureWebSequence(ctx, capture.WebOptions{
				URL: disc.ResolvedURL, Width: a.Width, Height: a.Height, WaitMs: a.WaitMs, Steps: a.Steps,
			})
		default:
			return map[string]any{"error": "capture_sequence 仅支持网页或本地 Web 应用目标"}, true
		}
	} else {
		return map[string]any{"error": "请提供 target 或 url"}, true
	}
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}

	docs := make([]*schema.Document, len(seq.Frames))
	batchItems := make([]render.BatchRenderItem, len(seq.Frames))
	frameLogs := make([]map[string]any, len(seq.Frames))

	for i, fr := range seq.Frames {
		capRes := fr.Capture
		frameTitle := strings.TrimSpace(fr.Title)
		if frameTitle == "" {
			frameTitle = capRes.PageTitle
		}
		if frameTitle == "" {
			frameTitle = fr.Name
		}
		doc := &schema.Document{
			Version: schema.CurrentVersion,
			Canvas:  schema.CanvasSpec{Width: capRes.Width, Height: capRes.Height, DevicePixelRatio: capRes.DPR, Frame: a.Frame, Title: frameTitle},
			Source:  schema.SourceMeta{Kind: capRes.SourceKind, URL: capRes.SourceURL, WindowTitle: capRes.PageTitle, CapturedAt: time.Now().Format(time.RFC3339)},
			Theme:   schema.DefaultTheme(a.Preset),
		}
		if a.Font != "" {
			doc.Theme.FontFamily = a.Font
		}
		if a.Color != "" {
			doc.Theme.DefaultColor = a.Color
		}
		matched, unmatched := layout.ApplyMarks(doc, capRes.Elements, fr.Marks, true)
		docs[i] = doc
		batchItems[i] = render.BatchRenderItem{Doc: doc, RawBasePNG: capRes.PNG}

		slug := mcpSanitizeName(fr.Name)
		if slug == "" {
			slug = fmt.Sprintf("frame-%02d", i+1)
		}
		frameLogs[i] = map[string]any{
			"name":        slug,
			"title":       frameTitle,
			"annotations": len(doc.Annotations),
			"matched":     matched,
			"unmatched":   unmatched,
		}
	}

	var renderedPNGs [][]byte
	if strings.TrimSpace(a.OutDir) != "" {
		if err := os.MkdirAll(a.OutDir, 0o755); err != nil {
			return map[string]any{"error": err.Error()}, true
		}
		renderedPNGs, err = render.RenderBatchHeadlessPNG(ctx, s.webFS, batchItems)
		if err != nil {
			return map[string]any{"error": err.Error()}, true
		}
	}

	for i, fr := range seq.Frames {
		slug := frameLogs[i]["name"].(string)
		if len(renderedPNGs) > i {
			outPath := filepath.Join(a.OutDir, slug+".png")
			if wErr := os.WriteFile(outPath, renderedPNGs[i], 0o644); wErr == nil {
				frameLogs[i]["outPath"] = outPath
			}
			if a.SaveRaw {
				rawPath := filepath.Join(a.OutDir, slug+".raw.png")
				_ = os.WriteFile(rawPath, fr.Capture.PNG, 0o644)
				frameLogs[i]["rawPath"] = rawPath
			}
			if a.SaveElements && fr.Capture.Elements != nil {
				elPath := filepath.Join(a.OutDir, slug+".elements.json")
				if b, jErr := json.MarshalIndent(fr.Capture.Elements, "", "  "); jErr == nil {
					_ = os.WriteFile(elPath, b, 0o644)
					frameLogs[i]["elementsPath"] = elPath
				}
			}
		}
		if addToProj {
			title := frameLogs[i]["title"].(string)
			if it, aErr := s.mgr.AddImageBytes(title, fr.Capture.PNG, docs[i].Source, nil, docs[i]); aErr == nil && it != nil {
				frameLogs[i]["itemId"] = it.ID
			}
		}
	}

	live := false
	if addToProj {
		live = server.NotifyLiveInstance()
	}
	return map[string]any{
		"ok":         true,
		"frameCount": len(frameLogs),
		"frames":     frameLogs,
		"actionLogs": seq.ActionLogs,
		"liveSynced": live,
	}, false
}

func (s *Server) toolAnnotateItem(ctx context.Context, rawArgs json.RawMessage) (any, bool) {
	var a struct {
		ItemID       string   `json:"itemId"`
		Marks        []string `json:"marks"`
		ReplaceMarks *bool    `json:"replaceMarks"`
		ElementsPath string   `json:"elementsPath"`
		Preset       string   `json:"preset"`
		Font         string   `json:"font"`
		Color        string   `json:"color"`
		Frame        string   `json:"frame"`
		Title        string   `json:"title"`
		ItemTitle    string   `json:"itemTitle"`
		StartFrame   *int     `json:"startFrame"`
		EndFrame     *int     `json:"endFrame"`
		OutPath      string   `json:"outPath"`
	}
	_ = json.Unmarshal(rawArgs, &a)
	if strings.TrimSpace(a.ItemID) == "" {
		return map[string]any{"error": "itemId is required"}, true
	}
	it, err := s.mgr.GetItem(strings.TrimSpace(a.ItemID))
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}

	doc := it.Doc
	if a.Preset != "" {
		doc.Theme = schema.DefaultTheme(a.Preset)
	}
	if a.Font != "" {
		doc.Theme.FontFamily = a.Font
	}
	if a.Color != "" {
		doc.Theme.DefaultColor = a.Color
	}
	if a.Frame != "" {
		doc.Canvas.Frame = a.Frame
	}
	if a.Title != "" {
		doc.Canvas.Title = a.Title
	}

	var em *schema.ElementMap
	if strings.TrimSpace(a.ElementsPath) != "" {
		if b, rErr := os.ReadFile(a.ElementsPath); rErr == nil {
			var parsed schema.ElementMap
			if json.Unmarshal(b, &parsed) == nil {
				em = &parsed
			}
		}
	}

	replace := true
	if a.ReplaceMarks != nil {
		replace = *a.ReplaceMarks
	}
	if len(a.Marks) == 0 {
		replace = false
	}
	prevCount := len(doc.Annotations)
	if replace {
		prevCount = 0
	}
	matched, unmatched := layout.ApplyMarks(&doc, em, a.Marks, replace)

	if a.StartFrame != nil || a.EndFrame != nil {
		sf, ef := normalizeFrameRange(a.StartFrame, a.EndFrame, s.gifFrameCountForItem(it))
		for i := prevCount; i < len(doc.Annotations); i++ {
			if sf != nil {
				v := *sf
				doc.Annotations[i].StartFrame = &v
			}
			if ef != nil {
				v := *ef
				doc.Annotations[i].EndFrame = &v
			}
		}
	}

	updated, err := s.mgr.UpdateItemDoc(it.ID, doc)
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	if strings.TrimSpace(a.ItemTitle) != "" {
		nt := strings.TrimSpace(a.ItemTitle)
		if u2, uErr := s.mgr.UpdateItemMeta(it.ID, &nt, nil, nil); uErr == nil && u2 != nil {
			updated = u2
		}
	}

	if strings.TrimSpace(a.OutPath) != "" {
		rawPNG, rErr := s.mgr.ReadItemAsset(it.ID)
		if rErr != nil {
			return map[string]any{"error": rErr.Error()}, true
		}
		rendered, rrErr := render.RenderHeadlessPNG(ctx, s.webFS, &doc, rawPNG)
		if rrErr != nil {
			return map[string]any{"error": rrErr.Error()}, true
		}
		_ = os.MkdirAll(filepath.Dir(a.OutPath), 0o755)
		if wErr := os.WriteFile(a.OutPath, rendered, 0o644); wErr != nil {
			return map[string]any{"error": wErr.Error()}, true
		}
	}

	annIDs := make([]string, 0, len(updated.Doc.Annotations))
	for _, ann := range updated.Doc.Annotations {
		annIDs = append(annIDs, ann.ID)
	}

	live := server.NotifyLiveInstance()
	return map[string]any{
		"ok":            true,
		"itemId":        updated.ID,
		"title":         updated.Title,
		"annotations":   len(updated.Doc.Annotations),
		"annotationIds": annIDs,
		"matched":       matched,
		"unmatched":     unmatched,
		"outPath":       a.OutPath,
		"liveSynced":    live,
	}, false
}

func (s *Server) toolDeleteItem(rawArgs json.RawMessage) (any, bool) {
	var a struct {
		ItemID string `json:"itemId"`
	}
	_ = json.Unmarshal(rawArgs, &a)
	if strings.TrimSpace(a.ItemID) == "" {
		return map[string]any{"error": "itemId is required"}, true
	}
	if err := s.mgr.DeleteItem(strings.TrimSpace(a.ItemID)); err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	live := server.NotifyLiveInstance()
	return map[string]any{"ok": true, "deleted": a.ItemID, "liveSynced": live}, false
}

func (s *Server) toolExportProject(ctx context.Context, rawArgs json.RawMessage) (any, bool) {
	var a struct {
		OutDir string `json:"outDir"`
		Prefix string `json:"prefix"`
		Frame  string `json:"frame"`
	}
	_ = json.Unmarshal(rawArgs, &a)
	p := s.mgr.Active()
	if p == nil {
		return map[string]any{"error": "no active project"}, true
	}
	outDir := strings.TrimSpace(a.OutDir)
	if outDir == "" {
		outDir = filepath.Join(p.Dir, "exports")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	if len(p.Items) == 0 {
		return map[string]any{"ok": true, "project": p.Name, "outDir": outDir, "count": 0, "files": []any{}}, false
	}

	batch := make([]render.BatchRenderItem, 0, len(p.Items))
	for _, it := range p.Items {
		rawPNG, err := s.mgr.ReadItemAsset(it.ID)
		if err != nil {
			return map[string]any{"error": err.Error()}, true
		}
		dc := it.Doc
		if strings.TrimSpace(a.Frame) != "" {
			dc.Canvas.Frame = strings.TrimSpace(a.Frame)
		}
		dc.Normalize()
		batch = append(batch, render.BatchRenderItem{Doc: &dc, RawBasePNG: rawPNG})
	}
	rendered, err := render.RenderBatchHeadlessPNG(ctx, s.webFS, batch)
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}

	files := make([]map[string]any, 0, len(rendered))
	for i, b := range rendered {
		it := p.Items[i]
		base := mcpSanitizeName(it.Title)
		if base == "" {
			base = fmt.Sprintf("slide-%02d", i+1)
		}
		fp := project.UniqueExportPNGPath(outDir, fmt.Sprintf("%s%02d_%s", a.Prefix, i+1, base))
		if err := os.WriteFile(fp, b, 0o644); err != nil {
			return map[string]any{"error": err.Error()}, true
		}
		files = append(files, map[string]any{
			"index":       i + 1,
			"itemId":      it.ID,
			"title":       it.Title,
			"annotations": len(it.Doc.Annotations),
			"outPath":     fp,
		})
	}
	return map[string]any{
		"ok":      true,
		"project": p.Name,
		"outDir":  outDir,
		"count":   len(files),
		"files":   files,
	}, false
}

func (s *Server) gifFrameCountForItem(it *project.ProjectItem) int {
	if it == nil || !strings.HasSuffix(strings.ToLower(it.AssetFile), ".gif") {
		return 0
	}
	raw, err := s.mgr.ReadItemAsset(it.ID)
	if err != nil {
		return 0
	}
	dec, err := gif.DecodeAll(bytes.NewReader(raw))
	if err != nil {
		return 0
	}
	return len(dec.Image)
}

func normalizeFrameRange(sf, ef *int, frameCount int) (*int, *int) {
	var outSF, outEF *int
	if sf != nil {
		v := *sf
		if v < 0 {
			v = 0
		}
		if frameCount > 0 && v >= frameCount {
			v = frameCount - 1
		}
		outSF = &v
	}
	if ef != nil {
		v := *ef
		if v < 0 {
			v = 0
		}
		if frameCount > 0 && v >= frameCount {
			v = frameCount - 1
		}
		outEF = &v
	}
	if outSF != nil && outEF != nil && *outEF < *outSF {
		v := *outSF
		outEF = &v
	}
	return outSF, outEF
}

func (s *Server) toolAddBlankPage(rawArgs json.RawMessage) (any, bool) {
	var a struct {
		Title       string        `json:"title"`
		Width       int           `json:"width"`
		Height      int           `json:"height"`
		BgColor     string        `json:"bgColor"`
		DropPos     *schema.Point `json:"dropPos"`
		AfterItemID string        `json:"afterItemId"`
	}
	_ = json.Unmarshal(rawArgs, &a)
	it, err := s.mgr.AddBlankPage(a.Title, a.Width, a.Height, a.BgColor, a.DropPos, a.AfterItemID)
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	live := server.NotifyLiveInstance()
	return map[string]any{"ok": true, "item": it, "liveSynced": live}, false
}

func (s *Server) toolAddMediaFile(rawArgs json.RawMessage) (any, bool) {
	var a struct {
		FilePath string        `json:"filePath"`
		Title    string        `json:"title"`
		DropPos  *schema.Point `json:"dropPos"`
	}
	_ = json.Unmarshal(rawArgs, &a)
	fp := strings.TrimSpace(a.FilePath)
	if fp == "" {
		return map[string]any{"error": "filePath is required"}, true
	}
	it, err := s.mgr.AddImageFile(fp, a.DropPos)
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	if nt := strings.TrimSpace(a.Title); nt != "" && nt != it.Title {
		if u, uErr := s.mgr.UpdateItemMeta(it.ID, &nt, nil, nil); uErr == nil && u != nil {
			it = u
		}
	}
	live := server.NotifyLiveInstance()
	return map[string]any{
		"ok":         true,
		"item":       it,
		"isGif":      strings.HasSuffix(strings.ToLower(it.AssetFile), ".gif"),
		"liveSynced": live,
	}, false
}

func (s *Server) toolTransferCards(rawArgs json.RawMessage) (any, bool) {
	var req project.TransferRequest
	if err := json.Unmarshal(rawArgs, &req); err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	if len(req.ItemIDs) == 0 && len(req.NoteIDs) == 0 && len(req.TableIDs) == 0 {
		return map[string]any{"error": "请至少提供 itemIds、noteIds 或 tableIds 之一"}, true
	}
	res, err := s.mgr.TransferFromProject(req)
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	live := server.NotifyLiveInstance()
	return map[string]any{
		"ok":            true,
		"count":         res.Count,
		"moved":         res.Moved,
		"addedItemIds":  res.AddedItemIDs,
		"addedNoteIds":  res.AddedNoteIDs,
		"addedTableIds": res.AddedTableIDs,
		"liveSynced":    live,
	}, false
}

func (s *Server) toolGetGIFInfo(rawArgs json.RawMessage) (any, bool) {
	var a struct {
		ItemID string `json:"itemId"`
	}
	_ = json.Unmarshal(rawArgs, &a)
	id := strings.TrimSpace(a.ItemID)
	if id == "" {
		return map[string]any{"error": "itemId is required"}, true
	}
	it, err := s.mgr.GetItem(id)
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	if !strings.HasSuffix(strings.ToLower(it.AssetFile), ".gif") {
		return map[string]any{"error": fmt.Sprintf("item %s is not a GIF (%s)", it.ID, it.AssetFile)}, true
	}
	raw, err := s.mgr.ReadItemAsset(it.ID)
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	dec, err := gif.DecodeAll(bytes.NewReader(raw))
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}

	frameCount := len(dec.Image)
	gifW, gifH := dec.Config.Width, dec.Config.Height
	if (gifW <= 0 || gifH <= 0) && frameCount > 0 {
		b := dec.Image[0].Bounds()
		gifW, gifH = b.Dx(), b.Dy()
	}

	delaysMs := make([]int, frameCount)
	totalMs := 0
	for i := 0; i < frameCount; i++ {
		d := 10
		if i < len(dec.Delay) && dec.Delay[i] > 0 {
			d = dec.Delay[i]
		}
		ms := d * 10
		if ms < 20 {
			ms = 20
		}
		delaysMs[i] = ms
		totalMs += ms
	}

	trimStart := 0
	trimEnd := frameCount - 1
	if trimEnd < 0 {
		trimEnd = 0
	}
	speed := 1.0
	if it.Doc.GIFEdit != nil {
		if it.Doc.GIFEdit.TrimStart > 0 && it.Doc.GIFEdit.TrimStart < frameCount {
			trimStart = it.Doc.GIFEdit.TrimStart
		}
		if it.Doc.GIFEdit.TrimEnd > 0 && it.Doc.GIFEdit.TrimEnd < frameCount {
			trimEnd = it.Doc.GIFEdit.TrimEnd
		}
		if trimEnd < trimStart {
			trimEnd = trimStart
		}
		if it.Doc.GIFEdit.Speed > 0 {
			speed = math.Max(0.25, math.Min(4.0, it.Doc.GIFEdit.Speed))
		}
	}

	trimmedMs := 0
	for i := trimStart; i <= trimEnd && i < frameCount; i++ {
		ms := int(math.Round(float64(delaysMs[i]) / speed))
		if ms < 20 {
			ms = 20
		}
		trimmedMs += ms
	}

	anns := make([]map[string]any, 0, len(it.Doc.Annotations))
	for _, ann := range it.Doc.Annotations {
		labelText := ""
		if ann.Label != nil {
			labelText = ann.Label.Text
		}
		anns = append(anns, map[string]any{
			"id":         ann.ID,
			"type":       ann.Type,
			"label":      labelText,
			"startFrame": ann.StartFrame,
			"endFrame":   ann.EndFrame,
			"fullClip":   ann.StartFrame == nil && ann.EndFrame == nil,
		})
	}

	return map[string]any{
		"ok":                 true,
		"itemId":             it.ID,
		"title":              it.Title,
		"assetFile":          it.AssetFile,
		"width":              gifW,
		"height":             gifH,
		"frameCount":         frameCount,
		"loopCount":          dec.LoopCount,
		"frameDelaysMs":      delaysMs,
		"totalDurationMs":    totalMs,
		"trimmedDurationMs":  trimmedMs,
		"gifEdit":            it.Doc.GIFEdit,
		"effectiveTrimStart": trimStart,
		"effectiveTrimEnd":   trimEnd,
		"effectiveSpeed":     speed,
		"annotations":        anns,
	}, false
}

func (s *Server) toolEditGIFTimeline(rawArgs json.RawMessage) (any, bool) {
	type annTimingPatch struct {
		AnnotationID string `json:"annotationId"`
		StartFrame   *int   `json:"startFrame"`
		EndFrame     *int   `json:"endFrame"`
		FullClip     bool   `json:"fullClip"`
	}
	var a struct {
		ItemID            string           `json:"itemId"`
		TrimStart         *int             `json:"trimStart"`
		TrimEnd           *int             `json:"trimEnd"`
		Speed             *float64         `json:"speed"`
		ResetEdit         bool             `json:"resetEdit"`
		AnnotationTimings []annTimingPatch `json:"annotationTimings"`
	}
	if err := json.Unmarshal(rawArgs, &a); err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	id := strings.TrimSpace(a.ItemID)
	if id == "" {
		return map[string]any{"error": "itemId is required"}, true
	}
	it, err := s.mgr.GetItem(id)
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	frameCount := s.gifFrameCountForItem(it)
	doc := it.Doc

	if a.ResetEdit {
		doc.GIFEdit = nil
	}
	if a.TrimStart != nil || a.TrimEnd != nil || a.Speed != nil {
		ed := schema.GIFEditSpec{Speed: 1.0}
		if doc.GIFEdit != nil {
			ed = *doc.GIFEdit
			if ed.Speed <= 0 {
				ed.Speed = 1.0
			}
		}
		if a.TrimStart != nil {
			v := *a.TrimStart
			if v < 0 {
				v = 0
			}
			if frameCount > 0 && v >= frameCount {
				v = frameCount - 1
			}
			ed.TrimStart = v
		}
		if a.TrimEnd != nil {
			v := *a.TrimEnd
			if v <= 0 {
				ed.TrimEnd = 0
			} else {
				if frameCount > 0 && v >= frameCount {
					v = frameCount - 1
				}
				ed.TrimEnd = v
			}
		}
		if ed.TrimEnd > 0 && ed.TrimEnd < ed.TrimStart {
			ed.TrimEnd = ed.TrimStart
		}
		if a.Speed != nil {
			sp := *a.Speed
			if math.IsNaN(sp) || math.IsInf(sp, 0) || sp <= 0 {
				sp = 1.0
			}
			ed.Speed = math.Max(0.25, math.Min(4.0, sp))
		}
		if ed.TrimStart == 0 && (ed.TrimEnd == 0 || (frameCount > 0 && ed.TrimEnd >= frameCount-1)) && math.Abs(ed.Speed-1.0) < 1e-6 {
			doc.GIFEdit = nil
		} else {
			doc.GIFEdit = &ed
		}
	}

	updatedAnns := 0
	notFoundAnns := make([]string, 0)
	for _, patch := range a.AnnotationTimings {
		pid := strings.TrimSpace(patch.AnnotationID)
		if pid == "" {
			continue
		}
		found := false
		for i := range doc.Annotations {
			if doc.Annotations[i].ID != pid {
				continue
			}
			found = true
			if patch.FullClip {
				doc.Annotations[i].StartFrame = nil
				doc.Annotations[i].EndFrame = nil
			} else {
				sf, ef := normalizeFrameRange(patch.StartFrame, patch.EndFrame, frameCount)
				doc.Annotations[i].StartFrame = sf
				doc.Annotations[i].EndFrame = ef
			}
			updatedAnns++
			break
		}
		if !found {
			notFoundAnns = append(notFoundAnns, pid)
		}
	}

	updated, err := s.mgr.UpdateItemDoc(it.ID, doc)
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	live := server.NotifyLiveInstance()
	return map[string]any{
		"ok":                   true,
		"itemId":               updated.ID,
		"frameCount":           frameCount,
		"gifEdit":              updated.Doc.GIFEdit,
		"updatedAnnotations":   updatedAnns,
		"notFoundAnnotations":  notFoundAnns,
		"liveSynced":           live,
	}, false
}

func (s *Server) toolExportMedia(ctx context.Context, rawArgs json.RawMessage) (any, bool) {
	var a struct {
		ItemID  string `json:"itemId"`
		Format  string `json:"format"` // gif | mp4 | png
		OutPath string `json:"outPath"`
		Frame   string `json:"frame"`
	}
	if err := json.Unmarshal(rawArgs, &a); err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	id := strings.TrimSpace(a.ItemID)
	if id == "" {
		return map[string]any{"error": "itemId is required"}, true
	}
	it, err := s.mgr.GetItem(id)
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}
	rawAsset, err := s.mgr.ReadItemAsset(it.ID)
	if err != nil {
		return map[string]any{"error": err.Error()}, true
	}

	isGIF := strings.HasSuffix(strings.ToLower(it.AssetFile), ".gif")
	format := strings.ToLower(strings.TrimSpace(a.Format))
	if format == "" {
		if isGIF {
			format = "gif"
		} else {
			format = "png"
		}
	}

	renderDoc := it.Doc
	if strings.TrimSpace(a.Frame) != "" {
		renderDoc.Canvas.Frame = strings.TrimSpace(a.Frame)
	}
	renderDoc.Normalize()

	switch format {
	case "png":
		rendered, rErr := render.RenderHeadlessPNG(ctx, s.webFS, &renderDoc, rawAsset)
		if rErr != nil {
			return map[string]any{"error": rErr.Error()}, true
		}
		outPath, sErr := s.mgr.SaveItemExportPNG(it.ID, it.Doc, rendered, a.OutPath)
		if sErr != nil {
			return map[string]any{"error": sErr.Error()}, true
		}
		return map[string]any{
			"ok":      true,
			"itemId":  it.ID,
			"format":  "png",
			"outPath": outPath,
			"bytes":   len(rendered),
		}, false

	case "gif", "mp4":
		if !isGIF {
			return map[string]any{"error": fmt.Sprintf("item %s is not a GIF (%s), cannot export as %s", it.ID, it.AssetFile, format)}, true
		}
		dec, dErr := gif.DecodeAll(bytes.NewReader(rawAsset))
		if dErr != nil {
			return map[string]any{"error": dErr.Error()}, true
		}
		frameCount := len(dec.Image)
		trimStart := 0
		trimEnd := frameCount - 1
		if trimEnd < 0 {
			trimEnd = 0
		}
		speed := 1.0
		if renderDoc.GIFEdit != nil {
			if renderDoc.GIFEdit.TrimStart > 0 && renderDoc.GIFEdit.TrimStart < frameCount {
				trimStart = renderDoc.GIFEdit.TrimStart
			}
			if renderDoc.GIFEdit.TrimEnd > 0 && renderDoc.GIFEdit.TrimEnd < frameCount {
				trimEnd = renderDoc.GIFEdit.TrimEnd
			}
			if trimEnd < trimStart {
				trimEnd = trimStart
			}
			if renderDoc.GIFEdit.Speed > 0 {
				speed = math.Max(0.25, math.Min(4.0, renderDoc.GIFEdit.Speed))
			}
		}

		if format == "gif" {
			segs, ovErr := render.RenderHeadlessGIFOverlays(ctx, s.webFS, &renderDoc, rawAsset, frameCount)
			if ovErr != nil {
				return map[string]any{"error": ovErr.Error()}, true
			}
			outGIF := rawAsset
			needCompose := len(segs) > 0 || trimStart > 0 || trimEnd < frameCount-1 || math.Abs(speed-1.0) > 1e-6
			if needCompose {
				opts := capture.GIFComposeOptions{
					TrimStart: trimStart,
					TrimEnd:   trimEnd,
					Speed:     speed,
					Segments:  segs,
				}
				var cErr error
				outGIF, cErr = capture.ComposeAnnotatedGIFWithOptions(rawAsset, opts)
				if cErr != nil {
					return map[string]any{"error": cErr.Error()}, true
				}
			}
			outPath, sErr := s.mgr.SaveItemExportGIF(it.ID, it.Doc, outGIF, a.OutPath)
			if sErr != nil {
				return map[string]any{"error": sErr.Error()}, true
			}
			return map[string]any{
				"ok":         true,
				"itemId":     it.ID,
				"format":     "gif",
				"outPath":    outPath,
				"bytes":      len(outGIF),
				"segments":   len(segs),
				"frameCount": frameCount,
				"trimStart":  trimStart,
				"trimEnd":    trimEnd,
				"speed":      speed,
			}, false
		}

		// format == "mp4": try headless Chromium WebCodecs H.264 first, then fall back to GIF compose + ffmpeg.
		encoder := "webcodecs"
		mp4Bytes, wcErr := render.RenderHeadlessGIFMP4(ctx, s.webFS, &renderDoc, rawAsset)
		if wcErr != nil || len(mp4Bytes) == 0 {
			encoder = "ffmpeg"
			segs, ovErr := render.RenderHeadlessGIFOverlays(ctx, s.webFS, &renderDoc, rawAsset, frameCount)
			if ovErr != nil {
				return map[string]any{"error": ovErr.Error()}, true
			}
			composedGIF := rawAsset
			if len(segs) > 0 || trimStart > 0 || trimEnd < frameCount-1 || math.Abs(speed-1.0) > 1e-6 {
				var cErr error
				composedGIF, cErr = capture.ComposeAnnotatedGIFWithOptions(rawAsset, capture.GIFComposeOptions{
					TrimStart: trimStart,
					TrimEnd:   trimEnd,
					Speed:     speed,
					Segments:  segs,
				})
				if cErr != nil {
					return map[string]any{"error": cErr.Error()}, true
				}
			}
			var ffErr error
			mp4Bytes, ffErr = capture.ConvertGIFToMP4ViaFFmpeg(composedGIF)
			if ffErr != nil {
				if wcErr != nil {
					return map[string]any{"error": fmt.Sprintf("WebCodecs (%v) and ffmpeg (%v) both failed", wcErr, ffErr)}, true
				}
				return map[string]any{"error": ffErr.Error()}, true
			}
		}

		outPath, sErr := s.mgr.SaveItemExportMP4(it.ID, it.Doc, mp4Bytes, a.OutPath)
		if sErr != nil {
			return map[string]any{"error": sErr.Error()}, true
		}
		return map[string]any{
			"ok":         true,
			"itemId":     it.ID,
			"format":     "mp4",
			"outPath":    outPath,
			"bytes":      len(mp4Bytes),
			"encoder":    encoder,
			"frameCount": frameCount,
			"trimStart":  trimStart,
			"trimEnd":    trimEnd,
			"speed":      speed,
		}, false

	default:
		return map[string]any{"error": "unsupported format: " + format + " (expected gif, mp4, or png)"}, true
	}
}

var mcpUnsafeChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]+`)

func mcpSanitizeName(name string) string {
	s := strings.TrimSpace(name)
	s = mcpUnsafeChars.ReplaceAllString(s, "_")
	s = strings.Join(strings.Fields(s), "_")
	s = strings.Trim(s, "._- ")
	if len([]rune(s)) > 48 {
		s = string([]rune(s)[:48])
	}
	return s
}

func toolDefinitions() []map[string]any {
	return []map[string]any{
		{"name": "list_projects", "description": "列出手绘图注中保存的全部标注项目及当前激活项目", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}}},
		{"name": "create_project", "description": "新建并激活一个标注项目文件夹（含 project.hmark.json）", "inputSchema": map[string]any{"type": "object", "required": []string{"name"}, "properties": map[string]any{"name": map[string]any{"type": "string"}, "dir": map[string]any{"type": "string"}}}},
		{"name": "switch_project", "description": "切换到之前保存的项目（按 ID、名称或目录路径）", "inputSchema": map[string]any{"type": "object", "required": []string{"idOrPath"}, "properties": map[string]any{"idOrPath": map[string]any{"type": "string"}}}},
		{"name": "get_project", "description": "读取当前激活项目的全部图片、标注、Note 贴纸和表格", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}}},
		{"name": "discover_target", "description": "自动发现本地客户端、桌面窗口或网页 URL", "inputSchema": map[string]any{"type": "object", "required": []string{"query"}, "properties": map[string]any{"query": map[string]any{"type": "string"}}}},
		{"name": "list_windows", "description": "枚举当前打开的 Windows 可见窗口列表", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}}},
		{"name": "capture_and_annotate", "description": "抓取网页/本地客户端/窗口（支持多步交互 steps、整页长图、方向提示 @top/@bottom、单条配色、redact 打码与 badge/rect/ellipse/highlight），并实时同步到画布", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"target": map[string]any{"type": "string"}, "url": map[string]any{"type": "string"}, "window": map[string]any{"type": "string"}, "fullPage": map[string]any{"type": "boolean"}, "click": map[string]any{"type": "string"}, "steps": map[string]any{"type": "array"}, "marks": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}, "frame": map[string]any{"type": "string"}, "preset": map[string]any{"type": "string"}, "font": map[string]any{"type": "string"}, "color": map[string]any{"type": "string"}, "title": map[string]any{"type": "string"}, "itemTitle": map[string]any{"type": "string"}, "itemId": map[string]any{"type": "string"}, "width": map[string]any{"type": "integer"}, "height": map[string]any{"type": "integer"}, "waitMs": map[string]any{"type": "integer"}, "outPath": map[string]any{"type": "string"}}}},
		{"name": "capture_sequence", "description": "在单次浏览器会话中执行多步交互（click/fill/press/wait/scroll/snap），一次连拍多张教学分镜并自动标注同步到画布", "inputSchema": map[string]any{"type": "object", "required": []string{"steps"}, "properties": map[string]any{"target": map[string]any{"type": "string"}, "url": map[string]any{"type": "string"}, "steps": map[string]any{"type": "array"}, "outDir": map[string]any{"type": "string"}, "frame": map[string]any{"type": "string"}, "preset": map[string]any{"type": "string"}, "font": map[string]any{"type": "string"}, "color": map[string]any{"type": "string"}, "width": map[string]any{"type": "integer"}, "height": map[string]any{"type": "integer"}, "waitMs": map[string]any{"type": "integer"}, "saveRaw": map[string]any{"type": "boolean"}, "saveElements": map[string]any{"type": "boolean"}, "addToProject": map[string]any{"type": "boolean"}}}},
		{"name": "annotate_item", "description": "原地更新当前项目中指定画板 itemId 的标注（支持替换或追加、GIF 分段起止帧 startFrame/endFrame、导出新 PNG 并热同步），避免产生重复画板", "inputSchema": map[string]any{"type": "object", "required": []string{"itemId"}, "properties": map[string]any{"itemId": map[string]any{"type": "string"}, "marks": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}, "replaceMarks": map[string]any{"type": "boolean"}, "elementsPath": map[string]any{"type": "string"}, "preset": map[string]any{"type": "string"}, "font": map[string]any{"type": "string"}, "color": map[string]any{"type": "string"}, "frame": map[string]any{"type": "string"}, "title": map[string]any{"type": "string"}, "itemTitle": map[string]any{"type": "string"}, "startFrame": map[string]any{"type": "integer", "description": "GIF 分段标注起始帧（0 基，含）"}, "endFrame": map[string]any{"type": "integer", "description": "GIF 分段标注结束帧（0 基，含）"}, "outPath": map[string]any{"type": "string"}}}},
		{"name": "delete_item", "description": "从当前项目中删除指定画板 itemId 并实时同步", "inputSchema": map[string]any{"type": "object", "required": []string{"itemId"}, "properties": map[string]any{"itemId": map[string]any{"type": "string"}}}},
		{"name": "export_project", "description": "将当前项目画布中的全部画板（含人工拖拽微调后的最新矢量标注）一键批量高清导出为编号 PNG 序列", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"outDir": map[string]any{"type": "string"}, "prefix": map[string]any{"type": "string"}, "frame": map[string]any{"type": "string"}}}},
		{"name": "crop_item", "description": "裁剪当前项目中指定图片的区域", "inputSchema": map[string]any{"type": "object", "required": []string{"itemId", "x", "y", "w", "h"}, "properties": map[string]any{"itemId": map[string]any{"type": "string"}, "x": map[string]any{"type": "integer"}, "y": map[string]any{"type": "integer"}, "w": map[string]any{"type": "integer"}, "h": map[string]any{"type": "integer"}}}},
		{"name": "add_note", "description": "在当前项目画布上新增一张 Note 便签贴纸并实时同步", "inputSchema": map[string]any{"type": "object", "required": []string{"text"}, "properties": map[string]any{"title": map[string]any{"type": "string"}, "text": map[string]any{"type": "string"}, "color": map[string]any{"type": "string", "enum": []string{"yellow", "pink", "green", "blue", "paper"}}, "font": map[string]any{"type": "string", "enum": []string{"kai", "marker"}}, "x": map[string]any{"type": "number"}, "y": map[string]any{"type": "number"}}}},
		{"name": "add_table", "description": "在当前项目画布上添加支持图片、文字、链接和颜色类型标注的表格", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"title": map[string]any{"type": "string"}, "headerTint": map[string]any{"type": "string"}, "x": map[string]any{"type": "number"}, "y": map[string]any{"type": "number"}, "columns": map[string]any{"type": "array"}, "rows": map[string]any{"type": "array"}}}},
		{"name": "generate_image", "description": "调用 OpenAI 兼容生图接口生成配图并直接添加到当前项目画布", "inputSchema": map[string]any{"type": "object", "required": []string{"prompt"}, "properties": map[string]any{"prompt": map[string]any{"type": "string"}, "title": map[string]any{"type": "string"}, "size": map[string]any{"type": "string"}}}},
		{"name": "add_blank_page", "description": "在当前项目中新建一张空白手绘页（支持自定义宽高和纸张底色）并实时同步到画布", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"title": map[string]any{"type": "string"}, "width": map[string]any{"type": "integer"}, "height": map[string]any{"type": "integer"}, "bgColor": map[string]any{"type": "string"}, "dropPos": map[string]any{"type": "object", "properties": map[string]any{"x": map[string]any{"type": "number"}, "y": map[string]any{"type": "number"}}}, "afterItemId": map[string]any{"type": "string"}}}},
		{"name": "add_media_file", "description": "将本地图片（PNG/JPG/WebP）或动态 GIF 文件导入当前项目画布并实时同步，随后可进行标注、GIF 剪辑与 MP4 导出", "inputSchema": map[string]any{"type": "object", "required": []string{"filePath"}, "properties": map[string]any{"filePath": map[string]any{"type": "string"}, "title": map[string]any{"type": "string"}, "dropPos": map[string]any{"type": "object", "properties": map[string]any{"x": map[string]any{"type": "number"}, "y": map[string]any{"type": "number"}}}}}},
		{"name": "transfer_cards", "description": "跨项目或同项目批量复制/剪切多张卡片（截图/GIF 图卡、Note 便签、表格）到当前激活项目，完整保留原图、矢量标注、表格配图与相对布局", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"sourceProjectId": map[string]any{"type": "string", "description": "来源项目 ID（省略或与当前项目相同时表示同项目复制）"}, "sourceProjectDir": map[string]any{"type": "string", "description": "来源项目文件夹路径（可选，与 sourceProjectId 二选一）"}, "itemIds": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}, "noteIds": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}, "tableIds": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}, "mode": map[string]any{"type": "string", "enum": []string{"copy", "cut"}, "description": "copy 复制（保留源项目卡片）或 cut 剪切（迁移后原子删除源项目卡片）"}, "dropPos": map[string]any{"type": "object", "properties": map[string]any{"x": map[string]any{"type": "number"}, "y": map[string]any{"type": "number"}}}, "afterItemId": map[string]any{"type": "string", "description": "插入到左侧幻灯片列表中指定 itemId 之后"}}}},
		{"name": "get_gif_info", "description": "读取 GIF 图卡的宽高、总帧数、每帧时长、总时长、当前裁剪/倍速参数（gifEdit）以及每条标注的显示帧区间（startFrame/endFrame）", "inputSchema": map[string]any{"type": "object", "required": []string{"itemId"}, "properties": map[string]any{"itemId": map[string]any{"type": "string"}}}},
		{"name": "edit_gif_timeline", "description": "非破坏性编辑 GIF 时间线：设置裁剪起止帧（trimStart/trimEnd）、播放倍速（speed: 0.25~4.0）、重置剪辑，或批量调整指定标注的可见帧区间（annotationTimings），并实时同步到画布", "inputSchema": map[string]any{"type": "object", "required": []string{"itemId"}, "properties": map[string]any{"itemId": map[string]any{"type": "string"}, "trimStart": map[string]any{"type": "integer", "description": "裁剪起始帧（0 基，含）"}, "trimEnd": map[string]any{"type": "integer", "description": "裁剪结束帧（0 基，含；传 0 表示直到最后一帧）"}, "speed": map[string]any{"type": "number", "description": "播放倍速（0.25 ~ 4.0，如 0.5 / 1 / 1.5 / 2）"}, "resetEdit": map[string]any{"type": "boolean", "description": "true 时重置 GIF 裁剪与倍速为原始全片 1×"}, "annotationTimings": map[string]any{"type": "array", "items": map[string]any{"type": "object", "required": []string{"annotationId"}, "properties": map[string]any{"annotationId": map[string]any{"type": "string"}, "startFrame": map[string]any{"type": "integer"}, "endFrame": map[string]any{"type": "integer"}, "fullClip": map[string]any{"type": "boolean", "description": "true 时清除帧区间限制，改为全程显示"}}}}}}},
		{"name": "export_media", "description": "将单个图卡导出为带手绘标注的高清文件：支持 GIF 动图（保留裁剪/倍速与分段手绘标注）、H.264 MP4 视频（自动优先 WebCodecs，回退 ffmpeg）或 PNG 静图", "inputSchema": map[string]any{"type": "object", "required": []string{"itemId"}, "properties": map[string]any{"itemId": map[string]any{"type": "string"}, "format": map[string]any{"type": "string", "enum": []string{"gif", "mp4", "png"}, "description": "导出格式；省略时 GIF 图卡默认导出 gif，静图默认导出 png"}, "outPath": map[string]any{"type": "string", "description": "可选自定义输出文件路径；省略时自动写入当前项目 exports/ 目录并避免重名覆盖"}, "frame": map[string]any{"type": "string", "description": "可选临时相框覆盖：none | paper | browser"}}}},
	}
}
