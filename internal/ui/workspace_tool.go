package desktop

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"devbox/internal/devtools"
	"devbox/internal/shellenv"
	"devbox/internal/ui/basenova"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func developmentTools(windowLifetime context.Context, service *devtools.Service, shell *shellenv.Service, project *ui.Signal[string], openDir func(string), contentWidth func() float32, toolChanges *ui.Signal[*devtools.ToolEntriesChange]) {
	catalog := toolOptions{service.GetToolInstallOptions(), service.GetScopedToolInstallOptions()}
	ui.DynamicOn(project.Get, func(activeProject string) {
		toolCards(windowLifetime, service, shell, activeProject, openDir, contentWidth, catalog, toolChanges)
	})
}

type toolOptions struct {
	global, scoped []devtools.ToolInstallOption
}

func (o toolOptions) forTool(tool toolDefinition, project string) (string, []devtools.InstallChannel) {
	var channels []devtools.InstallChannel
	for _, option := range o.scoped {
		if project != "" && option.Tool == tool.id {
			channels = append(channels, option.Channel)
		}
	}
	if len(channels) > 0 || (project != "" && tool.scopedStandalone) {
		return project, channels
	}
	for _, option := range o.global {
		if option.Tool == tool.id {
			channels = append(channels, option.Channel)
		}
	}
	return "", channels
}

func groupCardColumns(groupWidth float32, visibleCount int) int {
	cols := max(1, min(4, int((groupWidth+16)/300)))
	return min(cols, max(1, visibleCount))
}

func toolCards(windowLifetime context.Context, service *devtools.Service, shell *shellenv.Service, project string, openDir func(string), contentWidth func() float32, catalog toolOptions, toolChanges *ui.Signal[*devtools.ToolEntriesChange]) {
	refreshAll := ui.NewSignal(0)
	availability := ui.NewSignalFunc(map[devtools.InstallTool]bool{}, maps.Equal)
	checking := ui.NewSignalFunc(map[devtools.InstallTool]bool{}, maps.Equal)
	related := make(map[devtools.InstallTool]func())
	pathChanges := ui.NewSignal(pathChange{})
	defsByID := make(map[devtools.InstallTool]toolDefinition)
	var totalTools int
	var pairedGroups, stackedGroups []toolGroup
	for _, group := range toolGroups {
		var visible []toolDefinition
		for _, tool := range group.tools {
			if tool.visible() {
				visible = append(visible, tool)
				defsByID[tool.id] = tool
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

	seen := toolChanges.Peek()
	ui.Watch(toolChanges.Get, func(change, _ *devtools.ToolEntriesChange) {
		if change == nil || change == seen {
			return
		}
		seen = change
		def, ok := defsByID[change.Tool]
		if !ok {
			return
		}
		scope, _ := catalog.forTool(def, project)
		if reload := related[change.Tool]; reload != nil && scope == change.Project {
			reload()
		}
		if project != "" && change.Project == project {
			for _, rel := range def.scopedRelatedChanges {
				if reload := related[rel]; reload != nil {
					reload()
				}
			}
		}
	})

	anyChecking := func() bool {
		for _, busy := range checking.Get() {
			if busy {
				return true
			}
		}
		return false
	}

	renderGroup := func(group toolGroup, widthFn func() float32) {
		ui.Column().Style(style.Gap(10), style.Align(style.Stretch), style.MinWidth(0)).Children(func() {
			ui.Text(group.title).Style(basenova.SectionTitleStyle)
			basenova.Grid(func() int {
				return groupCardColumns(widthFn(), len(group.tools))
			}, 16, style.Stretch, func() {
				for _, tool := range group.tools {
					scope, channels := catalog.forTool(tool, project)
					renderToolCard(windowLifetime, service, shell, tool, scope, channels, project == "", refreshAll, availability, checking, related, pathChanges)
				}
			})
		})
	}

	ui.Column().Style(style.Gap(20), style.Align(style.Stretch)).Children(func() {
		ui.Column().Style(style.Gap(8), style.Align(style.Stretch)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Wrap(true), style.Gap(8)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(8), style.MinWidth(0), style.Grow(1), style.Wrap(true)).Children(func() {
					ui.Text(func() string {
						ready := 0
						for _, available := range availability.Get() {
							if available {
								ready++
							}
						}
						if anyChecking() {
							if ready > 0 {
								return fmt.Sprintf("正在检测…（已就绪 %d / %d）", ready, totalTools)
							}
							return fmt.Sprintf("正在检测 %d 项工具…", totalTools)
						}
						return fmt.Sprintf("已就绪 %d / %d 项工具", ready, totalTools)
					}).Role(ui.RoleStatus).Style(basenova.CardDescStyle, basenova.TabularStyle, style.NoShrink(true))
					if project != "" {
						ui.Show(func() bool { return contentWidth() >= 560 }, func() {
							basenova.VDivider(14)
						})
						ui.Row().Style(style.Align(style.Center), style.Gap(6), style.MinWidth(0), style.Shrink(1)).Children(func() {
							ui.Icon(folderIcon).AccessHidden(true).Style(style.Width(14), style.Height(14), style.NoShrink(true), style.TextColor(style.Palette.TextMuted))
							basenova.TruncatedPath(project, true)
							if openDir != nil {
								basenova.IconButton("在文件管理器中打开工作区", "在文件管理器中打开", folderOpenIcon, basenova.SizeXS, basenova.VariantGhost).
									Style(style.TextColor(style.Palette.TextMuted)).
									OnClick(func() { openDir(project) })
							}
						})
					}
				})
				refreshLabel := func() string {
					if anyChecking() {
						return "检测中…"
					}
					return "全部刷新"
				}
				ui.ButtonBase().Label(refreshLabel).Disabled(anyChecking).BaseStyle(basenova.ButtonStyle(basenova.SizeSM, basenova.VariantOutline)).
					OnClick(func() {
						refreshAll.Update(func(n int) int { return n + 1 })
					}).Children(func() {
					ui.Show(anyChecking, func() {
						ui.Spinner().AccessHidden(true).Style(style.Width(13), style.Height(13))
					}, func() {
						ui.Icon(basenova.IconRefresh).AccessHidden(true).Style(style.Width(13), style.Height(13))
					})
					ui.Text(refreshLabel).Style(style.SingleLine(true))
				})
			})
		})

		if len(pairedGroups) > 0 {
			pairWide := func() bool { return len(pairedGroups) > 1 && contentWidth() >= 640 }
			basenova.Grid(func() int {
				if pairWide() {
					return 2
				}
				return 1
			}, 20, style.Stretch, func() {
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

type toolCardState struct {
	window            *ui.Context
	windowLifetime    context.Context
	lifetime          context.Context
	service           *devtools.Service
	tool              toolDefinition
	project           string
	channels          []devtools.InstallChannel
	globalView        bool
	bundled           bool
	detection         *ui.Signal[*[]devtools.ToolDetection]
	failure           *ui.Signal[string]
	busy              func() bool
	reload            func(bool)
	availability      *ui.Signal[map[devtools.InstallTool]bool]
	task              *ui.Signal[*devtools.ToolInstallTask]
	submitting        *ui.Signal[bool]
	confirmedRevision *ui.Signal[int]
	syncNextRevision  bool
	openManage        *ui.Signal[bool]
	openResults       *ui.Signal[bool]
	confirmOpen       *ui.Signal[bool]
	confirm           *ui.Signal[*pendingConfirm]
}

func (c *toolCardState) active() bool { return taskActive(c.task.Get()) }

func (c *toolCardState) refresh() { c.reload(true) }

func (c *toolCardState) retryDisabled() bool {
	return c.busy() || c.submitting.Get() || c.active()
}

func (c *toolCardState) baseDisabled() bool {
	return c.retryDisabled() || c.failure.Get() != ""
}

func (c *toolCardState) snapshotRevision() int {
	if found := c.detection.Peek(); found != nil && len(*found) > 0 {
		return primaryDetection(*found).ProjectRevision
	}
	return 0
}

func (c *toolCardState) isStaleRevision() bool {
	if c.project == "" || !c.openManage.Get() {
		return false
	}
	rev := c.confirmedRevision.Get()
	if rev == 0 {
		return false
	}
	found := c.detection.Get()
	if found == nil || len(*found) == 0 {
		return false
	}
	latest := primaryDetection(*found).ProjectRevision
	return latest != 0 && latest != rev && !c.active()
}

func (c *toolCardState) actionDisabled() bool {
	return c.baseDisabled() || c.isStaleRevision()
}

func (c *toolCardState) reconfirm() {
	c.syncNextRevision = true
	c.confirmedRevision.Set(c.snapshotRevision())
	c.refresh()
}

func (c *toolCardState) askConfirm(title, description, actionLabel string, destructive bool, submit func()) {
	c.confirm.Set(&pendingConfirm{
		title:       title,
		description: description,
		actionLabel: actionLabel,
		destructive: destructive,
		submit:      submit,
	})
	c.confirmOpen.Set(true)
}

func (c *toolCardState) start(action func(context.Context) (devtools.ToolInstallTask, error)) {
	if c.actionDisabled() {
		return
	}
	c.submitting.Set(true)
	go func() {
		next, err := action(c.windowLifetime)
		c.window.Post(func() {
			if c.windowLifetime.Err() != nil {
				return
			}
			if c.lifetime.Err() != nil {
				if err != nil && !errors.Is(err, context.Canceled) {
					toastError(c.window, err.Error())
				}
				return
			}
			c.submitting.Set(false)
			if err != nil {
				toastError(c.window, err.Error())
				c.reload(false)
				return
			}
			c.task.Set(&next)
		})
	}()
}

func renderToolCard(windowLifetime context.Context, service *devtools.Service, shell *shellenv.Service, tool toolDefinition, project string, channels []devtools.InstallChannel, globalView bool, refreshAll *ui.Signal[int], availability, checking *ui.Signal[map[devtools.InstallTool]bool], related map[devtools.InstallTool]func(), pathChanges *ui.Signal[pathChange]) {
	window := ui.Current()
	lifetime, cancel := context.WithCancel(windowLifetime)
	ui.OnCleanup(cancel)
	detection, failure, busy, reload := pageRead(func(ctx context.Context, force bool) ([]devtools.ToolDetection, error) {
		return service.DetectScopedTool(ctx, tool.id, project, force)
	}, detectionsEqual)
	bundled := tool.isBundledInWorkspace(project)
	var initialTask *devtools.ToolInstallTask
	if !bundled {
		initialTask = service.GetScopedToolInstall(tool.id, project)
	}
	card := &toolCardState{
		window:            window,
		windowLifetime:    windowLifetime,
		lifetime:          lifetime,
		service:           service,
		tool:              tool,
		project:           project,
		channels:          channels,
		globalView:        globalView,
		bundled:           bundled,
		detection:         detection,
		failure:           failure,
		busy:              busy,
		reload:            reload,
		availability:      availability,
		task:              ui.NewSignalFunc(initialTask, taskEqual),
		submitting:        ui.NewSignal(false),
		confirmedRevision: ui.NewSignal(0),
		openManage:        ui.NewSignal(false),
		openResults:       ui.NewSignal(false),
		confirmOpen:       ui.NewSignal(false),
		confirm:           ui.NewSignal[*pendingConfirm](nil),
	}

	ui.Watch(busy, func(isBusy, wasBusy bool) {
		if isBusy != checking.Peek()[tool.id] {
			next := maps.Clone(checking.Peek())
			next[tool.id] = isBusy
			checking.Set(next)
		}
		if wasBusy && !isBusy && card.syncNextRevision {
			card.syncNextRevision = false
			if failure.Peek() == "" {
				card.confirmedRevision.Set(card.snapshotRevision())
			}
		}
	})
	related[tool.id] = func() { reload(false) }
	refreshRevision := refreshAll.Peek()
	ui.Watch(refreshAll.Get, func(revision, _ int) {
		if revision != refreshRevision {
			refreshRevision = revision
			if card.submitting.Peek() || taskActive(card.task.Peek()) {
				return
			}
			card.refresh()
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
		if len(*results) > 0 && card.openManage.Peek() && card.confirmedRevision.Peek() == 0 {
			card.confirmedRevision.Set(primaryDetection(*results).ProjectRevision)
		}
	})
	ui.Watch(card.openManage.Get, func(isOpen, _ bool) {
		if isOpen {
			card.syncNextRevision = false
			card.confirmedRevision.Set(card.snapshotRevision())
		}
	})

	stopPoll := func() {}
	if !bundled {
		var schedulePoll func()
		schedulePoll = func() {
			stopPoll()
			stopPoll = window.After(750*time.Millisecond, func() {
				next := service.GetScopedToolInstall(tool.id, project)
				card.task.Set(next)
				if taskActive(next) {
					schedulePoll()
				}
			})
		}
		ui.OnCleanup(func() { stopPoll() })
		ui.Watch(card.task.Get, func(current, previous *devtools.ToolInstallTask) {
			stopPoll()
			if taskActive(current) {
				schedulePoll()
			} else if taskActive(previous) {
				card.syncNextRevision = true
				reload(false)
				for _, rel := range tool.relatedOnTaskDone {
					if project == "" && slices.Contains(tool.scopedRelatedChanges, rel) {
						continue
					}
					checkRelated(rel)
				}
			}
		})
	}

	// Single top-level confirmation dialog mounted outside detection DynamicOn so Exit transitions complete cleanly.
	basenova.ConfirmDialog(
		card.confirmOpen,
		func() string {
			if p := card.confirm.Get(); p != nil {
				return p.title
			}
			return ""
		},
		func() string {
			if p := card.confirm.Get(); p != nil {
				return p.description
			}
			return ""
		},
		"取消",
		func() string {
			if p := card.confirm.Get(); p != nil {
				return p.actionLabel
			}
			return ""
		},
		func() bool {
			if p := card.confirm.Get(); p != nil {
				return p.destructive
			}
			return true
		},
		func() {
			pending := card.confirm.Peek()
			if pending == nil || pending.submit == nil {
				return
			}
			if card.actionDisabled() {
				toastError(window, "当前状态已变化或任务进行中，请确认最新状态后再试。")
				return
			}
			pending.submit()
		},
	)
	toolResultsDialog(card.openResults, tool, project != "", detection)
	if !bundled {
		toolManageDialog(card)
	}

	statusSummary := func() string {
		var lines []string
		if found := detection.Get(); found != nil && len(*found) > 0 {
			primary := primaryDetection(*found)
			statusLabel := toolStatusLabel(primary.Status)
			if primary.Status == "available" {
				if project != "" {
					statusLabel = "工作目录已安装"
				} else {
					statusLabel = "本机全局已安装"
				}
			}
			if statusLabel != "" {
				lines = append(lines, statusLabel)
			}
			if tool.description != "" {
				lines = append(lines, tool.description)
			}
			if primary.Version != "" {
				lines = append(lines, primary.Version)
			}
		} else if tool.description != "" {
			lines = append(lines, tool.description)
		}
		return strings.Join(lines, "\n")
	}

	basenova.Card(func() {
		basenova.CardBody(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(8), style.MinWidth(0)).Children(func() {
				ui.Row().Focusable().Label(tool.name).
					Style(style.Align(style.Center), style.Gap(6), style.MinWidth(0), style.Shrink(1), style.Radius(4)).
					Tooltip(statusSummary).Children(func() {
					basenova.StatusDot(func() style.Color {
						if found := detection.Get(); found != nil && len(*found) > 0 {
							return toolStatusColor(primaryDetection(*found).Status, project != "")
						}
						return basenova.StatusMuted
					})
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
					}).Style(basenova.SubTitleStyle, style.SingleLine(true), style.MinWidth(0), style.Shrink(1),
						style.Dynamic(func() style.Attr {
							if found := detection.Get(); found != nil && len(*found) > 0 {
								if primaryDetection(*found).Status != "available" {
									return style.TextColor(style.Palette.TextMuted)
								}
							}
							return style.TextColor(style.Palette.Text)
						}),
					)
					if !globalView && project == "" {
						basenova.Badge("全局")
					}
				})
				ui.Spacer()
				ui.Show(func() bool {
					if found := detection.Get(); found != nil && len(*found) > 0 {
						return primaryDetection(*found).Status != "unsupported"
					}
					return true
				}, func() {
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
								BaseStyle(basenova.IconButtonStyle(basenova.SizeSM, basenova.VariantSecondary)).
								OnClick(func() { card.openResults.Set(true) }).Children(func() {
								ui.Text(count).Style(basenova.CaptionStyle, style.FontWeight(style.Medium), style.TextColor(style.Palette.Text), basenova.TabularStyle)
							})
						})
						if bundled {
							basenova.IconHint("随工作区 Node.js 一并管理", "随工作区 Node.js 一并管理", infoIcon)
						} else {
							renderManageButton(card)
						}
						basenova.RefreshButton(
							"刷新"+tool.name,
							busy,
							func() bool { return card.submitting.Get() || (card.active() && !bundled) },
							card.refresh,
							basenova.VariantOutline,
						)
					})
				})
			})
			readFeedback("检测结果", failure, busy, func() bool { return detection.Get() != nil }, card.refresh)
			ui.DynamicOn(detection.Get, func(found *[]devtools.ToolDetection) {
				if found == nil || len(*found) == 0 {
					return
				}
				showCompactToolResult(primaryDetection(*found))
			})
			if !bundled {
				ui.Show(card.active, func() {
					ui.Column().Style(style.Gap(4), style.Align(style.Stretch)).Children(func() {
						ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
							ui.Text(func() string {
								if current := card.task.Get(); current != nil && current.Message != "" {
									return current.Message
								}
								return "正在执行任务…"
							}).Style(basenova.CaptionStyle, style.SingleLine(true), style.Grow(1), style.MinWidth(0))
							ui.Show(func() bool {
								current := card.task.Get()
								return current != nil && current.DownloadPercent != nil
							}, func() {
								ui.Text(func() string {
									if current := card.task.Get(); current != nil && current.DownloadPercent != nil {
										return fmt.Sprintf("%d%%", *current.DownloadPercent)
									}
									return ""
								}).Style(basenova.CaptionStyle, basenova.TabularStyle, style.NoShrink(true))
							})
						})
						basenova.ProgressBar(func() float64 { return taskProgressValue(card.task.Get()) })
					})
				})
			}
		}).Style(style.Grow(1), style.Gap(10))
		if !bundled && project == "" {
			ui.DynamicOn(func() string {
				if found := detection.Get(); found != nil {
					return toolPathDir(*found)
				}
				return ""
			}, func(dir string) {
				if dir != "" {
					toolPathPanel(windowLifetime, shell, dir, refreshAll, pathChanges)
				}
			})
		}
	}).Style(style.MinWidth(0))
}

type manageButtonVisual struct {
	icon  *ui.SVG
	color style.Color
	tip   string
}

func renderManageButton(card *toolCardState) {
	type actionButtonKind struct {
		mode    uint8
		helpURL string
	}
	buttonKind := func() actionButtonKind {
		found := card.detection.Get()
		hasTask := card.task.Get() != nil
		var results []devtools.ToolDetection
		if found != nil {
			results = *found
		}
		if card.project == "" {
			if !hasTask {
				if helpURL := pureDocHelp(card.tool.id, card.channels, results); helpURL != "" {
					return actionButtonKind{mode: 1, helpURL: helpURL}
				}
				if !hasGlobalAction(card.tool.id, card.channels, results) {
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
			basenova.IconButton("查看"+card.tool.name+"安装说明", "查看安装说明", externalLinkIcon, basenova.SizeSM, basenova.VariantOutline).
				OnClick(func() { openHelpURL(card.window, kind.helpURL) })
		case 2:
			visual := ui.NewMemo(func() manageButtonVisual {
				currentTask := card.task.Get()
				if card.submitting.Get() || taskActive(currentTask) {
					return manageButtonVisual{downloadIcon, style.Palette.Text, "查看 " + card.tool.name + " 任务进度"}
				}
				switch taskOutcomeOf(currentTask) {
				case taskOutcomeError:
					return manageButtonVisual{basenova.IconAlertCircle, style.Palette.Danger, "上次任务失败，点击查看日志"}
				case taskOutcomeWarning:
					return manageButtonVisual{basenova.IconAlertTriangle, style.Palette.Warning, "上次任务未完成，点击查看详情"}
				}
				if found := card.detection.Get(); found != nil && len(*found) > 0 {
					primary := primaryDetection(*found)
					switch {
					case card.project != "" && (primary.Status == "failed" || primary.Status == "project_unavailable"):
						return manageButtonVisual{basenova.IconAlertCircle, style.Palette.Danger, "查看 " + card.tool.name + " 详情"}
					case primary.Status == "available" || primary.Status == "execution_blocked" ||
						(primary.WorkspacePython != nil && len(primary.WorkspacePython.Backups) > 0):
						return manageButtonVisual{settingsIcon, style.Palette.Text, "管理 " + card.tool.name}
					case card.project != "" && primary.Status == "unverified" && !card.tool.workspaceReplaceable:
						return manageButtonVisual{infoIcon, style.Palette.TextMuted, "查看 " + card.tool.name + " 详情"}
					case card.project == "" && card.tool.globalPrerequisite != "" && !card.availability.Get()[card.tool.globalPrerequisite]:
						return manageButtonVisual{infoIcon, style.Palette.TextMuted, "随 " + toolDisplayName(card.tool.globalPrerequisite) + " 一并安装"}
					}
				}
				return manageButtonVisual{downloadIcon, style.Palette.Text, "安装或管理 " + card.tool.name}
			})
			tip := func() string { return visual.Get().tip }
			running := func() bool { return card.submitting.Get() || card.active() }
			ui.ButtonBase().Label(tip).Tooltip(tip).BaseStyle(basenova.IconButtonStyle(basenova.SizeSM, basenova.VariantOutline)).
				OnClick(func() { card.openManage.Set(true) }).Children(func() {
				ui.Show(running, func() {
					ui.Spinner().AccessHidden(true).Style(style.Width(14), style.Height(14))
				}, func() {
					ui.Icon(func() *ui.SVG { return visual.Get().icon }).
						AccessHidden(true).ContentTransition(ui.ContentTransition{}).
						Style(style.Width(14), style.Height(14), style.Dynamic(func() style.Attr {
							return style.TextColor(visual.Get().color)
						}))
				})
			})
		}
	})
}

func taskEqual(a, b *devtools.ToolInstallTask) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.ID != b.ID || a.Action != b.Action || a.Channel != b.Channel ||
		a.Status != b.Status || a.Message != b.Message || a.Output != b.Output ||
		a.Cancelable != b.Cancelable {
		return false
	}
	if (a.DownloadPercent == nil) != (b.DownloadPercent == nil) {
		return false
	}
	return a.DownloadPercent == nil || *a.DownloadPercent == *b.DownloadPercent
}

func detectionsEqual(a, b *[]devtools.ToolDetection) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil || len(*a) != len(*b) {
		return false
	}
	return slices.EqualFunc(*a, *b, func(x, y devtools.ToolDetection) bool {
		if x.Status != y.Status || x.Source != y.Source || x.Version != y.Version ||
			x.Path != y.Path || x.Message != y.Message || x.ProjectRevision != y.ProjectRevision {
			return false
		}
		if (x.WorkspaceNode == nil) != (y.WorkspaceNode == nil) {
			return false
		}
		if x.WorkspaceNode != nil {
			xn, yn := x.WorkspaceNode, y.WorkspaceNode
			if xn.DefaultMajor != yn.DefaultMajor || xn.PreviousVersion != yn.PreviousVersion ||
				!slices.Equal(xn.Majors, yn.Majors) {
				return false
			}
			if (xn.PreviousIssue == nil) != (yn.PreviousIssue == nil) {
				return false
			}
			if xn.PreviousIssue != nil && *xn.PreviousIssue != *yn.PreviousIssue {
				return false
			}
		}
		if (x.WorkspacePython == nil) != (y.WorkspacePython == nil) {
			return false
		}
		if x.WorkspacePython != nil {
			xp, yp := x.WorkspacePython, y.WorkspacePython
			if xp.Message != yp.Message || xp.BackupMessage != yp.BackupMessage ||
				!slices.Equal(xp.Candidates, yp.Candidates) || !slices.Equal(xp.Backups, yp.Backups) {
				return false
			}
		}
		return true
	})
}
