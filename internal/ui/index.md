# MyGo 原生界面

由应用入口挂载为桌面默认窗口，直接调用 Go 业务服务。

- [window.go](window.go) 组合顶栏、侧栏、窄窗抽屉和页面。
- [appearance.go](appearance.go) 将现有 Base Nova 浅深色令牌映射到 MyGo 主题。
- [preferences.go](preferences.go) 读取和保存页面、主题、侧栏和工作区偏好。
- [icons.go](icons.go) 提供导航、主题和代理使用的图标。
- [proxy_settings.go](proxy_settings.go) 管理代理样板及侧栏共用的已保存状态、请求和表单草稿。
- [overview.go](overview.go) 展示系统信息和运行环境，提供独立刷新。
- [system_proxy.go](system_proxy.go) 展示系统代理设置及应用路由。
- [terminal_settings.go](terminal_settings.go) 读取和保存工作区终端偏好。
- [workspace_terminal.go](workspace_terminal.go) 提供页头终端操作、准备取消与宿主响应提示。
- [workspace_scope.go](workspace_scope.go) 管理窗口作用范围、目录校验和最近目录。
- [workspace_tool.go](workspace_tool.go) 组合开发工具目录、检测卡片与任务进度。
- [tool_catalog.go](tool_catalog.go) 定义工具分组、平台可见性及渠道文案。
- [tool_actions.go](tool_actions.go) 展示检测结果及全局和工作区通用操作。
- [tool_versions.go](tool_versions.go) 提供工作区 Node.js LTS 与 Python 环境和备份操作。
- [tool_path.go](tool_path.go) 提供全局工具的可选 Shell PATH 配置。
- [page_read.go](page_read.go) 管理可取消的页面读取及最近一次成功结果。
- [info_controls.go](info_controls.go) 提供共用字段、刷新按钮和读取反馈。
