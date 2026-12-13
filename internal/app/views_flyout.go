package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"go-twinkle-tray/internal/config"
	"go-twinkle-tray/internal/ddc"
	"go-twinkle-tray/internal/winapi"
)

func (a *App) FlyoutView() {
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

	appBmp := decodeBitmap(a.IconPNG)

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).OnScroll(func(ev ui.ScrollEvent) bool {
		snap := a.Cfg.Snapshot()
		if snap.DisableMouseEvents {
			return false
		}
		if ev.DY == 0 {
			return false
		}
		step := snap.FlyoutScrollStepSize
		if step <= 0 {
			step = 5
		}
		delta := step
		if ev.DY < 0 {
			delta = -step
		}
		if snap.InvertScroll {
			delta = -delta
		}
		a.ChangeAllBrightness(delta, false)
		return true
	}).Children(func() {
		// Compact Fluent Header
		ui.Row().Style(s.Dynamic(func() s.Attr {
			p := a.pal(isContextVibrant())
			return s.Of(
				s.Width(s.Fill),
				s.Padding(11, 14, 10, 14),
				s.Align(s.Center),
				s.Gap(8),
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
			ui.Text(a.T("flyout.title")).Style(s.Dynamic(func() s.Attr {
				p := a.pal(false)
				return s.Of(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(p.Text))
			}))
			ui.Spacer()
			ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
				iconButton(a, iconLink, "flyout.link_tip", func() bool {
					return a.LinkLevels.Get()
				}, func() {
					next := !a.LinkLevels.Peek()
					a.LinkLevels.Set(next)
					a.Cfg.WithLock(func(cfg *config.Config) { cfg.LinkLevels = next })
					a.scheduleConfigSave()
				})
				iconButton(a, iconMoon, "flyout.night_light", nil, func() {
					go winapi.ToggleNightLight()
				})
				iconButton(a, iconPower, "flyout.turn_off_tip", nil, func() {
					a.TurnOffDisplays()
				})
				iconButton(a, iconRefresh, "flyout.refresh_tip", nil, func() {
					a.RefreshMonitorsAsync()
				})
				iconButton(a, iconSettings, "flyout.settings_tip", nil, func() {
					a.ShowSettingsWindow()
				})
			})
		})

		// Monitor Cards Scroll Area
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Padding(12), s.Gap(10)).Children(func() {
			ui.Dynamic(func() {
				_ = a.MonitorsRev.Get()
				mons := a.GetMonitors()
				snap := a.Cfg.Snapshot()
				var visible []winapi.MonitorState
				for _, m := range mons {
					if ov, ok := snap.Overrides[m.ID]; ok && ov.Hidden {
						continue
					}
					visible = append(visible, m)
				}
				if len(visible) == 0 {
					a.flyoutEmptyState()
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					for _, mon := range visible {
						m := mon
						a.monitorFlyoutCard(m, snap.Overrides[m.ID].Invert)
					}
					a.flyoutProfilesBar()
				})
			})
		})
	})
}

func (a *App) flyoutEmptyState() {
	ui.Column().Style(s.Dynamic(func() s.Attr {
		p := a.pal(isContextVibrant())
		return s.Of(
			s.Width(s.Fill),
			s.Padding(26, 18),
			s.Align(s.Center),
			s.Gap(10),
			s.Radius(10),
			s.Background(p.Surface),
			s.BorderWidth(1),
			s.BorderColor(p.Border),
		)
	})).Children(func() {
		ui.Icon(iconMonitor).Style(s.Dynamic(func() s.Attr {
			return s.Of(s.Width(28), s.Height(28), s.TextColor(a.pal(false).Muted))
		}))
		ui.Text(a.T("flyout.no_monitors")).Style(s.Dynamic(func() s.Attr {
			p := a.pal(false)
			return s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(p.Text))
		}))
		ui.Text(a.T("flyout.no_monitors_sub")).Style(s.Dynamic(func() s.Attr {
			p := a.pal(false)
			return s.Of(s.FontSize(11), s.TextColor(p.Muted), s.TextAlign(s.Center), s.LineHeight(1.4))
		}))
		ui.Button(a.T("flyout.refresh")).Style(s.MarginTop(4)).OnClick(func() {
			a.RefreshMonitorsAsync()
		})
	})
}

func (a *App) flyoutProfilesBar() {
	ui.Dynamic(func() {
		_ = a.ProfilesRev.Get()
		_ = a.LangName.Get()
		snap := a.Cfg.Snapshot()
		if len(snap.Profiles) == 0 {
			return
		}
		ui.Row().Style(s.Dynamic(func() s.Attr {
			p := a.pal(isContextVibrant())
			return s.Of(
				s.Width(s.Fill),
				s.Padding(8, 12),
				s.Align(s.Center),
				s.Gap(6),
				s.Wrap(true),
				s.Radius(10),
				s.Background(p.Surface),
				s.BorderWidth(1),
				s.BorderColor(p.Border),
			)
		})).Children(func() {
			ui.Text(a.T("profile.title")).Style(s.Dynamic(func() s.Attr {
				return s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(a.pal(false).Muted))
			}))
			for idx, prof := range snap.Profiles {
				i := idx
				name := prof.Name
				ui.ButtonBase().Label(name).Style(s.Dynamic(func() s.Attr {
					p := a.pal(false)
					return s.Of(
						s.Padding(3, 9),
						s.Radius(5),
						s.Background(p.SurfaceAlt),
						s.BorderWidth(1),
						s.BorderColor(p.Border),
						s.TextColor(p.Text),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(p.SurfaceHover)),
						s.Pressed(s.Background(p.SurfacePressed)),
					)
				})).OnClick(func() {
					a.ApplyProfile(i)
				}).Children(func() {
					ui.Text(name).Style(s.FontSize(11), s.FontWeight(s.Medium))
				})
			}
		})
	})
}

func (a *App) monitorFlyoutCard(m winapi.MonitorState, inverted bool) {
	sig := a.GetMonitorSignals(m.ID)
	snap := a.Cfg.Snapshot()
	ov := snap.Overrides[m.ID]
	showContrast := m.HasContrast && !ov.HideContrast
	showVolume := m.HasVolume && !ov.HideVolume
	showInputs := len(m.InputSources) > 0 && !ov.HideInput
	showSdrSlider := m.SdrWhiteSupported && !ov.SdrWhitePrimary
	hasExtras := showContrast || showVolume || showSdrSlider || showInputs

	sliderBrightness := sig.Brightness
	if inverted {
		sliderBrightness = ui.NewSignal(float64(100 - int(sig.Brightness.Peek()+0.5)))
		firstSlider := true
		ui.Watch(func() int { return int(sliderBrightness.Get() + 0.5) }, func(iv, _ int) {
			if firstSlider {
				firstSlider = false
				return
			}
			actual := 100 - iv
			if actual != int(sig.Brightness.Peek()+0.5) {
				a.SetBrightnessByID(m.ID, actual, false)
			}
		})
		firstMirror := true
		ui.Watch(func() int { return int(sig.Brightness.Get() + 0.5) }, func(b, _ int) {
			if firstMirror {
				firstMirror = false
				return
			}
			mirrored := 100 - b
			if int(sliderBrightness.Peek()+0.5) != mirrored {
				sliderBrightness.Set(float64(mirrored))
			}
		})
	} else {
		firstB := true
		ui.Watch(func() int { return int(sig.Brightness.Get() + 0.5) }, func(iv, _ int) {
			if firstB {
				firstB = false
				return
			}
			a.SetBrightnessByID(m.ID, iv, false)
		})
	}
	if m.HasContrast {
		firstC := true
		ui.Watch(func() int { return int(sig.Contrast.Get() + 0.5) }, func(iv, _ int) {
			if firstC {
				firstC = false
				return
			}
			a.SetContrastByID(m.ID, iv)
		})
	}
	if m.HasVolume {
		firstV := true
		ui.Watch(func() int { return int(sig.Volume.Get() + 0.5) }, func(iv, _ int) {
			if firstV {
				firstV = false
				return
			}
			a.SetVolumeByID(m.ID, iv)
		})
	}
	if showSdrSlider {
		firstS := true
		ui.Watch(func() int { return int(sig.SdrWhite.Get() + 0.5) }, func(iv, _ int) {
			if firstS {
				firstS = false
				return
			}
			a.SetSDRWhiteByID(m.ID, iv)
		})
	}

	ui.Column().Style(s.Dynamic(func() s.Attr {
		p := a.pal(isContextVibrant())
		return s.Of(
			s.Width(s.Fill),
			s.Padding(12, 14),
			s.Gap(8),
			s.Radius(10),
			s.Background(p.Surface),
			s.BorderWidth(1),
			s.BorderColor(p.Border),
		)
	})).Children(func() {
		// Header: Monitor Icon + Name + Backend Tag + Optional Expand Chevron
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Icon(iconMonitor).Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Width(14), s.Height(14), s.TextColor(a.pal(false).Muted))
			}))
			ui.Text(a.DisplayName(m)).Style(s.Dynamic(func() s.Attr {
				p := a.pal(false)
				return s.Of(s.Grow(1), s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(p.Text))
			}))
			if m.HdrEnabled {
				ui.Box().Style(s.Dynamic(func() s.Attr {
					p := a.pal(false)
					return s.Of(
						s.Padding(2, 6),
						s.Radius(4),
						s.Background(p.AccentSoft),
						s.BorderWidth(1),
						s.BorderColor(p.AccentBorder),
					)
				})).Children(func() {
					ui.Text("HDR").Style(s.Dynamic(func() s.Attr {
						return s.Of(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(a.pal(false).Accent))
					}))
				})
			}
			ui.Box().Style(s.Dynamic(func() s.Attr {
				p := a.pal(false)
				return s.Of(
					s.Padding(2, 6),
					s.Radius(4),
					s.Background(p.SurfaceAlt),
					s.BorderWidth(1),
					s.BorderColor(p.Border),
				)
			})).Children(func() {
				ui.Text(strings.ToUpper(string(m.Backend))).Style(s.Dynamic(func() s.Attr {
					return s.Of(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(a.pal(false).Muted))
				}))
			})
			if hasExtras {
				ui.ButtonBase().
					Label(a.T("flyout.more")).
					Tooltip(a.T("flyout.more")).
					Style(s.Dynamic(func() s.Attr {
						p := a.pal(false)
						return s.Of(
							s.Width(24),
							s.Height(24),
							s.Radius(5),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.TextColor(p.Muted),
							s.Cursor(s.CursorPointer),
							s.Hover(s.Background(p.SurfaceHover)),
							s.Pressed(s.Background(p.SurfacePressed)),
						)
					})).
					OnClick(func() {
						sig.Expanded.Update(func(v bool) bool { return !v })
					}).
					Children(func() {
						ui.Icon(func() *ui.SVG {
							if sig.Expanded.Get() {
								return iconChevronDown
							}
							return iconChevronRight
						}).Style(s.Width(13), s.Height(13))
					})
			}
		})

		// Primary Hero Brightness Row
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Icon(iconSun).Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Width(16), s.Height(16), s.TextColor(a.pal(false).Accent))
			}))
			fluentSlider(a, sliderBrightness, 0, 100, a.DisplayName(m))
			ui.Text(func() string {
				return fmt.Sprintf("%d%%", int(sig.Brightness.Get()+0.5))
			}).Style(s.Dynamic(func() s.Attr {
				p := a.pal(false)
				return s.Of(
					s.Width(46),
					s.TextAlign(s.End),
					s.FontSize(15),
					s.FontWeight(s.Bold),
					s.FontFeatures("tnum"),
					s.TextColor(p.Text),
				)
			}))
		})

		// Expandable Extra Controls (Contrast, Volume, Input Sources)
		if hasExtras {
			ui.Show(sig.Expanded, func() {
				ui.Column().Style(s.Dynamic(func() s.Attr {
					p := a.pal(false)
					return s.Of(
						s.Width(s.Fill),
						s.PaddingTop(8),
						s.MarginTop(2),
						s.Gap(8),
						s.BorderWidth(1, 0, 0, 0),
						s.BorderColor(p.Border),
					)
				})).Children(func() {
					if showContrast {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Icon(iconContrast).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.Width(13), s.Height(13), s.TextColor(a.pal(false).Muted))
							}))
							ui.Text(a.T("flyout.contrast")).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.Width(56), s.FontSize(11), s.TextColor(a.pal(false).Muted))
							}))
							fluentSlider(a, sig.Contrast, 0, 100, a.T("flyout.contrast"))
							ui.Text(func() string {
								return fmt.Sprintf("%d", int(sig.Contrast.Get()+0.5))
							}).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.Width(28), s.TextAlign(s.End), s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(a.pal(false).Muted))
							}))
						})
					}

					if showVolume {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Icon(iconVolume).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.Width(13), s.Height(13), s.TextColor(a.pal(false).Muted))
							}))
							ui.Text(a.T("flyout.volume")).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.Width(56), s.FontSize(11), s.TextColor(a.pal(false).Muted))
							}))
							fluentSlider(a, sig.Volume, 0, 100, a.T("flyout.volume"))
							ui.Text(func() string {
								return fmt.Sprintf("%d", int(sig.Volume.Get()+0.5))
							}).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.Width(28), s.TextAlign(s.End), s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(a.pal(false).Muted))
							}))
						})
					}

					if showSdrSlider {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Icon(iconSun).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.Width(13), s.Height(13), s.TextColor(a.pal(false).Muted))
							}))
							ui.Text(a.T("flyout.sdr_white")).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.Width(56), s.FontSize(11), s.TextColor(a.pal(false).Muted))
							}))
							fluentSlider(a, sig.SdrWhite, 0, 100, a.T("flyout.sdr_white"))
							ui.Text(func() string {
								return fmt.Sprintf("%d", int(sig.SdrWhite.Get()+0.5))
							}).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.Width(28), s.TextAlign(s.End), s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(a.pal(false).Muted))
							}))
						})
					}

					if showInputs {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
							ui.Icon(iconPlug).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.Width(13), s.Height(13), s.TextColor(a.pal(false).Muted))
							}))
							ui.Text(a.T("flyout.input")).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.FontSize(11), s.TextColor(a.pal(false).Muted))
							}))
							for _, src := range m.InputSources {
								code := src
								ui.ButtonBase().Label(ddc.InputSourceName(code)).Style(s.Dynamic(func() s.Attr {
									p := a.pal(false)
									isActive := sig.InputSource.Get() == code
									bg := p.SurfaceAlt
									bd := p.Border
									fg := p.Text
									hoverBg := p.SurfaceHover
									if isActive {
										bg = p.Accent
										bd = p.Accent
										fg = p.AccentText
										hoverBg = p.AccentHover
									}
									return s.Of(
										s.Padding(3, 8),
										s.Radius(5),
										s.Background(bg),
										s.BorderWidth(1),
										s.BorderColor(bd),
										s.TextColor(fg),
										s.Cursor(s.CursorPointer),
										s.Hover(s.Background(hoverBg)),
									)
								})).OnClick(func() {
									a.SetInputSourceByID(m.ID, code)
								}).Children(func() {
									ui.Text(ddc.InputSourceName(code)).Style(s.FontSize(10), s.FontWeight(s.Semibold))
								})
							}
						})
					}
				})
			})
		}
	})
}
