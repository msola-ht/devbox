# Base Nova 原生组件库

独立于业务服务的 MyGo Base Nova（Neutral、Lucide）主题与基础控件包，仅依赖标准库与 `github.com/egoist/mygo`，默认使用中文内置提示文案，可直接跨项目复用。

- [theme.go](theme.go) 提供浅深色与语义色令牌、排版与过渡动效预设、正交按钮与容器样式、全局滚动条/Tooltip 配置及 `Setup()` 入口。
- [icons.go](icons.go) 提供 `Lucide` SVG 构造器与跨页复用的语义图标。
- [controls.go](controls.go) 提供泛型按钮与徽章、输入框、表单字段、同步单选组（`RadioGroup`）与受控异步选择组（`ChoiceGroup`）、刷新按钮、骨架屏、状态点、进度条、正交提示条（`Alert` 含警告态）、图标提示、菜单项/路径菜单项与分组标题、截断路径、网格、信息字段、卡片与侧栏切换器。
- [overlays.go](overlays.go) 提供带进出场过渡和焦点管理的自适应模态弹窗、确认弹窗与全局 Base Nova Toast 视口。
