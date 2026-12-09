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
	modalBackdropStyle = style.Of(
		dialogBackdropStyle,
		ui.Animate(backdropFadeTransition),
		style.Enter(style.Opacity(0)),
		style.Exit(style.Opacity(0)),
	)
	confirmScrimStyle = style.Of(
		style.Position(style.Absolute), style.Top(0), style.Right(0), style.Bottom(0), style.Left(0),
		style.Background(style.RGBA(0, 0, 0, 0.35)),
		ui.Animate(backdropFadeTransition),
		style.Enter(style.Opacity(0)),
		style.Exit(style.Opacity(0)),
	)
	confirmPanelPositionStyle = style.Attach(style.AnchorCenter, style.AnchorCenter)
	sheetBackdropBaseStyle    = style.Of(
		style.Width(style.Fill), style.Height(style.Fill),
		style.Padding(0), style.Background(style.RGBA(0, 0, 0, 0.35)),
		ui.Animate(sheetBackdropTransition),
		style.Enter(style.Opacity(0)),
		style.Exit(style.Opacity(0)),
	)
	popoverCardStyle = style.Of(
		style.Radius(10), scaledPad(12),
		style.Background(panelBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Shadow(style.BoxShadow{Y: 8, Blur: 24, Color: style.RGBA(0, 0, 0, 0.16)}),
		ui.Animate(popoverTransition),
		style.Enter(style.Opacity(0), style.Scale(0.97), style.Y(-4)),
		style.Exit(style.Opacity(0), style.Scale(0.97), style.Y(-4)),
	)
	previewCardPanelStyle = style.Of(
		style.Radius(10), scaledPad(12), style.MaxWidth(320),
		style.Background(panelBackground), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Shadow(style.BoxShadow{Y: 8, Blur: 24, Color: style.RGBA(0, 0, 0, 0.16)}),
		ui.Animate(previewCardTransition),
		style.Enter(style.Opacity(0), style.Scale(0.96), style.Y(-4)),
		style.Exit(style.Opacity(0), style.Scale(0.96), style.Y(-4)),
	)
	sheetPanelBaseStyle = style.Of(
		style.Align(style.Stretch), style.Padding(0), style.Overflow(style.Clip),
		style.Background(panelBackground), style.BorderColor(style.Palette.Border),
		style.Shadow(style.BoxShadow{Y: 12, Blur: 36, Color: style.RGBA(0, 0, 0, 0.25)}),
		ui.Animate(sheetTransition),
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
		style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(scaled(10)),
		scaledPad(10, 12), style.Radius(12),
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
		// Explicit Style overrides DialogBase's auto fadeWith so backdrop exit matches panel's 120ms EaseIn.
		backdrop.Style(modalBackdropStyle)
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
		ui.Row().Style(scaledPad(16, 12, 12, 16), style.Gap(scaled(8)), style.Align(style.Start), style.NoShrink(true)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(scaled(3))).Children(func() {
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
				ui.Column().Style(scaledPad(0, 16, 16, 16), style.Gap(scaled(12)), style.Align(style.Stretch)).Children(body)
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
			// Mount scrim and modal panel as direct Overlay children so MyGo triggers
			// Enter and Exit transitions on both simultaneously; Modal() on the panel
			// makes the entire overlay modal (swallowing outside clicks without dismissing).
			ui.Box().AccessHidden(true).Style(confirmScrimStyle)
			ui.Column().Modal().Role(ui.RoleAlertDialog).Label(title).Description(message).
				OverlayShortcut(0, ui.KeyEscape, closeDialog).
				Style(
					dialogPanelBaseStyle,
					confirmPanelPositionStyle,
					dialogSizeAttr(window, 420, 260, 200),
				).Children(func() {
				ui.Column().Style(scaledPad(16, 16, 8, 16), style.NoShrink(true)).Children(func() {
					ui.Text(title).Style(cardTitleStyle, style.BreakAll(true))
				})
				ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
					ui.Column().Style(scaledPad(0, 16, 16, 16), style.Align(style.Stretch)).Children(func() {
						ui.Text(message).Style(CardDescStyle, style.BreakAll(true))
					})
				})
				CardFooter(func() {
					ui.Row().Style(style.Justify(style.End), style.Wrap(true), style.Gap(scaled(8)), style.Align(style.Center)).Children(func() {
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
}

func toastViewport() {
	window := ui.Current()
	ui.ToastViewportBase(func(v ui.Element) {
		// Never set Width(Fill)/Height(Fill) so the viewport stays 0x0 when empty and passes clicks through.
		v.Style(
			style.Position(style.Absolute), style.Bottom(16), style.Right(16),
			style.Gap(scaled(8)), style.Align(style.End),
			style.Dynamic(func() style.Attr {
				w := window.Size().Get().Width
				scale := normalizedTextScale(textScaleSignal.Get())
				return style.MaxWidth(min(380*scale, max(float32(1), w-32)))
			}),
		)
	}, func(t ui.ToastParts) {
		t.Root.Style(toastCardStyle)
		if t.Timeout < 0 {
			ui.Spinner().AccessHidden(true).Style(style.Width(scaled(16)), style.Height(scaled(16)), style.NoShrink(true))
		} else if t.Type == "error" {
			ui.Icon(IconAlertCircle).AccessHidden(true).Style(style.Width(scaled(16)), style.Height(scaled(16)), style.NoShrink(true), style.TextColor(style.Palette.Danger))
		} else if t.Type == "success" {
			ui.Icon(IconCheckCircle).AccessHidden(true).Style(style.Width(scaled(16)), style.Height(scaled(16)), style.NoShrink(true), style.TextColor(style.Palette.Success))
		}
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(scaled(2))).Children(func() {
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
			t.ActionButton().BaseStyle(ButtonStyle(SizeSM, VariantOutline)).Style(buttonTextStyle(SizeSM)).Children(func() {
				ui.Text(t.Action).Style(style.SingleLine(true))
			})
		}
		if t.Timeout >= 0 {
			t.CloseButton().Label("关闭提示").Tooltip("关闭提示").BaseStyle(IconButtonStyle(SizeXS, VariantGhost)).Children(func() {
				ui.Icon(iconX).AccessHidden(true).Style(style.Width(scaled(13)), style.Height(scaled(13)), style.TextColor(style.Palette.TextMuted))
			})
		}
	})
}

// Popover attaches a Base Nova styled popover panel to anchor with flip-aware enter/exit transitions.
func Popover(anchor ui.Element, open *ui.Signal[bool], content func(), place ...ui.Placement) {
	if len(place) == 0 {
		place = []ui.Placement{{Side: ui.SideBottom, Align: style.Start, Offset: 4, EdgeMargin: 8}}
	}
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		panel.Style(popoverCardStyle)
		if content != nil {
			content()
		}
	}, place...)
}

// PreviewCard attaches a hover/focus-triggered Base Nova preview card to trigger with
// safe-area pointer bridging and anchor-origin scale/fade transitions.
func PreviewCard(trigger ui.Element, content func(), options ...ui.PreviewCardOptions) {
	if len(options) == 0 {
		options = []ui.PreviewCardOptions{{Placement: ui.Placement{Side: ui.SideBottom, Align: style.Center, Offset: 8, EdgeMargin: 8}}}
	}
	ui.PreviewCardBase(trigger, func(panel ui.Element) {
		panel.Style(previewCardPanelStyle)
		if content != nil {
			content()
		}
	}, options...)
}

// ContextMenu attaches a Base Nova styled in-window context menu (right-click / Shift+F10)
// to target, sharing Base Nova popover menu transitions and item styles.
func ContextMenu(target ui.Element, build func(*ui.Menu)) ui.Element {
	return target.PopoverMenu(func(m *ui.Menu) {
		m.Style(popoverMenuOpts.Panel).ItemStyle(popoverMenuOpts.Item)
		if build != nil {
			build(m)
		}
	})
}

// SheetSide selects which window edge a Sheet slides in from.
type SheetSide uint8

const (
	SheetRight SheetSide = iota
	SheetLeft
	SheetBottom
	SheetTop
)

// SheetConfig configures a Base Nova edge-docked drawer/sheet overlay.
type SheetConfig struct {
	Side     SheetSide
	Title    string
	Subtitle string
	// MaxSize caps the sheet width (left/right) or height (top/bottom). Defaults to 400 / 360.
	MaxSize    float32
	Body       func()
	Footer     func()
	BodyScroll *ui.ScrollState
}

// Sheet renders a Base Nova slide-over drawer/sheet backed by ui.DialogBase,
// supporting all four edges with synchronized backdrop fade, slide enter/exit transitions,
// adaptive sizing down to 480x360 windows, Escape/backdrop dismissal, and focus restoration.
func Sheet(open *ui.Signal[bool], cfg SheetConfig) {
	window := ui.Current()
	maxSize := cfg.MaxSize
	if maxSize <= 0 {
		if cfg.Side == SheetTop || cfg.Side == SheetBottom {
			maxSize = 360
		} else {
			maxSize = 400
		}
	}
	rtl := window.Direction() == ui.RightToLeft
	var backdropAlign, panelChrome, slideEnter, slideExit style.Attr
	switch cfg.Side {
	case SheetLeft:
		justify := style.Start
		if rtl {
			justify = style.End
		}
		backdropAlign = style.Of(style.Direction(style.Horizontal), style.Align(style.Stretch), style.Justify(justify))
		panelChrome = style.Of(style.Height(style.Fill), style.BorderWidth(0, 1, 0, 0))
		slideEnter = style.Enter(style.TranslatePercent(-100, 0), style.Opacity(0))
		slideExit = style.Exit(style.TranslatePercent(-100, 0), style.Opacity(0))
	case SheetBottom:
		backdropAlign = style.Of(style.Direction(style.Vertical), style.Align(style.Stretch), style.Justify(style.End))
		panelChrome = style.Of(style.Width(style.Fill), style.BorderWidth(1, 0, 0, 0))
		slideEnter = style.Enter(style.TranslatePercent(0, 100), style.Opacity(0))
		slideExit = style.Exit(style.TranslatePercent(0, 100), style.Opacity(0))
	case SheetTop:
		backdropAlign = style.Of(style.Direction(style.Vertical), style.Align(style.Stretch), style.Justify(style.Start))
		panelChrome = style.Of(style.Width(style.Fill), style.BorderWidth(0, 0, 1, 0))
		slideEnter = style.Enter(style.TranslatePercent(0, -100), style.Opacity(0))
		slideExit = style.Exit(style.TranslatePercent(0, -100), style.Opacity(0))
	default: // SheetRight
		justify := style.End
		if rtl {
			justify = style.Start
		}
		backdropAlign = style.Of(style.Direction(style.Horizontal), style.Align(style.Stretch), style.Justify(justify))
		panelChrome = style.Of(style.Height(style.Fill), style.BorderWidth(0, 0, 0, 1))
		slideEnter = style.Enter(style.TranslatePercent(100, 0), style.Opacity(0))
		slideExit = style.Exit(style.TranslatePercent(100, 0), style.Opacity(0))
	}

	sizeAttr := style.Dynamic(func() style.Attr {
		size := window.Size().Get()
		if cfg.Side == SheetTop || cfg.Side == SheetBottom {
			h := min(maxSize, max(float32(200), size.Height-48))
			return style.MaxHeight(h)
		}
		w := min(maxSize, max(float32(260), size.Width-32))
		return style.Width(w)
	})

	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(sheetBackdropBaseStyle, backdropAlign)
		panel.Label(cfg.Title).TabStop(false).FocusRing(false).Style(
			sheetPanelBaseStyle, panelChrome, slideEnter, slideExit, sizeAttr,
		)
		if cfg.Subtitle != "" {
			panel.Description(cfg.Subtitle)
		}
		panel.Focus()
		ui.Row().Style(scaledPad(16, 12, 12, 16), style.Gap(scaled(8)), style.Align(style.Start), style.NoShrink(true)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(scaled(3))).Children(func() {
				if cfg.Title != "" {
					ui.Text(cfg.Title).Style(cardTitleStyle, style.BreakAll(true))
				}
				if cfg.Subtitle != "" {
					ui.Text(cfg.Subtitle).Style(CardDescStyle, style.BreakAll(true))
				}
			})
			IconButton("关闭", "关闭", iconX, SizeSM, VariantGhost).
				Style(style.TextColor(style.Palette.TextMuted)).
				OnClick(func() { open.Set(false) })
		})
		sv := ui.ScrollView().Style(style.Grow(1), style.MinHeight(0))
		if cfg.BodyScroll != nil {
			sv.TrackScroll(cfg.BodyScroll)
		}
		sv.Children(func() {
			if cfg.Body != nil {
				ui.Column().Style(scaledPad(0, 16, 16, 16), style.Gap(scaled(12)), style.Align(style.Stretch)).Children(cfg.Body)
			}
		})
		if cfg.Footer != nil {
			CardFooter(cfg.Footer).Style(style.NoShrink(true))
		}
	})
}
