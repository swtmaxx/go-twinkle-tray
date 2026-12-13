package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type TurnOffMode string

const (
	TurnOffWindows TurnOffMode = "windows"
	TurnOffDdc     TurnOffMode = "ddc"
	TurnOffBoth    TurnOffMode = "both"
)

type InputBlockMode string

const (
	BlockAll       InputBlockMode = "all"
	BlockMouseOnly InputBlockMode = "mouse_only"
)

type MonitorOverride struct {
	CustomName        string `json:"custom_name,omitempty"`
	Hidden            bool   `json:"hidden,omitempty"`
	Min               int    `json:"min,omitempty"`
	Max               int    `json:"max,omitempty"` // 0 means 100
	Invert            bool   `json:"invert,omitempty"`
	Normalize         bool   `json:"normalize,omitempty"`
	ExtendMin         bool   `json:"extend_min,omitempty"`
	HideContrast      bool   `json:"hide_contrast,omitempty"`
	HideVolume        bool   `json:"hide_volume,omitempty"`
	HideInput         bool   `json:"hide_input,omitempty"`
	SoftwarePrimary   bool   `json:"software_primary,omitempty"`
	SdrWhitePrimary   bool   `json:"sdr_white_primary,omitempty"`
	RemapBreakpoints  string `json:"remap_breakpoints,omitempty"`
	LastBrightness    int    `json:"last_brightness,omitempty"`
	HasLastBrightness bool   `json:"has_last_brightness,omitempty"`
}

type AdjustmentRule struct {
	Time       string `json:"time"`       // "HH:MM" or "sunrise+15" / "sunset-30"
	Brightness int    `json:"brightness"` // 0..100
	Enabled    bool   `json:"enabled"`
}

type Profile struct {
	Name       string         `json:"name"`
	Brightness map[string]int `json:"brightness"`
}

type HotkeyBinding struct {
	Combo  string `json:"combo"`  // e.g. "Alt+F3", "Ctrl+Shift+Up"
	Action string `json:"action"` // "brightness_up", "brightness_down", "set_brightness", "turn_off", "toggle_power", "toggle_night_light", "next_profile", "apply_profile", "set_input"
	Target string `json:"target,omitempty"`
	Arg    string `json:"arg,omitempty"`
}

type Config struct {
	mu   *sync.Mutex `json:"-"`
	ioMu *sync.Mutex `json:"-"`

	// General
	Language             string `json:"language"` // "system", "zh", "en"
	Theme                string `json:"theme"`    // "system", "dark", "light"
	PanelMaterial        string `json:"panel_material"` // "acrylic", "mica", "solid"
	UseNativeAnimation   bool   `json:"use_native_animation"`
	TaskbarGap           int    `json:"taskbar_gap"`
	OverrideTaskbarPos   bool   `json:"override_taskbar_pos"`
	RestoreFromConfig    bool   `json:"restore_from_config"`
	AutoStart            bool   `json:"auto_start"`
	AutoStartHighPrio    bool   `json:"auto_start_high_priority"`
	KillWhenIdle         bool   `json:"kill_when_idle"`
	KillWhenIdleMinutes  int    `json:"kill_when_idle_minutes"`
	OsdEnabled           bool   `json:"osd_enabled"`
	Logging              bool   `json:"logging"`
	ShowConsole          bool   `json:"show_console"`

	// Monitors & DDC
	LinkLevels                    bool                       `json:"link_levels"`
	UseSoftwareBrightnessFallback bool                       `json:"use_software_brightness_fallback"`
	DisableHdr                    bool                       `json:"disable_hdr"`
	DisableHighLevel              bool                       `json:"disable_high_level"`
	DisableWmi                    bool                       `json:"disable_wmi"`
	DisableWin32                  bool                       `json:"disable_win32"`
	DisableAppleStudio            bool                       `json:"disable_apple_studio"`
	DisableThrottling             bool                       `json:"disable_throttling"`
	DisableAutoRefresh            bool                       `json:"disable_auto_refresh"`
	DisableAutoApply              bool                       `json:"disable_auto_apply"`
	DisableMouseEvents            bool                       `json:"disable_mouse_events"`
	DisableOnLockScreen           bool                       `json:"disable_on_lock_screen"`
	CheckVcpWaitMs                int                        `json:"check_vcp_wait_ms"`
	HardwareRestoreSeconds        int                        `json:"hardware_restore_seconds"`
	WakeRestoreSeconds            int                        `json:"wake_restore_seconds"`
	RestartOnWake                 bool                       `json:"restart_on_wake"`
	MonitorOrder                  []string                   `json:"monitor_order,omitempty"`
	Overrides                     map[string]MonitorOverride `json:"overrides,omitempty"`

	// Turn off & Input block
	TurnOffMode         TurnOffMode    `json:"turn_off_mode"`
	DdcPowerOffValue    uint32         `json:"ddc_power_off_value"`
	BlockInputOnTurnOff bool           `json:"block_input_on_turn_off"`
	BlockInputMode      InputBlockMode `json:"block_input_mode"`

	// Hotkeys & Tray Scroll
	HotkeysEnabled           bool            `json:"hotkeys_enabled"`
	HotkeyStepSize           int             `json:"hotkey_step_size"`
	HotkeysBreakLinked       bool            `json:"hotkeys_break_linked"`
	TurnOffHotkey            string          `json:"turn_off_hotkey"`
	BrightnessIncreaseHotkey string          `json:"brightness_increase_hotkey"`
	BrightnessDecreaseHotkey string          `json:"brightness_decrease_hotkey"`
	CustomHotkeys            []HotkeyBinding `json:"custom_hotkeys,omitempty"`
	IconScrollEnabled        bool            `json:"icon_scroll_enabled"`
	IconScrollStepSize       int             `json:"icon_scroll_step_size"`
	FlyoutScrollStepSize     int             `json:"flyout_scroll_step_size"`
	InvertScroll             bool            `json:"invert_scroll"`

	// Automation
	AdjustmentTimesEnabled bool             `json:"adjustment_times_enabled"`
	AdjustmentRules        []AdjustmentRule `json:"adjustment_rules,omitempty"`
	SunLat                 float64          `json:"sun_lat"`
	SunLon                 float64          `json:"sun_lon"`
	IdleEnabled            bool             `json:"idle_enabled"`
	IdleMinutes            int              `json:"idle_minutes"`
	IdlePercent            int              `json:"idle_percent"`
	IdleRestoreSeconds     int              `json:"idle_restore_seconds"`
	IdleFullscreenSkip     bool             `json:"idle_fullscreen_skip"`
	IdleMediaSkip          bool             `json:"idle_media_skip"`
	LightSensorEnabled     bool             `json:"light_sensor_enabled"`

	// Profiles
	Profiles []Profile `json:"profiles,omitempty"`

	// UDP remote control & Advanced
	UdpEnabled      bool   `json:"udp_enabled"`
	UdpPort         int    `json:"udp_port"`
	UdpRemote       bool   `json:"udp_remote"`
	UdpKey          string `json:"udp_key"`
	UserSkipReapply string `json:"user_skip_reapply"`
}

func Default() *Config {
	return &Config{
		mu:                            &sync.Mutex{},
		ioMu:                          &sync.Mutex{},
		Language:                      "system",
		Theme:                         "system",
		PanelMaterial:                 "acrylic",
		TaskbarGap:                    8,
		KillWhenIdleMinutes:           10,
		RestoreFromConfig:             true,
		OsdEnabled:                    true,
		CheckVcpWaitMs:                120,
		HardwareRestoreSeconds:        2,
		WakeRestoreSeconds:            3,
		Overrides:                     map[string]MonitorOverride{},
		TurnOffMode:                   TurnOffWindows,
		DdcPowerOffValue:              5,
		BlockInputOnTurnOff:           false,
		BlockInputMode:                BlockAll,
		HotkeysEnabled:                true,
		HotkeyStepSize:                10,
		TurnOffHotkey:                 "Alt+F3",
		BrightnessIncreaseHotkey:      "Alt+F2",
		BrightnessDecreaseHotkey:      "Alt+F1",
		IconScrollEnabled:             true,
		IconScrollStepSize:            5,
		FlyoutScrollStepSize:          5,
		SunLat:                        31.23,
		SunLon:                        121.47,
		IdleMinutes:                   10,
		IdlePercent:                   20,
		IdleRestoreSeconds:            2,
		IdleFullscreenSkip:            true,
		IdleMediaSkip:                 true,
		UdpPort:                       27980,
	}
}

func ConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = "."
	}
	return filepath.Join(dir, "go-twinkle-tray", "config.json")
}

func Load() *Config {
	cfg := Default()
	path := ConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return Default()
	}
	if cfg.Overrides == nil {
		cfg.Overrides = map[string]MonitorOverride{}
	}
	cfg.mu = &sync.Mutex{}
	cfg.ioMu = &sync.Mutex{}
	if cfg.DdcPowerOffValue < 4 || cfg.DdcPowerOffValue > 6 {
		cfg.DdcPowerOffValue = 5
	}
	if cfg.HotkeyStepSize <= 0 {
		cfg.HotkeyStepSize = 10
	}
	if cfg.IconScrollStepSize <= 0 {
		cfg.IconScrollStepSize = 5
	}
	if cfg.FlyoutScrollStepSize <= 0 {
		cfg.FlyoutScrollStepSize = 5
	}
	if cfg.KillWhenIdleMinutes <= 0 {
		cfg.KillWhenIdleMinutes = 10
	}
	if cfg.PanelMaterial != "mica" && cfg.PanelMaterial != "solid" {
		cfg.PanelMaterial = "acrylic"
	}
	if cfg.BlockInputMode != BlockMouseOnly {
		cfg.BlockInputMode = BlockAll
	}
	if cfg.TurnOffMode != TurnOffDdc && cfg.TurnOffMode != TurnOffBoth {
		cfg.TurnOffMode = TurnOffWindows
	}
	return cfg
}

func (c *Config) Save() error {
	c.mu.Lock()
	data, err := json.MarshalIndent(c, "", "  ")
	c.mu.Unlock()
	if err != nil {
		return err
	}
	if c.ioMu == nil {
		c.ioMu = &sync.Mutex{}
	}
	c.ioMu.Lock()
	defer c.ioMu.Unlock()

	path := ConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	var renameErr error
	for attempt := 0; attempt < 3; attempt++ {
		if renameErr = os.Rename(tmp, path); renameErr == nil {
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return renameErr
}

func (c *Config) WithLock(fn func(*Config)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	fn(c)
}

func (c *Config) ResetDefaults() {
	def := Default()
	c.mu.Lock()
	mu := c.mu
	ioMu := c.ioMu
	*c = *def
	c.mu = mu
	c.ioMu = ioMu
	c.mu.Unlock()
}

func (c *Config) Snapshot() Config {
	c.mu.Lock()
	defer c.mu.Unlock()
	cp := *c
	cp.mu = &sync.Mutex{}
	cp.ioMu = &sync.Mutex{}
	cp.Overrides = make(map[string]MonitorOverride, len(c.Overrides))
	for k, v := range c.Overrides {
		cp.Overrides[k] = v
	}
	cp.MonitorOrder = append([]string(nil), c.MonitorOrder...)
	cp.AdjustmentRules = append([]AdjustmentRule(nil), c.AdjustmentRules...)
	cp.CustomHotkeys = append([]HotkeyBinding(nil), c.CustomHotkeys...)
	cp.Profiles = make([]Profile, len(c.Profiles))
	for i, p := range c.Profiles {
		bCopy := make(map[string]int, len(p.Brightness))
		for k, v := range p.Brightness {
			bCopy[k] = v
		}
		cp.Profiles[i] = Profile{Name: p.Name, Brightness: bCopy}
	}
	return cp
}
