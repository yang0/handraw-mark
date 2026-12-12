//go:build nogui

package desktop

import (
	"fmt"

	"github.com/yang0/handraw-mark/internal/project"
	"github.com/yang0/handraw-mark/internal/server"
)

func Run(version string, srv *server.Server, addr string, _ bool) error {
	srv.SetHost(&cliHost{})
	fmt.Printf("handraw-mark (%s) 已在 nogui Web 模式运行：%s\n按 Ctrl+C 停止。\n", version, addr)
	_ = OpenBrowser(addr + "/")
	select {}
}

type cliHost struct{}

func (cliHost) OpenFileDialog() (string, error)            { return "", fmt.Errorf("请直接拖拽图片到浏览器窗口") }
func (cliHost) OpenProjectFileDialog() (string, error)     { return "", fmt.Errorf("nogui 模式请用 CLI 切换项目") }
func (cliHost) OpenDirectoryDialog() (string, error)       { return "", fmt.Errorf("nogui 模式不支持系统文件夹选择框") }
func (cliHost) SaveFileDialog(defaultName string) (string, error) {
	return "", fmt.Errorf("nogui 模式默认保存到项目 exports 目录")
}
func (cliHost) CopyImageBytes(b []byte) error { return CopyImageBytes(b) }
func (cliHost) CopyText(text string) error    { return CopyText(text) }
func (cliHost) ReadClipboardImages() ([]server.ClipboardImage, error) {
	return ReadClipboardImages("en-US")
}
func (cliHost) OpenFolder(path string) error               { return OpenFolder(path) }
func (cliHost) StartFileDrag([]string) (bool, error)       { return false, fmt.Errorf("nogui 模式不支持原生拖出") }
func (cliHost) ShowMain(string)                            {}
func (cliHost) ShowCaptureModal(string)                    {}
func (cliHost) StartSnip(string) error                     { return fmt.Errorf("nogui 模式不支持桌面全屏截屏遮罩") }
func (cliHost) CloseSnip()                                 {}
func (cliHost) CloseSnipKeepOrbHidden()                    {}
func (cliHost) RestoreOrb()                                {}
func (cliHost) SetFullscreen(bool)                         {}
func (cliHost) SetLanguage(string)                         {}
func (cliHost) ToggleOrb()                                 {}
func (cliHost) HideOrb()                                   {}
func (cliHost) StartOrbDrag()                              {}
func (cliHost) ShowOrbMenu()                               {}
func (cliHost) IsOrbVisible() bool                         { return false }
func (cliHost) ApplyHotkeys(project.HotkeyConfig) []string { return nil }
func (cliHost) Quit()                                      {}
