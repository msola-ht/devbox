package desktop

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"devbox/internal/devtools"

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

func workspaceNodeActions(service *devtools.Service, project string, result devtools.ToolDetection, selected *ui.Signal[string], disabled func() bool, start toolStarter) {
	options := result.WorkspaceNode
	run := func(action devtools.ToolInstallAction, major int) {
		start(func(ctx context.Context) (devtools.ToolInstallTask, error) {
			return service.StartWorkspaceNodeAction(ctx, project, action, major, result.ProjectRevision)
		})
	}
	if result.Status == "not_found" || result.Status == "available" {
		currentMajor := nodeMajorVersion(result.Version)
		var majors []string
		for _, major := range options.Majors {
			majors = append(majors, strconv.Itoa(major))
		}
		if len(majors) != 0 {
			action, label := devtools.ToolInstallAction("install"), "安装 Node.js 和 npm"
			if result.Status == "available" {
				action, label = "switch_node", "切换 LTS 版本"
			}
			ui.Select(selected, majors).Label("Node.js LTS 主版本").Disabled(disabled)
			blocked := func() bool { return disabled() || selected.Get() == currentMajor }
			ui.Button(label).Disabled(blocked).OnClick(func() {
				if blocked() {
					return
				}
				major, _ := strconv.Atoi(selected.Peek())
				run(action, major)
			})
		} else {
			ui.Text("当前没有仍在维护的 Node.js LTS 版本。").Style(style.TextColor(style.Palette.TextMuted))
		}
	}
	if options.PreviousIssue != nil {
		ui.Text(options.PreviousIssue.Message).Style(style.BreakAll(true))
		if options.PreviousIssue.Path != "" {
			toolCopyButton("复制备份路径", options.PreviousIssue.Path)
		}
	}
	if result.Status == "available" && options.PreviousVersion != "" {
		confirmToolAction("切回 "+options.PreviousVersion, "将用上一次已核验的运行时替换当前 Node.js 和 npm。", disabled, func() {
			run("restore_node", 0)
		})
	}
}

func canUpdateWorkspaceTool(result devtools.ToolDetection) bool {
	if result.WorkspaceNode == nil {
		return true
	}
	major, err := strconv.Atoi(nodeMajorVersion(result.Version))
	return err == nil && slices.Contains(result.WorkspaceNode.Majors, major)
}

func workspacePythonActions(service *devtools.Service, project string, result devtools.ToolDetection, disabled func() bool, start toolStarter) {
	options := result.WorkspacePython
	run := func(action devtools.ToolInstallAction, target string) {
		start(func(ctx context.Context) (devtools.ToolInstallTask, error) {
			return service.StartWorkspacePythonAction(ctx, project, action, target, result.ProjectRevision)
		})
	}
	managed := result.Status == "available" || result.Status == "execution_blocked"
	if options.Message != "" {
		ui.Text(options.Message).Style(style.BreakAll(true), style.TextColor(style.Palette.TextMuted))
	}
	if len(options.Candidates) != 0 {
		labels := make([]string, 0, len(options.Candidates))
		targets := make(map[string]string, len(options.Candidates))
		for _, candidate := range options.Candidates {
			labels = append(labels, candidate.Version)
			targets[candidate.Version] = candidate.ID
		}
		selection := ui.NewSignal(labels[0])
		action, label := devtools.ToolInstallAction("install"), "创建环境"
		if managed {
			action, label = "update", "切换版本"
		}
		ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
			ui.Select(selection, labels).Label("工作区 Python 版本").Disabled(disabled)
			if managed {
				confirmToolAction(label, "当前环境将作为备份保留，新环境使用所选 Python 版本。", disabled, func() { run(action, targets[selection.Peek()]) })
			} else {
				ui.Button(label).Disabled(disabled).OnClick(func() { run(action, targets[selection.Peek()]) })
			}
		})
	}
	if managed {
		confirmToolAction("移除环境", "当前 .venv 将移出并作为备份保留。", disabled, func() { run("uninstall", "") })
	}
	if options.BackupMessage != "" {
		ui.Text(options.BackupMessage).Style(style.BreakAll(true))
	}
	for _, backup := range options.Backups {
		ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
			ui.Text(fmt.Sprintf("Python %s · %s", backup.Version, time.UnixMilli(backup.SavedAt).Format("2006-01-02 15:04")))
			if !backup.Available && !backup.Deleting {
				ui.Text("基础解释器不可用").Style(style.TextColor(style.Palette.TextMuted))
			}
			if backup.Available && !backup.Deleting && (managed || result.Status == "not_found") {
				confirmToolAction("恢复环境", "将备份恢复为当前 .venv。已有受管环境会保留为备份。", disabled, func() {
					run("restore_venv", backup.ID)
				})
			}
			label := "永久删除备份"
			if backup.Deleting {
				label = "继续删除备份"
			}
			confirmToolAction(label, "将永久删除所选 Python 环境备份。", disabled, func() {
				run("delete_venv_backup", backup.ID)
			})
		})
	}
}
