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

// textScaleSignal is the system text scale Setup reads before the first frame.
// Typography and text-adjacent metrics follow it; 1 keeps the 1x design.
var textScaleSignal = ui.NewSignal[float32](1)

func normalizedTextScale(scale float32) float32 {
	if scale <= 0 {
		return 1
	}
	return scale
}

// scaled returns a reactive DIP value that follows the system text scale.
func scaled(base float32) func() float32 {
	return func() float32 { return base * normalizedTextScale(textScaleSignal.Get()) }
}

func scaledFont(base float32) style.Attr { return style.FontSize(scaled(base)) }

// scaledPad scales each padding edge; rounded and border dimensions stay fixed.
func scaledPad(edges ...float32) style.Attr {
	return style.Padding(func() style.Edges {
		scale := normalizedTextScale(textScaleSignal.Get())
		sized := make([]float32, len(edges))
		for i, edge := range edges {
			sized[i] = edge * scale
		}
		return style.Pad(sized...)
	})
}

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
	cardTitleStyle    = style.Of(scaledFont(15), style.FontWeight(style.Medium))
	SubTitleStyle     = style.Of(scaledFont(14), style.FontWeight(style.Medium))
	CardDescStyle     = style.Of(scaledFont(12.5), style.TextColor(style.Palette.TextMuted))
	SectionTitleStyle = style.Of(scaledFont(13.5), style.FontWeight(style.Medium))
	FieldLabelStyle   = style.Of(scaledFont(12.5), style.TextColor(style.Palette.TextMuted))
	SmallBodyStyle    = style.Of(scaledFont(12.5))
	CaptionStyle      = style.Of(scaledFont(12), style.TextColor(style.Palette.TextMuted))
	MonoStyle         = style.Font("monospace")
	monoBodyStyle     = style.Of(MonoStyle, scaledFont(12.5))
	SmallMonoStyle    = style.Of(MonoStyle, scaledFont(12))
	TabularStyle      = style.FontFeatures("tnum")

	// Motion presets (automatically respect system ReduceMotion preferences).
	ColorTransition = &ui.Transition{
		Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut},
		Colors:    true,
	}
	SidebarMotion             = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}
	SidebarCollapseTransition = &ui.Transition{
		Animation: SidebarMotion,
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
	switchThumbTransition = &ui.Transition{
		Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut},
		Pose:      true,
	}
	checkMarkTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 90 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
	}
	collapseTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 160 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
	}
	chevronRotateTransition = &ui.Transition{
		Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
		Pose:      true,
	}
	previewCardTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 110 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
		Flip:         true,
	}
	sheetTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 180 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
	}
	sheetBackdropTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 180 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
	}
	indicatorMotion = ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}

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
	textAreaStyle = style.Of(
		style.MinWidth(80), style.Radius(8), style.Padding(8, 10),
		style.Cursor(style.CursorText),
		style.Background(inputBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)),
		style.Focused(style.BorderColor(style.Palette.Accent)),
		style.Invalid(style.BorderColor(style.Palette.Danger)),
		ui.Animate(ColorTransition),
	)
	searchShellStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(6),
		style.MinHeight(32), style.MinWidth(120), style.Radius(8), style.Padding(0, 8, 0, 10),
		style.Background(inputBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)),
		style.FocusWithin(style.BorderColor(style.Palette.Accent)),
		ui.Animate(ColorTransition),
	)
	plainInputStyle = style.Of(
		style.Grow(1), style.MinWidth(0), style.Padding(5, 0),
		style.Background(style.Transparent), style.BorderWidth(0), style.Cursor(style.CursorText),
	)
	checkableRowStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(8),
		style.NoShrink(true), style.Radius(6), style.Cursor(style.CursorPointer),
	)
	checkboxBoxStyle = style.Of(
		style.Width(16), style.Height(16), style.Radius(4), style.NoShrink(true),
		style.Align(style.Center), style.Justify(style.Center),
		style.Background(inputBackground), style.BorderWidth(1), style.BorderColor(style.Palette.BorderStrong),
		style.GroupHover(style.BorderColor(style.Palette.Accent)),
		ui.Animate(ColorTransition),
	)
	checkboxCheckedBoxStyle = style.Of(
		style.Background(style.Palette.Accent), style.BorderColor(style.Palette.Accent),
		style.TextColor(style.Palette.AccentText),
	)
	switchTrackStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center),
		style.Width(36), style.Height(20), style.Padding(2), style.Radius(999), style.NoShrink(true),
		style.Background(style.Palette.SurfacePressed),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.GroupHover(style.BorderColor(style.Palette.BorderStrong)),
		ui.Animate(ColorTransition),
	)
	switchTrackOnStyle = style.Of(
		style.Background(style.Palette.Accent), style.BorderColor(style.Palette.Accent),
		style.GroupHover(style.BorderColor(style.Palette.Accent)),
	)
	switchThumbStyle = style.Of(
		style.Width(14), style.Height(14), style.Radius(999), style.NoShrink(true),
		style.Background(panelBackground),
		style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: style.RGBA(0, 0, 0, 0.22)}),
		ui.Animate(switchThumbTransition),
	)
	toggleGhostStyle = style.Of(
		style.Background(style.Transparent), style.TextColor(style.Palette.Text), style.BorderWidth(0),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
		style.Checked(
			style.Background(style.Palette.SurfaceHover), style.FontWeight(style.Medium),
		),
	)
	toggleGroupShellStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(2),
		style.Padding(3), style.Radius(9), style.NoShrink(true),
		style.Background(mutedSurface), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
	)
	popupPanelStyle = style.Of(
		style.Radius(10), scaledPad(4),
		style.Background(panelBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Shadow(style.BoxShadow{Y: 8, Blur: 24, Color: style.RGBA(0, 0, 0, 0.16)}),
		ui.Animate(popoverTransition),
		style.Enter(style.Opacity(0), style.Scale(0.97), style.Y(-4)),
		style.Exit(style.Opacity(0), style.Scale(0.97), style.Y(-4)),
	)
	popupOptionStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(8),
		style.Width(style.Fill), style.MinHeight(30), style.Padding(5, 8), style.Radius(6),
		style.Background(style.Transparent), style.TextColor(style.Palette.Text),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Focused(style.Background(style.Palette.SurfaceHover)),
		ui.Animate(ColorTransition),
	)
	comboboxOptionStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(8),
		style.Width(style.Fill), style.MinHeight(30), style.Padding(5, 8), style.Radius(6),
		style.Background(style.Transparent), style.TextColor(style.Palette.Text),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Checked(style.Background(style.Palette.SurfaceHover)),
		ui.Animate(ColorTransition),
	)
	tabsListPillStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(2),
		style.Padding(3), style.Radius(9), style.NoShrink(true),
		style.Background(mutedSurface), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
	)
	tabsListUnderlineStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(4),
		style.NoShrink(true),
		style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.Border),
	)
	tabPillStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.Center),
		style.Gap(6), style.MinHeight(28), style.Padding(4, 10), style.Radius(6), style.NoShrink(true),
		style.Position(style.Relative), style.ZIndex(1), style.Cursor(style.CursorPointer),
		style.FontSize(12.5), style.FontWeight(style.Medium),
		style.Background(style.Transparent), style.TextColor(style.Palette.TextMuted),
		style.Hover(style.TextColor(style.Palette.Text)),
		style.Checked(style.TextColor(style.Palette.Text), style.ZIndex(0)),
		ui.Animate(ColorTransition),
	)
	tabUnderlineStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.Center),
		style.Gap(6), style.MinHeight(34), style.Padding(6, 10), style.Radius(6), style.NoShrink(true),
		style.Position(style.Relative), style.Cursor(style.CursorPointer),
		style.FontSize(12.5), style.FontWeight(style.Medium),
		style.Background(style.Transparent), style.TextColor(style.Palette.TextMuted),
		style.Hover(style.TextColor(style.Palette.Text)),
		style.Checked(style.TextColor(style.Palette.Text)),
		ui.Animate(ColorTransition),
	)
	segmentedPillBgStyle = style.Of(
		style.Position(style.Absolute), style.Top(0), style.Right(0), style.Bottom(0), style.Left(0),
		style.Radius(6),
		style.Background(panelBackground),
		style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: style.RGBA(0, 0, 0, 0.08)}),
	)
	collapsibleTriggerStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.SpaceBetween),
		style.Gap(8), style.Width(style.Fill), style.MinHeight(36), style.Padding(8, 10),
		style.Radius(8), style.NoShrink(true), style.Cursor(style.CursorPointer),
		style.Background(style.Transparent), style.TextColor(style.Palette.Text),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
		ui.Animate(ColorTransition),
	)
	accordionTriggerStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.SpaceBetween),
		style.Gap(8), style.Width(style.Fill), style.MinHeight(40), style.Padding(10, 6),
		style.Radius(6), style.NoShrink(true), style.Cursor(style.CursorPointer),
		style.Background(style.Transparent), style.TextColor(style.Palette.Text),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
		ui.Animate(ColorTransition),
	)
	linkBaseStyle = style.Of(
		style.TextColor(style.Palette.Text), style.Underline(true),
		style.Cursor(style.CursorPointer),
		style.Hover(style.TextColor(style.Palette.TextMuted)),
		ui.Animate(ColorTransition),
	)
	meterBaseStyle = style.Of(
		style.MinWidth(60), style.Height(6), style.Radius(999),
		style.Background(style.Palette.SurfaceHover),
	)
	tableFrameStyle = style.Of(
		style.Radius(10), style.Overflow(style.Clip),
		style.Background(panelBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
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

func iconBoxForSize(size ButtonSize) style.Attr {
	switch size {
	case SizeMD:
		return iconBox32
	case SizeXS:
		return iconBox24
	default:
		return iconBox28
	}
}

func iconBoxSizeFor(size ButtonSize) float32 {
	switch size {
	case SizeMD:
		return 32
	case SizeXS:
		return 24
	default:
		return 28
	}
}

// IconButtonStyle returns a complete constant BaseStyle bundle for square icon buttons.
func IconButtonStyle(size ButtonSize, variant ButtonVariant) style.Attr {
	return style.Of(buttonBaseLayout, iconBoxForSize(size), style.Cursor(style.CursorPointer), BtnVariant(variant))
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

func buttonTextStyle(size ButtonSize) style.Attr {
	switch size {
	case SizeSM:
		return scaledFont(12.5)
	case SizeXS:
		return scaledFont(12)
	}
	return style.Attr{}
}

func tabTextStyle() style.Attr { return scaledFont(12.5) }

func tooltipStyleFor(scale float32) style.Attr {
	scale = normalizedTextScale(scale)
	// Padding stays unscaled here because SetTooltipStyle feeds tip.baseStyle,
	// which Theme.Spacing scales by text scale; FontSize is not scaled by Spacing.
	return style.Of(style.Radius(6), style.Padding(4, 8), style.FontSize(12*scale))
}

// Setup installs the global Base Nova theme, scrollbar, tooltip, and toast viewport
// on the current MyGo window. Call once at the root of the window's view.
func Setup() {
	ctx := ui.Current()
	// Watch's first apply runs now, before the first frame, so the initial scale
	// is already in place; later system changes update the same value.
	ui.Watch(func() float32 {
		return normalizedTextScale(ctx.Preferences().TextScale)
	}, func(next, prev float32) {
		if next != prev {
			textScaleSignal.Set(next)
		}
	})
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
	ui.Effect(func() {
		prefs := ctx.Preferences()
		prefs.Accent = style.Color{}
		// Follow the system text scale: Theme.FontSize and the explicit Base Nova
		// typography tokens scale together, and BaseStyle metrics follow Theme.Spacing.
		l, d := light.WithPreferences(prefs), dark.WithPreferences(prefs)
		scale := normalizedTextScale(prefs.TextScale)
		// BaseStyle metrics follow Theme.Spacing: paddings, gaps and minimum sizes
		// grow with text, while radii, borders and text-scale-independent geometry do not.
		l.Spacing, d.Spacing = 4*scale, 4*scale
		hoverA, activeA := float32(.32), float32(.45)
		if prefs.HighContrast {
			hoverA, activeA = .55, .72
		}
		// Leave ScrollbarStyle.Thumb zero so Theme.Scrollbar (boosted by HighContrast) drives rest color.
		l.ScrollbarStyle = ui.ScrollbarStyle{ThumbWidth: 6, TrackWidth: 10, MinLength: 24, Hover: lightText.Alpha(hoverA), Active: lightText.Alpha(activeA)}
		d.ScrollbarStyle = ui.ScrollbarStyle{ThumbWidth: 6, TrackWidth: 10, MinLength: 24, Hover: darkText.Alpha(hoverA), Active: darkText.Alpha(activeA)}
		ctx.SetThemes(l, d)
		ctx.SetTooltipStyle(tooltipStyleFor(scale))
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
