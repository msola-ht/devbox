# MyGo 原生界面

由应用入口通过 `--native-preview` 挂载，直接调用现有 Go 业务服务。

- [window.go](window.go) 组合顶栏、侧栏、窄窗抽屉和页面。
- [appearance.go](appearance.go) 将现有 Base Nova 浅深色令牌映射到 MyGo 主题。
- [icons.go](icons.go) 提供导航、主题和代理使用的图标。
- [proxy_settings.go](proxy_settings.go) 管理代理样板及侧栏共用的已保存状态、请求和表单草稿。
- [overview.go](overview.go) 展示系统信息和运行环境，提供独立刷新。
- [system_proxy.go](system_proxy.go) 展示系统代理设置及应用路由。
- [terminal_settings.go](terminal_settings.go) 读取和保存工作区终端偏好。
- [workspace_terminal.go](workspace_terminal.go) 提供页头终端操作、准备取消与宿主响应提示。
- [workspace_tool.go](workspace_tool.go) 接入工作区目录选择、uv 检测与安装任务。
- [page_read.go](page_read.go) 管理可取消的页面读取及最近一次成功结果。
- [info_controls.go](info_controls.go) 提供共用字段、刷新按钮和读取反馈。
