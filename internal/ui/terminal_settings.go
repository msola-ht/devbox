package desktop

import (
	"context"
	"strings"

	"devbox/internal/ui/basenova"
	"devbox/internal/workspaceterminal"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// terminalSettings holds window-scoped terminal preference state so saves survive navigation.
type terminalSettings struct {
	window       *ui.Context
	lifetime     context.Context
	service      *workspaceterminal.Service
	saving       *ui.Signal[bool]
	saveRevision *ui.Signal[int]
}

func newTerminalSettings(window *ui.Context, lifetime context.Context, service *workspaceterminal.Service) *terminalSettings {
	return &terminalSettings{
		window:       window,
		lifetime:     lifetime,
		service:      service,
		saving:       ui.NewSignal(false),
		saveRevision: ui.NewSignal(0),
	}
}

func (t *terminalSettings) panel() {
	settings, failure, busy, reload := pageRead(func(ctx context.Context, _ bool) (workspaceterminal.TerminalSettings, error) {
		return t.service.GetSettings(ctx)
	})
	refresh := func() { reload(false) }
	refreshOnFocus(func() {
		if !t.saving.Peek() && !busy() {
			refresh()
		}
	})
	seen := t.saveRevision.Peek()
	ui.Watch(t.saveRevision.Get, func(revision, _ int) {
		if revision != seen {
			seen = revision
			refresh()
		}
	})

	selected := ui.NewSignal("")
	ui.Watch(settings.Get, func(current, _ *workspaceterminal.TerminalSettings) {
		if current != nil && (!t.saving.Peek() || selected.Peek() == "") {
			selected.Set(current.Selected)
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

	statusNotice := func() (basenova.AlertKind, string) {
		if t.saving.Get() {
			return basenova.AlertDefault, ""
		}
		current := settings.Get()
		if current == nil {
			return basenova.AlertDefault, ""
		}
		anyAvailable := false
		selectedID := selected.Get()
		var matched *workspaceterminal.TerminalOption
		for i := range current.Options {
			option := &current.Options[i]
			if option.Available {
				anyAvailable = true
			}
			if option.ID == selectedID {
				matched = option
			}
		}
		if !anyAvailable {
			return basenova.AlertWarning, "没有可用的终端，请检查是否已安装。"
		}
		if matched != nil {
			if matched.Available {
				return basenova.AlertDefault, ""
			}
			return basenova.AlertWarning, "已选的 " + matched.Label + " 当前不可用，请选择其他终端。"
		}
		return basenova.AlertDestructive, "已保存的终端设置无效，请选择一个可用的终端。"
	}

	basenova.Card(func() {
		basenova.CardBody(func() {
			basenova.CardHeader("工作区终端", "选择后自动保存，下次点击右上角的「终端」时生效。", func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
					ui.Show(t.saving, func() {
						ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
							ui.Spinner().AccessHidden(true).Style(style.Width(13), style.Height(13))
							ui.Text("正在保存…").Role(ui.RoleStatus).Style(basenova.CaptionStyle)
						})
					})
					basenova.RefreshButton("刷新终端列表", busy, t.saving.Get, refresh, basenova.VariantGhost)
				})
			})
			readFeedback("终端设置", failure, busy, func() bool { return settings.Get() != nil }, refresh)
			ui.DynamicOn(optionsKey, func(key string) {
				if key == "" {
					return
				}
				current := settings.Peek()
				if current == nil {
					return
				}
				choices := make([]basenova.RadioOption[string], len(current.Options))
				labelsByID := make(map[string]string, len(current.Options))
				for i, option := range current.Options {
					label := option.Label
					if !option.Available {
						label += "（不可用）"
					}
					choices[i] = basenova.RadioOption[string]{
						Value:    option.ID,
						Label:    label,
						Disabled: !option.Available,
					}
					labelsByID[option.ID] = option.Label
				}
				basenova.ChoiceGroup(
					selected.Get,
					"工作区终端",
					choices,
					basenova.SizeMD,
					t.saving.Get,
					func(choiceID string) {
						if choiceID == selected.Peek() || t.saving.Peek() {
							return
						}
						t.saving.Set(true)
						go func() {
							err := t.service.SaveTerminal(choiceID)
							t.window.Post(func() {
								if t.lifetime.Err() != nil {
									return
								}
								t.saving.Set(false)
								if err != nil {
									toastError(t.window, "保存工作区终端失败："+err.Error())
									return
								}
								selected.Set(choiceID)
								t.saveRevision.Update(func(revision int) int { return revision + 1 })
								t.window.AddToast(ui.Toast{Title: "工作区终端已保存，下次打开时使用 " + labelsByID[choiceID] + "。", Type: "success"})
							})
						}()
					},
				)
			})
			ui.DynamicOn(func() basenova.AlertKind {
				kind, msg := statusNotice()
				if msg == "" {
					return basenova.AlertDefault
				}
				return kind
			}, func(kind basenova.AlertKind) {
				if kind == basenova.AlertDefault {
					return
				}
				basenova.Alert(basenova.AlertConfig{
					Kind: kind,
					Message: func() string {
						_, msg := statusNotice()
						return msg
					},
				})
			})
		})
	})
}
