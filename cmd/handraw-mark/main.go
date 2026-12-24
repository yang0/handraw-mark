package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"

	"github.com/yang0/handraw-mark/internal/aigen"
	"github.com/yang0/handraw-mark/internal/capture"
	"github.com/yang0/handraw-mark/internal/desktop"
	"github.com/yang0/handraw-mark/internal/layout"
	"github.com/yang0/handraw-mark/internal/mcp"
	"github.com/yang0/handraw-mark/internal/project"
	"github.com/yang0/handraw-mark/internal/render"
	"github.com/yang0/handraw-mark/internal/schema"
	"github.com/yang0/handraw-mark/internal/server"
	"github.com/yang0/handraw-mark/internal/targets"
	"github.com/yang0/handraw-mark/web"
)

var Version = "1.1.13"

type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, "; ") }
func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

func main() {
	args := os.Args[1:]
	attachConsoleForCLI(args)
	if len(args) == 0 {
		runGUI(nil, false)
		return
	}

	switch args[0] {
	case "version", "-v", "--version":
		fmt.Println("handraw-mark", Version)
	case "help", "-h", "--help":
		printUsage()
	case "open", "gui":
		runGUI(args[1:], false)
	case "orb":
		runGUI(args[1:], true)
	case "web":
		runWeb(args[1:])
	case "project", "proj":
		runProject(args[1:])
	case "note":
		runNote(args[1:])
	case "table":
		runTable(args[1:])
	case "ai-image":
		runAIImage(args[1:])
	case "mcp":
		runMCP()
	case "discover":
		runDiscover(args[1:])
	case "targets":
		runTargets()
	case "windows":
		runWindows()
	case "capture":
		runCapture(args[1:])
	case "render":
		runRender(args[1:])
	case "shoot":
		runShoot(args[1:])
	case "inspect":
		runInspect(args[1:])
	default:
		if _, err := os.Stat(args[0]); err == nil {
			runGUI(args, false)
			return
		}
		fmt.Fprintf(os.Stderr, "未知子命令：%s\n\n", args[0])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Printf(`手绘图注 (handraw-mark) %s — 手绘风智能截图标注与项目画布工作台

用法：
  handraw-mark [open] [file.png|project-dir]      打开手绘图注项目画布与桌面悬浮球
  handraw-mark orb                                仅常驻桌面悬浮球与系统托盘
  handraw-mark web [--port 0] [--no-open] [path]  在浏览器中打开手绘图注工作台
  handraw-mark mcp                                启动标准 stdio MCP Server（供 AI 客户端调用）
  handraw-mark project <list|new|use|add|delete-item|export> [...]  管理标注项目与批量导出
  handraw-mark note add --title ... --text ...                      向当前项目画布添加 Note 贴纸并实时同步
  handraw-mark table add --title ...                                向当前项目画布添加富媒体表格并实时同步
  handraw-mark ai-image --prompt ...                                调用 OpenAI 兼容生图接口生成配图并加入画布
  handraw-mark discover <应用名或URL>                               自动发现本地客户端/窗口/URL
  handraw-mark capture / render / shoot / inspect                   抓图、多步连拍、手绘标注与可逆 PNG 检查
`, Version)
}

func runGUI(args []string, orbOnly bool) {
	openPath := ""
	if len(args) > 0 && strings.TrimSpace(args[0]) != "" {
		openPath = strings.TrimSpace(args[0])
		if abs, err := filepath.Abs(openPath); err == nil {
			openPath = abs
		}
	}

	// Enforce a single desktop GUI instance: if one is already running, bring its window
	// to the front (and forward any file/project argument) instead of spawning a second process.
	releaseLock, alreadyRunning, lockErr := desktop.AcquireSingleInstance("HandrawMarkSingleInstance")
	if lockErr == nil && alreadyRunning && os.Getenv("HANDRAW_MARK_UPDATE_RESTART") == "1" {
		// Wait briefly for the previous version to finish quitting during self-update restart.
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			time.Sleep(100 * time.Millisecond)
			releaseLock, alreadyRunning, lockErr = desktop.AcquireSingleInstance("HandrawMarkSingleInstance")
			if lockErr == nil && !alreadyRunning {
				break
			}
		}
	}
	if lockErr == nil && alreadyRunning {
		deadline := time.Now().Add(2500 * time.Millisecond)
		for {
			if server.ActivateLiveInstance(openPath, orbOnly, desktop.AllowForegroundProcess) {
				return
			}
			if time.Now().After(deadline) {
				return
			}
			time.Sleep(120 * time.Millisecond)
		}
	}
	defer releaseLock()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	mgr, err := project.NewManager("")
	if err != nil {
		log.Fatalf("初始化项目空间失败：%v", err)
	}
	srv := server.New(web.FS, mgr)
	srv.StartUpdater(ctx, Version)
	if openPath != "" {
		if err := srv.OpenPath(openPath); err != nil {
			log.Fatalf("打开路径失败：%v", err)
		}
	}
	addr, err := srv.Listen(ctx, 0)
	if err != nil {
		log.Fatalf("启动本地服务失败：%v", err)
	}
	cleanupLive := server.WriteLiveInstanceWithMode(addr, "gui")
	defer cleanupLive()
	srv.SetReleaseInstanceLock(func() {
		cleanupLive()
		releaseLock()
	})
	if err := desktop.Run(Version, srv, addr, orbOnly); err != nil {
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		_ = srv.Shutdown(shutCtx)
		shutCancel()
		log.Fatalf("桌面界面异常：%v", err)
	}
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	_ = srv.Shutdown(shutCtx)
	shutCancel()
}

func runWeb(args []string) {
	fs := flag.NewFlagSet("web", flag.ExitOnError)
	port := fs.Int("port", 0, "监听端口（0 为自动分配）")
	noOpen := fs.Bool("no-open", false, "不自动打开浏览器")
	_ = fs.Parse(args)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	mgr, err := project.NewManager("")
	if err != nil {
		log.Fatalf("初始化项目空间失败：%v", err)
	}
	srv := server.New(web.FS, mgr)
	srv.SetHost(&webHost{cancel: cancel})
	srv.StartUpdater(ctx, Version)
	if fs.NArg() > 0 {
		if err := srv.OpenPath(fs.Arg(0)); err != nil {
			log.Fatalf("加载路径失败：%v", err)
		}
	}
	addr, err := srv.Listen(ctx, *port)
	if err != nil {
		log.Fatalf("启动服务失败：%v", err)
	}
	cleanupLive := server.WriteLiveInstanceWithMode(addr, "web")
	defer cleanupLive()
	fmt.Printf("手绘图注 Web 工作台已就绪：%s\n按 Ctrl+C 停止。\n", addr)
	if !*noOpen {
		_ = desktop.OpenBrowser(addr + "/")
	}
	<-ctx.Done()
}

type webHost struct {
	cancel context.CancelFunc
}

func (webHost) OpenFileDialog() (string, error)            { return "", errors.New("use browser upload") }
func (webHost) OpenProjectFileDialog() (string, error)     { return "", errors.New("use desktop app or CLI") }
func (webHost) OpenDirectoryDialog() (string, error)       { return "", errors.New("use CLI or desktop mode") }
func (webHost) SaveFileDialog(string) (string, error)      { return "", errors.New("use default path") }
func (webHost) CopyImageBytes(b []byte) error { return desktop.CopyImageBytes(b) }
func (webHost) CopyText(text string) error    { return desktop.CopyText(text) }
func (webHost) ReadClipboardImages() ([]server.ClipboardImage, error) {
	return desktop.ReadClipboardImages("en-US")
}
func (webHost) OpenFolder(path string) error               { return desktop.OpenFolder(path) }
func (webHost) StartFileDrag([]string) (bool, error)       { return false, errors.New("native file drag requires desktop GUI mode") }
func (webHost) ShowMain(string)                            {}
func (webHost) ShowCaptureModal(string)                    {}
func (webHost) StartSnip(string) error                     { return errors.New("desktop snip overlay requires GUI mode") }
func (webHost) CloseSnip()                                 {}
func (webHost) CloseSnipKeepOrbHidden()                    {}
func (webHost) RestoreOrb()                                {}
func (webHost) SetFullscreen(bool)                         {}
func (webHost) SetLanguage(string)                         {}
func (webHost) ToggleOrb()                                 {}
func (webHost) HideOrb()                                   {}
func (webHost) StartOrbDrag()                              {}
func (webHost) ShowOrbMenu()                               {}
func (webHost) IsOrbVisible() bool                         { return false }
func (webHost) ApplyHotkeys(project.HotkeyConfig) []string { return nil }
func (w webHost) Quit() {
	if w.cancel != nil {
		w.cancel()
	}
}

func runProject(args []string) {
	mgr, err := project.NewManager("")
	if err != nil {
		log.Fatalf("加载项目空间失败：%v", err)
	}
	if len(args) == 0 || args[0] == "list" {
		printJSON(map[string]any{
			"active":   mgr.Active(),
			"projects": mgr.ListProjects(),
		})
		return
	}
	switch args[0] {
	case "new", "create":
		if len(args) < 2 {
			log.Fatal("用法：handraw-mark project new <项目名称> [自定义目录]")
		}
		dir := ""
		if len(args) >= 3 {
			dir = args[2]
		}
		p, err := mgr.CreateProject(args[1], dir)
		if err != nil {
			log.Fatalf("创建项目失败：%v", err)
		}
		live := server.NotifyLiveInstance()
		printJSON(map[string]any{
			"ok":         true,
			"project":    p,
			"liveSynced": live,
		})
	case "use", "switch":
		if len(args) < 2 {
			log.Fatal("用法：handraw-mark project use <项目名称|ID|目录>")
		}
		p, err := mgr.SwitchProject(args[1])
		if err != nil {
			log.Fatalf("切换项目失败：%v", err)
		}
		live := server.NotifyLiveInstance()
		printJSON(map[string]any{
			"ok":         true,
			"project":    p,
			"liveSynced": live,
		})
	case "add":
		if len(args) < 2 {
			log.Fatal("用法：handraw-mark project add <图片路径> [更多图片...]")
		}
		var added []*project.ProjectItem
		for _, imgPath := range args[1:] {
			it, err := mgr.AddImageFile(imgPath, nil)
			if err != nil {
				log.Fatalf("添加图片 %s 失败：%v", imgPath, err)
			}
			added = append(added, it)
		}
		live := server.NotifyLiveInstance()
		printJSON(map[string]any{
			"ok":         true,
			"project":    mgr.Active().Name,
			"added":      added,
			"liveSynced": live,
		})
	case "delete-item", "rm-item":
		if len(args) < 2 {
			log.Fatal("用法：handraw-mark project delete-item <itemId>")
		}
		if err := mgr.DeleteItem(args[1]); err != nil {
			log.Fatalf("删除画板失败：%v", err)
		}
		live := server.NotifyLiveInstance()
		printJSON(map[string]any{
			"ok":         true,
			"deleted":    args[1],
			"project":    mgr.Active().Name,
			"liveSynced": live,
		})
	case "export":
		fs := flag.NewFlagSet("project export", flag.ExitOnError)
		projRef := fs.String("project", "active", "指定导出项目（默认 active 当前项目）")
		projDir := fs.String("project-dir", "", "直接按目录读取并导出（不改动当前活跃项目）")
		itemIDsRaw := fs.String("items", "", "可选：仅导出指定逗号分隔的 item ID 列表")
		outDir := fs.String("out-dir", "", "导出目录（默认项目内 exports/）")
		prefix := fs.String("prefix", "", "文件名前缀（可选）")
		frame := fs.String("frame", "", "可选覆盖所有画板外框：none | paper | browser")
		_ = fs.Parse(args[1:])
		var filterIDs map[string]bool
		if strings.TrimSpace(*itemIDsRaw) != "" {
			filterIDs = map[string]bool{}
			for _, part := range strings.Split(*itemIDsRaw, ",") {
				if id := strings.TrimSpace(part); id != "" {
					filterIDs[id] = true
				}
			}
		}
		var res map[string]any
		var expErr error
		if strings.TrimSpace(*projDir) != "" {
			loaded, lErr := project.LoadProjectFromDir(*projDir)
			if lErr != nil {
				log.Fatalf("读取项目目录失败：%v", lErr)
			}
			res, expErr = exportProjectItemsForProject(context.Background(), loaded, *outDir, *prefix, *frame, filterIDs)
		} else {
			if strings.TrimSpace(*projRef) != "" && !strings.EqualFold(strings.TrimSpace(*projRef), "active") {
				if _, err := mgr.SwitchProject(*projRef); err != nil {
					log.Fatalf("切换项目失败：%v", err)
				}
			}
			res, expErr = exportProjectItemsForProject(context.Background(), mgr.Active(), *outDir, *prefix, *frame, filterIDs)
		}
		if expErr != nil {
			log.Fatalf("批量导出失败：%v", expErr)
		}
		printJSON(res)
	default:
		log.Fatalf("未知 project 子命令：%s（支持 list | new | use | add | delete-item | export）", args[0])
	}
}

func runDiscover(args []string) {
	if len(args) == 0 {
		log.Fatal("请提供要查找的目标名或 URL，例如：handraw-mark discover \"手绘风客户端\"")
	}
	res := targets.Discover(strings.Join(args, " "))
	printJSON(res)
}

func runTargets() {
	list, err := targets.LoadRegistry()
	if err != nil {
		log.Fatalf("加载目标注册表失败：%v", err)
	}
	printJSON(map[string]any{
		"registryPath": targets.RegistryPath(),
		"targets":      list,
	})
}

func runWindows() {
	wins, err := targets.ListWindows()
	if err != nil {
		log.Fatalf("枚举窗口失败：%v", err)
	}
	printJSON(wins)
}

func captureByFlags(ctx context.Context, targetQuery, rawURL, windowTitle string, width, height, waitMs int, clickText string, steps []capture.WebAction, fullPage bool) (*capture.CaptureResult, *targets.DiscoveryResult, error) {
	seq, disc, err := captureSequenceByFlags(ctx, targetQuery, rawURL, windowTitle, width, height, waitMs, clickText, steps, fullPage)
	if err != nil {
		return nil, disc, err
	}
	if len(seq.Frames) == 0 || seq.Frames[len(seq.Frames)-1].Capture == nil {
		return nil, disc, errors.New("抓图未产生任何画面")
	}
	res := seq.Frames[len(seq.Frames)-1].Capture
	res.ActionLogs = seq.ActionLogs
	return res, disc, nil
}

func runCapture(args []string) {
	fs := flag.NewFlagSet("capture", flag.ExitOnError)
	targetQ := fs.String("target", "", "目标名称（如：手绘风客户端）")
	rawURL := fs.String("url", "", "直接指定网页 URL")
	winTitle := fs.String("window", "", "抓取指定标题的 Windows 桌面窗口")
	fullPage := fs.Bool("full-page", false, "网页整页长截图（自动滚动触发懒加载）")
	outPath := fs.String("out", "capture.png", "输出截图路径")
	outDir := fs.String("out-dir", "", "多帧连拍输出目录（配合 --script 或多个 --step snap:...）")
	elemPath := fs.String("elements", "", "输出 DOM 元素坐标 JSON 路径")
	projName := fs.String("project", "", "可选：同时加入指定项目（或传 active 加入当前项目）")
	itemTitle := fs.String("item-title", "", "可选：写入项目画布的卡片标题")
	width := fs.Int("width", 1440, "视口宽度")
	height := fs.Int("height", 900, "视口高度")
	waitMs := fs.Int("wait-ms", 1400, "页面稳定等待毫秒数")
	clickText := fs.String("click", "", "截图前先点击包含此文本的按钮/导航")
	scriptPath := fs.String("script", "", "可选：多步交互与连拍剧本 JSON 路径")
	var rawSteps multiFlag
	fs.Var(&rawSteps, "step", `多步交互动作，可重复。支持 click:目标 | fill:目标=值 | press:Enter | wait:800 | scroll:600 | snap:名称[:标题]`)
	_ = fs.Parse(args)

	steps, err := parseStepFlags(rawSteps)
	if err != nil {
		log.Fatalf("解析 --step 失败：%v", err)
	}
	if *scriptPath != "" {
		sc, err := loadFlowScript(*scriptPath)
		if err != nil {
			log.Fatalf("读取剧本失败：%v", err)
		}
		if *targetQ == "" {
			*targetQ = sc.Target
		}
		if *rawURL == "" {
			*rawURL = sc.URL
		}
		if sc.Width > 0 {
			*width = sc.Width
		}
		if sc.Height > 0 {
			*height = sc.Height
		}
		if sc.WaitMs > 0 {
			*waitMs = sc.WaitMs
		}
		if *projName == "" {
			*projName = sc.Project
		}
		if *outDir == "" {
			*outDir = sc.OutDir
		}
		steps = append(sc.Steps, steps...)
	}

	ctx := context.Background()
	snapCount := 0
	for _, st := range steps {
		if strings.EqualFold(st.Type, "snap") {
			snapCount++
		}
	}
	if snapCount > 1 || (*scriptPath != "" && *outDir != "") {
		dir := *outDir
		if dir == "" {
			dir = filepath.Dir(absOrSame(*outPath))
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatalf("创建输出目录失败：%v", err)
		}
		seq, disc, err := captureSequenceByFlags(ctx, *targetQ, *rawURL, *winTitle, *width, *height, *waitMs, *clickText, steps, *fullPage)
		if err != nil {
			log.Fatalf("连拍抓图失败：%v", err)
		}
		framesOut := make([]map[string]any, 0, len(seq.Frames))
		for i, fr := range seq.Frames {
			slug := sanitizeFilename(fr.Name)
			if slug == "" {
				slug = fmt.Sprintf("frame-%02d", i+1)
			}
			imgOut := filepath.Join(dir, slug+".png")
			_ = os.WriteFile(imgOut, fr.Capture.PNG, 0o644)
			eOut := ""
			if fr.Capture.Elements != nil {
				eOut = filepath.Join(dir, slug+".elements.json")
				if b, err := json.MarshalIndent(fr.Capture.Elements, "", "  "); err == nil {
					_ = os.WriteFile(eOut, b, 0o644)
				}
			}
			var projItem *project.ProjectItem
			if strings.TrimSpace(*projName) != "" {
				cardTitle := fr.Title
				if cardTitle == "" {
					cardTitle = slug
				}
				projItem, _ = upsertProjectItemCLI(*projName, "", cardTitle, fr.Capture.PNG, nil)
			}
			row := map[string]any{
				"name":         slug,
				"title":        fr.Title,
				"image":        absOrSame(imgOut),
				"elementsFile": eOut,
				"width":        fr.Capture.Width,
				"height":       fr.Capture.Height,
			}
			if projItem != nil {
				row["projectItem"] = projItem.ID
			}
			framesOut = append(framesOut, row)
		}
		summary := map[string]any{
			"ok":         true,
			"outDir":     absOrSame(dir),
			"frameCount": len(framesOut),
			"frames":     framesOut,
			"actionLogs": seq.ActionLogs,
		}
		if disc != nil {
			summary["discovery"] = disc
		}
		printJSON(summary)
		return
	}

	res, disc, err := captureByFlags(ctx, *targetQ, *rawURL, *winTitle, *width, *height, *waitMs, *clickText, steps, *fullPage)
	if err != nil {
		log.Fatalf("抓图失败：%v", err)
	}

	if err := os.MkdirAll(filepath.Dir(absOrSame(*outPath)), 0o755); err != nil {
		log.Fatalf("创建输出目录失败：%v", err)
	}
	if err := os.WriteFile(*outPath, res.PNG, 0o644); err != nil {
		log.Fatalf("写入截图失败：%v", err)
	}
	if *elemPath != "" && res.Elements != nil {
		b, _ := json.MarshalIndent(res.Elements, "", "  ")
		_ = os.WriteFile(*elemPath, b, 0o644)
	}

	var projItem *project.ProjectItem
	liveSynced := false
	if strings.TrimSpace(*projName) != "" {
		cardTitle := strings.TrimSpace(*itemTitle)
		if cardTitle == "" {
			cardTitle = res.PageTitle
		}
		projItem, liveSynced = upsertProjectItemCLI(*projName, "", cardTitle, res.PNG, nil)
	}

	elemCount := 0
	if res.Elements != nil {
		elemCount = len(res.Elements.Elements)
	}
	summary := map[string]any{
		"ok":           true,
		"image":        absOrSame(*outPath),
		"elementsFile": *elemPath,
		"width":        res.Width,
		"height":       res.Height,
		"dpr":          res.DPR,
		"fullPage":     *fullPage,
		"elementCount": elemCount,
		"sourceKind":   res.SourceKind,
		"title":        res.PageTitle,
		"actionLogs":   res.ActionLogs,
		"liveSynced":   liveSynced,
	}
	if disc != nil {
		summary["discovery"] = disc
	}
	if projItem != nil {
		summary["projectItem"] = projItem.ID
	}
	printJSON(summary)
}

func runRender(args []string) {
	fs := flag.NewFlagSet("render", flag.ExitOnError)
	imgPath := fs.String("image", "", "底图 PNG/JPG 路径（传 --item-id 时可省略，直接读取项目画板）")
	elemPath := fs.String("elements", "", "元素坐标 elements.json 路径（可选）")
	specPath := fs.String("spec", "", "完整 .hmark.json 路径（可选）")
	outPath := fs.String("out", "marked.png", "输出成品 PNG 路径")
	preset := fs.String("preset", "", "主题预设：balsamiq-warm | marker-red | ink-sketch | clean-doc")
	font := fs.String("font", "", "手写体：marker | kai | system")
	colorHex := fs.String("color", "", "主标注颜色（如 #C93B2B）")
	frame := fs.String("frame", "", "外框美化：none | paper | browser")
	title := fs.String("title", "", "浏览器外框标题")
	projName := fs.String("project", "", "可选：同步到指定项目（传 active 加入当前项目）")
	itemID := fs.String("item-id", "", "可选：原地更新项目内已有画板 ID（避免画布出现重复卡片）")
	itemTitle := fs.String("item-title", "", "可选：项目画布卡片标题")
	appendMarks := fs.Bool("append-marks", false, "在已有标注后追加而非替换（默认传 --mark 时替换旧标注）")
	openEdit := fs.Bool("edit", false, "渲染完成后立即打开桌面编辑器")
	var marks multiFlag
	fs.Var(&marks, "mark", `标注指令，可重复。支持 "关键词:文字 @bottom @blue @step=1"、"box:x,y,w,h:文字"、"css:#id:文字"、"redact:关键词"、"badge:关键词:1"、"rect:关键词"、"ellipse:关键词"、"highlight:关键词"`)
	_ = fs.Parse(args)

	if *imgPath == "" && *specPath == "" && *itemID == "" {
		log.Fatal("请提供 --image、--spec 或 --item-id")
	}

	var doc *schema.Document
	var rawPNG []byte
	var existingItemTitle string

	// If --item-id is given and --image is omitted, load existing item base image and document from project
	if strings.TrimSpace(*itemID) != "" {
		if strings.TrimSpace(*projName) == "" {
			*projName = "active"
		}
		mgr, err := openProjectForCLI(*projName)
		if err != nil {
			log.Fatalf("打开项目失败：%v", err)
		}
		it, err := mgr.GetItem(strings.TrimSpace(*itemID))
		if err != nil {
			log.Fatalf("未找到画板 %s：%v", *itemID, err)
		}
		existingItemTitle = it.Title
		if *imgPath == "" {
			b, err := mgr.ReadItemAsset(it.ID)
			if err != nil {
				log.Fatalf("读取画板底图失败：%v", err)
			}
			rawPNG = b
		}
		if *specPath == "" {
			dc := it.Doc
			doc = &dc
		}
	}

	if *specPath != "" {
		var err error
		doc, err = schema.LoadDocumentFile(*specPath)
		if err != nil {
			log.Fatalf("读取 spec 失败：%v", err)
		}
		if *imgPath == "" && len(rawPNG) == 0 && doc.Source.ImagePath != "" {
			*imgPath = doc.Source.ImagePath
			if !filepath.IsAbs(*imgPath) {
				*imgPath = filepath.Join(filepath.Dir(*specPath), *imgPath)
			}
		}
	}

	if *imgPath != "" {
		b, err := os.ReadFile(*imgPath)
		if err != nil {
			log.Fatalf("读取图片失败：%v", err)
		}
		if schema.IsPNG(b) {
			if prevDoc, prevRaw, found, err := schema.ExtractPNG(b); err == nil && found {
				if len(prevRaw) > 0 {
					rawPNG = prevRaw
				}
				if doc == nil {
					doc = prevDoc
				}
			}
		}
		if len(rawPNG) == 0 {
			var w, h int
			rawPNG, w, h, err = decodeToPNG(b)
			if err != nil {
				log.Fatalf("解码底图失败：%v", err)
			}
			if doc == nil {
				logicalW, logicalH, dpr := inferLogicalSize(w, h)
				effPreset := *preset
				if effPreset == "" {
					effPreset = "balsamiq-warm"
				}
				effFrame := *frame
				if effFrame == "" {
					effFrame = "none"
				}
				doc = &schema.Document{
					Version: schema.CurrentVersion,
					Canvas:  schema.CanvasSpec{Width: logicalW, Height: logicalH, DevicePixelRatio: dpr, Frame: effFrame, Title: *title},
					Source:  schema.SourceMeta{Kind: "image", ImagePath: absOrSame(*imgPath)},
					Theme:   schema.DefaultTheme(effPreset),
				}
			}
		}
	}

	var em *schema.ElementMap
	if *elemPath != "" {
		if b, err := os.ReadFile(*elemPath); err == nil {
			var parsed schema.ElementMap
			if json.Unmarshal(b, &parsed) == nil {
				em = &parsed
				if doc.Canvas.Width == 0 || (em.ViewportW > 0 && doc.Canvas.Width == int(float64(em.ViewportW)*em.DPR)) {
					doc.Canvas.Width = em.ViewportW
					doc.Canvas.Height = em.ViewportH
					doc.Canvas.DevicePixelRatio = em.DPR
				}
			}
		}
	}

	replaceExisting := len(marks) > 0 && !*appendMarks
	matchedLog, unmatched := applyOverridesAndMarks(doc, em, marks, *preset, *font, *colorHex, *frame, *title, replaceExisting)

	outBytes, err := render.RenderHeadlessPNG(context.Background(), web.FS, doc, rawPNG)
	if err != nil {
		log.Fatalf("手绘渲染失败：%v", err)
	}
	if err := os.MkdirAll(filepath.Dir(absOrSame(*outPath)), 0o755); err != nil {
		log.Fatalf("创建目录失败：%v", err)
	}
	if err := os.WriteFile(*outPath, outBytes, 0o644); err != nil {
		log.Fatalf("写出 PNG 失败：%v", err)
	}

	var projItem *project.ProjectItem
	liveSynced := false
	if strings.TrimSpace(*projName) != "" {
		cardTitle := pickItemTitle(*itemTitle, *title, doc.Canvas.Title, em, existingItemTitle, *imgPath)
		projItem, liveSynced = upsertProjectItemCLI(*projName, strings.TrimSpace(*itemID), cardTitle, rawPNG, doc)
	}

	res := map[string]any{
		"ok":          true,
		"output":      absOrSame(*outPath),
		"annotations": len(doc.Annotations),
		"matched":     matchedLog,
		"unmatched":   unmatched,
		"liveSynced":  liveSynced,
		"editCmd":     fmt.Sprintf("handraw-mark open %q", absOrSame(*outPath)),
	}
	if projItem != nil {
		res["projectItem"] = projItem.ID
		res["itemTitle"] = projItem.Title
	}
	printJSON(res)

	if *openEdit {
		runGUI([]string{absOrSame(*outPath)}, false)
	}
}

func runShoot(args []string) {
	fs := flag.NewFlagSet("shoot", flag.ExitOnError)
	targetQ := fs.String("target", "", "目标名称（如：手绘风客户端）")
	rawURL := fs.String("url", "", "直接指定网页 URL")
	winTitle := fs.String("window", "", "抓取指定标题的 Windows 桌面窗口")
	fullPage := fs.Bool("full-page", false, "网页整页长截图")
	outPath := fs.String("out", "marked.png", "输出成品 PNG 路径")
	outDir := fs.String("out-dir", "", "多帧连拍输出目录（配合 --script 或多个 --step snap:...）")
	rawOut := fs.String("save-raw", "", "可选：同时另存未标注原图路径（连拍模式传 true/任意值开启）")
	elemOut := fs.String("save-elements", "", "可选：同时另存元素坐标 JSON 路径（连拍模式传 true/任意值开启）")
	projName := fs.String("project", "", "可选：同时加入指定项目（传入 active 加入当前项目）")
	itemID := fs.String("item-id", "", "可选：原地更新项目内已有画板 ID")
	itemTitle := fs.String("item-title", "", "可选：项目画布卡片标题")
	width := fs.Int("width", 1440, "视口宽度")
	height := fs.Int("height", 900, "视口高度")
	waitMs := fs.Int("wait-ms", 1400, "页面稳定等待毫秒数")
	clickText := fs.String("click", "", "截图前先点击包含此文本的按钮")
	scriptPath := fs.String("script", "", "可选：多步连拍与标注剧本 JSON 路径")
	preset := fs.String("preset", "balsamiq-warm", "主题预设：balsamiq-warm | marker-red | ink-sketch | clean-doc")
	font := fs.String("font", "", "手写体：marker | kai | system")
	colorHex := fs.String("color", "", "主标注颜色（如 #C93B2B）")
	frame := fs.String("frame", "none", "外框美化：none | paper | browser")
	title := fs.String("title", "", "浏览器外框标题")
	openEdit := fs.Bool("edit", false, "完成后立即打开桌面编辑器")
	var marks multiFlag
	fs.Var(&marks, "mark", `标注指令，可重复。支持 "关键词:文字 @bottom @blue @step=1"、"box:x,y,w,h:文字"、"css:#id:文字"、"redact:关键词"、"badge:关键词:1"、"rect:关键词"、"ellipse:关键词"、"highlight:关键词"`)
	var rawSteps multiFlag
	fs.Var(&rawSteps, "step", `多步交互动作，可重复。支持 click:目标 | fill:目标=值 | press:Enter | wait:800 | scroll:600 | snap:名称[:标题]`)
	_ = fs.Parse(args)

	steps, err := parseStepFlags(rawSteps)
	if err != nil {
		log.Fatalf("解析 --step 失败：%v", err)
	}
	saveRawSeq := *rawOut != ""
	saveElemSeq := *elemOut != ""

	if *scriptPath != "" {
		sc, err := loadFlowScript(*scriptPath)
		if err != nil {
			log.Fatalf("读取剧本失败：%v", err)
		}
		if *targetQ == "" {
			*targetQ = sc.Target
		}
		if *rawURL == "" {
			*rawURL = sc.URL
		}
		if sc.Width > 0 {
			*width = sc.Width
		}
		if sc.Height > 0 {
			*height = sc.Height
		}
		if sc.WaitMs > 0 {
			*waitMs = sc.WaitMs
		}
		if sc.Frame != "" && *frame == "none" {
			*frame = sc.Frame
		}
		if sc.Preset != "" {
			*preset = sc.Preset
		}
		if sc.Font != "" && *font == "" {
			*font = sc.Font
		}
		if sc.Color != "" && *colorHex == "" {
			*colorHex = sc.Color
		}
		if *projName == "" {
			*projName = sc.Project
		}
		if *outDir == "" {
			*outDir = sc.OutDir
		}
		if sc.SaveRaw {
			saveRawSeq = true
		}
		if sc.SaveElements {
			saveElemSeq = true
		}
		steps = append(sc.Steps, steps...)
	}

	ctx := context.Background()
	snapCount := 0
	for _, st := range steps {
		if strings.EqualFold(st.Type, "snap") {
			snapCount++
		}
	}
	if snapCount > 1 || *scriptPath != "" {
		dir := *outDir
		if dir == "" {
			dir = filepath.Dir(absOrSame(*outPath))
		}
		res, err := runShootSequence(
			ctx, *targetQ, *rawURL, *winTitle, *width, *height, *waitMs, *clickText, steps, *fullPage,
			dir, saveRawSeq, saveElemSeq, *projName, *preset, *font, *colorHex, *frame, marks,
		)
		if err != nil {
			log.Fatalf("连拍标注失败：%v", err)
		}
		printJSON(res)
		return
	}

	capRes, disc, err := captureByFlags(ctx, *targetQ, *rawURL, *winTitle, *width, *height, *waitMs, *clickText, steps, *fullPage)
	if err != nil {
		log.Fatalf("抓图失败：%v", err)
	}
	if *rawOut != "" {
		_ = os.MkdirAll(filepath.Dir(absOrSame(*rawOut)), 0o755)
		_ = os.WriteFile(*rawOut, capRes.PNG, 0o644)
	}
	if *elemOut != "" && capRes.Elements != nil {
		b, _ := json.MarshalIndent(capRes.Elements, "", "  ")
		_ = os.WriteFile(*elemOut, b, 0o644)
	}

	pageTitle := *title
	if pageTitle == "" {
		pageTitle = capRes.PageTitle
	}
	targetID := ""
	if disc != nil && disc.Target != nil {
		targetID = disc.Target.ID
	}

	doc := &schema.Document{
		Version: schema.CurrentVersion,
		Canvas: schema.CanvasSpec{
			Width:            capRes.Width,
			Height:           capRes.Height,
			DevicePixelRatio: capRes.DPR,
			Frame:            *frame,
			Title:            pageTitle,
		},
		Source: schema.SourceMeta{
			Kind:        capRes.SourceKind,
			TargetID:    targetID,
			URL:         capRes.SourceURL,
			WindowTitle: capRes.PageTitle,
			CapturedAt:  time.Now().Format(time.RFC3339),
		},
		Theme: schema.DefaultTheme(*preset),
	}

	matchedLog, unmatched := applyOverridesAndMarks(doc, capRes.Elements, marks, *preset, *font, *colorHex, *frame, pageTitle, true)

	outBytes, err := render.RenderHeadlessPNG(ctx, web.FS, doc, capRes.PNG)
	if err != nil {
		log.Fatalf("手绘渲染失败：%v", err)
	}
	if err := os.MkdirAll(filepath.Dir(absOrSame(*outPath)), 0o755); err != nil {
		log.Fatalf("创建目录失败：%v", err)
	}
	if err := os.WriteFile(*outPath, outBytes, 0o644); err != nil {
		log.Fatalf("写入 PNG 失败：%v", err)
	}

	var projItem *project.ProjectItem
	liveSynced := false
	if strings.TrimSpace(*projName) != "" {
		cardTitle := pickItemTitle(*itemTitle, *title, pageTitle, capRes.Elements, "", "")
		projItem, liveSynced = upsertProjectItemCLI(*projName, strings.TrimSpace(*itemID), cardTitle, capRes.PNG, doc)
	}

	res := map[string]any{
		"ok":          true,
		"output":      absOrSame(*outPath),
		"width":       doc.Canvas.Width,
		"height":      doc.Canvas.Height,
		"fullPage":    *fullPage,
		"matched":     matchedLog,
		"unmatched":   unmatched,
		"annotations": len(doc.Annotations),
		"actionLogs":  capRes.ActionLogs,
		"liveSynced":  liveSynced,
		"editCmd":     fmt.Sprintf("handraw-mark open %q", absOrSame(*outPath)),
	}
	if projItem != nil {
		res["projectItem"] = projItem.ID
		res["itemTitle"] = projItem.Title
	}
	printJSON(res)

	if *openEdit {
		runGUI([]string{absOrSame(*outPath)}, false)
	}
}

func runMCP() {
	mgr, err := project.NewManager("")
	if err != nil {
		log.Fatalf("初始化项目空间失败：%v", err)
	}
	s := mcp.NewServer(Version, web.FS, mgr)
	if err := s.ServeStdio(context.Background(), os.Stdin, os.Stdout); err != nil {
		log.Fatalf("MCP server error: %v", err)
	}
}

func runNote(args []string) {
	if len(args) == 0 || args[0] != "add" {
		log.Fatal("用法：handraw-mark note add --title \"标题\" --text \"正文\" [--color yellow|pink|green|blue|paper]")
	}
	fs := flag.NewFlagSet("note add", flag.ExitOnError)
	title := fs.String("title", "便签笔记", "贴纸标题")
	text := fs.String("text", "", "贴纸内容")
	color := fs.String("color", "yellow", "贴纸颜色")
	font := fs.String("font", "kai", "字体：kai | marker")
	x := fs.Float64("x", 80, "画布 X")
	y := fs.Float64("y", 1060, "画布 Y")
	_ = fs.Parse(args[1:])

	mgr, err := project.NewManager("")
	if err != nil {
		log.Fatalf("加载项目失败：%v", err)
	}
	n, err := mgr.AddNote(project.ProjectNote{
		Title: *title, Text: *text, Color: *color, Font: *font, X: *x, Y: *y, Width: 380, Height: 260,
	})
	if err != nil {
		log.Fatalf("添加贴纸失败：%v", err)
	}
	live := server.NotifyLiveInstance()
	printJSON(map[string]any{"ok": true, "note": n, "liveSynced": live})
}

func runTable(args []string) {
	if len(args) == 0 || args[0] != "add" {
		log.Fatal("用法：handraw-mark table add --title \"对比表\" [--tint paper|red|blue|green|purple] [--x 80 --y 1420]")
	}
	fs := flag.NewFlagSet("table add", flag.ExitOnError)
	title := fs.String("title", "内容对比与标注表", "表格标题")
	tint := fs.String("tint", "paper", "表头色系")
	x := fs.Float64("x", 80, "画布 X")
	y := fs.Float64("y", 1420, "画布 Y")
	_ = fs.Parse(args[1:])

	mgr, err := project.NewManager("")
	if err != nil {
		log.Fatalf("加载项目失败：%v", err)
	}
	t, err := mgr.AddTable(project.ProjectTable{
		Title: *title, HeaderTint: *tint, X: *x, Y: *y, Width: 960,
	})
	if err != nil {
		log.Fatalf("添加表格失败：%v", err)
	}
	live := server.NotifyLiveInstance()
	printJSON(map[string]any{"ok": true, "table": t, "liveSynced": live})
}

func runAIImage(args []string) {
	fs := flag.NewFlagSet("ai-image", flag.ExitOnError)
	prompt := fs.String("prompt", "", "生图提示词")
	title := fs.String("title", "AI 配图", "画板标题")
	size := fs.String("size", "1024x1024", "尺寸")
	outPath := fs.String("out", "", "可选另存 PNG 路径")
	_ = fs.Parse(args)

	if strings.TrimSpace(*prompt) == "" {
		log.Fatal("请提供 --prompt")
	}
	imgBytes, err := aigen.GenerateImage(context.Background(), aigen.DefaultConfig(), *prompt, *size)
	if err != nil {
		log.Fatalf("生图失败：%v", err)
	}
	if *outPath != "" {
		_ = os.MkdirAll(filepath.Dir(absOrSame(*outPath)), 0o755)
		_ = os.WriteFile(*outPath, imgBytes, 0o644)
	}
	mgr, err := project.NewManager("")
	if err != nil {
		log.Fatalf("加载项目失败：%v", err)
	}
	it, err := mgr.AddImageBytes(*title, imgBytes, schema.SourceMeta{Kind: "ai", CapturedAt: time.Now().Format(time.RFC3339)}, nil, nil)
	if err != nil {
		log.Fatalf("加入项目失败：%v", err)
	}
	live := server.NotifyLiveInstance()
	printJSON(map[string]any{"ok": true, "item": it, "out": *outPath, "liveSynced": live})
}

func openProjectForCLI(projRef string) (*project.Manager, error) {
	mgr, err := project.NewManager("")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(projRef) != "" && !strings.EqualFold(strings.TrimSpace(projRef), "active") {
		if _, err := mgr.SwitchProject(projRef); err != nil {
			if _, cErr := mgr.CreateProject(projRef, ""); cErr != nil {
				return nil, cErr
			}
		}
	}
	return mgr, nil
}

func upsertProjectItemCLI(projRef, itemID, title string, rawPNG []byte, doc *schema.Document) (*project.ProjectItem, bool) {
	mgr, err := openProjectForCLI(projRef)
	if err != nil {
		return nil, false
	}
	if strings.TrimSpace(itemID) != "" && doc != nil {
		it, err := mgr.UpdateItemDoc(strings.TrimSpace(itemID), *doc)
		if err == nil && it != nil {
			if strings.TrimSpace(title) != "" && title != it.Title {
				if updated, uErr := mgr.UpdateItemMeta(it.ID, &title, nil, nil); uErr == nil && updated != nil {
					it = updated
				}
			}
			live := server.NotifyLiveInstance()
			return it, live
		}
	}
	src := schema.SourceMeta{Kind: "web", CapturedAt: time.Now().Format(time.RFC3339)}
	if doc != nil {
		src = doc.Source
	}
	it, _ := mgr.AddImageBytes(title, rawPNG, src, nil, doc)
	live := server.NotifyLiveInstance()
	return it, live
}

func pickItemTitle(itemTitle, flagTitle, docTitle string, em *schema.ElementMap, existingTitle, imgPath string) string {
	for _, candidate := range []string{itemTitle, flagTitle, docTitle, existingTitle} {
		if s := strings.TrimSpace(candidate); s != "" {
			return s
		}
	}
	if em != nil && strings.TrimSpace(em.Title) != "" {
		return strings.TrimSpace(em.Title)
	}
	if strings.TrimSpace(imgPath) != "" {
		base := filepath.Base(imgPath)
		return strings.TrimSuffix(base, filepath.Ext(base))
	}
	return ""
}

func runInspect(args []string) {
	if len(args) == 0 {
		log.Fatal("请提供 PNG 文件路径，例如：handraw-mark inspect marked.png")
	}
	b, err := os.ReadFile(args[0])
	if err != nil {
		log.Fatalf("读取文件失败：%v", err)
	}
	doc, rawBg, found, err := schema.ExtractPNG(b)
	if err != nil {
		log.Fatalf("解析 PNG 失败：%v", err)
	}
	if !found {
		printJSON(map[string]any{"found": false, "message": "该 PNG 不包含 handraw-mark 内嵌场景"})
		return
	}
	printJSON(map[string]any{
		"found":      true,
		"hasRawBase": len(rawBg) > 0,
		"rawBaseLen": len(rawBg),
		"document":   doc,
	})
}

func applyOverridesAndMarks(
	doc *schema.Document,
	em *schema.ElementMap,
	marks []string,
	preset, font, colorHex, frame, title string,
	replaceExisting bool,
) (matched []map[string]any, unmatched []string) {
	if preset != "" {
		doc.Theme = schema.DefaultTheme(preset)
	}
	if font != "" {
		doc.Theme.FontFamily = font
	}
	if colorHex != "" {
		doc.Theme.DefaultColor = colorHex
	}
	if frame != "" {
		doc.Canvas.Frame = frame
	}
	if title != "" {
		doc.Canvas.Title = title
	}
	return layout.ApplyMarks(doc, em, marks, replaceExisting)
}

func decodeToPNG(data []byte) ([]byte, int, int, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, err
	}
	b := img.Bounds()
	if schema.IsPNG(data) {
		clean, err := schema.StripPNGMetadata(data)
		if err == nil {
			return clean, b.Dx(), b.Dy(), nil
		}
		return data, b.Dx(), b.Dy(), nil
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, 0, 0, err
	}
	return out.Bytes(), b.Dx(), b.Dy(), nil
}

func inferLogicalSize(w, h int) (int, int, float64) {
	if w >= 2000 && w%2 == 0 && h%2 == 0 {
		return w / 2, h / 2, 2
	}
	return w, h, 1
}

func absOrSame(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
