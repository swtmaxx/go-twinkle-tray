package winapi

import (
	"go-twinkle-tray/internal/config"
	"go-twinkle-tray/internal/ddc"
)

type BackendType string

const (
	BackendDDC      BackendType = "ddc"
	BackendWMI      BackendType = "wmi"
	BackendSoftware BackendType = "software"
)

type MonitorState struct {
	ID                string // stable key (DeviceID or GDI name)
	GdiName           string // e.g. \\.\DISPLAY1
	Name              string // friendly display name
	Backend           BackendType
	Brightness        int
	MinValue          uint32
	MaxValue          uint32
	Contrast          int
	HasContrast       bool
	Volume            int
	VolumeMax         uint32
	HasVolume         bool
	InputSource       uint8
	InputSources      []uint8
	SupportedD6       []uint8
	PowerOff          bool
	TargetAdapterID   uint64
	TargetID          uint32
	HdrEnabled        bool
	SdrWhiteSupported bool
	SdrWhiteLevel     int // 0..100 mapped from 1000..6000
	SoftwareGamma     int // 0..100
	CapabilitiesRaw   string
	Caps              ddc.Capabilities
}

type EnumerateOptions struct {
	DisableHighLevel bool
	DisableHdr       bool
	DisableWmi       bool
	DisableWin32     bool
	SoftwareFallback bool
	CheckVcpWaitMs   int
}

type InputBlocker interface {
	Stop()
}

type HotkeyManager interface {
	Reload(enabled bool, bindings []config.HotkeyBinding, onTrigger func(action, target, arg string))
	Stop()
}

type PowerEvent int

const (
	PowerMonitorOff PowerEvent = iota
	PowerMonitorOn
	PowerMonitorDim
	PowerResume
)

type PowerWatcher interface {
	Stop()
}

type TrayScrollWatcher interface {
	UpdateRect(left, top, right, bottom int32)
	Stop()
}


