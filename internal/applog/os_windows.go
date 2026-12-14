//go:build windows

package applog

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modUser32Log       = windows.NewLazySystemDLL("user32.dll")
	procGetSysMetricsL = modUser32Log.NewProc("GetSystemMetrics")
	modNtdllLog        = windows.NewLazySystemDLL("ntdll.dll")
	procRtlGetVersion  = modNtdllLog.NewProc("RtlGetVersion")
)

type rtlOSVersionInfoExW struct {
	OSVersionInfoSize uint32
	MajorVersion      uint32
	MinorVersion      uint32
	BuildNumber       uint32
	PlatformId        uint32
	CSDVersion        [128]uint16
	ServicePackMajor  uint16
	ServicePackMinor  uint16
	SuiteMask         uint16
	ProductType       byte
	Reserved          byte
}

func osVersionString() string {
	var info rtlOSVersionInfoExW
	info.OSVersionInfoSize = uint32(unsafe.Sizeof(info))
	if r, _, _ := procRtlGetVersion.Call(uintptr(unsafe.Pointer(&info))); r == 0 && info.MajorVersion > 0 {
		label := fmt.Sprintf("Windows %d.%d.%d", info.MajorVersion, info.MinorVersion, info.BuildNumber)
		if info.MajorVersion == 10 && info.BuildNumber >= 22000 {
			label = fmt.Sprintf("Windows 11 (10.0.%d)", info.BuildNumber)
		} else if info.MajorVersion == 10 {
			label = fmt.Sprintf("Windows 10 (10.0.%d)", info.BuildNumber)
		}
		return label
	}
	v := windows.RtlGetVersion()
	if v != nil {
		return fmt.Sprintf("Windows %d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber)
	}
	return "Windows"
}

func displaySummary() string {
	const (
		smXVirtual  = 76
		smYVirtual  = 77
		smCXVirtual = 78
		smCYVirtual = 79
		smCMonitors = 80
	)
	vx, _, _ := procGetSysMetricsL.Call(smXVirtual)
	vy, _, _ := procGetSysMetricsL.Call(smYVirtual)
	vw, _, _ := procGetSysMetricsL.Call(smCXVirtual)
	vh, _, _ := procGetSysMetricsL.Call(smCYVirtual)
	mc, _, _ := procGetSysMetricsL.Call(smCMonitors)
	return fmt.Sprintf("%dx%d origin=(%d,%d) monitors=%d",
		int(int32(vw)), int(int32(vh)), int(int32(vx)), int(int32(vy)), int(int32(mc)))
}
