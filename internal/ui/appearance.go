package desktop

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const radius = 10

func neutral(lightness float32) style.Color { return style.Oklch(lightness, 0, 0) }

var (
	panelBackground   = style.LightDark(neutral(1), neutral(.205))
	sidebarBackground = style.LightDark(neutral(.985), neutral(.205))
	navHighlight      = style.LightDark(neutral(.97), neutral(.269))
	infoPanelStyle    = style.Of(
		style.Padding(16), style.Gap(12), style.Align(style.Stretch), style.Radius(14),
		style.Background(panelBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
	)
	iconButtonStyle = style.Of(
		style.Width(32), style.Height(32), style.Padding(0), style.Radius(8), style.NoShrink(true),
		style.Background(style.Transparent), style.BorderWidth(0),
		style.Hover(style.Background(navHighlight)),
	)
)

func applyAppearance() {
	ctx := ui.Current()
	light, dark := ui.LightTheme(), ui.DarkTheme()
	setPalette(light, neutral(1), neutral(.145), neutral(.985), neutral(.97), neutral(.922), neutral(.556), neutral(.205), neutral(.985), neutral(.708), style.Oklch(.577, .245, 27.325))
	setPalette(dark, neutral(.145), neutral(.985), neutral(.205), neutral(.269), neutral(1).Alpha(.10), neutral(.708), neutral(.922), neutral(.205), neutral(.556), style.Oklch(.704, .191, 22.216))
	ui.Effect(func() {
		prefs := ctx.Preferences()
		prefs.Accent = style.Color{}
		ctx.SetThemes(light.WithPreferences(prefs), dark.WithPreferences(prefs))
	})
}

func setPalette(theme *ui.Theme, background, text, surface, hover, border, muted, accent, accentText, focus, danger style.Color) {
	theme.Background, theme.Text = background, text
	theme.Surface, theme.SurfaceHover = surface, hover
	theme.SurfacePressed = hover.Mix(text, .08)
	theme.Border, theme.BorderStrong, theme.TextMuted = border, focus, muted
	theme.Accent, theme.AccentText, theme.InactiveAccent = accent, accentText, accent
	theme.AccentHover, theme.AccentPressed = accent.Mix(background, .12), accent.Mix(background, .2)
	theme.Focus, theme.Danger, theme.Radius = focus, danger, radius
}

func themeButton(prefs *Preferences) {
	ctx := ui.Current()
	label := func() string {
		if ctx.Theme().Dark {
			return "切换到浅色主题"
		}
		return "切换到深色主题"
	}
	ui.Button("").Label(label).Tooltip(label).Style(iconButtonStyle).OnClick(func() {
		if ctx.Theme().Dark {
			prefs.Theme = mygo.ThemeLight
		} else {
			prefs.Theme = mygo.ThemeDark
		}
		mygo.Theme.SetSource(prefs.Theme)
		prefs.save()
	}).Children(func() {
		ui.Icon(func() *ui.SVG {
			if ctx.Theme().Dark {
				return sunIcon
			}
			return moonIcon
		}).AccessHidden(true).Style(style.Width(16), style.Height(16))
	})
}
