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

type pendingConfirm struct {
	title, description, actionLabel string
	destructive                     bool
	submit                          func()
}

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
		if !channelIsDocOnly(tool, channel, failed) {
			return ""
		}
		if info := toolChannelInfo(channel); info.help != "" && help == "" {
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
				basenova.TruncatedPath(result.Path, true).Style(style.Grow(1))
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
			msg = toolStatusLabel(result.Status)
		}
		basenova.Alert(basenova.AlertConfig{
			Kind:    basenova.AlertDestructive,
			Message: func() string { return msg },
		})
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
			value := toolStatusLabel(result.Status)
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
				basenova.Alert(basenova.AlertConfig{
					Kind:    basenova.AlertDestructive,
					Message: func() string { return result.Message },
				})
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

func moreMethodsButton(disabled func() bool, buildMenu func(*ui.Menu)) {
	btn := ui.ButtonBase().Label("更多安装方式").
		BaseStyle(basenova.ButtonStyle(basenova.SizeSM, basenova.VariantOutline))
	if disabled != nil {
		btn.Disabled(disabled)
	}
	btn.PopoverMenuButton(buildMenu, basenova.PopoverMenuOptions()).Children(func() {
		ui.Text("更多方式").Style(style.SingleLine(true))
		ui.Icon(basenova.IconChevronsUpDown).AccessHidden(true).Style(style.Width(13), style.Height(13), style.TextColor(style.Palette.TextMuted))
	})
}

func globalToolActions(card *toolCardState, results []devtools.ToolDetection) {
	window := ui.Current()
	tool := card.tool.id
	if !hasGlobalAction(tool, card.channels, results) {
		return
	}
	available := devtools.HasInstallableTool(tool, results)
	failed := slices.ContainsFunc(results, func(result devtools.ToolDetection) bool { return result.Status == "failed" })
	if !card.globalView {
		ui.Text("操作目标为本机全局环境").Style(basenova.CardDescStyle)
	}
	prereq := card.tool.globalPrerequisite
	missingPrereq := func() bool { return prereq != "" && !card.availability.Get()[prereq] }
	ui.Show(missingPrereq, func() {
		prereqName := toolDisplayName(prereq)
		basenova.Alert(basenova.AlertConfig{
			Kind:    basenova.AlertDefault,
			Message: func() string { return card.tool.name + " 随 " + prereqName + " 一并安装，请先安装 " + prereqName + "。" },
		})
	}, func() {
		type execChannel struct {
			channel devtools.InstallChannel
			label   string
			action  devtools.ToolInstallAction
			help    string
		}
		type helpLink struct {
			label, url string
		}
		var executables []execChannel
		var docOnly []helpLink
		for _, channel := range card.channels {
			info := toolChannelInfo(channel)
			if channelIsDocOnly(tool, channel, failed) {
				if info.help != "" {
					label := info.label
					if label == "" {
						label = "查看安装说明"
					}
					docOnly = append(docOnly, helpLink{label: label, url: info.help})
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

		startChannel := func(channel devtools.InstallChannel, action devtools.ToolInstallAction) {
			card.start(func(ctx context.Context) (devtools.ToolInstallTask, error) {
				return card.service.StartScopedToolAction(ctx, tool, channel, "", action, 0)
			})
		}

		ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(8)).Children(func() {
			if len(executables) == 0 {
				for _, doc := range docOnly {
					label := "查看安装说明"
					if len(docOnly) > 1 {
						label = doc.label
					}
					basenova.IconTextButton(label, externalLinkIcon, basenova.SizeSM, basenova.VariantOutline).OnClick(func() {
						openHelpURL(window, doc.url)
					})
				}
				return
			}
			primary := executables[0]
			basenova.Button(primary.label, basenova.SizeSM, basenova.VariantPrimary).
				Disabled(card.actionDisabled).
				OnClick(func() { startChannel(primary.channel, primary.action) })

			var helpLinks []helpLink
			if primary.help != "" {
				helpLinks = append(helpLinks, helpLink{label: "查看安装说明", url: primary.help})
			}
			for _, alt := range executables[1:] {
				if alt.help != "" {
					helpLinks = append(helpLinks, helpLink{label: alt.label + " 说明", url: alt.help})
				}
			}
			helpLinks = append(helpLinks, docOnly...)

			// Single executable + single guide link renders directly without a 1-item dropdown.
			if len(executables) == 1 && len(helpLinks) == 1 {
				url := helpLinks[0].url
				basenova.IconTextButton("查看安装说明", externalLinkIcon, basenova.SizeSM, basenova.VariantOutline).
					OnClick(func() { openHelpURL(window, url) })
				return
			}
			if len(executables) > 1 || len(helpLinks) > 0 {
				moreMethodsButton(nil, func(m *ui.Menu) {
					if len(executables) > 1 {
						basenova.MenuSectionLabel(m, "其他安装方式")
						blocked := card.actionDisabled()
						for _, alt := range executables[1:] {
							basenova.MenuAction(m, alt.label, downloadIcon, blocked, func() {
								startChannel(alt.channel, alt.action)
							})
						}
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
				})
			}
		})
	})
}

func workspaceToolActions(card *toolCardState, result devtools.ToolDetection, drafts *toolDialogDrafts) {
	if result.WorkspacePython != nil {
		workspacePythonActions(card, result, drafts.pythonID)
		return
	}
	ui.Column().Style(style.Gap(10), style.Align(style.Stretch)).Children(func() {
		if result.WorkspaceNode != nil {
			workspaceNodeActions(card, result, drafts.nodeMajor)
		}
		var execChannels []devtools.InstallChannel
		for _, ch := range card.channels {
			if !channelIsDocOnly(card.tool.id, ch, result.Status == "failed") {
				execChannels = append(execChannels, ch)
			}
		}
		if len(execChannels) == 0 {
			return
		}
		run := func(channel devtools.InstallChannel, action devtools.ToolInstallAction) {
			card.start(func(ctx context.Context) (devtools.ToolInstallTask, error) {
				return card.service.StartScopedToolAction(ctx, card.tool.id, channel, card.project, action, result.ProjectRevision)
			})
		}
		primaryChannel := execChannels[0]
		primaryMeta := toolChannelInfo(primaryChannel)

		switch result.Status {
		case "not_found":
			if result.WorkspaceNode != nil {
				return
			}
			label := "安装到当前目录"
			if primaryMeta.workspaceLabel != "" {
				label = primaryMeta.workspaceLabel
			}
			ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(8)).Children(func() {
				basenova.Button(label, basenova.SizeSM, basenova.VariantPrimary).
					Tooltip(primaryMeta.label).Disabled(card.actionDisabled).
					OnClick(func() { run(primaryChannel, "install") })
				if len(execChannels) > 1 {
					moreMethodsButton(card.actionDisabled, func(m *ui.Menu) {
						basenova.MenuSectionLabel(m, "其他安装方式")
						for _, alt := range execChannels[1:] {
							altMeta := toolChannelInfo(alt)
							basenova.MenuAction(m, altMeta.label, downloadIcon, false, func() {
								run(alt, "install")
							})
						}
					})
				}
			})
		case "unverified":
			if card.tool.workspaceReplaceable {
				basenova.Button("用官方版本替换", basenova.SizeSM, basenova.VariantDestructive).Style(style.AlignSelf(style.Start)).
					Disabled(card.actionDisabled).OnClick(func() {
					card.askConfirm("用官方版本替换", "现有入口将由已核验的官方版本替换。", "用官方版本替换", true, func() {
						run(primaryChannel, "replace")
					})
				})
			}
		case "available", "execution_blocked":
			if result.Status == "available" && !canUpdateWorkspaceTool(result) {
				ui.Text("当前版本已结束维护，请选择仍在维护的 LTS 版本。").Style(basenova.CardDescStyle)
			}
			if result.Status == "available" && result.WorkspaceNode != nil {
				ui.Text("全局安装 npm 包请另选前缀（如 npm install -g --prefix），以免写入受管目录。").Style(basenova.CardDescStyle)
			}
			description := "将移除当前工作区中由 Devbox 管理的安装。"
			if primaryMeta.preservesDirOnUninstall {
				description = "将卸载当前工作区中的安装，旧目录会保留，位置见任务输出。"
			}
			if primaryMeta.showsPathDir && result.Status == "available" && result.Path != "" {
				pathDir := filepath.Dir(result.Path)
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
					basenova.Button(updateLabel, basenova.SizeSM, variant).Disabled(card.actionDisabled).OnClick(func() {
						run(primaryChannel, "update")
					})
				}
				basenova.Button("卸载", basenova.SizeSM, basenova.VariantDestructive).Disabled(card.actionDisabled).OnClick(func() {
					card.askConfirm("卸载 "+card.tool.name, description, "卸载", true, func() {
						run(primaryChannel, "uninstall")
					})
				})
			})
		}
	})
}
