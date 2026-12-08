package capture

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// FindBrowser locates a local Chromium-based browser (Chrome or Edge) for headless CDP.
func FindBrowser() string {
	if env := strings.TrimSpace(os.Getenv("HANDRAW_MARK_BROWSER")); env != "" {
		if _, err := os.Stat(env); err == nil {
			return env
		}
	}

	var candidates []string
	switch runtime.GOOS {
	case "windows":
		localApp := os.Getenv("LOCALAPPDATA")
		progFiles := os.Getenv("ProgramFiles")
		progFiles86 := os.Getenv("ProgramFiles(x86)")
		candidates = []string{
			progFiles + `\Google\Chrome\Application\chrome.exe`,
			progFiles86 + `\Google\Chrome\Application\chrome.exe`,
			localApp + `\Google\Chrome\Application\chrome.exe`,
			progFiles86 + `\Microsoft\Edge\Application\msedge.exe`,
			progFiles + `\Microsoft\Edge\Application\msedge.exe`,
		}
	case "darwin":
		candidates = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
	default:
		candidates = []string{
			"/usr/bin/google-chrome",
			"/usr/bin/chromium",
			"/usr/bin/chromium-browser",
			"/usr/bin/microsoft-edge",
		}
	}

	for _, c := range candidates {
		if c == "" {
			continue
		}
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}

	for _, name := range []string{"chrome", "google-chrome", "msedge", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}
