//go:build !windows && !darwin

package capture

import "errors"

type DesktopShot struct {
	PNG    []byte
	X      int
	Y      int
	Width  int
	Height int
}

func CaptureFullDesktop() (*DesktopShot, error) {
	return nil, errors.New("full desktop capture is currently implemented on Windows")
}
