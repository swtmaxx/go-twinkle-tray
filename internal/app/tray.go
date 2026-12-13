package app

import (
	"fmt"
	"log"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-twinkle-tray/internal/config"
	"go-twinkle-tray/internal/i18n"
	"go-twinkle-tray/internal/sun"
	"go-twinkle-tray/internal/winapi"
)

func (a *App) Run(openSettings bool) error {
	if !mygo.App.RequestSingleInstanceLock() {
		log.Println("single-instance lock held by existing instance; exiting")
		return nil
	}
	mygo.App.OnSecondInstance(func(argv []string, _ string) {
		for _, arg := range argv {
			aLower := strings.ToLower(strings.TrimSpace(arg))
			if aLower == "-settings" || aLower == "--settings" {
				a.ShowSettingsWindow()
				return
			}
			if aLower == "-tray" || aLower == "--tray" {
				return
			}
		}
		a.ToggleFlyout()
	})

	mygo.App.OnWindowAllClosed(func() {
		// Keep running in the system tray when the flyout or all windows close.
	})

	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.quitOnce.Do(func() {
			if a.quitCh != nil {
				close(a.quitCh)
			}
		})
		a.postMu.Lock()
		a.quitting = true
		a.turnOffPending = false
		a.turnOffGen++
		pw := a.powerWatcher
		a.powerWatcher = nil
		b := a.blocker
		a.blocker = nil
		tr := a.tray
		a.tray = nil
		fw := a.flyoutWin
		sw := a.settingsWin
		ow := a.osdWin
		if a.osdTimer != nil {
			a.osdTimer.Stop()
			a.osdTimer = nil
		}
		if a.powerTimer != nil {
			a.powerTimer.Stop()
			a.powerTimer = nil
		}
		a.postMu.Unlock()

		if tr != nil {
			tr.Destroy()
		}
		for _, w := range []*mygo.Window{fw, sw, ow} {
			if w != nil && !w.IsDestroyed() && w.IsVisible() {
				w.Hide()
			}
		}

		a.tipMu.Lock()
		if a.tipTimer != nil {
			a.tipTimer.Stop()
			a.tipTimer = nil
		}
		a.tipMu.Unlock()

		var wg sync.WaitGroup
		runCleanup := func(fn func()) {
			wg.Add(1)
			go func() {
				defer wg.Done()
				fn()
			}()
		}
		runCleanup(func() { a.hotkeys.Stop() })
		runCleanup(func() { a.StopUDP() })
		runCleanup(func() { a.StopTrayScroll() })
		runCleanup(func() { a.StopIPC() })
		if pw != nil {
			runCleanup(func() { pw.Stop() })
		}
		if b != nil {
			runCleanup(func() { b.Stop() })
		}
		runCleanup(func() { a.FlushHWWrites() })

		done := make(chan struct{})
		go func() {
			wg.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(250 * time.Millisecond):
		}
		a.FlushConfigSave()
	})

	stopTicker := make(chan struct{})
	defer close(stopTicker)

	mygo.App.WhenReady(func() {
		log.Println("WhenReady: start")
		SyncMyGoTheme(a.ThemeName.Peek())
		mygo.Theme.OnUpdated(func() {
			a.SysDarkRev.Update(func(v int) int { return v + 1 })
		})
		a.setupTray()
		log.Println("WhenReady: tray ready")
		a.RefreshMonitorsAndRestoreAsync()
		a.ReloadHotkeys()
		a.ReloadTrayScroll()
		a.StartIPC()
		if err := a.ReloadUDP(); err != nil {
			log.Println("UDP server error:", err)
		}
		pw := winapi.StartPowerWatcher(a.handlePowerEvent)
		a.postMu.Lock()
		a.powerWatcher = pw
		a.postMu.Unlock()
		log.Println("WhenReady: watchers ready")
		mygo.Screen.OnDisplaysChanged(func() {
			if a.DisableAutoRefresh != nil && a.DisableAutoRefresh.Peek() {
				return
			}
			a.RefreshMonitorsAsync()
			a.updateTrayScrollRect()
		})
		if openSettings {
			a.ShowSettingsWindow()
		}
		go a.automationLoop(a.quitCh)
	})

	_ = stopTicker
	return mygo.App.Run()
}

func (a *App) setupTray() {
	icon := a.IconPNG
	if len(icon) == 0 {
		return
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{
		Icon:    icon,
		ToolTip: "Go Twinkle Tray",
	})
	if err != nil {
		log.Println("tray init failed:", err)
		return
	}
	updateTrayIcon := func() {
		if tray.Dark() && len(a.DarkPNG) > 0 {
			_ = tray.SetIcon(a.DarkPNG, false)
		} else if !tray.Dark() && len(a.LightPNG) > 0 {
			_ = tray.SetIcon(a.LightPNG, false)
		} else if len(a.IconPNG) > 0 {
			_ = tray.SetIcon(a.IconPNG, false)
		}
	}
	updateTrayIcon()
	tray.OnAppearanceChange(updateTrayIcon)

	a.postMu.Lock()
	a.tray = tray
	a.postMu.Unlock()

	menu := a.buildTrayMenu()
	if runtime.GOOS == "linux" {
		tray.SetMenu(menu)
	} else {
		tray.OnClick(func() { a.ToggleFlyout() })
		tray.OnRightClick(func() {
			tray.SetMenu(a.buildTrayMenu())
		})
	}
}

func (a *App) buildTrayMenu() *mygo.Menu {
	items := []*mygo.MenuItem{
		{Label: i18n.T("tray.open_panel"), Click: func(*mygo.MenuItem, *mygo.Window) { a.ToggleFlyout() }},
		{Label: i18n.T("tray.settings"), Click: func(*mygo.MenuItem, *mygo.Window) { a.ShowSettingsWindow() }},
		mygo.Separator(),
		{Label: i18n.T("tray.turn_off"), Click: func(*mygo.MenuItem, *mygo.Window) { a.TurnOffDisplays() }},
		{Label: i18n.T("tray.night_light"), Click: func(*mygo.MenuItem, *mygo.Window) { go winapi.ToggleNightLight() }},
		{Label: i18n.T("tray.refresh"), Click: func(*mygo.MenuItem, *mygo.Window) { a.RefreshMonitorsAsync() }},
	}
	snap := a.Cfg.Snapshot()
	if len(snap.Profiles) > 0 {
		items = append(items, mygo.Separator())
		for i, p := range snap.Profiles {
			idx := i
			items = append(items, &mygo.MenuItem{
				Label: i18n.T("profile.title") + ": " + p.Name,
				Click: func(*mygo.MenuItem, *mygo.Window) { a.ApplyProfile(idx) },
			})
		}
	}
	items = append(items, mygo.Separator(), &mygo.MenuItem{
		Label: i18n.T("tray.exit"),
		Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() },
	})
	return mygo.NewMenu(items)
}

func (a *App) refreshTrayTooltip() {
	a.postMu.Lock()
	tray := a.tray
	a.postMu.Unlock()
	if tray == nil {
		return
	}
	mons := a.GetMonitors()
	if len(mons) == 0 {
		tray.SetToolTip("Go Twinkle Tray")
		return
	}
	var parts []string
	for _, m := range mons {
		parts = append(parts, fmt.Sprintf("%s: %d%%", a.DisplayName(m), m.Brightness))
	}
	tray.SetToolTip("Go Twinkle Tray\n" + strings.Join(parts, "\n"))
}

func (a *App) ToggleFlyout() {
	a.postMu.Lock()
	win := a.flyoutWin
	tray := a.tray
	a.postMu.Unlock()

	if win != nil && !win.IsDestroyed() {
		win.Close()
		return
	}

	mons := a.GetMonitors()
	snap := a.Cfg.Snapshot()
	visibleCount := 0
	for _, m := range mons {
		if ov, ok := snap.Overrides[m.ID]; ok && ov.Hidden {
			continue
		}
		visibleCount++
	}
	h := 118 + visibleCount*118
	if h < 200 {
		h = 200
	}
	if h > 580 {
		h = 580
	}
	gap := snap.TaskbarGap
	if gap < 0 || gap > 100 {
		gap = 8
	}
	vib := mygo.VibrancyAcrylic
	switch strings.ToLower(strings.TrimSpace(snap.PanelMaterial)) {
	case "mica":
		vib = mygo.VibrancyMica
	case "solid":
		vib = mygo.VibrancyNone
	}

	opts := mygo.FlyoutOptions{
		Placement:  mygo.PlacementBottom,
		Gap:        gap,
		Width:      372,
		Height:     h,
		FitContent: true,
		MinWidth:   372,
		MaxWidth:   372,
		MinHeight:  160,
		MaxHeight:  580,
		Focusable:  true,
		Shadow:     true,
		Popover:    true,
		Vibrancy:   vib,
		Content:    ui.View(a.FlyoutView),
	}
	if tray != nil {
		opts.Tray = tray
	}

	f := mygo.NewFlyout(opts)
	f.OnClosed(func() {
		a.postMu.Lock()
		if a.flyoutWin == f {
			a.flyoutWin = nil
		}
		a.postMu.Unlock()
	})

	a.postMu.Lock()
	a.flyoutWin = f
	a.postMu.Unlock()
}

func (a *App) ShowSettingsWindow() {
	a.postMu.Lock()
	win := a.settingsWin
	fly := a.flyoutWin
	a.postMu.Unlock()

	if fly != nil && !fly.IsDestroyed() {
		fly.Close()
	}
	if win != nil && !win.IsDestroyed() {
		if win.IsMinimized() {
			win.Restore()
		}
		win.Show()
		win.Focus()
		return
	}

	w := mygo.NewWindow(mygo.WindowOptions{
		Title:         "Go Twinkle Tray - " + i18n.T("tray.settings"),
		Width:         920,
		Height:        640,
		MinWidth:      760,
		MinHeight:     520,
		StateKey:      "gotwinkle-settings",
		TitleBarStyle: mygo.TitleBarHidden,
		Vibrancy:      mygo.VibrancyMica,
		Content:       ui.View(a.SettingsView),
	})
	if len(a.IconPNG) > 0 {
		_ = w.SetIcon(a.IconPNG)
	}
	w.OnClose(func(e *mygo.CloseEvent) {
		a.postMu.Lock()
		quitting := a.quitting
		a.postMu.Unlock()
		if quitting {
			return
		}
		e.PreventDefault()
		a.ResumeHotkeysIfPaused()
		w.Hide()
	})
	a.postMu.Lock()
	a.settingsWin = w
	a.postMu.Unlock()
	w.Focus()
}

func (a *App) ReloadHotkeys() {
	snap := a.Cfg.Snapshot()
	var bindings []config.HotkeyBinding
	if snap.BrightnessIncreaseHotkey != "" {
		bindings = append(bindings, config.HotkeyBinding{Combo: snap.BrightnessIncreaseHotkey, Action: "brightness_up"})
	}
	if snap.BrightnessDecreaseHotkey != "" {
		bindings = append(bindings, config.HotkeyBinding{Combo: snap.BrightnessDecreaseHotkey, Action: "brightness_down"})
	}
	if snap.TurnOffHotkey != "" {
		bindings = append(bindings, config.HotkeyBinding{Combo: snap.TurnOffHotkey, Action: "turn_off"})
	}
	bindings = append(bindings, snap.CustomHotkeys...)

	a.hotkeys.Reload(snap.HotkeysEnabled, bindings, func(action, target, arg string) {
		cur := a.Cfg.Snapshot()
		if cur.DisableOnLockScreen && winapi.IsLockScreenActive() {
			return
		}
		step := cur.HotkeyStepSize
		if step <= 0 {
			step = 10
		}
		mygo.RunOnMain(func() {
			switch action {
			case "brightness_up":
				a.ChangeTargetBrightness(target, step, true)
			case "brightness_down":
				a.ChangeTargetBrightness(target, -step, true)
			case "set_brightness":
				if val, err := strconv.Atoi(strings.TrimSpace(arg)); err == nil {
					a.SetTargetBrightness(target, val, true)
				}
			case "turn_off":
				a.TurnOffDisplays()
			case "toggle_power":
				a.TurnOffDisplays()
			case "toggle_night_light":
				go winapi.ToggleNightLight()
			case "next_profile":
				a.ApplyNextProfile()
			case "apply_profile":
				if strings.TrimSpace(arg) != "" {
					a.ApplyProfileByName(arg)
				}
			case "set_input":
				s := strings.TrimSpace(arg)
				base := 10
				if strings.HasPrefix(strings.ToLower(s), "0x") {
					s = s[2:]
					base = 16
				}
				if code, err := strconv.ParseUint(s, base, 8); err == nil {
					a.SetTargetInputSource(target, uint8(code))
				}
			}
		})
	})
}

func (a *App) automationLoop(stop <-chan struct{}) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	lastTick := time.Now()
	lastDayKey := lastTick.Format("2006-01-02")
	firedToday := map[string]bool{}
	for {
		select {
		case <-stop:
			return
		case now := <-ticker.C:
			mygo.RunOnMain(func() {
				a.updateTrayScrollRect()
			})
			snap := a.Cfg.Snapshot()
			// Scheduled brightness rules ("HH:MM", "sunrise+15", "sunset-30")
			if snap.AdjustmentTimesEnabled {
				dayKey := now.Format("2006-01-02")
				if dayKey != lastDayKey {
					firedToday = map[string]bool{}
					lastDayKey = dayKey
				}
				_, tzOffSec := now.Zone()
				solar := sun.Compute(now.Year(), int(now.Month()), now.Day(), snap.SunLat, snap.SunLon, float64(tzOffSec)/60.0)
				nowMin := now.Hour()*60 + now.Minute()
				prevMin := lastTick.Hour()*60 + lastTick.Minute()
				if lastTick.Format("2006-01-02") != dayKey {
					prevMin = -1
				}
				bestMin := -1
				bestBrightness := -1
				var newlyFired []string
				for _, rule := range snap.AdjustmentRules {
					if !rule.Enabled {
						continue
					}
					resolved, ok := sun.ResolveRuleTime(rule.Time, solar)
					if !ok {
						continue
					}
					ruleMin, ok := parseHHMM(resolved)
					if !ok {
						continue
					}
					ruleKey := fmt.Sprintf("%s:%d", resolved, rule.Brightness)
					if firedToday[ruleKey] {
						continue
					}
					if ruleMin > prevMin && ruleMin <= nowMin {
						newlyFired = append(newlyFired, ruleKey)
						if ruleMin >= bestMin {
							bestMin = ruleMin
							bestBrightness = rule.Brightness
						}
					}
				}
				for _, k := range newlyFired {
					firedToday[k] = true
				}
				if bestBrightness >= 0 {
					target := bestBrightness
					mygo.RunOnMain(func() {
						a.SetAllBrightness(target, false)
					})
				}
			}
			lastTick = now

			// Idle dimming
			idleSec := winapi.IdleDurationSeconds()
			if snap.IdleEnabled && snap.IdleMinutes > 0 {
				thresh := snap.IdleMinutes * 60
				a.idleMu.Lock()
				dimmed := a.idleDimmed
				a.idleMu.Unlock()

				if !dimmed && idleSec >= thresh {
					if snap.IdleFullscreenSkip && winapi.IsFullscreenActive() {
						continue
					}
					if snap.IdleMediaSkip && winapi.IsMediaPlaying() {
						continue
					}
					a.idleMu.Lock()
					if !a.idleDimmed {
						a.idleDimmed = true
						snapMap := map[string]int{}
						for _, m := range a.GetMonitors() {
							snapMap[m.ID] = m.Brightness
						}
						a.idleSnapshot = snapMap
						a.idleMu.Unlock()
						targetPct := snap.IdlePercent
						mygo.RunOnMain(func() {
							a.SetAllBrightnessTransient(targetPct, false)
						})
					} else {
						a.idleMu.Unlock()
					}
				} else if dimmed && idleSec < thresh {
					a.idleMu.Lock()
					a.idleDimmed = false
					restore := a.idleSnapshot
					a.idleSnapshot = map[string]int{}
					a.idleMu.Unlock()
					if len(restore) > 0 {
						delay := snap.IdleRestoreSeconds
						if delay < 0 {
							delay = 0
						}
						restoreFn := func() {
							mygo.RunOnMain(func() {
								for id, b := range restore {
									a.SetBrightnessDirectByID(id, b, false)
								}
							})
						}
						if delay > 0 {
							time.AfterFunc(time.Duration(delay)*time.Second, restoreFn)
						} else {
							restoreFn()
						}
					}
				}
			} else {
				a.idleMu.Lock()
				wasDimmed := a.idleDimmed
				restore := a.idleSnapshot
				a.idleDimmed = false
				a.idleSnapshot = map[string]int{}
				a.idleMu.Unlock()
				if wasDimmed && len(restore) > 0 {
					mygo.RunOnMain(func() {
						for id, b := range restore {
							a.SetBrightnessDirectByID(id, b, false)
						}
					})
				}
			}

			// Kill/release hidden windows and GC when idle
			if snap.KillWhenIdle && snap.KillWhenIdleMinutes > 0 && idleSec >= snap.KillWhenIdleMinutes*60 {
				mygo.RunOnMain(func() {
					a.postMu.Lock()
					sw := a.settingsWin
					if sw != nil && !sw.IsDestroyed() && !sw.IsVisible() {
						a.settingsWin = nil
						a.postMu.Unlock()
						sw.Destroy()
					} else {
						a.postMu.Unlock()
					}
				})
				runtime.GC()
			}
		}
	}
}

func parseHHMM(s string) (int, bool) {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, false
	}
	var h, m int
	if _, err := fmt.Sscanf(parts[0], "%d", &h); err != nil {
		return 0, false
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &m); err != nil {
		return 0, false
	}
	if h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}
