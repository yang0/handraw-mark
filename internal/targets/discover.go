package targets

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// WindowInfo represents a visible top-level OS window.
type WindowInfo struct {
	Handle      uintptr `json:"handle"`
	Title       string  `json:"title"`
	ProcessName string  `json:"processName"`
	ExePath     string  `json:"exePath,omitempty"`
	X           int     `json:"x"`
	Y           int     `json:"y"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
}

// DiscoveryResult describes how handraw-mark resolved a user query (e.g. "手绘风客户端").
type DiscoveryResult struct {
	Query        string      `json:"query"`
	Matched      bool        `json:"matched"`
	Method       string      `json:"method"` // url | registry_web_app | registry_web | open_window | local_exe
	Target       *Target     `json:"target,omitempty"`
	ResolvedURL  string      `json:"resolvedUrl,omitempty"`
	ResolvedExe  string      `json:"resolvedExe,omitempty"`
	LaunchWebCmd []string    `json:"launchWebCmd,omitempty"`
	Window       *WindowInfo `json:"window,omitempty"`
	Notes        string      `json:"notes,omitempty"`
}

// Discover resolves a natural-language app name, target ID, exe path, or URL.
func Discover(query string) DiscoveryResult {
	q := strings.TrimSpace(query)
	res := DiscoveryResult{Query: q}
	if q == "" {
		return res
	}

	// 1. Direct URL
	lower := strings.ToLower(q)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		res.Matched = true
		res.Method = "url"
		res.ResolvedURL = q
		return res
	}

	// 2. Direct local executable path
	if strings.HasSuffix(lower, ".exe") {
		if _, err := os.Stat(q); err == nil {
			res.Matched = true
			res.Method = "local_exe"
			res.ResolvedExe = q
			return res
		}
	}

	// 3. Registry match (user targets.yaml + built-ins)
	list, _ := LoadRegistry()
	var bestTarget *Target
	bestScore := 0
	for i := range list {
		t := list[i]
		score := scoreTargetMatch(q, t)
		if score > bestScore {
			bestScore = score
			tCopy := t
			bestTarget = &tCopy
		}
	}

	wins, _ := ListWindows()

	if bestTarget != nil && bestScore >= 50 {
		res.Matched = true
		res.Target = bestTarget

		// Check if a local exe exists (including sibling workspace auto-scan)
		exe := resolveTargetExe(bestTarget)
		res.ResolvedExe = exe

		// Check if the window is already open
		if w := matchWindow(wins, bestTarget.WindowTitle, bestTarget.ProcessName, q); w != nil {
			res.Window = w
		}

		if bestTarget.Kind == "web" && bestTarget.URL != "" {
			res.Method = "registry_web"
			res.ResolvedURL = bestTarget.URL
			return res
		}

		if exe != "" && len(bestTarget.LaunchWebCmd) > 0 {
			cmd := make([]string, len(bestTarget.LaunchWebCmd))
			for i, part := range bestTarget.LaunchWebCmd {
				if part == "{exe}" {
					cmd[i] = exe
				} else {
					cmd[i] = part
				}
			}
			res.Method = "registry_web_app"
			res.LaunchWebCmd = cmd
			res.Notes = "将临时启动本地 Web 模式以获取精确 DOM 按钮坐标与高清截图"
			return res
		}

		if res.Window != nil {
			res.Method = "open_window"
			return res
		}
		if bestTarget.URL != "" {
			res.Method = "registry_web"
			res.ResolvedURL = bestTarget.URL
			return res
		}
		if bestTarget.FallbackURL != "" {
			res.Method = "registry_web"
			res.ResolvedURL = bestTarget.FallbackURL
			res.Notes = "未找到本地可执行文件，回退到官网地址"
			return res
		}
	}

	// 4. Match currently open OS windows
	if w := matchWindow(wins, q, q, q); w != nil {
		res.Matched = true
		res.Method = "open_window"
		res.Window = w
		res.ResolvedExe = w.ExePath
		return res
	}

	// 5. Try PATH lookup
	if p, err := exec.LookPath(q); err == nil {
		res.Matched = true
		res.Method = "local_exe"
		res.ResolvedExe = p
		return res
	}

	return res
}

func scoreTargetMatch(query string, t Target) int {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return 0
	}
	candidates := append([]string{t.ID, t.Name}, t.Aliases...)
	best := 0
	for _, c := range candidates {
		cl := strings.ToLower(strings.TrimSpace(c))
		if cl == "" {
			continue
		}
		if q == cl {
			return 100
		}
		if strings.Contains(q, cl) {
			score := 70 + min(len(cl), 25)
			if score > best {
				best = score
			}
		} else if strings.Contains(cl, q) {
			score := 60 + min(len(q), 20)
			if score > best {
				best = score
			}
		}
	}
	return best
}

func resolveTargetExe(t *Target) string {
	for _, p := range t.ExePaths {
		if p == "" {
			continue
		}
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	// Check sibling directory of current working directory (e.g. ../handraw-client/handraw.exe)
	if cwd, err := os.Getwd(); err == nil && t.ProcessName != "" {
		parent := filepath.Dir(cwd)
		candidates := []string{
			filepath.Join(parent, t.ID, t.ProcessName),
			filepath.Join(parent, strings.TrimSuffix(t.ProcessName, ".exe"), t.ProcessName),
		}
		for _, c := range candidates {
			if st, err := os.Stat(c); err == nil && !st.IsDir() {
				return c
			}
		}
	}
	if t.ProcessName != "" {
		if p, err := exec.LookPath(t.ProcessName); err == nil {
			return p
		}
	}
	return ""
}

func matchWindow(wins []WindowInfo, titleHint, procHint, query string) *WindowInfo {
	th := strings.ToLower(strings.TrimSpace(titleHint))
	ph := strings.ToLower(strings.TrimSpace(procHint))
	ql := strings.ToLower(strings.TrimSpace(query))

	for i := range wins {
		w := wins[i]
		if w.Width < 120 || w.Height < 80 {
			continue
		}
		tl := strings.ToLower(w.Title)
		pl := strings.ToLower(w.ProcessName)
		if ph != "" && (pl == ph || strings.TrimSuffix(pl, ".exe") == strings.TrimSuffix(ph, ".exe")) {
			wc := w
			return &wc
		}
		if th != "" && strings.Contains(tl, th) {
			wc := w
			return &wc
		}
		if ql != "" && (strings.Contains(tl, ql) || strings.Contains(pl, ql)) {
			wc := w
			return &wc
		}
	}
	return nil
}
