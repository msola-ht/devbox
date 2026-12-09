package desktop

import (
	"context"

	"devbox/internal/ui/basenova"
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

		basenova.Card(func() {
			basenova.CardBody(func() {
				basenova.CardHeader("工作区终端", "选择后自动保存，下次点击右上角的「终端」时生效。", nil)
				readFeedback("终端设置", failure, busy, func() bool { return settings.Get() != nil }, refresh)
				ui.DynamicOn(settings.Get, func(current *workspaceterminal.TerminalSettings) {
					if current == nil {
						return
					}
					selectedAvailable, anyAvailable := false, false
					choices := make([]basenova.RadioChoice, len(current.Options))
					labelsByID := make(map[string]string, len(current.Options))
					for i, option := range current.Options {
						anyAvailable = anyAvailable || option.Available
						selectedAvailable = selectedAvailable || (current.Selected == option.ID && option.Available)
						label := option.Label
						if !option.Available {
							label += "（不可用）"
						}
						choices[i] = basenova.RadioChoice{
							Value:    option.ID,
							Label:    label,
							Disabled: !option.Available,
						}
						labelsByID[option.ID] = option.Label
					}
					selected := ui.NewSignal(current.Selected)
					basenova.RadioChoiceGroup(
						selected.Get,
						"工作区终端",
						choices,
						basenova.SizeMD,
						func() bool { return busy() || saving.Get() },
						func(choiceID string) {
							if choiceID == selected.Peek() || saving.Peek() {
								return
							}
							saving.Set(true)
							go func() {
								err := service.SaveTerminal(choiceID)
								window.Post(func() {
									if windowLifetime.Err() != nil {
										return
									}
									saving.Set(false)
									if err != nil {
										toastError(window, "保存工作区终端失败："+err.Error())
										return
									}
									selected.Set(choiceID)
									saveRevision.Update(func(revision int) int { return revision + 1 })
									window.AddToast(ui.Toast{Title: "工作区终端已保存，下次打开时使用 " + labelsByID[choiceID] + "。", Type: "success"})
								})
							}()
						},
					)
					ui.Show(saving, func() {
						ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
							ui.Spinner().AccessHidden(true).Style(style.Width(14), style.Height(14))
							ui.Text("正在保存…").Role(ui.RoleStatus).Style(basenova.CardDescStyle)
						})
					})
					if !anyAvailable {
						basenova.Alert(basenova.AlertDefault, func() string { return "没有可用的终端，请检查是否已安装。" }, "", nil)
					} else if !selectedAvailable {
						basenova.Alert(basenova.AlertDefault, func() string { return "当前所选终端不可用，请选择一个可用的终端。" }, "", nil)
					}
				})
			})
		})
	}
}
