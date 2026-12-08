package desktop

import (
	"context"
	"fmt"
	"strings"

	"devbox/internal/runtimeenv"
	"devbox/internal/systeminfo"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func overview(system *systeminfo.Service, env *runtimeenv.Service, contentWidth func() float32) {
	cardWidth := func() float32 {
		w := contentWidth()
		if w >= overviewTwoCol {
			return (w - 16) / 2
		}
		return w
	}
	ui.Box().Style(gridColumns(func() int {
		if contentWidth() >= overviewTwoCol {
			return 2
		}
		return 1
	}), style.Gap(16), style.Align(style.Stretch)).Children(func() {
		infoCard("系统信息", "刷新失败，当前显示上次采集的信息。", func() int {
			w := cardWidth()
			switch {
			case w >= 480:
				return 3
			case w >= 280:
				return 2
			default:
				return 1
			}
		}, func(ctx context.Context, refresh bool) ([]infoField, error) {
			snapshot, err := system.Get(ctx, refresh)
			return systemFields(snapshot.Info), err
		})
		infoCard("运行环境", "刷新失败，当前显示上次读取的环境。", func() int {
			if cardWidth() >= 280 {
				return 2
			}
			return 1
		}, func(ctx context.Context, refresh bool) ([]infoField, error) {
			info, err := env.Get(ctx, refresh)
			return []infoField{
				{label: "默认登录 Shell", value: info.LoginShell, mono: true},
				{label: "用户主目录", value: info.HomeDir, mono: true},
			}, err
		})
	})
}

func infoCard(title, staleMessage string, columns func() int, read func(context.Context, bool) ([]infoField, error)) {
	fields, failure, busy, reload := pageRead(read)
	refresh := func() { reload(true) }
	ui.Column().Style(cardShellStyle, style.MinWidth(0)).Children(func() {
		ui.Column().Style(cardBodyStyle).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Text(title).Style(cardTitleStyle)
				ui.Spacer()
				refreshButton("刷新"+title, busy, refresh, btnGhost)
			})
			ui.Show(func() bool {
				return !busy() && failure.Get() != ""
			}, func() {
				alertBanner(true, false, func() string {
					if fields.Get() != nil {
						return staleMessage
					}
					return "暂时无法读取" + title + "。"
				}, "重试", refresh)
			})
			ui.Show(func() bool { return fields.Get() == nil && busy() }, func() {
				ui.Text("正在读取" + title + "…").Role(ui.RoleStatus).Style(cardDescStyle)
			})
			ui.DynamicOn(fields.Get, func(data *[]infoField) {
				if data == nil {
					return
				}
				showInfoFields(*data, func() int { return min(len(*data), columns()) })
			})
		})
	})
}

func systemFields(info systeminfo.SystemInfo) []infoField {
	cpuLabel := "处理器"
	appleSilicon := info.OS == "darwin" && strings.HasPrefix(info.CPUModel, "Apple ")
	if appleSilicon {
		cpuLabel = "芯片配置"
	}
	fields := []infoField{
		{label: "操作系统", value: strings.TrimSpace(info.OSName + " " + info.OSVersion)},
		{label: cpuLabel, value: info.CPUModel},
	}
	if !appleSilicon {
		var models []string
		for _, gpu := range info.GPUs {
			if gpu.Model != "" {
				models = append(models, gpu.Model)
			}
		}
		fields = append(fields, infoField{label: "图形处理器", value: strings.Join(models, "、")})
	}
	var capacity string
	if info.MemoryTotalBytes != nil || info.DiskTotalBytes != nil {
		memory, disk := "内存容量暂不可用", "硬盘容量暂不可用"
		if info.MemoryTotalBytes != nil {
			memory = formatCapacity(*info.MemoryTotalBytes)
		}
		if info.DiskTotalBytes != nil {
			disk = formatCapacity(*info.DiskTotalBytes)
		}
		capacity = memory + " · " + disk
	}
	return append(fields, infoField{label: "内存与存储", value: capacity})
}

func formatCapacity(bytes uint64) string {
	units := [...]string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"}
	value, unit := float64(bytes), 0
	for value >= 1024 && unit < len(units)-1 {
		value /= 1024
		unit++
	}
	return strings.TrimSuffix(fmt.Sprintf("%.1f", value), ".0") + " " + units[unit]
}
