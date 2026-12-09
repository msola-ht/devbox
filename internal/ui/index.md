# MyGo 原生界面

由应用入口挂载为桌面默认窗口，组合 [Base Nova 组件库](../../heforge-mygoui-shadcn/basenova/index.md) 并直接调用 Go 业务服务。

- [heforge-mygoui-shadcn/basenova](../../heforge-mygoui-shadcn/basenova/index.md) 独立于业务服务的 Base Nova 主题与原生基础控件子模块，可直接跨项目复用。
- [window.go](window.go) 组合顶栏、侧栏、主题切换、窄窗抽屉和页面。
- [preferences.go](preferences.go) 读取和保存页面、主题、侧栏和工作区偏好。
- [icons.go](icons.go) 提供 Devbox 业务专属的 Lucide 图标。
- [proxy_settings.go](proxy_settings.go) 管理网络代理设置卡片及侧栏共用的已保存状态、请求和表单草稿。
- [overview.go](overview.go) 展示系统信息和运行环境，提供独立刷新。
- [system_proxy.go](system_proxy.go) 展示系统代理设置及应用路由。
- [terminal_settings.go](terminal_settings.go) 读取和保存工作区终端偏好。
- [workspace_terminal.go](workspace_terminal.go) 提供页头终端操作、准备取消与单一打开进度提示。
- [workspace_scope.go](workspace_scope.go) 管理窗口作用范围、目录校验和最近目录。
- [workspace_tool.go](workspace_tool.go) 组合开发工具分组网格、紧凑状态卡片与任务进度联动。
- [tool_dialog.go](tool_dialog.go) 提供工具管理弹窗、多检测结果弹窗与任务日志输出视图。
- [tool_catalog.go](tool_catalog.go) 定义工具分组、平台可见性、渠道能力与任务状态映射。
- [tool_actions.go](tool_actions.go) 提供工具检测结果展示及全局和工作区通用操作。
- [tool_versions.go](tool_versions.go) 提供工作区 Node.js LTS 与 Python 环境和备份操作。
- [tool_path.go](tool_path.go) 提供全局工具贴底 Shell PATH 配置。
- [page_read.go](page_read.go) 管理可取消的页面读取、最近一次成功结果与统一读取反馈。
