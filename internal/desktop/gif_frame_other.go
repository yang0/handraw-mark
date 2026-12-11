//go:build !windows || nogui

package desktop

import "image"

type gifBorderOverlay struct{}

func openGIFBorder(image.Rectangle) *gifBorderOverlay { return nil }
func (*gifBorderOverlay) Close()                      {}
