package desktop

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"devbox/internal/devtools"
	"devbox/internal/ui/basenova"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func workspaceNodeSelection(detection *ui.Signal[*[]devtools.ToolDetection]) *ui.Signal[string] {
	selected := ui.NewSignal("")
	version := ""
	ui.Watch(detection.Get, func(results, _ *[]devtools.ToolDetection) {
		if results == nil || len(*results) == 0 {
			return
		}
		result := (*results)[0]
		options := result.WorkspaceNode
		if options == nil || len(options.Majors) == 0 {
			return
		}
		major, _ := strconv.Atoi(selected.Peek())
		if version == result.Version && slices.Contains(options.Majors, major) {
			return
		}
		version = result.Version
		major, _ = strconv.Atoi(nodeMajorVersion(version))
		if !slices.Contains(options.Majors, major) {
			major = options.DefaultMajor
		}
		selected.Set(strconv.Itoa(major))
	})
	return selected
}

func nodeMajorVersion(version string) string {
	major, _, _ := strings.Cut(strings.TrimPrefix(version, "v"), ".")
	return major
}

func workspaceNodeActions(service *devtools.Service, project string, result devtools.ToolDetection, selected *ui.Signal[string], disabled func() bool, start toolStarter, confirm confirmFunc) {
	window := ui.Current()
	options := result.WorkspaceNode
	run := func(action devtools.ToolInstallAction, major int) {
		start(func(ctx context.Context) (devtools.ToolInstallTask, error) {
			return service.StartWorkspaceNodeAction(ctx, project, action, major, result.ProjectRevision)
		})
	}
	ui.Column().Style(style.Gap(10), style.Align(style.Stretch)).Children(func() {
		if result.Status == "not_found" || result.Status == "available" {
			currentMajor := nodeMajorVersion(result.Version)
			majors := make([]string, 0, len(options.Majors))
			for _, major := range options.Majors {
				majors = append(majors, strconv.Itoa(major))
			}
			if len(majors) != 0 {
				action, label := devtools.ToolInstallAction("install"), "安装 Node.js 和 npm"
				if result.Status == "available" {
					action, label = "switch_node", "切换 LTS 版本"
				}
				ui.Column().Style(style.Gap(6), style.Align(style.Stretch)).Children(func() {
					ui.Text("Node.js LTS 主版本").Style(basenova.FieldLabelStyle)
					ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
						basenova.RadioChoices(selected, "Node.js LTS 主版本", majors, disabled)
						blocked := func() bool { return disabled() || selected.Get() == currentMajor }
						basenova.Button(label, basenova.SizeSM, basenova.VariantPrimary).Disabled(blocked).OnClick(func() {
							if blocked() {
								return
							}
							major, _ := strconv.Atoi(selected.Peek())
							run(action, major)
						})
					})
				})
			} else {
				ui.Text("当前没有仍在维护的 Node.js LTS 版本。").Style(basenova.CardDescStyle)
			}
		}
		if options.PreviousIssue != nil {
			issue := options.PreviousIssue
			var copyFn func()
			copyLabel := ""
			if issue.Path != "" {
				copyLabel = "复制备份路径"
				copyFn = func() { basenova.CopyText(window, issue.Path) }
			}
			basenova.Alert(basenova.AlertDefault, func() string { return issue.Message }, copyLabel, copyFn)
		}
		if result.Status == "available" && options.PreviousVersion != "" {
			ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text("上一套已核验运行时：" + options.PreviousVersion).Style(basenova.CardDescStyle)
				basenova.Button("离线切回 "+options.PreviousVersion, basenova.SizeSM, basenova.VariantOutline).Disabled(disabled).OnClick(func() {
					confirm(
						"切回 "+options.PreviousVersion,
						"将用上一次已核验的运行时替换当前 Node.js 和 npm。",
						"切回 "+options.PreviousVersion,
						func() { run("restore_node", 0) },
					)
				})
			})
		}
	})
}

func canUpdateWorkspaceTool(result devtools.ToolDetection) bool {
	if result.WorkspaceNode == nil {
		return true
	}
	major, err := strconv.Atoi(nodeMajorVersion(result.Version))
	return err == nil && slices.Contains(result.WorkspaceNode.Majors, major)
}

func workspacePythonSelection(detection *ui.Signal[*[]devtools.ToolDetection]) *ui.Signal[string] {
	selected := ui.NewSignal("")
	ui.Watch(detection.Get, func(results, _ *[]devtools.ToolDetection) {
		if results == nil || len(*results) == 0 {
			return
		}
		options := (*results)[0].WorkspacePython
		if options == nil || len(options.Candidates) == 0 {
			return
		}
		current := selected.Peek()
		if slices.ContainsFunc(options.Candidates, func(c devtools.WorkspacePythonCandidate) bool { return c.Version == current }) {
			return
		}
		selected.Set(options.Candidates[0].Version)
	})
	return selected
}

func workspacePythonActions(service *devtools.Service, project string, result devtools.ToolDetection, selection *ui.Signal[string], disabled func() bool, start toolStarter, confirm confirmFunc) {
	options := result.WorkspacePython
	run := func(action devtools.ToolInstallAction, target string) {
		start(func(ctx context.Context) (devtools.ToolInstallTask, error) {
			return service.StartWorkspacePythonAction(ctx, project, action, target, result.ProjectRevision)
		})
	}
	managed := result.Status == "available" || result.Status == "execution_blocked"
	ui.Column().Style(style.Gap(10), style.Align(style.Stretch)).Children(func() {
		if options.Message != "" {
			ui.Text(options.Message).Style(basenova.CardDescStyle, style.BreakAll(true))
		}
		if len(options.Candidates) != 0 {
			labels := make([]string, 0, len(options.Candidates))
			targets := make(map[string]string, len(options.Candidates))
			for _, candidate := range options.Candidates {
				labels = append(labels, candidate.Version)
				targets[candidate.Version] = candidate.ID
			}
			action, label := devtools.ToolInstallAction("install"), "创建环境"
			if managed {
				action, label = "update", "切换版本"
			}
			ui.Column().Style(style.Gap(6), style.Align(style.Stretch)).Children(func() {
				ui.Text("工作区 Python 版本").Style(basenova.FieldLabelStyle)
				ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
					basenova.RadioChoices(selection, "工作区 Python 版本", labels, disabled)
					if managed {
						basenova.Button(label, basenova.SizeSM, basenova.VariantPrimary).Disabled(disabled).OnClick(func() {
							target := targets[selection.Peek()]
							confirm(label, "当前环境将作为备份保留，新环境使用所选 Python 版本。", label, func() { run(action, target) })
						})
					} else {
						basenova.Button(label, basenova.SizeSM, basenova.VariantPrimary).Disabled(disabled).OnClick(func() {
							run(action, targets[selection.Peek()])
						})
					}
				})
			})
		}
		if managed {
			ui.Row().Style(style.Gap(8)).Children(func() {
				basenova.Button("移除环境", basenova.SizeSM, basenova.VariantDestructive).Disabled(disabled).OnClick(func() {
					confirm("移除环境", "当前 .venv 将移出并作为备份保留。", "移除环境", func() { run("uninstall", "") })
				})
			})
		}
		if options.BackupMessage != "" {
			basenova.Alert(basenova.AlertDefault, func() string { return options.BackupMessage }, "", nil)
		}
		if len(options.Backups) > 0 {
			ui.Divider()
			ui.Column().Style(style.Gap(8), style.Align(style.Stretch)).Children(func() {
				ui.Text("已保留的环境").Style(style.FontWeight(style.Medium))
				for _, backup := range options.Backups {
					ui.Row().Style(basenova.ItemSurfaceStyle, style.Wrap(true), style.Align(style.Center), style.Gap(8), style.Padding(8, 10)).Children(func() {
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
							ui.Text(fmt.Sprintf("Python %s · %s", backup.Version, time.UnixMilli(backup.SavedAt).Format("2006-01-02 15:04"))).
								Style(style.FontSize(12.5), style.FontWeight(style.Medium), basenova.TabularStyle)
							if backup.Deleting {
								ui.Text("删除未完成").Style(style.FontSize(12), style.TextColor(style.Palette.Danger))
							} else if !backup.Available {
								ui.Text("基础解释器不可用").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
							}
						})
						ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
							if backup.Available && !backup.Deleting && (managed || result.Status == "not_found") {
								basenova.Button("恢复环境", basenova.SizeSM, basenova.VariantOutline).Disabled(disabled).OnClick(func() {
									confirm("恢复环境", "将备份恢复为当前 .venv。已有受管环境会保留为备份。", "恢复环境", func() {
										run("restore_venv", backup.ID)
									})
								})
							}
							deleteLabel := "永久删除备份"
							if backup.Deleting {
								deleteLabel = "继续删除备份"
							}
							basenova.Button(deleteLabel, basenova.SizeSM, basenova.VariantDestructive).Disabled(disabled).OnClick(func() {
								confirm(deleteLabel, "将永久删除所选 Python 环境备份。", deleteLabel, func() {
									run("delete_venv_backup", backup.ID)
								})
							})
						})
					})
				}
			})
		}
	})
}
