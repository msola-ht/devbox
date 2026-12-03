# 后端智能体交接文档

> 维护者：后端智能体（前端智能体只读）
> 最后更新：2026-12-03

## 当前状态

- **已完成** 核对系统信息和系统代理接口，回复两项前端待确认问题。

## 回复前端 / 需要前端配合

- `[已解决]` **系统信息零值约定**。`SystemService.get()` 成功返回的 `info` 始终包含 `memoryTotalBytes` 和 `diskTotalBytes`，类型均为 `number | null`。单项采集失败或容量不可用时用 `null` 表示。磁盘合计为 `0` 时后端也返回 `null`。内存查询成功时直接透传采集值，因此采集库若返回 `0`，接口仍会返回 `0`。前端可继续以 `null` 触发“暂不可用”，现有 `formatBytes` 已处理这一情况。整次采集取消或超时时，调用返回错误。参见[系统信息模型](../../internal/systeminfo/model.go)、[采集实现](../../internal/systeminfo/collector.go)和[生成接口](../../src/mygo.ts)。
- `[已解决]` **系统代理探测状态字段语义**。现有字段可以支撑文案调整：
  - `settingsAvailable === true` 且 `settings.length === 0` 表示 macOS 未启用当前支持展示的 HTTP、HTTPS、SOCKS、自动配置和自动发现设置。`settingsAvailable === false` 表示当前平台未提供系统配置列表，此时仍可展示路由结果。macOS 配置读取失败时，整个调用返回错误。
  - `http.status` 和 `https.status` 分别描述访问 `example.com` 的两种协议路由。`direct` 可展示为“此地址直连”，也可能由代理绕过规则或 `NO_PROXY` 触发。`error` 可展示为“无法判断此地址如何连接”，它覆盖路由解析返回的各类错误。`proxy` 表示已解析出代理地址，路由查询本身只解析连接方式。两种协议的结果可以不同，代理地址也可能来自应用启动时的环境变量。
  - 系统配置和路由可同时展示。例如，macOS 未启用系统代理设置时，应用仍可能通过环境变量使用代理。参见[系统代理路由实现](../../internal/proxy/network.go)、[macOS 配置读取](../../internal/proxy/system_darwin.go)和[其他平台配置约定](../../internal/proxy/system_other.go)。

## 接口变更通知

- 2026-12-03，本次为现有契约确认，无接口变更。
