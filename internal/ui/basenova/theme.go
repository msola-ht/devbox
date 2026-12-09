// Package basenova provides a standalone shadcn/ui Base Nova (Neutral, Lucide)
// theme and composable native widget kit built on github.com/egoist/mygo.
package basenova

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const defaultRadius = 10

func neutral(lightness float32) style.Color { return style.Oklch(lightness, 0, 0) }

// ButtonSize selects an orthogonal button height, padding, radius and icon size.
type ButtonSize uint8

const (
	SizeMD ButtonSize = iota
	SizeSM
	SizeXS
)

// ButtonVariant selects an orthogonal Base Nova button visual treatment.
type ButtonVariant uint8

const (
	VariantPrimary ButtonVariant = iota
	VariantOutline
	VariantSecondary
	VariantGhost
	VariantDestructive
)

// AlertKind selects the semantic accent of an Alert banner.
type AlertKind uint8

const (
	AlertDefault AlertKind = iota
	AlertWarning
	AlertDestructive
	AlertSuccess
)

// Base Nova Neutral surface, semantic & status color tokens.
var (
	panelBackground         = style.LightDark(neutral(1), neutral(.205))
	SidebarBackground       = style.LightDark(neutral(.985), neutral(.205))
	SidebarPrimary          = style.LightDark(neutral(.205), style.Oklch(.488, .243, 264.376))
	SidebarPrimaryText      = neutral(.985)
	mutedSurface            = style.LightDark(neutral(.97).Alpha(.6), neutral(.269).Alpha(.55))
	inputBackground         = style.LightDark(style.Transparent, neutral(1).Alpha(.05))
	StatusScoped            = style.LightDark(style.Oklch(.623, .214, 259.815), style.Oklch(.707, .165, 254.624))
	StatusMuted             = style.LightDark(neutral(.556).Alpha(.4), neutral(.708).Alpha(.4))
	DestructiveSurface      = style.Palette.Danger.Alpha(.10)
	destructiveSurfaceHover = style.Palette.Danger.Alpha(.18)

	// Typography & utility tokens.
	cardTitleStyle    = style.Of(style.FontSize(15), style.FontWeight(style.Medium))
	SubTitleStyle     = style.Of(style.FontSize(14), style.FontWeight(style.Medium))
	CardDescStyle     = style.Of(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
	SectionTitleStyle = style.Of(style.FontSize(13.5), style.FontWeight(style.Medium))
	FieldLabelStyle   = style.Of(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
	SmallBodyStyle    = style.Of(style.FontSize(12.5))
	CaptionStyle      = style.Of(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
	MonoStyle         = style.Font("monospace")
	monoBodyStyle     = style.Of(MonoStyle, style.FontSize(12.5))
	SmallMonoStyle    = style.Of(MonoStyle, style.FontSize(12))
	TabularStyle      = style.FontFeatures("tnum")

	// Motion presets (automatically respect system ReduceMotion preferences).
	ColorTransition = &ui.Transition{
		Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut},
		Colors:    true,
	}
	SidebarMotion             = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}
	SidebarCollapseTransition = &ui.Transition{
		Animation: SidebarMotion,
		Opacity:   true,
	}
	popoverTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 100 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
		Flip:         true,
	}
	overlayEnterTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
	}
	backdropFadeTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
	}
	toastTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 130 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
		Position:     true,
	}

	// Surface & container tokens.
	cardShellStyle = style.Of(
		style.Align(style.Stretch), style.Radius(12), style.Overflow(style.Clip),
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
	ItemSurfaceStyle = style.Of(
		style.Radius(8), style.Background(inputBackground),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border),
	)
	LogSurfaceStyle = style.Of(
		style.Padding(8, 10), style.Radius(8),
		style.Background(mutedSurface), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
	)

	// SoftDisabledStyle dims a focusable outline button that remains reachable for tooltips/guidance.
	SoftDisabledStyle = style.Of(
		style.Opacity(0.5), style.Cursor(style.CursorDefault),
		style.Hover(style.Background(inputBackground)),
		style.Pressed(style.Background(inputBackground)),
	)

	// Base layout for ButtonBase so BaseStyle preserves horizontal centering, NoShrink and color transitions.
	buttonBaseLayout = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center),
		style.Justify(style.Center), style.NoShrink(true),
		ui.Animate(ColorTransition),
	)

	btnMD = style.Of(
		style.MinHeight(32), style.Padding(6, 12), style.Radius(8), style.Gap(6),
		style.FontWeight(style.Medium), style.Cursor(style.CursorPointer),
	)
	btnSM = style.Of(
		style.MinHeight(28), style.Padding(4, 10), style.Radius(7), style.Gap(5),
		style.FontSize(12.5), style.FontWeight(style.Medium), style.Cursor(style.CursorPointer),
	)
	btnXS = style.Of(
		style.MinHeight(24), style.Padding(2, 8), style.Radius(6), style.Gap(4),
		style.FontSize(12), style.FontWeight(style.Medium), style.Cursor(style.CursorPointer),
	)
	iconBox32 = style.Of(style.Width(32), style.Height(32), style.Padding(0), style.Radius(8))
	iconBox28 = style.Of(style.Width(28), style.Height(28), style.Padding(0), style.Radius(7))
	iconBox24 = style.Of(style.Width(24), style.Height(24), style.Padding(0), style.Radius(6))

	btnPrimary = style.Of(
		style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText), style.BorderWidth(0),
		style.Hover(style.Background(style.Palette.AccentHover)),
		style.Pressed(style.Background(style.Palette.AccentPressed)),
	)
	btnOutline = style.Of(
		style.Background(inputBackground), style.TextColor(style.Palette.Text),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
	)
	btnSecondary = style.Of(
		style.Background(style.Palette.SurfaceHover), style.TextColor(style.Palette.Text), style.BorderWidth(0),
		style.Hover(style.Background(style.Palette.SurfacePressed)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
	)
	btnGhost = style.Of(
		style.Background(style.Transparent), style.TextColor(style.Palette.Text), style.BorderWidth(0),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
	)
	btnDestructive = style.Of(
		style.Background(DestructiveSurface), style.TextColor(style.Palette.Danger), style.BorderWidth(0),
		style.Hover(style.Background(destructiveSurfaceHover)),
		style.Pressed(style.Background(destructiveSurfaceHover)),
	)

	toggleOptionStyle = style.Of(
		style.Background(inputBackground), style.TextColor(style.Palette.Text),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
		style.Checked(
			style.Background(style.Palette.SurfaceHover), style.BorderColor(style.Palette.BorderStrong),
			style.FontWeight(style.Medium),
		),
	)

	textInputStyle = style.Of(
		style.MinHeight(32), style.MinWidth(80), style.Radius(8), style.Padding(6, 10),
		style.Overflow(style.Clip), style.Cursor(style.CursorText),
		style.Background(inputBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)),
		style.Focused(style.BorderColor(style.Palette.Accent)),
		style.Invalid(style.BorderColor(style.Palette.Danger)),
		ui.Animate(ColorTransition),
	)

	badgeBaseStyle = style.Of(
		style.Radius(999), style.NoShrink(true), style.NoWrap(true),
		style.Background(style.Transparent), style.TextColor(style.Palette.Text),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Padding(2, 7), style.FontWeight(style.Medium),
	)
	progressBarBaseStyle = style.Of(
		style.MinWidth(40), style.Height(4), style.Radius(999),
		style.Background(style.Palette.SurfaceHover), style.TextColor(style.Palette.Accent),
	)
	alertBoxStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(8),
		style.Padding(10, 12), style.Radius(8),
		style.Background(panelBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
	)
	statusDotBaseStyle = style.Of(
		style.Width(8), style.Height(8), style.Radius(999), style.NoShrink(true),
	)
	tooltipStyle = style.Of(style.Radius(6), style.Padding(4, 8), style.FontSize(12))

	popoverMenuOpts = ui.PopoverMenuButtonOptions{
		Panel: style.Of(
			style.Radius(10), style.Padding(4),
			ui.Animate(popoverTransition),
			style.Enter(style.Opacity(0), style.Scale(0.97), style.Y(-4)),
			style.Exit(style.Opacity(0), style.Scale(0.97), style.Y(-4)),
		),
		Item: style.Of(style.Radius(6), style.Padding(5, 8)),
	}
)

// PopoverMenuOptions returns the shared Base Nova popover menu appearance options.
func PopoverMenuOptions() ui.PopoverMenuButtonOptions { return popoverMenuOpts }

func btnSize(size ButtonSize) style.Attr {
	switch size {
	case SizeSM:
		return btnSM
	case SizeXS:
		return btnXS
	default:
		return btnMD
	}
}

// BtnVariant returns the constant visual variant style token for a ButtonVariant.
func BtnVariant(variant ButtonVariant) style.Attr {
	switch variant {
	case VariantPrimary:
		return btnPrimary
	case VariantSecondary:
		return btnSecondary
	case VariantGhost:
		return btnGhost
	case VariantDestructive:
		return btnDestructive
	default:
		return btnOutline
	}
}

// ButtonStyle returns a complete constant BaseStyle bundle for ui.ButtonBase().
func ButtonStyle(size ButtonSize, variant ButtonVariant) style.Attr {
	return style.Of(buttonBaseLayout, btnSize(size), BtnVariant(variant))
}

func choiceStyle(size ButtonSize) style.Attr {
	return style.Of(buttonBaseLayout, btnSize(size), toggleOptionStyle)
}

// IconButtonStyle returns a complete constant BaseStyle bundle for square icon buttons.
func IconButtonStyle(size ButtonSize, variant ButtonVariant) style.Attr {
	box := iconBox28
	switch size {
	case SizeMD:
		box = iconBox32
	case SizeXS:
		box = iconBox24
	}
	return style.Of(buttonBaseLayout, box, style.Cursor(style.CursorPointer), BtnVariant(variant))
}

func iconSizeForButton(size ButtonSize) float32 {
	switch size {
	case SizeSM:
		return 13
	case SizeXS:
		return 12
	default:
		return 14
	}
}

func iconSizeForSquare(size ButtonSize) float32 {
	switch size {
	case SizeMD:
		return 15
	case SizeXS:
		return 13
	default:
		return 14
	}
}

// Setup installs the global Base Nova theme, scrollbar, tooltip, and toast viewport
// on the current MyGo window. Call once at the root of the window's view.
func Setup() {
	applyTheme()
	toastViewport()
}

func applyTheme() {
	ctx := ui.Current()
	light, dark := ui.LightTheme(), ui.DarkTheme()
	lightText, darkText := neutral(.145), neutral(.985)
	setPalette(
		light,
		neutral(1), lightText, neutral(.985), neutral(.97), neutral(.922), neutral(.556),
		neutral(.205), neutral(.985), neutral(.708),
		style.Oklch(.505, .213, 27.518), style.Oklch(.527, .154, 150.069), style.Oklch(.555, .163, 48.998),
	)
	setPalette(
		dark,
		neutral(.145), darkText, neutral(.205), neutral(.269), neutral(1).Alpha(.10), neutral(.708),
		neutral(.922), neutral(.205), neutral(.556),
		style.Oklch(.704, .191, 22.216), style.Oklch(.696, .17, 162.48), style.Oklch(.795, .184, 86.047),
	)
	ctx.SetTooltipStyle(tooltipStyle)
	ui.Effect(func() {
		prefs := ctx.Preferences()
		prefs.Accent = style.Color{}
		// Base Nova typography tokens use fixed DIP sizes; keep Theme.FontSize unscaled
		// so unstyled body text never scales past heading and caption tokens.
		prefs.TextScale = 1
		l, d := light.WithPreferences(prefs), dark.WithPreferences(prefs)
		hoverA, activeA := float32(.32), float32(.45)
		if prefs.HighContrast {
			hoverA, activeA = .55, .72
		}
		// Leave ScrollbarStyle.Thumb zero so Theme.Scrollbar (boosted by HighContrast) drives rest color.
		l.ScrollbarStyle = ui.ScrollbarStyle{ThumbWidth: 6, TrackWidth: 10, MinLength: 24, Hover: lightText.Alpha(hoverA), Active: lightText.Alpha(activeA)}
		d.ScrollbarStyle = ui.ScrollbarStyle{ThumbWidth: 6, TrackWidth: 10, MinLength: 24, Hover: darkText.Alpha(hoverA), Active: darkText.Alpha(activeA)}
		ctx.SetThemes(l, d)
	})
}

func setPalette(theme *ui.Theme, background, text, surface, hover, border, muted, accent, accentText, focus, danger, success, warning style.Color) {
	theme.Background, theme.Text = background, text
	theme.Surface, theme.SurfaceHover = surface, hover
	theme.SurfacePressed = hover.Mix(text, .08)
	theme.Border, theme.BorderStrong, theme.TextMuted = border, focus, muted
	theme.Accent, theme.AccentText, theme.InactiveAccent = accent, accentText, accent
	theme.AccentHover, theme.AccentPressed = accent.Mix(background, .12), accent.Mix(background, .2)
	theme.Focus, theme.Danger, theme.Success, theme.Warning, theme.Radius = focus, danger, success, warning, defaultRadius
	theme.Scrollbar = text.Alpha(.18)
}
