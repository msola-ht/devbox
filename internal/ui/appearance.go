package desktop

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const radius = 10

func neutral(lightness float32) style.Color { return style.Oklch(lightness, 0, 0) }

var (
	// Base Nova Neutral surface & semantic tokens.
	panelBackground         = style.LightDark(neutral(1), neutral(.205))
	sidebarBackground       = style.LightDark(neutral(.985), neutral(.205))
	sidebarPrimary          = style.LightDark(neutral(.205), style.Oklch(.488, .243, 264.376))
	sidebarPrimaryText      = neutral(.985)
	navHighlight            = style.LightDark(neutral(.97), neutral(.269))
	navHighlightPressed     = style.LightDark(neutral(.93), neutral(.32))
	mutedSurface            = style.LightDark(neutral(.97).Alpha(.6), neutral(.269).Alpha(.55))
	inputBackground         = style.LightDark(style.Transparent, neutral(1).Alpha(.05))
	statusSuccess           = style.LightDark(style.Oklch(.627, .194, 149.214), style.Oklch(.696, .17, 162.48))
	statusScoped            = style.LightDark(style.Oklch(.623, .214, 259.815), style.Oklch(.707, .165, 254.624))
	statusWarning           = style.LightDark(style.Oklch(.769, .188, 70.08), style.Oklch(.795, .184, 86.047))
	statusDanger            = style.LightDark(style.Oklch(.577, .245, 27.325), style.Oklch(.704, .191, 22.216))
	statusMuted             = style.LightDark(neutral(.556).Alpha(.4), neutral(.708).Alpha(.4))
	destructiveSurface      = style.LightDark(style.Oklch(.577, .245, 27.325).Alpha(.10), style.Oklch(.704, .191, 22.216).Alpha(.20))
	destructiveSurfaceHover = style.LightDark(style.Oklch(.577, .245, 27.325).Alpha(.20), style.Oklch(.704, .191, 22.216).Alpha(.30))

	// Card & panel containers.
	cardShellStyle = style.Of(
		style.Align(style.Stretch), style.Radius(14), style.Overflow(style.Clip),
		style.Background(panelBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
	)
	cardBodyStyle = style.Of(
		style.Padding(16), style.Gap(12), style.Align(style.Stretch),
	)
	cardFooterStyle = style.Of(
		style.Padding(12, 16), style.Gap(10), style.Align(style.Stretch),
		style.BorderWidth(1, 0, 0, 0), style.BorderColor(style.Palette.Border),
		style.Background(mutedSurface),
	)

	// Orthogonal button size & icon box tokens (used with ui.ButtonBase).
	btnMd = style.Of(
		style.MinHeight(32), style.Padding(6, 12), style.Radius(8), style.Gap(6),
		style.FontWeight(style.Medium), style.Cursor(style.CursorPointer),
	)
	btnSm = style.Of(
		style.MinHeight(28), style.Padding(4, 10), style.Radius(7), style.Gap(5),
		style.FontSize(12.5), style.FontWeight(style.Medium), style.Cursor(style.CursorPointer),
	)
	btnXs = style.Of(
		style.MinHeight(24), style.Padding(2, 8), style.Radius(6), style.Gap(4),
		style.FontSize(12), style.FontWeight(style.Medium), style.Cursor(style.CursorPointer),
	)
	iconBox28 = style.Of(
		style.Width(28), style.Height(28), style.Padding(0), style.Radius(7), style.NoShrink(true),
		style.Cursor(style.CursorPointer),
	)
	iconBox24 = style.Of(
		style.Width(24), style.Height(24), style.Padding(0), style.Radius(6), style.NoShrink(true),
		style.Cursor(style.CursorPointer),
	)

	// Orthogonal button look tokens.
	btnPrimary = style.Of(
		style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText), style.BorderWidth(0),
		style.Hover(style.Background(style.Palette.AccentHover)),
		style.Pressed(style.Background(style.Palette.AccentPressed)),
	)
	btnOutline = style.Of(
		style.Background(inputBackground), style.TextColor(style.Palette.Text),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Hover(style.Background(navHighlight)),
		style.Pressed(style.Background(navHighlightPressed)),
	)
	btnSecondary = style.Of(
		style.Background(navHighlight), style.TextColor(style.Palette.Text), style.BorderWidth(0),
		style.Hover(style.Background(navHighlightPressed)),
		style.Pressed(style.Background(navHighlightPressed)),
	)
	btnGhost = style.Of(
		style.Background(style.Transparent), style.TextColor(style.Palette.Text), style.BorderWidth(0),
		style.Hover(style.Background(navHighlight)),
		style.Pressed(style.Background(navHighlightPressed)),
	)
	btnDestructive = style.Of(
		style.Background(destructiveSurface), style.TextColor(style.Palette.Danger), style.BorderWidth(0),
		style.Hover(style.Background(destructiveSurfaceHover)),
		style.Pressed(style.Background(destructiveSurfaceHover)),
	)

	// Outline toggle/choice option token; activated via Element.Checked(...).
	toggleOptionStyle = style.Of(
		style.Background(inputBackground), style.TextColor(style.Palette.Text),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Hover(style.Background(navHighlight)),
		style.Pressed(style.Background(navHighlightPressed)),
		style.Checked(
			style.Background(navHighlight), style.BorderColor(style.Palette.BorderStrong),
			style.FontWeight(style.Medium),
		),
	)

	// Form, popover, alert & typography tokens.
	textInputStyle = style.Of(
		style.MinHeight(32), style.Radius(8), style.Padding(6, 10),
		style.Background(inputBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
	)
	alertBoxStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(8),
		style.Padding(10, 12), style.Radius(8),
		style.Background(panelBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
	)
	popoverMenuOpts = ui.PopoverMenuButtonOptions{
		Panel: style.Of(style.Radius(10), style.Padding(4)),
		Item:  style.Of(style.Radius(6), style.Padding(5, 8)),
	}
	cardTitleStyle    = style.Of(style.FontSize(15), style.FontWeight(style.Medium))
	cardDescStyle     = style.Of(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
	sectionTitleStyle = style.Of(style.FontSize(13.5), style.FontWeight(style.Medium))
	fieldLabelStyle   = style.Of(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
	monoStyle         = style.Font("monospace")
	tabularStyle      = style.FontFeatures("tnum")
	tooltipStyle      = style.Of(style.Radius(6), style.Padding(4, 8), style.FontSize(12))
)

func applyAppearance() {
	ctx := ui.Current()
	light, dark := ui.LightTheme(), ui.DarkTheme()
	setPalette(
		light,
		neutral(1), neutral(.145), neutral(.985), neutral(.97), neutral(.922), neutral(.556),
		neutral(.205), neutral(.985), neutral(.708),
		style.Oklch(.577, .245, 27.325), style.Oklch(.627, .194, 149.214), style.Oklch(.769, .188, 70.08),
	)
	setPalette(
		dark,
		neutral(.145), neutral(.985), neutral(.205), neutral(.269), neutral(1).Alpha(.10), neutral(.708),
		neutral(.922), neutral(.205), neutral(.556),
		style.Oklch(.704, .191, 22.216), style.Oklch(.696, .17, 162.48), style.Oklch(.795, .184, 86.047),
	)
	ctx.SetTooltipStyle(tooltipStyle)
	ui.Effect(func() {
		prefs := ctx.Preferences()
		prefs.Accent = style.Color{}
		ctx.SetThemes(light.WithPreferences(prefs), dark.WithPreferences(prefs))
	})
}

func setPalette(theme *ui.Theme, background, text, surface, hover, border, muted, accent, accentText, focus, danger, success, warning style.Color) {
	theme.Background, theme.Text = background, text
	theme.Surface, theme.SurfaceHover = surface, hover
	theme.SurfacePressed = hover.Mix(text, .08)
	theme.Border, theme.BorderStrong, theme.TextMuted = border, focus, muted
	theme.Accent, theme.AccentText, theme.InactiveAccent = accent, accentText, accent
	theme.AccentHover, theme.AccentPressed = accent.Mix(background, .12), accent.Mix(background, .2)
	theme.Focus, theme.Danger, theme.Success, theme.Warning, theme.Radius = focus, danger, success, warning, radius
}

func themeButton(prefs *Preferences) {
	ctx := ui.Current()
	label := func() string {
		if ctx.Theme().Dark {
			return "切换到浅色主题"
		}
		return "切换到深色主题"
	}
	ui.ButtonBase().Label(label).Tooltip(label).Style(iconBox28, btnGhost).OnClick(func() {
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
