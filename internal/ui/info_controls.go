package desktop

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func copyText(window *ui.Context, value string) {
	window.WriteClipboardThen(value, func(err error) {
		if err != nil {
			window.Toast("复制失败：" + err.Error())
			return
		}
		window.Toast("已复制")
	})
}

type infoField struct {
	label, value string
	mono         bool
}

func gridColumns(count func() int) style.Attr {
	return style.Columns(func() style.TrackList {
		n := max(1, count())
		return style.Repeat(n, style.Fr(1))
	})
}

func showInfoFields(fields []infoField, columns func() int) {
	if len(fields) == 0 {
		return
	}
	ui.Box().Style(gridColumns(columns), style.Gap(12), style.Align(style.Start)).Children(func() {
		for _, field := range fields {
			ui.Column().Style(style.MinWidth(0), style.Gap(4)).Children(func() {
				ui.Text(field.label).Style(fieldLabelStyle)
				if field.value == "" {
					ui.Text("暂不可用").Style(style.TextColor(style.Palette.TextMuted))
					return
				}
				valueStyle := style.Of(style.FontWeight(style.Medium), style.BreakAll(true))
				if field.mono {
					valueStyle = style.Of(monoStyle, style.FontWeight(style.Regular), style.BreakAll(true))
				}
				ui.Text(field.value).Style(valueStyle)
			})
		}
	})
}

func actionButton(label string, attrs ...style.Attr) ui.Element {
	return ui.ButtonBase().Label(label).Style(attrs...).Children(func() {
		ui.Text(label).Style(style.SingleLine(true))
	})
}

func refreshButton(label string, busy func() bool, refresh func(), look style.Attr) {
	ui.ButtonBase().Label(label).Tooltip(label).Style(iconBox28, look).
		Disabled(busy).OnClick(refresh).Children(func() {
		ui.Show(busy, func() {
			ui.Spinner().AccessHidden(true).Style(style.Width(14), style.Height(14))
		}, func() {
			ui.Icon(refreshIcon).AccessHidden(true).Style(style.Width(14), style.Height(14))
		})
	})
}

func alertBanner(destructive, success bool, message func() string, actionLabel string, onAction func()) {
	icon, color := alertCircleIcon, style.Palette.Text
	if destructive {
		color = style.Palette.Danger
	} else if success {
		icon, color = checkCircleIcon, statusSuccess
	}
	ui.Row().Style(alertBoxStyle).Children(func() {
		ui.Icon(icon).AccessHidden(true).Style(style.Width(16), style.Height(16), style.NoShrink(true), style.TextColor(color))
		ui.Text(message).Role(ui.RoleStatus).Style(style.Grow(1), style.MinWidth(0), style.BreakAll(true), style.FontSize(12.5), style.TextColor(color))
		if actionLabel != "" && onAction != nil {
			actionButton(actionLabel, btnSm, btnOutline).OnClick(onAction)
		}
	})
}

func readFeedback(title string, failure *ui.Signal[string], busy, hasValue func() bool, retry func()) {
	ui.Show(func() bool { return busy() && !hasValue() }, func() {
		ui.Text("正在读取" + title + "…").Role(ui.RoleStatus).Style(cardDescStyle)
	})
	ui.Show(func() bool { return !busy() && failure.Get() != "" }, func() {
		alertBanner(true, false, func() string {
			if hasValue() {
				return failure.Get() + " 当前显示上次读取结果。"
			}
			return failure.Get()
		}, "重试", retry)
	})
}

func truncatedPath(path string, copyable bool) {
	window := ui.Current()
	ui.Row().Style(style.Align(style.Center), style.Gap(4), style.MinWidth(0)).Children(func() {
		ui.Text(path).Style(monoStyle, style.FontSize(12.5), style.SingleLine(true), style.MinWidth(0), style.Shrink(1)).
			TruncateMiddle().TooltipTruncated()
		if copyable {
			ui.ButtonBase().Label("复制路径").Tooltip("复制路径").Style(iconBox24, btnGhost).
				OnClick(func() { copyText(window, path) }).Children(func() {
				ui.Icon(copyIcon).AccessHidden(true).Style(style.Width(13), style.Height(13), style.TextColor(style.Palette.TextMuted))
			})
		}
	})
}

func segmentedChoices(selected *ui.Signal[int], label string, labels []string, disabled func() bool, onChange func()) {
	seg := ui.SegmentedBase(selected)
	seg.Group.Label(label).Disabled(disabled).OnChange(onChange).
		Style(style.Wrap(true), style.Gap(8)).Children(func() {
		for _, text := range labels {
			seg.Segment().Label(text).Style(btnMd, toggleOptionStyle).Children(func() {
				ui.Text(text).Style(style.SingleLine(true))
			})
		}
	})
}

func stringChoiceGroup(selected *ui.Signal[string], label string, options []string, disabled func() bool) {
	ui.Row().Role(ui.RoleRadioGroup).Label(label).FocusGroup(ui.Horizontal | ui.Vertical).
		Disabled(disabled).Style(style.Wrap(true), style.Gap(6)).Children(func() {
		for _, option := range options {
			ui.ButtonBase().Role(ui.RoleRadio).Label(option).
				Checked(func() bool { return selected.Get() == option }).
				Style(btnSm, toggleOptionStyle).
				OnClick(func() { selected.Set(option) }).
				Children(func() {
					ui.Text(option).Style(style.SingleLine(true))
				})
		}
	})
}

func statusDot(color style.Color) {
	ui.Box().AccessHidden(true).Style(style.Width(8), style.Height(8), style.Radius(999), style.NoShrink(true), style.Background(color))
}

func outlineBadge(text string) {
	ui.Badge(text).Style(
		style.Background(style.Transparent), style.TextColor(style.Palette.Text),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Padding(2, 7), style.FontWeight(style.Medium),
	)
}

func modalDialog(open *ui.Signal[bool], title, subtitle string, body, footer func()) {
	window := ui.Current()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			style.Align(style.Center), style.Justify(style.Center),
			style.Padding(16), style.Background(style.RGBA(0, 0, 0, 0.45)),
		)
		panel.Label(title).Style(
			style.Align(style.Stretch), style.Padding(0), style.Overflow(style.Clip),
			style.Radius(14), style.Background(panelBackground),
			style.BorderWidth(1), style.BorderColor(style.Palette.Border),
			style.Shadow(style.BoxShadow{Y: 12, Blur: 36, Color: style.RGBA(0, 0, 0, 0.25)}),
			style.Dynamic(func() style.Attr {
				size := window.Size().Get()
				width := min(float32(520), max(float32(280), size.Width-32))
				maxH := max(float32(240), size.Height-32)
				return style.Of(style.Width(width), style.MaxHeight(maxH))
			}),
		).Children(func() {
			ui.Column().Style(style.Padding(16, 16, 12, 16), style.Gap(2), style.NoShrink(true)).Children(func() {
				ui.Text(title).Style(cardTitleStyle)
				if subtitle != "" {
					ui.Text(subtitle).Style(cardDescStyle, style.BreakAll(true))
				}
			})
			ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
				ui.Column().Style(style.Padding(0, 16, 16, 16), style.Gap(12), style.Align(style.Stretch)).Children(body)
			})
			if footer != nil {
				ui.Column().Style(cardFooterStyle, style.NoShrink(true)).Children(footer)
			}
		})
	})
}
