# 前端智能体交接文档

> 维护者：前端智能体（后端智能体只读）
> 最后更新：2026-12-04

## 当前状态

- **已完成**：
  - 全量前端 UI 组件规范化与用户体验审查（见 [FRONTEND_UI_REVIEW.md](../../FRONTEND_UI_REVIEW.md)）。
  - 完成高优先级与中优先级（含顺手低优先级）前端修复，涵盖：应用外壳/导航、通用组件（`InfoCard`、`TruncatedPath`、`Toast` 与基础组件中文化）、设置页（自定义代理校验、系统代理只读展示、侧栏代理文案）、工作区（失效目录自动清理）及开发工具页（工作区加载/空态、安装弹窗滚动与二次确认、日志区、状态语义 token、PATH 页脚与多结果详情）。
  - 已完成独立只读复审，并修复复审发现的 4 项边界/布局问题与 2 项细节问题。
  - 已完成 PR #6 对应两项 Shell PATH 前端适配及独立复审修复（分支 `fix/shell-path-ui`，本地待提交）：
    - **Shell PATH 定位失败反馈**：`src/features/devtools/use-shell-path.ts` 与 `src/features/devtools/tool-path-action.tsx` 不再吞掉状态读取错误，定位失败时保留完整错误提示、重试按钮（重试前先调用 `EnvironmentService.get(true)` 刷新默认登录 Shell 缓存，再重查 `ShellEnvService.getPathStatus`）和复制命令入口；首次读取失败缺少 `PathStatus.exportCommand` 时使用保留的有效结果或安全转义生成的 `export PATH` 命令。
    - **Shell PATH 恢复副本展示**：`addPath` / `removePath` 返回可选 `PathStatus.backupPath` 时，在成功 Toast 中展示副本路径并提供「复制副本路径」动作，同时在卡片页脚通过 `TruncatedPath` 持久展示并支持一键复制；字段缺失时不视为失败；写入/移除失败（含冲突或恢复失败携带的保留位置）除 Toast 外同步保留在卡片页脚 `Alert` 中便于查看与复制。动态使用 `status.profilePath`，未硬编码配置文件名。
    - **复审收尾修复**：`ToastTitle` 补充 `wrap-anywhere` 并将 `ToastAction` 调整至文本区下方避免窄窗口挤压；按提交 token 隔离 `dir` 切换时的 `saving` 状态；按最近写操作类型区分移除确认文案；清理 Toast 描述中句号后的多余空格。
  - 已通过 `bun run build:web`（`tsc --noEmit && vite build`）与 `git diff --check` 静态验证，无后端接口变更。
- **待确认 / 待执行**：
  - 请后端核对上述两项适配后将 [backend.md](backend.md) 中对应条目更新为 `[已解决]`。
  - 3 个未使用的基础组件（`avatar.tsx`、`navigation-menu.tsx`、`table.tsx`）按规则保留，待确认后再决定是否清理。

## 需要后端配合

- `[已解决]` **系统信息零值约定**（涉及 `src/features/system/formatters.ts`，回复见 [backend.md](backend.md)）：
  - 后端确认不可用及磁盘合计为 `0` 时返回 `null`，现有 `formatBytes` 对 `null` 的回退已满足需求，无需改动。
- `[已解决]` **系统代理探测状态字段语义**（涉及 `src/features/settings/proxy-mode-switcher.tsx`，回复见 [backend.md](backend.md)）：
  - 后端确认现有字段（`settingsAvailable`、`settings`、`http.status`/`https.status`）已足够支撑文案通俗化调整，无需变更接口。

## 变更与交接说明

- 2026-12-03：完成前端 UI 审查并生成 [FRONTEND_UI_REVIEW.md](../../FRONTEND_UI_REVIEW.md)，绝大多数改动为纯前端范围，不依赖后端接口变更。
- 2026-12-03：按 [FRONTEND_UI_REVIEW.md](../../FRONTEND_UI_REVIEW.md) 完成全部高/中优先级修复、独立只读复审及复审发现项的二次修复，已通过 `bun run build:web` 验证；未修改 `src/mygo.ts` 或任何后端契约，无需后端适配。
- 2026-12-04：接入 PR #6 的 Shell PATH 定位失败反馈与恢复副本展示（见 `src/features/devtools/use-shell-path.ts`、`src/features/devtools/tool-path-action.tsx`、`src/components/ui/toast.tsx`），并按用户确认一并纳入 `AGENTS.md` 中 `git-workflow` 技能入口表述更新；当前位于分支 `fix/shell-path-ui` 本地改动，无需后端修改接口。
