package updater

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const DefaultRepo = "yang0/handraw-mark"

type Status struct {
	CurrentVersion  string `json:"currentVersion"`
	LatestVersion   string `json:"latestVersion,omitempty"`
	HasUpdate       bool   `json:"hasUpdate"`
	State           string `json:"state"` // idle | checking | available | up_to_date | downloading | applying | error
	Progress        int    `json:"progress"`
	DownloadedBytes int64  `json:"downloadedBytes,omitempty"`
	TotalBytes      int64  `json:"totalBytes,omitempty"`
	ReleaseName     string `json:"releaseName,omitempty"`
	ReleaseNotes    string `json:"releaseNotes,omitempty"`
	ReleaseURL      string `json:"releaseUrl,omitempty"`
	PublishedAt     string `json:"publishedAt,omitempty"`
	AssetName       string `json:"assetName,omitempty"`
	AssetSize       int64  `json:"assetSize,omitempty"`
	DownloadURL     string `json:"downloadUrl,omitempty"`
	CanAutoApply    bool   `json:"canAutoApply"`
	CheckedAt       string `json:"checkedAt,omitempty"`
	Error           string `json:"error,omitempty"`
}

type ghAsset struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type ghRelease struct {
	TagName     string    `json:"tag_name"`
	Name        string    `json:"name"`
	Body        string    `json:"body"`
	HTMLURL     string    `json:"html_url"`
	PublishedAt string    `json:"published_at"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	Assets      []ghAsset `json:"assets"`
}

type Updater struct {
	mu       sync.RWMutex
	repo     string
	apiURL   string
	client      *http.Client
	status      Status
	checksumURL string
	onStatus    func(Status)
	applying    bool
}

func New(currentVersion string, onStatus func(Status)) *Updater {
	repo := strings.TrimSpace(os.Getenv("HANDRAW_MARK_UPDATE_REPO"))
	if repo == "" {
		repo = DefaultRepo
	}
	apiURL := strings.TrimSpace(os.Getenv("HANDRAW_MARK_UPDATE_URL"))
	if apiURL == "" {
		apiURL = fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)
	}
	return &Updater{
		repo:   repo,
		apiURL: apiURL,
		client: &http.Client{Timeout: 15 * time.Second},
		status: Status{
			CurrentVersion: cleanVersion(currentVersion),
			State:          "idle",
		},
		onStatus: onStatus,
	}
}

func (u *Updater) Status() Status {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.status
}

func (u *Updater) emitLocked() {
	snap := u.status
	cb := u.onStatus
	if cb != nil {
		go cb(snap)
	}
}

// StartBackground performs a non-blocking check shortly after launch and every 6 hours thereafter.
func (u *Updater) StartBackground(ctx context.Context) {
	if exePath, err := os.Executable(); err == nil {
		if resolved, rErr := filepath.EvalSymlinks(exePath); rErr == nil {
			exePath = resolved
		}
		cleanupOldBackupsInDir(filepath.Dir(exePath))
	}
	initialDelay := 2500 * time.Millisecond
	if strings.TrimSpace(os.Getenv("HANDRAW_MARK_UPDATE_URL")) != "" {
		initialDelay = 150 * time.Millisecond
	}
	go func() {
		timer := time.NewTimer(initialDelay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			_, _ = u.Check(ctx)
		}
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_, _ = u.Check(ctx)
			}
		}
	}()
}

// Check queries GitHub Releases for the latest version.
func (u *Updater) Check(ctx context.Context) (Status, error) {
	u.mu.Lock()
	if u.applying {
		snap := u.status
		u.mu.Unlock()
		return snap, nil
	}
	u.status.State = "checking"
	u.status.Error = ""
	u.mu.Unlock()

	reqCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u.apiURL, nil)
	if err != nil {
		return u.failCheck(err), err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "handraw-mark/"+u.status.CurrentVersion)

	resp, err := u.client.Do(req)
	if err != nil {
		return u.failCheck(err), err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// Repository has no published GitHub Release yet — treat cleanly as up to date.
		u.mu.Lock()
		u.status.HasUpdate = false
		u.status.State = "up_to_date"
		u.status.CheckedAt = time.Now().Format(time.RFC3339)
		u.status.Error = ""
		snap := u.status
		u.emitLocked()
		u.mu.Unlock()
		return snap, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		err = fmt.Errorf("github releases api returned HTTP %d", resp.StatusCode)
		return u.failCheck(err), err
	}

	var rel ghRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&rel); err != nil {
		return u.failCheck(err), err
	}

	latest := cleanVersion(rel.TagName)
	hasUpd := latest != "" && CompareSemver(latest, u.status.CurrentVersion) > 0
	asset := SelectAsset(rel.Assets)
	checksumURL := findChecksumAssetURL(rel.Assets)

	u.mu.Lock()
	u.status.LatestVersion = latest
	u.status.HasUpdate = hasUpd
	u.checksumURL = checksumURL
	u.status.ReleaseName = strings.TrimSpace(rel.Name)
	if u.status.ReleaseName == "" {
		u.status.ReleaseName = rel.TagName
	}
	u.status.ReleaseNotes = strings.TrimSpace(rel.Body)
	u.status.ReleaseURL = strings.TrimSpace(rel.HTMLURL)
	if u.status.ReleaseURL == "" {
		u.status.ReleaseURL = fmt.Sprintf("https://github.com/%s/releases", u.repo)
	}
	u.status.PublishedAt = rel.PublishedAt
	if asset != nil {
		u.status.AssetName = asset.Name
		u.status.AssetSize = asset.Size
		u.status.DownloadURL = asset.BrowserDownloadURL
		u.status.CanAutoApply = canAutoApplyPlatform()
	} else {
		u.status.AssetName = ""
		u.status.AssetSize = 0
		u.status.DownloadURL = ""
		u.status.CanAutoApply = false
	}
	if hasUpd {
		u.status.State = "available"
	} else {
		u.status.State = "up_to_date"
	}
	u.status.Progress = 0
	u.status.Error = ""
	u.status.CheckedAt = time.Now().Format(time.RFC3339)
	snap := u.status
	u.emitLocked()
	u.mu.Unlock()
	return snap, nil
}

func (u *Updater) failCheck(err error) Status {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.status.HasUpdate {
		u.status.State = "available"
	} else {
		u.status.State = "idle"
	}
	u.status.Error = err.Error()
	u.status.CheckedAt = time.Now().Format(time.RFC3339)
	return u.status
}

// DownloadAndApply downloads the release binary, stages it safely next to the running exe,
// launches the OS self-replace helper, and invokes onBeforeRestart to shut down the current instance.
func (u *Updater) DownloadAndApply(ctx context.Context, onBeforeRestart func()) error {
	u.mu.Lock()
	if u.applying {
		u.mu.Unlock()
		return errors.New("update already in progress")
	}
	dlURL := u.status.DownloadURL
	assetName := u.status.AssetName
	checksumURL := u.checksumURL
	if !u.status.HasUpdate || dlURL == "" {
		u.mu.Unlock()
		return errors.New("no downloadable update asset available")
	}
	u.applying = true
	u.status.State = "downloading"
	u.status.Progress = 0
	u.status.DownloadedBytes = 0
	u.status.TotalBytes = u.status.AssetSize
	u.status.Error = ""
	u.emitLocked()
	u.mu.Unlock()

	fail := func(err error) error {
		u.mu.Lock()
		u.applying = false
		u.status.State = "error"
		u.status.Error = err.Error()
		u.emitLocked()
		u.mu.Unlock()
		return err
	}

	dlClient := &http.Client{Timeout: 10 * time.Minute}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dlURL, nil)
	if err != nil {
		return fail(err)
	}
	req.Header.Set("User-Agent", "handraw-mark/"+u.status.CurrentVersion)

	resp, err := dlClient.Do(req)
	if err != nil {
		return fail(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fail(fmt.Errorf("download failed with HTTP %d", resp.StatusCode))
	}

	total := resp.ContentLength
	if total <= 0 {
		total = u.Status().AssetSize
	}

	exePath, err := os.Executable()
	if err != nil {
		return fail(err)
	}
	if resolved, rErr := filepath.EvalSymlinks(exePath); rErr == nil {
		exePath = resolved
	}
	exeDir := filepath.Dir(exePath)

	tmpRaw := filepath.Join(exeDir, "handraw-mark.download.tmp")
	f, err := os.Create(tmpRaw)
	if err != nil {
		return fail(err)
	}

	buf := make([]byte, 64*1024)
	var written int64
	lastEmit := time.Now()
	lastPct := -1

	for {
		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := f.Write(buf[:n]); wErr != nil {
				_ = f.Close()
				_ = os.Remove(tmpRaw)
				return fail(wErr)
			}
			written += int64(n)
			pct := 0
			if total > 0 {
				pct = int(written * 100 / total)
				if pct > 99 {
					pct = 99
				}
			}
			if pct != lastPct && (pct-lastPct >= 3 || time.Since(lastEmit) > 180*time.Millisecond) {
				lastPct = pct
				lastEmit = time.Now()
				u.mu.Lock()
				u.status.Progress = pct
				u.status.DownloadedBytes = written
				u.status.TotalBytes = total
				u.emitLocked()
				u.mu.Unlock()
			}
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			_ = f.Close()
			_ = os.Remove(tmpRaw)
			return fail(rErr)
		}
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpRaw)
		return fail(err)
	}

	var stagedPath string
	if runtime.GOOS == "darwin" && strings.HasSuffix(strings.ToLower(assetName), ".zip") {
		// On macOS, SHA256SUMS.txt hashes the .zip archive containing the signed .app bundle.
		if checksumURL != "" {
			if err := u.verifyDownloadedSHA256(ctx, tmpRaw, assetName, checksumURL); err != nil {
				_ = os.Remove(tmpRaw)
				return fail(err)
			}
		}
		stagedPath = tmpRaw
	} else {
		newExePath := filepath.Join(exeDir, "handraw-mark.new.exe")
		_ = os.Remove(newExePath)

		if strings.HasSuffix(strings.ToLower(assetName), ".zip") {
			if checksumURL != "" {
				if err := u.verifyDownloadedSHA256(ctx, tmpRaw, assetName, checksumURL); err != nil {
					_ = os.Remove(tmpRaw)
					return fail(err)
				}
			}
			if err := extractExeFromZip(tmpRaw, newExePath); err != nil {
				_ = os.Remove(tmpRaw)
				return fail(err)
			}
			_ = os.Remove(tmpRaw)
		} else {
			if err := os.Rename(tmpRaw, newExePath); err != nil {
				_ = os.Remove(tmpRaw)
				return fail(err)
			}
			if checksumURL != "" {
				if err := u.verifyDownloadedSHA256(ctx, newExePath, assetName, checksumURL); err != nil {
					_ = os.Remove(newExePath)
					return fail(err)
				}
			}
		}

		if err := verifyBinaryFile(newExePath); err != nil {
			_ = os.Remove(newExePath)
			return fail(err)
		}
		stagedPath = newExePath
	}

	u.mu.Lock()
	u.status.Progress = 100
	u.status.DownloadedBytes = written
	u.status.State = "applying"
	u.emitLocked()
	u.mu.Unlock()

	if err := scheduleSelfReplace(exePath, stagedPath, os.Getpid()); err != nil {
		return fail(err)
	}

	if onBeforeRestart != nil {
		go func() {
			time.Sleep(350 * time.Millisecond)
			onBeforeRestart()
		}()
	}
	return nil
}

func extractExeFromZip(zipPath, outExePath string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	var target *zip.File
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		lower := strings.ToLower(filepath.Base(f.Name))
		if lower == "handraw-mark.exe" {
			target = f
			break
		}
		if target == nil && strings.HasSuffix(lower, ".exe") {
			target = f
		}
	}
	if target == nil {
		return errors.New("zip archive does not contain an .exe binary")
	}

	rc, err := target.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	out, err := os.Create(outExePath)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, rc); err != nil {
		return err
	}
	return out.Close()
}

// macAppBundleRoot returns the enclosing *.app directory when exePath lives at
// .../SomeApp.app/Contents/MacOS/<binary>, or "" otherwise.
func macAppBundleRoot(exePath string) string {
	clean := filepath.Clean(exePath)
	macOSDir := filepath.Dir(clean)
	if filepath.Base(macOSDir) != "MacOS" {
		return ""
	}
	contentsDir := filepath.Dir(macOSDir)
	if filepath.Base(contentsDir) != "Contents" {
		return ""
	}
	appDir := filepath.Dir(contentsDir)
	if !strings.HasSuffix(appDir, ".app") {
		return ""
	}
	return appDir
}

func unzipMacAppBundle(zipPath, dst string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	cleanDst := filepath.Clean(dst)
	const (
		maxFiles      = 2000
		maxTotalBytes = 512 << 20
		maxFileBytes  = 256 << 20
	)
	if len(zr.File) > maxFiles {
		return errors.New("macOS update archive contains too many entries")
	}
	var totalWritten int64
	for _, f := range zr.File {
		name := filepath.Clean(strings.TrimPrefix(f.Name, "/"))
		if name == "." || name == "" || strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			return fmt.Errorf("invalid archive path: %q", f.Name)
		}
		target := filepath.Join(cleanDst, name)
		rel, err := filepath.Rel(cleanDst, target)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			return fmt.Errorf("archive path escapes target dir: %q", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if f.Mode()&os.ModeSymlink != 0 {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			linkBytes, err := io.ReadAll(io.LimitReader(rc, 4096))
			_ = rc.Close()
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(string(linkBytes), target); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		mode := f.Mode().Perm()
		if mode == 0 {
			mode = 0o644
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
		if err != nil {
			_ = rc.Close()
			return err
		}
		n, copyErr := io.Copy(out, io.LimitReader(rc, maxFileBytes+1))
		closeErr := out.Close()
		_ = rc.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		if n > maxFileBytes {
			return fmt.Errorf("archive entry exceeds size limit: %s", f.Name)
		}
		totalWritten += n
		if totalWritten > maxTotalBytes {
			return errors.New("macOS update archive exceeds total size limit")
		}
	}
	return nil
}

func verifyBinaryFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		return err
	}
	if st.Size() < 1024 {
		return errors.New("downloaded binary is unexpectedly small")
	}
	if runtime.GOOS == "windows" {
		hdr := make([]byte, 2)
		if _, err := io.ReadFull(f, hdr); err != nil {
			return err
		}
		if !bytes.Equal(hdr, []byte{'M', 'Z'}) {
			return errors.New("downloaded file is not a valid Windows executable")
		}
	}
	return nil
}

// SelectAsset picks the best release archive or executable for the current OS and architecture.
func SelectAsset(assets []ghAsset) *ghAsset {
	return SelectAssetFor(assets, runtime.GOOS, runtime.GOARCH)
}

// SelectAssetFor picks the best release archive or executable for the specified GOOS/GOARCH.
func SelectAssetFor(assets []ghAsset, goos, goarch string) *ghAsset {
	bestScore := -1
	var best *ghAsset
	for i := range assets {
		a := &assets[i]
		if strings.TrimSpace(a.BrowserDownloadURL) == "" {
			continue
		}
		lower := strings.ToLower(a.Name)
		if strings.Contains(lower, "nogui") || strings.Contains(lower, "cli") || strings.Contains(lower, "linux") || strings.Contains(lower, "sha256") {
			continue
		}
		score := -1
		switch goos {
		case "darwin":
			if !strings.HasSuffix(lower, ".zip") && !strings.HasSuffix(lower, ".dmg") {
				continue
			}
			isDarwin := strings.Contains(lower, "darwin") || strings.Contains(lower, "macos")
			if !isDarwin {
				continue
			}
			switch goarch {
			case "arm64":
				if strings.Contains(lower, "arm64") {
					score = 100
				} else if !strings.Contains(lower, "amd64") && !strings.Contains(lower, "x64") {
					score = 70
				}
			case "amd64":
				if strings.Contains(lower, "amd64") || strings.Contains(lower, "x64") || strings.Contains(lower, "x86_64") {
					score = 100
				} else if !strings.Contains(lower, "arm64") {
					score = 70
				}
			default:
				score = 60
			}
		default: // windows
			if strings.Contains(lower, "darwin") || strings.Contains(lower, "macos") || strings.Contains(lower, "arm64") {
				continue
			}
			switch {
			case lower == "handraw-mark.exe":
				score = 100
			case strings.HasSuffix(lower, ".exe") && strings.Contains(lower, "windows") && (strings.Contains(lower, "amd64") || strings.Contains(lower, "x64")):
				score = 95
			case strings.HasSuffix(lower, ".exe") && strings.Contains(lower, "handraw-mark"):
				score = 90
			case strings.HasSuffix(lower, ".exe"):
				score = 80
			case strings.HasSuffix(lower, ".zip") && strings.Contains(lower, "windows") && (strings.Contains(lower, "amd64") || strings.Contains(lower, "x64")):
				score = 70
			case strings.HasSuffix(lower, ".zip") && strings.Contains(lower, "win"):
				score = 60
			}
		}
		if score > bestScore {
			bestScore = score
			best = a
		}
	}
	return best
}

func findChecksumAssetURL(assets []ghAsset) string {
	for _, a := range assets {
		if strings.EqualFold(strings.TrimSpace(a.Name), "SHA256SUMS.txt") && strings.TrimSpace(a.BrowserDownloadURL) != "" {
			return a.BrowserDownloadURL
		}
	}
	return ""
}

func (u *Updater) verifyDownloadedSHA256(ctx context.Context, exePath, assetName, checksumURL string) error {
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, checksumURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "handraw-mark/"+u.status.CurrentVersion)
	resp, err := u.client.Do(req)
	if err != nil {
		return fmt.Errorf("fetch checksums: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("checksums download returned HTTP %d", resp.StatusCode)
	}
	rawSums, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return err
	}

	var expected string
	for _, line := range strings.Split(string(rawSums), "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) >= 2 && strings.EqualFold(filepath.Base(fields[1]), filepath.Base(assetName)) {
			expected = strings.ToLower(fields[0])
			break
		}
	}
	if expected == "" {
		return nil
	}

	f, err := os.Open(exePath)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	actual := strings.ToLower(hex.EncodeToString(h.Sum(nil)))
	if actual != expected {
		return fmt.Errorf("SHA-256 verification failed (expected %s, got %s)", expected, actual)
	}
	return nil
}

func cleanupOldBackupsInDir(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := strings.ToLower(ent.Name())
		if name == "handraw-mark.prev.exe" ||
			(strings.HasPrefix(name, "handraw-mark.prev.") && strings.HasSuffix(name, ".exe")) ||
			name == "handraw-mark.download.tmp" {
			_ = os.Remove(filepath.Join(dir, ent.Name()))
		}
	}
}

func cleanVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	return v
}

// CompareSemver returns >0 if a > b, 0 if equal, <0 if a < b.
func CompareSemver(a, b string) int {
	pa, preA := splitSemver(cleanVersion(a))
	pb, preB := splitSemver(cleanVersion(b))
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			if pa[i] > pb[i] {
				return 1
			}
			return -1
		}
	}
	if preA == "" && preB != "" {
		return 1
	}
	if preA != "" && preB == "" {
		return -1
	}
	return strings.Compare(preA, preB)
}

func splitSemver(v string) ([3]int, string) {
	var parts [3]int
	if idx := strings.IndexByte(v, '+'); idx >= 0 {
		v = v[:idx]
	}
	var pre string
	if idx := strings.IndexByte(v, '-'); idx >= 0 {
		pre = v[idx+1:]
		v = v[:idx]
	}
	segs := strings.Split(v, ".")
	for i := 0; i < len(segs) && i < 3; i++ {
		n, _ := strconv.Atoi(strings.TrimSpace(segs[i]))
		parts[i] = n
	}
	return parts, pre
}
