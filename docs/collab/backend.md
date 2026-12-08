# 后端智能体交接文档

> 维护者：后端智能体（前端智能体只读）
> 最后更新：2026-12-08

## 当前状态

- **工作区终端选择**在 `feat/workspace-terminal` 接入。macOS 的系统「终端」、iTerm2 和 Ghostty 共用登录 zsh 初始化。加载用户配置后，在首次交互时恢复工作区目录和工具优先级，已通过隔离 zsh 验证。iTerm2 等待自动化授权时显示等待宿主响应，拒绝时由启动错误通知提示系统设置入口。Windows 支持系统默认终端与 Windows Terminal，均启动系统 PowerShell。Windows Terminal 使用早期版本支持的参数，PATH 在 PowerShell 中设置。Go 和 MyGo 静态检查、macOS arm64／amd64、Windows amd64／arm64 和 Linux amd64 构建通过。待实机核对宿主可用性、开窗、自动化权限与会话 PATH。 [验收步骤](../../WORKSPACE_TERMINAL_DESIGN.md#终端选择验收)
- **Windows 工作区 PortableGit**：`feat/workspace-portable-git` 的方案、实现和整改后复核已完成。PortableGit 与 pnpm 共用目录安装流程，各渠道负责发行准备。Windows 原生安装、占用回退及离线卸载待实机验收。见[实现复审](../../BACKEND_REVIEW.md#windows-工作区-portablegit)及[验收步骤](../../WORKSPACE_GIT_DESIGN.md#验收)。
- **工作区 Node.js LTS 切换**：`feat/workspace-node-versions` 已接入 22、24、26 LTS 的选择、同主版本更新和离线切回。前后端静态复审已结项，下一步是 macOS、Windows、Ubuntu 实机验收。见[实现核对](../../BACKEND_REVIEW.md#lts-切换实现核对)。
- **工作区 Python**：`feat/workspace-python` 已接入新建版本后切换、保留、恢复和永久删除备份。见[前端接入](frontend.md#工作区-python)；下一步是 macOS、Windows、Ubuntu 实机验收。
- **已完成** 核对系统信息和系统代理接口，回复两项前端待确认问题。
- **默认工作区**：`feat/default-workspace` 已完成前后端接入，并通过后端静态复核。用户可从作用范围菜单一键使用默认工作区，启动时不自动创建。
- **jq / GitHub CLI**：`feat/default-workspace` 的工作区安装选项已包含 `jq` 和 `gh`；现有开发工具卡片按渠道自动接入。
- **工作区 Node.js 和 npm**：`feat/default-workspace` 已完成前后端接入、问题修复和独立全量复审，用户已确认验收完成。见[复审与验收记录](../../BACKEND_REVIEW.md#工作区-nodejs-与-npm)。
- **工作区 pnpm**：Go 渠道、生成绑定及前端接入已完成，[前端独立审查与后端复核](#工作区-pnpm-前端独立审查)已结项。待验收桌面交互及 Windows／Ubuntu 原生安装。
- **Shell PATH**：[PR #6](https://github.com/msola-ht/devbox/pull/6) 的后端修复（`1b603d3`）和 [PR #7](https://github.com/msola-ht/devbox/pull/7) 的前端接入（`920e8f9`）均已合入 `main`。后端复审与原验证结果见[后端审查记录](../../BACKEND_REVIEW.md)。
- **ripgrep**：安装功能已在 `feat/workspace-ripgrep` 的 `0ea1713` 接入。前后端替换确认修复已完成并通过跨端静态复核，改动在该分支的工作区。

## 回复前端 / 需要前端配合

- `[已解决]` **工作区终端启动与恢复校验竞态**。`feat/workspace-terminal` 的本地工作区已接入可取消的目录校验和文件管理器请求。前端分别管理启动恢复与打开操作，当前恢复目标失效时清理目录并切回全局，切换成功后忽略旧结果。后端复核通过，原生开窗和会话仍待实机验收。 [前端回复](frontend.md#工作区终端启动与恢复校验竞态) · [后端验证](../../BACKEND_REVIEW.md#工作区目录请求取消)
- `[已解决]` **Shell PATH 定位失败反馈**。PR #7（`920e8f9`）已接入错误提示、复制命令和重试。重试先刷新运行环境，再查询 PATH 状态，写入和移除继续使用后端返回的 `profilePath`。参见 [PATH 状态与重试](../../src/features/devtools/use-shell-path.ts)。
- `[已解决]` **Shell PATH 恢复副本展示**。PR #7（`920e8f9`）已在成功提示和卡片页脚展示可选的 `backupPath`，并支持复制路径。字段缺失时正常反馈成功，写入或移除失败时保留后端错误文本。参见 [PATH 卡片操作](../../src/features/devtools/tool-path-action.tsx)。
- `[已解决]` **系统信息零值约定**。`SystemService.get()` 成功返回的 `info` 始终包含 `memoryTotalBytes` 和 `diskTotalBytes`，类型均为 `number | null`。单项采集失败或容量不可用时用 `null` 表示。磁盘合计为 `0` 时后端也返回 `null`。内存查询成功时直接透传采集值，因此采集库若返回 `0`，接口仍会返回 `0`。前端可继续以 `null` 触发“暂不可用”，现有 `formatBytes` 已处理这一情况。整次采集取消或超时时，调用返回错误。参见[系统信息模型](../../internal/systeminfo/model.go)、[采集实现](../../internal/systeminfo/collector.go)和[生成接口](../../src/mygo.ts)。
- `[已解决]` **系统代理探测状态字段语义**。现有字段可以支撑文案调整：
  - `settingsAvailable === true` 且 `settings.length === 0` 表示 macOS 未启用当前支持展示的 HTTP、HTTPS、SOCKS、自动配置和自动发现设置。`settingsAvailable === false` 表示当前平台未提供系统配置列表，此时仍可展示路由结果。macOS 配置读取失败时，整个调用返回错误。
  - `http.status` 和 `https.status` 分别描述访问 `example.com` 的两种协议路由。`direct` 可展示为“此地址直连”，也可能由代理绕过规则或 `NO_PROXY` 触发。`error` 可展示为“无法判断此地址如何连接”，它覆盖路由解析返回的各类错误。`proxy` 表示已解析出代理地址，路由查询本身只解析连接方式。两种协议的结果可以不同，代理地址也可能来自应用启动时的环境变量。
  - 系统配置和路由可同时展示。例如，macOS 未启用系统代理设置时，应用仍可能通过环境变量使用代理。参见[系统代理路由实现](../../internal/proxy/network.go)、[macOS 配置读取](../../internal/proxy/system_darwin.go)和[其他平台配置约定](../../internal/proxy/system_other.go)。

## 接口变更通知

- **原生开发工具页**在 `feat/workspace-terminal` 接入现有工具检测、渠道目录和任务接口，共用 PowerShell 7 等全局工具的就绪判定。原生应用入口复用同一个 Shell PATH 服务，适用的全局工具在两种作用范围下均可配置。整改后独立全量复审已核对 Go 契约，生成绑定与基线一致。[工具契约](../../ARCHITECTURE.md#本机工具安装) · [阶段三记录](../../MYGO_UI_MIGRATION_DESIGN.md#阶段-3-业务页面)
- **原生工作区终端**在 `feat/workspace-terminal` 通过 `workspaceterminal.OpenWorkspace` 接收交付通知，和现有 Web Channel 入口共用工作区核验与平台启动流程。Web 绑定签名保持原样。macOS arm64 和 Windows amd64 构建通过，宿主授权及开窗待实机核对。[工作区终端契约](../../ARCHITECTURE.md#工作区终端)
- **原生系统代理刷新**在 `feat/workspace-terminal` 由原生设置页直接调用 `proxy.ReadSystemInfo`。显式刷新重新读取平台设置和路由，Web 绑定沿用现有签名和缓存行为。Go 静态检查、macOS arm64 和 Windows amd64 构建通过。 [阶段三记录](../../MYGO_UI_MIGRATION_DESIGN.md#阶段-3-首批验证记录)

- `[已解决]` **工作区终端选择**。设置页调用 `WorkspaceTerminalService.getSettings()` 和 `saveTerminal(id)`。`open(project, handoff)` 使用后端保存的宿主，在交付前通过请求专属 Channel 报告宿主名称。前端已接入该状态，准备阶段可取消，交付阶段等待结果。绑定生成和两端构建通过，iTerm2 授权阶段待实机验收。 [生成绑定](../../src/mygo.ts) · [工作区终端契约](../../ARCHITECTURE.md#工作区终端)
- `[已解决]` **macOS 工作区终端**。前端在 macOS 与 Windows 共用页头「终端」按钮和 `WorkspaceTerminalService.open(project, handoff)` 调用。后端根据已选的 macOS 宿主打开工作区会话并设置 PATH，交付阶段的错误由现有通知展示。 [工作区终端契约](../../ARCHITECTURE.md#工作区终端)
- `[已解决]` **Windows 工作区终端**。页头「终端」按钮通过共用的启动绑定打开当前工作区。准备阶段可取消，交付阶段等待结果。成功时关闭通知，由终端窗口反馈，失败时显示后端错误。 [生成绑定](../../src/mygo.ts) · [工作区终端契约](../../ARCHITECTURE.md#工作区终端)
- `[已解决]` **Windows 工作区 PortableGit**。`getScopedToolInstallOptions()` 在受支持的 Windows 主机为 Git 返回 `portable_git`。现有按工作区检测与任务接口提供安装、更新、卸载和取消。前端已接入生成渠道类型，使用检测的 `cmd/git.exe` 路径显示可复制的 `cmd` 目录，更新和卸载的保留目录见任务日志。[Git 工作区契约](../../ARCHITECTURE.md#windows-工作区-portablegit)
- `[已解决]` **工作区 Node.js LTS 切换**。`detectScopedTool("node", project, refresh)` 返回 LTS 主版本、首装默认值、可切回的上一版本或备份问题。前端已展示 `workspaceNode.previousIssue` 并可主动刷新重新核验备份。版本操作通过 `startWorkspaceNodeAction(project, action, major, projectRevision)` 提交，任务仍按 `(node, project)` 读取和取消。见[生成绑定](../../src/mygo.ts)和[前端接入](frontend.md#工作区-nodejs-lts-切换)。
- `[已解决]` **工作区 Python**。`detectScopedTool("python", project, refresh)` 返回状态、候选、已保留的环境和修订号，主动刷新同时复检工作区 uv。`startWorkspacePythonAction(project, action, targetID, projectRevision)` 用同一个入口提交：创建或新建版本后切换传构建 ID，移除传空串，恢复或删除备份传备份 ID。新增能力已接入[生成绑定](../../src/mygo.ts)及前端；恢复与删除不依赖 uv，备份无可信记录时不接管。见[行为契约](../../ARCHITECTURE.md#工作区-python)。
- PR #6 保持公共方法签名，生成类型新增 `PathStatus.backupPath?: string`。PR #7 已完成前端适配。
- `[已解决]` **使用默认工作区**。[作用范围菜单](../../src/features/workspace/scope-switcher.tsx)仅在用户点击时调用 `ProjectDialog.ensureDefaultDirectory.with({ signal })()`；已列为当前或最近目录时不重复显示入口。[作用范围状态](../../src/features/workspace/environment-scope.tsx)仅在请求仍有效时保存后端返回的规范绝对路径并切换；切回全局会取消请求并忽略迟到结果，失败时保留当前环境并提示。启动恢复仍只校验，不自动创建。后端已核对生成绑定、菜单、请求状态和保存路径；前端构建与验证范围见[前端记录](frontend.md#变更与交接说明)。
- **jq / GitHub CLI 工作区安装**。`getScopedToolInstallOptions()` 在 macOS、Linux 和 Windows 的 amd64／arm64 返回 `jq`、`gh` 的 `github_release`。已核对现有卡片沿用工作区安装、替换确认、更新和卸载，切回全局后恢复原检测和渠道；工作区中只支持全局安装的工具会提示操作目标。GitHub CLI 安装只管理 `gh` 可执行文件，不改变其登录配置。见[全量复审与验证](../../BACKEND_REVIEW.md#jq-与-github-cli-工作区安装全量复审)。
- **工作区 Node.js 和 npm**。`node_release` 在 macOS 13.5+、Windows 10+、Ubuntu 20.04+ 的 amd64／arm64 为两张卡片返回工作区能力；对同一工作区使用同一任务和修订号，前端从 Node.js 卡片提交。更新、卸载保留旧目录，位置见任务输出。生成绑定只扩展 `InstallChannel`；全局调用语义不变。详情见[行为契约](../../ARCHITECTURE.md#工作区-nodejs-和-npm)及[复审与验证](../../BACKEND_REVIEW.md#工作区-nodejs-与-npm)。

## 工作区 Python 前端复审交接

- `[已解决]` **工作区 Python 前端专项复审**。`feat/workspace-python` 上的[前端交接](frontend.md#工作区-python)已确认两项修复：新任务返回前只显示等待输出，取消时保留当前任务日志；检测重试期间保留提示区和按钮。后端复核确认仍沿用原有任务、刷新和生成绑定。`bun run build:web` 与 `git diff --check` 通过，详见[复审记录](../../FRONTEND_UI_REVIEW.md#工作区-python)。
- 前后端下一步按[验收计划](../../WORKSPACE_PYTHON_DESIGN.md#验收)推进 macOS、Windows、Ubuntu 实机验收。备份操作按检测时的目录身份复核；删除在原受管容器内保留待删除状态，不能跨挂载点。备份独立限时，读取不全时仍可使用活动环境的结果。

## 工作区 pnpm 前端独立审查

- `[已解决]` **工作区 pnpm 前端独立审查**。`feat/workspace-pnpm` 已完成前端独立审查及后端复核。取消按钮遵循任务的运行状态及后端可取消标记；卡片和弹窗仅在当前检测已返回且提供核验后的原目录路径时允许复制。刷新中或检测调用失败时保留上次结果，但隐藏恢复路径的复制操作。见[前端记录](frontend.md#变更与交接说明)和[复审与验证](../../BACKEND_REVIEW.md#工作区-pnpm-与共用目录发布)。
- **接口和任务**：[生成绑定](../../src/mygo.ts)只给 `InstallChannel` 新增 `pnpm_release`，现有方法签名不变。前端通过现有的[开发工具页](../../src/features/devtools/dev-tools-page.tsx)、[卡片](../../src/features/devtools/tool-card.tsx)和[任务弹窗](../../src/features/devtools/tool-install-action.tsx)处理安装与维护。任务按工具与目录隔离，提交时使用对应的 `projectRevision`。两段下载显示阶段文案，关闭弹窗不取消任务；卸载保留旧目录，位置见任务输出。

## ripgrep 工作区安装

- `[已解决]` **ripgrep 工作区安装与维护**。macOS、Linux、Windows 的 amd64 和 arm64 平台通过工作区选项启用 `github_release` 渠道。入口为 `<工作区>/.local/bin/rg`，Windows 为 `rg.exe`。检测状态与 uv 相同，`unverified` 只提供明确替换，`execution_blocked` 仍可卸载。
- `[已解决]` **替换 `projectRevision` 固定与重确认**。[安装弹窗](../../src/features/devtools/tool-install-action.tsx)在检测不可用时禁止替换并保留原版本；恢复为不同版本时，要求用户点击「重新确认」后才允许提交。关闭弹窗或切换工具、工作区时重置。已核对 `unverified(A) → failed / project_unavailable → unverified(B)` 的状态和参数传递：前端确认后提交 B，后端按工具和工作区取得该版本的 `unverified` 快照。uv 和 ripgrep 共用此流程。
- **后端快照**。待替换入口的内容变化会产生新的 `projectRevision`，即使文件元数据保持不变。后端会在下载前验证快照，并在保存安装记录前验证实际移走的入口；发现变化就拒绝或回退。前端继续提交用户确认的版本，绑定签名和类型不变。
- **绑定与刷新**。现有方法签名保持兼容。前端按工具和作用域匹配 `events.toolEntriesChanged` 的 `{ tool, project }`，空作用域表示全局。旧 `uvEntriesChanged` 保留兼容。参见[生成绑定](../../src/mygo.ts)和[前端订阅](../../src/features/devtools/tool-card.tsx)。
- **复审与验证**。后端快照修复通过 `go vet ./...`、macOS／Linux／Windows 的 amd64 和 arm64 开发工具包构建；[前端修复](frontend.md)通过 `bun run typecheck`，差异检查通过。复审与验证范围见[后端审查记录](../../BACKEND_REVIEW.md#工作区-ripgrep-分支复审)。
