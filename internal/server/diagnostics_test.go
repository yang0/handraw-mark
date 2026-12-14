package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yang0/handraw-mark/internal/applog"
	"github.com/yang0/handraw-mark/internal/project"
)

func TestDiagnosticsEndpoints(t *testing.T) {
	logDir := t.TempDir()
	applog.SetDir(logDir)
	defer applog.SetDir("")

	mgr, err := project.NewManager(t.TempDir())
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	srv := New(nil, mgr)
	spy := &spyRevealHost{}
	srv.SetHost(spy)

	// 1. Client log ingestion
	body := bytes.NewBufferString(`{"level":"error","source":"orb","message":"boom test","detail":"line 42"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/diagnostics/client-log", body)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("client-log status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 2. Read diagnostics report
	req = httptest.NewRequest(http.MethodGet, "/api/diagnostics", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("diagnostics GET status=%d", rec.Code)
	}
	var rep applog.Report
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if !strings.Contains(rep.Tail, "[UI:orb] boom test | line 42") {
		t.Fatalf("expected client log in report tail, got:\n%s", rep.Tail)
	}

	// 3. Open log file in system file manager
	req = httptest.NewRequest(http.MethodPost, "/api/diagnostics/open", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("diagnostics open status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(spy.opened) != 1 || spy.opened[0] != applog.LogPath() {
		t.Fatalf("expected OpenFolder(%q), got %v", applog.LogPath(), spy.opened)
	}

	// 4. Clear log
	req = httptest.NewRequest(http.MethodPost, "/api/diagnostics/clear", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("diagnostics clear status=%d", rec.Code)
	}
}
