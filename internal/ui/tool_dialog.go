package desktop

import (
	"context"
	"fmt"
	"math"

	"devbox/internal/devtools"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func toolResultsDialog(open *ui.Signal[bool], tool toolDefinition, scoped bool, detection *ui.Signal[*[]devtools.ToolDetection]) {
	modalDialog(open, tool.name+" · 检测结果", tool.description, func() {
		ui.DynamicOn(detection.Get, func(found *[]devtools.ToolDetection) {
			if found == nil || len(*found) == 0 {
				ui.Text("暂无检测结果").Style(cardDescStyle)
				return
			}
			for _, result := range *found {
				showToolResultItem(result, scoped)
			}
		})
	}, func() {
		ui.Row().Style(style.Justify(style.End), style.Gap(8)).Children(func() {
			actionButton("关闭", btnSm, btnOutline).OnClick(func() { open.Set(false) })
		})
	})
}

func toolManageDialog(
	open *ui.Signal[bool],
	service *devtools.Service,
	tool toolDefinition,
	project string,
	channels []devtools.InstallChannel,
	globalView bool,
	detection *ui.Signal[*[]devtools.ToolDetection],
	availability *ui.Signal[map[devtools.InstallTool]bool],
	nodeMajor *ui.Signal[string],
	pythonVersion *ui.Signal[string],
	task *ui.Signal[*devtools.ToolInstallTask],
	submitting *ui.Signal[bool],
	disabled func() bool,
	start toolStarter,
	confirm confirmFunc,
) {
	subtitle := tool.description
	if project != "" {
		subtitle += " · 工作区"
	} else if !globalView {
		subtitle += " · 本机全局环境"
	}
	modalDialog(open, tool.name, subtitle, func() {
		ui.DynamicOn(detection.Get, func(found *[]devtools.ToolDetection) {
			if found == nil || len(*found) == 0 {
				return
			}
			results := *found
			primary := primaryDetection(results)
			showToolResultItem(primary, project != "")
			if project == "" {
				globalToolActions(tool.id, channels, results, availability, !globalView, disabled, func(channel devtools.InstallChannel, action devtools.ToolInstallAction) {
					start(func(ctx context.Context) (devtools.ToolInstallTask, error) {
						return service.StartScopedToolAction(ctx, tool.id, channel, "", action, 0)
					})
				})
			} else {
				workspaceToolActions(service, tool, project, channels, primary, nodeMajor, pythonVersion, disabled, start, confirm)
			}
		})
		ui.Show(submitting, func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Spinner().AccessHidden(true).Style(style.Width(14), style.Height(14))
				ui.Text("正在提交…").Role(ui.RoleStatus).Style(cardDescStyle)
			})
		})
		ui.Show(func() bool { return task.Get() != nil }, func() {
			ui.Divider()
			workspaceTaskOutput(task)
		})
	}, func() {
		ui.Row().Style(style.Justify(style.End), style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Show(func() bool { return task.Get() != nil && task.Get().Cancelable }, func() {
				actionButton("取消任务", btnSm, btnOutline).OnClick(func() {
					if current := task.Peek(); current != nil && current.Cancelable {
						task.Set(service.CancelScopedToolInstall(tool.id, project, current.ID))
					}
				})
			})
			actionButton("关闭", btnSm, btnOutline).OnClick(func() { open.Set(false) })
		})
	})
}

func taskProgressValue(task *devtools.ToolInstallTask) float64 {
	if task == nil || !taskActive(task) {
		return 0
	}
	if task.DownloadPercent != nil {
		return float64(*task.DownloadPercent) / 100
	}
	return -1
}

func workspaceTaskOutput(task *ui.Signal[*devtools.ToolInstallTask]) {
	window := ui.Current()
	scroll := ui.NewScrollState()
	toEnd := func() { scroll.ScrollTo(0, math.MaxFloat32) }
	nearEnd := func() bool { return scroll.MaxY()-scroll.Y() <= 16 }
	output := func() string {
		if current := task.Get(); current != nil {
			return current.Output
		}
		return ""
	}
	ui.Watch(func() int {
		if current := task.Get(); current != nil {
			return current.ID
		}
		return 0
	}, func(int, int) { toEnd() })
	ui.Watch(output, func(string, string) {
		if nearEnd() {
			toEnd()
		}
	})
	ui.Column().Style(style.Gap(8), style.Align(style.Stretch)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.Text(func() string {
				if current := task.Get(); current != nil {
					return current.Message
				}
				return ""
			}).Role(ui.RoleStatus).Style(style.Grow(1), style.MinWidth(0), style.FontSize(12.5), style.BreakAll(true), style.Dynamic(func() style.Attr {
				if current := task.Get(); current != nil && current.Status == "failed" {
					return style.TextColor(style.Palette.Danger)
				}
				return style.TextColor(style.Palette.Text)
			}))
			ui.Show(func() bool {
				current := task.Get()
				return current != nil && current.DownloadPercent != nil
			}, func() {
				ui.Text(func() string {
					if current := task.Get(); current != nil && current.DownloadPercent != nil {
						return fmt.Sprintf("%d%%", *current.DownloadPercent)
					}
					return ""
				}).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), tabularStyle, style.NoShrink(true))
			})
		})
		ui.Show(func() bool { return taskActive(task.Get()) }, func() {
			ui.ProgressBar(func() float64 { return taskProgressValue(task.Get()) }).
				Style(style.Height(4), style.Radius(999), style.Background(navHighlight), style.TextColor(style.Palette.Accent))
		})
		ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
			ui.Text("任务输出").Style(fieldLabelStyle)
			ui.Spacer()
			ui.ButtonBase().Label("回到底部").Disabled(nearEnd).Style(btnXs, btnGhost).OnClick(toEnd).Children(func() {
				ui.Icon(arrowDownToLineIcon).AccessHidden(true).Style(style.Width(12), style.Height(12))
				ui.Text("回到底部").Style(style.SingleLine(true))
			})
			ui.ButtonBase().Label("复制任务输出").Disabled(func() bool { return output() == "" }).
				Style(btnXs, btnGhost).OnClick(func() { copyText(window, output()) }).Children(func() {
				ui.Icon(copyIcon).AccessHidden(true).Style(style.Width(12), style.Height(12))
				ui.Text("复制").Style(style.SingleLine(true))
			})
		})
		ui.ScrollView().TrackScroll(scroll).Label("任务输出").Style(
			style.Padding(8, 10), style.Radius(8),
			style.Background(mutedSurface), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
			style.Dynamic(func() style.Attr {
				if window.Size().Get().Height < 520 {
					return style.Height(112)
				}
				return style.Height(184)
			}),
		).Children(func() {
			ui.Text(func() string {
				if text := output(); text != "" {
					return text
				}
				if taskActive(task.Get()) {
					return "等待输出…"
				}
				return "暂无输出"
			}).Style(monoStyle, style.FontSize(12), style.BreakAll(true), style.Dynamic(func() style.Attr {
				if output() == "" {
					return style.TextColor(style.Palette.TextMuted)
				}
				return style.Attr{}
			}))
		})
	})
}
