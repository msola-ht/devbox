package desktop

import (
	"fmt"
	"math"

	"devbox/internal/devtools"
	"devbox/internal/ui/basenova"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func toolResultsDialog(open *ui.Signal[bool], tool toolDefinition, scoped bool, detection *ui.Signal[*[]devtools.ToolDetection]) {
	basenova.Dialog(open, tool.name+" 安装详情", tool.description, func() {
		ui.DynamicOn(detection.Get, func(found *[]devtools.ToolDetection) {
			if found == nil || len(*found) == 0 {
				ui.Text("暂无检测结果").Style(basenova.CardDescStyle)
				return
			}
			results := *found
			ui.Text(fmt.Sprintf("共 %d 条检测结果", len(results))).Style(basenova.CaptionStyle, basenova.TabularStyle)
			preferredIdx := -1
			for i, result := range results {
				if result.Status == "available" {
					preferredIdx = i
					break
				}
			}
			for i, result := range results {
				showToolResultItem(result, scoped, i == preferredIdx)
			}
		})
	}, nil)
}

func toolManageDialog(card *toolCardState) {
	subtitle := card.tool.description
	if card.project != "" {
		subtitle += " · 工作区"
	} else if !card.globalView {
		subtitle += " · 本机全局环境"
	}
	dialogScroll := ui.NewScrollState()
	ui.Watch(card.openManage.Get, func(isOpen, _ bool) {
		if isOpen {
			dialogScroll.ScrollTo(0, 0)
		}
	})
	firstTask := true
	ui.Watch(func() int {
		if current := card.task.Get(); current != nil {
			return current.ID
		}
		return 0
	}, func(id, prev int) {
		if firstTask {
			firstTask = false
			return
		}
		if id > prev && card.openManage.Peek() {
			dialogScroll.ScrollTo(0, math.MaxFloat32)
		}
	})

	basenova.Dialog(card.openManage, card.tool.name, subtitle, func() {
		// Dialog-scoped drafts survive DynamicOn rebuilds on failure/cancel/revision bump and reset on reopen.
		drafts := newToolDialogDrafts(card.detection.Peek())
		ui.Watch(card.detection.Get, func(found, _ *[]devtools.ToolDetection) {
			if found != nil && len(*found) > 0 {
				syncToolDialogDrafts(drafts, primaryDetection(*found))
			}
		})
		if card.project != "" {
			ui.Row().Style(style.Align(style.Center), style.Gap(6), style.MinWidth(0)).Children(func() {
				ui.Text("目标目录").Style(basenova.FieldLabelStyle, style.NoShrink(true))
				basenova.TruncatedPath(card.project, true).Style(style.Grow(1))
			})
		}
		readFeedback("检测结果", card.failure, card.busy, func() bool { return card.detection.Get() != nil }, func() {
			if !card.retryDisabled() {
				card.refresh()
			}
		})
		ui.Show(card.isStaleRevision, func() {
			basenova.Alert(basenova.AlertConfig{
				Kind:           basenova.AlertDestructive,
				Message:        func() string { return "工作区目录状态已变化，请确认最新检测结果后再操作。" },
				ActionLabel:    "重新确认",
				ActionDisabled: card.retryDisabled,
				OnAction:       card.reconfirm,
			})
		})
		ui.DynamicOn(card.detection.Get, func(found *[]devtools.ToolDetection) {
			if found == nil || len(*found) == 0 {
				return
			}
			results := *found
			primary := primaryDetection(results)
			showToolResultItem(primary, card.project != "", false)
			if card.project == "" {
				globalToolActions(card, results)
			} else {
				workspaceToolActions(card, primary, drafts)
			}
		})
		ui.Show(card.submitting, func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Spinner().AccessHidden(true).Style(style.Width(14), style.Height(14))
				ui.Text("正在提交…").Role(ui.RoleStatus).Style(basenova.CardDescStyle)
			})
		})
		ui.Show(func() bool { return card.task.Get() != nil }, func() {
			ui.Divider()
			workspaceTaskOutput(card.task)
		})
	}, func() {
		ui.Row().Style(style.Justify(style.End), style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Show(func() bool { return card.task.Get() != nil && card.task.Get().Cancelable }, func() {
				basenova.Button(func() string { return cancelTaskLabel(card.task.Get()) }, basenova.SizeSM, basenova.VariantOutline).
					OnClick(func() {
						if current := card.task.Peek(); current != nil && current.Cancelable {
							card.task.Set(card.service.CancelScopedToolInstall(card.tool.id, card.project, current.ID))
						}
					})
			})
			basenova.Button(func() string {
				if card.active() {
					return "后台继续"
				}
				return "关闭"
			}, basenova.SizeSM, basenova.VariantOutline).OnClick(func() { card.openManage.Set(false) })
		})
	}, dialogScroll)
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

func taskMessageColor(task *devtools.ToolInstallTask) style.Color {
	switch taskOutcomeOf(task) {
	case taskOutcomeError:
		return style.Palette.Danger
	case taskOutcomeWarning:
		return style.Palette.Warning
	case taskOutcomeSuccess:
		return style.Palette.Success
	case taskOutcomeCanceled:
		return style.Palette.TextMuted
	default:
		return style.Palette.Text
	}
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
			}).Role(ui.RoleStatus).Style(style.Grow(1), style.MinWidth(0), basenova.SmallBodyStyle, style.BreakAll(true), style.Dynamic(func() style.Attr {
				return style.TextColor(taskMessageColor(task.Get()))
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
				}).Style(basenova.CaptionStyle, basenova.TabularStyle, style.NoShrink(true))
			})
		})
		ui.Show(func() bool { return taskActive(task.Get()) }, func() {
			basenova.ProgressBar(func() float64 { return taskProgressValue(task.Get()) })
		})
		ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
			ui.Text("任务输出").Style(basenova.FieldLabelStyle)
			ui.Spacer()
			ui.Show(func() bool { return !nearEnd() }, func() {
				basenova.IconTextButton("回到底部", arrowDownToLineIcon, basenova.SizeXS, basenova.VariantGhost).
					OnClick(toEnd)
			})
			basenova.IconTextButton("复制", basenova.IconCopy, basenova.SizeXS, basenova.VariantGhost).
				Label("复制任务输出").Disabled(func() bool { return output() == "" }).
				OnClick(func() {
					if current := task.Peek(); current != nil && current.Output != "" {
						basenova.CopyText(window, current.Output)
					}
				})
		})
		ui.ScrollView().TrackScroll(scroll).Label("任务输出").Style(
			basenova.LogSurfaceStyle,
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
			}).Style(basenova.SmallMonoStyle, style.BreakAll(true), style.Dynamic(func() style.Attr {
				if output() == "" {
					return style.TextColor(style.Palette.TextMuted)
				}
				return style.Attr{}
			}))
		})
	})
}
