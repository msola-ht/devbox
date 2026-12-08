package desktop

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"strings"

	"devbox/internal/devtools"
	"devbox/internal/shellenv"
	"devbox/internal/ui/basenova"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type pathChange struct {
	dir      string
	revision int
}

func toolPathDir(results []devtools.ToolDetection) string {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		return ""
	}
	for _, result := range results {
		if result.Status != "available" {
			continue
		}
		dir := filepath.Dir(result.Path)
		if filepath.IsAbs(dir) && (strings.HasSuffix(dir, "/.local/bin") ||
			filepath.Base(dir) == "bin" && filepath.Base(filepath.Dir(filepath.Dir(dir))) == "opt") {
			return dir
		}
		return ""
	}
	return ""
}

func toolPathPanel(service *shellenv.Service, dir string, changes *ui.Signal[pathChange]) {
	window := ui.Current()
	lifetime, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	value, failure, busy, reload := pageRead(func(ctx context.Context, refresh bool) (shellenv.PathStatus, error) {
		return service.GetPathStatus(ctx, dir, refresh)
	})
	seen := changes.Peek()
	ui.Watch(changes.Get, func(change, _ pathChange) {
		if change.dir == dir && seen != change {
			reload(false)
		}
		seen = change
	})
	saving := ui.NewSignal(false)
	result := ui.NewSignal("")
	resultFailed := ui.NewSignal(false)
	backup := ui.NewSignal("")
	disabled := func() bool { return busy() || saving.Get() || failure.Get() != "" }
	needsFooter := func() bool {
		if failure.Get() != "" || result.Get() != "" || backup.Get() != "" {
			return true
		}
		status := value.Get()
		return status != nil && status.Supported && (status.Managed || (!status.InProcessPath && !status.InProfile))
	}

	ui.Show(needsFooter, func() {
		basenova.CardFooter(func() {
			readFeedback("Shell PATH", failure, busy, func() bool { return value.Get() != nil }, func() { reload(true) })
			ui.Show(func() bool { return result.Get() != "" }, func() {
				ui.Text(result).Role(ui.RoleStatus).Style(style.FontSize(12), style.BreakAll(true), style.Dynamic(func() style.Attr {
					if resultFailed.Get() {
						return style.TextColor(style.Palette.Danger)
					}
					return style.TextColor(basenova.StatusSuccess)
				}))
			})
			ui.DynamicOn(backup.Get, func(path string) {
				if path != "" {
					ui.Column().Style(style.Gap(2), style.MinWidth(0)).Children(func() {
						ui.Text("恢复副本").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
						basenova.TruncatedPath(path, true)
					})
				}
			})
			ui.DynamicOn(value.Get, func(status *shellenv.PathStatus) {
				if status == nil || !status.Supported || !status.Managed && (status.InProcessPath || status.InProfile) {
					return
				}
				label, variant, icon := "写入配置", basenova.VariantSecondary, terminalIcon
				if status.Managed {
					label, variant, icon = "移除配置", basenova.VariantOutline, trashIcon
				}
				ui.Row().Style(style.Align(style.Center), style.Gap(6), style.MinWidth(0)).Children(func() {
					ui.Text("Shell 配置").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
					ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
						basenova.TruncatedPath(status.ProfilePath, false)
					})
				})
				ui.Row().Style(style.Wrap(true), style.Gap(6), style.Align(style.Center)).Children(func() {
					ui.ButtonBase().Label(label).Disabled(disabled).BaseStyle(basenova.ButtonStyle(basenova.SizeSM, variant)).OnClick(func() {
						if disabled() {
							return
						}
						saving.Set(true)
						go func() {
							write := service.AddPath
							if status.Managed {
								write = service.RemovePath
							}
							next, err := write(lifetime, dir)
							window.Post(func() {
								if lifetime.Err() != nil {
									if err == nil {
										window.AddToast(ui.Toast{Title: "已更新 Shell 配置。", Type: "success"})
										if next.BackupPath != "" {
											window.Toast("恢复副本：" + next.BackupPath)
										}
									} else if !errors.Is(err, context.Canceled) {
										toastError(window, err.Error())
									}
									return
								}
								saving.Set(false)
								if err != nil {
									resultFailed.Set(true)
									result.Set(err.Error())
								} else {
									resultFailed.Set(false)
									result.Set("已更新 Shell 配置，新开终端生效。")
									backup.Set(next.BackupPath)
								}
								changes.Set(pathChange{dir, changes.Peek().revision + 1})
							})
						}()
					}).Children(func() {
						ui.Show(saving, func() {
							ui.Spinner().AccessHidden(true).Style(style.Width(13), style.Height(13))
						}, func() {
							ui.Icon(icon).AccessHidden(true).Style(style.Width(13), style.Height(13))
						})
						ui.Text(label).Style(style.SingleLine(true))
					})
					ui.Show(func() bool { return failure.Get() == "" && status.ExportCommand != "" }, func() {
						basenova.IconTextButton("复制命令", basenova.IconCopy, basenova.SizeSM, basenova.VariantGhost).
							Label("复制 PATH 命令").OnClick(func() { basenova.CopyText(window, status.ExportCommand) })
					})
				})
			})
		}).Style(style.Gap(8))
	})
}
