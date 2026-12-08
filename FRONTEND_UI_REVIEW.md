# 前端 UI 组件规范化与用户体验审查交接文档

> 审查日期：2026-12-03
> 审查范围：`src/` 全量前端页面、业务组件、通用组件与 `src/components/ui/`
> 审查基准：`AGENTS.md` UI 规范、`components.json`（`base-nova` / Base UI / Tailwind v4 / lucide）及桌面端交互体验
> 当前状态：**已完成修复与独立复审**（高/中优先级及顺手低优先级项均已落地，复审发现的 4 项边界/布局问题与 2 项细节已一并修复，并通过 `bun run build:web` 验证；`avatar.tsx`、`navigation-menu.tsx`、`table.tsx` 三个未用基础组件按规则保留待确认）

## 总体结论

现有前端基础较为规范：未出现 `space-y-*`、手动 `dark:` 覆盖、Base UI `asChild` 混用等常见违规，大部分按钮图标也正确使用了 `data-icon`。当前待改进项主要集中在：

1. 异常与边界状态下的用户体验（加载占位、弹窗高度溢出、二次确认、错误反馈）
2. 部分 shadcn/ui 组件组合不够标准（`AlertAction`、`CardFooter`、`Field` 无效态、`DropdownMenuGroup`、`Spinner`）
3. 文案通俗化、无障碍中文一致性及少量未使用的 UI 组件清理

---

## 一、高优先级（优先修复）

### 1. 开发工具页：工作区模式下加载/失败时主体空白且顶部计数误导
- **涉及文件**：`src/features/devtools/dev-tools-page.tsx`（L96, L126, L185-190, L209-213, L281-291）
- **现状问题**：
  - 工作区模式（`isProjectScope === true`）下，安装选项加载中或请求失败时（`optionsResolved === false`），下方工具卡片均不渲染，主体完全空白。
  - 此时 `ToolCard` 未挂载，`detectingAny` 为 `false`，顶部仍显示“已就绪 0 / N 项工具”，误导用户以为检测已完成且全未安装。
- **修改建议**：
  - 加载中时顶部提示“正在读取工作区工具信息…”，主体用 `Skeleton` 渲染卡片占位。
  - 读取失败且 `!optionsResolved` 时，使用已安装的 `Empty` 组件说明无法加载并提供重试入口（或降级展示工具检测卡片、仅禁用安装入口）。

### 2. 开发工具安装弹窗：内容较多时缺少最大高度与内部滚动
- **涉及文件**：`src/features/devtools/tool-install-action.tsx`（L275-291, L385-498）
- **现状问题**：
  - 未像 `src/features/devtools/tool-results.tsx:64` 那样限制弹窗高度与滚动。安装失败自动展开日志并叠加错误 `Alert`、进度条、帮助链接时，在较矮窗口下头部标题或底部 `DialogFooter` 会被裁切出视口。
- **修改建议**：
  - 给 `DialogContent` 增加 `max-h-[calc(100dvh-2rem)]` 及 grid 行布局，让中间内容容器 `min-h-0 overflow-y-auto`，固定头部和底部操作按钮。

### 3. 设置页：自定义代理地址缺少前置校验与 `Field` 无效态语义
- **涉及文件**：
  - `src/features/settings/proxy-settings-card.tsx`（L109-122, L151-158）
  - `src/features/settings/use-proxy-settings.ts`（L28-45, L101-114）
- **现状问题**：
  - 切换到“自定义”时地址为空，但“保存设置”和“测试当前配置”可直接点击；失败仅靠 Toast 提示，输入框无错误态反馈。
  - `<Field>` 与 `<Input>` 未绑定 `data-invalid`、`aria-invalid`、`aria-describedby` 与 `<FieldError>`。
- **修改建议**：
  - 增加非空及基本 `host:port` 格式校验，在失焦或提交/测试时提示，按 shadcn 规范补齐 `Field` 无效态与 `<FieldError>`。

---

## 二、中优先级（规范化与体验打磨）

### A. shadcn/ui 组件规范

| # | 涉及文件与行号 | 问题 | 建议 |
| --- | --- | --- | --- |
| 1 | `src/components/info-card.tsx`（L88-98）<br>`src/features/settings/system-proxy-status.tsx`（L58-89） | 错误 `Alert` 未用内置 `AlertAction` 和错误图标；系统代理只读信息误用表单 `FieldGroup`/`Field`，且缺加载骨架和手动刷新入口。 | 错误重试按钮统一放入 `AlertAction` 并配图标；系统代理只读展示改用 `ItemGroup`/`Item`，补 `Skeleton` 与轻量手动刷新按钮。 |
| 2 | `src/features/devtools/tool-path-action.tsx`（L17, L29-46） | 在 `Card` 内手写 `border-t px-4 pt-3` 而未用 `CardFooter`；按钮文案拼接长 `profilePath` 易撑破窄卡片，且保存态未切文案。 | 改用 `CardFooter`；按钮文案简化为“写入配置 / 移除配置”（上方和 Tooltip 已有完整路径），保存中显示“正在写入… / 正在移除…”。 |
| 3 | `src/features/devtools/tool-card.tsx`（L119-136） | 状态圆点硬编码 `bg-emerald-500`；`unverified` 与 `execution_blocked` 两种异常态没有状态指示点。 | 在 `src/style.css` 定义语义状态色 token（成功/警告），为异常态补充警示圆点。 |
| 4 | `src/features/devtools/tool-install-action.tsx`（L464-492） | `DropdownMenuItem` 未包裹在 `DropdownMenuGroup` 中；点击其他渠道会立刻发起安装，且托管渠道与外部说明之间无分割线。 | 补上 `DropdownMenuGroup` 与 `DropdownMenuSeparator`；明确文案为“立即通过 XX 安装”或改为仅切换渠道、由主按钮确认安装。 |
| 5 | `src/features/devtools/tool-card.tsx`（L210-229）<br>`src/features/devtools/tool-install-action.tsx`（L388-440）<br>`src/features/devtools/dev-tools-page.tsx`（L268-277） | 卡片初次检测用 `Item` 显示“检测中…”而非 `Skeleton`；多处异步执行中/重试按钮缺少 `<Spinner data-icon="inline-start" />`。 | 初次检测占位改用 `Skeleton`；异步操作按钮统一组合 `Spinner` + `disabled` + `focusableWhenDisabled`。 |

### B. 用户体验与可访问性

| # | 涉及文件与行号 | 问题 | 建议 |
| --- | --- | --- | --- |
| 6 | `src/features/settings/proxy-mode-switcher.tsx`（L33-48, L95-118） | 文案包含“示例路由解析失败”“示例请求直连”等内部探测术语；移动端切换代理后不关闭侧栏抽屉；`DropdownMenuTrigger` + `Tooltip` 嵌套写法与 `scope-switcher.tsx` 不一致。 | 改为面向用户的表述（如“未检测到生效代理（直连）”“系统代理规则解析失败”）；移动端切换后关闭抽屉；统一采用 `scope-switcher.tsx` 的 Trigger 组合方式。 |
| 7 | `src/features/devtools/tool-install-action.tsx`（L387-405） | 卸载二次确认仅原地把按钮文字改为“确认卸载”，样式不变且无取消按钮和影响范围说明，易误双击。 | 进入确认态时展示简短范围提示（如“仅移除当前工作区目录，不影响全局安装”）并提供“取消”按钮。 |
| 8 | `src/features/devtools/tool-install-output.tsx`（L26-93） | 日志区最大仅 `max-h-36`（约 7–8 行）；上滚后缺“回到底部”按钮；失败后收起再展开不会滚底；无下载进度的长安装默认折叠。 | 高度调至 `max-h-56` 并加 `font-mono`；上滚脱离底部时提供“回到底部”按钮；失败重展开时自动滚底。 |
| 9 | `src/components/info-card.tsx`（L105-122）<br>`src/features/devtools/tool-results.tsx`（L156-171）<br>`src/components/truncated-path.tsx`（L18-39） | `InfoCard` 的 `ItemTitle` 默认单行截断与换行 `<code>` 冲突，空值“暂不可用”无弱化色且用原生 `title`；详情弹窗 `ItemDescription` 默认两行截断长报错；`TruncatedPath` 短路径也会 0 延迟弹 Tooltip 且全量加 `tabIndex={0}`。 | 详情弹窗 `ItemDescription` 加 `line-clamp-none`；`InfoCard` 空值用 `text-muted-foreground font-normal`；`TruncatedPath` 仅在实际溢出截断时启用 Tooltip 与 `tabIndex={0}`。 |
| 10 | `src/components/ui/toast.tsx`（L36） | 根节点设置了 `select-none`，报错时用户无法选中复制错误信息。 | 移除根节点 `select-none`。 |
| 11 | `src/features/devtools/tool-install-action.tsx`（L178-271） | 前置依赖提示（如 `npm` 依赖 `node`）藏在无操作按钮的“管理”弹窗里；后台安装失败时卡片主体提示偏弱；安装成功关闭弹窗后无法回看日志。 | 前置依赖直接在卡片或 Tooltip 提示；失败态加强卡片/Tooltip 提示；同会话内保留查看最近一次安装日志的入口。 |
| 12 | `src/features/shell/app-shell.tsx`（L38）<br>`src/components/ui/sidebar.tsx`（L192-193, L268, L280, L283）<br>`src/components/ui/sheet.tsx`（L75）<br>`src/components/ui/spinner.tsx`（L6）<br>`src/components/ui/breadcrumb.tsx`（L10, L111） | 页头 `SidebarTrigger` 缺少中文 Tooltip 与 `⌘B` 快捷键提示；上述基础组件的可访问名称仍为英文（`Toggle Sidebar`、`Close`、`Loading`、`breadcrumb`）。 | 为 `SidebarTrigger` 添加中文 Tooltip，并将基础组件无障碍文案统一中文化。 |
| 13 | `src/features/workspace/environment-scope.tsx`（L122-139）<br>`src/features/workspace/scope-switcher.tsx`（L165-195） | 启动校验失败的工作区目录仍置顶残留，且最近目录中的失效路径无法移除。 | 失效路径移出置顶，并为最近目录提供移除入口。 |
| 14 | `src/features/settings/proxy-settings-card.tsx`（L174-185）<br>`src/features/shell/app-shell.tsx`（L36-47）<br>`src/features/navigation/page-breadcrumb.tsx`（L13-28） | 代理设置测试/保存期间隐藏“放弃修改”和未保存提示导致操作栏跳动；窄屏下页头面包屑未做单行防换行保护。 | 保持“放弃修改”显示并 `disabled={busy}`；面包屑容器加 `min-w-0`、`flex-nowrap` 与 `truncate`。 |

---

## 三、低优先级与清理项

- **未使用的 UI 组件（引用数为 0）**：
  - `src/components/ui/avatar.tsx`
  - `src/components/ui/empty.tsx`（建议在高优先级 #1 及 `InfoCard` 空态中启用）
  - `src/components/ui/navigation-menu.tsx`
  - `src/components/ui/table.tsx`
- **页头图标尺寸统一**：`src/features/theme/theme-toggle.tsx:31`（`size="icon"`）与左侧 `SidebarTrigger`（`size="icon-sm"`）统一尺寸。
- **代理卡片小细节**：`src/features/settings/proxy-settings-card.tsx`（L70-107, L187-201）的两个 `ToggleGroup` 显式传 `disabled={busy}`，测试成功提示改用 `<Alert role="status">`。
- **其他细节**：
  - `src/features/devtools/tool-install-action.tsx:372-380` 外部帮助链接补 `ExternalLinkIcon`；
  - `src/features/devtools/tool-results.tsx:54-80` 补 `DialogDescription`、条目分隔线及“当前使用”标识；
  - `src/components/ui/` 中 6 个文件顶部多余的 `"use client"`（`components.json` 中 `rsc: false`）可按需清理；
  - `src/components/ui/index.md` L19、L24 补齐中文冒号格式；
  - `src/features/runtime-env/environment-card.tsx` 路径字段可按需增加一键复制。

---

## 四、需与后端智能体确认的边界项

本次审查绝大多数为**纯前端改动**，以下 2 项若涉及调整，建议与后端智能体核对契约：

1. **系统信息零值约定**：`src/features/system/formatters.ts` 目前将 `0` 格式化为 `"0 B"`。需确认后端 `SystemService` 在内存或磁盘采集失败时返回 `0` 还是省略字段，以决定前端是否将 `<= 0` 回退为“暂不可用”。
2. **系统代理状态文案与字段语义**：`src/features/settings/proxy-mode-switcher.tsx` 目前依赖 `ProxyService` 返回的探测结果字段来拼接文案。若仅改前端展示文案无需后端改动；若需要更细粒度的状态原因（例如区分“未开启”与“规则解析失败”），需先与后端对齐字段契约后再 `bun run generate`。

---

## 五、修改后的验证方式

按 `AGENTS.md` 要求，改动后使用静态检查与构建验证（不主动启动浏览器）：

```bash
bun run typecheck   # 或 tsc --noEmit（以 package.json 实际脚本为准）
bun run build
```

## 工作区 Node.js LTS 切换

独立复审发现首装失败或取消后，检测修订号变化会让选中的 22 回到默认 24。现按工作区活动版本保留选择，操作提交仍使用最新修订号，安装按钮显示实际主版本。离线切回发现备份失效后，管理弹窗使用已有 Alert 展示失败原因、可复制的备份路径和重新检测入口。

**前端模块化与 UI/UX 专项复审与修复（`feat/workspace-node-versions`）**：
- **模块解耦与分层收敛**：将工作区 Node.js 的 LTS 主版本选择、EOL 提示、备份异常重试与离线切回及对应 IPC 封装拆入 [workspace-node-section.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/workspace-node-section.tsx)，并在 [install-policy.ts](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/install-policy.ts) 收敛动作进度条与作用域文案策略，消除 [tool-install-action.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/tool-install-action.tsx) 对 `DevToolsService` 的直接依赖与通用 Hook 的工具硬编码。
- **用户体验与组件规范修复**：提交新操作返回前清空旧输出占位（与 Python 弹窗对齐）；切换主版本时将页脚更新按钮明确为「更新 Node.js X LTS」并降级为 `outline` 保持单一主操作；执行中收起非执行区优先展示进度与日志；版本选择器改用 `Field` + `FieldTitle` + `FieldDescription`（`data-disabled`、`aria-labelledby`、`aria-describedby`、`flex-wrap`）；从 [alert.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/components/ui/alert.tsx) 移除 `text-balance md:text-pretty` 修复中文提示词中异常折行。
- **独立只读复审与 P2 收尾**：首轮独立 UI/UX 复审无 P0/P1，已修复 3 项 P2（卸载确认「取消」与「重新确认」卸载按钮时交回焦点至 `bodyRef`、EOL 提示纳入 `FieldDescription` 关联 `aria-describedby`、弹窗滚动区预留内边距防焦点环裁切）。随后按复审反馈补修 2 项 P2：卸载二次确认改为固定 `uninstallConfirmRevision` 并在修订号变化时自动退出确认、提交时透传固定修订号；检测请求失败（`canRetryDetection`）时在备份异常 Alert 中保留错误文案与可复制路径但隐藏重复的「重新检测」按钮。二次独立只读 UI/UX 复审确认无残余 P0/P1/P2，已通过 `bun run build:web` 与 `git diff --check`，待桌面实机验收键盘、窄窗及任务结束后的卡片刷新。

## Windows 工作区 PortableGit

独立复审发现工作区弹窗未使用发行渠道文案，首装仅显示 Git。现由[工具策略](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/install-policy.ts)标明 PortableGit，首装显示「安装 PortableGit」，装好后提供「管理 PortableGit」以及更新和卸载。沿用原弹窗和 `cmd` 路径的复制入口。复核了相应的按钮文案、未知目录禁用安装、pnpm 执行受阻时仍可卸载，以及全局 WinGet 入口。前端构建通过，Windows 桌面交互随实机验收。

## Shell PATH 读取失败

全局工具卡片读取 PATH 状态失败时保留错误和重试。复制使用当前目录经后端返回的有效命令，写入配置失败时仍可使用该命令。目录切换时旧命令随旧状态失效。[状态管理](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/use-shell-path.ts) · [卡片操作](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/tool-path-action.tsx)

独立只读复审核对了状态读取、重试、目录切换、跨卡片同步、取消及恢复副本。复审发现的文档归属歧义已修正。[交接记录](docs/collab/frontend.md)

前端构建和 `git diff --check` 通过。模拟渲染覆盖读取失败、重试中、有效命令、缺少命令、写入失败及不支持的 Shell。模拟服务验证了重试先刷新登录 Shell、切换目录会取消旧请求、旧响应无法覆盖新状态，以及同目录卡片同步恢复副本。

快速切换目录时，「已复制」提示可能短暂沿用上一次操作，点击仍复制当前目录的命令。此反馈细节留待后续调整。桌面剪贴板与重试交互待实机验证。

## 工作区 Python

全量静态复核了全局和工作区入口、创建、切换、移除、过期确认、取消、切页回读与复制路径。版本使用现有切换控件，选中不会自动提交；移除确认默认聚焦「返回」。卡片布局和其他工具的渠道选择保持原样。一个 Python 专用弹窗复用现有任务及输出，未增加通用面板或第二套轮询。前端构建通过，桌面键盘与窄窗交互留待实机验收。

在 `8c343d4` 的独立静态复审中，首次创建的默认版本可随候选加载显示，不覆盖已选版本；没有会话日志也能查看备份路径，进入准备阶段不再显示旧的下载百分比。ARM64 主机仿真运行 x64 Devbox 时按后端提示换版，仍提供已有受管环境的移除入口。

**后续弹窗改动复审（`feat/workspace-python`）**：对照生成绑定和按钮提交路径，复核了工作区 A/B 与全局隔离、创建和切换候选、旧修订号重新确认、离线移除、下载与准备、取消、切页回读和重启后恢复提示，以及 uv、Node.js／npm、pnpm 入口。仍复用同一套卡片、任务和输出；新增接近 300 行集中在一个弹窗的状态展示。保留必要状态，优先用同一份任务和检测状态驱动提示，不另加状态机或通用层。

- **上次输出混入新操作（已修复）**：[Python 弹窗](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/workspace-python-action.tsx#L365)在提交新操作（`operation !== null && operation !== "canceling"`）返回任务前，改为向输出面板传空输出与空 `taskId`，直接复用「等待输出…」占位并禁用复制；取消当前任务（`operation === "canceling"`）时继续保留当前任务输出。
- **重试打断键盘焦点（已修复）**：[检测失败提示](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/workspace-python-action.tsx#L283)在点击「重新检测」后通过局部重试态（`retryingDetection`）在刷新完成前保留错误提示区与按钮位置、禁用重复点击并显示 `<Spinner />`，避免单纯请求失败时因 `requestFailed` 立即清零导致按钮卸载和焦点丢失。

以上两项已修复并通过 `bun run build:web` 与 `git diff --check`，未发现需要后端更改的接口；键盘、窄窗及三端运行留待实机验收。

**已保留环境的应用内管理**：管理弹窗区分「新建版本并切换」和「恢复」；备份显示版本和时间，只对「删除未完成」提供继续删除。删除确认重新挂载「返回」按钮以应用默认焦点。沿用原有弹窗、修订号和任务状态，日常操作无需打开隐藏目录。独立全量静态复审发现并修复两项细节：点击「返回」或「重新确认」时将焦点交回弹窗可滚动内容区（`bodyRef`），避免聚焦按钮卸载后焦点回落；仅备份读取超时（活动环境正常）时的红色重试提示收敛至主视图展示、不干扰确认页。修复后已通过独立只读复审（无 P0/P1/P2）及 `bun run build:web`、`git diff --check`；需实机核对键盘确认、窄窗和任务完成后的列表更新。

## 2026-12-06 全量前端规范、架构收敛与用户体验复审

本次围绕用户体验、shadcn/ui（`base-nova` / `@base-ui/react` + Tailwind v4）规范、组合式模块化收敛及多引擎/多渠道扩展解耦，完成了全量前端审查、分模块修复、双路独立只读复审与复审整改。

### 已完成的架构收敛与修复

1. **开发工具弹窗组合底座与多渠道/面板解耦**：
   - 新增 [tool-action-dialog.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/tool-action-dialog.tsx)，抽离 `ToolActionDialog`、`DetectionRetryAlert`、`ToolTaskFeedback`，收敛 `ManagedToolInstallDialog`、`WorkspacePythonAction` 与 `WorkspaceNodeSection` 的弹窗外壳、滚动区焦点环补偿、检测/备份重试提示与任务进度/失败/日志展示。
   - [tool-install-action.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/tool-install-action.tsx) 统一作为卡片动作分发入口，拆出 `WorkspacePathHint` 与 `InstallChannelMenu`，并拉齐运行中「后台继续」、卸载二次确认聚焦安全「返回」按钮、以及陈旧快照「重新确认」位于 Footer 的交互心智。
   - [tool-catalog.ts](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/tool-catalog.ts) 与 [install-policy.ts](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/install-policy.ts) 以声明式能力字段（`scopedDetection`、`scopedPanel`、`bundledInWorkspace`、`watchScopedToolEvents`、`paired`、`scopedCompanion`）与共享工具函数（`buildToolScopeKey`、`getPrimaryToolResult`）消除 `dev-tools-page.tsx` 和 `tool-card.tsx` 中的工具 ID 硬编码；`actionUsesDownloadProgress` 改为明确下载型动作白名单，避免移除/恢复/删除等本地文件操作显示进度条。
   - [use-tool-install.ts](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/use-tool-install.ts) 增加首读历史终态基线记录与 `submissionKey` 变更自重置，避免工作区首次挂载因历史已完成任务触发多余 `reload()` 与按钮短暂禁用闪烁。
   - [tool-card.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/tool-card.tsx) 在工作区模式下以 `<CardDescription>` 明确标注「工作区 / 本机全局」，卡片内刷新失败 Alert 改为流式按钮布局避免 224px 窄卡挤压；[dev-tools-page.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/dev-tools-page.tsx) 统一容器查询断点、检测中就绪进度文案及工作区选项失败降级展示；[workspace-python-action.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/workspace-python-action.tsx) 修复版本 `ToggleGroup` 反选、统一 `size="sm"` 并将说明纳入 `<FieldDescription>`；[workspace-python-backups.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/devtools/workspace-python-backups.tsx) 补齐 `focusableWhenDisabled` 与窄屏右对齐。
2. **设置、工作区与系统概览修复**：
   - [proxy-settings-card.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/settings/proxy-settings-card.tsx) 将只读且可独立刷新的 `<SystemProxyStatus />` 移出 `<FieldSet disabled={busy}>`，补充 `sr-only` `<FieldLegend>`、`aria-live="polite"`、自定义地址输入框属性与校验失败自动聚焦。
   - [use-proxy-settings.ts](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/settings/use-proxy-settings.ts) 在 `saved === null` 时清理草稿残留，并以 React state 收敛写入后的 `keepCustom` 同步；[system-proxy.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/settings/system-proxy.tsx) 与 [proxy-config.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/settings/proxy-config.tsx) 稳定化 Context 值；[proxy-mode-switcher.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/settings/proxy-mode-switcher.tsx) 修复设置页 `invalid` 态空焦点菜单；[system-proxy-status.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/settings/system-proxy-status.tsx) 补充 `aria-labelledby` 并消除首帧状态误播报。
   - [environment-scope.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/workspace/environment-scope.tsx) 改为 `useState` 惰性读取本地存储、收敛重复的默认工作区识别并缓存已校验候选，切目录失败移除历史时明确告知；[scope-switcher.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/workspace/scope-switcher.tsx) 提取 `DirectoryRadioItem`；[formatters.ts](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/system/formatters.ts) 与 [system-info-card.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/system/system-info-card.tsx) 补齐非有限数/负数守卫与加载/空态一致性。
3. **应用外壳、导航与基础 UI 规范修复**：
   - [app-sidebar.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/navigation/app-sidebar.tsx) 改为 `header`/`footer` 插槽解耦，由 [app.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/app.tsx) 统一装配并移除冗余外层 `grid`；[app-shell.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/shell/app-shell.tsx) 拆出 `SidebarToggleButton` 同步桌面/移动端侧栏 Tooltip 与 `aria-expanded`。
   - [sidebar.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/components/ui/sidebar.tsx) 补齐 `SidebarInset` `min-w-0`、Base UI `<Tooltip disabled>`、移动端 `showCloseButton={false}`、快捷键大小写/修饰键判定与 `SidebarRail` `type="button"`；[spinner.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/components/ui/spinner.tsx) 消除对 `Button` 内 `data-icon` 尺寸规则的覆盖及 `aria-hidden`/`role="status"` 冲突；[toast.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/components/ui/toast.tsx) 中文化 `ToastViewport` `aria-label="通知"`；清理 5 个 UI 文件多余 `"use client"` 与 Radix 遗留死选择器；[use-mobile.ts](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/hooks/use-mobile.ts)、[use-refreshable.ts](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/hooks/use-refreshable.ts)、[use-copy-text.ts](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/hooks/use-copy-text.ts) 与 [truncated-path.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/components/truncated-path.tsx) 补齐首帧初始化、卸载守卫与路径切换重置。

### 独立复审与整改验证

- 两路独立只读复审共检出 3 项 P1（`DevToolsPage` 切作用域清空未卸载全局卡片统计、`useProxySettings` 渲染期读 `pendingWriteRef`、`SystemProxyStatus` 首帧误播报未启用系统代理）、2 项 P2（`ManagedToolInstallDialog` `busy` 态 Footer 冗余按钮溢出风险、`DevToolsPage` 重试时在离线工具分组上方插入骨架屏抖动）及 2 项 P3（`devtools/index.md` 漏登、`BundledWorkspaceConfig.runtimeTool` 未使用），已全部修复。
- 4 个未使用的基础组件（`avatar.tsx`、`collapsible.tsx`、`navigation-menu.tsx`、`table.tsx`）按规则继续保留。
- 静态验证：`bun run build:web`（`tsc --noEmit && vite build`）与 `git diff --check` 均通过，未改动 `src/mygo.ts` 或后端契约。

## 工作区终端

设置页新增「工作区终端」卡片，使用现有 shadcn/ui 组件显示已保存选择及宿主可用性。复审后由应用级状态协调跨路由的保存，保存期间页头按钮与打开操作同时等待。读取在离开页面时取消，重新进入时等正在进行的保存完成。`bun run build:web` 与差异检查通过，保存等待提示、键盘操作和窄窗布局待桌面验收。 [设置卡片](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/settings/terminal-settings-card.tsx) · [验收步骤](WORKSPACE_TERMINAL_DESIGN.md#终端选择验收)

本轮修复窗口聚焦后刷新失败时选项消失的问题，已有选项继续可用，并保留错误和重试入口。页头与加载通知根据本次启动的 Channel 消息切换为等待宿主响应，交付期间移除取消操作并保持重复打开保护。前端构建和差异检查通过，iTerm2 授权阶段的交互待实机验收。 [设置卡片](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/settings/terminal-settings-card.tsx) · [启动状态](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/workspace/environment-scope.tsx)

在 `feat/workspace-terminal` 分支针对页头「终端」按钮、作用范围上下文与跨端复审发现完成了 UI 组件规范、用户体验优化及竞态修复：

1. **UI 组件规范与交互体验**（[workspace-terminal-button.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/workspace/workspace-terminal-button.tsx)、[button.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/components/ui/button.tsx)、[theme-toggle.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/theme/theme-toggle.tsx)、[app-shell.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/shell/app-shell.tsx)）：
   - 终端按钮图标补齐 `data-icon="inline-start"`，`< sm` 窄窗下以 `max-sm:size-7 max-sm:px-0 max-sm:has-data-[icon=inline-start]:pl-0` 保持 28×28 正方形居中并与相邻主题按钮对齐；打开终端期间按钮就地切换为 `<Spinner />`，同步设置 `aria-busy` 与动态 `aria-label`；Tooltip 在已选工作区空闲态展示目标工作区名并配置 `whitespace-break-spaces wrap-anywhere`。
   - 终端加载 Toast 改为延迟 `300ms` 弹出，快启场景直接由终端窗口反馈，避免右下角通知闪现；失败前先关闭已有加载通知避免叠加。
   - 基础组件 `Button` 补充 `hover:not-aria-disabled:*`、`active:not-aria-[haspopup]:not-aria-disabled:translate-y-px` 与 `aria-disabled:cursor-not-allowed`，消除 `focusableWhenDisabled` 禁用态的误导性 hover/按压反馈；顶栏 Tooltip 统一为 `side="bottom"`。
2. **启动恢复校验与打开终端请求隔离**（[environment-scope.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/workspace/environment-scope.tsx)）：
   - 将启动恢复校验（`startupValidationRequest`）、目录切换/验证（`directoryRequest`）与打开目录/终端（`openRequest`）拆为独立请求通道。
   - 打开终端时仍有效的启动恢复校验继续执行；校验失败且恢复目标仍是当前工作区、用户未主动切换环境时，取消挂起打开操作、移除失效目录、切回全局并提示；用户主动切换环境时立即中止旧校验并忽略迟到结果；切回全局仍会取消终端准备并重置状态，保留加载反馈与重复点击保护。
3. **按平台识别路径分隔符**（[environment-scope.tsx](https://github.com/msola-ht/devbox/blob/15200d2fabbf791b66d06a12a30a5a50ae9a7f21/src/features/workspace/environment-scope.tsx)）：
   - `getDirectoryDisplayName` 与默认工作区路径规范化按平台区分分隔符（Windows 识别 `/` 与 `\`，macOS/POSIX 仅识别 `/`），macOS 上目录名如 `client\server` 在终端 Tooltip 与作用范围切换器中完整显示；打开终端继续传已确认的完整路径。

- **验证结果**：已通过独立只读复审、`bun run build:web`（`tsc --noEmit && vite build`）及 `git diff --check`，未改动 `src/mygo.ts` 或后端接口签名。
- **待实机确认项**：macOS 含反斜杠目录名（如 `client\server`）的终端 Tooltip 展示与实际开窗目录；启动恢复目录失效期间点击「终端」的回退与提示；慢速启动超过 300ms 时加载通知出现及「取消」/切回全局中止终端准备；macOS 与 Windows 双端实机开窗、会话 PATH 及窄窗页头对齐效果。
