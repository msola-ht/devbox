package desktop

import (
	"context"

	"devbox/internal/workspaceterminal"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Terminal preferences are window-scoped so a submitted save survives navigation.
func terminalSettingsPanel(service *workspaceterminal.Service, saving *ui.Signal[bool]) func() {
	window := ui.Current()
	saveRevision := ui.NewSignal(0)
	windowLifetime, closeWindow := context.WithCancel(context.Background())
	ui.OnCleanup(closeWindow)

	return func() {
		settings, failure, busy, reload := pageRead(func(ctx context.Context, _ bool) (workspaceterminal.TerminalSettings, error) {
			return service.GetSettings(ctx)
		})
		refresh := func() { reload(false) }
		refreshOnFocus(func() {
			if !saving.Peek() {
				refresh()
			}
		})
		seen := saveRevision.Peek()
		ui.Watch(saveRevision.Get, func(revision, _ int) {
			if revision != seen {
				seen = revision
				refresh()
			}
		})

		ui.Column().Style(cardShellStyle).Children(func() {
			ui.Column().Style(cardBodyStyle).Children(func() {
				ui.Column().Style(style.Gap(4)).Children(func() {
					ui.Text("工作区终端").Style(cardTitleStyle)
					ui.Text("选择后自动保存，下次点击右上角的「终端」时生效。").Style(cardDescStyle)
				})
				readFeedback("终端设置", failure, busy, func() bool { return settings.Get() != nil }, refresh)
				ui.DynamicOn(settings.Get, func(current *workspaceterminal.TerminalSettings) {
					if current == nil {
						return
					}
					selectedAvailable, anyAvailable := false, false
					ui.Row().Role(ui.RoleRadioGroup).Label("工作区终端").FocusGroup(ui.Horizontal | ui.Vertical).
						Style(style.Wrap(true), style.Gap(8)).Children(func() {
						for _, option := range current.Options {
							selected := current.Selected == option.ID
							anyAvailable = anyAvailable || option.Available
							selectedAvailable = selectedAvailable || selected && option.Available
							label := option.Label
							if !option.Available {
								label += "（不可用）"
							}
							ui.ButtonBase().Role(ui.RoleRadio).Label(label).
								Checked(selected).
								Disabled(func() bool { return !option.Available || busy() || saving.Get() }).
								Style(btnMd, toggleOptionStyle).
								OnClick(func() {
									if selected || saving.Peek() {
										return
									}
									saving.Set(true)
									go func() {
										err := service.SaveTerminal(option.ID)
										window.Post(func() {
											if windowLifetime.Err() != nil {
												return
											}
											saving.Set(false)
											if err != nil {
												window.Toast("保存工作区终端失败：" + err.Error())
												return
											}
											saveRevision.Update(func(revision int) int { return revision + 1 })
											window.Toast("工作区终端已保存，下次打开时使用 " + option.Label + "。")
										})
									}()
								}).Children(func() {
								ui.Text(label).Style(style.SingleLine(true))
							})
						}
					})
					ui.Show(saving, func() {
						ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
							ui.Spinner().AccessHidden(true).Style(style.Width(14), style.Height(14))
							ui.Text("正在保存…").Role(ui.RoleStatus).Style(cardDescStyle)
						})
					})
					if !anyAvailable {
						alertBanner(false, false, func() string { return "没有可用的终端，请检查是否已安装。" }, "", nil)
					} else if !selectedAvailable {
						alertBanner(false, false, func() string { return "当前所选终端不可用，请选择一个可用的终端。" }, "", nil)
					}
				})
			})
		})
	}
}
