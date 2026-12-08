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
}

func showInfoFields(fields []infoField) {
	ui.Row().Style(style.Wrap(true), style.Gap(12)).Children(func() {
		for _, field := range fields {
			ui.Column().Style(style.Grow(1), style.Basis(128), style.MinWidth(0), style.Gap(4)).Children(func() {
				ui.Text(field.label).Style(style.TextColor(style.Palette.TextMuted))
				value := field.value
				if value == "" {
					value = "暂不可用"
				}
				ui.Text(value).Style(style.BreakAll(true))
			})
		}
	})
}

func refreshButton(label string, busy func() bool, refresh func()) {
	ui.Button("").Label(label).Tooltip(label).Style(iconButtonStyle).
		Disabled(busy).OnClick(refresh).Children(func() {
		ui.Show(busy, func() {
			ui.Spinner().AccessHidden(true).Style(style.Width(16), style.Height(16))
		}, func() {
			ui.Icon(refreshIcon).AccessHidden(true).Style(style.Width(16), style.Height(16))
		})
	})
}

func readFeedback(title string, failure *ui.Signal[string], busy, hasValue func() bool, retry func()) {
	ui.Show(func() bool { return busy() && !hasValue() }, func() {
		ui.Text("正在读取" + title + "…").Role(ui.RoleStatus).Style(style.TextColor(style.Palette.TextMuted))
	})
	ui.Show(func() bool { return !busy() && failure.Get() != "" }, func() {
		ui.Text(func() string {
			if hasValue() {
				return failure.Get() + " 当前显示上次读取结果。"
			}
			return failure.Get()
		}).Style(style.TextColor(style.Palette.Danger), style.BreakAll(true))
		ui.Button("重试").OnClick(retry)
	})
}
