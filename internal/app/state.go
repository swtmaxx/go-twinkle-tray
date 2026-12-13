package app

import (
	"context"
	"fmt"
	"log"
	"math"
	"net"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-twinkle-tray/internal/config"
	"go-twinkle-tray/internal/ddc"
	"go-twinkle-tray/internal/gamma"
	"go-twinkle-tray/internal/i18n"
	"go-twinkle-tray/internal/ipc"
	"go-twinkle-tray/internal/udp"
	"go-twinkle-tray/internal/updater"
	"go-twinkle-tray/internal/winapi"
)

// MonitorSignals holds fine-grained reactive signals per monitor so dragging sliders
// or changing input source never destroys or rebuilds the enclosing card.
type MonitorSignals struct {
	Brightness  *ui.Signal[float64]
	Contrast    *ui.Signal[float64]
	Volume      *ui.Signal[float64]
	SdrWhite    *ui.Signal[float64]
	InputSource *ui.Signal[uint8]
	Expanded    *ui.Signal[bool]
}

type App struct {
	Cfg      *config.Config
	IconPNG  []byte
	LightPNG []byte
	DarkPNG  []byte

	ThemeName   *ui.Signal[string]
	LangName    *ui.Signal[string]
	SysDarkRev  *ui.Signal[int]
	ActiveTab   *ui.Signal[int]
	MonitorsRev *ui.Signal[int]
	ProfilesRev *ui.Signal[int]
	RulesRev           *ui.Signal[int]
	HotkeysRev         *ui.Signal[int]
	LinkLevels         *ui.Signal[bool]

	monsMu      sync.RWMutex
	mons        []winapi.MonitorState
	monSigs     map[string]*MonitorSignals
	hwMu        sync.Mutex
	hwPending   map[string]*time.Timer
	hwPendingFn map[string]func()
	hwSerialMu  sync.Mutex
	hwSerial    map[string]*sync.Mutex
	refreshGen  atomic.Uint64

	// Reactive settings signals
	PanelMaterial      *ui.Signal[string]
	UseNativeAnimation *ui.Signal[bool]
	TaskbarGap         *ui.Signal[string]
	OverrideTaskbarPos *ui.Signal[bool]
	RestoreFromConfig  *ui.Signal[bool]
	AutoStart          *ui.Signal[bool]
	AutoStartHighPrio  *ui.Signal[bool]
	OsdEnabled         *ui.Signal[bool]
	KillWhenIdle       *ui.Signal[bool]
	KillWhenIdleMin    *ui.Signal[string]
	Logging            *ui.Signal[bool]
	ShowConsole        *ui.Signal[bool]
	DisableMouseEvents *ui.Signal[bool]
	TurnOffMode        *ui.Signal[config.TurnOffMode]
	DdcPowerOffValue   *ui.Signal[uint32]
	BlockInput         *ui.Signal[bool]
	BlockInputMode     *ui.Signal[config.InputBlockMode]
	SoftwareFallback   *ui.Signal[bool]
	DisableHighLevel   *ui.Signal[bool]
	DisableHdr         *ui.Signal[bool]
	DisableWmi         *ui.Signal[bool]
	DisableWin32       *ui.Signal[bool]
	DisableAppleStudio *ui.Signal[bool]
	DisableThrottling  *ui.Signal[bool]
	DisableAutoRefresh *ui.Signal[bool]
	DisableAutoApply   *ui.Signal[bool]
	DisableOnLock      *ui.Signal[bool]
	CheckVcpWaitMs     *ui.Signal[string]
	HwRestoreSec       *ui.Signal[string]
	WakeRestoreSec     *ui.Signal[string]
	RestartOnWake      *ui.Signal[bool]
	HotkeysEnabled     *ui.Signal[bool]
	HotkeysBreakLinked *ui.Signal[bool]
	HotkeyStep         *ui.Signal[string]
	HotkeyInc          *ui.Signal[string]
	HotkeyDec          *ui.Signal[string]
	HotkeyOff          *ui.Signal[string]
	ScrollEnabled      *ui.Signal[bool]
	ScrollStep         *ui.Signal[string]
	FlyoutScrollStep   *ui.Signal[string]
	InvertScroll       *ui.Signal[bool]
	AutoEnabled        *ui.Signal[bool]
	SunLat             *ui.Signal[string]
	SunLon             *ui.Signal[string]
	IdleEnabled        *ui.Signal[bool]
	IdleFullscreenSkip *ui.Signal[bool]
	IdleMediaSkip      *ui.Signal[bool]
	IdleMinutes        *ui.Signal[string]
	IdlePercent        *ui.Signal[string]
	IdleRestoreSec     *ui.Signal[string]
	LightSensorEnabled *ui.Signal[bool]
	UdpEnabled         *ui.Signal[bool]
	UdpPort            *ui.Signal[string]
	UdpRemote          *ui.Signal[bool]
	UdpKey             *ui.Signal[string]
	UserSkipReapply    *ui.Signal[string]

	// OSD state
	OsdLabel    *ui.Signal[string]
	OsdValue    *ui.Signal[int]
	OsdIsUnlock *ui.Signal[bool]

	postMu         sync.Mutex
	flyoutWin      *mygo.Window
	settingsWin    *mygo.Window
	osdWin         *mygo.Window
	tray           *mygo.Tray
	osdTimer       *time.Timer
	osdGen         uint64
	blocker        winapi.InputBlocker
	blockedAt      time.Time
	turnOffPending   bool
	turnOffGen       uint64
	quitting         bool
	hotkeyPaused     bool
	powerTimer       *time.Timer
	hotkeys        winapi.HotkeyManager
	powerWatcher   winapi.PowerWatcher
	trayScrollMu   sync.Mutex
	trayScroll     winapi.TrayScrollWatcher
	ipcMu          sync.Mutex
	ipcServer      ipc.Server
	nextProfileIdx int
	udpMu          sync.Mutex
	udpConn        *net.UDPConn
	idleMu         sync.Mutex
	idleDimmed     bool
	idleSnapshot   map[string]int
	saveMu         sync.Mutex
	saveTimer      *time.Timer
	saveDirty      bool
	tipMu          sync.Mutex
	tipTimer       *time.Timer
	quitCh         chan struct{}
	quitOnce       sync.Once

	UpdateState     *ui.Signal[string]
	UpdateLatestVer *ui.Signal[string]
	UpdateHTMLURL   *ui.Signal[string]
	UpdateAssetURL  *ui.Signal[string]
	UpdateAssetName *ui.Signal[string]
	UpdateError     *ui.Signal[string]
	updateMu        sync.Mutex
	updateBusy      bool
}

func NewApp(cfg *config.Config, iconPNG, lightPNG, darkPNG []byte) *App {
	snap := cfg.Snapshot()
	i18n.SetLanguage(snap.Language)

	return &App{
		Cfg:               cfg,
		IconPNG:           iconPNG,
		LightPNG:          lightPNG,
		DarkPNG:           darkPNG,
		ThemeName:         ui.NewSignal(snap.Theme),
		LangName:          ui.NewSignal(snap.Language),
		SysDarkRev:        ui.NewSignal(0),
		ActiveTab:         ui.NewSignal(0),
		MonitorsRev:       ui.NewSignal(0),
		ProfilesRev:       ui.NewSignal(0),
		RulesRev:           ui.NewSignal(0),
		HotkeysRev:         ui.NewSignal(0),
		LinkLevels:         ui.NewSignal(snap.LinkLevels),
		monSigs:           map[string]*MonitorSignals{},
		hwPending:         map[string]*time.Timer{},
		hwPendingFn:       map[string]func(){},
		hwSerial:          map[string]*sync.Mutex{},
		quitCh:            make(chan struct{}),
		PanelMaterial:      ui.NewSignal(snap.PanelMaterial),
		UseNativeAnimation: ui.NewSignal(snap.UseNativeAnimation),
		TaskbarGap:         ui.NewSignal(fmt.Sprintf("%d", snap.TaskbarGap)),
		OverrideTaskbarPos: ui.NewSignal(snap.OverrideTaskbarPos),
		RestoreFromConfig:  ui.NewSignal(snap.RestoreFromConfig),
		AutoStart:          ui.NewSignal(snap.AutoStart),
		AutoStartHighPrio:  ui.NewSignal(snap.AutoStartHighPrio),
		OsdEnabled:         ui.NewSignal(snap.OsdEnabled),
		KillWhenIdle:       ui.NewSignal(snap.KillWhenIdle),
		KillWhenIdleMin:    ui.NewSignal(fmt.Sprintf("%d", snap.KillWhenIdleMinutes)),
		Logging:            ui.NewSignal(snap.Logging),
		ShowConsole:        ui.NewSignal(snap.ShowConsole),
		DisableMouseEvents: ui.NewSignal(snap.DisableMouseEvents),
		TurnOffMode:        ui.NewSignal(snap.TurnOffMode),
		DdcPowerOffValue:   ui.NewSignal(snap.DdcPowerOffValue),
		BlockInput:         ui.NewSignal(snap.BlockInputOnTurnOff),
		BlockInputMode:     ui.NewSignal(snap.BlockInputMode),
		SoftwareFallback:   ui.NewSignal(snap.UseSoftwareBrightnessFallback),
		DisableHighLevel:   ui.NewSignal(snap.DisableHighLevel),
		DisableHdr:         ui.NewSignal(snap.DisableHdr),
		DisableWmi:         ui.NewSignal(snap.DisableWmi),
		DisableWin32:       ui.NewSignal(snap.DisableWin32),
		DisableAppleStudio: ui.NewSignal(snap.DisableAppleStudio),
		DisableThrottling:  ui.NewSignal(snap.DisableThrottling),
		DisableAutoRefresh: ui.NewSignal(snap.DisableAutoRefresh),
		DisableAutoApply:   ui.NewSignal(snap.DisableAutoApply),
		DisableOnLock:      ui.NewSignal(snap.DisableOnLockScreen),
		CheckVcpWaitMs:     ui.NewSignal(fmt.Sprintf("%d", snap.CheckVcpWaitMs)),
		HwRestoreSec:       ui.NewSignal(fmt.Sprintf("%d", snap.HardwareRestoreSeconds)),
		WakeRestoreSec:     ui.NewSignal(fmt.Sprintf("%d", snap.WakeRestoreSeconds)),
		RestartOnWake:      ui.NewSignal(snap.RestartOnWake),
		HotkeysEnabled:     ui.NewSignal(snap.HotkeysEnabled),
		HotkeysBreakLinked: ui.NewSignal(snap.HotkeysBreakLinked),
		HotkeyStep:         ui.NewSignal(fmt.Sprintf("%d", snap.HotkeyStepSize)),
		HotkeyInc:          ui.NewSignal(snap.BrightnessIncreaseHotkey),
		HotkeyDec:          ui.NewSignal(snap.BrightnessDecreaseHotkey),
		HotkeyOff:          ui.NewSignal(snap.TurnOffHotkey),
		ScrollEnabled:      ui.NewSignal(snap.IconScrollEnabled),
		ScrollStep:         ui.NewSignal(fmt.Sprintf("%d", snap.IconScrollStepSize)),
		FlyoutScrollStep:   ui.NewSignal(fmt.Sprintf("%d", snap.FlyoutScrollStepSize)),
		InvertScroll:       ui.NewSignal(snap.InvertScroll),
		AutoEnabled:        ui.NewSignal(snap.AdjustmentTimesEnabled),
		SunLat:             ui.NewSignal(fmt.Sprintf("%.2f", snap.SunLat)),
		SunLon:             ui.NewSignal(fmt.Sprintf("%.2f", snap.SunLon)),
		IdleEnabled:        ui.NewSignal(snap.IdleEnabled),
		IdleFullscreenSkip: ui.NewSignal(snap.IdleFullscreenSkip),
		IdleMediaSkip:      ui.NewSignal(snap.IdleMediaSkip),
		IdleMinutes:        ui.NewSignal(fmt.Sprintf("%d", snap.IdleMinutes)),
		IdlePercent:        ui.NewSignal(fmt.Sprintf("%d", snap.IdlePercent)),
		IdleRestoreSec:     ui.NewSignal(fmt.Sprintf("%d", snap.IdleRestoreSeconds)),
		LightSensorEnabled: ui.NewSignal(snap.LightSensorEnabled),
		UdpEnabled:         ui.NewSignal(snap.UdpEnabled),
		UdpPort:            ui.NewSignal(fmt.Sprintf("%d", snap.UdpPort)),
		UdpRemote:          ui.NewSignal(snap.UdpRemote),
		UdpKey:             ui.NewSignal(snap.UdpKey),
		UserSkipReapply:    ui.NewSignal(snap.UserSkipReapply),
		OsdLabel:          ui.NewSignal(""),
		OsdValue:          ui.NewSignal(100),
		OsdIsUnlock:       ui.NewSignal(false),
		UpdateState:       ui.NewSignal(""),
		UpdateLatestVer:   ui.NewSignal(""),
		UpdateHTMLURL:     ui.NewSignal("https://github.com/" + updater.DefaultRepo + "/releases"),
		UpdateAssetURL:    ui.NewSignal(""),
		UpdateAssetName:   ui.NewSignal(""),
		UpdateError:       ui.NewSignal(""),
		hotkeys:           winapi.NewHotkeyManager(),
		idleSnapshot:      map[string]int{},
	}
}

// T returns a reactive translation getter subscribed to LangName changes.
func (a *App) T(key string) func() string {
	return func() string {
		_ = a.LangName.Get()
		return i18n.T(key)
	}
}

// pal returns active ThemeColors and subscribes the caller to theme updates.
func (a *App) pal(vibrant bool) ThemeColors {
	theme := a.ThemeName.Get()
	_ = a.SysDarkRev.Get()
	return PaletteFor(theme, vibrant)
}

func (a *App) GetMonitors() []winapi.MonitorState {
	a.monsMu.RLock()
	defer a.monsMu.RUnlock()
	return append([]winapi.MonitorState(nil), a.mons...)
}

func (a *App) GetMonitorSignals(id string) *MonitorSignals {
	a.monsMu.Lock()
	defer a.monsMu.Unlock()
	return a.ensureMonitorSignalsLocked(id, nil)
}

func (a *App) ensureMonitorSignalsLocked(id string, initial *winapi.MonitorState) *MonitorSignals {
	sig, ok := a.monSigs[id]
	if !ok {
		b, c, v, sdr := 100.0, 50.0, 50.0, 50.0
		var inp uint8
		if initial != nil {
			b = float64(initial.Brightness)
			c = float64(initial.Contrast)
			v = float64(initial.Volume)
			sdr = float64(initial.SdrWhiteLevel)
			inp = initial.InputSource
		}
		sig = &MonitorSignals{
			Brightness:  ui.NewSignal(b),
			Contrast:    ui.NewSignal(c),
			Volume:      ui.NewSignal(v),
			SdrWhite:    ui.NewSignal(sdr),
			InputSource: ui.NewSignal(inp),
			Expanded:    ui.NewSignal(false),
		}
		a.monSigs[id] = sig
	}
	return sig
}

func monitorStructureFingerprint(mons []winapi.MonitorState) string {
	var sb strings.Builder
	for _, m := range mons {
		fmt.Fprintf(&sb, "%s|%s|%s|%v|%v|%v|%v|", m.ID, m.Name, m.Backend, m.HasContrast, m.HasVolume, m.HdrEnabled, m.SdrWhiteSupported)
		for _, src := range m.InputSources {
			fmt.Fprintf(&sb, "%02X,", src)
		}
		sb.WriteByte(';')
	}
	return sb.String()
}

func ApplyMonitorOrder(mons []winapi.MonitorState, order []string) {
	if len(order) == 0 || len(mons) <= 1 {
		return
	}
	rank := make(map[string]int, len(order))
	for i, id := range order {
		rank[id] = i
	}
	sort.SliceStable(mons, func(i, j int) bool {
		ri, oki := rank[mons[i].ID]
		rj, okj := rank[mons[j].ID]
		if oki && okj {
			return ri < rj
		}
		if oki != okj {
			return oki
		}
		return false
	})
}

func (a *App) MoveMonitor(id string, delta int) {
	a.monsMu.Lock()
	order := make([]string, len(a.mons))
	idx := -1
	for i, m := range a.mons {
		order[i] = m.ID
		if m.ID == id {
			idx = i
		}
	}
	nextIdx := idx + delta
	if idx < 0 || nextIdx < 0 || nextIdx >= len(order) {
		a.monsMu.Unlock()
		return
	}
	order[idx], order[nextIdx] = order[nextIdx], order[idx]
	a.mons[idx], a.mons[nextIdx] = a.mons[nextIdx], a.mons[idx]
	a.monsMu.Unlock()

	a.Cfg.WithLock(func(c *config.Config) {
		c.MonitorOrder = order
	})
	a.scheduleConfigSave()
	a.ForceStructureRefresh()
}

func (a *App) ForceStructureRefresh() {
	a.MonitorsRev.Set(a.MonitorsRev.Peek() + 1)
}

func (a *App) SetMonitors(mons []winapi.MonitorState) {
	snap := a.Cfg.Snapshot()
	sorted := append([]winapi.MonitorState(nil), mons...)
	ApplyMonitorOrder(sorted, snap.MonitorOrder)

	a.monsMu.Lock()
	oldFP := monitorStructureFingerprint(a.mons)
	newFP := monitorStructureFingerprint(sorted)
	a.mons = sorted
	var toSync []struct {
		sig *MonitorSignals
		mon winapi.MonitorState
	}
	for _, m := range sorted {
		sig := a.ensureMonitorSignalsLocked(m.ID, &m)
		toSync = append(toSync, struct {
			sig *MonitorSignals
			mon winapi.MonitorState
		}{sig: sig, mon: m})
	}
	a.monsMu.Unlock()

	for _, item := range toSync {
		item.sig.Brightness.Set(float64(item.mon.Brightness))
		item.sig.Contrast.Set(float64(item.mon.Contrast))
		item.sig.Volume.Set(float64(item.mon.Volume))
		item.sig.SdrWhite.Set(float64(item.mon.SdrWhiteLevel))
		item.sig.InputSource.Set(item.mon.InputSource)
	}

	if oldFP != newFP {
		a.MonitorsRev.Set(a.MonitorsRev.Peek() + 1)
	}
}

func (a *App) getHWSerialMutex(key string) *sync.Mutex {
	a.hwSerialMu.Lock()
	defer a.hwSerialMu.Unlock()
	m, ok := a.hwSerial[key]
	if !ok {
		m = &sync.Mutex{}
		a.hwSerial[key] = m
	}
	return m
}

func (a *App) scheduleHWWrite(key string, fn func()) {
	wrapped := func() {
		ser := a.getHWSerialMutex(key)
		ser.Lock()
		defer ser.Unlock()
		fn()
	}
	if a.DisableThrottling != nil && a.DisableThrottling.Peek() {
		go wrapped()
		return
	}
	a.hwMu.Lock()
	if t, ok := a.hwPending[key]; ok {
		t.Stop()
	}
	var timer *time.Timer
	a.hwPendingFn[key] = wrapped
	timer = time.AfterFunc(25*time.Millisecond, func() {
		a.hwMu.Lock()
		if a.hwPending[key] == timer {
			delete(a.hwPending, key)
			delete(a.hwPendingFn, key)
		}
		a.hwMu.Unlock()
		wrapped()
	})
	a.hwPending[key] = timer
	a.hwMu.Unlock()
}

func (a *App) PauseHotkeysForRecording() {
	a.postMu.Lock()
	a.hotkeyPaused = true
	a.postMu.Unlock()
	a.hotkeys.Stop()
}

func (a *App) ResumeHotkeysIfPaused() {
	a.postMu.Lock()
	paused := a.hotkeyPaused
	a.hotkeyPaused = false
	a.postMu.Unlock()
	if paused {
		a.ReloadHotkeys()
	}
}

func (a *App) FlushHWWrites() {
	a.hwMu.Lock()
	fns := make([]func(), 0, len(a.hwPendingFn))
	for k, t := range a.hwPending {
		if t.Stop() {
			if fn := a.hwPendingFn[k]; fn != nil {
				fns = append(fns, fn)
			}
		}
		delete(a.hwPending, k)
		delete(a.hwPendingFn, k)
	}
	a.hwMu.Unlock()
	for _, fn := range fns {
		fn()
	}
}

var (
	extendDimMu     sync.Mutex
	extendDimActive = map[string]bool{}
)

func (a *App) MarkHotkeysResumedByEffect() {
	a.postMu.Lock()
	a.hotkeyPaused = false
	a.postMu.Unlock()
}

func MapAndApplyBrightness(m winapi.MonitorState, uiPct int, snap *config.Config) {
	if uiPct < 0 {
		uiPct = 0
	} else if uiPct > 100 {
		uiPct = 100
	}
	ov := snap.Overrides[m.ID]
	val := float64(uiPct)
	if ov.Normalize && val > 0 && val < 100 {
		val = 100.0 * math.Pow(val/100.0, 1.4)
	}
	if strings.TrimSpace(ov.RemapBreakpoints) != "" {
		if pts := gamma.ParseBreakpoints(ov.RemapBreakpoints); len(pts) > 0 {
			val = gamma.MapBrightness(val, pts)
		}
	}
	minV := ov.Min
	maxV := ov.Max
	if maxV <= 0 || maxV > 100 {
		maxV = 100
	}
	if minV < 0 || minV >= maxV {
		minV = 0
	}
	hwVal := int(math.Round(float64(minV) + val*float64(maxV-minV)/100.0))
	if hwVal < 0 {
		hwVal = 0
	} else if hwVal > 100 {
		hwVal = 100
	}

	if ov.SdrWhitePrimary && m.SdrWhiteSupported {
		winapi.SetSDRWhiteLevel(&m, hwVal)
		return
	}
	if ov.SoftwarePrimary {
		winapi.SetSoftwareBrightness(m.GdiName, hwVal)
		return
	}
	winapi.SetMonitorBrightness(&m, hwVal, snap.DisableHighLevel)
	if ov.ExtendMin {
		if uiPct < 20 {
			gammaPct := 30 + uiPct*70/20
			winapi.SetSoftwareBrightness(m.GdiName, gammaPct)
			extendDimMu.Lock()
			extendDimActive[m.ID] = true
			extendDimMu.Unlock()
		} else {
			extendDimMu.Lock()
			wasDimmed := extendDimActive[m.ID]
			if wasDimmed {
				delete(extendDimActive, m.ID)
			}
			extendDimMu.Unlock()
			if wasDimmed {
				winapi.SetSoftwareBrightness(m.GdiName, 100)
			}
		}
	} else {
		extendDimMu.Lock()
		wasDimmed := extendDimActive[m.ID]
		if wasDimmed {
			delete(extendDimActive, m.ID)
		}
		extendDimMu.Unlock()
		if wasDimmed {
			winapi.SetSoftwareBrightness(m.GdiName, 100)
		}
	}
}

func (a *App) mapAndApplyBrightness(m winapi.MonitorState, uiPct int, snap *config.Config) {
	MapAndApplyBrightness(m, uiPct, snap)
}

func (a *App) ReapplyMonitorBrightness(id string) {
	snap := a.Cfg.Snapshot()
	a.monsMu.RLock()
	var found bool
	var mon winapi.MonitorState
	for _, m := range a.mons {
		if m.ID == id {
			mon = m
			found = true
			break
		}
	}
	a.monsMu.RUnlock()
	if !found {
		return
	}
	a.scheduleHWWrite("b:"+mon.ID, func() {
		MapAndApplyBrightness(mon, mon.Brightness, &snap)
	})
}

func (a *App) RefreshMonitorsAsync() {
	a.refreshMonitors(false)
}

func (a *App) RefreshMonitorsAndRestoreAsync() {
	a.refreshMonitors(true)
}

func (a *App) refreshMonitors(applyRestore bool) {
	gen := a.refreshGen.Add(1)
	go func() {
		initSnap := a.Cfg.Snapshot()
		mons := winapi.EnumerateMonitorsWithOptions(winapi.EnumerateOptions{
			DisableHighLevel: initSnap.DisableHighLevel,
			DisableHdr:       initSnap.DisableHdr,
			DisableWmi:       initSnap.DisableWmi,
			DisableWin32:     initSnap.DisableWin32,
			SoftwareFallback: initSnap.UseSoftwareBrightnessFallback,
			CheckVcpWaitMs:   initSnap.CheckVcpWaitMs,
		})
		if gen != a.refreshGen.Load() {
			return
		}
		a.idleMu.Lock()
		isIdleDimmed := a.idleDimmed
		a.idleMu.Unlock()
		if applyRestore && !isIdleDimmed {
			curSnap := a.Cfg.Snapshot()
			if curSnap.RestoreFromConfig {
				for i := range mons {
					if ov, ok := curSnap.Overrides[mons[i].ID]; ok && ov.HasLastBrightness {
						mons[i].Brightness = ov.LastBrightness
						ser := a.getHWSerialMutex("b:" + mons[i].ID)
						ser.Lock()
						a.mapAndApplyBrightness(mons[i], ov.LastBrightness, &curSnap)
						ser.Unlock()
					}
				}
			}
		}
		mygo.RunOnMain(func() {
			if gen != a.refreshGen.Load() {
				return
			}
			a.SetMonitors(mons)
			a.scheduleRefreshTrayTooltip()
			a.updateTrayScrollRect()
		})
	}()
}

type brightnessWriteTask struct {
	mon winapi.MonitorState
	sig *MonitorSignals
	val int
}

func (a *App) dispatchBrightnessTasks(tasks []brightnessWriteTask, snap *config.Config, persist bool) {
	for _, t := range tasks {
		t.sig.Brightness.Set(float64(t.val))
		monCopy := t.mon
		valCopy := t.val
		snapCopy := *snap
		a.scheduleHWWrite("b:"+monCopy.ID, func() {
			a.mapAndApplyBrightness(monCopy, valCopy, &snapCopy)
			if persist {
				a.saveLastBrightness(monCopy.ID, valCopy)
			}
		})
	}
	a.scheduleRefreshTrayTooltip()
}

func (a *App) SetBrightnessByID(id string, value int, showOsd bool) {
	a.setBrightnessByID(id, value, showOsd, true)
}

func (a *App) SetBrightnessDirectByID(id string, value int, showOsd bool) {
	a.setBrightnessByID(id, value, showOsd, false)
}

func (a *App) setBrightnessByID(id string, value int, showOsd bool, allowLink bool) {
	if value < 0 {
		value = 0
	} else if value > 100 {
		value = 100
	}
	snap := a.Cfg.Snapshot()

	a.monsMu.Lock()
	var updatedName string
	var delta int
	var found bool
	var tasks []brightnessWriteTask

	for i := range a.mons {
		if a.mons[i].ID == id {
			if a.mons[i].Brightness == value {
				a.monsMu.Unlock()
				return
			}
			delta = value - a.mons[i].Brightness
			a.mons[i].Brightness = value
			updatedName = a.displayNameFromSnap(a.mons[i], &snap)
			sig := a.ensureMonitorSignalsLocked(id, &a.mons[i])
			tasks = append(tasks, brightnessWriteTask{mon: a.mons[i], sig: sig, val: value})
			found = true
			break
		}
	}
	if !found {
		a.monsMu.Unlock()
		return
	}

	if allowLink && a.LinkLevels.Peek() && delta != 0 {
		for i := range a.mons {
			if a.mons[i].ID != id {
				nv := a.mons[i].Brightness + delta
				if nv < 0 {
					nv = 0
				} else if nv > 100 {
					nv = 100
				}
				if nv != a.mons[i].Brightness {
					a.mons[i].Brightness = nv
					sig := a.ensureMonitorSignalsLocked(a.mons[i].ID, &a.mons[i])
					tasks = append(tasks, brightnessWriteTask{mon: a.mons[i], sig: sig, val: nv})
				}
			}
		}
	}
	a.monsMu.Unlock()

	a.dispatchBrightnessTasks(tasks, &snap, true)
	if showOsd {
		a.ShowOSD(updatedName, value)
	}
}

func (a *App) ChangeAllBrightness(delta int, showOsd bool) {
	snap := a.Cfg.Snapshot()
	a.monsMu.Lock()
	if len(a.mons) == 0 {
		a.monsMu.Unlock()
		return
	}
	var tasks []brightnessWriteTask
	sum := 0
	for i := range a.mons {
		nv := a.mons[i].Brightness + delta
		if nv < 0 {
			nv = 0
		} else if nv > 100 {
			nv = 100
		}
		a.mons[i].Brightness = nv
		sum += nv
		sig := a.ensureMonitorSignalsLocked(a.mons[i].ID, &a.mons[i])
		tasks = append(tasks, brightnessWriteTask{mon: a.mons[i], sig: sig, val: nv})
	}
	count := len(a.mons)
	a.monsMu.Unlock()

	a.dispatchBrightnessTasks(tasks, &snap, true)
	if showOsd {
		a.ShowOSD(i18n.T("flyout.brightness"), sum/count)
	}
}

func (a *App) SetAllBrightness(value int, showOsd bool) {
	a.setAllBrightness(value, showOsd, true)
}

func (a *App) SetAllBrightnessTransient(value int, showOsd bool) {
	a.setAllBrightness(value, showOsd, false)
}

func (a *App) setAllBrightness(value int, showOsd bool, persist bool) {
	if value < 0 {
		value = 0
	} else if value > 100 {
		value = 100
	}
	snap := a.Cfg.Snapshot()
	a.monsMu.Lock()
	var tasks []brightnessWriteTask
	for i := range a.mons {
		a.mons[i].Brightness = value
		sig := a.ensureMonitorSignalsLocked(a.mons[i].ID, &a.mons[i])
		tasks = append(tasks, brightnessWriteTask{mon: a.mons[i], sig: sig, val: value})
	}
	count := len(a.mons)
	a.monsMu.Unlock()

	a.dispatchBrightnessTasks(tasks, &snap, persist)
	if showOsd && count > 0 {
		a.ShowOSD(i18n.T("flyout.brightness"), value)
	}
}

func (a *App) SetContrastByID(id string, value int) {
	if value < 0 {
		value = 0
	} else if value > 100 {
		value = 100
	}
	a.monsMu.Lock()
	var mCopy winapi.MonitorState
	var sig *MonitorSignals
	var found bool
	for i := range a.mons {
		if a.mons[i].ID == id {
			if a.mons[i].Contrast == value {
				a.monsMu.Unlock()
				return
			}
			a.mons[i].Contrast = value
			mCopy = a.mons[i]
			sig = a.ensureMonitorSignalsLocked(id, &a.mons[i])
			found = true
			break
		}
	}
	a.monsMu.Unlock()
	if !found {
		return
	}
	sig.Contrast.Set(float64(value))
	a.scheduleHWWrite("c:"+id, func() {
		winapi.SetMonitorVCP(&mCopy, ddc.VcpContrast, uint32(value))
	})
}

func (a *App) SetVolumeByID(id string, value int) {
	if value < 0 {
		value = 0
	} else if value > 100 {
		value = 100
	}
	a.monsMu.Lock()
	var mCopy winapi.MonitorState
	var sig *MonitorSignals
	var found bool
	for i := range a.mons {
		if a.mons[i].ID == id {
			if a.mons[i].Volume == value {
				a.monsMu.Unlock()
				return
			}
			a.mons[i].Volume = value
			mCopy = a.mons[i]
			sig = a.ensureMonitorSignalsLocked(id, &a.mons[i])
			found = true
			break
		}
	}
	a.monsMu.Unlock()
	if !found {
		return
	}
	sig.Volume.Set(float64(value))
	maxV := mCopy.VolumeMax
	if maxV == 0 {
		maxV = 100
	}
	raw := uint32(value) * maxV / 100
	a.scheduleHWWrite("v:"+id, func() {
		winapi.SetMonitorVCP(&mCopy, ddc.VcpVolume, raw)
	})
}

func (a *App) SetInputSourceByID(id string, code uint8) {
	a.monsMu.Lock()
	var mCopy winapi.MonitorState
	var sig *MonitorSignals
	var found bool
	for i := range a.mons {
		if a.mons[i].ID == id {
			a.mons[i].InputSource = code
			mCopy = a.mons[i]
			sig = a.ensureMonitorSignalsLocked(id, &a.mons[i])
			found = true
			break
		}
	}
	a.monsMu.Unlock()
	if !found {
		return
	}
	sig.InputSource.Set(code)
	go winapi.SetMonitorVCP(&mCopy, ddc.VcpInputSource, uint32(code))
}

func (a *App) TurnOffDisplays() {
	a.turnOffDisplays(true)
}

func (a *App) TurnOffDisplaysIdempotent() {
	a.turnOffDisplays(false)
}

func (a *App) turnOffDisplays(toggleIfBlocked bool) {
	a.postMu.Lock()
	if a.quitting {
		a.postMu.Unlock()
		return
	}
	alreadyBlocked := a.blocker != nil
	pending := a.turnOffPending
	if alreadyBlocked || pending {
		a.postMu.Unlock()
		if toggleIfBlocked {
			a.UnlockInputBlock()
		}
		return
	}
	a.turnOffPending = true
	a.turnOffGen++
	gen := a.turnOffGen
	a.postMu.Unlock()

	snap := a.Cfg.Snapshot()
	mons := a.GetMonitors()

	go func() {
		// Wait 300ms for hotkey key-up so it doesn't wake displays immediately.
		time.Sleep(300 * time.Millisecond)

		a.postMu.Lock()
		aborted := a.quitting || !a.turnOffPending || a.turnOffGen != gen
		a.postMu.Unlock()
		if aborted {
			return
		}

		if snap.TurnOffMode == config.TurnOffDdc || snap.TurnOffMode == config.TurnOffBoth {
			for i := range mons {
				val := ddc.PickPowerOffValue(mons[i].SupportedD6, snap.DdcPowerOffValue)
				winapi.SetMonitorVCP(&mons[i], ddc.VcpPowerMode, val)
				if val == 6 {
					winapi.SetMonitorVCP(&mons[i], ddc.VcpPowerMode, ddc.PowerOffWriteOnly)
				}
			}
		}

		if snap.TurnOffMode == config.TurnOffWindows || snap.TurnOffMode == config.TurnOffBoth {
			winapi.TurnOffWindowsDisplays()
		}

		var blocker winapi.InputBlocker
		if snap.BlockInputOnTurnOff {
			var combos []string
			if snap.HotkeysEnabled {
				if snap.TurnOffHotkey != "" {
					combos = append(combos, snap.TurnOffHotkey)
				}
				for _, b := range snap.CustomHotkeys {
					if b.Target == "" && (b.Action == "turn_off" || b.Action == "toggle_power") {
						combos = append(combos, b.Combo)
					}
				}
			}
			blocker = winapi.StartInputBlocker(snap.BlockInputMode, combos, func() {
				mygo.RunOnMain(func() {
					a.UnlockInputBlock()
				})
			})
		}

		a.postMu.Lock()
		stillValid := !a.quitting && a.turnOffPending && a.turnOffGen == gen
		a.turnOffPending = false
		if stillValid && blocker != nil {
			a.blocker = blocker
			a.blockedAt = time.Now()
		}
		a.postMu.Unlock()

		if !stillValid && blocker != nil {
			blocker.Stop()
		}
	}()
}

func (a *App) UnlockInputBlock() {
	a.postMu.Lock()
	b := a.blocker
	wasPending := a.turnOffPending
	a.blocker = nil
	a.turnOffPending = false
	a.turnOffGen++
	a.postMu.Unlock()

	if b == nil && !wasPending {
		return
	}
	if b != nil {
		b.Stop()
	}

	a.wakeDisplaysInternal()

	mons := a.GetMonitors()
	avg := 100
	if len(mons) > 0 {
		sum := 0
		for _, m := range mons {
			sum += m.Brightness
		}
		avg = sum / len(mons)
	}
	a.showOSDWithMode(i18n.T("osd.input.unlocked"), avg, true)
}

func (a *App) WakeDisplays() {
	a.postMu.Lock()
	b := a.blocker
	a.blocker = nil
	a.turnOffPending = false
	a.turnOffGen++
	a.postMu.Unlock()
	if b != nil {
		b.Stop()
	}
	a.wakeDisplaysInternal()
}

func (a *App) wakeDisplaysInternal() {
	snap := a.Cfg.Snapshot()
	mons := a.GetMonitors()
	go func() {
		if snap.TurnOffMode == config.TurnOffDdc || snap.TurnOffMode == config.TurnOffBoth {
			for i := range mons {
				winapi.SetMonitorVCP(&mons[i], ddc.VcpPowerMode, ddc.PowerOn)
			}
		}
		if snap.TurnOffMode == config.TurnOffWindows || snap.TurnOffMode == config.TurnOffBoth {
			winapi.WakeWindowsDisplays()
		}
	}()
}

func (a *App) DisplayName(m winapi.MonitorState) string {
	snap := a.Cfg.Snapshot()
	return a.displayNameFromSnap(m, &snap)
}

func (a *App) displayNameFromSnap(m winapi.MonitorState, snap *config.Config) string {
	if ov, ok := snap.Overrides[m.ID]; ok && ov.CustomName != "" {
		return ov.CustomName
	}
	return m.Name
}

func (a *App) saveLastBrightness(id string, val int) {
	a.Cfg.WithLock(func(c *config.Config) {
		ov := c.Overrides[id]
		ov.LastBrightness = val
		ov.HasLastBrightness = true
		c.Overrides[id] = ov
	})
	a.scheduleConfigSave()
}

func (a *App) scheduleConfigSave() {
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	a.saveDirty = true
	if a.saveTimer != nil {
		a.saveTimer.Stop()
	}
	a.saveTimer = time.AfterFunc(600*time.Millisecond, func() {
		a.FlushConfigSave()
	})
}

func (a *App) FlushConfigSave() {
	a.saveMu.Lock()
	if a.saveTimer != nil {
		a.saveTimer.Stop()
		a.saveTimer = nil
	}
	dirty := a.saveDirty
	a.saveDirty = false
	a.saveMu.Unlock()
	if dirty {
		_ = a.Cfg.Save()
	}
}

func (a *App) scheduleRefreshTrayTooltip() {
	a.tipMu.Lock()
	defer a.tipMu.Unlock()
	if a.tipTimer != nil {
		a.tipTimer.Stop()
	}
	a.tipTimer = time.AfterFunc(150*time.Millisecond, func() {
		mygo.RunOnMain(func() {
			a.refreshTrayTooltip()
		})
	})
}

func (a *App) ReloadUDP() error {
	a.udpMu.Lock()
	if a.udpConn != nil {
		_ = a.udpConn.Close()
		a.udpConn = nil
	}
	snap := a.Cfg.Snapshot()
	if !snap.UdpEnabled || snap.UdpPort <= 0 || snap.UdpPort > 65535 {
		a.udpMu.Unlock()
		return nil
	}
	conn, err := udp.ListenAndServe(snap.UdpPort, snap.UdpRemote, snap.UdpKey, func(cmd string, arg int) string {
		switch strings.ToLower(cmd) {
		case "set":
			mygo.RunOnMain(func() { a.SetAllBrightness(arg, true) })
			return "OK"
		case "delta":
			mygo.RunOnMain(func() { a.ChangeAllBrightness(arg, true) })
			return "OK"
		case "off":
			mygo.RunOnMain(func() { a.TurnOffDisplaysIdempotent() })
			return "OK"
		case "on":
			mygo.RunOnMain(func() { a.WakeDisplays() })
			return "OK"
		default:
			return "ERR unknown command"
		}
	})
	if err != nil {
		a.udpMu.Unlock()
		return err
	}
	a.udpConn = conn
	a.udpMu.Unlock()
	return nil
}

func (a *App) StopUDP() {
	a.udpMu.Lock()
	c := a.udpConn
	a.udpConn = nil
	a.udpMu.Unlock()
	if c != nil {
		_ = c.Close()
	}
}

func (a *App) handlePowerEvent(ev winapi.PowerEvent) {
	if ev != winapi.PowerMonitorOn && ev != winapi.PowerResume {
		return
	}
	a.postMu.Lock()
	blocked := a.blocker != nil
	elapsed := time.Since(a.blockedAt)
	a.postMu.Unlock()

	if blocked && elapsed > 1500*time.Millisecond {
		mygo.RunOnMain(func() {
			a.UnlockInputBlock()
		})
	}

	snap := a.Cfg.Snapshot()
	if snap.RestoreFromConfig && !snap.DisableAutoApply {
		if a.shouldSkipReapply(&snap) {
			return
		}
		delaySec := snap.HardwareRestoreSeconds
		if ev == winapi.PowerResume && snap.WakeRestoreSeconds > delaySec {
			delaySec = snap.WakeRestoreSeconds
		}
		if delaySec < 0 {
			delaySec = 0
		}
		a.postMu.Lock()
		if !a.quitting {
			if a.powerTimer != nil {
				a.powerTimer.Stop()
			}
			a.powerTimer = time.AfterFunc(time.Duration(delaySec)*time.Second, func() {
				if snap.RestartOnWake && ev == winapi.PowerResume {
					mygo.RunOnMain(func() {
						a.ReloadHotkeys()
						a.ReloadTrayScroll()
					})
				}
				a.RefreshMonitorsAndRestoreAsync()
			})
		}
		a.postMu.Unlock()
	}
}

func (a *App) shouldSkipReapply(snap *config.Config) bool {
	list := strings.TrimSpace(snap.UserSkipReapply)
	if list == "" {
		return false
	}
	fg := strings.ToLower(strings.TrimSpace(winapi.ForegroundProcessName()))
	if fg == "" {
		return false
	}
	for _, item := range strings.Split(list, ",") {
		p := strings.ToLower(strings.TrimSpace(item))
		if p != "" && (fg == p || strings.Contains(fg, p)) {
			return true
		}
	}
	return false
}

func (a *App) SetSDRWhiteByID(id string, value int) {
	if value < 0 {
		value = 0
	} else if value > 100 {
		value = 100
	}
	a.monsMu.Lock()
	var mCopy winapi.MonitorState
	var sig *MonitorSignals
	var found bool
	for i := range a.mons {
		if a.mons[i].ID == id {
			if a.mons[i].SdrWhiteLevel == value {
				a.monsMu.Unlock()
				return
			}
			a.mons[i].SdrWhiteLevel = value
			mCopy = a.mons[i]
			sig = a.ensureMonitorSignalsLocked(id, &a.mons[i])
			found = true
			break
		}
	}
	a.monsMu.Unlock()
	if !found {
		return
	}
	sig.SdrWhite.Set(float64(value))
	a.scheduleHWWrite("sdr:"+id, func() {
		winapi.SetSDRWhiteLevel(&mCopy, value)
	})
}

func (a *App) ChangeTargetBrightness(target string, delta int, showOsd bool) {
	snap := a.Cfg.Snapshot()
	if snap.DisableOnLockScreen && winapi.IsLockScreenActive() {
		return
	}
	if strings.TrimSpace(target) == "" {
		a.ChangeAllBrightness(delta, showOsd)
		return
	}
	needle := strings.ToLower(strings.TrimSpace(target))
	for _, m := range a.GetMonitors() {
		if strings.Contains(strings.ToLower(m.ID), needle) ||
			strings.Contains(strings.ToLower(m.Name), needle) ||
			strings.Contains(strings.ToLower(m.GdiName), needle) {
			a.setBrightnessByID(m.ID, m.Brightness+delta, showOsd, !snap.HotkeysBreakLinked)
		}
	}
}

func (a *App) SetTargetBrightness(target string, val int, showOsd bool) {
	snap := a.Cfg.Snapshot()
	if snap.DisableOnLockScreen && winapi.IsLockScreenActive() {
		return
	}
	if strings.TrimSpace(target) == "" {
		a.SetAllBrightness(val, showOsd)
		return
	}
	needle := strings.ToLower(strings.TrimSpace(target))
	for _, m := range a.GetMonitors() {
		if strings.Contains(strings.ToLower(m.ID), needle) ||
			strings.Contains(strings.ToLower(m.Name), needle) ||
			strings.Contains(strings.ToLower(m.GdiName), needle) {
			a.setBrightnessByID(m.ID, val, showOsd, !snap.HotkeysBreakLinked)
		}
	}
}

func (a *App) SetTargetInputSource(target string, code uint8) {
	needle := strings.ToLower(strings.TrimSpace(target))
	for _, m := range a.GetMonitors() {
		if needle == "" || strings.Contains(strings.ToLower(m.ID), needle) ||
			strings.Contains(strings.ToLower(m.Name), needle) ||
			strings.Contains(strings.ToLower(m.GdiName), needle) {
			a.SetInputSourceByID(m.ID, code)
		}
	}
}

func (a *App) CaptureProfile(name string) {
	trimmed := strings.TrimSpace(name)
	mons := a.GetMonitors()
	if trimmed == "" {
		trimmed = fmt.Sprintf("Profile %d", len(a.Cfg.Snapshot().Profiles)+1)
	}
	bMap := make(map[string]int, len(mons))
	for _, m := range mons {
		bMap[m.ID] = m.Brightness
	}
	a.Cfg.WithLock(func(c *config.Config) {
		updated := false
		for i := range c.Profiles {
			if strings.EqualFold(c.Profiles[i].Name, trimmed) {
				c.Profiles[i].Brightness = bMap
				updated = true
				break
			}
		}
		if !updated {
			c.Profiles = append(c.Profiles, config.Profile{Name: trimmed, Brightness: bMap})
		}
	})
	a.scheduleConfigSave()
	a.ProfilesRev.Set(a.ProfilesRev.Peek() + 1)
}

func (a *App) ApplyProfile(index int) {
	snap := a.Cfg.Snapshot()
	if index < 0 || index >= len(snap.Profiles) {
		return
	}
	p := snap.Profiles[index]
	for id, val := range p.Brightness {
		a.SetBrightnessDirectByID(id, val, false)
	}
	a.ShowOSD(p.Name, a.averageBrightness())
}

func (a *App) ApplyProfileByName(name string) bool {
	snap := a.Cfg.Snapshot()
	for i, p := range snap.Profiles {
		if strings.EqualFold(p.Name, strings.TrimSpace(name)) {
			a.ApplyProfile(i)
			return true
		}
	}
	return false
}

func (a *App) ApplyNextProfile() {
	snap := a.Cfg.Snapshot()
	if len(snap.Profiles) == 0 {
		return
	}
	idx := a.nextProfileIdx % len(snap.Profiles)
	a.nextProfileIdx = (idx + 1) % len(snap.Profiles)
	a.ApplyProfile(idx)
}

func (a *App) DeleteProfile(index int) {
	a.Cfg.WithLock(func(c *config.Config) {
		if index >= 0 && index < len(c.Profiles) {
			c.Profiles = append(c.Profiles[:index], c.Profiles[index+1:]...)
		}
	})
	a.scheduleConfigSave()
	a.ProfilesRev.Set(a.ProfilesRev.Peek() + 1)
}

func (a *App) AddAdjustmentRule(timeSpec string, brightness int) bool {
	spec := strings.TrimSpace(timeSpec)
	if spec == "" {
		return false
	}
	if brightness < 0 {
		brightness = 0
	} else if brightness > 100 {
		brightness = 100
	}
	a.Cfg.WithLock(func(c *config.Config) {
		c.AdjustmentRules = append(c.AdjustmentRules, config.AdjustmentRule{
			Time:       spec,
			Brightness: brightness,
			Enabled:    true,
		})
	})
	a.scheduleConfigSave()
	a.RulesRev.Set(a.RulesRev.Peek() + 1)
	return true
}

func (a *App) ToggleAdjustmentRule(index int, enabled bool) {
	a.Cfg.WithLock(func(c *config.Config) {
		if index >= 0 && index < len(c.AdjustmentRules) {
			c.AdjustmentRules[index].Enabled = enabled
		}
	})
	a.scheduleConfigSave()
}

func (a *App) DeleteAdjustmentRule(index int) {
	a.Cfg.WithLock(func(c *config.Config) {
		if index >= 0 && index < len(c.AdjustmentRules) {
			c.AdjustmentRules = append(c.AdjustmentRules[:index], c.AdjustmentRules[index+1:]...)
		}
	})
	a.scheduleConfigSave()
	a.RulesRev.Set(a.RulesRev.Peek() + 1)
}

func (a *App) AddCustomHotkey(combo, action, target, arg string) bool {
	cStr := strings.TrimSpace(combo)
	if cStr == "" {
		return false
	}
	a.Cfg.WithLock(func(c *config.Config) {
		c.CustomHotkeys = append(c.CustomHotkeys, config.HotkeyBinding{
			Combo:  cStr,
			Action: action,
			Target: strings.TrimSpace(target),
			Arg:    strings.TrimSpace(arg),
		})
	})
	a.scheduleConfigSave()
	a.ReloadHotkeys()
	a.HotkeysRev.Set(a.HotkeysRev.Peek() + 1)
	return true
}

func (a *App) ResetToDefaults() {
	a.Cfg.ResetDefaults()
	a.scheduleConfigSave()

	snap := a.Cfg.Snapshot()
	i18n.SetLanguage(snap.Language)
	SyncMyGoTheme(snap.Theme)
	a.ThemeName.Set(snap.Theme)
	a.LangName.Set(snap.Language)
	a.PanelMaterial.Set(snap.PanelMaterial)
	a.UseNativeAnimation.Set(snap.UseNativeAnimation)
	a.TaskbarGap.Set(fmt.Sprintf("%d", snap.TaskbarGap))
	a.OverrideTaskbarPos.Set(snap.OverrideTaskbarPos)
	a.RestoreFromConfig.Set(snap.RestoreFromConfig)
	a.AutoStart.Set(snap.AutoStart)
	a.AutoStartHighPrio.Set(snap.AutoStartHighPrio)
	a.OsdEnabled.Set(snap.OsdEnabled)
	a.KillWhenIdle.Set(snap.KillWhenIdle)
	a.KillWhenIdleMin.Set(fmt.Sprintf("%d", snap.KillWhenIdleMinutes))
	a.Logging.Set(snap.Logging)
	a.ShowConsole.Set(snap.ShowConsole)
	a.DisableMouseEvents.Set(snap.DisableMouseEvents)
	a.TurnOffMode.Set(snap.TurnOffMode)
	a.DdcPowerOffValue.Set(snap.DdcPowerOffValue)
	a.BlockInput.Set(snap.BlockInputOnTurnOff)
	a.BlockInputMode.Set(snap.BlockInputMode)
	a.SoftwareFallback.Set(snap.UseSoftwareBrightnessFallback)
	a.DisableHighLevel.Set(snap.DisableHighLevel)
	a.DisableHdr.Set(snap.DisableHdr)
	a.DisableWmi.Set(snap.DisableWmi)
	a.DisableWin32.Set(snap.DisableWin32)
	a.DisableAppleStudio.Set(snap.DisableAppleStudio)
	a.DisableThrottling.Set(snap.DisableThrottling)
	a.DisableAutoRefresh.Set(snap.DisableAutoRefresh)
	a.DisableAutoApply.Set(snap.DisableAutoApply)
	a.DisableOnLock.Set(snap.DisableOnLockScreen)
	a.CheckVcpWaitMs.Set(fmt.Sprintf("%d", snap.CheckVcpWaitMs))
	a.HwRestoreSec.Set(fmt.Sprintf("%d", snap.HardwareRestoreSeconds))
	a.WakeRestoreSec.Set(fmt.Sprintf("%d", snap.WakeRestoreSeconds))
	a.RestartOnWake.Set(snap.RestartOnWake)
	a.HotkeysEnabled.Set(snap.HotkeysEnabled)
	a.HotkeysBreakLinked.Set(snap.HotkeysBreakLinked)
	a.HotkeyStep.Set(fmt.Sprintf("%d", snap.HotkeyStepSize))
	a.HotkeyInc.Set(snap.BrightnessIncreaseHotkey)
	a.HotkeyDec.Set(snap.BrightnessDecreaseHotkey)
	a.HotkeyOff.Set(snap.TurnOffHotkey)
	a.ScrollEnabled.Set(snap.IconScrollEnabled)
	a.ScrollStep.Set(fmt.Sprintf("%d", snap.IconScrollStepSize))
	a.FlyoutScrollStep.Set(fmt.Sprintf("%d", snap.FlyoutScrollStepSize))
	a.InvertScroll.Set(snap.InvertScroll)
	a.AutoEnabled.Set(snap.AdjustmentTimesEnabled)
	a.SunLat.Set(fmt.Sprintf("%.2f", snap.SunLat))
	a.SunLon.Set(fmt.Sprintf("%.2f", snap.SunLon))
	a.IdleEnabled.Set(snap.IdleEnabled)
	a.IdleFullscreenSkip.Set(snap.IdleFullscreenSkip)
	a.IdleMediaSkip.Set(snap.IdleMediaSkip)
	a.IdleMinutes.Set(fmt.Sprintf("%d", snap.IdleMinutes))
	a.IdlePercent.Set(fmt.Sprintf("%d", snap.IdlePercent))
	a.IdleRestoreSec.Set(fmt.Sprintf("%d", snap.IdleRestoreSeconds))
	a.LightSensorEnabled.Set(snap.LightSensorEnabled)
	a.UdpEnabled.Set(snap.UdpEnabled)
	a.UdpPort.Set(fmt.Sprintf("%d", snap.UdpPort))
	a.UdpRemote.Set(snap.UdpRemote)
	a.UdpKey.Set(snap.UdpKey)
	a.UserSkipReapply.Set(snap.UserSkipReapply)
	a.LinkLevels.Set(snap.LinkLevels)
	_ = winapi.SetAutoStartWithPriority(false, false)
	a.ReloadHotkeys()
	a.ReloadTrayScroll()
	_ = a.ReloadUDP()
	a.RefreshMonitorsAsync()
	a.ProfilesRev.Set(a.ProfilesRev.Peek() + 1)
	a.RulesRev.Set(a.RulesRev.Peek() + 1)
	a.HotkeysRev.Set(a.HotkeysRev.Peek() + 1)
}

func (a *App) DeleteCustomHotkey(index int) {
	a.Cfg.WithLock(func(c *config.Config) {
		if index >= 0 && index < len(c.CustomHotkeys) {
			c.CustomHotkeys = append(c.CustomHotkeys[:index], c.CustomHotkeys[index+1:]...)
		}
	})
	a.scheduleConfigSave()
	a.ReloadHotkeys()
	a.HotkeysRev.Set(a.HotkeysRev.Peek() + 1)
}

func (a *App) averageBrightness() int {
	mons := a.GetMonitors()
	if len(mons) == 0 {
		return 100
	}
	sum := 0
	for _, m := range mons {
		sum += m.Brightness
	}
	return sum / len(mons)
}

func (a *App) IsInputBlocked() bool {
	a.postMu.Lock()
	blocked := a.blocker != nil
	a.postMu.Unlock()
	return blocked
}

func (a *App) ReloadTrayScroll() {
	a.StopTrayScroll()
	snap := a.Cfg.Snapshot()
	if !snap.IconScrollEnabled {
		return
	}
	watcher := winapi.StartTrayScrollWatcher(func(steps int) {
		if a.IsInputBlocked() {
			return
		}
		cur := a.Cfg.Snapshot()
		if !cur.IconScrollEnabled {
			return
		}
		stepSize := cur.IconScrollStepSize
		if stepSize <= 0 {
			stepSize = 5
		}
		delta := steps * stepSize
		if cur.InvertScroll {
			delta = -delta
		}
		mygo.RunOnMain(func() {
			a.ChangeAllBrightness(delta, true)
		})
	})
	a.trayScrollMu.Lock()
	a.trayScroll = watcher
	a.trayScrollMu.Unlock()
	a.updateTrayScrollRect()
}

func (a *App) StopTrayScroll() {
	a.trayScrollMu.Lock()
	w := a.trayScroll
	a.trayScroll = nil
	a.trayScrollMu.Unlock()
	if w != nil {
		w.Stop()
	}
}

func (a *App) updateTrayScrollRect() {
	a.postMu.Lock()
	tray := a.tray
	a.postMu.Unlock()
	a.trayScrollMu.Lock()
	watcher := a.trayScroll
	a.trayScrollMu.Unlock()
	if tray == nil || watcher == nil {
		return
	}
	r := tray.Bounds()
	if r.Width <= 0 || r.Height <= 0 {
		watcher.UpdateRect(0, 0, 0, 0)
		return
	}
	scale := mygo.Screen.DisplayMatching(r).ScaleFactor
	if scale <= 0 {
		scale = 1
	}
	left := int32(math.Round(float64(r.X) * scale))
	top := int32(math.Round(float64(r.Y) * scale))
	right := int32(math.Round(float64(r.X+r.Width) * scale))
	bottom := int32(math.Round(float64(r.Y+r.Height) * scale))
	watcher.UpdateRect(left, top, right, bottom)
}

func (a *App) StartIPC() {
	a.ipcMu.Lock()
	prev := a.ipcServer
	a.ipcServer = nil
	a.ipcMu.Unlock()
	if prev != nil {
		prev.Stop()
	}
	srv, err := ipc.StartServer(a.handleIPCRequest)
	if err != nil {
		log.Println("IPC server error:", err)
		return
	}
	a.ipcMu.Lock()
	a.ipcServer = srv
	a.ipcMu.Unlock()
}

func (a *App) StopIPC() {
	a.ipcMu.Lock()
	srv := a.ipcServer
	a.ipcServer = nil
	a.ipcMu.Unlock()
	if srv != nil {
		srv.Stop()
	}
}

func (a *App) handleIPCRequest(req string) string {
	cmd, args := ipc.ParseCommand(req)
	switch cmd {
	case "LIST":
		mons := a.GetMonitors()
		var lines []string
		for i, m := range mons {
			lines = append(lines, fmt.Sprintf("#%d\t%s\t%s\t%s\t%d%%", i, a.DisplayName(m), m.GdiName, m.Backend, m.Brightness))
		}
		return strings.Join(lines, "\n")
	case "SET":
		if len(args) < 2 {
			return "ERR usage: SET <idx> <val>"
		}
		idx, err1 := strconv.Atoi(args[0])
		val, err2 := strconv.Atoi(args[1])
		if err1 != nil || err2 != nil {
			return "ERR invalid numbers"
		}
		ch := make(chan string, 1)
		mygo.RunOnMain(func() {
			if idx < 0 {
				a.SetAllBrightness(val, true)
				ch <- "OK"
				return
			}
			mons := a.GetMonitors()
			if idx >= len(mons) {
				ch <- "ERR monitor index out of range"
				return
			}
			a.SetBrightnessDirectByID(mons[idx].ID, val, true)
			ch <- "OK"
		})
		select {
		case res := <-ch:
			return res
		case <-a.quitCh:
			return "ERR shutting down"
		case <-time.After(3 * time.Second):
			return "ERR timeout"
		}
	case "DELTA":
		if len(args) < 2 {
			return "ERR usage: DELTA <idx> <delta>"
		}
		idx, err1 := strconv.Atoi(args[0])
		delta, err2 := strconv.Atoi(args[1])
		if err1 != nil || err2 != nil {
			return "ERR invalid numbers"
		}
		ch := make(chan string, 1)
		mygo.RunOnMain(func() {
			if idx < 0 {
				a.ChangeAllBrightness(delta, true)
				ch <- "OK"
				return
			}
			mons := a.GetMonitors()
			if idx >= len(mons) {
				ch <- "ERR monitor index out of range"
				return
			}
			a.SetBrightnessDirectByID(mons[idx].ID, mons[idx].Brightness+delta, true)
			ch <- "OK"
		})
		select {
		case res := <-ch:
			return res
		case <-a.quitCh:
			return "ERR shutting down"
		case <-time.After(3 * time.Second):
			return "ERR timeout"
		}
	case "TURNOFF":
		mygo.RunOnMain(func() { a.TurnOffDisplays() })
		return "OK"
	case "PROFILE":
		if len(args) < 1 {
			return "ERR missing profile name"
		}
		name := args[0]
		ch := make(chan bool, 1)
		mygo.RunOnMain(func() { ch <- a.ApplyProfileByName(name) })
		select {
		case ok := <-ch:
			if ok {
				return "OK"
			}
			return "ERR profile not found"
		case <-a.quitCh:
			return "ERR shutting down"
		case <-time.After(3 * time.Second):
			return "ERR timeout"
		}
	case "PANEL":
		mygo.RunOnMain(func() { a.ToggleFlyout() })
		return "OK"
	case "SETTINGS":
		mygo.RunOnMain(func() { a.ShowSettingsWindow() })
		return "OK"
	default:
		return "ERR unknown command"
	}
}

func (a *App) CheckForUpdatesAsync() {
	a.updateMu.Lock()
	if a.updateBusy {
		a.updateMu.Unlock()
		return
	}
	a.updateBusy = true
	a.updateMu.Unlock()

	a.UpdateError.Set("")
	a.UpdateState.Set("checking")

	go func() {
		info, hasUpdate, err := updater.CheckLatest(context.Background(), updater.DefaultRepo, updater.CurrentVersion)
		mygo.RunOnMain(func() {
			a.updateMu.Lock()
			a.updateBusy = false
			a.updateMu.Unlock()

			if err != nil {
				a.UpdateError.Set(err.Error())
				a.UpdateState.Set("error")
				return
			}
			a.UpdateLatestVer.Set(info.Version)
			if info.HTMLURL != "" {
				a.UpdateHTMLURL.Set(info.HTMLURL)
			}
			a.UpdateAssetURL.Set(info.AssetURL)
			a.UpdateAssetName.Set(info.AssetName)
			if hasUpdate {
				a.UpdateState.Set("available")
			} else {
				a.UpdateState.Set("uptodate")
			}
		})
	}()
}

func (a *App) DownloadAndInstallUpdateAsync() {
	assetURL := strings.TrimSpace(a.UpdateAssetURL.Peek())
	assetName := strings.TrimSpace(a.UpdateAssetName.Peek())
	htmlURL := strings.TrimSpace(a.UpdateHTMLURL.Peek())
	if assetURL == "" {
		a.OpenUpdateReleasePage()
		return
	}

	a.updateMu.Lock()
	if a.updateBusy {
		a.updateMu.Unlock()
		return
	}
	a.updateBusy = true
	a.updateMu.Unlock()

	a.UpdateError.Set("")
	a.UpdateState.Set("downloading")

	go func() {
		dest := updater.DefaultTempInstallerPath(assetName)
		err := updater.DownloadInstaller(context.Background(), assetURL, dest)
		if err != nil {
			mygo.RunOnMain(func() {
				a.updateMu.Lock()
				a.updateBusy = false
				a.updateMu.Unlock()
				a.UpdateError.Set(err.Error())
				a.UpdateState.Set("dl_error")
			})
			return
		}

		isSetup := strings.Contains(strings.ToLower(filepath.Base(dest)), "setup")
		if runtime.GOOS == "windows" && isSetup {
			if launchErr := exec.Command(dest).Start(); launchErr != nil {
				mygo.RunOnMain(func() {
					a.updateMu.Lock()
					a.updateBusy = false
					a.updateMu.Unlock()
					a.UpdateError.Set(launchErr.Error())
					a.UpdateState.Set("dl_error")
				})
				return
			}
			mygo.RunOnMain(func() {
				a.updateMu.Lock()
				a.updateBusy = false
				a.updateMu.Unlock()
				a.UpdateState.Set("available")
				mygo.App.Quit()
			})
			return
		}

		mygo.RunOnMain(func() {
			a.updateMu.Lock()
			a.updateBusy = false
			a.updateMu.Unlock()
			a.UpdateState.Set("available")
			winapi.OpenFolderInExplorer(filepath.Dir(dest))
			if htmlURL != "" {
				_ = mygo.Shell.OpenExternal(htmlURL)
			}
		})
	}()
}

func (a *App) OpenUpdateReleasePage() {
	u := strings.TrimSpace(a.UpdateHTMLURL.Peek())
	if u == "" {
		u = "https://github.com/" + updater.DefaultRepo + "/releases"
	}
	_ = mygo.Shell.OpenExternal(u)
}
