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
		style.Radius(12), style.Background(panelBackground),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Shadow(style.BoxShadow{Y: 12, Blur: 36, Color: style.RGBA(0, 0, 0, 0.25)}),
		ui.Animate(overlayEnterTransition),
		style.Enter(style.Opacity(0), style.Scale(0.96), style.Y(6)),
		style.Exit(style.Opacity(0), style.Scale(0.96), style.Y(6)),
	)
	toastCardStyle = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(10),
		style.Padding(10, 12), style.Radius(12),
		style.Background(panelBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Shadow(style.BoxShadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.18)}),
		ui.Animate(toastTransition),
		style.Enter(style.Opacity(0), style.Y(12), style.Scale(0.97)),
		style.Exit(style.Opacity(0), style.X(24), style.Scale(0.97)),
	)
)

func dialogSizeAttr(window *ui.Context, maxW, minW, minH float32) style.Attr {
	return style.Dynamic(func() style.Attr {
		size := window.Size().Get()
		width := min(maxW, max(minW, size.Width-32))
		maxH := max(minH, size.Height-32)
		return style.Of(style.Width(width), style.MaxHeight(maxH))
	})
}

// Dialog renders an adaptive Base Nova modal dialog (dismissible via Escape, backdrop click, or close button).
// Initial focus rests on the panel container so opening never auto-focuses the top-right close button.
func Dialog(open *ui.Signal[bool], title, subtitle string, body, footer func(), bodyScroll ...*ui.ScrollState) {
	window := ui.Current()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(dialogBackdropStyle)
		panel.Label(title).TabStop(false).FocusRing(false).Style(
			dialogPanelBaseStyle,
			dialogSizeAttr(window, 520, 280, 240),
		)
		if subtitle != "" {
			panel.Description(subtitle)
		}
		// Focus the panel container so opening never auto-focuses the top-right close button
		// (mygo@v1.0.0-beta.4 Focus() sets focusVisible=true; revisit if a quiet focus API is added).
		panel.Focus()
		ui.Row().Style(style.Padding(16, 12, 12, 16), style.Gap(8), style.Align(style.Start), style.NoShrink(true)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
				ui.Text(title).Style(cardTitleStyle, style.BreakAll(true))
				if subtitle != "" {
					ui.Text(subtitle).Style(CardDescStyle, style.BreakAll(true))
				}
			})
			IconButton("关闭", "关闭", iconX, SizeSM, VariantGhost).
				Style(style.TextColor(style.Palette.TextMuted)).
				OnClick(func() { open.Set(false) })
		})
		sv := ui.ScrollView().Style(style.Grow(1), style.MinHeight(0))
		if len(bodyScroll) > 0 && bodyScroll[0] != nil {
			sv.TrackScroll(bodyScroll[0])
		}
		sv.Children(func() {
			if body != nil {
				ui.Column().Style(style.Padding(0, 16, 16, 16), style.Gap(12), style.Align(style.Stretch)).Children(body)
			}
		})
		if footer != nil {
			CardFooter(footer).Style(style.NoShrink(true))
		}
	})
}

// ConfirmDialog renders a Base Nova modal confirmation dialog matching Dialog's chrome.
// Outside clicks are swallowed without dismissing; destructive confirmations focus Cancel by default,
// while non-destructive confirmations focus the primary confirm action.
func ConfirmDialog[T, M, C, K ui.StringValue](open *ui.Signal[bool], title T, message M, cancelLabel C, confirmLabel K, destructive func() bool, onConfirm func()) {
	window := ui.Current()
	closeDialog := func() { open.Set(false) }
	isDestructive := boolOrFalse(destructive)
	ui.Show(open.Get, func() {
		ui.Overlay(func() {
			// Neither backdrop nor panel attaches click/hover handlers so Modal() swallows outside clicks cleanly.
			ui.Column().Style(confirmBackdropStyle).Modal().Children(func() {
				ui.Column().Role(ui.RoleAlertDialog).Label(title).Description(message).
					OverlayShortcut(0, ui.KeyEscape, closeDialog).
					Style(
						dialogPanelBaseStyle,
						dialogSizeAttr(window, 420, 260, 200),
					).Children(func() {
					ui.Column().Style(style.Padding(16, 16, 8, 16), style.NoShrink(true)).Children(func() {
						ui.Text(title).Style(cardTitleStyle, style.BreakAll(true))
					})
					ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
						ui.Column().Style(style.Padding(0, 16, 16, 16), style.Align(style.Stretch)).Children(func() {
							ui.Text(message).Style(CardDescStyle, style.BreakAll(true))
						})
					})
					CardFooter(func() {
						ui.Row().Style(style.Justify(style.End), style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
							Button(cancelLabel, SizeSM, VariantOutline).OnClick(closeDialog)
							confirmBtn := Button(confirmLabel, SizeSM, VariantPrimary).Style(style.Dynamic(func() style.Attr {
								if isDestructive() {
									return BtnVariant(VariantDestructive)
								}
								return BtnVariant(VariantPrimary)
							})).OnClick(func() {
								closeDialog()
								if onConfirm != nil {
									onConfirm()
								}
							})
							// For destructive confirmations, Modal() naturally focuses Cancel (first focusable)
							// while preserving focusVisible; only non-destructive confirmations focus Confirm.
							if !ui.Untrack(isDestructive) {
								confirmBtn.AutoFocus()
							}
						})
					}).Style(style.NoShrink(true))
				})
			})
		})
	})
}

func toastViewport() {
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
			ui.Icon(iconCheckCircle).AccessHidden(true).Style(style.Width(16), style.Height(16), style.NoShrink(true), style.TextColor(style.Palette.Success))
		}
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
			titleStyle := style.Of(SmallBodyStyle, style.FontWeight(style.Medium), style.BreakAll(true))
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
			t.CloseButton().Label("关闭提示").Tooltip("关闭提示").BaseStyle(IconButtonStyle(SizeXS, VariantGhost)).Children(func() {
				ui.Icon(iconX).AccessHidden(true).Style(style.Width(13), style.Height(13), style.TextColor(style.Palette.TextMuted))
			})
		}
	})
}
