package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/yang0/handraw-mark/internal/project"
	"github.com/yang0/handraw-mark/web"
)

type spyRevealHost struct {
	nopHost
	opened     []string
	copiedText []string
}

func (h *spyRevealHost) OpenFolder(path string) error {
	h.opened = append(h.opened, path)
	return nil
}

func (h *spyRevealHost) CopyText(text string) error {
	h.copiedText = append(h.copiedText, text)
	return nil
}

func TestHandleRevealProjectSubdirectories(t *testing.T) {
	mgr, err := project.NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	p, err := mgr.CreateProject("导出目录测试", "")
	if err != nil {
		t.Fatalf("CreateProject: %v", err)
	}

	srv := New(web.FS, mgr)
	spy := &spyRevealHost{}
	srv.SetHost(spy)

	// 1. Default body -> opens active project root dir
	req := httptest.NewRequest(http.MethodPost, "/api/projects/reveal", bytes.NewReader([]byte(`{}`)))
	rec := httptest.NewRecorder()
	srv.handleRevealProject(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("default reveal status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(spy.opened) != 1 || spy.opened[0] != p.Dir {
		t.Fatalf("expected project dir %q, got %#v", p.Dir, spy.opened)
	}

	// 2. sub=exports -> creates exports dir if missing and opens it
	exportsDir := filepath.Join(p.Dir, "exports")
	_ = os.RemoveAll(exportsDir)
	req = httptest.NewRequest(http.MethodPost, "/api/projects/reveal", bytes.NewReader([]byte(`{"sub":"exports"}`)))
	rec = httptest.NewRecorder()
	srv.handleRevealProject(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("exports reveal status=%d body=%s", rec.Code, rec.Body.String())
	}
	if st, err := os.Stat(exportsDir); err != nil || !st.IsDir() {
		t.Fatalf("expected exports dir to be created: %v", err)
	}
	if spy.opened[1] != exportsDir {
		t.Fatalf("expected exportsDir %q, got %q", exportsDir, spy.opened[1])
	}

	// 3. sub=exports with a file inside exports/ -> highlights exact exported file
	samplePNG := filepath.Join(exportsDir, "shot.png")
	if err := os.WriteFile(samplePNG, []byte("png"), 0o644); err != nil {
		t.Fatalf("write sample: %v", err)
	}
	body, _ := json.Marshal(map[string]string{"sub": "exports", "path": samplePNG})
	req = httptest.NewRequest(http.MethodPost, "/api/projects/reveal", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	srv.handleRevealProject(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("exports+path reveal status=%d body=%s", rec.Code, rec.Body.String())
	}
	if spy.opened[2] != samplePNG {
		t.Fatalf("expected exact file %q, got %q", samplePNG, spy.opened[2])
	}

	// 4. Traversal or outside path falls back safely to project root / exportsDir
	body, _ = json.Marshal(map[string]string{"sub": "../outside", "path": filepath.Join(t.TempDir(), "other.png")})
	req = httptest.NewRequest(http.MethodPost, "/api/projects/reveal", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	srv.handleRevealProject(rec, req)
	if rec.Code != http.StatusOK || spy.opened[3] != p.Dir {
		t.Fatalf("expected safe fallback to %q, got status=%d opened=%v", p.Dir, rec.Code, spy.opened[3])
	}
}

func TestHandleClipboardTextAndStandaloneProjectLoad(t *testing.T) {
	mgr, err := project.NewManager(filepath.Join(t.TempDir(), "projects"))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	p1, err := mgr.CreateProject("项目一", "")
	if err != nil {
		t.Fatalf("CreateProject 1: %v", err)
	}
	p2, err := mgr.CreateProject("项目二", "")
	if err != nil {
		t.Fatalf("CreateProject 2: %v", err)
	}

	srv := New(web.FS, mgr)
	spy := &spyRevealHost{}
	srv.SetHost(spy)

	body, _ := json.Marshal(map[string]string{"text": p1.Dir})
	req := httptest.NewRequest(http.MethodPost, "/api/clipboard/text", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.handleClipboardText(rec, req)
	if rec.Code != http.StatusOK || len(spy.copiedText) != 1 || spy.copiedText[0] != p1.Dir {
		t.Fatalf("expected clipboard text %q, got code=%d copied=%v body=%s", p1.Dir, rec.Code, spy.copiedText, rec.Body.String())
	}

	loaded, lErr := project.LoadProjectFromDir(filepath.Join(p1.Dir, project.ProjectManifestName))
	if lErr != nil || loaded.ID != p1.ID {
		t.Fatalf("LoadProjectFromDir failed: %v %+v", lErr, loaded)
	}
	if mgr.Active().ID != p2.ID {
		t.Fatalf("expected active project %q to stay unchanged, got %q", p2.ID, mgr.Active().ID)
	}
}
