# 开发工具前端索引

定义工具目录，在开发工具页展示检测结果，提供单项刷新和按平台适用的本机安装操作。

- [dev-tools-page.tsx](dev-tools-page.tsx) 按平台分组展示工具，读取多渠道安装选项，并协调跨卡片的关联刷新与依赖。
- [tool-catalog.ts](tool-catalog.ts) 定义工具分组、顺序、检测方法和展示平台。
- [install-policy.ts](install-policy.ts) 收敛工具与渠道的操作派生策略、帮助链接与伴生依赖规则。
- [tool-card.tsx](tool-card.tsx) 组合工具摘要、单项刷新、内联重试提示和详情入口。
- [tool-results.tsx](tool-results.tsx) 渲染检测状态、安装来源、路径提示和安装详情弹窗。
- [tool-install-action.tsx](tool-install-action.tsx) 展示外链引导或受管渠道的安装入口、状态、取消、进度与可复制输出。
- [tool-path-action.tsx](tool-path-action.tsx) 针对非默认 `PATH` 目录提供状态检测、一键写入/移除 Shell 配置标记块与复制命令。
- [use-tool-install.ts](use-tool-install.ts) 提供显式安装、更新和取消提交，切页后恢复任务读取，并在任务由活跃转为终态时刷新检测结果。

[业务模块索引](../index.md) · [后端模块](../../../internal/devtools/index.md) · [项目架构](../../../ARCHITECTURE.md)
