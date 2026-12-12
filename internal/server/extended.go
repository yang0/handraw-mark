package server

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yang0/handraw-mark/internal/aigen"
	"github.com/yang0/handraw-mark/internal/capture"
	"github.com/yang0/handraw-mark/internal/project"
	"github.com/yang0/handraw-mark/internal/schema"
	"github.com/yang0/handraw-mark/internal/stickers"
	"github.com/yang0/handraw-mark/internal/targets"
)

// LiveInstance describes a currently running 手绘图注 desktop server so external
// AI MCP/CLI calls can push live updates directly onto the user's open canvas.
type LiveInstance struct {
	Addr      string `json:"addr"`
	PID       int    `json:"pid"`
	Mode      string `json:"mode,omitempty"` // gui | web
	StartedAt string `json:"startedAt"`
}

func LiveInstancePath() string {
	return filepath.Join(targets.ConfigDir(), "live.json")
}

func WriteLiveInstance(addr string) func() {
	return WriteLiveInstanceWithMode(addr, "gui")
}

func WriteLiveInstanceWithMode(addr, mode string) func() {
	path := LiveInstancePath()
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	b, _ := json.MarshalIndent(LiveInstance{
		Addr:      addr,
		PID:       os.Getpid(),
		Mode:      mode,
		StartedAt: time.Now().Format(time.RFC3339),
	}, "", "  ")
	_ = os.WriteFile(path, b, 0o644)
	return func() {
		// Only remove if it's still our PID
		if cur, err := ReadLiveInstance(); err == nil && cur != nil && cur.PID == os.Getpid() {
			_ = os.Remove(path)
		}
	}
}

func ReadLiveInstance() (*LiveInstance, error) {
	b, err := os.ReadFile(LiveInstancePath())
	if err != nil {
		return nil, err
	}
	var inst LiveInstance
	if err := json.Unmarshal(b, &inst); err != nil {
		return nil, err
	}
	return &inst, nil
}

// NotifyLiveInstance tells an already-open 手绘图注 desktop app to reload from disk and refresh live.
func NotifyLiveInstance() bool {
	inst, err := ReadLiveInstance()
	if err != nil || inst == nil || inst.Addr == "" {
		return false
	}
	client := &http.Client{Timeout: 1200 * time.Millisecond}
	resp, err := client.Post(strings.TrimRight(inst.Addr, "/")+"/api/sync/reload", "application/json", strings.NewReader("{}"))
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// ActivateLiveInstance brings an already-running desktop instance to the foreground
// (and optionally asks it to open a file/project path). Returns true when the existing
// instance accepted the activation request.
func ActivateLiveInstance(openPath string, orbOnly bool, beforeRequest func(pid int)) bool {
	inst, err := ReadLiveInstance()
	if err != nil || inst == nil || inst.Addr == "" {
		return false
	}
	if inst.PID == os.Getpid() {
		return false
	}
	if beforeRequest != nil {
		beforeRequest(inst.PID)
	}
	payload, _ := json.Marshal(map[string]any{
		"openPath": strings.TrimSpace(openPath),
		"orbOnly":  orbOnly,
	})
	client := &http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := client.Post(strings.TrimRight(inst.Addr, "/")+"/api/sync/activate", "application/json", strings.NewReader(string(payload)))
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (s *Server) registerExtendedRoutes() {
	s.mux.HandleFunc("/api/items/scale", s.handleItemScale)
	s.mux.HandleFunc("/api/items/crop", s.handleItemCrop)
	s.mux.HandleFunc("/api/items/restore-crop", s.handleItemRestoreCrop)
	s.mux.HandleFunc("/api/items/upload-url", s.handleUploadImageURL)
	s.mux.HandleFunc("/api/items/import-path", s.handleImportLocalPath)
	s.mux.HandleFunc("/api/debug/drop-log", s.handleDropDebugLog)
	s.mux.HandleFunc("/api/board/batch", s.handleBoardBatch)
	s.mux.HandleFunc("/api/board/duplicate", s.handleBoardDuplicate)
	s.mux.HandleFunc("/api/projects/restore-snapshot", s.handleRestoreBoardSnapshot)

	s.mux.HandleFunc("/api/tables", s.handleAddTable)
	s.mux.HandleFunc("/api/tables/update", s.handleUpdateTable)
	s.mux.HandleFunc("/api/tables/delete", s.handleDeleteTable)
	s.mux.HandleFunc("/api/tables/drop-element", s.handleTableDropElement)
	s.mux.HandleFunc("/api/tables/extract-cell", s.handleTableExtractCell)
	s.mux.HandleFunc("/api/tables/parse-import", s.handleTableParseImport)
	s.mux.HandleFunc("/api/tables/import", s.handleTableImport)
	s.mux.HandleFunc("/api/tables/generate-cell-image", s.handleTableGenerateCellImage)

	s.mux.HandleFunc("/api/sections", s.handleAddSection)
	s.mux.HandleFunc("/api/sections/update", s.handleUpdateSection)
	s.mux.HandleFunc("/api/sections/delete", s.handleDeleteSection)

	s.mux.HandleFunc("/api/stickers", s.handleListStickers)
	s.mux.HandleFunc("/api/stickers/file/", s.handleReadStickerFile)
	s.mux.HandleFunc("/api/stickers/generate-sheet", s.handleGenerateStickerSheet)
	s.mux.HandleFunc("/api/stickers/slice", s.handleSliceStickerSheet)
	s.mux.HandleFunc("/api/stickers/delete-pack", s.handleDeleteStickerPack)
	s.mux.HandleFunc("/api/stickers/add-to-board", s.handleAddStickerToBoard)
	s.mux.HandleFunc("/api/assets/upload", s.handleUploadAsset)
	s.mux.HandleFunc("/api/assets/", s.handleReadAsset)

	s.mux.HandleFunc("/api/ai/config", s.handleAIConfig)
	s.mux.HandleFunc("/api/ai/test", s.handleAITest)
	s.mux.HandleFunc("/api/ai/generate-image", s.handleAIGenerateImage)
	s.mux.HandleFunc("/api/sync/reload", s.handleSyncReload)
	s.mux.HandleFunc("/api/sync/activate", s.handleSyncActivate)
	s.mux.HandleFunc("/api/drag-out", s.handleDragOut)
	s.mux.HandleFunc("/api/open-url", s.handleOpenExternalURL)
}

func (s *Server) handleItemScale(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ItemID string  `json:"itemId"`
		Scale  float64 `json:"scale"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	it, err := s.projects.UpdateItemScale(req.ItemID, req.Scale)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "item": it})
}

func (s *Server) handleItemCrop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ItemID string `json:"itemId"`
		X      int    `json:"x"`
		Y      int    `json:"y"`
		W      int    `json:"w"`
		H      int    `json:"h"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	it, err := s.projects.CropItem(req.ItemID, req.X, req.Y, req.W, req.H)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", s.projects.Active())
	res := s.workspacePayload()
	res["item"] = it
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleItemRestoreCrop(w http.ResponseWriter, r *http.Request) {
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
	it, err := s.projects.RestoreItemCrop(req.ItemID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", s.projects.Active())
	res := s.workspacePayload()
	res["item"] = it
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAddTable(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var tbl project.ProjectTable
	if err := json.NewDecoder(r.Body).Decode(&tbl); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	created, err := s.projects.AddTable(tbl)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "table": created})
}

func (s *Server) handleUpdateTable(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var tbl project.ProjectTable
	if err := json.NewDecoder(r.Body).Decode(&tbl); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	updated, err := s.projects.UpdateTable(tbl)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "table": updated})
}

func (s *Server) handleDeleteTable(w http.ResponseWriter, r *http.Request) {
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
	if err := s.projects.DeleteTable(req.ID); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleUploadAsset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Prefix string `json:"prefix"`
		Base64 string `json:"base64"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	data, err := decodeDataURLOrBase64(req.Base64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	rel, err := s.projects.SaveAssetImage(req.Prefix, data)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "asset": rel, "url": "/api/assets/" + rel})
}

func (s *Server) handleReadAsset(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(r.URL.Path, "/api/assets/")
	if rel == "" {
		http.NotFound(w, r)
		return
	}
	b, err := s.projects.ReadAsset(rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}

func (s *Server) handleAIConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "aiConfig": s.projects.AIImageConfig()})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var cfg aigen.Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	saved, err := s.projects.UpdateAIImageConfig(cfg)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "aiConfig": saved})
}

func (s *Server) handleAITest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var cfg aigen.Config
	_ = json.NewDecoder(r.Body).Decode(&cfg)
	if strings.TrimSpace(cfg.BaseURL) == "" && strings.TrimSpace(cfg.Model) == "" {
		cfg = s.projects.AIImageConfig()
	}
	res := aigen.TestConnection(r.Context(), cfg)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAIGenerateImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Prompt  string   `json:"prompt"`
		Title   string   `json:"title"`
		Size    string   `json:"size"`
		ToCell  bool     `json:"toCell"`
		BoardX  *float64 `json:"boardX,omitempty"`
		BoardY  *float64 `json:"boardY,omitempty"`
		BaseURL string   `json:"baseUrl,omitempty"`
		APIKey  string   `json:"apiKey,omitempty"`
		Model   string   `json:"model,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	cfg := s.projects.AIImageConfig()
	if strings.TrimSpace(req.BaseURL) != "" {
		cfg.BaseURL = req.BaseURL
	}
	if strings.TrimSpace(req.APIKey) != "" {
		cfg.APIKey = req.APIKey
	}
	if strings.TrimSpace(req.Model) != "" {
		cfg.Model = req.Model
	}
	finalPrompt := strings.TrimSpace(req.Prompt)
	if finalPrompt != "" && cfg.StyleSuffix != "" && !strings.Contains(finalPrompt, cfg.StyleSuffix) {
		finalPrompt = finalPrompt + "，" + cfg.StyleSuffix
	}
	imgBytes, err := aigen.GenerateImage(r.Context(), cfg, finalPrompt, req.Size)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	if req.ToCell {
		rel, err := s.projects.SaveAssetImage("ai", imgBytes)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "asset": rel, "url": "/api/assets/" + rel})
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "AI 配图"
	}
	var dropPos *schema.Point
	if req.BoardX != nil && req.BoardY != nil {
		dropPos = &schema.Point{X: *req.BoardX, Y: *req.BoardY}
	}
	item, err := s.projects.AddImageBytes(title, imgBytes, schema.SourceMeta{
		Kind:       "ai",
		CapturedAt: time.Now().Format(time.RFC3339),
	}, dropPos, nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("item_added", map[string]any{"count": 1, "item": item, "source": "ai", "project": s.projects.Active()})
	res := s.workspacePayload()
	res["addedItem"] = item
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleTableParseImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Filename   string `json:"filename"`
		Base64     string `json:"base64"`
		Text       string `json:"text"`
		SheetIndex int    `json:"sheetIndex"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 40<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	var parsed project.ParsedSheet
	if strings.TrimSpace(req.Base64) != "" {
		raw, err := decodeDataURLOrBase64(req.Base64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "文件解码失败：" + err.Error()})
			return
		}
		var perr error
		parsed, perr = project.ParseSpreadsheetFile(req.Filename, raw, req.SheetIndex)
		if perr != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": perr.Error()})
			return
		}
	} else {
		mat := project.ParseTabularText(req.Text)
		if len(mat) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "未识别到表格内容，请粘贴 Excel/WPS/CSV/Markdown 表格或选择文件"})
			return
		}
		parsed = project.ParsedSheet{Sheets: []string{"粘贴内容"}, SheetIndex: 0, Matrix: mat}
	}
	totalCols := 0
	if len(parsed.Matrix) > 0 {
		totalCols = len(parsed.Matrix[0])
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"sheets":     parsed.Sheets,
		"sheetIndex": parsed.SheetIndex,
		"matrix":     parsed.Matrix,
		"totalRows":  len(parsed.Matrix),
		"totalCols":  totalCols,
	})
}

func (s *Server) handleTableImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Filename       string     `json:"filename"`
		Base64         string     `json:"base64"`
		Text           string     `json:"text"`
		Matrix         [][]string `json:"matrix"`
		Title          string     `json:"title"`
		SheetIndex     int        `json:"sheetIndex"`
		FirstRowHeader *bool      `json:"firstRowHeader"`
		TargetTableID  string     `json:"targetTableId"`
		X              float64    `json:"x"`
		Y              float64    `json:"y"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 40<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	firstHeader := true
	if req.FirstRowHeader != nil {
		firstHeader = *req.FirstRowHeader
	}
	mat := req.Matrix
	title := strings.TrimSpace(req.Title)
	if len(mat) == 0 {
		if strings.TrimSpace(req.Base64) != "" {
			raw, err := decodeDataURLOrBase64(req.Base64)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "文件解码失败：" + err.Error()})
				return
			}
			parsed, err := project.ParseSpreadsheetFile(req.Filename, raw, req.SheetIndex)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
			mat = parsed.Matrix
			if title == "" && req.Filename != "" {
				title = strings.TrimSuffix(filepath.Base(req.Filename), filepath.Ext(req.Filename))
			}
		} else if strings.TrimSpace(req.Text) != "" {
			mat = project.ParseTabularText(req.Text)
		}
	}
	if len(mat) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "表格内容为空"})
		return
	}
	tbl, err := s.projects.ImportTableMatrix(title, mat, firstHeader, req.TargetTableID, req.X, req.Y)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", s.projects.Active())
	res := s.workspacePayload()
	res["ok"] = true
	res["table"] = tbl
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleTableGenerateCellImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		TableID     string   `json:"tableId"`
		RowID       string   `json:"rowId"`
		TargetColID string   `json:"targetColId"`
		NewColName  string   `json:"newColName"`
		Prompt      string   `json:"prompt"`
		Title       string   `json:"title"`
		Size        string   `json:"size"`
		WriteToCell *bool    `json:"writeToCell"`
		AddToBoard  bool     `json:"addToBoard"`
		BoardX      *float64 `json:"boardX,omitempty"`
		BoardY      *float64 `json:"boardY,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "拼接后的生图提示词为空"})
		return
	}
	cfg := s.projects.AIImageConfig()
	imgBytes, err := aigen.GenerateImage(r.Context(), cfg, prompt, req.Size)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}

	writeCell := true
	if req.WriteToCell != nil {
		writeCell = *req.WriteToCell
	}

	var assetRel string
	var updatedTable *project.ProjectTable
	var resolvedColID string
	if writeCell && strings.TrimSpace(req.TableID) != "" && strings.TrimSpace(req.RowID) != "" {
		rel, err := s.projects.SaveAssetImage("ai-batch", imgBytes)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		assetRel = rel
		tbl, colID, err := s.projects.SetTableCellImage(req.TableID, req.RowID, req.TargetColID, req.NewColName, rel)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		updatedTable = tbl
		resolvedColID = colID
	}

	var addedItem *project.ProjectItem
	if req.AddToBoard || !writeCell {
		title := strings.TrimSpace(req.Title)
		if title == "" {
			rPrompt := []rune(prompt)
			if len(rPrompt) > 18 {
				title = "AI · " + string(rPrompt[:18]) + "…"
			} else {
				title = "AI · " + prompt
			}
		}
		var dropPos *schema.Point
		if req.BoardX != nil && req.BoardY != nil {
			dropPos = &schema.Point{X: *req.BoardX, Y: *req.BoardY}
		}
		it, err := s.projects.AddImageBytes(title, imgBytes, schema.SourceMeta{
			Kind:       "ai-batch",
			CapturedAt: time.Now().Format(time.RFC3339),
		}, dropPos, nil)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		addedItem = it
		if assetRel == "" {
			assetRel = it.AssetFile
		}
	}

	s.Emit("project_changed", s.projects.Active())
	res := s.workspacePayload()
	res["ok"] = true
	res["asset"] = assetRel
	if assetRel != "" {
		res["url"] = "/api/assets/" + assetRel
	}
	res["table"] = updatedTable
	res["targetColId"] = resolvedColID
	res["addedItem"] = addedItem
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleSyncReload(w http.ResponseWriter, r *http.Request) {
	p, err := s.projects.ReloadActive()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", p)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "project": p.Name})
}

func (s *Server) handleRestoreBoardSnapshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var snap project.Project
	if err := json.NewDecoder(io.LimitReader(r.Body, 40<<20)).Decode(&snap); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if _, err := s.projects.RestoreBoardSnapshot(snap); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	res := s.workspacePayload()
	res["ok"] = true
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleUploadImageURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		URL    string `json:"url"`
		Title  string `json:"title"`
		Source string `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	u := strings.TrimSpace(req.URL)
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "仅支持 http/https 图片链接"})
		return
	}
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Get(u)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": "下载图片失败: HTTP " + resp.Status})
		return
	}
	data := make([]byte, 0)
	buf := make([]byte, 32*1024)
	for {
		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			data = append(data, buf[:n]...)
			if len(data) > 40<<20 {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "图片超过 40MB 限制"})
				return
			}
		}
		if rErr != nil {
			break
		}
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "拖入图片"
	}
	item, err := s.projects.AddImageBytes(title, data, schema.SourceMeta{
		Kind:       "image",
		URL:        u,
		CapturedAt: time.Now().Format(time.RFC3339),
	}, nil, nil)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("item_added", map[string]any{"count": 1, "item": item, "source": req.Source, "project": s.projects.Active()})
	res := s.workspacePayload()
	res["addedItem"] = item
	writeJSON(w, http.StatusOK, res)
}

func appendDropLog(event string, details any) {
	logPath := filepath.Join(targets.ConfigDir(), "drop-debug.log")
	_ = os.MkdirAll(filepath.Dir(logPath), 0o755)
	entry := map[string]any{
		"ts":      time.Now().Format(time.RFC3339),
		"event":   event,
		"details": details,
	}
	b, _ := json.Marshal(entry)
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(b, '\n'))
}

func (s *Server) handleDropDebugLog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var payload map[string]any
	_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&payload)
	appendDropLog("frontend_drop", payload)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "logPath": filepath.Join(targets.ConfigDir(), "drop-debug.log")})
}

// resolveLocalDropPath converts file:///C:/... URIs or quoted Windows paths from WeChat/QQ/Explorer into a clean local path.
func resolveLocalDropPath(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.Trim(s, `"'`)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(s), "file://") {
		if u, err := url.Parse(s); err == nil {
			p := u.Path
			if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
				// UNC share file://server/share/img.png
				p = `\\` + u.Host + filepath.FromSlash(p)
			} else {
				// Windows file:///C:/Users/... -> C:\Users\...
				if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
					p = p[1:]
				}
				p = filepath.FromSlash(p)
			}
			return p
		}
	}
	return filepath.Clean(s)
}

func (s *Server) handleImportLocalPath(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Path   string `json:"path"`
		Source string `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	localPath := resolveLocalDropPath(req.Path)
	appendDropLog("import_local_path_req", map[string]any{"raw": req.Path, "resolved": localPath, "source": req.Source})
	if localPath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效的本地文件路径"})
		return
	}
	st, err := os.Stat(localPath)
	if err != nil || st.IsDir() {
		appendDropLog("import_local_path_err", map[string]any{"resolved": localPath, "error": fmt.Sprint(err)})
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "找不到本地文件: " + filepath.Base(localPath)})
		return
	}
	if !s.markDropIfFresh(filepath.Base(localPath), st.Size()) {
		writeJSON(w, http.StatusOK, s.workspacePayload())
		return
	}
	item, err := s.projects.AddImageFile(localPath, nil)
	if err != nil {
		appendDropLog("import_local_path_decode_err", map[string]any{"resolved": localPath, "error": err.Error()})
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	appendDropLog("import_local_path_ok", map[string]any{"resolved": localPath, "itemId": item.ID})
	s.Emit("item_added", map[string]any{"count": 1, "item": item, "source": req.Source, "project": s.projects.Active()})
	res := s.workspacePayload()
	res["addedItem"] = item
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleOpenExternalURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	u := strings.TrimSpace(req.URL)
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "仅支持 http:// 或 https:// 链接"})
		return
	}
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	_ = host.OpenFolder(u)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleBoardBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Patches []project.BoardObjectPatch `json:"patches"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	p, err := s.projects.ApplyBoardBatch(req.Patches)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "project": p, "savedAt": time.Now().Format("15:04:05")})
}

func (s *Server) handleBoardDuplicate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	p, newID, err := s.projects.DuplicateBoardObject(req.Kind, req.ID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", p)
	res := s.workspacePayload()
	res["newId"] = newID
	res["kind"] = req.Kind
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleTableDropElement(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Kind         string `json:"kind"`
		SourceID     string `json:"sourceId"`
		TableID      string `json:"tableId"`
		RowID        string `json:"rowId"`
		ColID        string `json:"colId"`
		KeepOriginal bool   `json:"keepOriginal"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	p, err := s.projects.DropElementIntoTableCell(req.Kind, req.SourceID, req.TableID, req.RowID, req.ColID, req.KeepOriginal)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", p)
	writeJSON(w, http.StatusOK, s.workspacePayload())
}

func (s *Server) handleTableExtractCell(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		TableID string `json:"tableId"`
		RowID   string `json:"rowId"`
		ColID   string `json:"colId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	p, item, err := s.projects.ExtractCellImageToBoard(req.TableID, req.RowID, req.ColID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("project_changed", p)
	res := s.workspacePayload()
	res["item"] = item
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAddSection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var sec project.ProjectSection
	if err := json.NewDecoder(r.Body).Decode(&sec); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	created, err := s.projects.AddSection(sec)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "section": created})
}

func (s *Server) handleUpdateSection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var sec project.ProjectSection
	if err := json.NewDecoder(r.Body).Decode(&sec); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	updated, err := s.projects.UpdateSection(sec)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "section": updated})
}

func (s *Server) handleDeleteSection(w http.ResponseWriter, r *http.Request) {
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
	if err := s.projects.DeleteSection(req.ID); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleListStickers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"packs": stickers.ListAllPacks(s.webFS),
	})
}

func (s *Server) handleReadStickerFile(w http.ResponseWriter, r *http.Request) {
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
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(b)
}

func (s *Server) handleGenerateStickerSheet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Topic string `json:"topic"`
		Cols  int    `json:"cols"`
		Rows  int    `json:"rows"`
		Size  string `json:"size"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if req.Cols <= 0 {
		req.Cols = 3
	}
	if req.Rows <= 0 {
		req.Rows = 3
	}
	prompt := stickers.BuildGridPrompt(req.Topic, req.Cols, req.Rows)
	imgBytes, err := aigen.GenerateImage(r.Context(), s.projects.AIImageConfig(), prompt, req.Size)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(imgBytes)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"dataUrl": dataURL,
		"prompt":  prompt,
		"cols":    req.Cols,
		"rows":    req.Rows,
	})
}

func (s *Server) handleSliceStickerSheet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		SheetBase64 string  `json:"sheetBase64"`
		PackName    string  `json:"packName"`
		Cols        int     `json:"cols"`
		Rows        int     `json:"rows"`
		PadRatio    float64 `json:"padRatio"`
		RemoveBG    bool    `json:"removeBg"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 80<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	raw, err := decodeDataURLOrBase64(req.SheetBase64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	tiles, err := stickers.SliceSpriteSheet(raw, req.Cols, req.Rows, req.PadRatio, req.RemoveBG)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	pack, err := stickers.SaveCustomPack(req.PackName, tiles)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":    true,
		"pack":  pack,
		"count": len(pack.Items),
		"packs": stickers.ListAllPacks(s.webFS),
	})
}

func (s *Server) handleDeleteStickerPack(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		PackID string `json:"packId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if err := stickers.DeleteCustomPack(req.PackID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "packs": stickers.ListAllPacks(s.webFS)})
}

func (s *Server) handleAddStickerToBoard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		URL    string   `json:"url"`
		Title  string   `json:"title"`
		BoardX *float64 `json:"boardX,omitempty"`
		BoardY *float64 `json:"boardY,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	var data []byte
	var err error
	if strings.HasPrefix(req.URL, "/api/stickers/file/") {
		parts := strings.Split(strings.TrimPrefix(req.URL, "/api/stickers/file/"), "/")
		if len(parts) == 2 {
			data, err = stickers.ReadCustomFile(parts[0], parts[1])
		}
	} else if strings.HasPrefix(req.URL, "/stickers/") {
		data, err = fs.ReadFile(s.webFS, strings.TrimPrefix(req.URL, "/"))
	} else {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "unsupported sticker url"})
		return
	}
	if err != nil || len(data) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "读取贴纸失败"})
		return
	}
	var dropPos *schema.Point
	if req.BoardX != nil && req.BoardY != nil {
		dropPos = &schema.Point{X: *req.BoardX, Y: *req.BoardY}
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "手绘贴纸"
	}
	item, err := s.projects.AddImageBytes(title, data, schema.SourceMeta{
		Kind:       "sticker",
		CapturedAt: time.Now().Format(time.RFC3339),
	}, dropPos, nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	s.Emit("item_added", map[string]any{"count": 1, "item": item, "source": "sticker", "project": s.projects.Active()})
	res := s.workspacePayload()
	res["addedItem"] = item
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleSyncActivate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.RLock()
	exiting := s.shuttingDown
	host := s.host
	s.mu.RUnlock()
	if exiting {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "instance shutting down"})
		return
	}

	var req struct {
		OpenPath string `json:"openPath"`
		OrbOnly  bool   `json:"orbOnly"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)

	focusItemID := ""
	if p := strings.TrimSpace(req.OpenPath); p != "" {
		if err := s.OpenPath(p); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.mu.Lock()
		focusItemID = s.initialFocus
		s.initialFocus = ""
		s.mu.Unlock()
		s.Emit("workspace_updated", s.workspacePayload())
	}

	if host != nil {
		if req.OrbOnly && strings.TrimSpace(req.OpenPath) == "" {
			if !host.IsOrbVisible() {
				host.ToggleOrb()
			} else {
				host.RestoreOrb()
			}
		} else {
			host.ShowMain(focusItemID)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "pid": os.Getpid()})
}

func sanitizeDragFilename(raw, fallback string) string {
	s := strings.TrimSpace(raw)
	repl := strings.NewReplacer(
		"<", "_", ">", "_", ":", "_", "\"", "_", "/", "_", "\\", "_", "|", "_", "?", "_", "*", "_",
		"\r", " ", "\n", " ", "\t", " ",
	)
	s = strings.Trim(strings.TrimSpace(repl.Replace(s)), ". ")
	if len([]rune(s)) > 64 {
		s = string([]rune(s)[:64])
	}
	if s == "" {
		s = fallback
	}
	return s
}

func cleanupOldDragStagingDirs(root string) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-2 * time.Hour)
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		if info, err := ent.Info(); err == nil && info.ModTime().Before(cutoff) {
			_ = os.RemoveAll(filepath.Join(root, ent.Name()))
		}
	}
}

// handleDragOut stages one or more rendered/raw item files into a temporary directory with clean
// filenames and invokes the OS native file drag-and-drop (CF_HDROP on Windows) so users can drop
// screenshots or animated GIFs straight into external apps such as handraw-client, WeChat, Obsidian, or Chrome.
func (s *Server) handleDragOut(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	type dragSegReq struct {
		StartFrame       int    `json:"startFrame"`
		EndFrame         int    `json:"endFrame"`
		OverlayPNGBase64 string `json:"overlayPngBase64"`
		OffsetX          int    `json:"offsetX,omitempty"`
		OffsetY          int    `json:"offsetY,omitempty"`
	}
	type dragItemReq struct {
		ItemID              string              `json:"itemId"`
		PNGBase64           string              `json:"pngBase64,omitempty"`
		GIFOverlayPNGBase64 string              `json:"gifOverlayPngBase64,omitempty"`
		OffsetX             int                 `json:"offsetX,omitempty"`
		OffsetY             int                 `json:"offsetY,omitempty"`
		Segments            []dragSegReq        `json:"segments,omitempty"`
		GIFEdit             *schema.GIFEditSpec `json:"gifEdit,omitempty"`
	}
	var req struct {
		Items []dragItemReq `json:"items"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 120<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if len(req.Items) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "no items to drag"})
		return
	}

	dragRoot := filepath.Join(os.TempDir(), "handraw-mark-drag")
	sessionDir := filepath.Join(dragRoot, fmt.Sprintf("s-%d", time.Now().UnixNano()))
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	go cleanupOldDragStagingDirs(dragRoot)

	usedNames := make(map[string]int)
	stagedPaths := make([]string, 0, len(req.Items))

	for idx, di := range req.Items {
		it, err := s.projects.GetItem(strings.TrimSpace(di.ItemID))
		if err != nil {
			continue
		}
		isGIF := strings.HasSuffix(strings.ToLower(it.AssetFile), ".gif")
		ext := ".png"
		var fileBytes []byte

		if isGIF {
			ext = ".gif"
			rawGIF, rErr := s.projects.ReadItemAsset(it.ID)
			if rErr != nil {
				continue
			}
			editSpec := di.GIFEdit
			if editSpec == nil {
				editSpec = it.Doc.GIFEdit
			}
			opts := capture.GIFComposeOptions{}
			if editSpec != nil {
				opts.TrimStart = editSpec.TrimStart
				opts.TrimEnd = editSpec.TrimEnd
				opts.Speed = editSpec.Speed
			}
			for _, seg := range di.Segments {
				var ovBytes []byte
				if seg.OverlayPNGBase64 != "" {
					ovBytes, _ = decodeDataURLOrBase64(seg.OverlayPNGBase64)
				}
				opts.Segments = append(opts.Segments, capture.GIFOverlaySegment{
					StartFrame: seg.StartFrame,
					EndFrame:   seg.EndFrame,
					OverlayPNG: ovBytes,
					OffsetX:    seg.OffsetX,
					OffsetY:    seg.OffsetY,
				})
			}
			if len(opts.Segments) == 0 && di.GIFOverlayPNGBase64 != "" {
				if ovBytes, dErr := decodeDataURLOrBase64(di.GIFOverlayPNGBase64); dErr == nil && len(ovBytes) > 0 {
					opts.Segments = append(opts.Segments, capture.GIFOverlaySegment{
						StartFrame: 0,
						EndFrame:   1 << 30,
						OverlayPNG: ovBytes,
						OffsetX:    di.OffsetX,
						OffsetY:    di.OffsetY,
					})
				}
			}
			needCompose := len(opts.Segments) > 0 || opts.TrimStart > 0 || opts.TrimEnd > 0 || (opts.Speed > 0 && opts.Speed != 1)
			if needCompose {
				composed, cErr := capture.ComposeAnnotatedGIFWithOptions(rawGIF, opts)
				if cErr == nil && len(composed) > 0 {
					fileBytes = composed
				} else {
					fileBytes = rawGIF
				}
			} else {
				fileBytes = rawGIF
			}
		} else if di.PNGBase64 != "" {
			decoded, dErr := decodeDataURLOrBase64(di.PNGBase64)
			if dErr != nil || len(decoded) == 0 {
				continue
			}
			fileBytes = decoded
		} else {
			rawBytes, rErr := s.projects.ReadItemAsset(it.ID)
			if rErr != nil || len(rawBytes) == 0 {
				continue
			}
			if aExt := strings.ToLower(filepath.Ext(it.AssetFile)); aExt == ".png" || aExt == ".jpg" || aExt == ".jpeg" || aExt == ".webp" {
				ext = aExt
			}
			fileBytes = rawBytes
		}

		stem := sanitizeDragFilename(it.Title, fmt.Sprintf("handraw-%02d", idx+1))
		key := strings.ToLower(stem + ext)
		usedNames[key]++
		finalName := stem + ext
		if usedNames[key] > 1 {
			finalName = fmt.Sprintf("%s-%d%s", stem, usedNames[key], ext)
		}
		dstPath := filepath.Join(sessionDir, finalName)
		if wErr := os.WriteFile(dstPath, fileBytes, 0o644); wErr != nil {
			continue
		}
		stagedPaths = append(stagedPaths, dstPath)
	}

	if len(stagedPaths) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "未能准备可拖出的图片文件"})
		return
	}

	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	if host == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]any{"error": "当前模式不支持跨软件原生拖出"})
		return
	}
	dropped, err := host.StartFileDrag(stagedPaths)
	if err != nil {
		writeJSON(w, http.StatusNotImplemented, map[string]any{"error": err.Error(), "paths": stagedPaths})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"dropped": dropped,
		"count":   len(stagedPaths),
		"paths":   stagedPaths,
	})
}
