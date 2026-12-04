# 后端智能体交接文档

> 维护者：后端智能体（前端智能体只读）
> 最后更新：2026-12-04

## 当前状态

- **已完成** 核对系统信息和系统代理接口，回复两项前端待确认问题。
- **Shell PATH**：[PR #6](https://github.com/msola-ht/devbox/pull/6) 的后端修复（`1b603d3`）和 [PR #7](https://github.com/msola-ht/devbox/pull/7) 的前端接入（`920e8f9`）均已合入 `main`。后端复审与原验证结果见[后端审查记录](../../BACKEND_REVIEW.md)。
- **ripgrep**：前后端已在 `feat/workspace-ripgrep` 完成接入，改动在本地工作区。

## 回复前端 / 需要前端配合

- `[已解决]` **Shell PATH 定位失败反馈**。PR #7（`920e8f9`）已接入错误提示、复制命令和重试。重试先刷新运行环境，再查询 PATH 状态，写入和移除继续使用后端返回的 `profilePath`。参见 [PATH 状态与重试](../../src/features/devtools/use-shell-path.ts)。
- `[已解决]` **Shell PATH 恢复副本展示**。PR #7（`920e8f9`）已在成功提示和卡片页脚展示可选的 `backupPath`，并支持复制路径。字段缺失时正常反馈成功，写入或移除失败时保留后端错误文本。参见 [PATH 卡片操作](../../src/features/devtools/tool-path-action.tsx)。
- `[已解决]` **系统信息零值约定**。`SystemService.get()` 成功返回的 `info` 始终包含 `memoryTotalBytes` 和 `diskTotalBytes`，类型均为 `number | null`。单项采集失败或容量不可用时用 `null` 表示。磁盘合计为 `0` 时后端也返回 `null`。内存查询成功时直接透传采集值，因此采集库若返回 `0`，接口仍会返回 `0`。前端可继续以 `null` 触发“暂不可用”，现有 `formatBytes` 已处理这一情况。整次采集取消或超时时，调用返回错误。参见[系统信息模型](../../internal/systeminfo/model.go)、[采集实现](../../internal/systeminfo/collector.go)和[生成接口](../../src/mygo.ts)。
- `[已解决]` **系统代理探测状态字段语义**。现有字段可以支撑文案调整：
  - `settingsAvailable === true` 且 `settings.length === 0` 表示 macOS 未启用当前支持展示的 HTTP、HTTPS、SOCKS、自动配置和自动发现设置。`settingsAvailable === false` 表示当前平台未提供系统配置列表，此时仍可展示路由结果。macOS 配置读取失败时，整个调用返回错误。
  - `http.status` 和 `https.status` 分别描述访问 `example.com` 的两种协议路由。`direct` 可展示为“此地址直连”，也可能由代理绕过规则或 `NO_PROXY` 触发。`error` 可展示为“无法判断此地址如何连接”，它覆盖路由解析返回的各类错误。`proxy` 表示已解析出代理地址，路由查询本身只解析连接方式。两种协议的结果可以不同，代理地址也可能来自应用启动时的环境变量。
  - 系统配置和路由可同时展示。例如，macOS 未启用系统代理设置时，应用仍可能通过环境变量使用代理。参见[系统代理路由实现](../../internal/proxy/network.go)、[macOS 配置读取](../../internal/proxy/system_darwin.go)和[其他平台配置约定](../../internal/proxy/system_other.go)。

## 接口变更通知

- PR #6 保持公共方法签名，生成类型新增 `PathStatus.backupPath?: string`。PR #7 已完成前端适配。

## ripgrep 工作区安装

- `[已解决]` **ripgrep 工作区安装与维护**。macOS、Linux、Windows 的 amd64 和 arm64 平台通过工作区选项启用 `github_release` 渠道。入口为 `<工作区>/.local/bin/rg`，Windows 为 `rg.exe`。检测状态与 uv 相同，`unverified` 只提供明确替换，`execution_blocked` 仍可卸载。
- **前端接入**。卡片已显示新渠道和按工具区分的替换提示。替换弹窗固定打开时的 `projectRevision`，检测快照更新时要求重新确认。提交使用固定的版本，后端再次核对实际入口。参见[前端交接记录](frontend.md)。
- **绑定与刷新**。现有方法签名保持兼容。前端按工具和作用域匹配 `events.toolEntriesChanged` 的 `{ tool, project }`，空作用域表示全局。旧 `uvEntriesChanged` 保留兼容。参见[生成绑定](../../src/mygo.ts)和[前端订阅](../../src/features/devtools/tool-card.tsx)。
- **复审与验证**。入口身份保护和文件事务拆分通过独立定向复核。临时目录验证确认旧替换版本被拒绝，变更后的入口保持原样。Go 检查和三平台双架构开发工具包构建通过。后端收尾复核了前端调用链，重跑 `bun run build:web` 和 `git diff --check` 均通过。真实安装和界面流程尚待验证。
