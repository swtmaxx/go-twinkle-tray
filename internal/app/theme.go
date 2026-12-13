package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ThemeColors struct {
	IsDark         bool
	Bg             s.Color
	TitleBg        s.Color
	SidebarBg      s.Color
	Surface        s.Color
	SurfaceAlt     s.Color
	SurfaceHover   s.Color
	SurfacePressed s.Color
	Border         s.Color
	BorderStrong   s.Color
	Text           s.Color
	Muted          s.Color
	Accent         s.Color
	AccentHover    s.Color
	AccentText     s.Color
	AccentSoft     s.Color
	AccentBorder   s.Color
	Danger         s.Color
	DangerSoft     s.Color
	TrackBg        s.Color
	ThumbFill      s.Color
	ThumbBorder    s.Color
}

var darkOpaque = ThemeColors{
	IsDark:         true,
	Bg:             s.RGB(0x1C, 0x1C, 0x1C),
	TitleBg:        s.RGB(0x20, 0x20, 0x20),
	SidebarBg:      s.RGB(0x20, 0x20, 0x20),
	Surface:        s.RGB(0x2B, 0x2B, 0x2B),
	SurfaceAlt:     s.RGB(0x35, 0x35, 0x35),
	SurfaceHover:   s.RGB(0x3F, 0x3F, 0x3F),
	SurfacePressed: s.RGB(0x30, 0x30, 0x30),
	Border:         s.RGBA(0xFF, 0xFF, 0xFF, 0.08),
	BorderStrong:   s.RGBA(0xFF, 0xFF, 0xFF, 0.16),
	Text:           s.RGB(0xF5, 0xF5, 0xF5),
	Muted:          s.RGB(0xA3, 0xA3, 0xA3),
	Accent:         s.RGB(0x60, 0xCD, 0xFF),
	AccentHover:    s.RGB(0x7A, 0xD6, 0xFF),
	AccentText:     s.RGB(0x00, 0x26, 0x3A),
	AccentSoft:     s.RGBA(0x60, 0xCD, 0xFF, 0.16),
	AccentBorder:   s.RGBA(0x60, 0xCD, 0xFF, 0.40),
	Danger:         s.RGB(0xFF, 0x6B, 0x6B),
	DangerSoft:     s.RGBA(0xFF, 0x6B, 0x6B, 0.15),
	TrackBg:        s.RGBA(0xFF, 0xFF, 0xFF, 0.18),
	ThumbFill:      s.RGB(0x3A, 0x3A, 0x3A),
	ThumbBorder:    s.RGBA(0xFF, 0xFF, 0xFF, 0.22),
}

var lightOpaque = ThemeColors{
	IsDark:         false,
	Bg:             s.RGB(0xF3, 0xF3, 0xF3),
	TitleBg:        s.RGB(0xEE, 0xEE, 0xEE),
	SidebarBg:      s.RGB(0xF3, 0xF3, 0xF3),
	Surface:        s.RGB(0xFF, 0xFF, 0xFF),
	SurfaceAlt:     s.RGB(0xEE, 0xF0, 0xF3),
	SurfaceHover:   s.RGB(0xE5, 0xE7, 0xEB),
	SurfacePressed: s.RGB(0xDC, 0xDF, 0xE4),
	Border:         s.RGBA(0x00, 0x00, 0x00, 0.08),
	BorderStrong:   s.RGBA(0x00, 0x00, 0x00, 0.16),
	Text:           s.RGB(0x18, 0x18, 0x1B),
	Muted:          s.RGB(0x60, 0x64, 0x6C),
	Accent:         s.RGB(0x00, 0x67, 0xC0),
	AccentHover:    s.RGB(0x00, 0x5A, 0xA6),
	AccentText:     s.RGB(0xFF, 0xFF, 0xFF),
	AccentSoft:     s.RGBA(0x00, 0x67, 0xC0, 0.10),
	AccentBorder:   s.RGBA(0x00, 0x67, 0xC0, 0.35),
	Danger:         s.RGB(0xC4, 0x2B, 0x1C),
	DangerSoft:     s.RGBA(0xC4, 0x2B, 0x1C, 0.10),
	TrackBg:        s.RGBA(0x00, 0x00, 0x00, 0.14),
	ThumbFill:      s.RGB(0xFF, 0xFF, 0xFF),
	ThumbBorder:    s.RGBA(0x00, 0x00, 0x00, 0.16),
}

func IsDarkPreference(theme string) bool {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case "light":
		return false
	case "dark":
		return true
	default:
		return mygo.Theme.IsDark()
	}
}

func PaletteFor(theme string, vibrant bool) ThemeColors {
	var p ThemeColors
	if IsDarkPreference(theme) {
		p = darkOpaque
		if vibrant {
			p.Bg = s.RGBA(0x1C, 0x1C, 0x1C, 0.0)
			p.TitleBg = s.RGBA(0x20, 0x20, 0x20, 0.55)
			p.SidebarBg = s.RGBA(0x20, 0x20, 0x20, 0.48)
			p.Surface = s.RGBA(0x2E, 0x2E, 0x2E, 0.72)
			p.SurfaceAlt = s.RGBA(0x3B, 0x3B, 0x3B, 0.72)
		}
	} else {
		p = lightOpaque
		if vibrant {
			p.Bg = s.RGBA(0xF3, 0xF3, 0xF3, 0.0)
			p.TitleBg = s.RGBA(0xFF, 0xFF, 0xFF, 0.55)
			p.SidebarBg = s.RGBA(0xF8, 0xF8, 0xF8, 0.48)
			p.Surface = s.RGBA(0xFF, 0xFF, 0xFF, 0.78)
			p.SurfaceAlt = s.RGBA(0xEE, 0xF0, 0xF3, 0.78)
		}
	}
	return p
}

func SyncMyGoTheme(theme string) {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

func buildLightUITheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = lightOpaque.Bg
	t.Surface = lightOpaque.Surface
	t.SurfaceHover = lightOpaque.SurfaceHover
	t.SurfacePressed = lightOpaque.SurfacePressed
	t.Border = lightOpaque.Border
	t.Text = lightOpaque.Text
	t.TextMuted = lightOpaque.Muted
	t.Accent = lightOpaque.Accent
	t.AccentHover = lightOpaque.AccentHover
	t.AccentText = lightOpaque.AccentText
	t.Danger = lightOpaque.Danger
	t.Radius = 6
	t.TooltipDelay = 350 * time.Millisecond
	return t
}

func buildDarkUITheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = darkOpaque.Bg
	t.Surface = darkOpaque.Surface
	t.SurfaceHover = darkOpaque.SurfaceHover
	t.SurfacePressed = darkOpaque.SurfacePressed
	t.Border = darkOpaque.Border
	t.Text = darkOpaque.Text
	t.TextMuted = darkOpaque.Muted
	t.Accent = darkOpaque.Accent
	t.AccentHover = darkOpaque.AccentHover
	t.AccentText = darkOpaque.AccentText
	t.Danger = darkOpaque.Danger
	t.Radius = 6
	t.TooltipDelay = 350 * time.Millisecond
	return t
}

func ConfigureContextThemes(a *App, c *ui.Context) {
	if c == nil {
		return
	}
	light := buildLightUITheme()
	dark := buildDarkUITheme()
	c.SetThemes(light, dark)
	if a == nil {
		return
	}
	apply := func() {
		pref := strings.ToLower(strings.TrimSpace(a.ThemeName.Get()))
		_ = a.SysDarkRev.Get()
		switch pref {
		case "dark":
			c.SetTheme(dark)
		case "light":
			c.SetTheme(light)
		default:
			if mygo.Theme.IsDark() {
				c.SetTheme(dark)
			} else {
				c.SetTheme(light)
			}
		}
	}
	ui.Effect(apply)
}
