package desktop

import (
	"context"
	"path/filepath"
	"slices"

	"devbox/internal/devtools"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type toolStarter func(func(context.Context) (devtools.ToolInstallTask, error))

func showToolResults(results []devtools.ToolDetection) {
	primary := max(0, slices.IndexFunc(results, func(result devtools.ToolDetection) bool { return result.Status == "available" }))
	showToolResult(results[primary])
	if len(results) > 1 {
		ui.Collapsible("其他检测结果", ui.NewSignal(false), func() {
			for i, result := range results {
				if i != primary {
					showToolResult(result)
				}
			}
		})
	}
}

func showToolResult(result devtools.ToolDetection) {
	value := toolStatusLabels[result.Status]
	if result.Version != "" {
		value += " · " + result.Version
	}
	ui.Text(value).Style(style.FontWeight(style.Medium))
	if result.Source != "" && result.Source != "unknown" {
		source := string(result.Source)
		switch result.Source {
		case "system":
			source = "系统自带"
		case "apple_developer_tools":
			source = "Apple 开发工具"
		case "homebrew":
			source = "Homebrew"
		case "corepack":
			source = "Corepack"
		}
		ui.Text("来源 · " + source).Style(style.TextColor(style.Palette.TextMuted))
	}
	if result.Path != "" {
		ui.Text(result.Path).Style(style.BreakAll(true))
		toolCopyButton("复制入口路径", result.Path)
	}
	if result.Message != "" {
		ui.Text(result.Message).Style(style.BreakAll(true), style.TextColor(style.Palette.TextMuted))
	}
}

func globalToolActions(tool devtools.InstallTool, channels []devtools.InstallChannel, results []devtools.ToolDetection, availability *ui.Signal[map[devtools.InstallTool]bool], inWorkspace bool, disabled func() bool, start func(devtools.InstallChannel, devtools.ToolInstallAction)) {
	window := ui.Current()
	available := devtools.HasInstallableTool(tool, results)
	failed := slices.ContainsFunc(results, func(result devtools.ToolDetection) bool { return result.Status == "failed" })
	missing := slices.ContainsFunc(results, func(result devtools.ToolDetection) bool { return result.Status == "not_found" })
	if available && tool != "winget" {
		return
	}
	systemPowerShell := tool == "powershell" && slices.ContainsFunc(results, func(result devtools.ToolDetection) bool { return result.Status == "available" })
	if !available && !missing && !failed && !systemPowerShell {
		return
	}
	if inWorkspace && len(channels) != 0 {
		ui.Text("操作目标为本机全局环境").Style(style.TextColor(style.Palette.TextMuted))
	}
	ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
		for _, channel := range channels {
			info := toolChannels[channel]
			prerequisite := func() string {
				switch {
				case tool == "npm" && !availability.Get()["node"]:
					return "随 Node.js 一并安装"
				}
				return ""
			}
			if channel != "homebrew_setup" && !(tool == "chocolatey" && failed) {
				label, action := info.label, devtools.ToolInstallAction("install")
				if tool == "winget" && available {
					label, action = "更新 WinGet", "update"
				} else if tool == "winget" && failed {
					label = "修复 WinGet"
				}
				if tool == "powershell" {
					label += " PowerShell 7"
				}
				ui.Button(label).Disabled(func() bool { return disabled() || prerequisite() != "" }).
					OnClick(func() {
						if prerequisite() == "" {
							start(channel, action)
						}
					})
				ui.Show(func() bool { return prerequisite() != "" }, func() {
					ui.Text(prerequisite).Style(style.TextColor(style.Palette.TextMuted))
				})
			}
			if info.help != "" {
				ui.Button("查看安装说明").OnClick(func() {
					window.OpenURLThen(info.help, func(err error) {
						if err != nil {
							window.Toast("无法打开安装说明：" + err.Error())
						}
					})
				})
			}
		}
	})
}

func workspaceToolActions(service *devtools.Service, tool toolDefinition, project string, channels []devtools.InstallChannel, result devtools.ToolDetection, nodeMajor *ui.Signal[string], disabled func() bool, start toolStarter) {
	if result.WorkspacePython != nil {
		workspacePythonActions(service, project, result, disabled, start)
		return
	}
	ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
		if result.WorkspaceNode != nil {
			workspaceNodeActions(service, project, result, nodeMajor, disabled, start)
		}
		for _, channel := range channels {
			run := func(action devtools.ToolInstallAction) {
				start(func(ctx context.Context) (devtools.ToolInstallTask, error) {
					return service.StartScopedToolAction(ctx, tool.id, channel, project, action, result.ProjectRevision)
				})
			}
			switch result.Status {
			case "not_found":
				if result.WorkspaceNode == nil {
					label := "安装到当前目录"
					if channel == "portable_git" {
						label = toolChannels[channel].label
					}
					ui.Button(label).Tooltip(toolChannels[channel].label).Disabled(disabled).OnClick(func() { run("install") })
				}
			case "unverified":
				if tool.id != "node" && tool.id != "pnpm" && tool.id != "git" {
					confirmToolAction("用官方版本替换", "现有入口将由已核验的官方版本替换。", disabled, func() { run("replace") })
				}
			case "available":
				if canUpdateWorkspaceTool(result) {
					ui.Button("更新").Disabled(disabled).OnClick(func() { run("update") })
				} else {
					ui.Text("当前版本已结束维护，请选择仍在维护的 LTS 版本。").Style(style.TextColor(style.Palette.TextMuted))
				}
				fallthrough
			case "execution_blocked":
				description := "将移除当前工作区中由 Devbox 管理的安装。"
				switch channel {
				case "node_release", "pnpm_release", "portable_git":
					description = "将卸载当前工作区中的安装，旧目录会保留，位置见任务输出。"
					if result.Status == "available" && result.Path != "" {
						toolCopyButton("复制终端 PATH 目录", filepath.Dir(result.Path))
					}
				}
				confirmToolAction("卸载", description, disabled, func() { run("uninstall") })
			}
		}
	})
}

func confirmToolAction(label, description string, disabled func() bool, submit func()) {
	open := ui.NewSignal(false)
	ui.Button(label).Disabled(disabled).OnClick(func() { open.Set(true) })
	ui.AlertDialog(open, label, description, ui.AlertButton{Label: "取消"}, ui.AlertButton{
		Label: label, Destructive: true, OnClick: func() {
			if !disabled() {
				submit()
			}
		},
	})
}
