package desktop

import (
	"context"
	"fmt"
	"strings"

	"devbox/internal/runtimeenv"
	"devbox/internal/systeminfo"
	"devbox/internal/ui/basenova"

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
	basenova.Grid(func() int {
		if contentWidth() >= overviewTwoCol {
			return 2
		}
		return 1
	}, 16, style.Stretch, func() {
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
		}, func(ctx context.Context, refresh bool) ([]basenova.InfoField, error) {
			snapshot, err := system.Get(ctx, refresh)
			return systemFields(snapshot.Info), err
		})
		infoCard("运行环境", "刷新失败，当前显示上次读取的环境。", func() int {
			if cardWidth() >= 280 {
				return 2
			}
			return 1
		}, func(ctx context.Context, refresh bool) ([]basenova.InfoField, error) {
			info, err := env.Get(ctx, refresh)
			return []basenova.InfoField{
				{Label: "默认登录 Shell", Value: info.LoginShell, Mono: true},
				{Label: "用户主目录", Value: info.HomeDir, Mono: true},
			}, err
		})
	})
}

func infoCard(title, staleMessage string, columns func() int, read func(context.Context, bool) ([]basenova.InfoField, error)) {
	fields, failure, busy, reload := pageRead(read)
	refresh := func() { reload(true) }
	basenova.Card(func() {
		basenova.CardBody(func() {
			basenova.CardHeader(title, "", func() {
				basenova.RefreshButton("刷新"+title, busy, refresh, basenova.VariantGhost)
			})
			ui.Show(func() bool { return failure.Get() != "" }, func() {
				basenova.Alert(basenova.AlertDestructive, func() string {
					if fields.Get() != nil {
						return staleMessage
					}
					return "暂时无法读取" + title + "。"
				}, "重试", func() {
					if !busy() {
						refresh()
					}
				})
			})
			ui.Show(func() bool { return fields.Get() == nil && busy() }, func() {
				ui.Column().Role(ui.RoleStatus).Label("正在读取" + title).Style(style.Align(style.Stretch)).Children(func() {
					basenova.Grid(columns, 12, style.Start, func() {
						for range 4 {
							ui.Column().Style(style.MinWidth(0), style.Gap(6)).Children(func() {
								basenova.Skeleton(72, 12, 4)
								basenova.Skeleton(0, 16, 6)
							})
						}
					})
				})
			})
			ui.Show(func() bool { return fields.Get() == nil && !busy() && failure.Get() == "" }, func() {
				ui.Column().Style(
					style.Align(style.Center), style.Justify(style.Center), style.Gap(8),
					style.Padding(20, 16), style.Radius(10),
					style.Background(basenova.MutedSurface), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
				).Children(func() {
					ui.Text("暂无" + title).Style(basenova.CardDescStyle)
					basenova.Button("刷新", basenova.SizeSM, basenova.VariantOutline).OnClick(refresh)
				})
			})
			ui.DynamicOn(fields.Get, func(data *[]basenova.InfoField) {
				if data == nil {
					return
				}
				basenova.InfoFields(*data, func() int { return min(len(*data), columns()) })
			})
		})
	}).Style(style.MinWidth(0))
}

func systemFields(info systeminfo.SystemInfo) []basenova.InfoField {
	cpuLabel := "处理器"
	appleSilicon := info.OS == "darwin" && strings.HasPrefix(info.CPUModel, "Apple ")
	if appleSilicon {
		cpuLabel = "芯片配置"
	}
	fields := []basenova.InfoField{
		{Label: "操作系统", Value: strings.TrimSpace(info.OSName + " " + info.OSVersion)},
		{Label: cpuLabel, Value: info.CPUModel},
	}
	if !appleSilicon {
		var models []string
		for _, gpu := range info.GPUs {
			if gpu.Model != "" {
				models = append(models, gpu.Model)
			}
		}
		fields = append(fields, basenova.InfoField{Label: "图形处理器", Value: strings.Join(models, "、")})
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
	return append(fields, basenova.InfoField{Label: "内存与存储", Value: capacity})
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
