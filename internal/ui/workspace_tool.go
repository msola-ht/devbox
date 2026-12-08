package desktop

import (
	"context"
	"fmt"
	"maps"
	"math"
	"slices"
	"time"

	"devbox/internal/devtools"
	"devbox/internal/shellenv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func developmentTools(service *devtools.Service, shell *shellenv.Service, project *ui.Signal[string], toolChanges *ui.Signal[*devtools.ToolEntriesChange]) {
	options, _, loading, _ := pageRead(func(context.Context, bool) (toolOptions, error) {
		return toolOptions{service.GetToolInstallOptions(), service.GetScopedToolInstallOptions()}, nil
	})
	ui.Show(loading, func() { ui.Text("正在读取开发工具目录…").Role(ui.RoleStatus) })
	ui.Dynamic(func() {
		if catalog := options.Get(); catalog != nil {
			toolCards(service, shell, project.Get(), *catalog, toolChanges)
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

func toolCards(service *devtools.Service, shell *shellenv.Service, project string, catalog toolOptions, toolChanges *ui.Signal[*devtools.ToolEntriesChange]) {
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
	var tools int
	for _, group := range toolGroups {
		for _, tool := range group.tools {
			if tool.visible() {
				tools++
			}
		}
	}
	ui.Column().Style(style.Gap(16), style.Align(style.Stretch)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Wrap(true), style.Gap(8)).Children(func() {
			ui.Text(func() string {
				ready := 0
				for _, available := range availability.Get() {
					if available {
						ready++
					}
				}
				return fmt.Sprintf("%d / %d 项就绪", ready, tools)
			}).Role(ui.RoleStatus)
			ui.Spacer()
			ui.Button("全部刷新").OnClick(func() { refreshAll.Update(func(n int) int { return n + 1 }) })
		})
		if project != "" {
			ui.Text(project).Style(style.BreakAll(true), style.TextColor(style.Palette.TextMuted))
		}
		for _, group := range toolGroups {
			if !slices.ContainsFunc(group.tools, toolDefinition.visible) {
				continue
			}
			ui.Column().Style(style.Gap(8), style.Align(style.Stretch)).Children(func() {
				ui.Text(group.title).Style(style.FontSize(16), style.FontWeight(style.Semibold))
				ui.Row().Style(style.Wrap(true), style.Align(style.Stretch), style.Gap(16)).Children(func() {
					for _, tool := range group.tools {
						if tool.visible() {
							scope, channels := catalog.forTool(tool.id, project)
							toolCard(service, shell, tool, scope, channels, project == "", refreshAll, availability, related, pathChanges)
						}
					}
				})
			})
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
	var nodeMajor *ui.Signal[string]
	if tool.id == "node" && project != "" {
		nodeMajor = workspaceNodeSelection(detection)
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
	ui.Column().Style(infoPanelStyle, style.Basis(224), style.Grow(1), style.MinWidth(0)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.Text(tool.name).Style(style.FontSize(16), style.FontWeight(style.Semibold))
			if !globalView && project == "" {
				ui.Text("全局").Style(style.TextColor(style.Palette.TextMuted))
			}
			ui.Spacer()
			refreshButton("刷新"+tool.name, func() bool { return busy() || submitting.Get() || active() && !bundled }, refresh)
		})
		ui.Text(tool.description).Style(style.TextColor(style.Palette.TextMuted))
		readFeedback("检测结果", failure, busy, func() bool { return detection.Get() != nil }, refresh)
		ui.DynamicOn(detection.Get, func(found *[]devtools.ToolDetection) {
			if found == nil || len(*found) == 0 {
				return
			}
			results := *found
			showToolResults(results)
			if bundled {
				ui.Text("随工作区 Node.js 一并管理").Style(style.TextColor(style.Palette.TextMuted))
				return
			}
			result := results[0]
			if project == "" {
				globalToolActions(tool.id, channels, results, availability, !globalView, disabled, func(channel devtools.InstallChannel, action devtools.ToolInstallAction) {
					start(func(ctx context.Context) (devtools.ToolInstallTask, error) {
						return service.StartScopedToolAction(ctx, tool.id, channel, "", action, 0)
					})
				})
				toolPathActions(shell, results, pathChanges)
			} else {
				workspaceToolActions(service, tool, project, channels, result, nodeMajor, disabled, start)
			}
		})
		ui.Show(submitting, func() { ui.Text("正在提交…").Role(ui.RoleStatus) })
		if !bundled {
			ui.Show(func() bool { return task.Get() != nil }, func() {
				workspaceTaskOutput(task, func(id int) {
					task.Set(service.CancelScopedToolInstall(tool.id, project, id))
				})
			})
		}
	})
}

func taskActive(task *devtools.ToolInstallTask) bool {
	return task != nil && (task.Status == "running" || task.Status == "canceling")
}

func workspaceTaskOutput(task *ui.Signal[*devtools.ToolInstallTask], cancel func(int)) {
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
	ui.Text(func() string {
		current := task.Get()
		if current == nil {
			return ""
		}
		if current.DownloadPercent != nil {
			return fmt.Sprintf("%s %d%%", current.Message, *current.DownloadPercent)
		}
		return current.Message
	}).Role(ui.RoleStatus)
	ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
		ui.Button("回到底部").Disabled(nearEnd).OnClick(toEnd)
		ui.Button("复制任务输出").Disabled(func() bool { return output() == "" }).OnClick(func() {
			copyText(window, output())
		})
		ui.Show(func() bool { return task.Get() != nil && task.Get().Cancelable }, func() {
			ui.Button("取消任务").OnClick(func() {
				if current := task.Peek(); current != nil && current.Cancelable {
					cancel(current.ID)
				}
			})
		})
	})
	ui.ScrollView().TrackScroll(scroll).Label("任务输出").Style(style.Height(192), style.Padding(8), style.Radius(8),
		style.Background(style.Palette.Surface)).Children(func() {
		ui.Text(func() string {
			if text := output(); text != "" {
				return text
			}
			if taskActive(task.Get()) {
				return "等待输出…"
			}
			return "暂无输出"
		}).Style(style.BreakAll(true))
	})
}
