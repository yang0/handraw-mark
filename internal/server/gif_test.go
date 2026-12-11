package server

import (
	"image"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yang0/handraw-mark/internal/capture"
)

type gifTestHost struct {
	nopHost
	server *Server
	rect   image.Rectangle
}

func (h *gifTestHost) StartGIF(selection *SnipSession, rect image.Rectangle) error {
	if h.server.ConsumeGIFSelection(selection) {
		h.rect = rect
	}
	return nil
}

func (*gifTestHost) CancelGIFSelection(*SnipSession) {}
func (*gifTestHost) GIFStatus(string) (GIFStatus, bool) {
	return GIFStatus{}, false
}
func (*gifTestHost) GIFCommand(string, string) bool { return false }

func TestGIFCommitUsesPhysicalSelectionOnce(t *testing.T) {
	srv := &Server{}
	host := &gifTestHost{server: srv}
	srv.host = host
	srv.SetSnipSession(&SnipSession{
		Mode: "gif", GIFToken: "current", Shot: &capture.DesktopShot{}, X: -1920, Y: -400, Width: 3840, Height: 1440,
	})
	post := func(body string) int {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/api/snip/commit", strings.NewReader(body))
		srv.handleSnipCommit(w, r)
		return w.Code
	}
	if got := post(`{"action":"gif","selectionId":"old","x":50,"y":30,"w":120,"h":70}`); got != http.StatusConflict {
		t.Fatalf("stale selection returned %d", got)
	}
	if got := post(`{"action":"gif","selectionId":"current","x":3800,"y":0,"w":120,"h":70}`); got != http.StatusBadRequest {
		t.Fatalf("out-of-bounds selection returned %d", got)
	}
	const valid = `{"action":"gif","selectionId":"current","x":50,"y":30,"w":120,"h":70}`
	if got := post(valid); got != http.StatusOK || host.rect != image.Rect(-1870, -370, -1750, -300) {
		t.Fatalf("selected region = %v, status = %d", host.rect, got)
	}
	if got := post(valid); got != http.StatusBadRequest {
		t.Fatalf("duplicate selection returned %d", got)
	}
}

func TestRegionSnipCanPromoteToGIF(t *testing.T) {
	srv := &Server{}
	host := &gifTestHost{server: srv}
	srv.host = host
	srv.SetSnipSession(&SnipSession{
		Mode: "region", GIFToken: "tok123", Shot: &capture.DesktopShot{}, X: 0, Y: 0, Width: 1920, Height: 1080,
	})
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/snip/commit", strings.NewReader(`{"action":"gif","selectionId":"tok123","x":10,"y":20,"w":300,"h":200}`))
	srv.handleSnipCommit(w, r)
	if w.Code != http.StatusOK || host.rect != image.Rect(10, 20, 310, 220) {
		t.Fatalf("region->gif promotion failed: code=%d rect=%v", w.Code, host.rect)
	}
}
