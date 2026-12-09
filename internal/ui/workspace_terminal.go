package desktop

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"devbox/internal/ui/basenova"
	"devbox/internal/workspaceterminal"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func workspaceTerminalButton(service *workspaceterminal.Service, scope *workspaceScope, saving *ui.Signal[bool], showLabel func() bool) {
	project := scope.project
	window := ui.Current()
	lifetime, closeWindow := context.WithCancel(context.Background())
	ui.OnCleanup(closeWindow)
	status := ui.NewSignal("")
	cancelPreparation := func() {}
	ui.Watch(project.Get, func(string, string) { cancelPreparation() })

	const openLabel = "在终端中打开工作区"
	label := func() string {
		if current := status.Get(); current != "" {
			return current
		}
		if saving.Get() {
			return "正在保存终端选择…"
		}
		if scope.busy.Get() {
			return "正在处理工作区操作…"
		}
		return openLabel
	}
	hint := func() string {
		if label() == openLabel {
			if path := project.Get(); path != "" {
				return "在终端中打开「" + scope.label(path) + "」"
			}
			return "请先选择工作区"
		}
		return label()
	}
	unavailable := func() bool {
		return project.Get() == "" || scope.busy.Get() || saving.Get() || status.Get() != ""
	}
	ui.ButtonBase().Label(label).Tooltip(hint).
		AccessDisabled(unavailable).
		BaseStyle(basenova.ButtonStyle(basenova.SizeSM, basenova.VariantOutline)).
		Style(style.Dynamic(func() style.Attr {
			var attrs []style.Attr
			if !showLabel() {
				attrs = append(attrs, style.Width(28), style.Height(28), style.Padding(0))
			}
			if unavailable() {
				attrs = append(attrs,
					style.Opacity(0.5), style.Cursor(style.CursorDefault),
					style.Hover(style.Background(basenova.InputBackground)),
					style.Pressed(style.Background(basenova.InputBackground)),
				)
			}
			return style.Of(attrs...)
		})).
		OnClick(func() {
			path := project.Peek()
			if path == "" || scope.busy.Peek() || saving.Peek() || status.Peek() != "" {
				return
			}
			ctx, cancel := context.WithCancel(lifetime)
			const preparingLabel = "正在准备工作区终端…"
			const toastID = "workspace-terminal"
			status.Set(preparingLabel)
			// Cancellation and handoff compete for the same preparation phase.
			var preparing atomic.Bool
			preparing.Store(true)
			stopDelay := func() {}
			cancelPreparation = func() {
				if preparing.Swap(false) {
					stopDelay()
					cancel()
					window.CloseToast(toastID)
				}
			}
			showProgress := false
			updateToast := func() {
				current := status.Peek()
				toast := ui.Toast{ID: toastID, Title: current, Timeout: -1}
				if preparing.Load() {
					toast.Action = "取消"
					toast.OnClose = cancelPreparation
				} else if current == preparingLabel {
					return
				}
				window.AddToast(toast)
			}
			stopDelay = window.After(300*time.Millisecond, func() {
				if lifetime.Err() != nil {
					return
				}
				showProgress = true
				updateToast()
			})
			go func() {
				defer cancel()
				err := service.Open(ctx, path, func(host string) error {
					if !preparing.Swap(false) {
						return context.Canceled
					}
					window.Post(func() {
						if lifetime.Err() == nil {
							status.Set("正在等待 " + host + " 响应…")
							if showProgress {
								updateToast()
							}
						}
					})
					return nil
				})
				window.Post(func() {
					preparing.Store(false)
					if lifetime.Err() != nil {
						return
					}
					stopDelay()
					window.CloseToast(toastID)
					cancelPreparation = func() {}
					status.Set("")
					if err != nil && !errors.Is(err, context.Canceled) {
						window.AddToast(ui.Toast{Title: "无法打开工作区终端", Description: err.Error(), Type: "error"})
					}
				})
			}()
		}).Children(func() {
		ui.Show(func() bool { return status.Get() != "" || saving.Get() }, func() {
			ui.Spinner().AccessHidden(true).Style(style.Width(13), style.Height(13))
		}, func() {
			ui.Icon(terminalIcon).AccessHidden(true).Style(style.Width(13), style.Height(13))
		})
		ui.Show(showLabel, func() {
			ui.Text("终端").Style(style.SingleLine(true))
		})
	})
}
