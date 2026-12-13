//go:build !windows && !darwin

package capture

import (
	"errors"
	"image"
)

type DesktopShot struct {
	PNG    []byte
	X      int
	Y      int
	Width  int
	Height int
}

func VirtualDesktopBounds() image.Rectangle { return image.Rectangle{} }

func CaptureFullDesktop() (*DesktopShot, error) {
	return nil, errors.New("full desktop capture is currently implemented on Windows")
}
