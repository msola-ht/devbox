package desktop

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"strings"

	"devbox/internal/devtools"
	"devbox/internal/shellenv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func toolCopyButton(label, value string) {
	window := ui.Current()
	ui.Button(label).OnClick(func() { copyText(window, value) })
}

type pathChange struct {
	dir      string
	revision int
}

func toolPathActions(service *shellenv.Service, results []devtools.ToolDetection, changes *ui.Signal[pathChange]) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		return
	}
	for _, result := range results {
		if result.Status != "available" {
			continue
		}
		dir := filepath.Dir(result.Path)
		if filepath.IsAbs(dir) && (strings.HasSuffix(dir, "/.local/bin") ||
			filepath.Base(dir) == "bin" && filepath.Base(filepath.Dir(filepath.Dir(dir))) == "opt") {
			toolPathPanel(service, dir, changes)
		}
		return
	}
}

func toolPathPanel(service *shellenv.Service, dir string, changes *ui.Signal[pathChange]) {
	window := ui.Current()
	lifetime, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	value, failure, busy, reload := pageRead(func(ctx context.Context, refresh bool) (shellenv.PathStatus, error) {
		return service.GetPathStatus(ctx, dir, refresh)
	})
	seen := changes.Peek()
	ui.Watch(changes.Get, func(change, _ pathChange) {
		if change.dir == dir && seen != change {
			reload(false)
		}
		seen = change
	})
	saving := ui.NewSignal(false)
	result := ui.NewSignal("")
	backup := ui.NewSignal("")
	disabled := func() bool { return busy() || saving.Get() || failure.Get() != "" }
	readFeedback("Shell PATH", failure, busy, func() bool { return value.Get() != nil }, func() { reload(true) })
	ui.Show(func() bool { return result.Get() != "" }, func() {
		ui.Text(result).Style(style.BreakAll(true)).Role(ui.RoleStatus)
	})
	ui.DynamicOn(backup.Get, func(path string) {
		if path != "" {
			ui.Text("恢复副本 · " + path).Style(style.BreakAll(true))
			toolCopyButton("复制恢复副本路径", path)
		}
	})
	ui.DynamicOn(value.Get, func(status *shellenv.PathStatus) {
		if status == nil || !status.Supported || !status.Managed && (status.InProcessPath || status.InProfile) {
			return
		}
		label := "写入配置"
		if status.Managed {
			label = "移除配置"
		}
		ui.Text("Shell 配置 · " + status.ProfilePath).Style(style.TextColor(style.Palette.TextMuted))
		ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
			ui.Button(label).Disabled(disabled).OnClick(func() {
				if disabled() {
					return
				}
				saving.Set(true)
				go func() {
					write := service.AddPath
					if status.Managed {
						write = service.RemovePath
					}
					next, err := write(lifetime, dir)
					window.Post(func() {
						if lifetime.Err() != nil {
							if err == nil {
								window.Toast("已更新 Shell 配置。")
								if next.BackupPath != "" {
									window.Toast("恢复副本：" + next.BackupPath)
								}
							} else if !errors.Is(err, context.Canceled) {
								window.Toast(err.Error())
							}
							return
						}
						saving.Set(false)
						if err != nil {
							result.Set(err.Error())
						} else {
							result.Set("已更新 Shell 配置，新开终端生效。")
							backup.Set(next.BackupPath)
						}
						changes.Set(pathChange{dir, changes.Peek().revision + 1})
					})
				}()
			})
			ui.Show(func() bool { return failure.Get() == "" && status.ExportCommand != "" }, func() {
				toolCopyButton("复制 PATH 命令", status.ExportCommand)
			})
		})
	})
}
