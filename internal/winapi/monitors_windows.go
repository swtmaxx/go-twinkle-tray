//go:build windows

package winapi

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"go-twinkle-tray/internal/ddc"
	"go-twinkle-tray/internal/gamma"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	dxva2    = windows.NewLazySystemDLL("dxva2.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procEnumDisplayMonitors        = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfoW            = user32.NewProc("GetMonitorInfoW")
	procEnumDisplayDevicesW        = user32.NewProc("EnumDisplayDevicesW")
	procPostMessageW               = user32.NewProc("PostMessageW")
	procGetLastInputInfo           = user32.NewProc("GetLastInputInfo")
	procGetForegroundWindow        = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessId   = user32.NewProc("GetWindowThreadProcessId")
	procOpenInputDesktop           = user32.NewProc("OpenInputDesktop")
	procCloseDesktop               = user32.NewProc("CloseDesktop")
	procGetUserObjectInformationW  = user32.NewProc("GetUserObjectInformationW")
	procGetDesktopWindow           = user32.NewProc("GetDesktopWindow")
	procGetShellWindow             = user32.NewProc("GetShellWindow")
	procGetClassNameW              = user32.NewProc("GetClassNameW")
	procGetWindowRect              = user32.NewProc("GetWindowRect")
	procMonitorFromWindow          = user32.NewProc("MonitorFromWindow")
	procGetTickCount               = kernel32.NewProc("GetTickCount")
	procCreateDCW                  = gdi32.NewProc("CreateDCW")
	procDeleteDC                   = gdi32.NewProc("DeleteDC")
	procSetDeviceGammaRamp         = gdi32.NewProc("SetDeviceGammaRamp")
	procGetNumPhysMonitors         = dxva2.NewProc("GetNumberOfPhysicalMonitorsFromHMONITOR")
	procGetPhysMonitors            = dxva2.NewProc("GetPhysicalMonitorsFromHMONITOR")
	procDestroyPhysMonitors        = dxva2.NewProc("DestroyPhysicalMonitors")
	procGetMonitorBrightness       = dxva2.NewProc("GetMonitorBrightness")
	procSetMonitorBrightness       = dxva2.NewProc("SetMonitorBrightness")
	procGetVCPFeature              = dxva2.NewProc("GetVCPFeatureAndVCPFeatureReply")
	procSetVCPFeature              = dxva2.NewProc("SetVCPFeature")
	procGetCapStringLen            = dxva2.NewProc("GetCapabilitiesStringLength")
	procCapRequest                 = dxva2.NewProc("CapabilitiesRequestAndCapabilitiesReply")
)

type rect struct {
	Left, Top, Right, Bottom int32
}

type monitorInfoExW struct {
	CbSize    uint32
	RcMonitor rect
	RcWork    rect
	DwFlags   uint32
	SzDevice  [32]uint16
}

type displayDeviceW struct {
	Cb           uint32
	DeviceName   [32]uint16
	DeviceString [128]uint16
	StateFlags   uint32
	DeviceID     [128]uint16
	DeviceKey    [128]uint16
}

type physicalMonitor struct {
	Handle      windows.Handle
	Description [128]uint16
}

type lastInputInfo struct {
	CbSize uint32
	DwTime uint32
}

type displayBrightness struct {
	Policy byte
	AC     byte
	DC     byte
}

const (
	ioctlVideoQueryDisplayBrightness = 0x00230498
	ioctlVideoSetDisplayBrightness   = 0x0023049c
)

var (
	enumMu        sync.Mutex
	enumOnce      sync.Once
	enumCB        uintptr
	enumTargetGdi string
	enumFound     uintptr
	enumResults   []uintptr
)

func getEnumMonitorCallback() uintptr {
	enumOnce.Do(func() {
		enumCB = syscall.NewCallback(func(hMonitor uintptr, hdc uintptr, lprc uintptr, dwData uintptr) uintptr {
			if enumTargetGdi != "" {
				var mi monitorInfoExW
				mi.CbSize = uint32(unsafe.Sizeof(mi))
				r, _, _ := procGetMonitorInfoW.Call(hMonitor, uintptr(unsafe.Pointer(&mi)))
				if r != 0 && windows.UTF16ToString(mi.SzDevice[:]) == enumTargetGdi {
					enumFound = hMonitor
					return 0
				}
				return 1
			}
			enumResults = append(enumResults, hMonitor)
			return 1
		})
	})
	return enumCB
}

func EnumerateMonitors(disableHighLevel, disableHdr, softwareFallback bool) []MonitorState {
	return EnumerateMonitorsWithOptions(EnumerateOptions{
		DisableHighLevel: disableHighLevel,
		DisableHdr:       disableHdr,
		SoftwareFallback: softwareFallback,
	})
}

func EnumerateMonitorsWithOptions(opts EnumerateOptions) []MonitorState {
	cb := getEnumMonitorCallback()
	enumMu.Lock()
	enumTargetGdi = ""
	enumResults = nil
	_, _, _ = procEnumDisplayMonitors.Call(0, 0, cb, 0)
	hmons := append([]uintptr(nil), enumResults...)
	enumResults = nil
	enumMu.Unlock()

	var targetsByGdi map[string]displayTargetInfo
	if !opts.DisableWin32 {
		targetsByGdi = queryDisplayTargetsByGdi()
	}

	type candidate struct {
		hmon     uintptr
		gdiName  string
		name     string
		id       string
		target   displayTargetInfo
		hasTgt   bool
	}
	var cands []candidate
	seenIDs := make(map[string]int, len(hmons))
	for idx, hmon := range hmons {
		var mi monitorInfoExW
		mi.CbSize = uint32(unsafe.Sizeof(mi))
		r, _, _ := procGetMonitorInfoW.Call(hmon, uintptr(unsafe.Pointer(&mi)))
		if r == 0 {
			continue
		}
		gdiName := windows.UTF16ToString(mi.SzDevice[:])
		devName, devID := queryDisplayDevice(gdiName)
		if devName == "" {
			devName = fmt.Sprintf("Display %d", idx+1)
		}
		id := devID
		if id == "" {
			id = gdiName
		}
		if cnt := seenIDs[id]; cnt > 0 {
			id = fmt.Sprintf("%s#%s", id, gdiName)
		}
		seenIDs[id]++
		tgt, hasTgt := targetsByGdi[gdiName]
		cands = append(cands, candidate{
			hmon:    hmon,
			gdiName: gdiName,
			name:    devName,
			id:      id,
			target:  tgt,
			hasTgt:  hasTgt,
		})
	}

	hasInternalTarget := false
	for _, c := range cands {
		if c.hasTgt && c.target.internal {
			hasInternalTarget = true
			break
		}
	}

	var out []MonitorState
	internalClaimed := false
	for _, c := range cands {
		st := MonitorState{
			ID:              c.id,
			GdiName:         c.gdiName,
			Name:            c.name,
			Brightness:      100,
			MaxValue:        100,
			SoftwareGamma:   100,
			TargetAdapterID: c.target.adapterID,
			TargetID:        c.target.targetID,
		}

		if !opts.DisableHdr && c.hasTgt {
			hdrOn, sdrSup, sdrPct := queryHDRForTarget(c.target.adapterID, c.target.targetID)
			st.HdrEnabled = hdrOn
			st.SdrWhiteSupported = sdrSup
			st.SdrWhiteLevel = sdrPct
		}

		if ddcState, ok := probeDDC(c.hmon, &st, opts.DisableHighLevel, opts.CheckVcpWaitMs); ok {
			st = ddcState
		} else if !opts.DisableWmi && !internalClaimed && (!hasInternalTarget || (c.hasTgt && c.target.internal)) {
			if wmiB, ok := probeInternalBrightness(); ok {
				internalClaimed = true
				st.Backend = BackendWMI
				st.Brightness = wmiB
				st.MaxValue = 100
			} else if opts.SoftwareFallback {
				st.Backend = BackendSoftware
			} else {
				continue
			}
		} else if opts.SoftwareFallback {
			st.Backend = BackendSoftware
		} else {
			continue
		}

		out = append(out, st)
	}
	return out
}

func queryDisplayDevice(gdiName string) (name, id string) {
	gdiPtr, _ := windows.UTF16PtrFromString(gdiName)
	var dd displayDeviceW
	dd.Cb = uint32(unsafe.Sizeof(dd))
	// EDD_GET_DEVICE_INTERFACE_NAME = 0x1
	r, _, _ := procEnumDisplayDevicesW.Call(uintptr(unsafe.Pointer(gdiPtr)), 0, uintptr(unsafe.Pointer(&dd)), 1)
	if r != 0 {
		name = strings.TrimSpace(windows.UTF16ToString(dd.DeviceString[:]))
		id = strings.TrimSpace(windows.UTF16ToString(dd.DeviceID[:]))
	}
	if name == "" || strings.EqualFold(name, "Generic PnP Monitor") {
		var dd2 displayDeviceW
		dd2.Cb = uint32(unsafe.Sizeof(dd2))
		r2, _, _ := procEnumDisplayDevicesW.Call(uintptr(unsafe.Pointer(gdiPtr)), 0, uintptr(unsafe.Pointer(&dd2)), 0)
		if r2 != 0 {
			if n2 := strings.TrimSpace(windows.UTF16ToString(dd2.DeviceString[:])); n2 != "" {
				name = n2
			}
			if id == "" {
				id = strings.TrimSpace(windows.UTF16ToString(dd2.DeviceID[:]))
			}
		}
	}
	return name, id
}

func withPhysicalMonitor(hmon uintptr, fn func(h windows.Handle, desc string)) bool {
	return withPhysicalMonitors(hmon, func(handles []windows.Handle, desc string) {
		if len(handles) > 0 {
			fn(handles[0], desc)
		}
	})
}

func withPhysicalMonitors(hmon uintptr, fn func(handles []windows.Handle, desc string)) bool {
	var count uint32
	r, _, _ := procGetNumPhysMonitors.Call(hmon, uintptr(unsafe.Pointer(&count)))
	if r == 0 || count == 0 {
		return false
	}
	pms := make([]physicalMonitor, count)
	r2, _, _ := procGetPhysMonitors.Call(hmon, uintptr(count), uintptr(unsafe.Pointer(&pms[0])))
	if r2 == 0 {
		return false
	}
	defer procDestroyPhysMonitors.Call(uintptr(count), uintptr(unsafe.Pointer(&pms[0])))
	handles := make([]windows.Handle, len(pms))
	for i := range pms {
		handles[i] = pms[i].Handle
	}
	desc := strings.TrimSpace(windows.UTF16ToString(pms[0].Description[:]))
	fn(handles, desc)
	return true
}

func findHMonitorByGdi(gdiName string) uintptr {
	cb := getEnumMonitorCallback()
	enumMu.Lock()
	enumTargetGdi = gdiName
	enumFound = 0
	_, _, _ = procEnumDisplayMonitors.Call(0, 0, cb, 0)
	found := enumFound
	enumTargetGdi = ""
	enumFound = 0
	enumMu.Unlock()
	return found
}

func probeDDC(hmon uintptr, base *MonitorState, disableHighLevel bool, checkWaitMs int) (MonitorState, bool) {
	st := *base
	var ok bool
	withPhysicalMonitor(hmon, func(h windows.Handle, desc string) {
		if desc != "" && (st.Name == "" || strings.HasPrefix(st.Name, "Display ") || strings.EqualFold(st.Name, "Generic PnP Monitor")) {
			st.Name = desc
		}

		// Try High-Level brightness first unless disabled
		if !disableHighLevel {
			var minV, curV, maxV uint32
			r, _, _ := procGetMonitorBrightness.Call(uintptr(h), uintptr(unsafe.Pointer(&minV)), uintptr(unsafe.Pointer(&curV)), uintptr(unsafe.Pointer(&maxV)))
			if r != 0 && maxV > minV {
				st.Backend = BackendDDC
				st.MinValue = minV
				st.MaxValue = maxV
				st.Brightness = scalePercentUint32(curV, minV, maxV)
				ok = true
			}
		}

		// Fallback to Low-Level VCP 0x10
		if !ok {
			if curV, maxV, vOk := getVCP(h, ddc.VcpBrightness); vOk && maxV > 0 {
				st.Backend = BackendDDC
				st.MinValue = 0
				st.MaxValue = maxV
				st.Brightness = scalePercentUint32(curV, 0, maxV)
				ok = true
			} else if checkWaitMs > 0 {
				wait := checkWaitMs
				if wait > 500 {
					wait = 500
				}
				time.Sleep(time.Duration(wait) * time.Millisecond)
				if curV, maxV, vOk := getVCP(h, ddc.VcpBrightness); vOk && maxV > 0 {
					st.Backend = BackendDDC
					st.MinValue = 0
					st.MaxValue = maxV
					st.Brightness = scalePercentUint32(curV, 0, maxV)
					ok = true
				}
			}
		}

		if !ok {
			return
		}

		// Capabilities string
		var capLen uint32
		if r, _, _ := procGetCapStringLen.Call(uintptr(h), uintptr(unsafe.Pointer(&capLen))); r != 0 && capLen > 1 && capLen < 8192 {
			buf := make([]byte, capLen)
			if r2, _, _ := procCapRequest.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(capLen)); r2 != 0 {
				raw := strings.TrimRight(string(buf), "\x00")
				st.CapabilitiesRaw = raw
				st.Caps = ddc.ParseCapabilities(raw)
				if st.Caps.Model != "" && strings.HasPrefix(st.Name, "Display ") {
					st.Name = st.Caps.Model
				}
				st.InputSources = st.Caps.Values[ddc.VcpInputSource]
				st.SupportedD6 = st.Caps.Values[ddc.VcpPowerMode]
			}
		}

		if cur, maxV, cOk := getVCP(h, ddc.VcpContrast); cOk && maxV > 0 {
			st.HasContrast = true
			st.Contrast = scalePercentUint32(cur, 0, maxV)
		}
		if cur, maxV, vOk := getVCP(h, ddc.VcpVolume); vOk && maxV > 0 {
			st.HasVolume = true
			st.VolumeMax = maxV
			st.Volume = scalePercentUint32(cur, 0, maxV)
		}
		if cur, _, iOk := getVCP(h, ddc.VcpInputSource); iOk {
			st.InputSource = uint8(cur)
		}
	})
	return st, ok
}

func scalePercentUint32(cur, minV, maxV uint32) int {
	if maxV <= minV {
		return 0
	}
	if cur <= minV {
		return 0
	}
	if cur >= maxV {
		return 100
	}
	pct := int((cur - minV) * 100 / (maxV - minV))
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

func getVCP(h windows.Handle, code uint8) (cur, maxV uint32, ok bool) {
	var vcpType uint32
	r, _, _ := procGetVCPFeature.Call(
		uintptr(h),
		uintptr(code),
		uintptr(unsafe.Pointer(&vcpType)),
		uintptr(unsafe.Pointer(&cur)),
		uintptr(unsafe.Pointer(&maxV)),
	)
	return cur, maxV, r != 0
}

func SetMonitorBrightness(m *MonitorState, val int, disableHighLevel bool) bool {
	if val < 0 {
		val = 0
	} else if val > 100 {
		val = 100
	}
	m.Brightness = val

	switch m.Backend {
	case BackendWMI:
		return setInternalBrightness(val)
	case BackendSoftware:
		m.SoftwareGamma = val
		return SetSoftwareBrightness(m.GdiName, val)
	case BackendDDC:
		hmon := findHMonitorByGdi(m.GdiName)
		if hmon == 0 {
			return false
		}
		var success bool
		withPhysicalMonitors(hmon, func(handles []windows.Handle, _ string) {
			span := m.MaxValue - m.MinValue
			if span == 0 {
				span = 100
			}
			raw := m.MinValue + uint32(val)*span/100
			for _, h := range handles {
				applied := false
				if !disableHighLevel {
					if r, _, _ := procSetMonitorBrightness.Call(uintptr(h), uintptr(raw)); r != 0 {
						applied = true
					}
				}
				if !applied {
					if r, _, _ := procSetVCPFeature.Call(uintptr(h), uintptr(ddc.VcpBrightness), uintptr(raw)); r != 0 {
						applied = true
					}
				}
				if applied {
					success = true
				}
			}
		})
		return success
	}
	return false
}

func SetMonitorVCP(m *MonitorState, code uint8, val uint32) bool {
	hmon := findHMonitorByGdi(m.GdiName)
	if hmon == 0 {
		return false
	}
	var success bool
	withPhysicalMonitors(hmon, func(handles []windows.Handle, _ string) {
		for _, h := range handles {
			r, _, _ := procSetVCPFeature.Call(uintptr(h), uintptr(code), uintptr(val))
			if r != 0 {
				success = true
			}
		}
	})
	return success
}

func SetSoftwareBrightness(gdiName string, brightness int) bool {
	devPtr, _ := windows.UTF16PtrFromString(gdiName)
	dispPtr, _ := windows.UTF16PtrFromString("DISPLAY")
	hdc, _, _ := procCreateDCW.Call(uintptr(unsafe.Pointer(dispPtr)), uintptr(unsafe.Pointer(devPtr)), 0, 0)
	if hdc == 0 {
		return false
	}
	defer procDeleteDC.Call(hdc)
	factor := gamma.ScaleFactor(brightness, 0.15)
	ramp := gamma.BuildRamp(factor)
	r, _, _ := procSetDeviceGammaRamp.Call(hdc, uintptr(unsafe.Pointer(&ramp[0][0])))
	return r != 0
}

func TurnOffWindowsDisplays() {
	const (
		hwndBroadcast  = 0xffff
		wmSysCommand   = 0x0112
		scMonitorPower = 0xF170
	)
	_, _, _ = procPostMessageW.Call(hwndBroadcast, wmSysCommand, scMonitorPower, 2)
}

func WakeWindowsDisplays() {
	const (
		hwndBroadcast  = 0xffff
		wmSysCommand   = 0x0112
		scMonitorPower = 0xF170
	)
	_, _, _ = procPostMessageW.Call(hwndBroadcast, wmSysCommand, scMonitorPower, ^uintptr(0)) // -1
}

func openLCDHandle(access uint32) (windows.Handle, bool) {
	p, _ := windows.UTF16PtrFromString(`\\.\LCD`)
	h, err := windows.CreateFile(p, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return 0, false
	}
	return h, true
}

func probeInternalBrightness() (int, bool) {
	h, ok := openLCDHandle(windows.GENERIC_READ | windows.GENERIC_WRITE)
	if !ok {
		h, ok = openLCDHandle(windows.GENERIC_READ)
	}
	if ok {
		var db displayBrightness
		var ret uint32
		err := windows.DeviceIoControl(
			h,
			ioctlVideoQueryDisplayBrightness,
			nil, 0,
			(*byte)(unsafe.Pointer(&db)),
			uint32(unsafe.Sizeof(db)),
			&ret,
			nil,
		)
		_ = windows.CloseHandle(h)
		if err == nil && ret >= 3 {
			if db.Policy == 2 {
				return int(db.DC), true
			}
			return int(db.AC), true
		}
	}
	return probeWMIBrightness()
}

func setInternalBrightness(val int) bool {
	if val < 0 {
		val = 0
	} else if val > 100 {
		val = 100
	}
	h, ok := openLCDHandle(windows.GENERIC_READ | windows.GENERIC_WRITE)
	if !ok {
		h, ok = openLCDHandle(windows.GENERIC_WRITE)
	}
	if ok {
		db := displayBrightness{Policy: 3, AC: byte(val), DC: byte(val)}
		var ret uint32
		err := windows.DeviceIoControl(
			h,
			ioctlVideoSetDisplayBrightness,
			(*byte)(unsafe.Pointer(&db)),
			uint32(unsafe.Sizeof(db)),
			nil, 0,
			&ret,
			nil,
		)
		_ = windows.CloseHandle(h)
		if err == nil {
			return true
		}
	}
	return setWMIBrightness(val)
}

func probeWMIBrightness() (int, bool) {
	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command",
		"(Get-CimInstance -Namespace root/WMI -ClassName WmiMonitorBrightness -ErrorAction SilentlyContinue | Select-Object -First 1).CurrentBrightness")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return 0, false
	}
	s := strings.TrimSpace(string(out))
	if s == "" {
		return 0, false
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return v, true
}

func setWMIBrightness(val int) bool {
	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command",
		fmt.Sprintf("Get-CimInstance -Namespace root/WMI -ClassName WmiMonitorBrightnessMethods -ErrorAction SilentlyContinue | Select-Object -First 1 | Invoke-CimMethod -MethodName WmiSetBrightness -Arguments @{Timeout=[uint32]1; Brightness=[byte]%d} | Out-Null", val))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run() == nil
}

func SetAutoStart(enabled bool) error {
	return SetAutoStartWithPriority(enabled, false)
}

func SetAutoStartWithPriority(enabled, highPriority bool) error {
	// Always clear scheduled task first if disabling or switching back to normal Run key
	if !enabled || !highPriority {
		delCmd := exec.Command("schtasks", "/Delete", "/TN", "GoTwinkleTray", "/F")
		delCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		_ = delCmd.Run()
	}

	k, _, kErr := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if kErr == nil {
		defer k.Close()
	}

	if !enabled {
		if kErr == nil {
			err := k.DeleteValue("GoTwinkleTray")
			if err == registry.ErrNotExist {
				return nil
			}
			return err
		}
		return nil
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}

	if highPriority {
		if kErr == nil {
			_ = k.DeleteValue("GoTwinkleTray")
		}
		tr := fmt.Sprintf(`"%s" --tray`, exe)
		cmd := exec.Command("schtasks", "/Create", "/TN", "GoTwinkleTray", "/TR", tr, "/SC", "ONLOGON", "/RL", "HIGHEST", "/F")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Run(); err == nil {
			return nil
		}
		// Fallback to HKCU Run if schtasks failed (e.g. non-elevated user)
	}

	if kErr != nil {
		return kErr
	}
	return k.SetStringValue("GoTwinkleTray", fmt.Sprintf(`"%s" --tray`, exe))
}

func IsLockScreenActive() bool {
	const desktopSwitchDesktop = 0x0100
	const uoiName = 2
	hDesk, _, _ := procOpenInputDesktop.Call(0, 0, desktopSwitchDesktop)
	if hDesk == 0 {
		return true
	}
	defer procCloseDesktop.Call(hDesk)
	var buf [64]uint16
	var needed uint32
	r, _, _ := procGetUserObjectInformationW.Call(hDesk, uoiName, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)*2), uintptr(unsafe.Pointer(&needed)))
	if r == 0 {
		return false
	}
	name := windows.UTF16ToString(buf[:])
	return strings.EqualFold(name, "Winlogon")
}

func ForegroundProcessName() string {
	fg, _, _ := procGetForegroundWindow.Call()
	if fg == 0 {
		return ""
	}
	var pid uint32
	_, _, _ = procGetWindowThreadProcessId.Call(fg, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return ""
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	var buf [260]uint16
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil {
		return ""
	}
	return filepath.Base(windows.UTF16ToString(buf[:size]))
}

var (
	mediaCacheMu   sync.Mutex
	mediaCachedAt  time.Time
	mediaCachedVal bool
)

func IsMediaPlaying() bool {
	mediaCacheMu.Lock()
	if !mediaCachedAt.IsZero() && time.Since(mediaCachedAt) < 30*time.Second {
		val := mediaCachedVal
		mediaCacheMu.Unlock()
		return val
	}
	mediaCacheMu.Unlock()

	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command",
		"Add-Type -AssemblyName System.Runtime.WindowsRuntime; $t=[Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager,Windows.Media.Control,ContentType=WindowsRuntime]::RequestAsync().GetAwaiter().GetResult(); $s=$t.GetCurrentSession(); if($s -and $s.GetPlaybackInfo().PlaybackStatus -eq 'Playing'){'1'}")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	playing := err == nil && strings.TrimSpace(string(out)) == "1"

	mediaCacheMu.Lock()
	mediaCachedAt = time.Now()
	mediaCachedVal = playing
	mediaCacheMu.Unlock()
	return playing
}

func OpenFolderInExplorer(dir string) {
	if dir == "" {
		return
	}
	cmd := exec.Command("explorer.exe", dir)
	_ = cmd.Start()
}

func ToggleNightLight() bool {
	const path = `Software\Microsoft\Windows\CurrentVersion\CloudStore\Store\DefaultAccount\Current\default$windows.data.bluelightreduction.bluelightreductionstate\windows.data.bluelightreduction.bluelightreductionstate`
	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	data, _, err := k.GetBinaryValue("Data")
	if err != nil {
		return false
	}
	next, newState, ok := ToggleNightLightBlob(data)
	if !ok {
		return false
	}
	if err := k.SetBinaryValue("Data", next); err != nil {
		return false
	}
	return newState
}

func IdleDurationSeconds() int {
	var lii lastInputInfo
	lii.CbSize = uint32(unsafe.Sizeof(lii))
	r, _, _ := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&lii)))
	if r == 0 {
		return 0
	}
	ticks, _, _ := procGetTickCount.Call()
	diff := uint32(ticks) - lii.DwTime
	return int(diff / 1000)
}

func IsFullscreenActive() bool {
	fg, _, _ := procGetForegroundWindow.Call()
	if fg == 0 {
		return false
	}
	desktop, _, _ := procGetDesktopWindow.Call()
	shell, _, _ := procGetShellWindow.Call()
	if fg == desktop || fg == shell {
		return false
	}
	var clsBuf [64]uint16
	if n, _, _ := procGetClassNameW.Call(fg, uintptr(unsafe.Pointer(&clsBuf[0])), uintptr(len(clsBuf))); n > 0 {
		cls := windows.UTF16ToString(clsBuf[:n])
		if cls == "Progman" || cls == "WorkerW" || cls == "Shell_TrayWnd" {
			return false
		}
	}
	var wr rect
	if r, _, _ := procGetWindowRect.Call(fg, uintptr(unsafe.Pointer(&wr))); r == 0 {
		return false
	}
	hmon, _, _ := procMonitorFromWindow.Call(fg, 2) // MONITOR_DEFAULTTONEAREST
	if hmon == 0 {
		return false
	}
	var mi monitorInfoExW
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if r, _, _ := procGetMonitorInfoW.Call(hmon, uintptr(unsafe.Pointer(&mi))); r == 0 {
		return false
	}
	return wr.Left <= mi.RcMonitor.Left && wr.Top <= mi.RcMonitor.Top &&
		wr.Right >= mi.RcMonitor.Right && wr.Bottom >= mi.RcMonitor.Bottom
}
