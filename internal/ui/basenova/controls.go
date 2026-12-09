package basenova

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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

// Button renders a single-line Base Nova button using BaseStyle so callers can override with Style.
func Button(label string, size ButtonSize, variant ButtonVariant) ui.Element {
	return ui.ButtonBase().Label(label).BaseStyle(ButtonStyle(size, variant)).Children(func() {
		ui.Text(label).Style(style.SingleLine(true))
	})
}

// IconTextButton renders a Base Nova button with a leading icon sized to match ButtonSize.
func IconTextButton(label string, icon *ui.SVG, size ButtonSize, variant ButtonVariant) ui.Element {
	iconSz := iconSizeForButton(size)
	return ui.ButtonBase().Label(label).BaseStyle(ButtonStyle(size, variant)).Children(func() {
		ui.Icon(icon).AccessHidden(true).Style(style.Width(iconSz), style.Height(iconSz))
		ui.Text(label).Style(style.SingleLine(true))
	})
}

// IconButton renders a square icon-only button with an accessible label, tooltip,
// and support for static or reactive SVG icons.
func IconButton[L, T ui.StringValue, V ui.SVGValue](label L, tooltip T, icon V, boxSize float32, variant ButtonVariant) ui.Element {
	iconSz := float32(14)
	if boxSize <= 24 {
		iconSz = 13
	}
	return ui.ButtonBase().Label(label).Tooltip(tooltip).BaseStyle(IconButtonStyle(boxSize, variant)).Children(func() {
		el := ui.Icon(icon).AccessHidden(true)
		if _, static := any(icon).(*ui.SVG); !static {
			el.ContentTransition(ui.ContentTransition{})
		}
		el.Style(style.Width(iconSz), style.Height(iconSz))
	})
}

// RefreshButton renders a 28px icon button that swaps to a spinner while busy.
func RefreshButton(label string, busy func() bool, refresh func(), variant ButtonVariant) {
	busyTooltip := label
	if !strings.HasPrefix(busyTooltip, "正在") {
		busyTooltip = "正在" + label
	}
	tooltip := func() string {
		if busy != nil && busy() {
			return busyTooltip
		}
		return label
	}
	ui.ButtonBase().Label(label).Tooltip(tooltip).BaseStyle(IconButtonStyle(28, variant)).
		Disabled(busy).OnClick(refresh).Children(func() {
		ui.Show(busy, func() {
			ui.Spinner().AccessHidden(true).Style(style.Width(14), style.Height(14))
		}, func() {
			ui.Icon(IconRefresh).AccessHidden(true).Style(style.Width(14), style.Height(14))
		})
	})
}

// TextInput renders a Base Nova text input preserving clip, cursor and focus/invalid borders.
func TextInput(value *ui.Signal[string]) *ui.TextInputElement {
	in := ui.TextInputBase(value)
	in.BaseStyle(TextInputStyle)
	return in
}

// Field renders a labeled form field with optional description and reactive inline error text.
func Field(label, description string, errorText func() string, content func()) ui.Element {
	return ui.Column().Style(style.Gap(6), style.Align(style.Stretch)).Children(func() {
		if label != "" {
			ui.Text(label).Style(FieldLabelStyle)
		}
		if content != nil {
			content()
		}
		if errorText != nil {
			ui.Show(func() bool { return errorText() != "" }, func() {
				ui.Text(errorText).Role(ui.RoleAlert).Style(CaptionStyle, style.TextColor(style.Palette.Danger), style.BreakAll(true))
			})
		}
		if description != "" {
			ui.Text(description).Style(CaptionStyle, style.BreakAll(true))
		}
	})
}

// MenuSectionLabel appends a non-interactive Base Nova section heading to a popover menu.
// Note: mygo@v1.0.0-beta.4 lacks a native Menu.Section API, so this uses a disabled item;
// on Windows, keyboard arrow navigation still stops on disabled menu items.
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
// and a trailing checkmark when selected (avoiding MyGo's left radio/icon gutter indents).
func MenuChoice(m *ui.Menu, label, subtitle string, icon *ui.SVG, selected bool, onClick func()) {
	var renderSub func(highlighted func() bool)
	if subtitle != "" {
		renderSub = func(highlighted func() bool) {
			ui.Text(subtitle).Style(CaptionStyle, style.SingleLine(true), style.MinWidth(0), style.Dynamic(func() style.Attr {
				if highlighted() {
					return style.TextColor(style.Palette.AccentText)
				}
				return style.TextColor(style.Palette.TextMuted)
			})).TooltipTruncated()
		}
	}
	MenuChoiceDynamic(m, label, renderSub, icon, selected, false, onClick)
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
		ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Grow(1), style.MinWidth(0)).Children(func() {
			if icon != nil {
				ui.Icon(icon).AccessHidden(true).Style(style.Width(15), style.Height(15), style.NoShrink(true), fg)
			}
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Text(label).Style(style.SingleLine(true), style.MinWidth(0), fg)
				if subtitle != nil {
					subtitle(hi)
				}
			})
			if selected {
				ui.Icon(IconCheck).AccessHidden(true).Style(style.Width(14), style.Height(14), style.NoShrink(true), fg)
			}
		})
	})
}

// IconHint renders a 28x28 focusable icon indicator with an accessible label and tooltip.
func IconHint(label, tooltip string, icon *ui.SVG) ui.Element {
	return ui.Box().Focusable().Label(label).Tooltip(tooltip).
		Style(iconBox28, style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		ui.Icon(icon).AccessHidden(true).Style(style.Width(14), style.Height(14), style.TextColor(style.Palette.TextMuted))
	})
}

// Segmented renders an outline single-select group backed by ui.SegmentedBase.
// Disabled is applied only to the outer group to avoid double opacity dimming.
func Segmented(selected *ui.Signal[int], label string, labels []string, disabled func() bool, onChange func()) {
	seg := ui.SegmentedBase(selected)
	seg.Group.Label(label).Disabled(disabled).OnChange(onChange).
		Style(style.Wrap(true), style.Gap(8)).Children(func() {
		for _, text := range labels {
			seg.Segment().Label(text).BaseStyle(ChoiceStyle(SizeMD)).Children(func() {
				ui.Text(text).Style(style.SingleLine(true))
			})
		}
	})
}

// RadioChoice describes a single option in RadioChoiceGroup.
type RadioChoice struct {
	Value    string
	Label    string
	Disabled bool
	Mono     bool
}

// RadioChoiceGroup renders a controlled outline radio group supporting custom sizes,
// per-option disabled state, and selection callbacks without double-dimming disabled items.
func RadioChoiceGroup(selected func() string, label string, options []RadioChoice, size ButtonSize, disabled func() bool, onSelect func(string)) {
	gap := float32(6)
	if size == SizeMD {
		gap = 8
	}
	ui.Row().Role(ui.RoleRadioGroup).Label(label).FocusGroup(ui.Horizontal | ui.Vertical).
		Style(style.Wrap(true), style.Gap(gap)).Children(func() {
		for _, option := range options {
			text := option.Label
			if text == "" {
				text = option.Value
			}
			isDisabled := func() bool {
				return option.Disabled || (disabled != nil && disabled())
			}
			btn := ui.ButtonBase().Role(ui.RoleRadio).Label(text).
				Checked(func() bool { return selected() == option.Value }).
				Disabled(isDisabled).
				BaseStyle(ChoiceStyle(size)).
				OnClick(func() {
					if isDisabled() {
						return
					}
					if onSelect != nil {
						onSelect(option.Value)
					}
				})
			if option.Mono {
				btn.Style(MonoStyle)
			}
			btn.Children(func() {
				ui.Text(text).Style(style.SingleLine(true))
			})
		}
	})
}

// RadioChoices renders a compact string-driven outline radio group.
func RadioChoices(selected *ui.Signal[string], label string, options []string, disabled func() bool) {
	choices := make([]RadioChoice, len(options))
	for i, option := range options {
		choices[i] = RadioChoice{Value: option, Label: option}
	}
	RadioChoiceGroup(selected.Get, label, choices, SizeSM, disabled, selected.Set)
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
		style.Background(NavHighlight), ui.LiveOpacity(pulse),
	)
}

// Badge renders a Base Nova outline pill badge.
func Badge(text string) ui.Element {
	return ui.Badge(text).BaseStyle(badgeBaseStyle)
}

// StatusDot renders an 8x8 circular status indicator accepting static or reactive colors.
func StatusDot[V style.ColorValue](color V) ui.Element {
	return ui.Box().AccessHidden(true).Style(statusDotBaseStyle, style.Background(color))
}

// ProgressBar renders a Base Nova 4px rounded progress bar (negative value = indeterminate).
func ProgressBar[V ui.FloatValue](value V) ui.Element {
	return ui.ProgressBar(value).BaseStyle(progressBarBaseStyle)
}

// Alert renders a bordered status banner with semantic icon and optional trailing action button.
func Alert(kind AlertKind, message func() string, actionLabel string, onAction func()) {
	renderAlert(kind, nil, message, actionLabel, nil, onAction)
}

// AlertAction renders a bordered status banner with a trailing action button that supports a reactive disabled state.
func AlertAction(kind AlertKind, message func() string, actionLabel string, actionDisabled func() bool, onAction func()) {
	renderAlert(kind, nil, message, actionLabel, actionDisabled, onAction)
}

// AlertWithTitle renders a bordered status banner with an optional bold title above the message.
func AlertWithTitle(kind AlertKind, title, message func() string, actionLabel string, onAction func()) {
	renderAlert(kind, title, message, actionLabel, nil, onAction)
}

func renderAlert(kind AlertKind, title, message func() string, actionLabel string, actionDisabled func() bool, onAction func()) {
	icon, color := IconAlertCircle, style.Palette.Text
	switch kind {
	case AlertDestructive:
		color = style.Palette.Danger
	case AlertSuccess:
		icon, color = IconCheckCircle, style.Palette.Success
	}
	align := style.Center
	if title != nil {
		align = style.Start
	}
	role := ui.RoleStatus
	if kind == AlertDestructive {
		role = ui.RoleAlert
	}
	ui.Row().BaseStyle(alertBoxStyle).Style(style.Align(align)).Children(func() {
		iconStyle := style.Of(style.Width(16), style.Height(16), style.NoShrink(true), style.TextColor(color))
		if title != nil {
			iconStyle = style.Of(iconStyle, style.Margin(2, 0, 0, 0))
		}
		ui.Icon(icon).AccessHidden(true).Style(iconStyle)
		ui.Column().Role(role).Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
			if title != nil {
				ui.Show(func() bool { return title() != "" }, func() {
					ui.Text(title).Style(SmallBodyStyle, style.FontWeight(style.Medium), style.TextColor(color), style.BreakAll(true))
				})
			}
			if message != nil {
				msgColor := color
				if title != nil && kind == AlertDefault {
					msgColor = style.Palette.TextMuted
				}
				ui.Text(message).Style(SmallBodyStyle, style.BreakAll(true), style.TextColor(msgColor))
			}
		})
		if actionLabel != "" && onAction != nil {
			btn := Button(actionLabel, SizeSM, VariantOutline).Style(style.AlignSelf(style.Center)).OnClick(func() {
				if actionDisabled != nil && actionDisabled() {
					return
				}
				onAction()
			})
			if actionDisabled != nil {
				btn.Disabled(actionDisabled)
			}
		}
	})
}

// TruncatedPath renders a single-line middle-truncated monospace path with automatic full-path tooltip.
func TruncatedPath(path string, copyable bool) {
	window := ui.Current()
	ui.Row().Style(style.Align(style.Center), style.Gap(4), style.MinWidth(0)).Children(func() {
		ui.Text(path).Style(MonoStyle, style.FontSize(12.5), style.SingleLine(true), style.MinWidth(0), style.Shrink(1)).
			TruncateMiddle().TooltipTruncated()
		if copyable {
			IconButton("复制路径", "复制路径", IconCopy, 24, VariantGhost).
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
}

// InfoFields renders a responsive CSS Grid of labeled values.
func InfoFields(fields []InfoField, columns func() int) {
	if len(fields) == 0 {
		return
	}
	Grid(columns, 12, style.Start, func() {
		for _, field := range fields {
			ui.Column().Style(style.MinWidth(0), style.Gap(4)).Children(func() {
				ui.Text(field.Label).Style(FieldLabelStyle)
				if field.Value == "" {
					ui.Text("暂不可用").Style(style.TextColor(style.Palette.TextMuted))
					return
				}
				valueStyle := style.Of(style.FontWeight(style.Medium), style.BreakAll(true))
				if field.Mono {
					valueStyle = style.Of(MonoStyle, style.FontWeight(style.Regular), style.BreakAll(true))
				}
				ui.Text(field.Value).Style(valueStyle)
			})
		}
	})
}

// Card renders a bordered Base Nova card container.
func Card(fn func()) ui.Element {
	return ui.Column().BaseStyle(CardShellStyle).Children(fn)
}

// CardBody renders the padded primary section inside a Card.
func CardBody(fn func()) ui.Element {
	return ui.Column().BaseStyle(CardBodyStyle).Children(fn)
}

// CardHeader renders a card title, optional muted description, and optional trailing action.
func CardHeader(title, description string, action func()) {
	if action == nil {
		ui.Column().Style(style.Gap(3)).Children(func() {
			ui.Text(title).Style(CardTitleStyle)
			if description != "" {
				ui.Text(description).Style(CardDescStyle)
			}
		})
		return
	}
	ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
			ui.Text(title).Style(CardTitleStyle)
			if description != "" {
				ui.Text(description).Style(CardDescStyle)
			}
		})
		action()
	})
}

// CardFooter renders a top-bordered muted footer section inside a Card or Dialog.
func CardFooter(fn func()) ui.Element {
	return ui.Column().BaseStyle(CardFooterStyle).Children(fn)
}

// SidebarSwitcherConfig configures a 48px/32px Base Nova sidebar popover switcher.
type SidebarSwitcherConfig struct {
	Label        func() string
	Tooltip      func() string
	Title        func() string
	Subtitle     func() string
	Expanded     func() bool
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
	ui.ButtonBase().Label(cfg.Label).Tooltip(cfg.Tooltip).Disabled(cfg.Disabled).
		BaseStyle(
			buttonBaseLayout, style.Radius(8), style.Background(style.Transparent),
			style.BorderWidth(0), style.Cursor(style.CursorPointer),
			style.Hover(style.Background(NavHighlight)),
			style.Pressed(style.Background(NavHighlightPressed)),
		).
		Style(style.Dynamic(func() style.Attr {
			if cfg.Expanded() {
				return style.Of(style.Width(style.Fill), style.MinHeight(48), style.Padding(6, 8), style.Gap(8), style.Justify(style.Start))
			}
			return style.Of(style.Width(32), style.Height(32), style.Padding(0), style.Justify(style.Center), style.AlignSelf(style.Center))
		})).
		PopoverMenuButton(cfg.BuildMenu, menuOpts).Children(func() {
		ui.Box().AccessHidden(true).Style(
			style.Width(32), style.Height(32), style.Radius(8), style.NoShrink(true),
			style.Align(style.Center), style.Justify(style.Center),
			cfg.IconBoxStyle,
		).Children(func() {
			ui.Show(cfg.Busy, func() {
				spinnerStyle := style.Of(style.Width(16), style.Height(16))
				if cfg.SpinnerColor.IsSet() {
					spinnerStyle = style.Of(spinnerStyle, style.TextColor(cfg.SpinnerColor))
				}
				ui.Spinner().AccessHidden(true).Style(spinnerStyle)
			}, func() {
				ui.Icon(cfg.Icon).AccessHidden(true).Style(style.Width(16), style.Height(16))
			})
		})
		ui.Show(cfg.Expanded, func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(1)).Children(func() {
				ui.Text(cfg.Title).Style(style.FontWeight(style.Medium), style.SingleLine(true))
				ui.Text(cfg.Subtitle).Style(CaptionStyle, style.SingleLine(true))
			})
			ui.Icon(IconChevronsUpDown).AccessHidden(true).Style(style.Width(14), style.Height(14), style.NoShrink(true), style.TextColor(style.Palette.TextMuted))
		})
	})
}
