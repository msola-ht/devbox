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

func toolPathPanel(windowLifetime context.Context, service *shellenv.Service, dir string, refreshAll *ui.Signal[int], changes *ui.Signal[pathChange]) {
	window := ui.Current()
	lifetime, cancel := context.WithCancel(windowLifetime)
	ui.OnCleanup(cancel)
	value, failure, busy, reload := pageRead(func(ctx context.Context, refresh bool) (shellenv.PathStatus, error) {
		return service.GetPathStatus(ctx, dir, refresh)
	})
	savingAction := ui.NewSignal("")
	saving := func() bool { return savingAction.Get() != "" }
	result := ui.NewSignal("")
	resultFailed := ui.NewSignal(false)
	backup := ui.NewSignal("")
	seenChange := changes.Peek()
	ui.Watch(changes.Get, func(change, _ pathChange) {
		if change.dir == dir && seenChange != change {
			seenChange = change
			if savingAction.Peek() != "" {
				return
			}
			reload(false)
			return
		}
		seenChange = change
	})
	seenRefresh := refreshAll.Peek()
	ui.Watch(refreshAll.Get, func(rev, _ int) {
		if rev != seenRefresh {
			seenRefresh = rev
			if savingAction.Peek() != "" {
				return
			}
			result.Set("")
			backup.Set("")
			reload(true)
		}
	})
	disabled := func() bool { return busy() || saving() || failure.Get() != "" }
	needsFooter := func() bool {
		if failure.Get() != "" || result.Get() != "" || backup.Get() != "" {
			return true
		}
		status := value.Get()
		return status != nil && status.Supported && (status.Managed || (!status.InProcessPath && !status.InProfile))
	}

	ui.Show(needsFooter, func() {
		basenova.CardFooter(func() {
			readFeedback("Shell PATH", failure, busy, func() bool { return value.Get() != nil }, func() {
				result.Set("")
				backup.Set("")
				reload(true)
			})
			ui.Show(func() bool { return result.Get() != "" }, func() {
				ui.Text(result).Role(ui.RoleStatus).Style(basenova.CaptionStyle, style.BreakAll(true), style.Dynamic(func() style.Attr {
					if resultFailed.Get() {
						return style.TextColor(style.Palette.Danger)
					}
					return style.TextColor(style.Palette.Success)
				}))
			})
			ui.DynamicOn(backup.Get, func(path string) {
				if path != "" {
					ui.Column().Style(style.Gap(2), style.MinWidth(0)).Children(func() {
						ui.Text("恢复副本").Style(basenova.CaptionStyle)
						basenova.TruncatedPath(path, true)
					})
				}
			})
			hasAction := func() bool {
				status := value.Get()
				return status != nil && status.Supported && (status.Managed || (!status.InProcessPath && !status.InProfile))
			}
			ui.Show(hasAction, func() {
				isManaged := func() bool {
					status := value.Get()
					return status != nil && status.Managed
				}
				actionLabel := func() string {
					switch savingAction.Get() {
					case "remove":
						return "正在移除…"
					case "add":
						return "正在写入…"
					}
					if isManaged() {
						return "移除配置"
					}
					return "写入配置"
				}
				exportTooltip := func() string {
					status := value.Get()
					if status == nil || status.ExportCommand == "" {
						return "复制 PATH 命令"
					}
					return status.ExportCommand
				}
				actionTooltip := func() string {
					status := value.Get()
					if status == nil {
						return actionLabel()
					}
					if status.Managed {
						if status.ProfilePath != "" {
							return "从 " + status.ProfilePath + " 移除 Devbox PATH 配置"
						}
						return "移除 Devbox PATH 配置"
					}
					if status.ExportCommand != "" {
						return status.ExportCommand
					}
					return actionLabel()
				}
				ui.Row().Style(style.Align(style.Center), style.Gap(6), style.MinWidth(0)).Children(func() {
					ui.Text("Shell 配置").Style(basenova.CaptionStyle, style.NoShrink(true))
					ui.DynamicOn(func() string {
						if status := value.Get(); status != nil {
							return status.ProfilePath
						}
						return ""
					}, func(profilePath string) {
						if profilePath != "" {
							basenova.TruncatedPath(profilePath, false).Style(style.Grow(1))
						}
					})
				})
				ui.Row().Style(style.Wrap(true), style.Gap(6), style.Align(style.Center)).Children(func() {
					ui.ButtonBase().Label(actionLabel).Tooltip(actionTooltip).Disabled(disabled).
						BaseStyle(basenova.ButtonStyle(basenova.SizeSM, basenova.VariantSecondary)).
						Style(style.Dynamic(func() style.Attr {
							if isManaged() {
								return basenova.BtnVariant(basenova.VariantOutline)
							}
							return basenova.BtnVariant(basenova.VariantSecondary)
						})).
						OnClick(func() {
							if disabled() {
								return
							}
							status := value.Peek()
							removing := status != nil && status.Managed
							backup.Set("")
							if removing {
								savingAction.Set("remove")
							} else {
								savingAction.Set("add")
							}
							go func() {
								write := service.AddPath
								if removing {
									write = service.RemovePath
								}
								next, err := write(windowLifetime, dir)
								window.Post(func() {
									if windowLifetime.Err() != nil {
										return
									}
									successMsg := "已写入 Shell 配置，新开终端生效。"
									toastMsg := "已写入 Shell 配置。"
									if removing {
										successMsg = "已从 Shell 配置中移除，新开终端生效。"
										toastMsg = "已从 Shell 配置中移除。"
									}
									if lifetime.Err() != nil {
										if err == nil {
											window.AddToast(ui.Toast{Title: toastMsg, Type: "success"})
											if next.BackupPath != "" {
												window.Toast("恢复副本：" + next.BackupPath)
											}
										} else if !errors.Is(err, context.Canceled) {
											toastError(window, err.Error())
										}
										return
									}
									savingAction.Set("")
									if err != nil {
										resultFailed.Set(true)
										result.Set(err.Error())
										backup.Set("")
									} else {
										resultFailed.Set(false)
										result.Set(successMsg)
										backup.Set(next.BackupPath)
										nextCopy := next
										value.Set(&nextCopy)
										failure.Set("")
									}
									nextChange := pathChange{dir, changes.Peek().revision + 1}
									seenChange = nextChange
									changes.Set(nextChange)
								})
							}()
						}).Children(func() {
						ui.Show(saving, func() {
							ui.Spinner().AccessHidden(true).Style(style.Width(13), style.Height(13))
						}, func() {
							ui.Icon(func() *ui.SVG {
								if isManaged() {
									return trashIcon
								}
								return terminalIcon
							}).AccessHidden(true).ContentTransition(ui.ContentTransition{}).Style(style.Width(13), style.Height(13))
						})
						ui.Text(actionLabel).Style(style.SingleLine(true))
					})
					ui.Show(func() bool {
						status := value.Get()
						return failure.Get() == "" && status != nil && status.ExportCommand != ""
					}, func() {
						basenova.IconTextButton("复制命令", basenova.IconCopy, basenova.SizeSM, basenova.VariantGhost).
							Label("复制 PATH 命令").Tooltip(exportTooltip).
							OnClick(func() {
								if status := value.Peek(); status != nil && status.ExportCommand != "" {
									basenova.CopyText(window, status.ExportCommand)
								}
							})
					})
				})
			})
		}).Style(style.Gap(8))
	})
}
