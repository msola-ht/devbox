package desktop

import (
	"context"
	"strings"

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

		selected := ui.NewSignal("")
		ui.Watch(settings.Get, func(current, _ *workspaceterminal.TerminalSettings) {
			if current != nil && (!saving.Peek() || selected.Peek() == "") {
				selected.Set(current.Selected)
			}
		})
		ui.Watch(saving.Get, func(isSaving, wasSaving bool) {
			if wasSaving && !isSaving && selected.Peek() == "" {
				if current := settings.Peek(); current != nil {
					selected.Set(current.Selected)
				}
			}
		})
		optionsKey := func() string {
			current := settings.Get()
			if current == nil {
				return ""
			}
			var b strings.Builder
			for _, opt := range current.Options {
				b.WriteString(opt.ID)
				b.WriteByte('|')
				b.WriteString(opt.Label)
				b.WriteByte('|')
				if opt.Available {
					b.WriteByte('1')
				} else {
					b.WriteByte('0')
				}
				b.WriteByte('\n')
			}
			return b.String()
		}

		basenova.Card(func() {
			basenova.CardBody(func() {
				basenova.CardHeader("工作区终端", "选择后自动保存，下次点击右上角的「终端」时生效。", nil)
				readFeedback("终端设置", failure, busy, func() bool { return settings.Get() != nil }, refresh)
				ui.DynamicOn(optionsKey, func(key string) {
					if key == "" {
						return
					}
					current := settings.Peek()
					if current == nil {
						return
					}
					choices := make([]basenova.RadioChoice, len(current.Options))
					labelsByID := make(map[string]string, len(current.Options))
					for i, option := range current.Options {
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
					basenova.RadioChoiceGroup(
						selected.Get,
						"工作区终端",
						choices,
						basenova.SizeMD,
						saving.Get,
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
				})
				ui.Show(saving, func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
						ui.Spinner().AccessHidden(true).Style(style.Width(14), style.Height(14))
						ui.Text("正在保存…").Role(ui.RoleStatus).Style(basenova.CardDescStyle)
					})
				})
				statusWarning := func() string {
					if saving.Get() {
						return ""
					}
					current := settings.Get()
					if current == nil {
						return ""
					}
					anyAvailable := false
					selectedID := selected.Get()
					for _, option := range current.Options {
						if option.Available {
							anyAvailable = true
						}
						if option.ID == selectedID {
							if option.Available {
								return ""
							}
							return "已选的 " + option.Label + " 当前不可用，请选择其他终端。"
						}
					}
					if !anyAvailable {
						return "没有可用的终端，请检查是否已安装。"
					}
					return "已保存的终端设置无效，请选择一个可用的终端。"
				}
				ui.Show(func() bool { return statusWarning() != "" }, func() {
					basenova.Alert(basenova.AlertDefault, statusWarning, "", nil)
				})
			})
		})
	}
}
