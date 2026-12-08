//go:build !windows

package capture

import (
	"errors"

	"github.com/yang0/handraw-mark/internal/targets"
)

func CaptureWindow(win targets.WindowInfo) (*CaptureResult, error) {
	return nil, errors.New("native window capture is currently implemented on Windows")
}
