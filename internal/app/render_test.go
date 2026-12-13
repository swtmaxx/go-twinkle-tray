package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"go-twinkle-tray/internal/config"
	"go-twinkle-tray/internal/winapi"
)

func TestIconsNonNil(t *testing.T) {
	icons := []struct {
		name string
		svg  *ui.SVG
	}{
		{"iconSun", iconSun},
		{"iconMonitor", iconMonitor},
		{"iconContrast", iconContrast},
		{"iconVolume", iconVolume},
		{"iconPower", iconPower},
		{"iconLink", iconLink},
		{"iconRefresh", iconRefresh},
		{"iconSettings", iconSettings},
		{"iconSliders", iconSliders},
		{"iconClock", iconClock},
		{"iconKeyboard", iconKeyboard},
		{"iconShield", iconShield},
		{"iconNetwork", iconNetwork},
		{"iconMoon", iconMoon},
		{"iconChevronDown", iconChevronDown},
		{"iconChevronRight", iconChevronRight},
		{"iconPlug", iconPlug},
	}
	for _, ic := range icons {
		if ic.svg == nil {
			t.Fatalf("SVG %s failed to parse (nil)", ic.name)
		}
	}
}

func savePNG(t *testing.T, path string, view func(), w, h int) {
	t.Helper()
	img := ui.Render(view, w, h, 2.0)
	if img == nil {
		t.Fatalf("ui.Render returned nil for %s", path)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode %s: %v", path, err)
	}
}

func TestRenderUIPreviews(t *testing.T) {
	outDir := "/tmp/go-twinkle-ui-preview"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", outDir, err)
	}

	iconPNG, _ := os.ReadFile("../../resources/icon.png")

	cfg := config.Default()
	cfg.Theme = "dark"
	cfg.Language = "zh"
	cfg.LinkLevels = true
	cfg.BlockInputOnTurnOff = true
	cfg.AdjustmentTimesEnabled = true
	cfg.Profiles = []config.Profile{
		{Name: "办公", Brightness: map[string]int{"DELL-U2723QE-1": 80, "INTERNAL-0": 65}},
		{Name: "夜间", Brightness: map[string]int{"DELL-U2723QE-1": 30, "INTERNAL-0": 25}},
	}
	cfg.AdjustmentRules = []config.AdjustmentRule{
		{Time: "08:00", Brightness: 80, Enabled: true},
		{Time: "sunset-15", Brightness: 35, Enabled: true},
	}
	cfg.CustomHotkeys = []config.HotkeyBinding{
		{Combo: "Ctrl+Alt+N", Action: "toggle_night_light"},
	}

	a := NewApp(cfg, iconPNG, nil, nil)
	mons := []winapi.MonitorState{
		{
			ID:                "DELL-U2723QE-1",
			GdiName:           `\\.\DISPLAY1`,
			Name:              "DELL U2723QE",
			Backend:           winapi.BackendDDC,
			Brightness:        72,
			MinValue:          0,
			MaxValue:          100,
			Contrast:          65,
			HasContrast:       true,
			Volume:            40,
			VolumeMax:         100,
			HasVolume:         true,
			HdrEnabled:        true,
			SdrWhiteSupported: true,
			SdrWhiteLevel:     60,
			InputSource:       0x0F,
			InputSources:      []uint8{0x0F, 0x11, 0x1B},
		},
		{
			ID:         "INTERNAL-0",
			GdiName:    `\\.\DISPLAY2`,
			Name:       "Built-in Display",
			Backend:    winapi.BackendWMI,
			Brightness: 55,
			MinValue:   0,
			MaxValue:   100,
		},
	}
	a.SetMonitors(mons)
	a.GetMonitorSignals("DELL-U2723QE-1").Expanded.Set(true)

	// 1. Dark Flyout (expanded with HDR + SDR white + Profiles bar)
	savePNG(t, filepath.Join(outDir, "flyout_dark.png"), a.FlyoutView, 372, 480)

	// 2. Dark Settings tabs (all 6 tabs)
	a.ActiveTab.Set(0)
	savePNG(t, filepath.Join(outDir, "settings_general_dark.png"), a.SettingsView, 920, 640)
	a.ActiveTab.Set(1)
	savePNG(t, filepath.Join(outDir, "settings_monitors_dark.png"), a.SettingsView, 920, 680)
	a.ActiveTab.Set(2)
	savePNG(t, filepath.Join(outDir, "settings_ddc_dark.png"), a.SettingsView, 920, 640)
	a.ActiveTab.Set(3)
	savePNG(t, filepath.Join(outDir, "settings_automation_dark.png"), a.SettingsView, 920, 680)
	a.ActiveTab.Set(4)
	savePNG(t, filepath.Join(outDir, "settings_hotkeys_dark.png"), a.SettingsView, 920, 700)
	a.ActiveTab.Set(5)
	savePNG(t, filepath.Join(outDir, "settings_advanced_dark.png"), a.SettingsView, 920, 640)

	// 3. Dark OSD
	a.OsdLabel.Set("DELL U2723QE")
	a.OsdValue.Set(72)
	a.OsdIsUnlock.Set(false)
	savePNG(t, filepath.Join(outDir, "osd_dark.png"), a.OsdView, 268, 72)

	// 4. Light Flyout
	a.ThemeName.Set("light")
	a.GetMonitorSignals("DELL-U2723QE-1").Expanded.Set(false)
	savePNG(t, filepath.Join(outDir, "flyout_light.png"), a.FlyoutView, 372, 360)
}
