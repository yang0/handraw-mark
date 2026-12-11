//go:build !windows

package capture

import (
	"context"
	"errors"
	"image"
	"io"
	"time"
)

func RecordRegionGIF(context.Context, <-chan time.Time, image.Rectangle, io.Writer, func(time.Time), func()) error {
	return errors.New("GIF recording requires the Windows desktop app")
}
