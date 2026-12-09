package desktop

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	"devbox/internal/devtools"
	"devbox/internal/ui/basenova"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type toolStarter func(func(context.Context) (devtools.ToolInstallTask, error))

type pendingConfirm struct {
	title, description, actionLabel string
	submit                          func()
}

type confirmFunc func(title, description, actionLabel string, submit func())

func primaryDetection(results []devtools.ToolDetection) devtools.ToolDetection {
	primary := max(0, slices.IndexFunc(results, func(result devtools.ToolDetection) bool { return result.Status == "available" }))
	return results[primary]
}

func toolStatusColor(status devtools.ToolStatus, scoped bool) style.Color {
	switch status {
	case "available":
		if scoped {
			return basenova.StatusScoped
		}
		return style.Palette.Success
	case "unverified", "execution_blocked":
		return style.Palette.Warning
	case "failed", "project_unavailable":
		return style.Palette.Danger
	default:
		return basenova.StatusMuted
	}
}

func shortVersion(version string) string {
	v := strings.TrimSpace(version)
	if v == "" {
		return ""
	}
	if idx := strings.LastIndex(v, " ("); idx > 0 && strings.HasSuffix(v, ")") && !strings.ContainsAny(v[idx+2:len(v)-1], "()") {
		v = strings.TrimSpace(v[:idx])
	}
	return v
}

func toolSourceLabel(source devtools.ToolSource) string {
	switch source {
	case "", "unknown":
		return ""
	case "system":
		return "系统自带"
	case "apple_developer_tools":
		return "Apple 开发工具"
	case "homebrew":
		return "Homebrew"
	case "corepack":
		return "Corepack"
	case "nvm_windows":
		return "nvm-windows"
	default:
		return string(source)
	}
}

func hasGlobalAction(tool devtools.InstallTool, channels []devtools.InstallChannel, results []devtools.ToolDetection) bool {
	if len(channels) == 0 {
		return false
	}
	available := devtools.HasInstallableTool(tool, results)
	failed := slices.ContainsFunc(results, func(result devtools.ToolDetection) bool { return result.Status == "failed" })
	missing := slices.ContainsFunc(results, func(result devtools.ToolDetection) bool { return result.Status == "not_found" })
	if available && tool != "winget" {
		return false
	}
	systemPowerShell := tool == "powershell" && slices.ContainsFunc(results, func(result devtools.ToolDetection) bool { return result.Status == "available" })
	return available || missing || failed || systemPowerShell
}

// pureDocHelp returns the official guide URL when a global tool has no executable
// action in its current state and only offers documentation guidance.
func pureDocHelp(tool devtools.InstallTool, channels []devtools.InstallChannel, results []devtools.ToolDetection) string {
	if !hasGlobalAction(tool, channels, results) {
		return ""
	}
	failed := slices.ContainsFunc(results, func(result devtools.ToolDetection) bool { return result.Status == "failed" })
	help := ""
	for _, channel := range channels {
		if channel != "homebrew_setup" && !(tool == "chocolatey" && failed) {
			return ""
		}
		if info := toolChannels[channel]; info.help != "" && help == "" {
			help = info.help
		}
	}
	return help
}

func showCompactToolResult(result devtools.ToolDetection) {
	switch result.Status {
	case "available", "execution_blocked":
		source := toolSourceLabel(result.Source)
		if result.Path != "" {
			ui.Row().Style(style.Align(style.Center), style.Gap(6), style.MinWidth(0)).Children(func() {
				if source != "" {
					ui.Text(source + " ·").Style(basenova.CardDescStyle, style.NoShrink(true))
				}
				ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					basenova.TruncatedPath(result.Path, true)
				})
			})
		} else if source != "" {
			ui.Text(source).Style(basenova.CardDescStyle)
		}
		if result.Status == "execution_blocked" && result.Message != "" {
			ui.Text(result.Message).Style(basenova.CaptionStyle, style.TextColor(style.Palette.Warning), style.BreakAll(true))
		}
	case "failed", "project_unavailable":
		msg := result.Message
		if msg == "" {
			msg = toolStatusLabels[result.Status]
		}
		basenova.Alert(basenova.AlertDestructive, func() string { return msg }, "", nil)
	case "unverified":
		if result.Path != "" {
			basenova.TruncatedPath(result.Path, true)
		}
		msg := result.Message
		if msg == "" {
			msg = "发现未核验的工具入口，可打开管理弹窗确认。"
		}
		ui.Text(msg).Style(basenova.CaptionStyle, style.TextColor(style.Palette.Warning), style.BreakAll(true))
	default:
		msg := result.Message
		if msg == "" {
			msg = "当前环境未找到"
		}
		ui.Text(msg).Style(basenova.CardDescStyle, style.BreakAll(true))
	}
}

func showToolResultItem(result devtools.ToolDetection, scoped, preferred bool) {
	ui.Column().Style(basenova.ItemSurfaceStyle, style.Padding(10, 12), style.Gap(6), style.Align(style.Stretch)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
			basenova.StatusDot(toolStatusColor(result.Status, scoped))
			value := toolStatusLabels[result.Status]
			if result.Version != "" {
				value += " · " + result.Version
			}
			ui.Text(value).Style(basenova.SubTitleStyle, style.BreakAll(true))
			if source := toolSourceLabel(result.Source); source != "" {
				ui.Text(source).Style(basenova.FieldLabelStyle)
			}
			if preferred {
				basenova.Badge("当前优先")
			}
		})
		if result.Path != "" {
			basenova.TruncatedPath(result.Path, true)
		}
		if result.Message != "" {
			if result.Status == "failed" || result.Status == "project_unavailable" {
				basenova.Alert(basenova.AlertDestructive, func() string { return result.Message }, "", nil)
			} else {
				ui.Text(result.Message).Style(basenova.CaptionStyle, style.BreakAll(true))
			}
		}
	})
}

func openHelpURL(window *ui.Context, url string) {
	window.OpenURLThen(url, func(err error) {
		if err != nil {
			toastError(window, "无法打开安装说明："+err.Error())
		}
	})
}

func globalToolActions(tool devtools.InstallTool, channels []devtools.InstallChannel, results []devtools.ToolDetection, availability *ui.Signal[map[devtools.InstallTool]bool], inWorkspace bool, disabled func() bool, start func(devtools.InstallChannel, devtools.ToolInstallAction)) {
	window := ui.Current()
	if !hasGlobalAction(tool, channels, results) {
		return
	}
	available := devtools.HasInstallableTool(tool, results)
	failed := slices.ContainsFunc(results, func(result devtools.ToolDetection) bool { return result.Status == "failed" })
	if inWorkspace {
		ui.Text("操作目标为本机全局环境").Style(basenova.CardDescStyle)
	}
	type execChannel struct {
		channel devtools.InstallChannel
		label   string
		action  devtools.ToolInstallAction
		help    string
	}
	var executables []execChannel
	var docOnly []string
	for _, channel := range channels {
		info := toolChannels[channel]
		if channel == "homebrew_setup" || (tool == "chocolatey" && failed) {
			if info.help != "" {
				docOnly = append(docOnly, info.help)
			}
			continue
		}
		label, action := info.label, devtools.ToolInstallAction("install")
		if tool == "winget" && available {
			label, action = "更新 WinGet", "update"
		} else if tool == "winget" && failed {
			label = "修复 WinGet"
		}
		if tool == "powershell" {
			label += " PowerShell 7"
		}
		executables = append(executables, execChannel{channel: channel, label: label, action: action, help: info.help})
	}
	prerequisite := func() string {
		if tool == "npm" && !availability.Get()["node"] {
			return "随 Node.js 一并安装"
		}
		return ""
	}
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(8)).Children(func() {
		if len(executables) > 0 {
			primary := executables[0]
			basenova.Button(primary.label, basenova.SizeSM, basenova.VariantPrimary).
				Disabled(func() bool { return disabled() || prerequisite() != "" }).
				OnClick(func() {
					if prerequisite() == "" {
						start(primary.channel, primary.action)
					}
				})
			hasExtra := len(executables) > 1 || primary.help != "" || len(docOnly) > 0
			if hasExtra {
				ui.ButtonBase().Label("更多安装方式").Disabled(disabled).
					BaseStyle(basenova.ButtonStyle(basenova.SizeSM, basenova.VariantOutline)).
					PopoverMenuButton(func(m *ui.Menu) {
						if len(executables) > 1 {
							basenova.MenuSectionLabel(m, "其他安装方式")
							for _, alt := range executables[1:] {
								basenova.MenuAction(m, alt.label, downloadIcon, prerequisite() != "", func() {
									if prerequisite() == "" {
										start(alt.channel, alt.action)
									}
								})
							}
						}
						var helpLinks []struct{ label, url string }
						if primary.help != "" {
							helpLinks = append(helpLinks, struct{ label, url string }{"查看安装说明", primary.help})
						}
						for _, alt := range executables[1:] {
							if alt.help != "" {
								helpLinks = append(helpLinks, struct{ label, url string }{alt.label + " 说明", alt.help})
							}
						}
						for _, docURL := range docOnly {
							helpLinks = append(helpLinks, struct{ label, url string }{"查看安装说明", docURL})
						}
						if len(helpLinks) > 0 {
							if len(executables) > 1 {
								m.Separator()
							}
							for _, link := range helpLinks {
								basenova.MenuAction(m, link.label, externalLinkIcon, false, func() {
									openHelpURL(window, link.url)
								})
							}
						}
					}, basenova.PopoverMenuOptions()).Children(func() {
					ui.Text("更多方式").Style(style.SingleLine(true))
					ui.Icon(basenova.IconChevronsUpDown).AccessHidden(true).Style(style.Width(13), style.Height(13), style.TextColor(style.Palette.TextMuted))
				})
			}
			ui.Show(func() bool { return prerequisite() != "" }, func() {
				ui.Text(prerequisite).Style(basenova.CardDescStyle)
			})
		} else {
			for _, docURL := range docOnly {
				basenova.IconTextButton("查看安装说明", externalLinkIcon, basenova.SizeSM, basenova.VariantOutline).OnClick(func() {
					openHelpURL(window, docURL)
				})
			}
		}
	})
}

func workspaceToolActions(service *devtools.Service, tool toolDefinition, project string, channels []devtools.InstallChannel, result devtools.ToolDetection, nodeMajor, pythonVersion *ui.Signal[string], disabled func() bool, refresh func(), start toolStarter, confirm confirmFunc) {
	if result.WorkspacePython != nil {
		workspacePythonActions(service, project, result, pythonVersion, disabled, refresh, start, confirm)
		return
	}
	ui.Column().Style(style.Gap(10), style.Align(style.Stretch)).Children(func() {
		if result.WorkspaceNode != nil {
			workspaceNodeActions(service, project, result, nodeMajor, disabled, refresh, start, confirm)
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
					basenova.Button(label, basenova.SizeSM, basenova.VariantPrimary).Style(style.AlignSelf(style.Start)).
						Tooltip(toolChannels[channel].label).Disabled(disabled).OnClick(func() { run("install") })
				}
			case "unverified":
				if tool.id != "node" && tool.id != "pnpm" && tool.id != "git" {
					basenova.Button("用官方版本替换", basenova.SizeSM, basenova.VariantDestructive).Style(style.AlignSelf(style.Start)).
						Disabled(disabled).OnClick(func() {
						confirm("用官方版本替换", "现有入口将由已核验的官方版本替换。", "用官方版本替换", func() { run("replace") })
					})
				}
			case "available", "execution_blocked":
				if result.Status == "available" && !canUpdateWorkspaceTool(result) {
					ui.Text("当前版本已结束维护，请选择仍在维护的 LTS 版本。").Style(basenova.CardDescStyle)
				}
				if result.Status == "available" && channel == "node_release" {
					ui.Text("全局安装 npm 包请另选前缀（如 npm install -g --prefix），以免写入受管目录。").Style(basenova.CardDescStyle)
				}
				description := "将移除当前工作区中由 Devbox 管理的安装。"
				pathDir := ""
				switch channel {
				case "node_release", "pnpm_release", "portable_git":
					description = "将卸载当前工作区中的安装，旧目录会保留，位置见任务输出。"
					if result.Status == "available" && result.Path != "" {
						pathDir = filepath.Dir(result.Path)
					}
				}
				if pathDir != "" {
					ui.Column().Style(basenova.ItemSurfaceStyle, style.Padding(8, 10), style.Gap(4), style.Align(style.Stretch)).Children(func() {
						ui.Text("终端 PATH 目录（置于当前终端 PATH 最前面以优先使用此工作区工具）").Style(basenova.CaptionStyle, style.BreakAll(true))
						basenova.TruncatedPath(pathDir, true)
					})
				}
				ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
					if result.Status == "available" && canUpdateWorkspaceTool(result) {
						variant := basenova.VariantPrimary
						updateLabel := "更新"
						if result.WorkspaceNode != nil {
							variant = basenova.VariantOutline
							if major := nodeMajorVersion(result.Version); major != "" {
								updateLabel = "更新 Node.js " + major + " LTS"
							}
						}
						basenova.Button(updateLabel, basenova.SizeSM, variant).Disabled(disabled).OnClick(func() { run("update") })
					}
					basenova.Button("卸载", basenova.SizeSM, basenova.VariantDestructive).Disabled(disabled).OnClick(func() {
						confirm("卸载 "+tool.name, description, "卸载", func() { run("uninstall") })
					})
				})
			}
		}
	})
}
