//go:build windows

package winapi

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procGetDisplayConfigBufferSizes = user32.NewProc("GetDisplayConfigBufferSizes")
	procQueryDisplayConfig          = user32.NewProc("QueryDisplayConfig")
	procDisplayConfigGetDeviceInfo  = user32.NewProc("DisplayConfigGetDeviceInfo")
	procDisplayConfigSetDeviceInfo  = user32.NewProc("DisplayConfigSetDeviceInfo")
)

const (
	qdcOnlyActivePaths                = 2
	errorInsufficientBuffer           = 122
	dcGetSourceName             int32 = 1
	dcGetAdvancedColorInfo      int32 = 9
	dcGetSdrWhiteLevel          int32 = 11
	dcGetAdvancedColorInfo2     int32 = 15
	dcSetSdrWhiteLevel          int32 = -18
	dcColorModeHDR                    = 2
	outputTechInternal                = 0x80000000
	outputTechDPEmbedded              = 11
	outputTechUDIEmbedded             = 13
)

type luid struct {
	LowPart  uint32
	HighPart int32
}

type displayConfigDeviceInfoHeader struct {
	Type      int32
	Size      uint32
	AdapterID luid
	ID        uint32
}

type displayConfigRational struct {
	Numerator   uint32
	Denominator uint32
}

type displayConfigPathSourceInfo struct {
	AdapterID   luid
	ID          uint32
	ModeInfoIdx uint32
	StatusFlags uint32
}

type displayConfigPathTargetInfo struct {
	AdapterID        luid
	ID               uint32
	ModeInfoIdx      uint32
	OutputTechnology uint32
	Rotation         uint32
	Scaling          uint32
	RefreshRate      displayConfigRational
	ScanLineOrdering uint32
	TargetAvailable  int32
	StatusFlags      uint32
}

type displayConfigPathInfo struct {
	SourceInfo displayConfigPathSourceInfo
	TargetInfo displayConfigPathTargetInfo
	Flags      uint32
}

type displayConfigModeInfo struct {
	InfoType  uint32
	ID        uint32
	AdapterID luid
	Payload   [48]byte
}

type displayConfigSourceDeviceName struct {
	Header            displayConfigDeviceInfoHeader
	ViewGdiDeviceName [32]uint16
}

type displayConfigGetAdvancedColorInfo struct {
	Header              displayConfigDeviceInfoHeader
	Value               uint32
	ColorEncoding       uint32
	BitsPerColorChannel uint32
}

type displayConfigGetAdvancedColorInfo2 struct {
	Header              displayConfigDeviceInfoHeader
	Value               uint32
	ColorEncoding       uint32
	BitsPerColorChannel uint32
	ActiveColorMode     uint32
}

type displayConfigSdrWhiteLevel struct {
	Header        displayConfigDeviceInfoHeader
	SDRWhiteLevel uint32
}

type displayConfigSetSdrWhiteLevel struct {
	Header        displayConfigDeviceInfoHeader
	SDRWhiteLevel uint32
	FinalValue    byte
	Pad           [3]byte
}

// Compile-time Windows DisplayConfig ABI layout assertions.
var (
	_ [8]byte  = [unsafe.Sizeof(luid{})]byte{}
	_ [20]byte = [unsafe.Sizeof(displayConfigDeviceInfoHeader{})]byte{}
	_ [84]byte = [unsafe.Sizeof(displayConfigSourceDeviceName{})]byte{}
	_ [20]byte = [unsafe.Sizeof(displayConfigPathSourceInfo{})]byte{}
	_ [48]byte = [unsafe.Sizeof(displayConfigPathTargetInfo{})]byte{}
	_ [72]byte = [unsafe.Sizeof(displayConfigPathInfo{})]byte{}
	_ [64]byte = [unsafe.Sizeof(displayConfigModeInfo{})]byte{}
	_ [32]byte = [unsafe.Sizeof(displayConfigGetAdvancedColorInfo{})]byte{}
	_ [36]byte = [unsafe.Sizeof(displayConfigGetAdvancedColorInfo2{})]byte{}
	_ [24]byte = [unsafe.Sizeof(displayConfigSdrWhiteLevel{})]byte{}
	_ [28]byte = [unsafe.Sizeof(displayConfigSetSdrWhiteLevel{})]byte{}
)

type displayTargetInfo struct {
	adapterID uint64
	targetID  uint32
	internal  bool
}

func luidToU64(id luid) uint64 {
	return (uint64(uint32(id.HighPart)) << 32) | uint64(id.LowPart)
}

func u64ToLuid(v uint64) luid {
	return luid{
		LowPart:  uint32(v),
		HighPart: int32(v >> 32),
	}
}

func queryDisplayTargetsByGdi() map[string]displayTargetInfo {
	out := make(map[string]displayTargetInfo)
	for attempt := 0; attempt < 5; attempt++ {
		var pathCount, modeCount uint32
		r, _, _ := procGetDisplayConfigBufferSizes.Call(
			qdcOnlyActivePaths,
			uintptr(unsafe.Pointer(&pathCount)),
			uintptr(unsafe.Pointer(&modeCount)),
		)
		if r != 0 || pathCount == 0 {
			return out
		}
		paths := make([]displayConfigPathInfo, pathCount)
		modes := make([]displayConfigModeInfo, modeCount)
		if modeCount == 0 {
			modes = make([]displayConfigModeInfo, 1)
		}
		r2, _, _ := procQueryDisplayConfig.Call(
			qdcOnlyActivePaths,
			uintptr(unsafe.Pointer(&pathCount)),
			uintptr(unsafe.Pointer(&paths[0])),
			uintptr(unsafe.Pointer(&modeCount)),
			uintptr(unsafe.Pointer(&modes[0])),
			0,
		)
		if r2 == errorInsufficientBuffer {
			continue
		}
		if r2 != 0 {
			return out
		}
		paths = paths[:pathCount]
		for _, p := range paths {
			var srcName displayConfigSourceDeviceName
			srcName.Header = displayConfigDeviceInfoHeader{
				Type:      dcGetSourceName,
				Size:      uint32(unsafe.Sizeof(srcName)),
				AdapterID: p.SourceInfo.AdapterID,
				ID:        p.SourceInfo.ID,
			}
			r3, _, _ := procDisplayConfigGetDeviceInfo.Call(uintptr(unsafe.Pointer(&srcName.Header)))
			if r3 != 0 {
				continue
			}
			gdi := strings.TrimSpace(windows.UTF16ToString(srcName.ViewGdiDeviceName[:]))
			if gdi == "" {
				continue
			}
			tech := p.TargetInfo.OutputTechnology
			isInternal := tech == outputTechInternal || tech == outputTechDPEmbedded || tech == outputTechUDIEmbedded
			if _, exists := out[gdi]; !exists {
				out[gdi] = displayTargetInfo{
					adapterID: luidToU64(p.TargetInfo.AdapterID),
					targetID:  p.TargetInfo.ID,
					internal:  isInternal,
				}
			}
		}
		return out
	}
	return out
}

func queryHDRForTarget(adapterID uint64, targetID uint32) (hdrEnabled bool, sdrSupported bool, sdrPercent int) {
	if adapterID == 0 {
		return false, false, 0
	}
	id := u64ToLuid(adapterID)
	var supported, canSdrRead bool

	info2 := displayConfigGetAdvancedColorInfo2{
		Header: displayConfigDeviceInfoHeader{
			Type:      dcGetAdvancedColorInfo2,
			Size:      uint32(unsafe.Sizeof(displayConfigGetAdvancedColorInfo2{})),
			AdapterID: id,
			ID:        targetID,
		},
	}
	if r, _, _ := procDisplayConfigGetDeviceInfo.Call(uintptr(unsafe.Pointer(&info2.Header))); r == 0 {
		supported = (info2.Value & (1 << 4)) != 0
		hdrEnabled = info2.ActiveColorMode == dcColorModeHDR
		wcgOrAdv := (info2.Value & (1 << 1)) != 0
		canSdrRead = hdrEnabled || supported || wcgOrAdv
	} else {
		info := displayConfigGetAdvancedColorInfo{
			Header: displayConfigDeviceInfoHeader{
				Type:      dcGetAdvancedColorInfo,
				Size:      uint32(unsafe.Sizeof(displayConfigGetAdvancedColorInfo{})),
				AdapterID: id,
				ID:        targetID,
			},
		}
		if r2, _, _ := procDisplayConfigGetDeviceInfo.Call(uintptr(unsafe.Pointer(&info.Header))); r2 != 0 {
			return false, false, 0
		}
		advEnabled := (info.Value & (1 << 1)) != 0
		wideEnforced := (info.Value & (1 << 2)) != 0
		hdrEnabled = advEnabled && !wideEnforced
		supported = (info.Value & 1) != 0
		canSdrRead = hdrEnabled || supported
	}

	if canSdrRead {
		sdrInfo := displayConfigSdrWhiteLevel{
			Header: displayConfigDeviceInfoHeader{
				Type:      dcGetSdrWhiteLevel,
				Size:      uint32(unsafe.Sizeof(displayConfigSdrWhiteLevel{})),
				AdapterID: id,
				ID:        targetID,
			},
		}
		if r, _, _ := procDisplayConfigGetDeviceInfo.Call(uintptr(unsafe.Pointer(&sdrInfo.Header))); r == 0 && sdrInfo.SDRWhiteLevel >= 1000 {
			return hdrEnabled, true, SdrRawToPercent(sdrInfo.SDRWhiteLevel)
		} else if hdrEnabled || supported {
			return hdrEnabled, true, 50
		}
	}
	return hdrEnabled, false, 0
}

func SetSDRWhiteLevel(m *MonitorState, val int) bool {
	if m == nil || m.TargetAdapterID == 0 {
		return false
	}
	pkt := displayConfigSetSdrWhiteLevel{
		Header: displayConfigDeviceInfoHeader{
			Type:      dcSetSdrWhiteLevel,
			Size:      uint32(unsafe.Sizeof(displayConfigSetSdrWhiteLevel{})),
			AdapterID: u64ToLuid(m.TargetAdapterID),
			ID:        m.TargetID,
		},
		SDRWhiteLevel: SdrPercentToRaw(val),
		FinalValue:    1,
	}
	r, _, _ := procDisplayConfigSetDeviceInfo.Call(uintptr(unsafe.Pointer(&pkt.Header)))
	return r == 0
}
