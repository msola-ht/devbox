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

func overview(system *systeminfo.Service, env *runtimeenv.Service, wide func() bool) {
	direction := func() style.Axis {
		if wide() {
			return style.Horizontal
		}
		return style.Vertical
	}
	ui.Column().Style(style.Direction(direction), style.Align(style.Stretch), style.Gap(16)).Children(func() {
		infoCard("系统信息", "刷新失败，当前显示上次采集的信息。", wide, func(ctx context.Context, refresh bool) ([]infoField, error) {
			snapshot, err := system.Get(ctx, refresh)
			return systemFields(snapshot.Info), err
		})
		infoCard("运行环境", "刷新失败，当前显示上次读取的环境。", wide, func(ctx context.Context, refresh bool) ([]infoField, error) {
			info, err := env.Get(ctx, refresh)
			return []infoField{{"默认登录 Shell", info.LoginShell}, {"用户主目录", info.HomeDir}}, err
		})
	})
}

func infoCard(title, staleMessage string, wide func() bool, read func(context.Context, bool) ([]infoField, error)) {
	fields, failure, busy, reload := pageRead(read)
	refresh := func() { reload(true) }
	ui.Column().Style(infoPanelStyle, style.MinWidth(0), style.Dynamic(func() style.Attr {
		if wide() {
			return style.Of(style.Grow(1), style.Basis(0))
		}
		return style.Attr{}
	})).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.Text(title).Style(style.FontSize(16), style.FontWeight(style.Semibold))
			ui.Spacer()
			refreshButton("刷新"+title, busy, refresh)
		})
		ui.Show(func() bool {
			return !busy() && failure.Get() != ""
		}, func() {
			ui.Text(func() string {
				if fields.Get() != nil {
					return staleMessage
				}
				return "暂时无法读取" + title + "。"
			}).Style(style.TextColor(style.Palette.Danger))
			ui.Button("重试").OnClick(refresh)
		})
		ui.Show(func() bool { return fields.Get() == nil && busy() }, func() {
			ui.Text("正在读取" + title + "…").Style(style.TextColor(style.Palette.TextMuted))
		})
		ui.DynamicOn(fields.Get, func(data *[]infoField) {
			if data == nil {
				return
			}
			showInfoFields(*data)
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
		{"操作系统", strings.TrimSpace(info.OSName + " " + info.OSVersion)},
		{cpuLabel, info.CPUModel},
	}
	if !appleSilicon {
		var models []string
		for _, gpu := range info.GPUs {
			if gpu.Model != "" {
				models = append(models, gpu.Model)
			}
		}
		fields = append(fields, infoField{"图形处理器", strings.Join(models, "、")})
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
	return append(fields, infoField{"内存与存储", capacity})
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
