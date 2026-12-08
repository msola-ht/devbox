package desktop

import (
	"context"
	"fmt"
	"math"
	"time"

	"devbox/internal/devtools"
	"devbox/internal/projectdir"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type workspaceTool struct {
	id   devtools.InstallTool
	name string
}

func workspaceTools(service *devtools.Service, project *ui.Signal[string]) {
	directory := projectdir.Service{}
	window := ui.Current()
	selecting := ui.NewSignal(false)
	lifetime, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	ui.Column().Style(style.Gap(16), style.Align(style.Stretch)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Wrap(true), style.Gap(8)).Children(func() {
			ui.Button("选择工作区").Disabled(selecting).OnClick(func() {
				selecting.Set(true)
				go func() {
					path, err := directory.SelectDirectory()
					if err == nil && path != "" {
						err = directory.ValidateDirectory(lifetime, path)
					}
					window.Post(func() {
						if lifetime.Err() != nil {
							return
						}
						selecting.Set(false)
						if err != nil {
							window.Toast("无法使用工作区：" + err.Error())
						} else if path != "" {
							project.Set(path)
						}
					})
				}()
			})
			ui.Show(func() bool { return project.Get() != "" }, func() {
				ui.Button("清除选择").Disabled(selecting).OnClick(func() { project.Set("") })
			})
		})
		ui.Show(func() bool { return project.Get() != "" }, func() {
			ui.Text(project).Style(style.BreakAll(true), style.TextColor(style.Palette.TextMuted))
		})
		ui.DynamicOn(project.Get, func(path string) {
			if path == "" {
				return
			}
			workspaceToolCard(service, path, workspaceTool{id: "uv", name: "uv"})
		})
	})
}

func workspaceToolCard(service *devtools.Service, project string, tool workspaceTool) {
	window := ui.Current()
	lifetime, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	options, _, optionsBusy, _ := pageRead(func(context.Context, bool) ([]devtools.ToolInstallOption, error) {
		return service.GetScopedToolInstallOptions(), nil
	})
	detection, failure, busy, reload := pageRead(func(ctx context.Context, force bool) ([]devtools.ToolDetection, error) {
		return service.DetectScopedTool(ctx, tool.id, project, force)
	})
	refresh := func() { reload(true) }
	task := ui.NewSignal(service.GetScopedToolInstall(tool.id, project))
	active := func() bool { return taskActive(task.Get()) }
	submitting := ui.NewSignal(false)
	stopPoll := func() {}
	ui.OnCleanup(func() { stopPoll() })
	ui.Watch(task.Get, func(current, previous *devtools.ToolInstallTask) {
		stopPoll()
		if taskActive(current) {
			stopPoll = window.After(750*time.Millisecond, func() {
				task.Set(service.GetScopedToolInstall(tool.id, project))
			})
		} else if taskActive(previous) {
			refresh()
		}
	})
	start := func(channel devtools.InstallChannel, action devtools.ToolInstallAction, revision int) {
		if busy() || failure.Peek() != "" || submitting.Peek() || active() {
			return
		}
		submitting.Set(true)
		go func() {
			next, err := service.StartScopedToolAction(lifetime, tool.id, channel, project, action, revision)
			window.Post(func() {
				if lifetime.Err() != nil {
					return
				}
				submitting.Set(false)
				if err != nil {
					window.Toast(err.Error())
					refresh()
					return
				}
				task.Set(&next)
			})
		}()
	}
	ui.Column().Style(infoPanelStyle).Children(func() {
		ui.Row().Style(style.Align(style.Center)).Children(func() {
			ui.Text(tool.name).Style(style.FontSize(16), style.FontWeight(style.Semibold))
			ui.Spacer()
			refreshButton("刷新"+tool.name, func() bool { return busy() || active() || submitting.Get() }, refresh)
		})
		readFeedback("检测结果", failure, busy, func() bool { return detection.Get() != nil }, refresh)
		ui.Show(optionsBusy, func() {
			ui.Text("正在读取安装渠道…").Role(ui.RoleStatus)
		})
		ui.Dynamic(func() {
			found, channels := detection.Get(), options.Get()
			if found == nil || len(*found) == 0 {
				return
			}
			result := (*found)[0]
			showInfoFields([]infoField{{"版本", result.Version}, {"入口", result.Path}})
			if result.Message != "" {
				ui.Text(result.Message).Style(style.BreakAll(true))
			}
			if channels == nil {
				return
			}
			hasChannel := false
			for _, option := range *channels {
				if option.Tool != tool.id {
					continue
				}
				hasChannel = true
				action, label := workspaceToolAction(result.Status)
				if action == "" {
					continue
				}
				ui.Button(label).Tooltip(string(option.Channel)).
					Disabled(func() bool { return busy() || failure.Get() != "" || submitting.Get() || active() }).
					OnClick(func() { start(option.Channel, action, result.ProjectRevision) })
			}
			if !hasChannel {
				ui.Text("当前平台没有可用的工作区安装渠道。").Style(style.TextColor(style.Palette.TextMuted))
			}
		})
		ui.Show(submitting, func() { ui.Text("正在提交…").Role(ui.RoleStatus) })
		ui.Show(func() bool { return task.Get() != nil }, func() {
			workspaceTaskOutput(task, func(id int) {
				task.Set(service.CancelScopedToolInstall(tool.id, project, id))
			})
		})
	})
}

func taskActive(task *devtools.ToolInstallTask) bool {
	return task != nil && (task.Status == "running" || task.Status == "canceling")
}

func workspaceToolAction(status devtools.ToolStatus) (devtools.ToolInstallAction, string) {
	switch status {
	case "not_found":
		return "install", "安装到当前目录"
	case "available":
		return "update", "更新"
	default:
		return "", ""
	}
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
			window.WriteClipboard(output())
			window.Toast("已复制任务输出")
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
