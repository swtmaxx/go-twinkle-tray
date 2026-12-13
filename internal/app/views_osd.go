package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) ShowOSD(label string, value int) {
	a.showOSDWithMode(label, value, false)
}

func (a *App) showOSDWithMode(label string, value int, isUnlock bool) {
	if !a.OsdEnabled.Peek() {
		return
	}
	a.OsdLabel.Set(label)
	a.OsdValue.Set(value)
	a.OsdIsUnlock.Set(isUnlock)

	const osdW, osdH = 268, 72
	var x, y int
	if wa, ok := primaryWorkArea(); ok {
		x = wa.X + (wa.Width-osdW)/2
		y = wa.Y + wa.Height - osdH - 36
	}

	a.postMu.Lock()
	win := a.osdWin
	a.osdGen++
	gen := a.osdGen
	if a.osdTimer != nil {
		a.osdTimer.Stop()
	}
	a.osdTimer = time.AfterFunc(1800*time.Millisecond, func() {
		mygo.RunOnMain(func() {
			a.postMu.Lock()
			if a.osdGen != gen {
				a.postMu.Unlock()
				return
			}
			w := a.osdWin
			a.postMu.Unlock()
			if w != nil && !w.IsDestroyed() {
				w.Hide()
			}
		})
	})
	a.postMu.Unlock()

	if win != nil && !win.IsDestroyed() {
		win.SetPosition(x, y)
		win.Show()
		return
	}

	w := mygo.NewWindow(mygo.WindowOptions{
		Title:             "OSD",
		Width:             osdW,
		Height:            osdH,
		X:                 x,
		Y:                 y,
		Frameless:         true,
		Transparent:       true,
		DisableShadow:     true,
		IgnoreMouseEvents: true,
		AlwaysOnTop:       true,
		Panel:             true,
		SkipTaskbar:       true,
		Content:           ui.View(a.OsdView),
	})
	a.postMu.Lock()
	a.osdWin = w
	a.postMu.Unlock()
}

func (a *App) OsdView() {
	c := ui.Current()
	ConfigureContextThemes(a, c)

	ui.Column().Style(s.Dynamic(func() s.Attr {
		p := a.pal(false)
		return s.Of(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Padding(12, 16),
			s.Justify(s.Center),
			s.Gap(8),
			s.Background(p.Surface),
			s.BorderWidth(1),
			s.BorderColor(p.BorderStrong),
			s.Radius(14),
		)
	})).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(func() *ui.SVG {
				if a.OsdIsUnlock.Get() {
					return iconShield
				}
				return iconSun
			}).Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Width(16), s.Height(16), s.TextColor(a.pal(false).Accent))
			}))
			ui.Text(func() string { return a.OsdLabel.Get() }).Style(s.Dynamic(func() s.Attr {
				p := a.pal(false)
				return s.Of(s.Grow(1), s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(p.Text))
			}))
			ui.Text(func() string { return fmt.Sprintf("%d%%", a.OsdValue.Get()) }).Style(s.Dynamic(func() s.Attr {
				p := a.pal(false)
				return s.Of(s.FontSize(14), s.FontWeight(s.Bold), s.FontFeatures("tnum"), s.TextColor(p.Accent))
			}))
		})

		bar := ui.Box().Style(s.Width(s.Fill), s.Height(5))
		bar.Draw(func(pt *ui.Painter, r ui.Rect) {
			p := PaletteFor(a.ThemeName.Peek(), false)
			pt.Fill(r, p.TrackBg, r.H/2)
			v := a.OsdValue.Peek()
			if v < 0 {
				v = 0
			} else if v > 100 {
				v = 100
			}
			fillW := r.W * float32(v) / 100.0
			if fillW > 0 {
				pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: fillW, H: r.H}, p.Accent, r.H/2)
			}
		})
		ui.Effect(func() {
			a.OsdValue.Get()
			a.ThemeName.Get()
			a.SysDarkRev.Get()
			bar.Repaint()
		})
	})
}
