//go:build !windows

package winapi

import "go-twinkle-tray/internal/config"

func EnumerateMonitors(disableHighLevel, disableHdr, softwareFallback bool) []MonitorState {
	return nil
}

func EnumerateMonitorsWithOptions(opts EnumerateOptions) []MonitorState {
	return nil
}

func SetMonitorBrightness(m *MonitorState, val int, disableHighLevel bool) bool {
	return false
}

func SetSoftwareBrightness(gdiName string, brightness int) bool {
	return false
}

func SetMonitorVCP(m *MonitorState, code uint8, val uint32) bool {
	return false
}

func SetSDRWhiteLevel(m *MonitorState, val int) bool {
	return false
}

func TurnOffWindowsDisplays() {}

func WakeWindowsDisplays() {}

func StartInputBlocker(mode config.InputBlockMode, unlockCombos []string, onUnlock func()) InputBlocker {
	return noopBlocker{}
}

type noopBlocker struct{}

func (noopBlocker) Stop() {}

func NewHotkeyManager() HotkeyManager {
	return noopHotkeys{}
}

type noopHotkeys struct{}

func (noopHotkeys) Reload(bool, []config.HotkeyBinding, func(string, string, string)) {}
func (noopHotkeys) Stop()                                                              {}

func SetAutoStart(enabled bool) error                            { return nil }
func SetAutoStartWithPriority(enabled, highPriority bool) error  { return nil }
func ToggleNightLight() bool                                     { return false }
func IdleDurationSeconds() int                                   { return 0 }
func IsFullscreenActive() bool                                   { return false }
func IsLockScreenActive() bool                                   { return false }
func IsMediaPlaying() bool                                       { return false }
func ForegroundProcessName() string                              { return "" }
func OpenFolderInExplorer(dir string)                            {}

func StartPowerWatcher(cb func(PowerEvent)) PowerWatcher {
	return noopPowerWatcher{}
}

type noopPowerWatcher struct{}

func (noopPowerWatcher) Stop() {}

func StartTrayScrollWatcher(onWheel func(steps int)) TrayScrollWatcher {
	return noopTrayScrollWatcher{}
}

type noopTrayScrollWatcher struct{}

func (noopTrayScrollWatcher) UpdateRect(left, top, right, bottom int32) {}
func (noopTrayScrollWatcher) Stop()                                     {}
