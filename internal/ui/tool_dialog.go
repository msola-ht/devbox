package desktop

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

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

func detectionViewKey(found *[]devtools.ToolDetection) string {
	if found == nil || len(*found) == 0 {
		return ""
	}
	var b strings.Builder
	for _, r := range *found {
		b.WriteString(string(r.Status))
		b.WriteByte('|')
		b.WriteString(string(r.Source))
		b.WriteByte('|')
		b.WriteString(r.Version)
		b.WriteByte('|')
		b.WriteString(r.Path)
		b.WriteByte('|')
		b.WriteString(r.Message)
		b.WriteByte('|')
		b.WriteString(strconv.Itoa(r.ProjectRevision))
		if r.WorkspaceNode != nil {
			b.WriteByte('|')
			for _, major := range r.WorkspaceNode.Majors {
				b.WriteString(strconv.Itoa(major))
				b.WriteByte(',')
			}
			b.WriteByte('|')
			b.WriteString(r.WorkspaceNode.PreviousVersion)
			if r.WorkspaceNode.PreviousIssue != nil {
				b.WriteByte('|')
				b.WriteString(r.WorkspaceNode.PreviousIssue.Message)
				b.WriteByte('|')
				b.WriteString(r.WorkspaceNode.PreviousIssue.Path)
			}
		}
		if r.WorkspacePython != nil {
			b.WriteByte('|')
			b.WriteString(r.WorkspacePython.Message)
			b.WriteByte('|')
			b.WriteString(r.WorkspacePython.BackupMessage)
			b.WriteByte('|')
			for _, candidate := range r.WorkspacePython.Candidates {
				b.WriteString(candidate.ID)
				b.WriteByte(':')
				b.WriteString(candidate.Version)
				b.WriteByte(',')
			}
			b.WriteByte('|')
			for _, backup := range r.WorkspacePython.Backups {
				b.WriteString(backup.ID)
				b.WriteByte(':')
				b.WriteString(backup.Version)
				b.WriteByte(':')
				b.WriteString(strconv.FormatInt(backup.SavedAt, 10))
				b.WriteByte(':')
				if backup.Available {
					b.WriteByte('1')
				} else {
					b.WriteByte('0')
				}
				if backup.Deleting {
					b.WriteByte('1')
				} else {
					b.WriteByte('0')
				}
				b.WriteByte(',')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func cancelTaskLabel(task *devtools.ToolInstallTask) string {
	if task == nil {
		return "取消任务"
	}
	switch task.Action {
	case "install":
		return "取消安装"
	case "update":
		return "取消更新"
	case "uninstall":
		return "取消卸载"
	default:
		return "取消任务"
	}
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
	refresh func(),
	start toolStarter,
	confirm confirmFunc,
) {
	subtitle := tool.description
	if project != "" {
		subtitle += " · 工作区"
	} else if !globalView {
		subtitle += " · 本机全局环境"
	}
	confirmedRevision := ui.NewSignal(0)
	syncNextRevision := false
	snapshotRevision := func() int {
		if found := detection.Peek(); found != nil && len(*found) > 0 {
			return primaryDetection(*found).ProjectRevision
		}
		return 0
	}
	ui.Watch(open.Get, func(isOpen, _ bool) {
		if isOpen {
			confirmedRevision.Set(snapshotRevision())
		}
	})
	ui.Watch(task.Get, func(current, previous *devtools.ToolInstallTask) {
		if taskActive(previous) && !taskActive(current) {
			syncNextRevision = true
		}
	})
	ui.Watch(detection.Get, func(found, _ *[]devtools.ToolDetection) {
		if found == nil || len(*found) == 0 {
			return
		}
		if syncNextRevision || (open.Peek() && confirmedRevision.Peek() == 0) {
			syncNextRevision = false
			confirmedRevision.Set(primaryDetection(*found).ProjectRevision)
		}
	})
	isStaleRevision := func() bool {
		if project == "" || !open.Get() {
			return false
		}
		rev := confirmedRevision.Get()
		if rev == 0 {
			return false
		}
		found := detection.Get()
		if found == nil || len(*found) == 0 {
			return false
		}
		latest := primaryDetection(*found).ProjectRevision
		return latest != 0 && latest != rev && !taskActive(task.Get())
	}
	actionDisabled := func() bool {
		return disabled() || isStaleRevision()
	}

	basenova.Dialog(open, tool.name, subtitle, func() {
		if project != "" {
			ui.Row().Style(style.Align(style.Center), style.Gap(6), style.MinWidth(0)).Children(func() {
				ui.Text("目标目录").Style(basenova.FieldLabelStyle, style.NoShrink(true))
				ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					basenova.TruncatedPath(project, true)
				})
			})
		}
		ui.Show(isStaleRevision, func() {
			basenova.Alert(basenova.AlertDestructive, func() string {
				return "工作区目录状态已变化，请确认最新检测结果后再操作。"
			}, "重新确认", func() {
				confirmedRevision.Set(snapshotRevision())
				if refresh != nil {
					refresh()
				}
			})
		})
		ui.DynamicOn(func() string { return detectionViewKey(detection.Get()) }, func(key string) {
			if key == "" {
				return
			}
			found := detection.Peek()
			if found == nil || len(*found) == 0 {
				return
			}
			results := *found
			primary := primaryDetection(results)
			showToolResultItem(primary, project != "", false)
			if project == "" {
				globalToolActions(tool.id, channels, results, availability, !globalView, actionDisabled, func(channel devtools.InstallChannel, action devtools.ToolInstallAction) {
					start(func(ctx context.Context) (devtools.ToolInstallTask, error) {
						return service.StartScopedToolAction(ctx, tool.id, channel, "", action, 0)
					})
				})
			} else {
				workspaceToolActions(service, tool, project, channels, primary, nodeMajor, pythonVersion, actionDisabled, refresh, start, confirm)
			}
		})
		ui.Show(submitting, func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Spinner().AccessHidden(true).Style(style.Width(14), style.Height(14))
				ui.Text("正在提交…").Role(ui.RoleStatus).Style(basenova.CardDescStyle)
			})
		})
		ui.Show(func() bool { return task.Get() != nil }, func() {
			ui.Divider()
			workspaceTaskOutput(task)
		})
	}, func() {
		ui.Row().Style(style.Justify(style.End), style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Show(func() bool { return task.Get() != nil && task.Get().Cancelable }, func() {
				cancelText := func() string { return cancelTaskLabel(task.Get()) }
				ui.ButtonBase().Label(cancelText).BaseStyle(basenova.ButtonStyle(basenova.SizeSM, basenova.VariantOutline)).OnClick(func() {
					if current := task.Peek(); current != nil && current.Cancelable {
						task.Set(service.CancelScopedToolInstall(tool.id, project, current.ID))
					}
				}).Children(func() {
					ui.Text(cancelText).Style(style.SingleLine(true))
				})
			})
			closeLabel := func() string {
				if taskActive(task.Get()) {
					return "后台继续"
				}
				return "关闭"
			}
			ui.ButtonBase().Label(closeLabel).BaseStyle(basenova.ButtonStyle(basenova.SizeSM, basenova.VariantOutline)).
				OnClick(func() { open.Set(false) }).Children(func() {
				ui.Text(closeLabel).Style(style.SingleLine(true))
			})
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
			}).Role(ui.RoleStatus).Style(style.Grow(1), style.MinWidth(0), basenova.SmallBodyStyle, style.BreakAll(true), style.Dynamic(func() style.Attr {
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
