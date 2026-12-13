package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"go-twinkle-tray/internal/i18n"
)

func fluentSlider(a *App, value *ui.Signal[float64], lo, hi float64, label any) ui.Element {
	sl := ui.SliderBase(value, lo, hi, ui.SliderOptions{Step: 1, LargeStep: 10})
	if fn, ok := label.(func() string); ok {
		sl.Label(fn)
	} else if str, ok := label.(string); ok {
		sl.Label(str)
	}
	sl.Style(s.Grow(1), s.Height(26), s.Padding(0, 9), s.Cursor(s.CursorPointer))

	sl.Draw(func(pt *ui.Painter, r ui.Rect) {
		p := PaletteFor(a.ThemeName.Peek(), false)
		pad := float32(9)
		trackW := r.W - 2*pad
		if trackW < 1 {
			trackW = 1
		}
		span := hi - lo
		t := float32(0)
		if span > 0 {
			t = float32((value.Peek() - lo) / span)
		}
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}

		trackH := float32(4)
		trackY := r.Y + (r.H-trackH)/2
		pt.Fill(ui.Rect{X: r.X + pad, Y: trackY, W: trackW, H: trackH}, p.TrackBg, 2)

		fillW := trackW * t
		if fillW > 0 {
			fillColor := p.Accent
			if pt.Hovered() || pt.Pressed() {
				fillColor = p.AccentHover
			}
			pt.Fill(ui.Rect{X: r.X + pad, Y: trackY, W: fillW, H: trackH}, fillColor, 2)
		}

		cx := r.X + pad + fillW
		cy := r.Y + r.H/2
		outer := ui.Rect{X: cx - 9, Y: cy - 9, W: 18, H: 18}
		pt.Fill(outer, p.ThumbFill, 9)
		pt.Border(outer, p.ThumbBorder, 1, 9)

		dotR := float32(5)
		if pt.Pressed() {
			dotR = 4
		} else if pt.Hovered() {
			dotR = 6
		}
		dotColor := p.Accent
		if pt.Hovered() {
			dotColor = p.AccentHover
		}
		pt.Fill(ui.Rect{X: cx - dotR, Y: cy - dotR, W: dotR * 2, H: dotR * 2}, dotColor, dotR)
	})

	ui.Effect(func() {
		value.Get()
		a.ThemeName.Get()
		a.SysDarkRev.Get()
		sl.Repaint()
	})
	return sl
}

func toolbarButton(a *App, icon *ui.SVG, labelKey string, onClick func()) ui.Element {
	return ui.ButtonBase().
		Label(a.T(labelKey)).
		Style(s.Dynamic(func() s.Attr {
			p := a.pal(false)
			return s.Of(
				s.Padding(5, 10),
				s.Radius(6),
				s.Gap(6),
				s.Align(s.Center),
				s.Background(p.SurfaceAlt),
				s.BorderWidth(1),
				s.BorderColor(p.Border),
				s.TextColor(p.Text),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(p.SurfaceHover)),
				s.Pressed(s.Background(p.SurfacePressed)),
			)
		})).
		OnClick(onClick).
		Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(s.Width(13), s.Height(13))
			}
			ui.Text(a.T(labelKey)).Style(s.FontSize(11), s.FontWeight(s.Medium))
		})
}

func iconButton(a *App, icon *ui.SVG, tooltipKey string, active func() bool, onClick func()) ui.Element {
	return ui.ButtonBase().
		Label(a.T(tooltipKey)).
		Tooltip(a.T(tooltipKey)).
		Style(s.Dynamic(func() s.Attr {
			p := a.pal(false)
			isActive := active != nil && active()
			bg := s.RGBA(0, 0, 0, 0)
			bd := s.RGBA(0, 0, 0, 0)
			fg := p.Text
			hoverBg := p.SurfaceHover
			pressedBg := p.SurfacePressed
			if isActive {
				bg = p.AccentSoft
				bd = p.AccentBorder
				fg = p.Accent
				hoverBg = p.AccentBorder
			}
			return s.Of(
				s.Width(30),
				s.Height(30),
				s.Radius(6),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(bg),
				s.BorderWidth(1),
				s.BorderColor(bd),
				s.TextColor(fg),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(hoverBg)),
				s.Pressed(s.Background(pressedBg)),
			)
		})).
		OnClick(onClick).
		Children(func() {
			ui.Icon(icon).Style(s.Width(15), s.Height(15))
		})
}

type pillOption[T comparable] struct {
	labelKey string
	rawLabel string
	value    T
}

func segmentedPills[T comparable](a *App, cur *ui.Signal[T], opts []pillOption[T], onSelect func(T)) {
	ui.Row().Style(s.Dynamic(func() s.Attr {
		p := a.pal(false)
		return s.Of(
			s.Padding(3),
			s.Gap(3),
			s.Radius(8),
			s.Background(p.SurfaceAlt),
			s.BorderWidth(1),
			s.BorderColor(p.Border),
		)
	})).Children(func() {
		for _, item := range opts {
			opt := item
			var lbl any
			if opt.rawLabel != "" {
				lbl = opt.rawLabel
			} else {
				lbl = a.T(opt.labelKey)
			}
			makeBtn := func() ui.Element {
				if fn, ok := lbl.(func() string); ok {
					return ui.ButtonBase().Label(fn).Children(func() {
						ui.Text(fn).Style(s.FontSize(12))
					})
				}
				txt := lbl.(string)
				return ui.ButtonBase().Label(txt).Children(func() {
					ui.Text(txt).Style(s.FontSize(12))
				})
			}
			makeBtn().Style(s.Dynamic(func() s.Attr {
				p := a.pal(false)
				isActive := cur.Get() == opt.value
				bg := s.RGBA(0, 0, 0, 0)
				fg := p.Text
				fw := s.Regular
				hoverBg := p.SurfaceHover
				pressedBg := p.SurfacePressed
				if isActive {
					bg = p.Accent
					fg = p.AccentText
					fw = s.Semibold
					hoverBg = p.AccentHover
					pressedBg = p.Accent
				}
				return s.Of(
					s.Padding(5, 11),
					s.Radius(6),
					s.Background(bg),
					s.TextColor(fg),
					s.FontWeight(fw),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(hoverBg)),
					s.Pressed(s.Background(pressedBg)),
				)
			})).OnClick(func() {
				if cur.Peek() == opt.value {
					return
				}
				onSelect(opt.value)
				cur.Set(opt.value)
			})
		}
	})
}

func sectionHeader(a *App, key string) {
	ui.Text(a.T(key)).Style(s.Dynamic(func() s.Attr {
		p := a.pal(false)
		return s.Of(
			s.FontSize(12),
			s.FontWeight(s.Semibold),
			s.TextColor(p.Muted),
			s.PaddingTop(6),
		)
	}))
}

func settingCard(a *App, titleKey, descKey string, control func()) {
	settingCardRaw(a, a.T(titleKey), func() string {
		if descKey == "" {
			return ""
		}
		return a.T(descKey)()
	}, descKey != "", control)
}

func settingCardRaw(a *App, title func() string, desc func() string, hasDesc bool, control func()) {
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
			ui.Text(title).Style(s.Dynamic(func() s.Attr {
				p := a.pal(false)
				return s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(p.Text))
			}))
			if hasDesc {
				ui.Text(desc).Style(s.Dynamic(func() s.Attr {
					p := a.pal(false)
					return s.Of(s.FontSize(11), s.TextColor(p.Muted), s.LineHeight(1.35))
				}))
			}
		})
		control()
	})
}

func switchCard(a *App, titleKey, descKey string, sig *ui.Signal[bool], onChange func(bool)) {
	first := true
	ui.Watch(sig.Get, func(v, _ bool) {
		if first {
			first = false
			return
		}
		onChange(v)
	})
	settingCard(a, titleKey, descKey, func() {
		ui.Switch(sig, "")
	})
}

func isContextVibrant() bool {
	if c := ui.Current(); c != nil {
		return c.Vibrancy().Get()
	}
	return false
}

func decodeBitmap(pngData []byte) *ui.Bitmap {
	if len(pngData) == 0 {
		return nil
	}
	bmp, err := ui.DecodeBitmap(pngData)
	if err != nil {
		return nil
	}
	return bmp
}

func maxF32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func primaryWorkArea() (mygo.Rectangle, bool) {
	d := mygo.Screen.PrimaryDisplay()
	if d.WorkArea.Width > 0 && d.WorkArea.Height > 0 {
		return d.WorkArea, true
	}
	if d.Bounds.Width > 0 && d.Bounds.Height > 0 {
		return d.Bounds, true
	}
	return mygo.Rectangle{}, false
}

func hotkeyRecorder(a *App, value *ui.Signal[string]) ui.Element {
	recording := ui.NewSignal(false)
	btn := ui.ButtonBase().Focusable().
		Style(s.Dynamic(func() s.Attr {
			p := a.pal(false)
			isRec := recording.Get()
			bg := p.SurfaceAlt
			bd := p.Border
			fg := p.Text
			hoverBg := p.SurfaceHover
			if isRec {
				bg = p.AccentSoft
				bd = p.AccentBorder
				fg = p.Accent
				hoverBg = p.AccentSoft
			}
			return s.Of(
				s.MinWidth(150),
				s.Padding(6, 12),
				s.Radius(6),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(bg),
				s.BorderWidth(1),
				s.BorderColor(bd),
				s.TextColor(fg),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(hoverBg)),
			)
		}))
	btn.OnClick(func() {
		if !recording.Peek() {
			a.PauseHotkeysForRecording()
			recording.Set(true)
		}
		btn.Focus()
	})
	btn.OnFocus(func(focused bool) {
		if !focused && recording.Peek() {
			recording.Set(false)
			a.ResumeHotkeysIfPaused()
		}
	})
	btn.OnKey(func(ev ui.KeyEvent) bool {
		if !recording.Peek() {
			return false
		}
		if ev.Key == ui.KeyEscape && ev.Mods == 0 {
			recording.Set(false)
			a.ResumeHotkeysIfPaused()
			return true
		}
		if (ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete) && ev.Mods == 0 {
			value.Set("")
			recording.Set(false)
			a.ResumeHotkeysIfPaused()
			return true
		}
		if ev.Key == ui.KeyUnknown && ev.Code == ui.CodeUnknown {
			return true
		}
		if isModifierCode(ev.Code) && ev.Key == ui.KeyUnknown {
			return true
		}
		if ev.Mods == 0 && !isFunctionKey(ev.Key, ev.Code) {
			if c := ui.Current(); c != nil {
				c.Toast(i18n.T("settings.err.hotkey_mod"))
			}
			return true
		}
		if combo, ok := formatCapturedKey(ev.Mods, ev.Key, ev.Code); ok {
			value.Set(combo)
			recording.Set(false)
			a.ResumeHotkeysIfPaused()
		}
		return true
	})
	return btn.Children(func() {
		ui.Text(func() string {
			_ = a.LangName.Get()
			if recording.Get() {
				return i18n.T("settings.hotkeys.press")
			}
			cur := strings.TrimSpace(value.Get())
			if cur == "" {
				return "-"
			}
			return cur
		}).Style(s.FontSize(12), s.FontWeight(s.Semibold))
	})
}

func isModifierCode(code ui.KeyCode) bool {
	switch code {
	case ui.CodeControlLeft, ui.CodeControlRight,
		ui.CodeShiftLeft, ui.CodeShiftRight,
		ui.CodeAltLeft, ui.CodeAltRight,
		ui.CodeSuperLeft, ui.CodeSuperRight:
		return true
	}
	return false
}

func isFunctionKey(k ui.Key, code ui.KeyCode) bool {
	if k >= ui.KeyF1 && k <= ui.KeyF12 {
		return true
	}
	return (code >= ui.CodeF1 && code <= ui.CodeF12) || (code >= ui.CodeF13 && code <= ui.CodeF24)
}

func formatCapturedKey(mods ui.Modifiers, k ui.Key, code ui.KeyCode) (string, bool) {
	keyName, ok := keyTokenName(k, code)
	if !ok {
		return "", false
	}
	var parts []string
	if mods&ui.Ctrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	if mods&ui.Super != 0 {
		parts = append(parts, "Win")
	}
	parts = append(parts, keyName)
	return strings.Join(parts, "+"), true
}

func keyTokenName(k ui.Key, code ui.KeyCode) (string, bool) {
	switch k {
	case ui.KeyUp:
		return "Up", true
	case ui.KeyDown:
		return "Down", true
	case ui.KeyLeft:
		return "Left", true
	case ui.KeyRight:
		return "Right", true
	case ui.KeySpace:
		return "Space", true
	case ui.KeyEnter:
		return "Enter", true
	case ui.KeyPageUp:
		return "PgUp", true
	case ui.KeyPageDown:
		return "PgDn", true
	case ui.KeyHome:
		return "Home", true
	case ui.KeyEnd:
		return "End", true
	case ui.KeyTab:
		return "Tab", true
	}
	if k >= ui.KeyF1 && k <= ui.KeyF12 {
		return fmt.Sprintf("F%d", int(k-ui.KeyF1)+1), true
	}
	if k >= ui.KeyA && k <= ui.KeyZ {
		return string(rune('A' + int(k-ui.KeyA))), true
	}
	if k >= ui.Key0 && k <= ui.Key9 {
		return string(rune('0' + int(k-ui.Key0))), true
	}
	switch code {
	case ui.CodeCapsLock:
		return "CapsLock", true
	case ui.CodeInsert:
		return "Insert", true
	case ui.CodeDelete:
		return "Delete", true
	case ui.CodePrintScreen:
		return "PrintScreen", true
	case ui.CodeScrollLock:
		return "ScrollLock", true
	case ui.CodePause:
		return "Pause", true
	case ui.CodeNumLock:
		return "NumLock", true
	case ui.CodeMinus:
		return "-", true
	case ui.CodeEqual:
		return "=", true
	case ui.CodeBracketLeft:
		return "[", true
	case ui.CodeBracketRight:
		return "]", true
	case ui.CodeBackslash:
		return `\`, true
	case ui.CodeSemicolon:
		return ";", true
	case ui.CodeQuote:
		return "'", true
	case ui.CodeBackquote:
		return "`", true
	case ui.CodeComma:
		return ",", true
	case ui.CodePeriod:
		return ".", true
	case ui.CodeSlash:
		return "/", true
	}
	if code >= ui.CodeF13 && code <= ui.CodeF24 {
		return fmt.Sprintf("F%d", int(code-ui.CodeF13)+13), true
	}
	return "", false
}
