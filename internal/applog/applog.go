package applog

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/yang0/handraw-mark/internal/targets"
)

const (
	logFileName     = "handraw-mark.log"
	prevLogFileName = "handraw-mark.prev.log"
	maxLogBytes     = 1 << 20 // 1 MB before rotation
)

var (
	mu            sync.Mutex
	customLogDir  string
	initialized   bool
	appVersion    string
	stdHookWriter = &rotatingWriter{}
)

// LogDir returns the directory storing persistent diagnostic logs (~/.handraw-mark/logs).
func LogDir() string {
	mu.Lock()
	dir := customLogDir
	mu.Unlock()
	if dir != "" {
		return dir
	}
	return filepath.Join(targets.ConfigDir(), "logs")
}

// LogPath returns the active log file path (~/.handraw-mark/logs/handraw-mark.log).
func LogPath() string {
	return filepath.Join(LogDir(), logFileName)
}

// SetDir overrides the log directory (primarily for tests). Pass "" to restore default.
func SetDir(dir string) {
	mu.Lock()
	customLogDir = dir
	mu.Unlock()
}

// Init enables persistent rotating file logging, hooks Go's standard log package,
// and records a startup environment header. Safe to call multiple times.
func Init(version string) error {
	mu.Lock()
	if strings.TrimSpace(version) != "" {
		appVersion = strings.TrimSpace(version)
	}
	dir := customLogDir
	if dir == "" {
		dir = filepath.Join(targets.ConfigDir(), "logs")
	}
	already := initialized
	initialized = true
	mu.Unlock()

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if !already {
		log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
		log.SetOutput(io.MultiWriter(os.Stderr, stdHookWriter))
	}

	exePath, _ := os.Executable()
	Infof("APP", "===== 启动手绘图注 version=%s os=%s arch=%s display=%s cpus=%d pid=%d exe=%q =====",
		effectiveVersion(version), osVersionString(), runtime.GOARCH, displaySummary(), runtime.NumCPU(), os.Getpid(), exePath)
	return nil
}

func effectiveVersion(v string) string {
	if s := strings.TrimSpace(v); s != "" {
		return s
	}
	mu.Lock()
	defer mu.Unlock()
	if appVersion != "" {
		return appVersion
	}
	return "dev"
}

type rotatingWriter struct{}

func (w *rotatingWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	appendRaw(p)
	return len(p), nil
}

func appendRaw(data []byte) {
	mu.Lock()
	defer mu.Unlock()

	dir := customLogDir
	if dir == "" {
		dir = filepath.Join(targets.ConfigDir(), "logs")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	path := filepath.Join(dir, logFileName)
	if info, err := os.Stat(path); err == nil && info.Size()+int64(len(data)) > maxLogBytes {
		prev := filepath.Join(dir, prevLogFileName)
		_ = os.Remove(prev)
		_ = os.Rename(path, prev)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	_, _ = f.Write(data)
	_ = f.Close()
}

func writeEntry(level, category, format string, args ...any) {
	msg := strings.TrimRight(fmt.Sprintf(format, args...), "\r\n")
	msg = strings.ReplaceAll(msg, "\r\n", " | ")
	msg = strings.ReplaceAll(msg, "\n", " | ")
	if category == "" {
		category = "APP"
	}
	line := fmt.Sprintf("%s [%s] [%s] %s\n", time.Now().Format("2006-01-02 15:04:05.000"), level, category, msg)
	appendRaw([]byte(line))
	_, _ = os.Stderr.WriteString(line)
}

func Infof(category, format string, args ...any) {
	writeEntry("INFO", category, format, args...)
}

func Warnf(category, format string, args ...any) {
	writeEntry("WARN", category, format, args...)
}

func Errorf(category, format string, args ...any) {
	writeEntry("ERROR", category, format, args...)
}

// ReadTail returns the last maxBytes of the active log file (cleanly aligned to a line boundary).
func ReadTail(maxBytes int) (content string, totalSize int64, err error) {
	if maxBytes <= 0 {
		maxBytes = 48 * 1024
	}
	mu.Lock()
	path := LogPathLocked()
	mu.Unlock()

	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", 0, nil
		}
		return "", 0, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return "", 0, err
	}
	totalSize = info.Size()
	if totalSize == 0 {
		return "", 0, nil
	}

	readOffset := int64(0)
	truncated := false
	if totalSize > int64(maxBytes) {
		readOffset = totalSize - int64(maxBytes)
		truncated = true
	}
	if _, err := f.Seek(readOffset, io.SeekStart); err != nil {
		return "", totalSize, err
	}
	buf, err := io.ReadAll(f)
	if err != nil {
		return "", totalSize, err
	}
	if truncated {
		if idx := bytes.IndexByte(buf, '\n'); idx >= 0 && idx+1 < len(buf) {
			buf = buf[idx+1:]
		}
	}
	return string(buf), totalSize, nil
}

func LogPathLocked() string {
	dir := customLogDir
	if dir == "" {
		dir = filepath.Join(targets.ConfigDir(), "logs")
	}
	return filepath.Join(dir, logFileName)
}

// Clear truncates the active log file and removes any rotated backup.
func Clear() error {
	mu.Lock()
	dir := customLogDir
	if dir == "" {
		dir = filepath.Join(targets.ConfigDir(), "logs")
	}
	mu.Unlock()

	_ = os.MkdirAll(dir, 0o755)
	_ = os.Remove(filepath.Join(dir, prevLogFileName))
	if err := os.WriteFile(filepath.Join(dir, logFileName), nil, 0o644); err != nil {
		return err
	}
	Infof("LOG", "Diagnostic log cleared by user")
	return nil
}

// Report contains environment diagnostics and recent log lines for user feedback.
type Report struct {
	Version    string `json:"version"`
	OS         string `json:"os"`
	Arch       string `json:"arch"`
	OSVersion  string `json:"osVersion"`
	Display    string `json:"display"`
	ExePath    string `json:"exePath"`
	ConfigDir  string `json:"configDir"`
	LogPath    string `json:"logPath"`
	LogDir     string `json:"logDir"`
	LogSize    int64  `json:"logSize"`
	Tail       string `json:"tail"`
	Markdown   string `json:"markdown"`
	CapturedAt string `json:"capturedAt"`
}

// BuildReport assembles a structured diagnostic report with recent logs and a ready-to-paste Markdown block.
func BuildReport(version string, tailBytes int) Report {
	if tailBytes <= 0 {
		tailBytes = 32 * 1024
	}
	ver := effectiveVersion(version)
	exePath, _ := os.Executable()
	osVer := osVersionString()
	disp := displaySummary()
	cfgDir := targets.ConfigDir()
	logPath := LogPath()
	logDir := LogDir()
	tail, size, _ := ReadTail(tailBytes)
	now := time.Now().Format("2006-01-02 15:04:05")

	// Keep the clipboard Markdown summary concise (last ~80 lines) so it pastes cleanly into chat/issues.
	mdTail := lastLines(tail, 80)
	if strings.TrimSpace(mdTail) == "" {
		mdTail = "(no log entries yet)"
	}

	var b strings.Builder
	b.WriteString("### 手绘图注 (handraw-mark) 诊断反馈报告\n")
	b.WriteString(fmt.Sprintf("- **版本**: `%s`\n", ver))
	b.WriteString(fmt.Sprintf("- **系统**: `%s` (`%s/%s`)\n", osVer, runtime.GOOS, runtime.GOARCH))
	b.WriteString(fmt.Sprintf("- **屏幕**: `%s`\n", disp))
	b.WriteString(fmt.Sprintf("- **时间**: `%s`\n", now))
	b.WriteString(fmt.Sprintf("- **日志文件**: `%s` (%d bytes)\n\n", logPath, size))
	b.WriteString("```log\n")
	b.WriteString(strings.TrimRight(mdTail, "\r\n"))
	b.WriteString("\n```\n")

	return Report{
		Version:    ver,
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		OSVersion:  osVer,
		Display:    disp,
		ExePath:    exePath,
		ConfigDir:  cfgDir,
		LogPath:    logPath,
		LogDir:     logDir,
		LogSize:    size,
		Tail:       tail,
		Markdown:   b.String(),
		CapturedAt: now,
	}
}

func lastLines(s string, maxLines int) string {
	if maxLines <= 0 || s == "" {
		return s
	}
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	// Drop trailing empty split element from trailing newline.
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) <= maxLines {
		return strings.Join(lines, "\n")
	}
	return strings.Join(lines[len(lines)-maxLines:], "\n")
}
