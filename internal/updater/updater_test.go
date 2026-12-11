package updater

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCompareSemver(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.1", "1.0.0", 1},
		{"v1.2.0", "1.1.9", 1},
		{"1.0.0", "v1.0.0", 0},
		{"1.0.0", "1.0.1", -1},
		{"2.0.0", "1.9.9", 1},
		{"1.0.0", "1.0.0-beta.1", 1},
		{"1.0.0-beta.1", "1.0.0", -1},
	}
	for _, tc := range cases {
		got := CompareSemver(tc.a, tc.b)
		if (got > 0 && tc.want <= 0) || (got < 0 && tc.want >= 0) || (got == 0 && tc.want != 0) {
			t.Errorf("CompareSemver(%q, %q) = %d, want sign %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestSelectAsset(t *testing.T) {
	assets := []ghAsset{
		{Name: "handraw-mark-linux-amd64.tar.gz", BrowserDownloadURL: "https://example.com/linux"},
		{Name: "handraw-mark-cli.exe", BrowserDownloadURL: "https://example.com/cli"},
		{Name: "handraw-mark-windows-amd64.exe", Size: 26000000, BrowserDownloadURL: "https://example.com/win.exe"},
		{Name: "handraw-mark-windows-amd64.zip", Size: 12000000, BrowserDownloadURL: "https://example.com/win.zip"},
	}
	got := SelectAssetFor(assets, "windows", "amd64")
	if got == nil || got.Name != "handraw-mark-windows-amd64.exe" {
		t.Fatalf("unexpected selected asset: %+v", got)
	}
}

func TestSelectAssetForDarwin(t *testing.T) {
	assets := []ghAsset{
		{Name: "handraw-mark.exe", Size: 28000000, BrowserDownloadURL: "https://example.com/win.exe"},
		{Name: "handraw-mark-darwin-amd64.zip", Size: 22000000, BrowserDownloadURL: "https://example.com/mac-amd64.zip"},
		{Name: "handraw-mark-darwin-arm64.zip", Size: 21000000, BrowserDownloadURL: "https://example.com/mac-arm64.zip"},
		{Name: "SHA256SUMS.txt", Size: 256, BrowserDownloadURL: "https://example.com/SHA256SUMS.txt"},
	}
	arm := SelectAssetFor(assets, "darwin", "arm64")
	if arm == nil || arm.Name != "handraw-mark-darwin-arm64.zip" {
		t.Fatalf("expected darwin arm64 zip, got %+v", arm)
	}
	intel := SelectAssetFor(assets, "darwin", "amd64")
	if intel == nil || intel.Name != "handraw-mark-darwin-amd64.zip" {
		t.Fatalf("expected darwin amd64 zip, got %+v", intel)
	}
	win := SelectAssetFor(assets, "windows", "amd64")
	if win == nil || win.Name != "handraw-mark.exe" {
		t.Fatalf("expected windows exe, got %+v", win)
	}
}

func TestCheckAgainstMockGitHubAPI(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(ghRelease{
			TagName: "v1.1.0",
			Name:    "Handraw Mark v1.1.0",
			Body:    "- Added auto-update\n- Improved performance",
			HTMLURL: "https://github.com/yang0/handraw-mark/releases/tag/v1.1.0",
			Assets: []ghAsset{
				{Name: "handraw-mark.exe", Size: 27000000, BrowserDownloadURL: "https://example.com/handraw-mark.exe"},
				{Name: "handraw-mark-darwin-arm64.zip", Size: 21000000, BrowserDownloadURL: "https://example.com/handraw-mark-darwin-arm64.zip"},
				{Name: "handraw-mark-darwin-amd64.zip", Size: 22000000, BrowserDownloadURL: "https://example.com/handraw-mark-darwin-amd64.zip"},
			},
		})
	}))
	defer ts.Close()

	t.Setenv("HANDRAW_MARK_UPDATE_URL", ts.URL)
	u := New("1.0.0", nil)
	st, err := u.Check(context.Background())
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if !st.HasUpdate || st.LatestVersion != "1.1.0" || st.State != "available" {
		t.Fatalf("unexpected status: %+v", st)
	}
	wantAsset := "handraw-mark.exe"
	if runtime.GOOS == "darwin" {
		wantAsset = "handraw-mark-darwin-" + runtime.GOARCH + ".zip"
	}
	if st.AssetName != wantAsset || st.ReleaseURL == "" {
		t.Fatalf("expected asset %q & release url, got %+v", wantAsset, st)
	}

	// Up-to-date check
	uSame := New("1.1.0", nil)
	st2, err := uSame.Check(context.Background())
	if err != nil {
		t.Fatalf("Check same failed: %v", err)
	}
	if st2.HasUpdate || st2.State != "up_to_date" {
		t.Fatalf("expected up_to_date, got %+v", st2)
	}

	// Verify 404 (no release yet) degrades gracefully without error
	ts404 := httptest.NewServer(http.NotFoundHandler())
	defer ts404.Close()
	_ = os.Setenv("HANDRAW_MARK_UPDATE_URL", ts404.URL)
	u404 := New("1.0.0", nil)
	st3, err := u404.Check(context.Background())
	if err != nil || st3.HasUpdate || st3.State != "up_to_date" {
		t.Fatalf("expected graceful up_to_date on 404, got st=%+v err=%v", st3, err)
	}
}

func TestCleanupOldBackupsInDir(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"handraw-mark.prev.exe", "handraw-mark.prev.123.exe", "handraw-mark.download.tmp", "keep.exe"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("stub"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cleanupOldBackupsInDir(dir)
	if _, err := os.Stat(filepath.Join(dir, "keep.exe")); err != nil {
		t.Fatalf("expected keep.exe untouched: %v", err)
	}
	for _, removed := range []string{"handraw-mark.prev.exe", "handraw-mark.prev.123.exe", "handraw-mark.download.tmp"} {
		if _, err := os.Stat(filepath.Join(dir, removed)); !os.IsNotExist(err) {
			t.Fatalf("expected %s cleaned up, stat err=%v", removed, err)
		}
	}
}

func TestMacAppBundleRoot(t *testing.T) {
	p := filepath.Join("/Applications", "手绘图注.app", "Contents", "MacOS", "handraw-mark")
	got := macAppBundleRoot(p)
	want := filepath.Join("/Applications", "手绘图注.app")
	if got != want {
		t.Fatalf("macAppBundleRoot(%q) = %q, want %q", p, got, want)
	}
	if non := macAppBundleRoot(filepath.Join("/usr", "local", "bin", "handraw-mark")); non != "" {
		t.Fatalf("expected empty root for non-bundle path, got %q", non)
	}
}
