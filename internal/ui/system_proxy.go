package desktop

import (
	"context"
	"strings"

	"devbox/internal/proxy"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func systemProxyMenuStatus(service *proxy.Service) {
	result, failure, busy, reload := pageRead(func(ctx context.Context, _ bool) (proxy.SystemProxyInfo, error) {
		return service.GetSystemInfo(ctx)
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
						return message + "\n系统设置 · " + strings.ToUpper(string(kind)) + " " + item.Address
					}
				}
			}
			return message
		}
		if busy() {
			return "正在读取系统代理…"
		}
		return failure.Get()
	}).Style(style.BreakAll(true))
}

func systemProxyStatus(service *proxy.Service) {
	result, failure, busy, reload := pageRead(func(ctx context.Context, force bool) (proxy.SystemProxyInfo, error) {
		return proxy.ReadSystemInfo(ctx, service, force)
	})
	refresh := func() { reload(true) }
	refreshOnFocus(func() {
		if !busy() {
			reload(false)
		}
	})
	ui.Column().Style(style.Gap(8)).Children(func() {
		ui.Row().Style(style.Align(style.Center)).Children(func() {
			ui.Text("当前系统代理").Style(style.FontWeight(style.Medium))
			ui.Spacer()
			refreshButton("刷新系统代理状态", busy, refresh)
		})
		readFeedback("系统代理状态", failure, busy, func() bool { return result.Get() != nil }, refresh)
		ui.DynamicOn(result.Get, func(info *proxy.SystemProxyInfo) {
			if info == nil {
				return
			}
			fields := systemProxyFields(*info)
			if len(fields) == 0 {
				ui.Text("当前未启用系统代理设置").Style(style.TextColor(style.Palette.TextMuted))
			}
			showInfoFields(fields)
		})
	})
}

func systemProxyFields(info proxy.SystemProxyInfo) []infoField {
	var fields []infoField
	showRoutes := !info.SettingsAvailable
	settings := make(map[proxy.SystemProxyKind]string, len(info.Settings))
	for _, entry := range info.Settings {
		settings[entry.Kind] = entry.Address
		label, value := string(entry.Kind), entry.Address
		switch entry.Kind {
		case "http":
			label = "HTTP"
		case "https":
			label = "HTTPS"
		case "socks":
			label = "SOCKS"
		case "auto_config":
			label, value, showRoutes = "自动配置", "已开启", true
		case "auto_discovery":
			label, value, showRoutes = "自动发现", "已开启", true
		}
		if value == "" {
			value = "地址不可用"
		}
		fields = append(fields, infoField{label, value})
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
		value := "解析失败"
		switch route.Status {
		case "direct":
			value = "直连"
		case "proxy":
			value = route.Protocol + "://" + route.Address
		}
		fields = append(fields, infoField{item.label, value})
	}
	return fields
}
