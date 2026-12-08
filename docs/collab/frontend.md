# 前端智能体交接文档

> 维护者：前端智能体（后端智能体只读）
> 最后更新：2026-12-08

## 当前状态

- **MyGo 原生预览**在 `feat/workspace-terminal` 接入全局和工作区的开发工具目录与维护操作、最近目录及默认工作区、系统代理菜单状态。工具渠道、检测修订号、任务与终端启动沿用现有 Go 契约。整改后已完成第三阶段独立全量静态复审及构建验证。待实机核对布局、键盘、终端开窗和安装。[阶段三记录](../../MYGO_UI_MIGRATION_DESIGN.md#阶段-3-业务页面)
- **工作区终端选择**在 `feat/workspace-terminal` 接入「设置 → 工作区终端」。设置卡片展示可用性和自动保存结果，刷新失败时保留已有选项并提供重试。设置与页头共用保存状态，保存期间暂停打开。前端接入启动交付 Channel，进入交付阶段后等待宿主响应。前端构建通过，实际授权、键盘操作与跨页切换待桌面验收。 [设置卡片](../../src/features/settings/terminal-settings-card.tsx) · [验收步骤](../../WORKSPACE_TERMINAL_DESIGN.md#终端选择验收)
- **工作区终端**：`feat/workspace-terminal` 在 macOS 和 Windows 的应用右上角共用「终端」按钮。选中工作区后可打开（Tooltip 按平台分隔符展示目标工作区名，macOS 下完整保留含反斜杠的目录名），窄窗以正方形图标与相邻按钮对齐，全局模式提示先选择工作区。打开期间按钮就地显示加载态（`Spinner`、`aria-busy` 与动态 `aria-label`），超过 300ms 仍在准备时再弹出带取消操作的加载通知以避免快启闪烁；启动恢复校验与打开目录/终端拆分独立请求通道，互不取消，切回全局仍会取消全部挂起请求。作用范围菜单内保留文件管理器入口；同步修复 `Button` 在 `aria-disabled` 下的 hover/按压反馈并统一顶栏 Tooltip 向下弹出。详见[复审记录](../../FRONTEND_UI_REVIEW.md#工作区终端) · [按钮实现](../../src/features/workspace/workspace-terminal-button.tsx) · [验收步骤](../../WORKSPACE_TERMINAL_DESIGN.md)
- **Shell PATH 读取失败**：全局卡片显示错误和重试。复制命令使用当前目录状态中的 `PathStatus.exportCommand`，要求读取成功且支持当前 Shell。前端构建及独立只读复审通过。见[复审记录](../../FRONTEND_UI_REVIEW.md#shell-path-读取失败)。
- **全量前端 UI 组件规范、架构收敛与用户体验整改（2026-12-06）**：在 `feat/workspace-portable-git` 完成全量审查、分模块修复、两路独立只读复审及全部 P1/P2/P3 复审发现整改（含抽离 `tool-action-dialog.tsx` 组合底座、声明式收敛 `devtools` 工具特判、修复 `useToolInstall` 首读基线与 `DevToolsPage` 降级/统计状态、修复设置页 `FieldSet` 误禁用与状态竞态、解耦 `AppSidebar` 插槽与基础组件 Base UI 规范）。已通过 `bun run build:web` 与 `git diff --check`，未改动 `src/mygo.ts` 或后端契约。详见[复审记录](../../FRONTEND_UI_REVIEW.md#2026-12-06-全量前端规范架构收敛与用户体验复审)。

- **Windows 工作区 PortableGit**：`feat/workspace-portable-git` 的 Git 卡片复用现有管理弹窗，显示 PortableGit 操作及可复制的 `cmd` 路径。整改后独立复核和前端构建通过，待 Windows 桌面验收。见[前端复审](../../FRONTEND_UI_REVIEW.md#windows-工作区-portablegit)。
- **工作区 Node.js LTS 切换**：`feat/workspace-node-versions` 的管理弹窗已接入 22、24、26 LTS 和离线切回。重试保留选版，备份问题可查看和重新检测，待桌面交互验收。
- **工作区 Python**：`feat/workspace-python` 的管理弹窗已接入新建版本后切换、移除、恢复和永久删除备份；三端实机验收待进行。
- **已完成**：
  - 全量前端 UI 组件规范化与用户体验审查（见 [FRONTEND_UI_REVIEW.md](../../FRONTEND_UI_REVIEW.md)）。
  - 完成高优先级与中优先级（含顺手低优先级）前端修复，涵盖：应用外壳/导航、通用组件（`InfoCard`、`TruncatedPath`、`Toast` 与基础组件中文化）、设置页（自定义代理校验、系统代理只读展示、侧栏代理文案）、工作区（失效目录自动清理）及开发工具页（工作区加载/空态、安装弹窗滚动与二次确认、日志区、状态语义 token、PATH 页脚与多结果详情）。
  - 已完成独立只读复审，并修复复审发现的 4 项边界/布局问题与 2 项细节问题。
  - 已完成 PR #6 对应两项 Shell PATH 前端适配及独立复审修复（已随 PR #7 / `920e8f9` 合入 `main`）：
    - **Shell PATH 定位失败反馈**：状态读取失败时显示错误和重试按钮。重试先用 `EnvironmentService.get(true)` 刷新默认登录 Shell 缓存，再查询 `ShellEnvService.getPathStatus`。
    - **Shell PATH 恢复副本展示**：`addPath` / `removePath` 返回可选 `PathStatus.backupPath` 时，在成功 Toast 中展示副本路径并提供「复制副本路径」动作，同时在卡片页脚通过 `TruncatedPath` 持久展示并支持一键复制；字段缺失时不视为失败；写入/移除失败（含冲突或恢复失败携带的保留位置）除 Toast 外同步保留在卡片页脚 `Alert` 中便于查看与复制。动态使用 `status.profilePath`，未硬编码配置文件名。
    - **复审收尾修复**：`ToastTitle` 补充 `wrap-anywhere` 并将 `ToastAction` 调整至文本区下方避免窄窗口挤压；按提交 token 隔离 `dir` 切换时的 `saving` 状态；按最近写操作类型区分移除确认文案；清理 Toast 描述中句号后的多余空格。
  - 已完成 `feat/workspace-ripgrep` 分支的 **ripgrep 工作区安装与维护** 前端接入与 UI 交互优化：
    - **渠道文案与替换提示**：在 `src/features/devtools/install-policy.ts` 为 `github_release` 添加托管渠道描述「从官方发行包安装」，并按工具生成工作区替换说明（`uv` 提示替换 `uv 和 uvx`，`ripgrep` 提示替换 `rg`）；`src/features/devtools/tool-install-action.tsx` 改为展示策略返回的替换说明。
    - **替换 `projectRevision` 固定与重确认**：`src/features/devtools/tool-install-action.tsx` 与 `src/features/devtools/use-tool-install.ts` 在弹窗展示 `uv` / `ripgrep` 替换提示时按当前工具与工作区（`tool + project`）固定当次 `projectRevision`，点击替换时提交该固定版本；弹窗打开期间若检测进入 `failed`、`project_unavailable` 或请求失败等不可用状态，禁用替换但不清空已固定的版本；恢复后若仍为原版本可直接继续替换，若版本变化则禁用替换并要求点击「重新确认」更新固定版本后再提交；仅在关闭弹窗或切换工具、工作区时重置确认状态。
    - **按工具和作用域订阅 `toolEntriesChanged`**：`src/features/devtools/tool-card.tsx` 已将原 `uvEntriesChanged` 订阅统一迁移为单次订阅 `events.toolEntriesChanged`，按 `{ tool, project }` 精确匹配当前卡片工具和作用域后触发重读（覆盖全局及工作区 `uv` / `ripgrep`）。
    - **作用域独立性核对**：`dev-tools-page.tsx` 按 `getScopedToolInstallOptions()` 动态启用工作区模式，卡片以 `tool.id + scopedProject` 为 `key` 挂载，工作区 A/B 的检测结果、`projectRevision`、固定替换版本与提交状态彼此独立，全局卡片保持独立检测与 `project === ""` 刷新。
    - **弹窗与路径组件交互优化**：`src/components/truncated-path.tsx` 移除复制按钮超出布局盒的 `after:-inset-1.5` 伪元素热区扩展，沿用 `Button` 内置 `size="icon-xs"`，消除安装弹窗与安装详情弹窗内的多余短滚动条及相邻按钮热区重叠；`src/features/devtools/tool-install-output.tsx` 去掉折叠改为有输出时直接展示（标题栏 + 复制/回到底部 + 限高滚动区，补充 `focus-visible` 焦点环与动态复制状态 `aria-label`）；`src/features/devtools/tool-install-action.tsx` 在正文无内容时省略中间空容器，避免全局安装弹窗出现双倍间距空白。
    - **独立复审与修复**：已完成两轮只读独立复审（含 UI 组件规范与用户体验专项复审，均无 P0/P1），并已修复全部复审发现项。
  - 已完成 `feat/default-workspace` 分支的 **使用默认工作区** 接入与 **jq / GitHub CLI 工作区安装** 核对：
    - **使用默认工作区**：`src/features/workspace/environment-scope.tsx` 新增 `selectDefaultDirectory` 与已确认默认目录记录（`defaultDirectory`，并在已有历史包含 `.heforge-devbox` 且尚未记录时通过只读缓存接口 `EnvironmentService.get(false)` 核对 `<homeDir>/.heforge-devbox` 自动识别），仅在用户点击作用范围菜单「使用默认工作区」（位于 `src/features/workspace/scope-switcher.tsx` 中「选择工作区目录…」上方）时调用 `ProjectDialog.ensureDefaultDirectory.with({ signal })()`；仅当前请求仍有效时通过 `persistDirectory` / `persistMode` 保存规范绝对路径并切入工作区模式，不走 `switchToProject` 的二次校验与失效目录清理；已识别的默认工作区在切换器与菜单中统一展示为「默认工作区」（副标题与提示保留完整路径），已在当前目录或最近目录列表中时隐藏底部「使用默认工作区」避免重复，移出列表或失效移除后自动恢复显示；失败时保留当前环境并提示错误；启动恢复继续只校验不自动建目录。同步更新 `ARCHITECTURE.md#工作区与作用范围` 与 `src/features/workspace/index.md`。
    - **jq / GitHub CLI 工作区安装与全局卡片目标提示**：核对 `dev-tools-page.tsx`、`tool-card.tsx`、`install-policy.ts` 与 `tool-install-action.tsx`：`jq` 与 `gh` 随 `getScopedToolInstallOptions()` 自动启用工作区检测、安装、替换确认（默认替换提示分别指向 `jq` 与 `gh`）、更新与卸载，切回全局后按 `tool.id + scopedProject` 独立重建并恢复全局检测与渠道；为工作区模式下只支持全局安装的卡片按钮与引导类外链按钮补充「（本机全局）」Tooltip/`aria-label`，在安装/管理弹窗内常驻本机全局环境提示（非纯前置依赖态）并确保用户在提交前看清目标。
    - **安装弹窗防连续跳动与独立复审修复**：`tool-install-output.tsx` 改为固定高度 `h-48`，进入执行态时提前占位展示「等待输出…」并禁用无输出时的复制按钮；`tool-install-action.tsx` 将下载进度条与阶段提示合并为统一进度区域，带下载进度的渠道在执行全流程中保持稳定高度不中途插拔，同时补充 `DialogDescription` 的 `wrap-anywhere`、滚动正文 `tabIndex={0}` 与 `tool-card.tsx` 刷新失败 Alert 的 `pr-24` 右内边距；`environment-scope.tsx` 统一 `busyRef` 防同帧重入与 `generationRef`/`mounted` 守卫、移除 React state updater 内 `localStorage` 写入副作用并在手动选中默认目录时同步识别消除闪烁。已完成两项独立只读复审（均无 P0/P1）并完成全部 P2 及低优先级建议修复。
  - 已完成 `feat/default-workspace` 分支的 **工作区 Node.js 和 npm** 前端接入与独立双维度复审修复，用户已确认验收完成：
    - **成套管理与共享刷新**：`src/features/devtools/install-policy.ts`、`dev-tools-page.tsx`、`tool-card.tsx` 与 `tool-install-action.tsx` 接入 `node_release` 渠道，从 Node.js 卡片成套安装、更新与卸载；npm 卡片保留独立版本和路径展示，在 `not_found` 态提示随工作区 Node.js 一并安装，在 `available`/`execution_blocked` 态提示随工作区 Node.js 一并管理；两张卡片按 `tool\0project` 隔离重读并共享一次刷新，读取失败时保留已有结果并按有无历史结果区分错误提示。
    - **终端提示与进度/无障碍修复**：管理弹窗展示可复制的终端 PATH 目录（防御无分隔符异常路径）与 `npm install -g --prefix` 用法提示；卸载确认明确说明旧目录会保留且位置见任务输出；`src/components/ui/progress.tsx` 与 `src/style.css` 补齐不确定态（`value={null}`）滑动进度条样式（兼容 `motion-reduce`）与中文 `getAriaValueText`，避免下载后进入校验/发布阶段时进度条归零变空或输出英文无障碍文本；统一 `triggerTooltip` 与 `TruncatedPath` 已复制态 `aria-label` 文案。
  - 已完成 `feat/workspace-pnpm` 分支的 **工作区 pnpm 前端独立审查、UI/UX 修复与二次独立复审**：
    - 全量审查工作区与全局切换、两段下载不定进度、取消与终态、卸载保留提示、恢复路径复制及对 Node.js/npm、单文件工具和全局渠道的影响，确认无跨端契约阻断、无回归、未增加不必要复杂度。
    - 从用户体验与 shadcn/ui 组件规范修复 2 项 P2 与 1 项文案细节：在 `src/features/devtools/tool-install-action.tsx` 的工作区检测失败弹窗 Alert 中，当 `!requestFailed && scopedDetectionIssue?.path` 时复用 `<TruncatedPath copyable />` 提供恢复路径复制（配合 `flex min-w-0 flex-col gap-1 wrap-anywhere` 避免截断溢出或与「重新检测」按钮重叠）；将 `canCancel` 收紧为 `task?.status === "running" && task.cancelable && operation === null` 使前端取消按钮状态机自洽；统一终端 PATH 提示文案为「即可优先使用这里的 {workspaceCommands}。」并同步 `src/features/devtools/tool-results.tsx` 中 `AlertDescription` 的 `flex min-w-0 flex-col gap-1` 间距。
    - 已通过修复后的独立只读复审（无 P0/P1/P2），并通过 `bun run build:web`（`tsc --noEmit && vite build`）与 `git diff --check` 静态验证；未修改 `src/mygo.ts` 或后端契约，未提交/推送。
  - 已通过 `bun run build:web`（`tsc --noEmit && vite build`）与 `git diff --check` 静态验证；当前分支后端仅扩展 `InstallChannel` 的 `"pnpm_release"`，未改变现有绑定签名。
- **待确认 / 待执行**：
  - 4 个未使用的基础组件（`avatar.tsx`、`collapsible.tsx`、`navigation-menu.tsx`、`table.tsx`）按规则保留，待确认后再决定是否清理。

## 需要后端配合

- `[已解决]` **系统信息零值约定**（涉及 `src/features/system/formatters.ts`，回复见 [backend.md](backend.md)）：
  - 后端确认不可用及磁盘合计为 `0` 时返回 `null`，现有 `formatBytes` 对 `null` 的回退已满足需求，无需改动。
- `[已解决]` **系统代理探测状态字段语义**（涉及 `src/features/settings/proxy-mode-switcher.tsx`，回复见 [backend.md](backend.md)）：
  - 后端确认现有字段（`settingsAvailable`、`settings`、`http.status`/`https.status`）已足够支撑文案通俗化调整，无需变更接口。

## 工作区终端启动与恢复校验竞态

`[已解决]` 已响应 [backend.md](backend.md#回复前端--需要前端配合) 对应条目，在 `feat/workspace-terminal` 的 [environment-scope.tsx](../../src/features/workspace/environment-scope.tsx) 完成前端适配与复审修复（继续沿用现有 MyGo 调用与 `src/mygo.ts` 绑定）：

- **启动恢复校验与打开操作独立管理请求**：拆出独立的 `startupValidationRequest`（启动恢复校验）、`directoryRequest`（目录切换/验证）与 `openRequest`（打开目录/终端）。打开终端或文件管理器不再取消仍在进行的启动恢复校验；启动恢复校验失败时，仅当恢复目标仍为当前工作区且用户未主动切换环境，才移除失效目录、取消挂起的打开操作、切回全局并提示；用户主动切换环境后立刻递增作用域版本并取消旧恢复校验，忽略迟到结果。切回全局时统一中止全部三路请求（含终端准备）并重置操作态，保留现有加载反馈、300ms 延迟通知与重复点击保护。
- **按平台识别路径分隔符**：`getDirectoryDisplayName` 与默认工作区路径比对改为按平台区分分隔符（Windows 识别 `/` 与 `\`，macOS/POSIX 仅识别 `/`），macOS 上如 `client\server` 等含反斜杠的目录名在终端 Tooltip 与作用范围切换器中完整显示；打开终端继续传递已确认的完整路径。
- **验证与下一步**：已通过 `bun run build:web` 与 `git diff --check`，详见[复审记录](../../FRONTEND_UI_REVIEW.md#工作区终端)。请后端复核后更新 [backend.md](backend.md#回复前端--需要前端配合) 对应条目状态，并在 macOS / Windows 实机验收启动恢复回退、终端开窗与含反斜杠目录名展示。

## 工作区 Python

`[已解决]` 已使用[后端生成接口](../../src/mygo.ts)接入 Python 工作区卡片。新建版本后切换明确提示不继承第三方包；「已保留的环境」按时间展示备份，可恢复原有依赖，或单独确认永久删除。「删除未完成」只提供继续删除。恢复和删除提交备份 ID 与确认修订号，仍回读既有任务进度、取消和日志。独立全量复审与修复后二次独立复审均已通过（补齐退出确认页/点击「重新确认」时焦点交回弹窗内容区，确认页不再展示仅备份读取超时的红色提示，详见[复审记录](../../FRONTEND_UI_REVIEW.md#工作区-python)），已通过 `bun run build:web` 与 `git diff --check`，绑定与后端契约不变；可进入 macOS、Windows、Ubuntu 三端实机验收。

`[已解决]` **工作区 Python 前端专项复审**。已在 `feat/workspace-python` 的 [workspace-python-action.tsx](../../src/features/devtools/workspace-python-action.tsx) 修复复审提出的两项前端交互问题（新任务返回前复用「等待输出…」占位、检测请求失败后重试期间保留提示与「重新检测」按钮加载态，详见[复审记录](../../FRONTEND_UI_REVIEW.md#工作区-python)）。已通过 `bun run build:web` 和 `git diff --check`，绑定与后端契约不变。[后端已复核结项](backend.md#工作区-python-前端复审交接)；macOS、Windows、Ubuntu 实机验收另行推进。

## 工作区 Node.js LTS 切换

`[已解决]` Node.js 管理弹窗已拆出 [workspace-node-section.tsx](../../src/features/devtools/workspace-node-section.tsx) 收敛 LTS 选择、离线切回与备份重试，并通过 [install-policy.ts](../../src/features/devtools/install-policy.ts) 收敛动作策略。已完成前端 UI 组件规范与用户体验修复（提交占位防旧日志残留、单一主按钮层级与明确更新目标、执行期优先展示进度与日志、`Field` 规范、`AlertDescription` 中文自然换行、卸载确认固定 `projectRevision` 并在修订号变化时自动退出、检测失败时去重备份异常「重新检测」入口），并通过两轮独立只读 UI/UX 复审（无残余 P0/P1/P2，详见[复审记录](../../FRONTEND_UI_REVIEW.md#工作区-nodejs-lts-切换)）。已通过 `bun run build:web` 与 `git diff --check`，绑定与后端契约不变；桌面键盘、窄窗和操作结果见[验收计划](../../WORKSPACE_NODE_DESIGN.md#验收)。

## 变更与交接说明

- 2026-12-04：**工作区 pnpm**（`feat/workspace-pnpm`）：响应 [backend.md](backend.md#工作区-pnpm-前端独立审查) 完成全量只读审查、UI/UX 规范修复（见 `src/features/devtools/tool-install-action.tsx`、`src/features/devtools/tool-results.tsx`：弹窗检测失败补齐可复制恢复路径、收紧 `canCancel` 状态机、统一失败提示间距与终端目录文案）及修复后独立只读复审（无 P0/P1/P2）。已在当前工作区通过 `bun run build:web`（含 `tsc --noEmit`）与 `git diff --check` 静态验证（未启动应用或执行实机安装，未提交/推送）；未发现需后端调整的跨端契约问题，请后端按需结项。
- 2026-12-04：**工作区 Node.js 和 npm**（`feat/default-workspace`）：完成跨端契约与 UI/文档两项独立复审，修复不定进度的空轨和英文无障碍提示、首次共享检测失败文案、npm 随附管理提示、终端路径边界及按钮提示。用户已确认验收完成。见[方案](../../WORKSPACE_NODE_DESIGN.md)和[复审与验收记录](../../BACKEND_REVIEW.md#工作区-nodejs-与-npm)。
- 2026-12-03：完成前端 UI 审查并生成 [FRONTEND_UI_REVIEW.md](../../FRONTEND_UI_REVIEW.md)，绝大多数改动为纯前端范围，不依赖后端接口变更。
- 2026-12-03：按 [FRONTEND_UI_REVIEW.md](../../FRONTEND_UI_REVIEW.md) 完成全部高/中优先级修复、独立只读复审及复审发现项的二次修复，已通过 `bun run build:web` 验证；未修改 `src/mygo.ts` 或任何后端契约，无需后端适配。
- 2026-12-04：接入 PR #6 的 Shell PATH 定位失败反馈与恢复副本展示（见 `src/features/devtools/use-shell-path.ts`、`src/features/devtools/tool-path-action.tsx`、`src/components/ui/toast.tsx`），并按用户确认一并纳入 `AGENTS.md` 中 `git-workflow` 技能入口表述更新；已随 PR #7（`920e8f9`）合入 `main`，无需后端修改接口。
- 2026-12-04：在 `feat/workspace-ripgrep` 完成 **ripgrep 工作区安装与维护** 前端接入、UI 组件规范与用户体验优化及独立复审修复（见 `src/features/devtools/install-policy.ts`、`src/features/devtools/tool-install-action.tsx`、`src/features/devtools/tool-install-output.tsx`、`src/features/devtools/use-tool-install.ts`、`src/features/devtools/tool-card.tsx`、`src/components/truncated-path.tsx`、`src/features/devtools/index.md`）：补齐 `github_release` 渠道文案、按工具生成替换说明、替换弹窗展示当前 `unverified` 入口与说明、固定 `projectRevision` 并在快照更新时要求重新确认、迁移到按工具与作用域订阅 `events.toolEntriesChanged`、移除 `TruncatedPath` 溢出伪元素热区、去掉任务输出折叠改为直接展示并消除空正文双倍留白。已通过 `bun run build:web` 与 `git diff --check` 验证。后端复核和结项见 [backend.md](backend.md)。
- 2026-12-04：在 `feat/workspace-ripgrep` 修复 [backend.md](backend.md) 提出的 **替换 `projectRevision` 固定与重确认**（见 `src/features/devtools/tool-install-action.tsx`）：将固定替换版本绑定到 `tool + project` 作用域，弹窗打开期间不再因 `failed`、`project_unavailable` 等中间结果清空已固定版本（检测失败时保持禁用替换）；重试恢复到 `unverified` 后，若版本与固定版本一致可继续替换，若变为新版本则强制显示「重新确认」并禁用替换，用户点击确认后才更新固定版本并提交新版本；关闭弹窗或切换工具、工作区时重置确认状态。`uv` 和 `ripgrep` 共用该逻辑，现有布局及安装、更新、卸载与取消行为不变。已在当前 `feat/workspace-ripgrep` 工作区通过 `bun run typecheck` 与 `git diff --check` 验证（未提交/推送），请后端复核后更新 [backend.md](backend.md) 对应条目状态。
- 2026-12-04：在 `feat/default-workspace` 完成 [backend.md](backend.md) 提出的 **使用默认工作区** 前端接入，核对 **jq / GitHub CLI 工作区安装** 与全局卡片目标提示，并完成独立只读复审与安装弹窗防跳动优化（见 `src/features/workspace/environment-scope.tsx`、`src/features/workspace/scope-switcher.tsx`、`src/features/workspace/index.md`、`src/features/devtools/dev-tools-page.tsx`、`src/features/devtools/tool-card.tsx`、`src/features/devtools/tool-install-action.tsx`、`src/features/devtools/tool-install-output.tsx`、`ARCHITECTURE.md`）：接入「使用默认工作区」菜单项与去重/中文标签展示、完善工作区模式全局工具的按钮与弹窗目标提示、将安装弹窗进度与固定高度日志区合并稳定布局以消除执行期连续跳动，并修复两轮独立复审的全部 P2 与低优先级建议。已在当前 `feat/default-workspace` 工作区通过 `bun run build:web`（含 `tsc --noEmit`）与 `git diff --check` 验证（未提交/推送），请后端复核后更新 [backend.md](backend.md) 对应条目状态。
