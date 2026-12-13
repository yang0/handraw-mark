//go:build darwin

package capture

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"os/exec"
)

type DesktopShot struct {
	PNG    []byte
	X      int
	Y      int
	Width  int
	Height int
}

// VirtualDesktopBounds returns an empty rect on macOS (GIF region capture is Windows-only).
func VirtualDesktopBounds() image.Rectangle { return image.Rectangle{} }

// CaptureFullDesktop captures the primary display cleanly via macOS built-in screencapture.
func CaptureFullDesktop() (*DesktopShot, error) {
	tmp, err := os.CreateTemp("", "handraw-mark-shot-*.png")
	if err != nil {
		return nil, err
	}
	tmpPath := tmp.Name()
	_ = tmp.Close()
	defer os.Remove(tmpPath)

	cmd := exec.Command("/usr/sbin/screencapture", "-x", "-t", "png", tmpPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("macOS screencapture failed (check Screen Recording permission): %v (%s)", err, string(out))
	}
	raw, err := os.ReadFile(tmpPath)
	if err != nil {
		return nil, err
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	return &DesktopShot{
		PNG:    raw,
		X:      0,
		Y:      0,
		Width:  cfg.Width,
		Height: cfg.Height,
	}, nil
}
