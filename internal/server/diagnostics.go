package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/yang0/handraw-mark/internal/applog"
)

func (s *Server) registerDiagnosticRoutes() {
	s.mux.HandleFunc("/api/diagnostics", s.handleDiagnostics)
	s.mux.HandleFunc("/api/diagnostics/open", s.handleDiagnosticsOpen)
	s.mux.HandleFunc("/api/diagnostics/clear", s.handleDiagnosticsClear)
	s.mux.HandleFunc("/api/diagnostics/client-log", s.handleDiagnosticsClientLog)
}

func (s *Server) handleDiagnostics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	s.mu.RLock()
	ver := s.version
	s.mu.RUnlock()
	if ver == "" {
		ver = s.updaterStatus().CurrentVersion
	}
	writeJSON(w, http.StatusOK, applog.BuildReport(ver, 48*1024))
}

func (s *Server) handleDiagnosticsOpen(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	applog.Infof("LOG", "User opened diagnostic log file from UI")
	target := applog.LogPath()
	s.mu.RLock()
	host := s.host
	s.mu.RUnlock()
	if err := host.OpenFolder(target); err != nil {
		applog.Errorf("LOG", "OpenFolder(%q) failed: %v", target, err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error(), "logPath": target})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "logPath": target})
}

func (s *Server) handleDiagnosticsClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if err := applog.Clear(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.mu.RLock()
	ver := s.version
	s.mu.RUnlock()
	if ver == "" {
		ver = s.updaterStatus().CurrentVersion
	}
	writeJSON(w, http.StatusOK, applog.BuildReport(ver, 48*1024))
}

func (s *Server) handleDiagnosticsClientLog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var req struct {
		Level   string `json:"level"`
		Source  string `json:"source"`
		Message string `json:"message"`
		Detail  string `json:"detail"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	msg := strings.TrimSpace(req.Message)
	if msg == "" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	if len(msg) > 600 {
		msg = msg[:600] + "..."
	}
	detail := strings.TrimSpace(req.Detail)
	if len(detail) > 600 {
		detail = detail[:600] + "..."
	}
	src := strings.TrimSpace(req.Source)
	if src == "" {
		src = "UI"
	} else {
		src = "UI:" + src
	}
	text := msg
	if detail != "" {
		text += " | " + detail
	}
	switch strings.ToLower(strings.TrimSpace(req.Level)) {
	case "warn", "warning":
		applog.Warnf(src, "%s", text)
	case "info":
		applog.Infof(src, "%s", text)
	default:
		applog.Errorf(src, "%s", text)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
