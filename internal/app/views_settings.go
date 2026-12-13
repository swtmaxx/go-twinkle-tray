package app

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"go-twinkle-tray/internal/config"
	"go-twinkle-tray/internal/i18n"
	"go-twinkle-tray/internal/sun"
	"go-twinkle-tray/internal/updater"
	"go-twinkle-tray/internal/winapi"
)

type navItem struct {
	idx      int
	labelKey string
	icon     *ui.SVG
}

func (a *App) SettingsView() {
	c := ui.Current()
	ConfigureContextThemes(a, c)
	if c != nil {
		c.Root().Style(s.Dynamic(func() s.Attr {
			p := a.pal(isContextVibrant())
			return s.Of(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Background(p.Bg),
				s.TextColor(p.Text),
			)
		}))
	}

	nav := []navItem{
		{0, "tab.general", iconSettings},
		{1, "tab.monitors", iconMonitor},
		{2, "tab.ddc", iconSliders},
		{3, "tab.automation", iconClock},
		{4, "tab.hotkeys", iconKeyboard},
		{5, "tab.advanced", iconNetwork},
	}

	appBmp := decodeBitmap(a.IconPNG)

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// Custom draggable Windows titlebar honoring system caption button insets
		ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
			p := a.pal(isContextVibrant())
			var b ui.TitleBar
			if c != nil {
				b = c.TitleBar().Get()
			}
			return s.Of(
				s.Width(s.Fill),
				s.Height(maxF32(b.Height, 44)),
				s.Padding(0, b.Right+16, 0, b.Left+16),
				s.Align(s.Center),
				s.Gap(10),
				s.Background(p.TitleBg),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(p.Border),
			)
		})).Children(func() {
			if appBmp != nil {
				ui.Image(appBmp).Style(s.Width(18), s.Height(18), s.Radius(4))
			} else {
				ui.Icon(iconSun).Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Width(16), s.Height(16), s.TextColor(a.pal(false).Accent))
				}))
			}
			ui.Text("Go Twinkle Tray").Style(s.Dynamic(func() s.Attr {
				return s.Of(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal(false).Text))
			}))
			ui.Text(a.T("tray.settings")).Style(s.Dynamic(func() s.Attr {
				return s.Of(s.FontSize(12), s.TextColor(a.pal(false).Muted))
			}))
			ui.Spacer()
			toolbarButton(a, iconSliders, "btn.open_flyout", func() {
				a.ToggleFlyout()
			})
			toolbarButton(a, iconRefresh, "flyout.refresh", func() {
				a.RefreshMonitorsAsync()
			})
		})

		// Sidebar + Content Split
		ui.Row().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			// Left Sidebar Navigation Rail
			ui.Column().Style(s.Dynamic(func() s.Attr {
				p := a.pal(isContextVibrant())
				return s.Of(
					s.Width(216),
					s.Height(s.Fill),
					s.Padding(12, 10),
					s.Gap(4),
					s.Background(p.SidebarBg),
					s.BorderWidth(0, 1, 0, 0),
					s.BorderColor(p.Border),
				)
			})).Children(func() {
				for _, item := range nav {
					it := item
					ui.ButtonBase().Label(a.T(it.labelKey)).Style(s.Dynamic(func() s.Attr {
						p := a.pal(false)
						isActive := a.ActiveTab.Get() == it.idx
						bg := s.RGBA(0, 0, 0, 0)
						fg := p.Text
						hoverBg := p.SurfaceHover
						if isActive {
							bg = p.SurfaceAlt
							hoverBg = p.SurfaceAlt
						}
						return s.Of(
							s.Width(s.Fill),
							s.Padding(8, 10),
							s.Radius(6),
							s.Align(s.Center),
							s.Justify(s.Start),
							s.Gap(10),
							s.Background(bg),
							s.TextColor(fg),
							s.Cursor(s.CursorPointer),
							s.Hover(s.Background(hoverBg)),
							s.Pressed(s.Background(p.SurfacePressed)),
						)
					})).OnClick(func() {
						a.ResumeHotkeysIfPaused()
						a.ActiveTab.Set(it.idx)
					}).Children(func() {
						ui.Box().Style(s.Dynamic(func() s.Attr {
							p := a.pal(false)
							cPill := s.RGBA(0, 0, 0, 0)
							if a.ActiveTab.Get() == it.idx {
								cPill = p.Accent
							}
							return s.Of(s.Width(3), s.Height(16), s.Radius(2), s.Background(cPill))
						}))
						ui.Icon(it.icon).Style(s.Dynamic(func() s.Attr {
							p := a.pal(false)
							fg := p.Muted
							if a.ActiveTab.Get() == it.idx {
								fg = p.Accent
							}
							return s.Of(s.Width(15), s.Height(15), s.TextColor(fg))
						}))
						ui.Text(a.T(it.labelKey)).Style(s.Dynamic(func() s.Attr {
							fw := s.Regular
							if a.ActiveTab.Get() == it.idx {
								fw = s.Semibold
							}
							return s.Of(s.FontSize(13), s.FontWeight(fw))
						}))
					})
				}

				ui.Spacer()
				ui.ButtonBase().Style(s.Dynamic(func() s.Attr {
					p := a.pal(false)
					return s.Of(
						s.Width(s.Fill),
						s.Padding(8, 12),
						s.Radius(6),
						s.Justify(s.Start),
						s.Background(s.RGBA(0, 0, 0, 0)),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(p.SurfaceHover)),
					)
				})).OnClick(func() {
					a.ResumeHotkeysIfPaused()
					a.ActiveTab.Set(5)
				}).Children(func() {
					ui.Text("v" + updater.CurrentVersion + " · Go + MyGo").Style(s.Dynamic(func() s.Attr {
						return s.Of(s.FontSize(11), s.TextColor(a.pal(false).Muted))
					}))
				})
			})

			// Right Content ScrollView
			ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill), s.Padding(24, 28)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MaxWidth(720), s.Gap(12)).Children(func() {
					ui.Text(func() string {
						_ = a.LangName.Get()
						for _, item := range nav {
							if item.idx == a.ActiveTab.Get() {
								return i18n.T(item.labelKey)
							}
						}
						return i18n.T("tab.general")
					}).Style(s.Dynamic(func() s.Attr {
						p := a.pal(false)
						return s.Of(s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(p.Text), s.PaddingBottom(4))
					}))

					ui.DynamicOn(a.ActiveTab.Get, func(tab int) {
						switch tab {
						case 0:
							a.tabGeneral()
						case 1:
							a.tabMonitors()
						case 2:
							a.tabDDC()
						case 3:
							a.tabAutomation()
						case 4:
							a.tabHotkeys()
						default:
							a.tabAdvanced()
						}
					})
				})
			})
		})
	})
}

func (a *App) toastSaved() {
	if c := ui.Current(); c != nil {
		c.Toast(i18n.T("settings.save_ok"))
	}
}

func (a *App) toastError(err error) {
	if err == nil {
		return
	}
	if c := ui.Current(); c != nil {
		c.Toast(err.Error())
	}
}

func (a *App) toastErrorKey(key string) {
	if c := ui.Current(); c != nil {
		c.Toast(i18n.T(key))
	}
}

func (a *App) tabGeneral() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		sectionHeader(a, "settings.section.appearance")
		settingCard(a, "settings.language", "", func() {
			segmentedPills(a, a.LangName, []pillOption[string]{
				{labelKey: "settings.lang.system", value: "system"},
				{labelKey: "settings.lang.zh", value: "zh"},
				{labelKey: "settings.lang.en", value: "en"},
			}, func(v string) {
				i18n.SetLanguage(v)
				a.Cfg.WithLock(func(c *config.Config) { c.Language = v })
				a.scheduleConfigSave()
				a.postMu.Lock()
				w := a.settingsWin
				a.postMu.Unlock()
				if w != nil && !w.IsDestroyed() {
					w.SetTitle("Go Twinkle Tray - " + i18n.T("tray.settings"))
				}
			})
		})

		settingCard(a, "settings.theme", "", func() {
			segmentedPills(a, a.ThemeName, []pillOption[string]{
				{labelKey: "settings.theme.system", value: "system"},
				{labelKey: "settings.theme.dark", value: "dark"},
				{labelKey: "settings.theme.light", value: "light"},
			}, func(v string) {
				SyncMyGoTheme(v)
				a.Cfg.WithLock(func(c *config.Config) { c.Theme = v })
				a.scheduleConfigSave()
			})
		})

		settingCard(a, "settings.material", "", func() {
			segmentedPills(a, a.PanelMaterial, []pillOption[string]{
				{labelKey: "settings.material.mica", value: "mica"},
				{labelKey: "settings.material.acrylic", value: "acrylic"},
				{labelKey: "settings.material.solid", value: "solid"},
			}, func(v string) {
				a.Cfg.WithLock(func(c *config.Config) { c.PanelMaterial = v })
				a.scheduleConfigSave()
			})
		})

		sectionHeader(a, "settings.section.behavior")
		switchCard(a, "settings.autostart", "", a.AutoStart, func(v bool) {
			_ = winapi.SetAutoStartWithPriority(v, a.AutoStartHighPrio.Peek())
			a.Cfg.WithLock(func(c *config.Config) { c.AutoStart = v })
			a.scheduleConfigSave()
		})
		switchCard(a, "settings.autostart.priority", "", a.AutoStartHighPrio, func(v bool) {
			if a.AutoStart.Peek() {
				_ = winapi.SetAutoStartWithPriority(true, v)
			}
			a.Cfg.WithLock(func(c *config.Config) { c.AutoStartHighPrio = v })
			a.scheduleConfigSave()
		})
		switchCard(a, "settings.restore", "", a.RestoreFromConfig, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.RestoreFromConfig = v })
			a.scheduleConfigSave()
		})
		switchCard(a, "settings.osd", "", a.OsdEnabled, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.OsdEnabled = v })
			a.scheduleConfigSave()
		})
		settingCard(a, "settings.taskbar_gap", "", func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(a.TaskbarGap).Style(s.Width(80))
				ui.Button(a.T("btn.save")).OnClick(func() {
					gap, err := strconv.Atoi(strings.TrimSpace(a.TaskbarGap.Peek()))
					if err != nil || gap < 0 || gap > 100 {
						cur := a.Cfg.Snapshot()
						a.TaskbarGap.Set(fmt.Sprintf("%d", cur.TaskbarGap))
						a.toastErrorKey("settings.err.invalid_number")
						return
					}
					a.Cfg.WithLock(func(c *config.Config) { c.TaskbarGap = gap })
					a.scheduleConfigSave()
					a.toastSaved()
				})
			})
		})
		switchCard(a, "settings.kill_idle", "", a.KillWhenIdle, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.KillWhenIdle = v })
			a.scheduleConfigSave()
		})
		settingCard(a, "settings.kill_idle_min", "", func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(a.KillWhenIdleMin).Style(s.Width(80))
				ui.Button(a.T("btn.save")).OnClick(func() {
					m, err := strconv.Atoi(strings.TrimSpace(a.KillWhenIdleMin.Peek()))
					if err != nil || m <= 0 || m > 1440 {
						cur := a.Cfg.Snapshot()
						a.KillWhenIdleMin.Set(fmt.Sprintf("%d", cur.KillWhenIdleMinutes))
						a.toastErrorKey("settings.err.invalid_number")
						return
					}
					a.Cfg.WithLock(func(c *config.Config) { c.KillWhenIdleMinutes = m })
					a.scheduleConfigSave()
					a.toastSaved()
				})
			})
		})

		troubleshootOpen := ui.NewSignal(false)
		settingCard(a, "settings.section.troubleshoot", "", func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Button(a.T("settings.adv.open_config")).OnClick(func() {
					winapi.OpenFolderInExplorer(filepath.Dir(config.ConfigPath()))
				})
				ui.Button(a.T("flyout.more")).OnClick(func() {
					troubleshootOpen.Update(func(v bool) bool { return !v })
				})
			})
		})
		ui.Show(troubleshootOpen, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				switchCard(a, "settings.adv.logging", "", a.Logging, func(v bool) {
					a.Cfg.WithLock(func(c *config.Config) { c.Logging = v })
					a.scheduleConfigSave()
				})
				switchCard(a, "settings.adv.disable_mouse", "", a.DisableMouseEvents, func(v bool) {
					a.Cfg.WithLock(func(c *config.Config) { c.DisableMouseEvents = v })
					a.scheduleConfigSave()
				})
				switchCard(a, "settings.adv.disable_wmi", "", a.DisableWmi, func(v bool) {
					a.Cfg.WithLock(func(c *config.Config) { c.DisableWmi = v })
					a.scheduleConfigSave()
					a.RefreshMonitorsAsync()
				})
				switchCard(a, "settings.adv.disable_win32", "", a.DisableWin32, func(v bool) {
					a.Cfg.WithLock(func(c *config.Config) { c.DisableWin32 = v })
					a.scheduleConfigSave()
					a.RefreshMonitorsAsync()
				})
				switchCard(a, "settings.adv.disable_throttle", "", a.DisableThrottling, func(v bool) {
					a.Cfg.WithLock(func(c *config.Config) { c.DisableThrottling = v })
					a.scheduleConfigSave()
				})
				switchCard(a, "settings.adv.disable_refresh", "", a.DisableAutoRefresh, func(v bool) {
					a.Cfg.WithLock(func(c *config.Config) { c.DisableAutoRefresh = v })
					a.scheduleConfigSave()
				})
				switchCard(a, "settings.adv.disable_apply", "", a.DisableAutoApply, func(v bool) {
					a.Cfg.WithLock(func(c *config.Config) { c.DisableAutoApply = v })
					a.scheduleConfigSave()
				})
			})
		})
	})
}

func (a *App) tabMonitors() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		ui.Dynamic(func() {
			_ = a.MonitorsRev.Get()
			mons := a.GetMonitors()
			snap := a.Cfg.Snapshot()

			ui.Text(func() string {
				_ = a.LangName.Get()
				return i18n.Tf("settings.monitors.count", len(mons))
			}).Style(s.Dynamic(func() s.Attr {
				return s.Of(s.FontSize(12), s.TextColor(a.pal(false).Muted))
			}))

			if len(mons) == 0 {
				settingCard(a, "flyout.no_monitors", "flyout.no_monitors_sub", func() {
					ui.Button(a.T("flyout.refresh")).OnClick(func() { a.RefreshMonitorsAsync() })
				})
			}

			for idx, mon := range mons {
				m := mon
				monIdx := idx
				ov := snap.Overrides[m.ID]
				nameSig := ui.NewSignal(ov.CustomName)
				maxInit := ov.Max
				if maxInit <= 0 || maxInit > 100 {
					maxInit = 100
				}
				minSig := ui.NewSignal(fmt.Sprintf("%d", ov.Min))
				maxSig := ui.NewSignal(fmt.Sprintf("%d", maxInit))
				remapSig := ui.NewSignal(ov.RemapBreakpoints)
				swSig := ui.NewSignal(ov.SoftwarePrimary)
				sdrSig := ui.NewSignal(ov.SdrWhitePrimary)
				hiddenSig := ui.NewSignal(ov.Hidden)
				invertSig := ui.NewSignal(ov.Invert)
				extendMinSig := ui.NewSignal(ov.ExtendMin)
				normSig := ui.NewSignal(ov.Normalize)
				hideContrastSig := ui.NewSignal(ov.HideContrast)
				hideVolumeSig := ui.NewSignal(ov.HideVolume)
				hideInputSig := ui.NewSignal(ov.HideInput)

				ui.Column().Style(s.Dynamic(func() s.Attr {
					p := a.pal(isContextVibrant())
					return s.Of(
						s.Width(s.Fill),
						s.Padding(16),
						s.Gap(10),
						s.Radius(10),
						s.Background(p.Surface),
						s.BorderWidth(1),
						s.BorderColor(p.Border),
					)
				})).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Icon(iconMonitor).Style(s.Dynamic(func() s.Attr {
							return s.Of(s.Width(16), s.Height(16), s.TextColor(a.pal(false).Accent))
						}))
						ui.Text(fmt.Sprintf("%s (%s)", a.DisplayName(m), m.GdiName)).Style(s.Dynamic(func() s.Attr {
							return s.Of(s.Grow(1), s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(a.pal(false).Text))
						}))
						if m.HdrEnabled {
							ui.Box().Style(s.Dynamic(func() s.Attr {
								p := a.pal(false)
								return s.Of(s.Padding(2, 6), s.Radius(4), s.Background(p.AccentSoft), s.BorderWidth(1), s.BorderColor(p.AccentBorder))
							})).Children(func() {
								ui.Text("HDR").Style(s.Dynamic(func() s.Attr {
									return s.Of(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(a.pal(false).Accent))
								}))
							})
						}
						ui.Box().Style(s.Dynamic(func() s.Attr {
							p := a.pal(false)
							return s.Of(s.Padding(2, 8), s.Radius(4), s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.Border))
						})).Children(func() {
							ui.Text(strings.ToUpper(string(m.Backend))).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(a.pal(false).Muted))
							}))
						})
						if len(mons) > 1 {
							ui.Button("↑").Tooltip(a.T("settings.monitor.move_up")).Disabled(monIdx == 0).Style(s.Padding(2, 8), s.FontSize(11)).OnClick(func() {
								a.MoveMonitor(m.ID, -1)
							})
							ui.Button("↓").Tooltip(a.T("settings.monitor.move_down")).Disabled(monIdx == len(mons)-1).Style(s.Padding(2, 8), s.FontSize(11)).OnClick(func() {
								a.MoveMonitor(m.ID, 1)
							})
						}
					})

					settingCard(a, "settings.monitor.custom_name", "", func() {
						ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
							ui.TextInput(nameSig).Placeholder(a.T("settings.monitor.custom_name_ph")).Style(s.Width(180))
							ui.Button(a.T("btn.save")).OnClick(func() {
								a.Cfg.WithLock(func(c *config.Config) {
									o := c.Overrides[m.ID]
									o.CustomName = strings.TrimSpace(nameSig.Peek())
									c.Overrides[m.ID] = o
								})
								a.scheduleConfigSave()
								a.ForceStructureRefresh()
								a.scheduleRefreshTrayTooltip()
								a.toastSaved()
							})
						})
					})

					settingCard(a, "settings.monitor.range", "", func() {
						ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.TextInput(minSig).Style(s.Width(58))
							ui.Text("~").Style(s.Dynamic(func() s.Attr {
								return s.Of(s.FontSize(12), s.TextColor(a.pal(false).Muted))
							}))
							ui.TextInput(maxSig).Style(s.Width(58))
							ui.Button(a.T("btn.save")).OnClick(func() {
								minV, err1 := strconv.Atoi(strings.TrimSpace(minSig.Peek()))
								maxV, err2 := strconv.Atoi(strings.TrimSpace(maxSig.Peek()))
								if err1 != nil || err2 != nil || minV < 0 || maxV > 100 || minV >= maxV {
									curO := a.Cfg.Snapshot().Overrides[m.ID]
									curMax := curO.Max
									if curMax <= 0 || curMax > 100 {
										curMax = 100
									}
									minSig.Set(fmt.Sprintf("%d", curO.Min))
									maxSig.Set(fmt.Sprintf("%d", curMax))
									a.toastErrorKey("settings.err.invalid_range")
									return
								}
								a.Cfg.WithLock(func(c *config.Config) {
									o := c.Overrides[m.ID]
									o.Min = minV
									o.Max = maxV
									c.Overrides[m.ID] = o
								})
								a.scheduleConfigSave()
								a.ReapplyMonitorBrightness(m.ID)
								a.toastSaved()
							})
						})
					})

					settingCard(a, "settings.monitor.remap", "", func() {
						ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
							ui.TextInput(remapSig).Placeholder(a.T("settings.monitor.remap_ph")).Style(s.Width(210))
							ui.Button(a.T("btn.save")).OnClick(func() {
								a.Cfg.WithLock(func(c *config.Config) {
									o := c.Overrides[m.ID]
									o.RemapBreakpoints = strings.TrimSpace(remapSig.Peek())
									c.Overrides[m.ID] = o
								})
								a.scheduleConfigSave()
								a.ReapplyMonitorBrightness(m.ID)
								a.toastSaved()
							})
						})
					})

					switchCard(a, "settings.monitor.software", "", swSig, func(v bool) {
						a.Cfg.WithLock(func(c *config.Config) {
							o := c.Overrides[m.ID]
							o.SoftwarePrimary = v
							c.Overrides[m.ID] = o
						})
						a.scheduleConfigSave()
						a.ReapplyMonitorBrightness(m.ID)
					})

					if m.SdrWhiteSupported {
						switchCard(a, "settings.monitor.sdr_primary", "", sdrSig, func(v bool) {
							a.Cfg.WithLock(func(c *config.Config) {
								o := c.Overrides[m.ID]
								o.SdrWhitePrimary = v
								c.Overrides[m.ID] = o
							})
							a.scheduleConfigSave()
							a.ReapplyMonitorBrightness(m.ID)
							a.ForceStructureRefresh()
						})
					}

					switchCard(a, "settings.monitor.hidden", "", hiddenSig, func(v bool) {
						a.Cfg.WithLock(func(c *config.Config) {
							o := c.Overrides[m.ID]
							o.Hidden = v
							c.Overrides[m.ID] = o
						})
						a.scheduleConfigSave()
						a.ForceStructureRefresh()
					})

					switchCard(a, "settings.monitor.invert", "", invertSig, func(v bool) {
						a.Cfg.WithLock(func(c *config.Config) {
							o := c.Overrides[m.ID]
							o.Invert = v
							c.Overrides[m.ID] = o
						})
						a.scheduleConfigSave()
						a.ForceStructureRefresh()
					})

					switchCard(a, "settings.monitor.extend_min", "", extendMinSig, func(v bool) {
						a.Cfg.WithLock(func(c *config.Config) {
							o := c.Overrides[m.ID]
							o.ExtendMin = v
							c.Overrides[m.ID] = o
						})
						a.scheduleConfigSave()
						a.ReapplyMonitorBrightness(m.ID)
					})

					switchCard(a, "settings.monitor.normalize", "", normSig, func(v bool) {
						a.Cfg.WithLock(func(c *config.Config) {
							o := c.Overrides[m.ID]
							o.Normalize = v
							c.Overrides[m.ID] = o
						})
						a.scheduleConfigSave()
						a.ReapplyMonitorBrightness(m.ID)
					})

					if m.HasContrast {
						switchCard(a, "settings.monitor.hide_contrast", "", hideContrastSig, func(v bool) {
							a.Cfg.WithLock(func(c *config.Config) {
								o := c.Overrides[m.ID]
								o.HideContrast = v
								c.Overrides[m.ID] = o
							})
							a.scheduleConfigSave()
							a.ForceStructureRefresh()
						})
					}
					if m.HasVolume {
						switchCard(a, "settings.monitor.hide_volume", "", hideVolumeSig, func(v bool) {
							a.Cfg.WithLock(func(c *config.Config) {
								o := c.Overrides[m.ID]
								o.HideVolume = v
								c.Overrides[m.ID] = o
							})
							a.scheduleConfigSave()
							a.ForceStructureRefresh()
						})
					}
					if len(m.InputSources) > 0 {
						switchCard(a, "settings.monitor.hide_input", "", hideInputSig, func(v bool) {
							a.Cfg.WithLock(func(c *config.Config) {
								o := c.Overrides[m.ID]
								o.HideInput = v
								c.Overrides[m.ID] = o
							})
							a.scheduleConfigSave()
							a.ForceStructureRefresh()
						})
					}
				})
			}
		})

		switchCard(a, "settings.monitor.link_levels", "", a.LinkLevels, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.LinkLevels = v })
			a.scheduleConfigSave()
		})

		// Profiles Section
		sectionHeader(a, "profile.title")
		profNameSig := ui.NewSignal("")
		settingCard(a, "profile.capture", "", func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(profNameSig).Placeholder(a.T("profile.name_ph")).Style(s.Width(190))
				ui.PrimaryButton(a.T("btn.save")).OnClick(func() {
					a.CaptureProfile(profNameSig.Peek())
					profNameSig.Set("")
					a.toastSaved()
				})
			})
		})
		ui.Dynamic(func() {
			_ = a.ProfilesRev.Get()
			_ = a.LangName.Get()
			curSnap := a.Cfg.Snapshot()
			if len(curSnap.Profiles) == 0 {
				ui.Text(a.T("profile.empty")).Style(s.Dynamic(func() s.Attr {
					return s.Of(s.FontSize(12), s.TextColor(a.pal(false).Muted))
				}))
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				for idx, prof := range curSnap.Profiles {
					i := idx
					pName := prof.Name
					cnt := len(prof.Brightness)
					settingCardRaw(a, func() string { return pName }, func() string {
						_ = a.LangName.Get()
						return i18n.Tf("profile.displays_count", cnt)
					}, true, func() {
						ui.Row().Style(s.Gap(6)).Children(func() {
							ui.Button(a.T("profile.apply")).OnClick(func() { a.ApplyProfile(i) })
							ui.Button(a.T("profile.delete")).OnClick(func() { a.DeleteProfile(i) })
						})
					})
				}
			})
		})
	})
}

func (a *App) tabDDC() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		sectionHeader(a, "settings.section.power")
		settingCard(a, "settings.turnoff.mode", "", func() {
			segmentedPills(a, a.TurnOffMode, []pillOption[config.TurnOffMode]{
				{labelKey: "settings.turnoff.windows", value: config.TurnOffWindows},
				{labelKey: "settings.turnoff.ddc", value: config.TurnOffDdc},
				{labelKey: "settings.turnoff.both", value: config.TurnOffBoth},
			}, func(v config.TurnOffMode) {
				a.Cfg.WithLock(func(c *config.Config) { c.TurnOffMode = v })
				a.scheduleConfigSave()
			})
		})

		settingCard(a, "settings.ddc.power_val", "", func() {
			segmentedPills(a, a.DdcPowerOffValue, []pillOption[uint32]{
				{rawLabel: "0x04 (4)", value: 4},
				{rawLabel: "0x05 (5)", value: 5},
				{rawLabel: "0x06 (6)", value: 6},
			}, func(val uint32) {
				a.Cfg.WithLock(func(c *config.Config) { c.DdcPowerOffValue = val })
				a.scheduleConfigSave()
			})
		})

		sectionHeader(a, "settings.section.inputblock")
		switchCard(a, "settings.blockinput", "settings.blockinput.desc", a.BlockInput, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.BlockInputOnTurnOff = v })
			a.scheduleConfigSave()
		})

		settingCard(a, "settings.blockinput.mode", "", func() {
			segmentedPills(a, a.BlockInputMode, []pillOption[config.InputBlockMode]{
				{labelKey: "settings.blockinput.all", value: config.BlockAll},
				{labelKey: "settings.blockinput.mouse", value: config.BlockMouseOnly},
			}, func(v config.InputBlockMode) {
				a.Cfg.WithLock(func(c *config.Config) { c.BlockInputMode = v })
				a.scheduleConfigSave()
			})
		})

		sectionHeader(a, "settings.section.ddc")
		switchCard(a, "settings.software_fallback", "", a.SoftwareFallback, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.UseSoftwareBrightnessFallback = v })
			a.scheduleConfigSave()
			a.RefreshMonitorsAsync()
		})
		switchCard(a, "settings.disable_highlevel", "", a.DisableHighLevel, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.DisableHighLevel = v })
			a.scheduleConfigSave()
			a.RefreshMonitorsAsync()
		})
		switchCard(a, "settings.disable_hdr", "", a.DisableHdr, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.DisableHdr = v })
			a.scheduleConfigSave()
			a.RefreshMonitorsAsync()
		})
		settingCard(a, "settings.ddc.vcp_wait", "", func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(a.CheckVcpWaitMs).Style(s.Width(90))
				ui.Button(a.T("btn.save")).OnClick(func() {
					ms, err := strconv.Atoi(strings.TrimSpace(a.CheckVcpWaitMs.Peek()))
					if err != nil || ms < 0 || ms > 5000 {
						cur := a.Cfg.Snapshot()
						a.CheckVcpWaitMs.Set(fmt.Sprintf("%d", cur.CheckVcpWaitMs))
						a.toastErrorKey("settings.err.invalid_number")
						return
					}
					a.Cfg.WithLock(func(c *config.Config) { c.CheckVcpWaitMs = ms })
					a.scheduleConfigSave()
					a.toastSaved()
				})
			})
		})
	})
}

func (a *App) tabAutomation() {
	solarRev := ui.NewSignal(0)
	ruleTimeSig := ui.NewSignal("22:00")
	rulePctSig := ui.NewSignal("30")

	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		sectionHeader(a, "settings.section.solar")
		settingCardRaw(a, a.T("settings.auto.solar_preview"), func() string {
			_ = solarRev.Get()
			_ = a.LangName.Get()
			snap := a.Cfg.Snapshot()
			now := time.Now()
			_, tzOff := now.Zone()
			ev := sun.Compute(now.Year(), int(now.Month()), now.Day(), snap.SunLat, snap.SunLon, float64(tzOff)/60.0)
			sr, ss := "--:--", "--:--"
			if ev.Sunrise != nil {
				sr = sun.FormatMinutes(*ev.Sunrise)
			}
			if ev.Sunset != nil {
				ss = sun.FormatMinutes(*ev.Sunset)
			}
			return fmt.Sprintf("%s %s · %s %s", i18n.T("settings.auto.sunrise"), sr, i18n.T("settings.auto.sunset"), ss)
		}, true, func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.TextInput(a.SunLat).Placeholder(a.T("settings.auto.lat")).Style(s.Width(76))
				ui.TextInput(a.SunLon).Placeholder(a.T("settings.auto.lon")).Style(s.Width(76))
				ui.Button(a.T("btn.save")).OnClick(func() {
					lat, err1 := strconv.ParseFloat(strings.TrimSpace(a.SunLat.Peek()), 64)
					lon, err2 := strconv.ParseFloat(strings.TrimSpace(a.SunLon.Peek()), 64)
					if err1 != nil || err2 != nil ||
						math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 ||
						math.IsNaN(lon) || math.IsInf(lon, 0) || lon < -180 || lon > 180 {
						cur := a.Cfg.Snapshot()
						a.SunLat.Set(fmt.Sprintf("%.2f", cur.SunLat))
						a.SunLon.Set(fmt.Sprintf("%.2f", cur.SunLon))
						a.toastErrorKey("settings.err.invalid_coords")
						return
					}
					a.Cfg.WithLock(func(c *config.Config) {
						c.SunLat = lat
						c.SunLon = lon
					})
					a.scheduleConfigSave()
					solarRev.Update(func(v int) int { return v + 1 })
					a.toastSaved()
				})
			})
		})

		sectionHeader(a, "settings.section.rules")
		switchCard(a, "settings.auto.enable", "", a.AutoEnabled, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.AdjustmentTimesEnabled = v })
			a.scheduleConfigSave()
		})
		settingCard(a, "settings.auto.rule_time", "", func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.TextInput(ruleTimeSig).Style(s.Width(115))
				ui.TextInput(rulePctSig).Placeholder(a.T("settings.auto.rule_pct")).Style(s.Width(58))
				ui.Button(a.T("btn.add")).OnClick(func() {
					spec := strings.TrimSpace(ruleTimeSig.Peek())
					pct, err := strconv.Atoi(strings.TrimSpace(rulePctSig.Peek()))
					cur := a.Cfg.Snapshot()
					now := time.Now()
					_, tzOff := now.Zone()
					solar := sun.Compute(now.Year(), int(now.Month()), now.Day(), cur.SunLat, cur.SunLon, float64(tzOff)/60.0)
					if err != nil || pct < 0 || pct > 100 {
						a.toastErrorKey("settings.err.invalid_rule")
						return
					}
					if _, ok := sun.ResolveRuleTime(spec, solar); !ok {
						a.toastErrorKey("settings.err.invalid_rule")
						return
					}
					if a.AddAdjustmentRule(spec, pct) {
						a.toastSaved()
					}
				})
			})
		})
		ui.Dynamic(func() {
			_ = a.RulesRev.Get()
			curSnap := a.Cfg.Snapshot()
			for idx, rule := range curSnap.AdjustmentRules {
				i := idx
				r := rule
				enSig := ui.NewSignal(r.Enabled)
				firstRule := true
				ui.Watch(func() bool { return enSig.Get() }, func(v, _ bool) {
					if firstRule {
						firstRule = false
						return
					}
					a.ToggleAdjustmentRule(i, v)
				})
				settingCardRaw(a, func() string { return r.Time }, func() string { return fmt.Sprintf("%d%%", r.Brightness) }, true, func() {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Switch(enSig, "")
						ui.Button(a.T("profile.delete")).OnClick(func() { a.DeleteAdjustmentRule(i) })
					})
				})
			}
		})

		sectionHeader(a, "settings.section.schedule")
		switchCard(a, "settings.auto.idle", "", a.IdleEnabled, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.IdleEnabled = v })
			a.scheduleConfigSave()
		})
		switchCard(a, "settings.auto.idle_fullscreen", "", a.IdleFullscreenSkip, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.IdleFullscreenSkip = v })
			a.scheduleConfigSave()
		})
		switchCard(a, "settings.auto.idle_media", "", a.IdleMediaSkip, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.IdleMediaSkip = v })
			a.scheduleConfigSave()
		})
		switchCard(a, "settings.auto.restart_wake", "", a.RestartOnWake, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.RestartOnWake = v })
			a.scheduleConfigSave()
		})
		switchCard(a, "settings.auto.lockscreen", "", a.DisableOnLock, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.DisableOnLockScreen = v })
			a.scheduleConfigSave()
		})
		settingCard(a, "settings.auto.idle_min", "", func() {
			ui.TextInput(a.IdleMinutes).Style(s.Width(100))
		})
		settingCard(a, "settings.auto.idle_pct", "", func() {
			ui.TextInput(a.IdlePercent).Style(s.Width(100))
		})
		settingCard(a, "settings.auto.idle_restore", "", func() {
			ui.TextInput(a.IdleRestoreSec).Style(s.Width(100))
		})
		settingCard(a, "settings.auto.hw_restore", "", func() {
			ui.TextInput(a.HwRestoreSec).Style(s.Width(100))
		})
		settingCard(a, "settings.auto.wake_restore", "", func() {
			ui.TextInput(a.WakeRestoreSec).Style(s.Width(100))
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.PaddingTop(4)).Children(func() {
			ui.PrimaryButton(a.T("btn.save")).Style(s.Padding(8, 20)).OnClick(func() {
				m, err1 := strconv.Atoi(strings.TrimSpace(a.IdleMinutes.Peek()))
				p, err2 := strconv.Atoi(strings.TrimSpace(a.IdlePercent.Peek()))
				ir, err3 := strconv.Atoi(strings.TrimSpace(a.IdleRestoreSec.Peek()))
				hr, err4 := strconv.Atoi(strings.TrimSpace(a.HwRestoreSec.Peek()))
				wr, err5 := strconv.Atoi(strings.TrimSpace(a.WakeRestoreSec.Peek()))
				if err1 != nil || m <= 0 || m > 1440 ||
					err2 != nil || p < 0 || p > 100 ||
					err3 != nil || ir < 0 || ir > 60 ||
					err4 != nil || hr < 0 || hr > 60 ||
					err5 != nil || wr < 0 || wr > 60 {
					cur := a.Cfg.Snapshot()
					a.IdleMinutes.Set(fmt.Sprintf("%d", cur.IdleMinutes))
					a.IdlePercent.Set(fmt.Sprintf("%d", cur.IdlePercent))
					a.IdleRestoreSec.Set(fmt.Sprintf("%d", cur.IdleRestoreSeconds))
					a.HwRestoreSec.Set(fmt.Sprintf("%d", cur.HardwareRestoreSeconds))
					a.WakeRestoreSec.Set(fmt.Sprintf("%d", cur.WakeRestoreSeconds))
					a.toastErrorKey("settings.err.invalid_number")
					return
				}
				a.Cfg.WithLock(func(c *config.Config) {
					c.IdleMinutes = m
					c.IdlePercent = p
					c.IdleRestoreSeconds = ir
					c.HardwareRestoreSeconds = hr
					c.WakeRestoreSeconds = wr
				})
				a.scheduleConfigSave()
				a.toastSaved()
			})
		})
	})
}

func (a *App) tabHotkeys() {
	newCombo := ui.NewSignal("Ctrl+Alt+N")
	newAction := ui.NewSignal("toggle_night_light")
	newTarget := ui.NewSignal("")
	newArg := ui.NewSignal("")

	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		sectionHeader(a, "settings.section.global_hk")
		switchCard(a, "settings.hotkeys.enable", "settings.hotkeys.desc", a.HotkeysEnabled, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.HotkeysEnabled = v })
			a.scheduleConfigSave()
			a.ReloadHotkeys()
		})
		settingCard(a, "settings.hotkeys.inc", "", func() {
			hotkeyRecorder(a, a.HotkeyInc)
		})
		settingCard(a, "settings.hotkeys.dec", "", func() {
			hotkeyRecorder(a, a.HotkeyDec)
		})
		settingCard(a, "settings.hotkeys.off", "", func() {
			hotkeyRecorder(a, a.HotkeyOff)
		})
		ui.Effect(func() {
			inc := a.HotkeyInc.Get()
			dec := a.HotkeyDec.Get()
			off := a.HotkeyOff.Get()
			cur := a.Cfg.Snapshot()
			if inc != cur.BrightnessIncreaseHotkey || dec != cur.BrightnessDecreaseHotkey || off != cur.TurnOffHotkey {
				a.Cfg.WithLock(func(c *config.Config) {
					c.BrightnessIncreaseHotkey = inc
					c.BrightnessDecreaseHotkey = dec
					c.TurnOffHotkey = off
				})
				a.scheduleConfigSave()
				a.MarkHotkeysResumedByEffect()
				a.ReloadHotkeys()
			}
		})
		settingCard(a, "settings.hotkeys.step", "", func() {
			ui.TextInput(a.HotkeyStep).Style(s.Width(100))
		})
		switchCard(a, "settings.hotkeys.break_link", "", a.HotkeysBreakLinked, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.HotkeysBreakLinked = v })
			a.scheduleConfigSave()
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.PaddingTop(2)).Children(func() {
			ui.PrimaryButton(a.T("btn.save")).Style(s.Padding(8, 20)).OnClick(func() {
				step, err := strconv.Atoi(strings.TrimSpace(a.HotkeyStep.Peek()))
				if err != nil || step <= 0 || step > 100 {
					cur := a.Cfg.Snapshot()
					a.HotkeyStep.Set(fmt.Sprintf("%d", cur.HotkeyStepSize))
					a.toastErrorKey("settings.err.invalid_number")
					return
				}
				a.Cfg.WithLock(func(c *config.Config) {
					c.BrightnessIncreaseHotkey = a.HotkeyInc.Peek()
					c.BrightnessDecreaseHotkey = a.HotkeyDec.Peek()
					c.TurnOffHotkey = a.HotkeyOff.Peek()
					c.HotkeyStepSize = step
				})
				a.scheduleConfigSave()
				a.ReloadHotkeys()
				a.toastSaved()
			})
		})

		sectionHeader(a, "settings.section.custom_hk")
		settingCard(a, "settings.hotkeys.action", "", func() {
			segmentedPills(a, newAction, []pillOption[string]{
				{labelKey: "settings.hotkeys.act.up", value: "brightness_up"},
				{labelKey: "settings.hotkeys.act.down", value: "brightness_down"},
				{labelKey: "settings.hotkeys.act.set", value: "set_brightness"},
				{labelKey: "settings.hotkeys.act.off", value: "turn_off"},
				{labelKey: "settings.hotkeys.act.night", value: "toggle_night_light"},
				{labelKey: "settings.hotkeys.act.profile", value: "next_profile"},
				{labelKey: "settings.hotkeys.act.apply_prof", value: "apply_profile"},
				{labelKey: "settings.hotkeys.act.input", value: "set_input"},
			}, func(string) {})
		})
		settingCard(a, "settings.hotkeys.target", "", func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
				hotkeyRecorder(a, newCombo)
				ui.TextInput(newTarget).Placeholder(a.T("settings.hotkeys.target_ph")).Style(s.Width(100))
				ui.TextInput(newArg).Placeholder(a.T("settings.hotkeys.arg")).Style(s.Width(120))
				ui.Button(a.T("btn.add")).OnClick(func() {
					if a.AddCustomHotkey(newCombo.Peek(), newAction.Peek(), newTarget.Peek(), newArg.Peek()) {
						a.toastSaved()
					}
				})
			})
		})
		ui.Dynamic(func() {
			_ = a.HotkeysRev.Get()
			curSnap := a.Cfg.Snapshot()
			for idx, hk := range curSnap.CustomHotkeys {
				i := idx
				b := hk
				settingCardRaw(a, func() string { return b.Combo }, func() string {
					_ = a.LangName.Get()
					label := localizedHotkeyAction(b.Action)
					if b.Arg != "" {
						label += " (" + b.Arg + ")"
					}
					if b.Target != "" {
						return label + " · " + b.Target
					}
					return label
				}, true, func() {
					ui.Button(a.T("profile.delete")).OnClick(func() { a.DeleteCustomHotkey(i) })
				})
			}
		})

		sectionHeader(a, "settings.section.tray_scroll")
		switchCard(a, "settings.scroll.enable", "", a.ScrollEnabled, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.IconScrollEnabled = v })
			a.scheduleConfigSave()
			a.ReloadTrayScroll()
		})
		switchCard(a, "settings.scroll.invert", "", a.InvertScroll, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.InvertScroll = v })
			a.scheduleConfigSave()
		})
		settingCard(a, "settings.scroll.step", "", func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(a.ScrollStep).Style(s.Width(90))
				ui.Button(a.T("btn.save")).OnClick(func() {
					step, err := strconv.Atoi(strings.TrimSpace(a.ScrollStep.Peek()))
					if err != nil || step <= 0 || step > 50 {
						cur := a.Cfg.Snapshot()
						a.ScrollStep.Set(fmt.Sprintf("%d", cur.IconScrollStepSize))
						a.toastErrorKey("settings.err.invalid_number")
						return
					}
					a.Cfg.WithLock(func(c *config.Config) {
						c.IconScrollStepSize = step
					})
					a.scheduleConfigSave()
					a.toastSaved()
				})
			})
		})
		settingCard(a, "settings.scroll.flyout_step", "", func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(a.FlyoutScrollStep).Style(s.Width(90))
				ui.Button(a.T("btn.save")).OnClick(func() {
					step, err := strconv.Atoi(strings.TrimSpace(a.FlyoutScrollStep.Peek()))
					if err != nil || step <= 0 || step > 50 {
						cur := a.Cfg.Snapshot()
						a.FlyoutScrollStep.Set(fmt.Sprintf("%d", cur.FlyoutScrollStepSize))
						a.toastErrorKey("settings.err.invalid_number")
						return
					}
					a.Cfg.WithLock(func(c *config.Config) {
						c.FlyoutScrollStepSize = step
					})
					a.scheduleConfigSave()
					a.toastSaved()
				})
			})
		})
	})
}

func localizedHotkeyAction(action string) string {
	switch action {
	case "brightness_up":
		return i18n.T("settings.hotkeys.act.up")
	case "brightness_down":
		return i18n.T("settings.hotkeys.act.down")
	case "set_brightness":
		return i18n.T("settings.hotkeys.act.set")
	case "turn_off", "toggle_power":
		return i18n.T("settings.hotkeys.act.off")
	case "toggle_night_light":
		return i18n.T("settings.hotkeys.act.night")
	case "next_profile":
		return i18n.T("settings.hotkeys.act.profile")
	case "apply_profile":
		return i18n.T("settings.hotkeys.act.apply_prof")
	case "set_input":
		return i18n.T("settings.hotkeys.act.input")
	default:
		return action
	}
}

func (a *App) tabAdvanced() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		sectionHeader(a, "settings.section.udp")
		switchCard(a, "settings.udp.enable", "", a.UdpEnabled, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.UdpEnabled = v })
			a.scheduleConfigSave()
			if err := a.ReloadUDP(); err != nil {
				a.toastError(err)
			}
		})
		switchCard(a, "settings.udp.remote", "", a.UdpRemote, func(v bool) {
			a.Cfg.WithLock(func(c *config.Config) { c.UdpRemote = v })
			a.scheduleConfigSave()
			if err := a.ReloadUDP(); err != nil {
				a.toastError(err)
			}
		})
		settingCard(a, "settings.udp.port", "", func() {
			ui.TextInput(a.UdpPort).Style(s.Width(110))
		})
		settingCard(a, "settings.udp.key", "", func() {
			ui.TextInput(a.UdpKey).Style(s.Width(180))
		})
		settingCard(a, "settings.adv.skip_reapply", "", func() {
			ui.TextInput(a.UserSkipReapply).Placeholder(a.T("settings.adv.skip_reapply_ph")).Style(s.Width(210))
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(a.T("settings.adv.reset")).OnClick(func() {
				a.ResetToDefaults()
				a.toastSaved()
			})
			ui.PrimaryButton(a.T("btn.save")).Style(s.Padding(8, 20)).OnClick(func() {
				port, err := strconv.Atoi(strings.TrimSpace(a.UdpPort.Peek()))
				if err != nil || port <= 0 || port > 65535 {
					cur := a.Cfg.Snapshot()
					a.UdpPort.Set(fmt.Sprintf("%d", cur.UdpPort))
					a.toastErrorKey("settings.err.invalid_port")
					return
				}
				a.Cfg.WithLock(func(c *config.Config) {
					c.UdpPort = port
					c.UdpKey = strings.TrimSpace(a.UdpKey.Peek())
					c.UserSkipReapply = strings.TrimSpace(a.UserSkipReapply.Peek())
				})
				a.scheduleConfigSave()
				if err := a.ReloadUDP(); err != nil {
					a.toastError(err)
					return
				}
				a.toastSaved()
			})
		})

		ui.Box().Style(s.Height(6))
		sectionHeader(a, "settings.section.updates")
		ui.Row().Style(s.Dynamic(func() s.Attr {
			p := a.pal(isContextVibrant())
			return s.Of(
				s.Width(s.Fill),
				s.Padding(13, 16),
				s.Align(s.Center),
				s.Gap(16),
				s.Radius(8),
				s.Background(p.Surface),
				s.BorderWidth(1),
				s.BorderColor(p.Border),
			)
		})).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
				ui.Text(func() string {
					return fmt.Sprintf("%s: v%s", a.T("settings.update.current")(), updater.CurrentVersion)
				}).Style(s.Dynamic(func() s.Attr {
					return s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(a.pal(false).Text))
				}))
				ui.Text(func() string {
					_ = a.LangName.Get()
					st := a.UpdateState.Get()
					switch st {
					case "checking":
						return i18n.T("settings.update.checking")
					case "uptodate":
						return i18n.T("settings.update.uptodate")
					case "available":
						return fmt.Sprintf(i18n.T("settings.update.available"), a.UpdateLatestVer.Get())
					case "downloading":
						return i18n.T("settings.update.downloading")
					case "error":
						return fmt.Sprintf(i18n.T("settings.update.failed"), a.UpdateError.Get())
					case "dl_error":
						return fmt.Sprintf(i18n.T("settings.update.dl_failed"), a.UpdateError.Get())
					default:
						return "GitHub: " + updater.DefaultRepo
					}
				}).Style(s.Dynamic(func() s.Attr {
					p := a.pal(false)
					fg := p.Muted
					switch a.UpdateState.Get() {
					case "available":
						fg = p.Accent
					case "error", "dl_error":
						fg = p.Danger
					}
					return s.Of(s.FontSize(11), s.TextColor(fg), s.LineHeight(1.35))
				}))
			})

			ui.DynamicOn(a.UpdateState.Get, func(st string) {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Button(a.T("settings.update.open_release")).OnClick(func() {
						a.OpenUpdateReleasePage()
					})
					switch st {
					case "available":
						ui.PrimaryButton(a.T("settings.update.install")).OnClick(func() {
							a.DownloadAndInstallUpdateAsync()
						})
					case "checking":
						ui.Button(a.T("settings.update.checking")).OnClick(func() {})
					case "downloading":
						ui.Button(a.T("settings.update.downloading")).OnClick(func() {})
					default:
						ui.PrimaryButton(a.T("settings.update.check")).OnClick(func() {
							a.CheckForUpdatesAsync()
						})
					}
				})
			})
		})
	})
}
