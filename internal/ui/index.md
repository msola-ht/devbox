# MyGo 原生界面

由应用入口通过 `--native-preview` 挂载，直接调用现有 Go 业务服务。

- [window.go](window.go) 组合顶栏、侧栏、窄窗抽屉和页面。
- [appearance.go](appearance.go) 将现有 Base Nova 浅深色令牌映射到 MyGo 主题。
- [icons.go](icons.go) 提供导航、主题和代理使用的图标。
- [proxy_settings.go](proxy_settings.go) 管理代理样板及侧栏共用的已保存状态、请求和表单草稿。
