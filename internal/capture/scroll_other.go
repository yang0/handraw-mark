//go:build !windows

package capture

import (
	"context"
	"errors"
)

func CaptureScrollingRegion(ctx context.Context, opts ScrollOptions, onProgress func(frame int)) (*ScrollResult, error) {
	return nil, errors.New("当前系统暂不支持窗口自动滚动长截屏")
}
