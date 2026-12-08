//go:build !windows || nogui

package desktop

type HotkeyBinding struct {
	Name   string
	Spec   string
	Action func()
}

type multiHotkeyManager struct{}

func newMultiHotkeyManager() *multiHotkeyManager         { return &multiHotkeyManager{} }
func (*multiHotkeyManager) Apply([]HotkeyBinding) []string { return nil }
func (*multiHotkeyManager) Stop()                        {}
