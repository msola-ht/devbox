package desktop

import (
	"context"
	"strings"

	"devbox/internal/proxy"
	"devbox/internal/ui/basenova"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func systemProxyMenuStatus(service *proxy.Service, highlighted func() bool) {
	result, failure, busy, reload := pageRead(func(ctx context.Context, _ bool) (proxy.SystemProxyInfo, error) {
		return service.GetSystemInfo(ctx, false)
	})
	refreshOnFocus(func() { reload(false) })
	ui.Text(func() string {
		if info := result.Get(); info != nil {
			for _, route := range []proxy.SystemRoute{info.HTTPS, info.HTTP} {
				if route.Status == "proxy" {
					return "示例路由 · " + route.Protocol + "://" + route.Address
				}
			}
			message := "示例路由 · 解析失败"
			if info.HTTPS.Status == "direct" || info.HTTP.Status == "direct" {
				message = "示例路由 · 直连"
			}
			for _, kind := range []proxy.SystemProxyKind{"https", "http", "socks"} {
				for _, item := range info.Settings {
					if item.Kind == kind && item.Address != "" {
						return message + " · " + strings.ToUpper(string(kind)) + " " + item.Address
					}
				}
			}
			return message
		}
		if busy() {
			return "正在读取系统代理…"
		}
		return failure.Get()
	}).Style(basenova.CaptionStyle, style.SingleLine(true), style.MinWidth(0), style.Dynamic(func() style.Attr {
		if highlighted != nil && highlighted() {
			return style.TextColor(style.Palette.AccentText)
		}
		return style.TextColor(style.Palette.TextMuted)
	})).TooltipTruncated()
}

func systemProxyStatus(service *proxy.Service, contentWidth func() float32) {
	result, failure, busy, reload := pageRead(func(ctx context.Context, force bool) (proxy.SystemProxyInfo, error) {
		return service.GetSystemInfo(ctx, force)
	})
	refresh := func() { reload(true) }
	refreshOnFocus(func() {
		if !busy() {
			reload(false)
		}
	})
	columns := func() int {
		w := contentWidth()
		switch {
		case w >= 640:
			return 3
		case w >= 380:
			return 2
		default:
			return 1
		}
	}
	ui.Column().Style(style.Gap(8), style.Align(style.Stretch)).Children(func() {
		ui.Row().Style(style.Align(style.Center)).Children(func() {
			ui.Text("当前系统代理").Style(basenova.SectionTitleStyle)
			ui.Spacer()
			basenova.RefreshButton("刷新系统代理状态", busy, refresh, basenova.VariantGhost)
		})
		readFeedback("系统代理状态", failure, busy, func() bool { return result.Get() != nil }, refresh)
		ui.DynamicOn(result.Get, func(info *proxy.SystemProxyInfo) {
			if info == nil {
				return
			}
			fields := systemProxyFields(*info)
			if len(fields) == 0 {
				ui.Text("当前未启用系统代理设置").Style(basenova.CardDescStyle)
				return
			}
			basenova.InfoFields(fields, func() int { return min(len(fields), columns()) })
		})
	})
}

func systemProxyFields(info proxy.SystemProxyInfo) []basenova.InfoField {
	var fields []basenova.InfoField
	showRoutes := !info.SettingsAvailable
	settings := make(map[proxy.SystemProxyKind]string, len(info.Settings))
	for _, entry := range info.Settings {
		settings[entry.Kind] = entry.Address
		label, value, mono := string(entry.Kind), entry.Address, true
		switch entry.Kind {
		case "http":
			label = "HTTP"
		case "https":
			label = "HTTPS"
		case "socks":
			label = "SOCKS"
		case "auto_config":
			label, value, mono, showRoutes = "自动配置", "已开启", false, true
		case "auto_discovery":
			label, value, mono, showRoutes = "自动发现", "已开启", false, true
		}
		if value == "" {
			value, mono = "地址不可用", false
		}
		fields = append(fields, basenova.InfoField{Label: label, Value: value, Mono: mono})
	}
	for _, item := range []struct {
		kind  proxy.SystemProxyKind
		label string
		route proxy.SystemRoute
	}{
		{"http", "应用 HTTP", info.HTTP},
		{"https", "应用 HTTPS", info.HTTPS},
	} {
		address, configured := settings[item.kind]
		protocol := "http"
		if !configured {
			address, configured = settings["socks"]
			protocol = "socks5"
		}
		route := item.route
		duplicate := route.Status == "direct" && !configured ||
			route.Status == "proxy" && configured && route.Protocol == protocol && route.Address == address
		if !showRoutes && duplicate {
			continue
		}
		value, mono := "解析失败", false
		switch route.Status {
		case "direct":
			value = "直连"
		case "proxy":
			value, mono = route.Protocol+"://"+route.Address, true
		}
		fields = append(fields, basenova.InfoField{Label: item.label, Value: value, Mono: mono})
	}
	return fields
}
