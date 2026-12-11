package server

import (
	"encoding/json"
	"image"
	"net/http"

	"github.com/yang0/handraw-mark/internal/i18n"
)

type gifHost interface {
	StartGIF(*SnipSession, image.Rectangle) error
	CancelGIFSelection(*SnipSession)
	GIFStatus(string) (GIFStatus, bool)
	GIFCommand(string, string) bool
}

type GIFStatus struct {
	Phase     string          `json:"phase"`
	ElapsedMS int64           `json:"elapsedMs"`
	LimitMS   int64           `json:"limitMs"`
	Lang      string          `json:"lang"`
	Labels    i18n.GIFStrings `json:"labels"`
	SavedPath string          `json:"savedPath,omitempty"`
	Error     string          `json:"error,omitempty"`
}

// ConsumeGIFSelection prevents a stale or duplicate commit from using another overlay.
func (s *Server) ConsumeGIFSelection(session *SnipSession) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if session == nil || session.GIFToken == "" || s.snip != session {
		return false
	}
	s.snip = nil
	return true
}

func (s *Server) startGIF(w http.ResponseWriter, host Host, sess *SnipSession, x, y, width, height int) {
	recorder, ok := host.(gifHost)
	if !ok {
		http.Error(w, "GIF recording requires the Windows desktop app", http.StatusNotImplemented)
		return
	}
	if x < 0 || y < 0 || width < 1 || height < 1 || width > sess.Width || height > sess.Height ||
		x > sess.Width-width || y > sess.Height-height {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "GIF region is outside the selection overlay"})
		return
	}
	origin := image.Pt(sess.X+x, sess.Y+y)
	rect := image.Rectangle{Min: origin, Max: origin.Add(image.Pt(width, height))}
	if err := recorder.StartGIF(sess, rect); err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleGIF(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	host, ok := s.host.(gifHost)
	s.mu.RUnlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet:
		state, ok := host.GIFStatus(r.URL.Query().Get("id"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusOK, state)
	case http.MethodPost:
		var req struct {
			ID     string `json:"id"`
			Action string `json:"action"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
			http.Error(w, "invalid GIF command", http.StatusBadRequest)
			return
		}
		if !host.GIFCommand(req.ID, req.Action) {
			http.Error(w, "GIF command unavailable", http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
