package desktop

import (
	"context"

	"devbox/internal/workspaceterminal"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Terminal preferences are window-scoped so a submitted save survives navigation.
func terminalSettingsPanel(service *workspaceterminal.Service) func() {
	window := ui.Current()
	saving := ui.NewSignal(false)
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

		ui.Column().Style(infoPanelStyle).Children(func() {
			ui.Text("工作区终端").Style(style.FontSize(16), style.FontWeight(style.Semibold))
			readFeedback("终端设置", failure, busy, func() bool { return settings.Get() != nil }, refresh)
			ui.Show(saving, func() { ui.Text("正在保存…").Role(ui.RoleStatus) })
			ui.DynamicOn(settings.Get, func(current *workspaceterminal.TerminalSettings) {
				if current == nil {
					return
				}
				selectedAvailable, anyAvailable := false, false
				ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
					for _, option := range current.Options {
						selected := current.Selected == option.ID
						anyAvailable = anyAvailable || option.Available
						selectedAvailable = selectedAvailable || selected && option.Available
						label := option.Label
						if !option.Available {
							label += "（不可用）"
						}
						ui.Button(label).Selected(selected).Disabled(func() bool {
							return !option.Available || busy() || saving.Get()
						}).OnClick(func() {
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
						})
					}
				})
				if !anyAvailable {
					ui.Text("没有可用的终端，请检查是否已安装。").Role(ui.RoleStatus)
				} else if !selectedAvailable {
					ui.Text("请选择一个可用的终端。").Role(ui.RoleStatus)
				}
			})
		})
	}
}
