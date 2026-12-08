package targets

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Target describes a known application or website that handraw-mark can automatically
// locate, open/launch, and capture.
type Target struct {
	ID            string   `yaml:"id" json:"id"`
	Name          string   `yaml:"name" json:"name"`
	Aliases       []string `yaml:"aliases,omitempty" json:"aliases,omitempty"`
	Kind          string   `yaml:"kind" json:"kind"` // web | web_app | window
	URL           string   `yaml:"url,omitempty" json:"url,omitempty"`
	FallbackURL   string   `yaml:"fallback_url,omitempty" json:"fallback_url,omitempty"`
	WindowTitle   string   `yaml:"window_title,omitempty" json:"windowTitle,omitempty"`
	ProcessName   string   `yaml:"process_name,omitempty" json:"processName,omitempty"`
	ExePaths      []string `yaml:"exe_paths,omitempty" json:"exePaths,omitempty"`
	LaunchWebCmd  []string `yaml:"launch_web_cmd,omitempty" json:"launchWebCmd,omitempty"`
	LaunchAppCmd  []string `yaml:"launch_app_cmd,omitempty" json:"launchAppCmd,omitempty"`
	ReadyPattern  string   `yaml:"ready_pattern,omitempty" json:"readyPattern,omitempty"` // regex or substring to find URL in stdout
	ViewportW     int      `yaml:"viewport_w,omitempty" json:"viewportW,omitempty"`
	ViewportH     int      `yaml:"viewport_h,omitempty" json:"viewportH,omitempty"`
}

type RegistryFile struct {
	Targets []Target `yaml:"targets"`
}

// ConfigDir returns ~/.handraw-mark (or HANDRAW_MARK_HOME if overridden).
func ConfigDir() string {
	if env := strings.TrimSpace(os.Getenv("HANDRAW_MARK_HOME")); env != "" {
		return env
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ".handraw-mark"
	}
	return filepath.Join(home, ".handraw-mark")
}

func RegistryPath() string {
	return filepath.Join(ConfigDir(), "targets.yaml")
}

// BuiltinTargets returns smart built-in target definitions (e.g., handraw-client)
// that work out of the box and can be overridden in ~/.handraw-mark/targets.yaml.
func BuiltinTargets() []Target {
	return []Target{
		{
			ID:          "handraw-client",
			Name:        "手绘风客户端",
			Aliases:     []string{"手绘风", "手绘风工作台", "handraw", "handraw-client", "handraw client"},
			Kind:        "web_app",
			WindowTitle: "手绘风",
			ProcessName: "handraw.exe",
			ExePaths: []string{
				`E:\projectHome\handraw-client\handraw.exe`,
				`C:\Program Files\Handraw\handraw.exe`,
			},
			LaunchWebCmd: []string{"{exe}", "web", "--no-open", "--port", "0"},
			FallbackURL:  "https://handraw-style.com",
			ViewportW:    1440,
			ViewportH:    900,
		},
		{
			ID:      "handraw-web",
			Name:    "手绘风官网",
			Aliases: []string{"手绘风网站", "handraw-style", "handraw-web"},
			Kind:    "web",
			URL:     "https://handraw-style.com",
			ViewportW: 1440,
			ViewportH: 900,
		},
	}
}

// LoadRegistry merges user ~/.handraw-mark/targets.yaml with built-in targets.
func LoadRegistry() ([]Target, error) {
	builtins := BuiltinTargets()
	byID := make(map[string]Target, len(builtins))
	order := make([]string, 0, len(builtins))
	for _, t := range builtins {
		byID[strings.ToLower(t.ID)] = t
		order = append(order, strings.ToLower(t.ID))
	}

	b, err := os.ReadFile(RegistryPath())
	if err != nil {
		if os.IsNotExist(err) {
			return builtins, nil
		}
		return builtins, err
	}

	var rf RegistryFile
	if err := yaml.Unmarshal(b, &rf); err != nil {
		return builtins, err
	}
	for _, t := range rf.Targets {
		key := strings.ToLower(strings.TrimSpace(t.ID))
		if key == "" {
			continue
		}
		if _, exists := byID[key]; !exists {
			order = append(order, key)
		}
		byID[key] = t
	}

	out := make([]Target, 0, len(order))
	for _, k := range order {
		out = append(out, byID[k])
	}
	return out, nil
}

// SaveTarget upserts a target into ~/.handraw-mark/targets.yaml.
func SaveTarget(t Target) error {
	if err := os.MkdirAll(ConfigDir(), 0o755); err != nil {
		return err
	}
	var rf RegistryFile
	if b, err := os.ReadFile(RegistryPath()); err == nil {
		_ = yaml.Unmarshal(b, &rf)
	}
	updated := false
	for i := range rf.Targets {
		if strings.EqualFold(rf.Targets[i].ID, t.ID) {
			rf.Targets[i] = t
			updated = true
			break
		}
	}
	if !updated {
		rf.Targets = append(rf.Targets, t)
	}
	b, err := yaml.Marshal(&rf)
	if err != nil {
		return err
	}
	return os.WriteFile(RegistryPath(), b, 0o644)
}
