package capture

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ConvertGIFToMP4ViaFFmpeg converts an animated GIF into a broadly compatible H.264 MP4
// using an installed ffmpeg binary as a fallback when WebCodecs H.264 is unavailable.
func ConvertGIFToMP4ViaFFmpeg(gifBytes []byte) ([]byte, error) {
	if len(gifBytes) == 0 {
		return nil, errors.New("empty GIF input")
	}
	ffmpegBin, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, errors.New("当前环境不支持 WebCodecs H.264 且未找到系统 ffmpeg，请安装 ffmpeg 后重试")
	}
	tmpDir, err := os.MkdirTemp("", "handraw-mp4-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	inPath := filepath.Join(tmpDir, "in.gif")
	outPath := filepath.Join(tmpDir, "out.mp4")
	if err := os.WriteFile(inPath, gifBytes, 0o644); err != nil {
		return nil, err
	}

	cmd := exec.Command(
		ffmpegBin,
		"-y",
		"-i", inPath,
		"-movflags", "+faststart",
		"-pix_fmt", "yuv420p",
		"-vf", "pad=ceil(iw/2)*2:ceil(ih/2)*2:color=0xFFFDF9",
		"-c:v", "libx264",
		"-preset", "fast",
		"-crf", "20",
		outPath,
	)
	hideFFmpegWindow(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("ffmpeg 转换 MP4 失败: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	mp4Bytes, err := os.ReadFile(outPath)
	if err != nil || len(mp4Bytes) == 0 {
		return nil, errors.New("读取生成的 MP4 文件失败")
	}
	return mp4Bytes, nil
}
