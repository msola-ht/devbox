# Base Nova 原生组件库

独立于业务服务的 MyGo Base Nova（Neutral、Lucide）主题与基础控件包，仅依赖标准库与 `github.com/egoist/mygo`，可直接跨项目复用。

- [theme.go](theme.go) 提供浅深色与语义色令牌、排版与过渡动效预设、正交按钮与容器样式、全局滚动条/Tooltip 配置及 `Setup()` / `ApplyTheme()` 入口。
- [icons.go](icons.go) 提供 `Lucide` SVG 构造器、`MenuIcon` 模板菜单图标缓存及组件库自用的通用图标。
- [controls.go](controls.go) 提供按钮、输入框、带错误态表单字段、单选组、骨架屏、徽章、状态点、进度条、提示条（含带标题变体）、图标提示、菜单分组标题、截断路径、网格、卡片与侧栏切换器。
- [overlays.go](overlays.go) 提供带进出场过渡的自适应模态弹窗、确认弹窗与全局 Base Nova Toast 视口。
