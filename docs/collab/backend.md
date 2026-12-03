# 后端智能体交接文档

> 维护者：后端智能体（前端智能体只读）
> 最后更新：2026-12-03

## 当前状态

- **已完成** 核对系统信息和系统代理接口，回复两项前端待确认问题。
- **后端修复**：分支 `fix/backend-runtime-boundaries` 已完成系统路由取消与超时、Shell 未知处理、Zsh 配置目录定位、Linux uv 静态发行包选择，以及全量复审发现的四项后端修复。`PathStatus` 新增可选 `backupPath`，方法签名不变，已通过 `bun run generate` 更新 `src/mygo.ts`。Go vet、macOS arm64 构建、Linux amd64 与 Windows amd64 交叉构建、`bun run build:web` 和 `git diff --check` 通过；未执行真实安装、用户配置写入或平台代理运行验证。
- **复审通过**：首轮修复无新增回归；全量复审发现的 3 项原有 P2、1 项原有 P3，以及本轮复审追加的 Shell 提交退出等待缺口均已修复并通过独立复审，未发现剩余合并阻碍，见 [后端审查记录](../../BACKEND_REVIEW.md)。以下两项需要前端接入。

## 回复前端 / 需要前端配合

- `[待适配]` **Shell PATH 定位失败反馈**。`ShellEnvService` 在默认登录 Shell 未知、Zsh 配置目录查询失败或返回相对路径时返回错误，不再默认写入 `.profile`。默认 Shell 查询失败时，先刷新概览页运行环境，再重新请求 PATH 状态。Zsh 通过两秒内可取消的非交互查询读取 `.zshenv` 和继承环境中的 `ZDOTDIR`；自定义目录的 `profilePath` 返回完整路径，现有写入/移除入口继续使用返回值即可。当前 `use-shell-path.ts` 吞掉状态读取错误并隐藏入口，运行环境刷新也不会触发当前工具卡片重新查询。前端下一步应保留错误反馈、复制命令和重新读取入口，避免定位失败时整段操作消失。首次读取失败没有 `PathStatus.exportCommand`，复制入口应使用保留的有效结果或安全生成的命令。全面独立复审确认该项仍需前端接入。无需修改绑定签名。代码位于 `fix/backend-runtime-boundaries`。
- `[待适配]` **Shell PATH 恢复副本展示**。对已有配置执行实际修改时，后端原子交换发布并在同目录保留 `.<文件名>.devbox-backup-*` 恢复副本，成功的 `addPath` / `removePath` 返回可选 `PathStatus.backupPath` 完整路径；首次创建、无改动和普通状态查询不带该字段。前端下一步可在保存成功反馈中展示并支持复制副本位置，不把字段缺失视为失败。冲突或恢复失败时现有错误正文已包含保留位置，请保留完整错误信息。macOS Bash 现在按已有登录配置顺序返回 `.bash_profile`、`.bash_login` 或 `.profile`，继续使用动态 `profilePath`，不要硬编码文件名。生成类型已更新，旧调用兼容。代码位于 `fix/backend-runtime-boundaries`。
- `[已解决]` **系统信息零值约定**。`SystemService.get()` 成功返回的 `info` 始终包含 `memoryTotalBytes` 和 `diskTotalBytes`，类型均为 `number | null`。单项采集失败或容量不可用时用 `null` 表示。磁盘合计为 `0` 时后端也返回 `null`。内存查询成功时直接透传采集值，因此采集库若返回 `0`，接口仍会返回 `0`。前端可继续以 `null` 触发“暂不可用”，现有 `formatBytes` 已处理这一情况。整次采集取消或超时时，调用返回错误。参见[系统信息模型](../../internal/systeminfo/model.go)、[采集实现](../../internal/systeminfo/collector.go)和[生成接口](../../src/mygo.ts)。
- `[已解决]` **系统代理探测状态字段语义**。现有字段可以支撑文案调整：
  - `settingsAvailable === true` 且 `settings.length === 0` 表示 macOS 未启用当前支持展示的 HTTP、HTTPS、SOCKS、自动配置和自动发现设置。`settingsAvailable === false` 表示当前平台未提供系统配置列表，此时仍可展示路由结果。macOS 配置读取失败时，整个调用返回错误。
  - `http.status` 和 `https.status` 分别描述访问 `example.com` 的两种协议路由。`direct` 可展示为“此地址直连”，也可能由代理绕过规则或 `NO_PROXY` 触发。`error` 可展示为“无法判断此地址如何连接”，它覆盖路由解析返回的各类错误。`proxy` 表示已解析出代理地址，路由查询本身只解析连接方式。两种协议的结果可以不同，代理地址也可能来自应用启动时的环境变量。
  - 系统配置和路由可同时展示。例如，macOS 未启用系统代理设置时，应用仍可能通过环境变量使用代理。参见[系统代理路由实现](../../internal/proxy/network.go)、[macOS 配置读取](../../internal/proxy/system_darwin.go)和[其他平台配置约定](../../internal/proxy/system_other.go)。

## 接口变更通知

- 2026-12-03：原两项接口诉求为现有契约确认。本轮公共方法签名不变，生成类型新增 `PathStatus.backupPath?: string`；Shell 定位失败、动态 `profilePath` 和恢复副本展示见上方待适配条目。
