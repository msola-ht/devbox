# 开发工具前端索引

定义工具目录，在开发工具页展示检测结果，提供单项刷新和按平台适用的本机安装操作。

- [dev-tools-page.tsx](dev-tools-page.tsx) 按平台分组展示工具，读取应用级作用范围上下文，提供页面级就绪摘要与全部刷新、多渠道安装选项读取，并协调跨卡片的关联刷新与依赖。
- [tool-catalog.ts](tool-catalog.ts) 定义工具分组、顺序、检测方法和展示平台。
- [install-policy.ts](install-policy.ts) 以渠道与工具注册表收敛安装作用范围、下载进度、前置依赖和维护动作。Node.js、pnpm 和 Windows PortableGit 共用终端目录和卸载保留提示。
- [tool-card.tsx](tool-card.tsx) 组合状态摘要、刷新和详情，并在工作区模式下按渠道切换检测；工作区 npm 展示组件状态，维护由 Node.js 卡片负责。
- [tool-results.tsx](tool-results.tsx) 渲染检测状态、安装来源、可复制路径提示和安装详情弹窗。
- [tool-action-dialog.tsx](tool-action-dialog.tsx) 提供开发工具管理弹窗的组合底座（触发器与滚动弹窗外壳、检测/备份重试提示、任务进度/失败/日志反馈）。
- [tool-install-action.tsx](tool-install-action.tsx) 作为开发工具安装与管理统一入口，按工作区面板或渠道分发外链引导、工作区 Python 面板或通用管理弹窗。
- [workspace-node-section.tsx](workspace-node-section.tsx) 管理工作区 Node.js 的 LTS 主版本选择、版本切换、备份异常重试与离线切回。
- [workspace-python-action.tsx](workspace-python-action.tsx) 在 Python 卡片提供标准 `.venv` 的版本选择、管理确认，复用任务回读、取消和输出。
- [workspace-python-backups.tsx](workspace-python-backups.tsx) 展示已保留的环境，并提供恢复和删除入口。
- [tool-install-output.tsx](tool-install-output.tsx) 直接展示自动滚底、限高滚动与可复制的任务输出面板。
- [tool-path-action.tsx](tool-path-action.tsx) 针对非默认 `PATH` 目录展示状态提示、一键写入/移除 Shell 配置与复制命令（仅全局模式）。
- [use-shell-path.ts](use-shell-path.ts) 管理非默认 `PATH` 目录检测、Shell 配置文件读写与跨卡片目录状态同步。
- [use-tool-install.ts](use-tool-install.ts) 按工具与作用域提供显式安装、更新、卸载和取消提交，切页后恢复任务读取，并在任务转为终态时通知并刷新检测结果。

[业务模块索引](../index.md) · [后端模块](../../../internal/devtools/index.md) · [项目架构](../../../ARCHITECTURE.md)
