package desktop

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"devbox/internal/devtools"
	"devbox/internal/shellenv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func developmentTools(service *devtools.Service, shell *shellenv.Service, project *ui.Signal[string], openDir func(string), contentWidth func() float32, toolChanges *ui.Signal[*devtools.ToolEntriesChange]) {
	options, _, loading, _ := pageRead(func(context.Context, bool) (toolOptions, error) {
		return toolOptions{service.GetToolInstallOptions(), service.GetScopedToolInstallOptions()}, nil
	})
	ui.Show(loading, func() { ui.Text("正在读取开发工具目录…").Role(ui.RoleStatus).Style(cardDescStyle) })
	ui.Dynamic(func() {
		if catalog := options.Get(); catalog != nil {
			toolCards(service, shell, project.Get(), openDir, contentWidth, *catalog, toolChanges)
		}
	})
}

type toolOptions struct {
	global, scoped []devtools.ToolInstallOption
}

func (o toolOptions) forTool(tool devtools.InstallTool, project string) (string, []devtools.InstallChannel) {
	var channels []devtools.InstallChannel
	for _, option := range o.scoped {
		if project != "" && option.Tool == tool {
			channels = append(channels, option.Channel)
		}
	}
	if len(channels) > 0 || project != "" && tool == "python" {
		return project, channels
	}
	for _, option := range o.global {
		if option.Tool == tool {
			channels = append(channels, option.Channel)
		}
	}
	return "", channels
}

func groupCardColumns(groupWidth float32, visibleCount int) int {
	cols := max(1, min(4, int((groupWidth+16)/256)))
	return min(cols, max(1, visibleCount))
}

func toolCards(service *devtools.Service, shell *shellenv.Service, project string, openDir func(string), contentWidth func() float32, catalog toolOptions, toolChanges *ui.Signal[*devtools.ToolEntriesChange]) {
	refreshAll := ui.NewSignal(0)
	availability := ui.NewSignalFunc(map[devtools.InstallTool]bool{}, maps.Equal)
	related := make(map[devtools.InstallTool]func())
	pathChanges := ui.NewSignal(pathChange{})
	seen := toolChanges.Peek()
	ui.Watch(toolChanges.Get, func(change, _ *devtools.ToolEntriesChange) {
		if change == seen {
			return
		}
		seen = change
		scope, _ := catalog.forTool(change.Tool, project)
		if reload := related[change.Tool]; reload != nil && scope == change.Project {
			reload()
		}
		if change.Tool == "uv" && project != "" && change.Project == project {
			if reload := related["python"]; reload != nil {
				reload()
			}
		}
	})

	var totalTools int
	var pairedGroups, stackedGroups []toolGroup
	for _, group := range toolGroups {
		var visible []toolDefinition
		for _, tool := range group.tools {
			if tool.visible() {
				visible = append(visible, tool)
			}
		}
		if len(visible) == 0 {
			continue
		}
		totalTools += len(visible)
		g := toolGroup{title: group.title, paired: group.paired, tools: visible}
		if g.paired {
			pairedGroups = append(pairedGroups, g)
		} else {
			stackedGroups = append(stackedGroups, g)
		}
	}

	renderGroup := func(group toolGroup, widthFn func() float32) {
		ui.Column().Style(style.Gap(10), style.Align(style.Stretch), style.MinWidth(0)).Children(func() {
			ui.Text(group.title).Style(sectionTitleStyle)
			ui.Box().Style(gridColumns(func() int {
				return groupCardColumns(widthFn(), len(group.tools))
			}), style.Gap(16), style.Align(style.Stretch)).Children(func() {
				for _, tool := range group.tools {
					scope, channels := catalog.forTool(tool.id, project)
					toolCard(service, shell, tool, scope, channels, project == "", refreshAll, availability, related, pathChanges)
				}
			})
		})
	}

	ui.Column().Style(style.Gap(20), style.Align(style.Stretch)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Wrap(true), style.Gap(8)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(8), style.MinWidth(0), style.Grow(1), style.Wrap(true)).Children(func() {
				ui.Text(func() string {
					ready := 0
					for _, available := range availability.Get() {
						if available {
							ready++
						}
					}
					return fmt.Sprintf("已就绪 %d / %d 项工具", ready, totalTools)
				}).Role(ui.RoleStatus).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted), tabularStyle, style.NoShrink(true))
				if project != "" {
					ui.Box().Style(style.Width(1), style.Height(14), style.Background(style.Palette.Border), style.NoShrink(true))
					ui.Row().Style(style.Align(style.Center), style.Gap(6), style.MinWidth(0), style.Shrink(1)).Children(func() {
						ui.Icon(folderIcon).AccessHidden(true).Style(style.Width(14), style.Height(14), style.NoShrink(true), style.TextColor(style.Palette.TextMuted))
						truncatedPath(project, true)
						if openDir != nil {
							ui.ButtonBase().Label("在文件管理器中打开工作区").Tooltip("在文件管理器中打开").
								Style(iconBox24, btnGhost).OnClick(func() { openDir(project) }).Children(func() {
								ui.Icon(folderOpenIcon).AccessHidden(true).Style(style.Width(13), style.Height(13), style.TextColor(style.Palette.TextMuted))
							})
						}
					})
				}
			})
			ui.ButtonBase().Label("全部刷新").Style(btnSm, btnOutline).
				OnClick(func() { refreshAll.Update(func(n int) int { return n + 1 }) }).Children(func() {
				ui.Icon(refreshIcon).AccessHidden(true).Style(style.Width(13), style.Height(13))
				ui.Text("全部刷新").Style(style.SingleLine(true))
			})
		})

		if len(pairedGroups) > 0 {
			pairWide := func() bool { return len(pairedGroups) > 1 && contentWidth() >= 640 }
			ui.Box().Style(gridColumns(func() int {
				if pairWide() {
					return 2
				}
				return 1
			}), style.Gap(20), style.Align(style.Start)).Children(func() {
				for _, group := range pairedGroups {
					renderGroup(group, func() float32 {
						w := contentWidth()
						if pairWide() {
							return (w - 20) / 2
						}
						return w
					})
				}
			})
		}
		for _, group := range stackedGroups {
			renderGroup(group, contentWidth)
		}
	})
}

func toolCard(service *devtools.Service, shell *shellenv.Service, tool toolDefinition, project string, channels []devtools.InstallChannel, globalView bool, refreshAll *ui.Signal[int], availability *ui.Signal[map[devtools.InstallTool]bool], related map[devtools.InstallTool]func(), pathChanges *ui.Signal[pathChange]) {
	window := ui.Current()
	lifetime, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	detection, failure, busy, reload := pageRead(func(ctx context.Context, force bool) ([]devtools.ToolDetection, error) {
		return service.DetectScopedTool(ctx, tool.id, project, force)
	})
	var nodeMajor, pythonVersion *ui.Signal[string]
	if tool.id == "node" && project != "" {
		nodeMajor = workspaceNodeSelection(detection)
	}
	if tool.id == "python" && project != "" {
		pythonVersion = workspacePythonSelection(detection)
	}
	bundled := project != "" && tool.id == "npm"
	refresh := func() { reload(!bundled) }
	related[tool.id] = func() { reload(false) }
	refreshRevision := refreshAll.Peek()
	ui.Watch(refreshAll.Get, func(revision, _ int) {
		if revision != refreshRevision && !bundled {
			refresh()
		}
	})
	checkRelated := func(id devtools.InstallTool) {
		if check := related[id]; check != nil {
			check()
		}
	}
	ui.Watch(detection.Get, func(results, _ *[]devtools.ToolDetection) {
		if results == nil {
			return
		}
		available := slices.ContainsFunc(*results, func(result devtools.ToolDetection) bool { return result.Status == "available" })
		if available != availability.Peek()[tool.id] {
			next := maps.Clone(availability.Peek())
			next[tool.id] = available
			availability.Set(next)
		}
		if project != "" && tool.id == "node" {
			checkRelated("npm")
		}
	})
	task := ui.NewSignal(service.GetScopedToolInstall(tool.id, project))
	active := func() bool { return taskActive(task.Get()) }
	submitting := ui.NewSignal(false)
	stopPoll := func() {}
	if !bundled {
		ui.OnCleanup(func() { stopPoll() })
		ui.Watch(task.Get, func(current, previous *devtools.ToolInstallTask) {
			stopPoll()
			if taskActive(current) {
				stopPoll = window.After(750*time.Millisecond, func() {
					task.Set(service.GetScopedToolInstall(tool.id, project))
				})
			} else if taskActive(previous) {
				reload(false)
				switch tool.id {
				case "uv":
					if project != "" {
						checkRelated("python")
					}
				case "node":
					checkRelated("npm")
				case "npm":
					checkRelated("node")
				}
			}
		})
	}
	disabled := func() bool { return busy() || failure.Get() != "" || submitting.Get() || active() }
	start := func(action func(context.Context) (devtools.ToolInstallTask, error)) {
		if disabled() {
			return
		}
		submitting.Set(true)
		go func() {
			next, err := action(lifetime)
			window.Post(func() {
				if lifetime.Err() != nil {
					return
				}
				submitting.Set(false)
				if err != nil {
					window.Toast(err.Error())
					reload(false)
					return
				}
				task.Set(&next)
			})
		}()
	}

	openManage := ui.NewSignal(false)
	openResults := ui.NewSignal(false)
	confirm := ui.NewSignal[*pendingConfirm](nil)
	askConfirm := func(title, description, actionLabel string, submit func()) {
		confirm.Set(&pendingConfirm{title: title, description: description, actionLabel: actionLabel, submit: submit})
	}

	// Single top-level confirmation dialog outside detection DynamicOn so background re-detection never dismisses it.
	ui.DynamicOn(confirm.Get, func(pending *pendingConfirm) {
		if pending == nil {
			return
		}
		open := ui.NewSignal(true)
		ui.Watch(open.Get, func(now, _ bool) {
			if !now && confirm.Peek() == pending {
				confirm.Set(nil)
			}
		})
		ui.AlertDialog(open, pending.title, pending.description,
			ui.AlertButton{Label: "取消"},
			ui.AlertButton{Label: pending.actionLabel, Destructive: true, OnClick: func() {
				if !disabled() {
					pending.submit()
				}
			}},
		)
	})
	toolResultsDialog(openResults, tool, project != "", detection)
	if !bundled {
		toolManageDialog(openManage, service, tool, project, channels, globalView, detection, availability, nodeMajor, pythonVersion, task, submitting, disabled, start, askConfirm)
	}

	ui.Column().Style(cardShellStyle, style.MinWidth(0)).Children(func() {
		ui.Column().Style(cardBodyStyle, style.Grow(1), style.Gap(10)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(8), style.MinWidth(0)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(6), style.Grow(1), style.MinWidth(0)).
					Tooltip(func() string {
						tip := tool.description
						if found := detection.Get(); found != nil && len(*found) > 0 {
							primary := primaryDetection(*found)
							if label := toolStatusLabels[primary.Status]; label != "" {
								tip += "\n" + label
							}
							if primary.Version != "" {
								tip += " · " + primary.Version
							}
						}
						return tip
					}).Children(func() {
					ui.Box().AccessHidden(true).Style(
						style.Width(8), style.Height(8), style.Radius(999), style.NoShrink(true),
						style.Dynamic(func() style.Attr {
							if found := detection.Get(); found != nil && len(*found) > 0 {
								return style.Background(toolStatusColor(primaryDetection(*found).Status, project != ""))
							}
							return style.Background(statusMuted)
						}),
					)
					ui.Text(func() string {
						if found := detection.Get(); found != nil && len(*found) > 0 {
							primary := primaryDetection(*found)
							if primary.Status == "available" || primary.Status == "execution_blocked" {
								if v := shortVersion(primary.Version); v != "" {
									return tool.name + " " + v
								}
							}
						}
						return tool.name
					}).Style(style.FontSize(14), style.FontWeight(style.Medium), style.SingleLine(true), style.MinWidth(0), style.Shrink(1),
						style.Dynamic(func() style.Attr {
							if found := detection.Get(); found != nil && len(*found) > 0 {
								if primaryDetection(*found).Status == "not_found" {
									return style.TextColor(style.Palette.TextMuted)
								}
							}
							return style.TextColor(style.Palette.Text)
						}),
					)
					if !globalView && project == "" {
						outlineBadge("全局")
					}
				})
				ui.Row().Style(style.Align(style.Center), style.Gap(4), style.NoShrink(true)).Children(func() {
					ui.Show(func() bool {
						found := detection.Get()
						return found != nil && len(*found) > 1
					}, func() {
						count := func() string {
							if found := detection.Get(); found != nil {
								return fmt.Sprintf("%d", len(*found))
							}
							return ""
						}
						ui.ButtonBase().Label(func() string { return fmt.Sprintf("查看全部 %s 条检测结果", count()) }).
							Tooltip(func() string { return fmt.Sprintf("查看全部 %s 条检测结果", count()) }).
							Style(iconBox28, btnSecondary).OnClick(func() { openResults.Set(true) }).Children(func() {
							ui.Text(count).Style(style.FontSize(12), style.FontWeight(style.Medium), tabularStyle)
						})
					})
					if bundled {
						ui.Box().Tooltip("随工作区 Node.js 一并管理").Style(style.Width(28), style.Height(28), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
							ui.Icon(infoIcon).AccessHidden(true).Style(style.Width(14), style.Height(14), style.TextColor(style.Palette.TextMuted))
						})
					} else {
						type actionButtonKind struct {
							mode    uint8
							helpURL string
						}
						buttonKind := func() actionButtonKind {
							found := detection.Get()
							hasTask := task.Get() != nil
							var results []devtools.ToolDetection
							if found != nil {
								results = *found
							}
							if project == "" {
								if !hasTask {
									if helpURL := pureDocHelp(tool.id, channels, results); helpURL != "" {
										return actionButtonKind{mode: 1, helpURL: helpURL}
									}
									if !hasGlobalAction(tool.id, channels, results) {
										return actionButtonKind{}
									}
								}
								return actionButtonKind{mode: 2}
							}
							if len(results) == 0 && !hasTask {
								return actionButtonKind{}
							}
							return actionButtonKind{mode: 2}
						}
						ui.DynamicOn(buttonKind, func(kind actionButtonKind) {
							switch kind.mode {
							case 1:
								ui.ButtonBase().Label("查看"+tool.name+"安装说明").Tooltip("查看安装说明").
									Style(iconBox28, btnOutline).OnClick(func() { openHelpURL(window, kind.helpURL) }).Children(func() {
									ui.Icon(externalLinkIcon).AccessHidden(true).Style(style.Width(14), style.Height(14))
								})
							case 2:
								manageVisual := func() (*ui.SVG, style.Color, string) {
									currentTask := task.Get()
									if submitting.Get() || taskActive(currentTask) {
										return downloadIcon, style.Palette.Text, "查看 " + tool.name + " 任务进度"
									}
									if currentTask != nil && currentTask.Status == "failed" {
										return alertCircleIcon, style.Palette.Danger, "上次任务失败，点击查看日志"
									}
									if found := detection.Get(); found != nil && len(*found) > 0 {
										primary := primaryDetection(*found)
										switch {
										case primary.Status == "available" || primary.Status == "execution_blocked" || primary.WorkspacePython != nil:
											return settingsIcon, style.Palette.Text, "管理 " + tool.name
										case project != "" && (primary.Status == "failed" || primary.Status == "project_unavailable"):
											return alertCircleIcon, style.Palette.Danger, "查看 " + tool.name + " 详情"
										case project != "" && primary.Status == "unverified" && (tool.id == "node" || tool.id == "pnpm" || tool.id == "git"):
											return infoIcon, style.Palette.TextMuted, "查看 " + tool.name + " 详情"
										case project == "" && tool.id == "npm" && !availability.Get()["node"]:
											return infoIcon, style.Palette.TextMuted, "随 Node.js 一并安装"
										}
									}
									return downloadIcon, style.Palette.Text, "安装或管理 " + tool.name
								}
								tip := func() string {
									_, _, text := manageVisual()
									return text
								}
								running := func() bool { return submitting.Get() || taskActive(task.Get()) }
								ui.ButtonBase().Label(tip).Tooltip(tip).Style(iconBox28, btnOutline).
									OnClick(func() { openManage.Set(true) }).Children(func() {
									ui.Show(running, func() {
										ui.Spinner().AccessHidden(true).Style(style.Width(14), style.Height(14))
									}, func() {
										ui.Icon(func() *ui.SVG {
											icon, _, _ := manageVisual()
											return icon
										}).AccessHidden(true).Style(style.Width(14), style.Height(14), style.Dynamic(func() style.Attr {
											_, color, _ := manageVisual()
											return style.TextColor(color)
										}))
									})
								})
							}
						})
					}
					refreshButton("刷新"+tool.name, func() bool { return busy() || submitting.Get() || active() && !bundled }, refresh, btnOutline)
				})
			})
			readFeedback("检测结果", failure, busy, func() bool { return detection.Get() != nil }, refresh)
			ui.DynamicOn(detection.Get, func(found *[]devtools.ToolDetection) {
				if found == nil || len(*found) == 0 {
					return
				}
				showCompactToolResult(primaryDetection(*found))
			})
			if !bundled {
				ui.Show(func() bool { return taskActive(task.Get()) }, func() {
					ui.Column().Style(style.Gap(4), style.Align(style.Stretch)).Children(func() {
						ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
							ui.Text(func() string {
								if current := task.Get(); current != nil {
									return current.Message
								}
								return ""
							}).Role(ui.RoleStatus).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Grow(1), style.MinWidth(0))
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
						ui.ProgressBar(func() float64 { return taskProgressValue(task.Get()) }).
							Style(style.Height(4), style.Radius(999), style.Background(navHighlight), style.TextColor(style.Palette.Accent))
					})
				})
				ui.Show(func() bool {
					current := task.Get()
					return current != nil && current.Status == "failed" && !openManage.Get()
				}, func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
						ui.Icon(alertCircleIcon).AccessHidden(true).Style(style.Width(13), style.Height(13), style.NoShrink(true), style.TextColor(style.Palette.Danger))
						ui.Text(func() string {
							if current := task.Get(); current != nil && current.Message != "" {
								return current.Message
							}
							return "任务执行失败"
						}).Style(style.FontSize(12), style.TextColor(style.Palette.Danger), style.SingleLine(true), style.Grow(1), style.MinWidth(0))
						actionButton("查看日志", btnXs, btnGhost).OnClick(func() { openManage.Set(true) })
					})
				})
			}
		})
		if !bundled && project == "" {
			ui.DynamicOn(func() string {
				if found := detection.Get(); found != nil {
					return toolPathDir(*found)
				}
				return ""
			}, func(dir string) {
				if dir != "" {
					toolPathPanel(shell, dir, pathChanges)
				}
			})
		}
	})
}

func taskActive(task *devtools.ToolInstallTask) bool {
	return task != nil && (task.Status == "running" || task.Status == "canceling")
}
