package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/yang0/handraw-mark/internal/capture"
	"github.com/yang0/handraw-mark/internal/project"
	"github.com/yang0/handraw-mark/internal/render"
	"github.com/yang0/handraw-mark/internal/schema"
	"github.com/yang0/handraw-mark/internal/server"
	"github.com/yang0/handraw-mark/internal/targets"
	"github.com/yang0/handraw-mark/web"
)

// FlowScript describes a multi-step storyboard capture & annotation script (--script flow.json).
type FlowScript struct {
	Target       string              `json:"target,omitempty"`
	URL          string              `json:"url,omitempty"`
	Width        int                 `json:"width,omitempty"`
	Height       int                 `json:"height,omitempty"`
	WaitMs       int                 `json:"waitMs,omitempty"`
	Frame        string              `json:"frame,omitempty"`
	Preset       string              `json:"preset,omitempty"`
	Font         string              `json:"font,omitempty"`
	Color        string              `json:"color,omitempty"`
	Project      string              `json:"project,omitempty"`
	OutDir       string              `json:"outDir,omitempty"`
	SaveRaw      bool                `json:"saveRaw,omitempty"`
	SaveElements bool                `json:"saveElements,omitempty"`
	Steps        []capture.WebAction `json:"steps"`
}

func loadFlowScript(path string) (*FlowScript, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var fs FlowScript
	if err := json.Unmarshal(b, &fs); err != nil {
		return nil, err
	}
	return &fs, nil
}

func parseStepFlags(rawSteps []string) ([]capture.WebAction, error) {
	if len(rawSteps) == 0 {
		return nil, nil
	}
	out := make([]capture.WebAction, 0, len(rawSteps))
	for _, s := range rawSteps {
		act, err := capture.ParseStepFlag(s)
		if err != nil {
			return nil, err
		}
		out = append(out, act)
	}
	return out, nil
}

func captureSequenceByFlags(
	ctx context.Context,
	targetQuery, rawURL, windowTitle string,
	width, height, waitMs int,
	clickText string,
	steps []capture.WebAction,
	fullPage bool,
) (*capture.SequenceResult, *targets.DiscoveryResult, error) {
	if strings.TrimSpace(windowTitle) != "" {
		wins, _ := targets.ListWindows()
		ql := strings.ToLower(strings.TrimSpace(windowTitle))
		for i := range wins {
			if strings.Contains(strings.ToLower(wins[i].Title), ql) {
				res, err := capture.CaptureWindow(wins[i])
				if err != nil {
					return nil, nil, err
				}
				return &capture.SequenceResult{
					Frames: []capture.SequenceFrame{{Name: "frame-01", Title: res.PageTitle, Capture: res}},
				}, nil, nil
			}
		}
		return nil, nil, fmt.Errorf("未找到标题包含 %q 的可见窗口", windowTitle)
	}

	if strings.TrimSpace(rawURL) != "" {
		seq, err := capture.CaptureWebSequence(ctx, capture.WebOptions{
			URL: rawURL, Width: width, Height: height, WaitMs: waitMs,
			ClickText: clickText, Steps: steps, FullPage: fullPage,
		})
		return seq, nil, err
	}

	if strings.TrimSpace(targetQuery) == "" {
		return nil, nil, errors.New("请指定 --target、--url 或 --window")
	}

	disc := targets.Discover(targetQuery)
	if !disc.Matched {
		return nil, &disc, fmt.Errorf("未能自动发现目标 %q（可传 --url 或在 %s 中配置）", targetQuery, targets.RegistryPath())
	}

	if disc.Target != nil {
		if width <= 0 && disc.Target.ViewportW > 0 {
			width = disc.Target.ViewportW
		}
		if height <= 0 && disc.Target.ViewportH > 0 {
			height = disc.Target.ViewportH
		}
	}

	switch disc.Method {
	case "registry_web_app":
		url, cleanup, err := capture.LaunchWebApp(ctx, disc.LaunchWebCmd, 25*time.Second)
		if err != nil {
			return nil, &disc, err
		}
		defer cleanup()
		seq, err := capture.CaptureWebSequence(ctx, capture.WebOptions{
			URL: url, Width: width, Height: height, WaitMs: waitMs,
			ClickText: clickText, Steps: steps, FullPage: fullPage,
		})
		return seq, &disc, err
	case "url", "registry_web":
		seq, err := capture.CaptureWebSequence(ctx, capture.WebOptions{
			URL: disc.ResolvedURL, Width: width, Height: height, WaitMs: waitMs,
			ClickText: clickText, Steps: steps, FullPage: fullPage,
		})
		return seq, &disc, err
	case "open_window":
		res, err := capture.CaptureWindow(*disc.Window)
		if err != nil {
			return nil, &disc, err
		}
		return &capture.SequenceResult{
			Frames: []capture.SequenceFrame{{Name: "frame-01", Title: res.PageTitle, Capture: res}},
		}, &disc, nil
	default:
		return nil, &disc, fmt.Errorf("目标 %q 的方式 %q 暂不支持自动抓取", targetQuery, disc.Method)
	}
}

func runShootSequence(
	ctx context.Context,
	targetQ, rawURL, winTitle string,
	width, height, waitMs int,
	clickText string,
	steps []capture.WebAction,
	fullPage bool,
	outDir string,
	saveRaw, saveElements bool,
	projName, preset, font, colorHex, frame string,
	fallbackMarks []string,
) (map[string]any, error) {
	if strings.TrimSpace(outDir) == "" {
		outDir = "."
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建输出目录失败：%w", err)
	}

	seq, disc, err := captureSequenceByFlags(ctx, targetQ, rawURL, winTitle, width, height, waitMs, clickText, steps, fullPage)
	if err != nil {
		return nil, err
	}

	targetID := ""
	if disc != nil && disc.Target != nil {
		targetID = disc.Target.ID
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
			Canvas: schema.CanvasSpec{
				Width:            capRes.Width,
				Height:           capRes.Height,
				DevicePixelRatio: capRes.DPR,
				Frame:            frame,
				Title:            frameTitle,
			},
			Source: schema.SourceMeta{
				Kind:        capRes.SourceKind,
				TargetID:    targetID,
				URL:         capRes.SourceURL,
				WindowTitle: capRes.PageTitle,
				CapturedAt:  time.Now().Format(time.RFC3339),
			},
			Theme: schema.DefaultTheme(preset),
		}
		marks := fr.Marks
		if len(marks) == 0 && len(seq.Frames) == 1 {
			marks = fallbackMarks
		}
		matchedLog, unmatched := applyOverridesAndMarks(doc, capRes.Elements, marks, preset, font, colorHex, frame, frameTitle, true)
		docs[i] = doc
		batchItems[i] = render.BatchRenderItem{Doc: doc, RawBasePNG: capRes.PNG}

		slug := sanitizeFilename(fr.Name)
		if slug == "" {
			slug = fmt.Sprintf("frame-%02d", i+1)
		}
		frameLogs[i] = map[string]any{
			"name":        slug,
			"title":       frameTitle,
			"width":       doc.Canvas.Width,
			"height":      doc.Canvas.Height,
			"annotations": len(doc.Annotations),
			"matched":     matchedLog,
			"unmatched":   unmatched,
		}
	}

	renderedPNGs, err := render.RenderBatchHeadlessPNG(ctx, web.FS, batchItems)
	if err != nil {
		return nil, fmt.Errorf("批量手绘渲染失败：%w", err)
	}

	var mgr *project.Manager
	if strings.TrimSpace(projName) != "" {
		if m, mErr := project.NewManager(""); mErr == nil {
			if !strings.EqualFold(strings.TrimSpace(projName), "active") {
				if _, sErr := m.SwitchProject(projName); sErr != nil {
					_, _ = m.CreateProject(projName, "")
				}
			}
			mgr = m
		}
	}

	for i, fr := range seq.Frames {
		slug := frameLogs[i]["name"].(string)
		outPath := filepath.Join(outDir, slug+".png")
		if err := os.WriteFile(outPath, renderedPNGs[i], 0o644); err != nil {
			return nil, fmt.Errorf("写入 %s 失败：%w", outPath, err)
		}
		frameLogs[i]["output"] = absOrSame(outPath)
		frameLogs[i]["editCmd"] = fmt.Sprintf("handraw-mark open %q", absOrSame(outPath))

		if saveRaw {
			rawPath := filepath.Join(outDir, slug+".raw.png")
			_ = os.WriteFile(rawPath, fr.Capture.PNG, 0o644)
			frameLogs[i]["rawOutput"] = absOrSame(rawPath)
		}
		if saveElements && fr.Capture.Elements != nil {
			elemPath := filepath.Join(outDir, slug+".elements.json")
			if b, jErr := json.MarshalIndent(fr.Capture.Elements, "", "  "); jErr == nil {
				_ = os.WriteFile(elemPath, b, 0o644)
				frameLogs[i]["elementsFile"] = absOrSame(elemPath)
			}
		}
		if mgr != nil {
			title := frameLogs[i]["title"].(string)
			if it, aErr := mgr.AddImageBytes(title, fr.Capture.PNG, docs[i].Source, nil, docs[i]); aErr == nil && it != nil {
				frameLogs[i]["projectItem"] = it.ID
			}
		}
	}

	liveSynced := false
	if mgr != nil {
		liveSynced = server.NotifyLiveInstance()
	}

	return map[string]any{
		"ok":         true,
		"outDir":     absOrSame(outDir),
		"frameCount": len(frameLogs),
		"frames":     frameLogs,
		"actionLogs": seq.ActionLogs,
		"liveSynced": liveSynced,
	}, nil
}

func exportProjectItems(ctx context.Context, mgr *project.Manager, outDir, prefix, frameOverride string) (map[string]any, error) {
	return exportProjectItemsForProject(ctx, mgr.Active(), outDir, prefix, frameOverride, nil)
}

func exportProjectItemsForProject(ctx context.Context, p *project.Project, outDir, prefix, frameOverride string, filterIDs map[string]bool) (map[string]any, error) {
	if p == nil {
		return nil, errors.New("当前没有激活项目")
	}
	if strings.TrimSpace(outDir) == "" {
		outDir = filepath.Join(p.Dir, "exports")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建导出目录失败：%w", err)
	}

	type targetItem struct {
		index int
		item  project.ProjectItem
	}
	var targets []targetItem
	for i, it := range p.Items {
		if len(filterIDs) > 0 && !filterIDs[it.ID] {
			continue
		}
		targets = append(targets, targetItem{index: i + 1, item: it})
	}
	if len(targets) == 0 {
		return map[string]any{
			"ok":      true,
			"project": p.Name,
			"outDir":  absOrSame(outDir),
			"count":   0,
			"files":   []any{},
		}, nil
	}

	batchItems := make([]render.BatchRenderItem, 0, len(targets))
	itemRefs := make([]targetItem, 0, len(targets))
	for _, ti := range targets {
		rawPNG, err := os.ReadFile(filepath.Join(p.Dir, filepath.FromSlash(ti.item.AssetFile)))
		if err != nil {
			return nil, fmt.Errorf("读取画板 %s 资产失败：%w", ti.item.ID, err)
		}
		docCopy := ti.item.Doc
		if strings.TrimSpace(frameOverride) != "" {
			docCopy.Canvas.Frame = strings.TrimSpace(frameOverride)
		}
		docCopy.Normalize()
		batchItems = append(batchItems, render.BatchRenderItem{
			Doc:        &docCopy,
			RawBasePNG: rawPNG,
		})
		itemRefs = append(itemRefs, ti)
	}

	rendered, err := render.RenderBatchHeadlessPNG(ctx, web.FS, batchItems)
	if err != nil {
		return nil, fmt.Errorf("批量渲染导出失败：%w", err)
	}

	exported := make([]map[string]any, 0, len(rendered))
	for i, pngBytes := range rendered {
		ti := itemRefs[i]
		it := ti.item
		base := sanitizeFilename(it.Title)
		if base == "" {
			base = fmt.Sprintf("slide-%02d", ti.index)
		}
		stem := fmt.Sprintf("%s%02d_%s", prefix, ti.index, base)
		fullPath := project.UniqueExportPNGPath(outDir, stem)
		if err := os.WriteFile(fullPath, pngBytes, 0o644); err != nil {
			return nil, fmt.Errorf("写入导出文件 %s 失败：%w", fullPath, err)
		}
		exported = append(exported, map[string]any{
			"index":       ti.index,
			"itemId":      it.ID,
			"title":       it.Title,
			"annotations": len(it.Doc.Annotations),
			"output":      absOrSame(fullPath),
		})
	}

	return map[string]any{
		"ok":      true,
		"project": p.Name,
		"outDir":  absOrSame(outDir),
		"count":   len(exported),
		"files":   exported,
	}, nil
}

var unsafeFileChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]+`)

func sanitizeFilename(name string) string {
	s := strings.TrimSpace(name)
	s = unsafeFileChars.ReplaceAllString(s, "_")
	s = strings.Join(strings.Fields(s), "_")
	s = strings.Trim(s, "._- ")
	if len([]rune(s)) > 48 {
		s = string([]rune(s)[:48])
	}
	return s
}
