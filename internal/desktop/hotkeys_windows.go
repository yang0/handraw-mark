//go:build windows && !nogui

package desktop

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32HK               = windows.NewLazySystemDLL("user32.dll")
	procRegisterHotKey     = user32HK.NewProc("RegisterHotKey")
	procUnregisterHotKey   = user32HK.NewProc("UnregisterHotKey")
	procGetMessageW        = user32HK.NewProc("GetMessageW")
	procPeekMessageW       = user32HK.NewProc("PeekMessageW")
	procPostThreadMessageW = user32HK.NewProc("PostThreadMessageW")
)

const (
	modAlt     = 0x0001
	modControl = 0x0002
	modShift   = 0x0004
	modWin     = 0x0008
	modNoRep   = 0x4000
	wmHotKey   = 0x0312
	wmQuit     = 0x0012
)

type winMSG struct {
	HWND    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

type HotkeyBinding struct {
	Name   string
	Spec   string
	Action func()
}

type multiHotkeyManager struct {
	mu   sync.Mutex
	tid  uint32
	done chan struct{}
}

func newMultiHotkeyManager() *multiHotkeyManager {
	return &multiHotkeyManager{}
}

// Apply replaces all registered global hotkeys on a dedicated Win32 message thread.
// Returns non-fatal warnings for individual bindings that could not be registered.
func (m *multiHotkeyManager) Apply(bindings []HotkeyBinding) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopLocked()

	type parsedBinding struct {
		id     int
		name   string
		spec   string
		mods   uint32
		vk     uint32
		action func()
	}

	var parsed []parsedBinding
	var warnings []string
	for i, b := range bindings {
		spec := strings.TrimSpace(b.Spec)
		if spec == "" || b.Action == nil {
			continue
		}
		mods, vk, err := parseHotkeySpec(spec)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s (%s): %v", b.Name, spec, err))
			continue
		}
		parsed = append(parsed, parsedBinding{
			id:     i + 1,
			name:   b.Name,
			spec:   spec,
			mods:   mods,
			vk:     vk,
			action: b.Action,
		})
	}
	if len(parsed) == 0 {
		return warnings
	}

	type readyRes struct {
		tid      uint32
		warnings []string
	}
	ready := make(chan readyRes, 1)
	done := make(chan struct{})
	m.done = done

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)

		tid := windows.GetCurrentThreadId()
		var msg winMSG
		procPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)

		actions := map[uintptr]func(){}
		var registeredIDs []int
		var regWarnings []string

		for _, pb := range parsed {
			r1, _, callErr := procRegisterHotKey.Call(0, uintptr(pb.id), uintptr(pb.mods|modNoRep), uintptr(pb.vk))
			if r1 == 0 {
				regWarnings = append(regWarnings, fmt.Sprintf("%s (%s) 被其他程序占用或注册失败: %v", pb.name, pb.spec, callErr))
				continue
			}
			registeredIDs = append(registeredIDs, pb.id)
			actions[uintptr(pb.id)] = pb.action
		}

		defer func() {
			for _, id := range registeredIDs {
				procUnregisterHotKey.Call(0, uintptr(id))
			}
		}()

		ready <- readyRes{tid: tid, warnings: regWarnings}
		if len(registeredIDs) == 0 {
			return
		}

		for {
			ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			if msg.Message == wmHotKey {
				if fn := actions[msg.WParam]; fn != nil {
					go fn()
				}
			}
		}
	}()

	res := <-ready
	warnings = append(warnings, res.warnings...)
	if res.tid != 0 {
		m.tid = res.tid
	}
	return warnings
}

func (m *multiHotkeyManager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopLocked()
}

func (m *multiHotkeyManager) stopLocked() {
	if m.tid != 0 {
		_, _, _ = procPostThreadMessageW.Call(uintptr(m.tid), wmQuit, 0, 0)
		m.tid = 0
	}
	if m.done != nil {
		done := m.done
		m.done = nil
		select {
		case <-done:
		case <-time.After(1500 * time.Millisecond):
		}
	}
}

func parseHotkeySpec(spec string) (uint32, uint32, error) {
	var mods uint32
	var vk uint32
	for _, raw := range strings.Split(spec, "+") {
		p := strings.TrimSpace(strings.ToUpper(raw))
		switch p {
		case "ALT":
			mods |= modAlt
		case "CTRL", "CONTROL":
			mods |= modControl
		case "SHIFT":
			mods |= modShift
		case "WIN", "META", "SUPER":
			mods |= modWin
		case "SPACE":
			vk = 0x20
		case "ENTER", "RETURN":
			vk = 0x0D
		case "TAB":
			vk = 0x09
		case "PRINTSCREEN", "PRTSC":
			vk = 0x2C
		default:
			if len(p) == 1 && ((p[0] >= 'A' && p[0] <= 'Z') || (p[0] >= '0' && p[0] <= '9')) {
				vk = uint32(p[0])
			} else if strings.HasPrefix(p, "F") && len(p) >= 2 && len(p) <= 3 {
				var fn int
				if _, err := fmt.Sscanf(p, "F%d", &fn); err == nil && fn >= 1 && fn <= 12 {
					vk = uint32(0x6F + fn)
				} else {
					return 0, 0, fmt.Errorf("不支持的按键 %q", raw)
				}
			} else {
				return 0, 0, fmt.Errorf("不支持的按键 %q", raw)
			}
		}
	}
	if vk == 0 {
		return 0, 0, fmt.Errorf("缺少主键：%s", spec)
	}
	return mods, vk, nil
}
