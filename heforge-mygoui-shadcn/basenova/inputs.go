package basenova

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextInput renders a Base Nova text input preserving clip, cursor and focus/invalid borders.
func TextInput(value *ui.Signal[string]) *ui.TextInputElement {
	in := ui.TextInputBase(value)
	in.BaseStyle(textInputStyle)
	return in
}

// TextArea renders a Base Nova multi-line text area preserving cursor and focus/invalid borders.
func TextArea(value *ui.Signal[string]) *ui.TextAreaElement {
	ta := ui.TextAreaBase(value)
	ta.BaseStyle(textAreaStyle)
	return ta
}

// SearchInput renders a Base Nova search input with a leading search icon and a clear button
// that appears while query is non-empty.
func SearchInput(query *ui.Signal[string], placeholder string) ui.Element {
	var input *ui.TextInputElement
	return ui.Row().BaseStyle(searchShellStyle).Children(func() {
		ui.Icon(IconSearch).AccessHidden(true).Style(
			style.Width(scaled(14)), style.Height(scaled(14)), style.NoShrink(true),
			style.TextColor(style.Palette.TextMuted),
		)
		input = ui.TextInputBase(query).Search()
		input.BaseStyle(plainInputStyle)
		if placeholder != "" {
			input.Placeholder(placeholder)
		}
		ui.Show(func() bool { return query.Get() != "" }, func() {
			IconButton("清除搜索", "清除", iconX, SizeXS, VariantGhost).
				Style(style.TextColor(style.Palette.TextMuted)).
				OnClick(func() {
					query.Set("")
					if input != nil {
						input.Focus()
					}
				})
		})
	})
}

// NumberInput renders a Base Nova numeric input with decrement/increment buttons,
// tabular digits, keyboard stepping, and [lo, hi] clamping.
func NumberInput(value *ui.Signal[float64], lo, hi, step float64) ui.Element {
	if hi < lo {
		lo, hi = hi, lo
	}
	if step <= 0 {
		step = 1
	}
	clampSnap := func(v float64) float64 {
		v = max(lo, min(v, hi))
		v = lo + math.Round((v-lo)/step)*step
		return max(lo, min(v, hi))
	}
	text := ui.NewSignal(formatStepNumber(value.Peek(), step))
	ui.Watch(value.Get, func(next, _ float64) {
		formatted := formatStepNumber(next, step)
		if text.Peek() != formatted {
			text.Set(formatted)
		}
	})
	commitText := func() {
		raw := strings.TrimSpace(text.Peek())
		parsed, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
			text.Set(formatStepNumber(value.Peek(), step))
			return
		}
		next := clampSnap(parsed)
		value.Set(next)
		text.Set(formatStepNumber(next, step))
	}
	stepBy := func(delta float64) {
		base := value.Peek()
		if raw := strings.TrimSpace(text.Peek()); raw != "" {
			if parsed, err := strconv.ParseFloat(raw, 64); err == nil && !math.IsNaN(parsed) && !math.IsInf(parsed, 0) {
				base = parsed
			}
		}
		next := clampSnap(base + delta)
		value.Set(next)
		text.Set(formatStepNumber(next, step))
	}
	atMin := func() bool { return value.Get() <= lo+1e-9 }
	atMax := func() bool { return value.Get() >= hi-1e-9 }

	return ui.Row().Role(ui.RoleGroup).Style(style.Align(style.Center), style.Gap(scaled(4)), style.NoShrink(true)).Children(func() {
		IconButton("减少", "减少", IconMinus, SizeMD, VariantOutline).
			Disabled(atMin).
			OnClick(func() { stepBy(-step) })
		in := TextInput(text)
		in.OnSubmit(commitText)
		in.Step(step).
			Style(style.Width(scaled(84)), TabularStyle).
			OnFocus(func(focused bool) {
				if !focused {
					commitText()
				}
			}).
			OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 {
					return false
				}
				switch k.Key {
				case ui.KeyUp:
					stepBy(step)
				case ui.KeyDown:
					stepBy(-step)
				case ui.KeyPageUp:
					stepBy(step * 10)
				case ui.KeyPageDown:
					stepBy(-step * 10)
				default:
					return false
				}
				return true
			})
		IconButton("增加", "增加", IconPlus, SizeMD, VariantOutline).
			Disabled(atMax).
			OnClick(func() { stepBy(step) })
	})
}

func formatStepNumber(v, step float64) string {
	prec := 0
	if step > 0 && step < 1 {
		s := strconv.FormatFloat(step, 'f', -1, 64)
		if i := strings.IndexByte(s, '.'); i >= 0 {
			prec = len(s) - i - 1
		}
	}
	if prec == 0 && math.Abs(v-math.Round(v)) < 1e-9 {
		return strconv.FormatInt(int64(math.Round(v)), 10)
	}
	return strconv.FormatFloat(v, 'f', prec, 64)
}

// Field renders a labeled form field with optional description and reactive inline error text.
func Field(label, description string, errorText func() string, content func()) ui.Element {
	return ui.Column().Style(style.Gap(scaled(6)), style.Align(style.Stretch)).Children(func() {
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

func isStaticEmptyString[L ui.StringValue](v L) bool {
	s, ok := any(v).(string)
	return ok && s == ""
}

// Checkbox renders a Base Nova checkbox with animated checkmark scale/fade and group hover feedback.
func Checkbox[L ui.StringValue](checked *ui.Signal[bool], label L) ui.Element {
	el := ui.CheckboxBase(checked).Group().Label(label).BaseStyle(checkableRowStyle)
	return el.Children(func() {
		renderCheckBoxVisual(func() ui.CheckState {
			if checked.Get() {
				return ui.CheckOn
			}
			return ui.CheckOff
		})
		if !isStaticEmptyString(label) {
			ui.Text(label).Style(SmallBodyStyle, style.SingleLine(true))
		}
	})
}

// CheckboxState renders a tri-state (off, on, mixed) Base Nova checkbox with animated glyph transitions.
func CheckboxState[L ui.StringValue](state *ui.Signal[ui.CheckState], label L) ui.Element {
	el := ui.CheckboxStateBase(state).Group().Label(label).BaseStyle(checkableRowStyle)
	return el.Children(func() {
		renderCheckBoxVisual(state.Get)
		if !isStaticEmptyString(label) {
			ui.Text(label).Style(SmallBodyStyle, style.SingleLine(true))
		}
	})
}

func renderCheckBoxVisual(state func() ui.CheckState) {
	ui.Box().AccessHidden(true).BaseStyle(checkboxBoxStyle).Style(style.Dynamic(func() style.Attr {
		if state() != ui.CheckOff {
			return checkboxCheckedBoxStyle
		}
		return style.Attr{}
	})).Children(func() {
		ui.Show(func() bool { return state() == ui.CheckOn }, func() {
			ui.Icon(iconCheck).AccessHidden(true).Style(
				style.Width(scaled(11)), style.Height(scaled(11)),
				ui.Animate(checkMarkTransition),
				style.Enter(style.Opacity(0), style.Scale(0.6)),
				style.Exit(style.Opacity(0), style.Scale(0.6)),
			)
		})
		ui.Show(func() bool { return state() == ui.CheckMixed }, func() {
			ui.Icon(IconMinus).AccessHidden(true).Style(
				style.Width(scaled(11)), style.Height(scaled(11)),
				ui.Animate(checkMarkTransition),
				style.Enter(style.Opacity(0), style.Scale(0.6)),
				style.Exit(style.Opacity(0), style.Scale(0.6)),
			)
		})
	})
}

// CheckboxGroupItem describes one child option in CheckboxGroup.
type CheckboxGroupItem struct {
	Label    string
	Checked  *ui.Signal[bool]
	Disabled bool
}

// CheckboxGroup renders a parent tri-state select-all checkbox above indented child checkboxes.
func CheckboxGroup(label string, items []CheckboxGroupItem) ui.Element {
	computeState := func() ui.CheckState {
		total, checkedCount := 0, 0
		for _, item := range items {
			if item.Checked == nil {
				continue
			}
			total++
			if item.Checked.Get() {
				checkedCount++
			}
		}
		if total == 0 || checkedCount == 0 {
			return ui.CheckOff
		}
		if checkedCount == total {
			return ui.CheckOn
		}
		return ui.CheckMixed
	}
	parentState := ui.NewSignal(ui.Untrack(computeState))
	ui.Watch(computeState, func(next, _ ui.CheckState) {
		if parentState.Peek() != next {
			parentState.Set(next)
		}
	})
	hasEnabled := false
	for _, item := range items {
		if item.Checked != nil && !item.Disabled {
			hasEnabled = true
			break
		}
	}
	return ui.Column().Role(ui.RoleGroup).Label(label).Style(style.Gap(scaled(8)), style.Align(style.Start)).Children(func() {
		parent := CheckboxState(parentState, label).OnChange(func() {
			allEnabledChecked := true
			for _, item := range items {
				if item.Checked != nil && !item.Disabled && !item.Checked.Peek() {
					allEnabledChecked = false
					break
				}
			}
			target := !allEnabledChecked
			for _, item := range items {
				if item.Checked != nil && !item.Disabled {
					item.Checked.Set(target)
				}
			}
			parentState.Set(ui.Untrack(computeState))
		})
		if !hasEnabled {
			parent.Disabled(true)
		}
		ui.Column().Style(style.Gap(scaled(6)), scaledPad(0, 0, 0, 24), style.Align(style.Start)).Children(func() {
			for _, item := range items {
				if item.Checked == nil {
					continue
				}
				cb := Checkbox(item.Checked, item.Label)
				if item.Disabled {
					cb.Disabled(true)
				}
			}
		})
	})
}

// Switch renders a Base Nova toggle switch with smooth thumb translation and track color transitions.
func Switch[L ui.StringValue](on *ui.Signal[bool], label L) ui.Element {
	window := ui.Current()
	el := ui.SwitchBase(on).Group().Label(label).BaseStyle(checkableRowStyle)
	return el.Children(func() {
		ui.Row().AccessHidden(true).BaseStyle(switchTrackStyle).Style(style.Dynamic(func() style.Attr {
			if on.Get() {
				return switchTrackOnStyle
			}
			return style.Attr{}
		})).Children(func() {
			ui.Box().AccessHidden(true).BaseStyle(switchThumbStyle).Style(style.X(func() float32 {
				travel := switchThumbTravel()
				if !on.Get() {
					return 0
				}
				if window.Direction() == ui.RightToLeft {
					return -travel
				}
				return travel
			}))
		})
		if !isStaticEmptyString(label) {
			ui.Text(label).Style(SmallBodyStyle, style.SingleLine(true))
		}
	})
}

const (
	switchTrackWidth   = 36
	switchTrackPadding = 2
	switchTrackBorder  = 1
	switchThumbSize    = 14
)

// switchThumbTravel keeps the thumb inside the track as Theme.Spacing scales
// the track and thumb while the border stays one DIP.
func switchThumbTravel() float32 {
	scale := normalizedTextScale(textScaleSignal.Get())
	return (switchTrackWidth-2*switchTrackPadding-switchThumbSize)*scale - 2*switchTrackBorder
}

// Toggle renders a Base Nova pressable toggle button backed by ui.ToggleBase.
// Supports VariantOutline (default) and VariantGhost.
func Toggle[L ui.StringValue](on *ui.Signal[bool], label L, size ButtonSize, variant ButtonVariant) ui.Element {
	visual := toggleOptionStyle
	if variant == VariantGhost {
		visual = toggleGhostStyle
	}
	return ui.ToggleBase(on).Label(label).
		BaseStyle(buttonBaseLayout, btnSize(size), visual).
		Style(buttonTextStyle(size)).
		Children(func() {
			ui.Text(label).Style(style.SingleLine(true))
		})
}

// ToggleGroup renders a Base Nova container for related Toggle buttons with roving arrow-key navigation.
func ToggleGroup(label string, fn func()) *ui.ChoiceElement {
	grp := ui.ToggleGroup(fn)
	grp.Label(label).BaseStyle(toggleGroupShellStyle)
	return grp
}

// RadioOption describes a single option in RadioGroup or ChoiceGroup.
type RadioOption[T comparable] struct {
	Value    T
	Label    string
	Disabled bool
	Mono     bool
}

// RadioGroup renders a synchronous WAI-ARIA radio group backed by MyGo's ui.RadioGroup and ui.RadioBase.
// Arrow keys move focus and immediately update selected; Tab lands on the checked option.
func RadioGroup[T comparable](selected *ui.Signal[T], label string, options []RadioOption[T], size ButtonSize, disabled func() bool, onChange func(T)) {
	gap := float32(6)
	if size == SizeMD {
		gap = 8
	}
	ui.RadioGroup(func() {
		for _, option := range options {
			isDisabled := func() bool {
				return option.Disabled || (disabled != nil && disabled())
			}
			btn := ui.RadioBase(selected, option.Value).Label(option.Label).
				Disabled(isDisabled).
				BaseStyle(choiceStyle(size)).
				Style(buttonTextStyle(size))
			if option.Mono {
				btn.Style(MonoStyle)
			}
			if onChange != nil {
				btn.OnChange(func() { onChange(option.Value) })
			}
			btn.Children(func() {
				ui.Text(option.Label).Style(style.SingleLine(true))
			})
		}
	}).Label(label).Style(style.Direction(style.Horizontal), style.Wrap(true), style.Gap(scaled(gap)))
}

// ChoiceGroup renders a controlled outline choice group for async-commit actions:
// arrow keys move focus without prematurely committing, Enter/Space or click submits via onSelect.
func ChoiceGroup(selected func() string, label string, options []RadioOption[string], size ButtonSize, disabled func() bool, onSelect func(string)) {
	gap := float32(6)
	if size == SizeMD {
		gap = 8
	}
	ui.Row().Role(ui.RoleGroup).Label(label).FocusGroup(ui.Horizontal|ui.Vertical).
		Style(style.Wrap(true), style.Gap(scaled(gap))).Children(func() {
		for _, option := range options {
			text := option.Label
			if text == "" {
				text = option.Value
			}
			isDisabled := func() bool {
				return option.Disabled || (disabled != nil && disabled())
			}
			btn := ui.ButtonBase().Label(text).
				Checked(func() bool { return selected() == option.Value }).
				Disabled(isDisabled).
				BaseStyle(choiceStyle(size)).
				Style(buttonTextStyle(size)).
				OnClick(func() {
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

// SelectOption describes an option rendered by Select, MultiSelect, or Combobox.
type SelectOption[T comparable] struct {
	Value       T
	Label       string
	Description string
	Icon        *ui.SVG
	Disabled    bool
}

// Select renders a Base Nova single-select dropdown backed by ui.SelectBase,
// with flip-aware popover transitions, keyboard navigation, and type-ahead.
func Select[T comparable](selected *ui.Signal[T], options []SelectOption[T], placeholder string, size ButtonSize) ui.Element {
	if placeholder == "" {
		placeholder = "请选择"
	}
	iconSz := scaled(iconSizeForButton(size))
	parts := ui.SelectBase(selected)
	findSelected := func() (SelectOption[T], bool) {
		cur := selected.Get()
		for _, opt := range options {
			if opt.Value == cur {
				return opt, true
			}
		}
		return SelectOption[T]{}, false
	}
	triggerLabel := func() string {
		if opt, ok := findSelected(); ok && opt.Label != "" {
			return opt.Label
		}
		return placeholder
	}
	parts.Trigger.Label(triggerLabel).
		BaseStyle(ButtonStyle(size, VariantOutline), style.Justify(style.SpaceBetween)).
		Style(buttonTextStyle(size)).
		Children(func() {
			ui.Text(triggerLabel).Style(
				style.SingleLine(true), style.Grow(1), style.MinWidth(0),
				style.Dynamic(func() style.Attr {
					if _, ok := findSelected(); !ok {
						return style.TextColor(style.Palette.TextMuted)
					}
					return style.Attr{}
				}),
			)
			ui.Icon(IconChevronsUpDown).AccessHidden(true).Style(
				style.Width(iconSz), style.Height(iconSz), style.NoShrink(true),
				style.TextColor(style.Palette.TextMuted),
			)
		})
	parts.Popup(func(panel ui.Element) {
		// Override SelectBase's baseStyle(MinWidth(triggerWidth)) via Style so Theme.Spacing
		// does not scale the already-laid-out trigger width a second time.
		panel.Style(popupPanelStyle, style.MinWidth(parts.Trigger.LayoutBounds().W))
		ui.ScrollView().Style(style.MaxHeight(260), style.Align(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(scaled(1)), style.Align(style.Stretch)).Children(func() {
				for _, opt := range options {
					item := parts.Item(opt.Value).Label(opt.Label).FocusRing(false).BaseStyle(popupOptionStyle)
					if opt.Disabled {
						item.Disabled(true)
					}
					item.Children(func() {
						if opt.Icon != nil {
							ui.Icon(opt.Icon).AccessHidden(true).Style(style.Width(scaled(14)), style.Height(scaled(14)), style.NoShrink(true))
						}
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(scaled(2))).Children(func() {
							ui.Text(opt.Label).Style(SmallBodyStyle, style.SingleLine(true), style.MinWidth(0))
							if opt.Description != "" {
								ui.Text(opt.Description).Style(CaptionStyle, style.SingleLine(true), style.MinWidth(0))
							}
						})
						ui.Show(func() bool { return selected.Get() == opt.Value }, func() {
							ui.Icon(iconCheck).AccessHidden(true).Style(style.Width(scaled(14)), style.Height(scaled(14)), style.NoShrink(true))
						})
					})
				}
			})
		})
	})
	return parts.Trigger
}

// MultiSelect renders a Base Nova multi-select dropdown backed by ui.SelectBaseMultiple.
func MultiSelect[T comparable](selected *ui.Signal[[]T], options []SelectOption[T], placeholder string, size ButtonSize) ui.Element {
	if placeholder == "" {
		placeholder = "请选择"
	}
	iconSz := scaled(iconSizeForButton(size))
	parts := ui.SelectBaseMultiple(selected)
	summary := func() (string, bool) {
		cur := selected.Get()
		if len(cur) == 0 {
			return placeholder, false
		}
		var names []string
		for _, opt := range options {
			if slices.Contains(cur, opt.Value) {
				names = append(names, opt.Label)
			}
		}
		if len(names) == 0 {
			return fmt.Sprintf("已选 %d 项", len(cur)), true
		}
		if len(names) <= 2 {
			return strings.Join(names, "、"), true
		}
		return fmt.Sprintf("已选 %d 项", len(names)), true
	}
	triggerLabel := func() string {
		text, _ := summary()
		return text
	}
	parts.Trigger.Label(triggerLabel).
		BaseStyle(ButtonStyle(size, VariantOutline), style.Justify(style.SpaceBetween)).
		Style(buttonTextStyle(size)).
		Children(func() {
			ui.Text(triggerLabel).Style(
				style.SingleLine(true), style.Grow(1), style.MinWidth(0), TabularStyle,
				style.Dynamic(func() style.Attr {
					if _, hasSelection := summary(); !hasSelection {
						return style.TextColor(style.Palette.TextMuted)
					}
					return style.Attr{}
				}),
			)
			ui.Icon(IconChevronsUpDown).AccessHidden(true).Style(
				style.Width(iconSz), style.Height(iconSz), style.NoShrink(true),
				style.TextColor(style.Palette.TextMuted),
			)
		})
	parts.Popup(func(panel ui.Element) {
		panel.Style(popupPanelStyle, style.MinWidth(parts.Trigger.LayoutBounds().W))
		ui.ScrollView().Style(style.MaxHeight(260), style.Align(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(scaled(1)), style.Align(style.Stretch)).Children(func() {
				for _, opt := range options {
					isSelected := func() bool { return slices.Contains(selected.Get(), opt.Value) }
					item := parts.Item(opt.Value).Label(opt.Label).FocusRing(false).BaseStyle(popupOptionStyle)
					if opt.Disabled {
						item.Disabled(true)
					}
					item.Children(func() {
						ui.Box().AccessHidden(true).BaseStyle(checkboxBoxStyle).Style(style.Dynamic(func() style.Attr {
							if isSelected() {
								return checkboxCheckedBoxStyle
							}
							return style.Attr{}
						})).Children(func() {
							ui.Show(isSelected, func() {
								ui.Icon(iconCheck).AccessHidden(true).Style(
									style.Width(scaled(11)), style.Height(scaled(11)),
									ui.Animate(checkMarkTransition),
									style.Enter(style.Opacity(0), style.Scale(0.6)),
									style.Exit(style.Opacity(0), style.Scale(0.6)),
								)
							})
						})
						if opt.Icon != nil {
							ui.Icon(opt.Icon).AccessHidden(true).Style(style.Width(scaled(14)), style.Height(scaled(14)), style.NoShrink(true))
						}
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(scaled(2))).Children(func() {
							ui.Text(opt.Label).Style(SmallBodyStyle, style.SingleLine(true), style.MinWidth(0))
							if opt.Description != "" {
								ui.Text(opt.Description).Style(CaptionStyle, style.SingleLine(true), style.MinWidth(0))
							}
						})
					})
				}
			})
		})
	})
	return parts.Trigger
}

// Combobox renders a Base Nova filterable combobox backed by ui.ComboboxBase.
func Combobox(value *ui.Signal[string], options []SelectOption[string], placeholder, emptyText string) *ui.TextInputElement {
	if emptyText == "" {
		emptyText = "无匹配结果"
	}
	parts := ui.ComboboxBase(value)
	parts.Input.BaseStyle(textInputStyle)
	if placeholder != "" {
		parts.Input.Placeholder(placeholder)
	}
	parts.Popup(func(panel ui.Element) {
		panel.Style(popupPanelStyle, style.MinWidth(parts.Input.LayoutBounds().W))
		ui.ScrollView().Style(style.MaxHeight(240), style.Align(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(scaled(1)), style.Align(style.Stretch)).Children(func() {
				ui.Dynamic(func() {
					filter := strings.ToLower(strings.TrimSpace(parts.Filter()))
					for _, opt := range options {
						label := opt.Label
						if label == "" {
							label = opt.Value
						}
						if filter != "" &&
							!strings.Contains(strings.ToLower(label), filter) &&
							!strings.Contains(strings.ToLower(opt.Value), filter) {
							continue
						}
						item := parts.Item(opt.Value).Label(label).FocusRing(false).BaseStyle(comboboxOptionStyle)
						if opt.Disabled {
							item.Disabled(true)
						}
						item.Children(func() {
							if opt.Icon != nil {
								ui.Icon(opt.Icon).AccessHidden(true).Style(style.Width(scaled(14)), style.Height(scaled(14)), style.NoShrink(true))
							}
							ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(scaled(2))).Children(func() {
								ui.Text(label).Style(SmallBodyStyle, style.SingleLine(true), style.MinWidth(0))
								if opt.Description != "" {
									ui.Text(opt.Description).Style(CaptionStyle, style.SingleLine(true), style.MinWidth(0))
								}
							})
							ui.Show(func() bool { return value.Get() == opt.Value }, func() {
								ui.Icon(iconCheck).AccessHidden(true).Style(style.Width(scaled(14)), style.Height(scaled(14)), style.NoShrink(true))
							})
						})
					}
				})
				parts.Empty(func() {
					ui.Box().Style(scaledPad(12, 8), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						ui.Text(emptyText).Style(CaptionStyle)
					})
				})
			})
		})
	})
	return parts.Input
}

// Slider renders a Base Nova range slider backed by ui.SliderBase, with a 4px track,
// 16px bordered circular thumb, RTL support, and smooth press-scale animation that respects ReduceMotion.
func Slider(value *ui.Signal[float64], lo, hi float64, options ...ui.SliderOptions) ui.Element {
	window := ui.Current()
	vertical := len(options) > 0 && options[0].Orientation == ui.Vertical
	held := ui.NewSignal(false)
	knobScale := ui.AnimateTo(func() float32 {
		if held.Get() {
			return 1.15
		}
		return 1
	}, ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut})

	baseStyle := style.Of(
		style.MinWidth(100), style.Height(20), style.Padding(0, 8),
		style.Cursor(style.CursorPointer),
	)
	if vertical {
		baseStyle = style.Of(
			style.Width(20), style.MinHeight(100), style.Padding(8, 0),
			style.Cursor(style.CursorPointer),
		)
	}
	// Use Style (not BaseStyle) so Theme.Spacing does not scale padding/height out of
	// sync with Slider.Draw's fixed pad and knob geometry.
	sl := ui.SliderBase(value, lo, hi, options...).Style(baseStyle)
	sl.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				held.Set(true)
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				held.Set(false)
			}
		case ui.PointerCancel:
			held.Set(false)
		}
	})
	sl.Draw(func(p *ui.Painter, r ui.Rect) {
		frac := float32(0)
		if hi > lo {
			raw := value.Peek()
			if !math.IsNaN(raw) && !math.IsInf(raw, 0) {
				frac = float32(max(0, min((raw-lo)/(hi-lo), 1)))
			}
		}
		const (
			trackThickness = float32(4)
			baseKnob       = float32(16)
			pad            = float32(8)
		)
		knobSize := baseKnob * knobScale.Peek()
		var kx, ky float32
		if vertical {
			cx := r.X + r.W/2
			top := r.Y + pad
			span := max(r.H-2*pad, 1)
			ky = top + span*(1-frac)
			kx = cx
			track := ui.Rect{X: cx - trackThickness/2, Y: top, W: trackThickness, H: span}
			fill := ui.Rect{X: cx - trackThickness/2, Y: ky, W: trackThickness, H: top + span - ky}
			p.Fill(track, style.Palette.SurfaceHover, trackThickness/2)
			p.Fill(fill, style.Palette.Accent, trackThickness/2)
		} else {
			cy := r.Y + r.H/2
			left := r.X + pad
			span := max(r.W-2*pad, 1)
			ky = cy
			track := ui.Rect{X: left, Y: cy - trackThickness/2, W: span, H: trackThickness}
			var fill ui.Rect
			if window.Direction() == ui.RightToLeft {
				kx = left + span*(1-frac)
				fill = ui.Rect{X: kx, Y: cy - trackThickness/2, W: left + span - kx, H: trackThickness}
			} else {
				kx = left + span*frac
				fill = ui.Rect{X: left, Y: cy - trackThickness/2, W: kx - left, H: trackThickness}
			}
			p.Fill(track, style.Palette.SurfaceHover, trackThickness/2)
			p.Fill(fill, style.Palette.Accent, trackThickness/2)
		}
		knob := ui.Rect{X: kx - knobSize/2, Y: ky - knobSize/2, W: knobSize, H: knobSize}
		p.Shadow(knob, knobSize/2, 0, 1, 3, 0, style.RGBA(0, 0, 0, 0.2))
		p.Fill(knob, panelBackground, knobSize/2)
		p.Border(knob, style.Palette.Accent, 1.5, knobSize/2)
	})
	ui.Effect(func() {
		value.Get()
		knobScale.Get()
		_ = window.Direction()
		sl.Repaint()
	})
	return sl
}
