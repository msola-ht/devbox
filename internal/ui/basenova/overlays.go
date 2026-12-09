package basenova

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	dialogBackdropStyle = style.Of(
		style.Width(style.Fill), style.Height(style.Fill),
		style.Align(style.Center), style.Justify(style.Center),
		style.Padding(16), style.Background(style.RGBA(0, 0, 0, 0.35)),
	)
	confirmBackdropStyle = style.Of(
		dialogBackdropStyle,
		ui.Animate(backdropFadeTransition),
		style.Enter(style.Opacity(0)),
		style.Exit(style.Opacity(0)),
	)
	dialogPanelBaseStyle = style.Of(
		style.Align(style.Stretch), style.Padding(0), style.Overflow(style.Clip),
		style.Radius(12), style.Background(PanelBackground),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Shadow(style.BoxShadow{Y: 12, Blur: 36, Color: style.RGBA(0, 0, 0, 0.25)}),
		ui.Animate(overlayEnterTransition),
		style.Enter(style.Opacity(0), style.Scale(0.96), style.Y(6)),
		style.Exit(style.Opacity(0), style.Scale(0.96), style.Y(6)),
	)
	toastCardStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(10),
		style.Padding(10, 12), style.Radius(12),
		style.Background(PanelBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Shadow(style.BoxShadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.18)}),
		ui.Animate(toastTransition),
		style.Enter(style.Opacity(0), style.Y(12), style.Scale(0.97)),
		style.Exit(style.Opacity(0), style.X(24), style.Scale(0.97)),
	)
)

// Dialog renders an adaptive Base Nova modal dialog (dismissible via Escape, backdrop click, or close button).
func Dialog(open *ui.Signal[bool], title, subtitle string, body, footer func()) {
	window := ui.Current()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(dialogBackdropStyle)
		panel.Label(title).Style(
			dialogPanelBaseStyle,
			style.Dynamic(func() style.Attr {
				size := window.Size().Get()
				width := min(float32(520), max(float32(280), size.Width-32))
				maxH := max(float32(240), size.Height-32)
				return style.Of(style.Width(width), style.MaxHeight(maxH))
			}),
		)
		ui.Row().Style(style.Padding(16, 12, 12, 16), style.Gap(8), style.Align(style.Start), style.NoShrink(true)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
				ui.Text(title).Style(CardTitleStyle, style.BreakAll(true))
				if subtitle != "" {
					ui.Text(subtitle).Style(CardDescStyle, style.BreakAll(true))
				}
			})
			IconButton("关闭", "关闭", IconX, 28, VariantGhost).
				Style(style.TextColor(style.Palette.TextMuted)).
				OnClick(func() { open.Set(false) })
		})
		ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
			ui.Column().Style(style.Padding(0, 16, 16, 16), style.Gap(12), style.Align(style.Stretch)).Children(body)
		})
		if footer != nil {
			CardFooter(footer).Style(style.NoShrink(true))
		}
	})
}

// ConfirmDialog renders a Base Nova modal confirmation dialog matching Dialog's chrome.
// Outside clicks are swallowed without dismissing or clearing focus; Escape dismisses and returns focus.
func ConfirmDialog[T, M, C, K ui.StringValue](open *ui.Signal[bool], title T, message M, cancelLabel C, confirmLabel K, destructive bool, onConfirm func()) {
	window := ui.Current()
	closeDialog := func() { open.Set(false) }
	ui.Show(open.Get, func() {
		ui.Overlay(func() {
			// Neither backdrop nor panel attaches click/hover handlers so Modal() swallows outside clicks cleanly.
			ui.Column().Style(confirmBackdropStyle).Modal().Children(func() {
				ui.Column().Role(ui.RoleAlertDialog).Label(title).Description(message).
					OverlayShortcut(0, ui.KeyEscape, closeDialog).
					Style(
						dialogPanelBaseStyle,
						style.Dynamic(func() style.Attr {
							size := window.Size().Get()
							width := min(float32(420), max(float32(260), size.Width-32))
							maxH := max(float32(200), size.Height-32)
							return style.Of(style.Width(width), style.MaxHeight(maxH))
						}),
					).Children(func() {
					ui.Column().Style(style.Padding(16, 16, 8, 16), style.NoShrink(true)).Children(func() {
						ui.Text(title).Style(CardTitleStyle, style.BreakAll(true))
					})
					ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
						ui.Column().Style(style.Padding(0, 16, 16, 16), style.Align(style.Stretch)).Children(func() {
							ui.Text(message).Style(CardDescStyle, style.BreakAll(true))
						})
					})
					CardFooter(func() {
						ui.Row().Style(style.Justify(style.End), style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
							// Cancel is placed first so Modal() focuses it by default while preserving focusVisible.
							ui.ButtonBase().Label(cancelLabel).BaseStyle(ButtonStyle(SizeSM, VariantOutline)).OnClick(closeDialog).Children(func() {
								ui.Text(cancelLabel).Style(style.SingleLine(true))
							})
							variant := VariantPrimary
							if destructive {
								variant = VariantDestructive
							}
							ui.ButtonBase().Label(confirmLabel).BaseStyle(ButtonStyle(SizeSM, variant)).OnClick(func() {
								closeDialog()
								if onConfirm != nil {
									onConfirm()
								}
							}).Children(func() {
								ui.Text(confirmLabel).Style(style.SingleLine(true))
							})
						})
					}).Style(style.NoShrink(true))
				})
			})
		})
	})
}

// ToastViewport registers a global Base Nova card toast viewport in the bottom-right corner.
func ToastViewport() {
	window := ui.Current()
	ui.ToastViewportBase(func(v ui.Element) {
		// Never set Width(Fill)/Height(Fill) so the viewport stays 0x0 when empty and passes clicks through.
		v.Style(
			style.Position(style.Absolute), style.Bottom(16), style.Right(16),
			style.Gap(8), style.Align(style.End),
			style.Dynamic(func() style.Attr {
				w := window.Size().Get().Width
				return style.MaxWidth(min(float32(380), max(float32(240), w-32)))
			}),
		)
	}, func(t ui.ToastParts) {
		t.Root.Style(toastCardStyle)
		if t.Timeout < 0 {
			ui.Spinner().AccessHidden(true).Style(style.Width(16), style.Height(16), style.NoShrink(true))
		} else if t.Type == "error" {
			ui.Icon(IconAlertCircle).AccessHidden(true).Style(style.Width(16), style.Height(16), style.NoShrink(true), style.TextColor(style.Palette.Danger))
		} else if t.Type == "success" {
			ui.Icon(IconCheckCircle).AccessHidden(true).Style(style.Width(16), style.Height(16), style.NoShrink(true), style.TextColor(style.Palette.Success))
		}
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
			titleStyle := style.Of(style.FontSize(13), style.FontWeight(style.Medium), style.BreakAll(true))
			if t.Type == "error" {
				titleStyle = style.Of(titleStyle, style.TextColor(style.Palette.Danger))
			}
			ui.Text(t.Title).Style(titleStyle)
			if t.Description != "" {
				ui.Text(t.Description).Style(CaptionStyle, style.BreakAll(true))
			}
		})
		if t.Action != "" {
			t.ActionButton().BaseStyle(ButtonStyle(SizeSM, VariantOutline)).Children(func() {
				ui.Text(t.Action).Style(style.SingleLine(true))
			})
		}
		if t.Timeout >= 0 {
			t.CloseButton().Label("关闭提示").Tooltip("关闭提示").BaseStyle(IconButtonStyle(24, VariantGhost)).Children(func() {
				ui.Icon(IconX).AccessHidden(true).Style(style.Width(13), style.Height(13), style.TextColor(style.Palette.TextMuted))
			})
		}
	})
}
