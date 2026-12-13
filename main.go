package main

import (
	_ "embed"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"go-twinkle-tray/internal/app"
	"go-twinkle-tray/internal/config"
	"go-twinkle-tray/internal/ddc"
	"go-twinkle-tray/internal/ipc"
	"go-twinkle-tray/internal/winapi"
)

//go:embed resources/icon.png
var embeddedIconPNG []byte

//go:embed resources/brightness_light.png
var embeddedLightPNG []byte

//go:embed resources/brightness_dark.png
var embeddedDarkPNG []byte

func runCLI(list bool, setVal int, deltaVal int, turnOff bool, monitorIdx int, profileName string) int {
	var ipcReq string
	switch {
	case list:
		ipcReq = "LIST"
	case turnOff:
		ipcReq = "TURNOFF"
	case profileName != "":
		ipcReq = "PROFILE " + profileName
	case setVal >= 0:
		ipcReq = fmt.Sprintf("SET %d %d", monitorIdx, setVal)
	case deltaVal != 0:
		ipcReq = fmt.Sprintf("DELTA %d %d", monitorIdx, deltaVal)
	}
	if ipcReq != "" {
		if reply, err := ipc.Send(ipcReq); err == nil {
			if reply != "" && reply != "OK" {
				fmt.Println(reply)
			}
			if strings.HasPrefix(reply, "ERR") {
				return 1
			}
			return 0
		}
	}

	cfg := config.Load()
	snap := cfg.Snapshot()
	mons := winapi.EnumerateMonitors(snap.DisableHighLevel, snap.DisableHdr, snap.UseSoftwareBrightnessFallback)
	app.ApplyMonitorOrder(mons, snap.MonitorOrder)
	if list {
		for i, m := range mons {
			name := m.Name
			if ov, ok := snap.Overrides[m.ID]; ok && ov.CustomName != "" {
				name = ov.CustomName
			}
			fmt.Printf("#%d\t%s\t%s\t%s\t%d%%\n", i, name, m.GdiName, m.Backend, m.Brightness)
		}
		return 0
	}
	if turnOff {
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
		return 0
	}
	if profileName != "" {
		for _, p := range snap.Profiles {
			if strings.EqualFold(p.Name, profileName) {
				changed := false
				for i := range mons {
					if val, ok := p.Brightness[mons[i].ID]; ok {
						app.MapAndApplyBrightness(mons[i], val, &snap)
						if snap.RestoreFromConfig {
							cfg.WithLock(func(c *config.Config) {
								ov := c.Overrides[mons[i].ID]
								ov.LastBrightness = val
								ov.HasLastBrightness = true
								c.Overrides[mons[i].ID] = ov
							})
							changed = true
						}
					}
				}
				if changed {
					_ = cfg.Save()
				}
				return 0
			}
		}
		fmt.Fprintf(os.Stderr, "ERR profile not found: %s\n", profileName)
		return 1
	}
	if setVal >= 0 || deltaVal != 0 {
		changed := false
		for i := range mons {
			if monitorIdx >= 0 && i != monitorIdx {
				continue
			}
			target := setVal
			if deltaVal != 0 && setVal < 0 {
				base := mons[i].Brightness
				if ov, ok := snap.Overrides[mons[i].ID]; ok && ov.HasLastBrightness {
					base = ov.LastBrightness
				}
				target = base + deltaVal
			}
			if target < 0 {
				target = 0
			} else if target > 100 {
				target = 100
			}
			app.MapAndApplyBrightness(mons[i], target, &snap)
			if snap.RestoreFromConfig {
				cfg.WithLock(func(c *config.Config) {
					ov := c.Overrides[mons[i].ID]
					ov.LastBrightness = target
					ov.HasLastBrightness = true
					c.Overrides[mons[i].ID] = ov
				})
				changed = true
			}
		}
		if changed {
			_ = cfg.Save()
		}
		return 0
	}
	return 0
}

func main() {
	listFlag := flag.Bool("list", false, "列出所有显示器及当前亮度")
	setFlag := flag.Int("set", -1, "设置亮度百分比 (0-100)")
	deltaFlag := flag.Int("delta", 0, "按步进增减亮度 (-100..100)")
	monitorFlag := flag.Int("monitor", -1, "指定显示器索引（默认全部）")
	turnOffFlag := flag.Bool("turn-off", false, "关闭显示器")
	profileFlag := flag.String("profile", "", "应用指定亮度预设")
	settingsFlag := flag.Bool("settings", false, "启动后打开设置窗口")
	_ = flag.Bool("tray", false, "仅在托盘运行")
	flag.Parse()

	if *listFlag || *setFlag >= 0 || *deltaFlag != 0 || *turnOffFlag || *profileFlag != "" {
		os.Exit(runCLI(*listFlag, *setFlag, *deltaFlag, *turnOffFlag, *monitorFlag, *profileFlag))
	}

	cfg := config.Load()

	diagPath := filepath.Join(os.TempDir(), "go-twinkle-tray-diag.log")
	if fi, err := os.Stat(diagPath); err == nil && fi.Size() > (1<<20) {
		_ = os.Truncate(diagPath, 0)
	}
	var diagFile *os.File
	if df, err := os.OpenFile(diagPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		diagFile = df
		_ = debug.SetCrashOutput(df, debug.CrashOptions{})
		defer df.Close()
	}
	if cfg.Logging && diagFile != nil {
		log.SetOutput(diagFile)
		log.Printf("=== startup pid=%d args=%v ===", os.Getpid(), os.Args)
	} else {
		log.SetOutput(io.Discard)
	}

	defer func() {
		if r := recover(); r != nil {
			if diagFile != nil {
				log.SetOutput(diagFile)
			}
			stack := string(debug.Stack())
			log.Printf("PANIC: %v\n%s", r, stack)
			showErrorBox("Go Twinkle Tray Crash", fmt.Sprintf("Panic: %v\n\nLog: %s", r, diagPath))
		}
	}()

	application := app.NewApp(cfg, embeddedIconPNG, embeddedLightPNG, embeddedDarkPNG)

	if err := application.Run(*settingsFlag); err != nil {
		if diagFile != nil {
			log.SetOutput(diagFile)
		}
		log.Printf("Run error: %v", err)
		showErrorBox("Go Twinkle Tray Error", fmt.Sprintf("%v\n\nLog: %s", err, diagPath))
		os.Exit(1)
	}
	if cfg.Logging {
		log.Printf("=== normal exit ===")
	}
}
