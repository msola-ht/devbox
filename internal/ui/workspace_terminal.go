package desktop

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"devbox/internal/workspaceterminal"
	"heforge-mygoui-shadcn/basenova"

	"github.com/egoist/mygo/ui"
)

func workspaceTerminalButton(lifetime context.Context, service *workspaceterminal.Service, scope *workspaceScope, saving *ui.Signal[bool], showLabel func() bool) {
	project := scope.project
	window := ui.Current()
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
	basenova.ActionButton(basenova.ActionButtonConfig{
		Text:         func() string { return "终端" },
		Label:        label,
		Size:         basenova.SizeSM,
		Variant:      basenova.VariantOutline,
		Icon:         terminalIcon,
		Loading:      func() bool { return status.Get() != "" || saving.Get() },
		ShowLabel:    showLabel,
		SoftDisabled: unavailable,
	}).Tooltip(hint).
		OnClick(func() {
			if scope.busy.Peek() || saving.Peek() || status.Peek() != "" {
				return
			}
			path := project.Peek()
			if path == "" {
				window.AddToast(ui.Toast{Title: "请先选择工作区"})
				return
			}
			ctx, cancel := context.WithCancel(lifetime)
			const openingLabel = "正在打开工作区终端…"
			const toastID = "workspace-terminal"
			status.Set(openingLabel)
			// Cancellation and handoff compete for the same preparation phase.
			var preparing atomic.Bool
			preparing.Store(true)
			cancelableToastShown := false
			stopDelay := func() {}
			cancelPreparation = func() {
				if preparing.Swap(false) {
					stopDelay()
					cancel()
					window.CloseToast(toastID)
				}
			}
			stopDelay = window.After(300*time.Millisecond, func() {
				if lifetime.Err() != nil {
					return
				}
				toast := ui.Toast{ID: toastID, Title: openingLabel, Timeout: -1}
				if preparing.Load() {
					cancelableToastShown = true
					toast.Action = "取消"
					toast.OnClose = cancelPreparation
				}
				window.AddToast(toast)
			})
			go func() {
				defer cancel()
				err := service.Open(ctx, path, func(string) error {
					if !preparing.Swap(false) {
						return context.Canceled
					}
					window.Post(func() {
						if lifetime.Err() == nil && cancelableToastShown {
							window.CloseToast(toastID)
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
		})
}
