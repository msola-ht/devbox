package basenova

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func boolOrFalse(fn func() bool) func() bool {
	if fn != nil {
		return fn
	}
	return func() bool { return false }
}

// CopyText writes value to the system clipboard and posts a status toast.
func CopyText(window *ui.Context, value string) {
	window.WriteClipboardThen(value, func(err error) {
		if err != nil {
			window.AddToast(ui.Toast{Title: "复制失败：" + err.Error(), Type: "error"})
			return
		}
		window.AddToast(ui.Toast{Title: "已复制", Type: "success"})
	})
}

// Button renders a single-line Base Nova button accepting static or reactive labels.
func Button[L ui.StringValue](label L, size ButtonSize, variant ButtonVariant) ui.Element {
	return ui.ButtonBase().Label(label).BaseStyle(ButtonStyle(size, variant)).Style(buttonTextStyle(size)).Children(func() {
		ui.Text(label).Style(style.SingleLine(true))
	})
}

// IconTextButton renders a Base Nova button with a leading icon sized to match ButtonSize.
func IconTextButton[L ui.StringValue](label L, icon *ui.SVG, size ButtonSize, variant ButtonVariant) ui.Element {
	iconSz := scaled(iconSizeForButton(size))
	return ui.ButtonBase().Label(label).BaseStyle(ButtonStyle(size, variant)).Style(buttonTextStyle(size)).Children(func() {
		ui.Icon(icon).AccessHidden(true).Style(style.Width(iconSz), style.Height(iconSz))
		ui.Text(label).Style(style.SingleLine(true))
	})
}

// IconButton renders a square icon-only button with an accessible label, tooltip,
// and support for static or reactive SVG icons.
func IconButton[L, T ui.StringValue, V ui.SVGValue](label L, tooltip T, icon V, size ButtonSize, variant ButtonVariant) ui.Element {
	iconSz := scaled(iconSizeForSquare(size))
	return ui.ButtonBase().Label(label).Tooltip(tooltip).BaseStyle(IconButtonStyle(size, variant)).Children(func() {
		el := ui.Icon(icon).AccessHidden(true)
		if _, static := any(icon).(*ui.SVG); !static {
			el.ContentTransition(ui.ContentTransition{})
		}
		el.Style(style.Width(iconSz), style.Height(iconSz))
	})
}

// ActionButtonConfig configures a Base Nova button with optional leading icon,
// loading spinner, dynamic variant, responsive icon-only collapse, and soft-disabled state.
type ActionButtonConfig struct {
	Text           func() string
	Label          func() string // Optional accessible label override; defaults to Text.
	Size           ButtonSize
	Variant        ButtonVariant
	DynamicVariant func() ButtonVariant
	Icon           *ui.SVG
	DynamicIcon    func() *ui.SVG
	Loading        func() bool
	ShowLabel      func() bool
	SoftDisabled   func() bool
}

// ActionButton renders a Base Nova button supporting loading spinners without coupling
// loading to hard disable, plus optional dynamic icon/variant and narrow-window label collapse.
func ActionButton(cfg ActionButtonConfig) ui.Element {
	iconSz := scaled(iconSizeForButton(cfg.Size))
	iconBox := scaled(iconBoxSizeFor(cfg.Size))
	btn := ui.ButtonBase().BaseStyle(ButtonStyle(cfg.Size, cfg.Variant)).Style(buttonTextStyle(cfg.Size))
	if cfg.Label != nil {
		btn.Label(cfg.Label)
	} else if cfg.Text != nil {
		btn.Label(cfg.Text)
	}
	if cfg.SoftDisabled != nil {
		btn.AccessDisabled(cfg.SoftDisabled)
	}
	if cfg.DynamicVariant != nil || cfg.ShowLabel != nil || cfg.SoftDisabled != nil {
		btn.Style(style.Dynamic(func() style.Attr {
			var attrs []style.Attr
			if cfg.DynamicVariant != nil {
				attrs = append(attrs, BtnVariant(cfg.DynamicVariant()))
			}
			if cfg.ShowLabel != nil && !cfg.ShowLabel() {
				attrs = append(attrs, iconBoxForSize(cfg.Size), style.Width(iconBox), style.Height(iconBox))
			}
			if cfg.SoftDisabled != nil && cfg.SoftDisabled() {
				attrs = append(attrs, SoftDisabledStyle)
			}
			return style.Of(attrs...)
		}))
	}
	return btn.Children(func() {
		renderSpinner := func() {
			ui.Spinner().AccessHidden(true).Style(style.Width(iconSz), style.Height(iconSz), style.NoShrink(true))
		}
		switch {
		case cfg.DynamicIcon != nil || cfg.Icon != nil:
			renderIcon := func() {
				if cfg.DynamicIcon != nil {
					ui.Icon(cfg.DynamicIcon).AccessHidden(true).ContentTransition(ui.ContentTransition{}).
						Style(style.Width(iconSz), style.Height(iconSz), style.NoShrink(true))
					return
				}
				ui.Icon(cfg.Icon).AccessHidden(true).Style(style.Width(iconSz), style.Height(iconSz), style.NoShrink(true))
			}
			if cfg.Loading != nil {
				ui.Show(cfg.Loading, renderSpinner, renderIcon)
			} else {
				renderIcon()
			}
		case cfg.Loading != nil:
			ui.Show(cfg.Loading, renderSpinner)
		}
		if cfg.Text != nil {
			if cfg.ShowLabel != nil {
				ui.Show(cfg.ShowLabel, func() {
					ui.Text(cfg.Text).Style(style.SingleLine(true))
				})
			} else {
				ui.Text(cfg.Text).Style(style.SingleLine(true))
			}
		}
	})
}

// LoadingIconButtonConfig configures a square icon button that swaps its glyph for a spinner
// while Loading returns true without coupling loading to disabled state.
type LoadingIconButtonConfig struct {
	Label       func() string
	Tooltip     func() string
	Size        ButtonSize
	Variant     ButtonVariant
	Icon        *ui.SVG
	DynamicIcon func() *ui.SVG
	IconColor   func() style.Color
	Loading     func() bool
}

// LoadingIconButton renders a square icon button with optional loading spinner and dynamic icon/color.
func LoadingIconButton(cfg LoadingIconButtonConfig) ui.Element {
	iconSz := scaled(iconSizeForSquare(cfg.Size))
	btn := ui.ButtonBase().BaseStyle(IconButtonStyle(cfg.Size, cfg.Variant))
	if cfg.Label != nil {
		btn.Label(cfg.Label)
	}
	if cfg.Tooltip != nil {
		btn.Tooltip(cfg.Tooltip)
	}
	return btn.Children(func() {
		renderIcon := func() {
			var el ui.Element
			if cfg.DynamicIcon != nil {
				el = ui.Icon(cfg.DynamicIcon).AccessHidden(true).ContentTransition(ui.ContentTransition{})
			} else if cfg.Icon != nil {
				el = ui.Icon(cfg.Icon).AccessHidden(true)
			} else {
				return
			}
			if cfg.IconColor != nil {
				el.Style(style.Width(iconSz), style.Height(iconSz), style.Dynamic(func() style.Attr {
					return style.TextColor(cfg.IconColor())
				}))
			} else {
				el.Style(style.Width(iconSz), style.Height(iconSz))
			}
		}
		if cfg.Loading != nil {
			ui.Show(cfg.Loading, func() {
				ui.Spinner().AccessHidden(true).Style(style.Width(iconSz), style.Height(iconSz))
			}, renderIcon)
		} else {
			renderIcon()
		}
	})
}

// RefreshButton renders a SizeSM icon button that swaps to a spinner while spinning,
// and can be disabled independently without showing a false spinner.
func RefreshButton(label string, spinning, disabled func() bool, refresh func(), variant ButtonVariant) ui.Element {
	isSpinning := boolOrFalse(spinning)
	isDisabled := func() bool {
		return isSpinning() || (disabled != nil && disabled())
	}
	tooltip := func() string {
		if isSpinning() {
			return "正在" + label
		}
		return label
	}
	return LoadingIconButton(LoadingIconButtonConfig{
		Label:   func() string { return label },
		Tooltip: tooltip,
		Size:    SizeSM,
		Variant: variant,
		Icon:    IconRefresh,
		Loading: isSpinning,
	}).Disabled(isDisabled).OnClick(refresh)
}

// MenuButtonConfig configures a Base Nova button trigger attached to a styled popover menu.
type MenuButtonConfig struct {
	Text        func() string
	Label       func() string // Optional accessible label override; defaults to Text.
	Size        ButtonSize
	Variant     ButtonVariant
	Icon        *ui.SVG
	DynamicIcon func() *ui.SVG
	Busy        func() bool
	Placement   ui.Placement
	BuildMenu   func(*ui.Menu)
}

// MenuButton renders a Base Nova button with a trailing chevron that opens a Base Nova popover menu.
func MenuButton(cfg MenuButtonConfig) ui.Element {
	iconSz := scaled(iconSizeForButton(cfg.Size))
	menuOpts := popoverMenuOpts
	if cfg.Placement.Side != 0 || cfg.Placement.Align != 0 || cfg.Placement.Offset != 0 || cfg.Placement.EdgeMargin != 0 || cfg.Placement.MatchWidth {
		menuOpts.Placement = cfg.Placement
	}
	btn := ui.ButtonBase().BaseStyle(ButtonStyle(cfg.Size, cfg.Variant)).Style(buttonTextStyle(cfg.Size))
	if cfg.Label != nil {
		btn.Label(cfg.Label)
	} else if cfg.Text != nil {
		btn.Label(cfg.Text)
	}
	return btn.PopoverMenuButton(cfg.BuildMenu, menuOpts).Children(func() {
		renderSpinner := func() {
			ui.Spinner().AccessHidden(true).Style(style.Width(iconSz), style.Height(iconSz), style.NoShrink(true))
		}
		switch {
		case cfg.DynamicIcon != nil || cfg.Icon != nil:
			renderIcon := func() {
				if cfg.DynamicIcon != nil {
					ui.Icon(cfg.DynamicIcon).AccessHidden(true).ContentTransition(ui.ContentTransition{}).
						Style(style.Width(iconSz), style.Height(iconSz), style.NoShrink(true))
					return
				}
				ui.Icon(cfg.Icon).AccessHidden(true).Style(style.Width(iconSz), style.Height(iconSz), style.NoShrink(true))
			}
			if cfg.Busy != nil {
				ui.Show(cfg.Busy, renderSpinner, renderIcon)
			} else {
				renderIcon()
			}
		case cfg.Busy != nil:
			ui.Show(cfg.Busy, renderSpinner)
		}
		if cfg.Text != nil {
			ui.Text(cfg.Text).Style(style.SingleLine(true), style.MinWidth(0), style.Shrink(1))
		}
		ui.Icon(IconChevronsUpDown).AccessHidden(true).Style(
			style.Width(iconSz), style.Height(iconSz), style.NoShrink(true), style.TextColor(style.Palette.TextMuted),
		)
	})
}

// InlineLoading renders a muted inline spinner and status text (role="status").
// Mount inside ui.Show(busy, ...) so the spinner unmounts when idle.
func InlineLoading[L ui.StringValue](label L, size ButtonSize) ui.Element {
	spinnerSz := scaled(14)
	textStyle := CardDescStyle
	switch size {
	case SizeSM:
		spinnerSz = scaled(13)
		textStyle = CaptionStyle
	case SizeXS:
		spinnerSz = scaled(12)
		textStyle = CaptionStyle
	}
	return ui.Row().Style(style.Align(style.Center), style.Gap(scaled(6))).Children(func() {
		ui.Spinner().AccessHidden(true).Style(style.Width(spinnerSz), style.Height(spinnerSz), style.NoShrink(true))
		ui.Text(label).Role(ui.RoleStatus).Style(textStyle)
	})
}

// MenuSectionLabel appends a non-interactive Base Nova section heading to a popover menu.
// Note: mygo@v1.0.0-beta.4 lacks a native Menu.Section API, so this uses a disabled item.
func MenuSectionLabel(m *ui.Menu, label string) {
	if m == nil || label == "" {
		return
	}
	m.Item(label).Disabled(true).Content(func(ui.MenuItemContent) {
		ui.Text(label).Style(CaptionStyle, style.FontWeight(style.Medium), style.SingleLine(true))
	})
}

// MenuAction appends a popover menu action item with an inline leading icon and highlight-aware colors.
func MenuAction(m *ui.Menu, label string, icon *ui.SVG, disabled bool, onClick func()) {
	MenuChoiceDynamic(m, label, nil, icon, false, disabled, onClick)
}

// MenuChoice appends a selectable popover menu item with an inline leading icon, optional subtitle,
// and a trailing checkmark when selected.
func MenuChoice(m *ui.Menu, label, subtitle string, icon *ui.SVG, selected bool, onClick func()) {
	var renderSub func(highlighted func() bool)
	if subtitle != "" {
		renderSub = func(highlighted func() bool) {
			ui.Text(subtitle).Style(CaptionStyle, style.SingleLine(true), style.MinWidth(0), MenuSubtitleColor(highlighted)).TooltipTruncated()
		}
	}
	MenuChoiceDynamic(m, label, renderSub, icon, selected, false, onClick)
}

// MenuPathChoice appends a selectable popover menu item whose subtitle is rendered
// as a middle-truncated monospace path/address with full-value tooltip.
func MenuPathChoice(m *ui.Menu, label, path string, icon *ui.SVG, selected bool, onClick func()) {
	var renderSub func(highlighted func() bool)
	if path != "" {
		renderSub = func(highlighted func() bool) {
			ui.Text(path).Style(SmallMonoStyle, style.SingleLine(true), style.MinWidth(0), MenuSubtitleColor(highlighted)).
				TruncateMiddle().TooltipTruncated()
		}
	}
	MenuChoiceDynamic(m, label, renderSub, icon, selected, false, onClick)
}

// MenuSubtitleColor returns a highlight-aware dynamic text color for custom popover menu subtitles.
func MenuSubtitleColor(highlighted func() bool) style.Attr {
	return style.Dynamic(func() style.Attr {
		if highlighted != nil && highlighted() {
			return style.TextColor(style.Palette.AccentText)
		}
		return style.TextColor(style.Palette.TextMuted)
	})
}

// MenuChoiceDynamic appends a selectable popover menu item with a custom highlight-aware subtitle renderer.
func MenuChoiceDynamic(m *ui.Menu, label string, subtitle func(highlighted func() bool), icon *ui.SVG, selected, disabled bool, onClick func()) {
	if m == nil {
		return
	}
	item := m.Item(label)
	if disabled {
		item.Disabled(true)
	}
	if onClick != nil {
		item.OnClick(onClick)
	}
	item.Content(func(mc ui.MenuItemContent) {
		hi := func() bool { return !mc.Disabled && mc.Highlighted.Get() }
		fg := style.Dynamic(func() style.Attr {
			if mc.Disabled {
				return style.TextColor(style.Palette.TextMuted)
			}
			if hi() {
				return style.TextColor(style.Palette.AccentText)
			}
			return style.TextColor(style.Palette.Text)
		})
		ui.Row().Style(style.Align(style.Center), style.Gap(scaled(8)), style.Grow(1), style.MinWidth(0)).Children(func() {
			if icon != nil {
				ui.Icon(icon).AccessHidden(true).Style(style.Width(scaled(15)), style.Height(scaled(15)), style.NoShrink(true), fg)
			}
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(scaled(2))).Children(func() {
				ui.Text(label).Style(style.SingleLine(true), style.MinWidth(0), fg)
				if subtitle != nil {
					subtitle(hi)
				}
			})
			if selected {
				ui.Icon(iconCheck).AccessHidden(true).Style(style.Width(scaled(14)), style.Height(scaled(14)), style.NoShrink(true), fg)
			}
		})
	})
}

// IconHint renders a 28x28 focusable icon indicator with an accessible label and tooltip.
func IconHint(label, tooltip string, icon *ui.SVG) ui.Element {
	return ui.Box().Focusable().Label(label).Tooltip(tooltip).
		BaseStyle(iconBox28).Style(style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		ui.Icon(icon).AccessHidden(true).Style(style.Width(scaled(14)), style.Height(scaled(14)), style.TextColor(style.Palette.TextMuted))
	})
}

// Skeleton renders a pulsing Base Nova placeholder bar driven by LiveOpacity (no layout invalidation).
// Pass width <= 0 to fill available horizontal space; radius <= 0 defaults to 6.
func Skeleton(width, height, radius float32) ui.Element {
	if radius <= 0 {
		radius = 6
	}
	pulse := ui.Keyframes([]ui.Keyframe{
		{At: 0, Value: 1},
		{At: 750 * time.Millisecond, Value: 0.45, Ease: ui.EaseInOut},
		{At: 1500 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
	}, ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true})
	sizeAttr := style.Width(style.Fill)
	if width > 0 {
		sizeAttr = style.Width(width)
	}
	return ui.Box().AccessHidden(true).Style(
		sizeAttr, style.Height(height), style.Radius(radius),
		style.Background(style.Palette.SurfaceHover), ui.LiveOpacity(pulse),
	)
}

// Badge renders a Base Nova outline pill badge.
func Badge[L ui.StringValue](text L) ui.Element {
	window := ui.Current()
	return ui.Box().BaseStyle(badgeBaseStyle).Children(func() {
		ui.Text(text).Style(
			style.FontSize(func() float32 {
				scale := normalizedTextScale(textScaleSignal.Get())
				return max(window.Theme().FontSize-2*scale, 1)
			}),
			style.SingleLine(true),
		)
	})
}

// StatusDot renders an 8x8 circular status indicator accepting static or reactive colors.
func StatusDot[V style.ColorValue](color V) ui.Element {
	return ui.Box().AccessHidden(true).Style(statusDotBaseStyle, style.Background(color))
}

// ProgressBar renders a Base Nova 4px rounded progress bar (negative value = indeterminate).
func ProgressBar[V ui.FloatValue](value V) ui.Element {
	return ui.ProgressBar(value).Style(progressBarBaseStyle)
}

// AlertConfig configures an orthogonal Base Nova Alert banner.
type AlertConfig struct {
	Kind           AlertKind
	Title          func() string
	Message        func() string
	ActionLabel    string
	ActionDisabled func() bool
	OnAction       func()
}

// Alert renders a bordered status banner with semantic icon, optional title, and optional trailing action.
func Alert(cfg AlertConfig) ui.Element {
	icon, color := IconAlertCircle, style.Palette.Text
	switch cfg.Kind {
	case AlertWarning:
		icon, color = IconAlertTriangle, style.Palette.Warning
	case AlertDestructive:
		color = style.Palette.Danger
	case AlertSuccess:
		icon, color = IconCheckCircle, style.Palette.Success
	}
	align := style.Center
	if cfg.Title != nil {
		align = style.Start
	}
	role := ui.RoleStatus
	if cfg.Kind == AlertDestructive {
		role = ui.RoleAlert
	}
	return ui.Row().Role(role).BaseStyle(alertBoxStyle).Style(style.Align(align)).Children(func() {
		iconStyle := style.Of(style.Width(scaled(16)), style.Height(scaled(16)), style.NoShrink(true), style.TextColor(color))
		if cfg.Title != nil {
			iconStyle = style.Of(iconStyle, style.MarginTop(scaled(2)))
		}
		ui.Icon(icon).AccessHidden(true).Style(iconStyle)
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(scaled(2))).Children(func() {
			if cfg.Title != nil {
				ui.Show(func() bool { return cfg.Title() != "" }, func() {
					ui.Text(cfg.Title).Style(SmallBodyStyle, style.FontWeight(style.Medium), style.TextColor(color), style.BreakAll(true))
				})
			}
			if cfg.Message != nil {
				msgColor := color
				if cfg.Title != nil && cfg.Kind == AlertDefault {
					msgColor = style.Palette.TextMuted
				}
				ui.Text(cfg.Message).Style(SmallBodyStyle, style.BreakAll(true), style.TextColor(msgColor))
			}
		})
		if cfg.ActionLabel != "" && cfg.OnAction != nil {
			btn := Button(cfg.ActionLabel, SizeSM, VariantOutline).Style(style.AlignSelf(style.Center)).OnClick(cfg.OnAction)
			if cfg.ActionDisabled != nil {
				btn.Disabled(cfg.ActionDisabled)
			}
		}
	})
}

// TruncatedPath renders a single-line middle-truncated monospace path with automatic full-path tooltip.
func TruncatedPath(path string, copyable bool) ui.Element {
	window := ui.Current()
	return ui.Row().Style(style.Align(style.Center), style.Gap(scaled(4)), style.MinWidth(0)).Children(func() {
		ui.Text(path).Style(monoBodyStyle, style.SingleLine(true), style.MinWidth(0), style.Shrink(1)).
			TruncateMiddle().TooltipTruncated()
		if copyable {
			IconButton("复制路径", "复制路径", IconCopy, SizeXS, VariantGhost).
				Style(style.TextColor(style.Palette.TextMuted)).
				OnClick(func() { CopyText(window, path) })
		}
	})
}

// VDivider renders a 1px vertical separator. Pass height <= 0 to stretch full parent height.
func VDivider(height float32) ui.Element {
	if height > 0 {
		return ui.Box().AccessHidden(true).Style(style.Width(1), style.Height(height), style.NoShrink(true), style.Background(style.Palette.Border))
	}
	return ui.Box().AccessHidden(true).Style(style.Width(1), style.NoShrink(true), style.Background(style.Palette.Border))
}

// Grid renders a native CSS Grid container with a reactive column count.
func Grid(columns func() int, gap float32, align style.Alignment, fn func()) ui.Element {
	return ui.Box().Style(
		style.Columns(func() style.TrackList {
			return style.Repeat(max(1, columns()), style.Fr(1))
		}),
		style.Gap(gap), style.Align(align),
	).Children(fn)
}

// InfoField describes one key-value item rendered by InfoFields.
type InfoField struct {
	Label, Value string
	Mono         bool
	Path         bool
	Tabular      bool
}

// InfoFields renders a responsive CSS Grid of labeled values.
func InfoFields(fields []InfoField, columns func() int) {
	if len(fields) == 0 {
		return
	}
	Grid(columns, 12, style.Start, func() {
		for _, field := range fields {
			ui.Column().Style(style.MinWidth(0), style.Gap(scaled(4))).Children(func() {
				ui.Text(field.Label).Style(FieldLabelStyle)
				if field.Value == "" {
					ui.Text("暂不可用").Style(style.TextColor(style.Palette.TextMuted))
					return
				}
				if field.Path {
					TruncatedPath(field.Value, true)
					return
				}
				valueStyle := style.Of(style.FontWeight(style.Medium), style.BreakAll(true))
				if field.Mono {
					valueStyle = style.Of(MonoStyle, style.FontWeight(style.Regular), style.BreakAll(true))
				}
				if field.Tabular {
					valueStyle = style.Of(valueStyle, TabularStyle)
				}
				ui.Text(field.Value).Style(valueStyle)
			})
		}
	})
}

// Card renders a bordered Base Nova card container.
func Card(fn func()) ui.Element {
	return ui.Column().BaseStyle(cardShellStyle).Children(fn)
}

// CardBody renders the padded primary section inside a Card.
func CardBody(fn func()) ui.Element {
	return ui.Column().BaseStyle(cardBodyStyle).Children(fn)
}

// CardHeader renders a card title, optional muted description, and optional trailing action.
func CardHeader(title, description string, action func()) {
	if action == nil {
		ui.Column().Style(style.Gap(scaled(3))).Children(func() {
			ui.Text(title).Style(cardTitleStyle)
			if description != "" {
				ui.Text(description).Style(CardDescStyle)
			}
		})
		return
	}
	ui.Row().Style(style.Align(style.Center), style.Gap(scaled(8))).Children(func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(scaled(3))).Children(func() {
			ui.Text(title).Style(cardTitleStyle)
			if description != "" {
				ui.Text(description).Style(CardDescStyle)
			}
		})
		action()
	})
}

// CardFooter renders a top-bordered muted footer section inside a Card or Dialog.
func CardFooter(fn func()) ui.Element {
	return ui.Column().BaseStyle(cardFooterStyle).Children(fn)
}

// SidebarSwitcherConfig configures a 48px/32px Base Nova sidebar popover switcher.
// Leave Expanded and Progress nil for a statically expanded switcher (e.g. inside a drawer).
type SidebarSwitcherConfig struct {
	Label        func() string
	Tooltip      func() string
	Title        func() string
	Subtitle     func() string
	Expanded     func() bool
	Progress     *ui.Animated
	Disabled     func() bool
	Busy         func() bool
	Icon         func() *ui.SVG
	IconBoxStyle style.Attr
	SpinnerColor style.Color
	Placement    ui.Placement
	BuildMenu    func(*ui.Menu)
}

// SidebarSwitcher renders a collapsible sidebar trigger with a 32x32 icon box,
// two-line label/subtitle when expanded, and a Base Nova popover menu.
func SidebarSwitcher(cfg SidebarSwitcherConfig) {
	menuOpts := popoverMenuOpts
	if cfg.Placement.Side != 0 || cfg.Placement.Align != 0 || cfg.Placement.Offset != 0 || cfg.Placement.EdgeMargin != 0 || cfg.Placement.MatchWidth {
		menuOpts.Placement = cfg.Placement
	} else {
		menuOpts.Placement = ui.Placement{Side: ui.SideBottom, Align: style.Start, Offset: 4, EdgeMargin: 8}
	}
	collapsible := cfg.Expanded != nil || cfg.Progress != nil
	var progress *ui.Animated
	if collapsible {
		progress = cfg.Progress
		if progress == nil {
			progress = ui.AnimateTo(func() float32 {
				if cfg.Expanded() {
					return 1
				}
				return 0
			}, SidebarMotion)
		}
	}
	btn := ui.ButtonBase()
	if cfg.Label != nil {
		btn.Label(cfg.Label)
	}
	if cfg.Tooltip != nil {
		btn.Tooltip(cfg.Tooltip)
	}
	if cfg.Disabled != nil {
		btn.Disabled(cfg.Disabled)
	}
	btn.BaseStyle(
		buttonBaseLayout, style.Radius(8), style.Background(style.Transparent),
		style.BorderWidth(0), style.Cursor(style.CursorPointer),
		style.Width(style.Fill), style.Justify(style.Start), style.Overflow(style.Clip),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
	)
	if collapsible {
		btn.Style(
			style.Height(func() float32 {
				return (32 + 16*progress.Get()) * normalizedTextScale(textScaleSignal.Get())
			}),
			style.PaddingY(func() float32 {
				return 4 * progress.Get() * normalizedTextScale(textScaleSignal.Get())
			}),
			style.PaddingX(func() float32 {
				return 8 * progress.Get() * normalizedTextScale(textScaleSignal.Get())
			}),
			style.Gap(func() float32 {
				return 8 * progress.Get() * normalizedTextScale(textScaleSignal.Get())
			}),
		)
	} else {
		btn.Style(style.MinHeight(scaled(48)), scaledPad(4, 8), style.Gap(scaled(8)))
	}
	renderContent := func(liveOpacity *ui.Animated) {
		rowStyle := style.Of(
			style.Grow(1), style.MinWidth(0), style.Align(style.Center),
			style.Gap(scaled(8)), style.Overflow(style.Clip),
		)
		if liveOpacity != nil {
			rowStyle = style.Of(rowStyle, ui.LiveOpacity(liveOpacity))
		}
		ui.Row().Style(rowStyle).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(scaled(1))).Children(func() {
				if cfg.Title != nil {
					ui.Text(cfg.Title).Style(style.FontWeight(style.Medium), style.SingleLine(true))
				}
				if cfg.Subtitle != nil {
					ui.Text(cfg.Subtitle).Style(CaptionStyle, style.SingleLine(true))
				}
			})
			ui.Icon(IconChevronsUpDown).AccessHidden(true).Style(
				style.Width(scaled(14)), style.Height(scaled(14)), style.NoShrink(true), style.TextColor(style.Palette.TextMuted),
			)
		})
	}
	btn.PopoverMenuButton(cfg.BuildMenu, menuOpts).Children(func() {
		ui.Box().AccessHidden(true).Style(
			style.Width(scaled(32)), style.Height(scaled(32)), style.Radius(8), style.NoShrink(true),
			style.Align(style.Center), style.Justify(style.Center),
			cfg.IconBoxStyle,
		).Children(func() {
			renderIcon := func() {
				if cfg.Icon != nil {
					ui.Icon(cfg.Icon).AccessHidden(true).ContentTransition(ui.ContentTransition{}).Style(
						style.Width(scaled(16)), style.Height(scaled(16)),
					)
				}
			}
			if cfg.Busy == nil {
				renderIcon()
				return
			}
			ui.Show(cfg.Busy, func() {
				spinnerStyle := style.Of(style.Width(scaled(16)), style.Height(scaled(16)))
				if cfg.SpinnerColor.IsSet() {
					spinnerStyle = style.Of(spinnerStyle, style.TextColor(cfg.SpinnerColor))
				}
				ui.Spinner().AccessHidden(true).Style(spinnerStyle)
			}, renderIcon)
		})
		if !collapsible {
			renderContent(nil)
			return
		}
		ui.Show(func() bool {
			return (cfg.Expanded != nil && cfg.Expanded()) || progress.Get() > 0
		}, func() {
			renderContent(progress)
		})
	})
}
