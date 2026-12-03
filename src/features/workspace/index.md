# 概览页面索引

对应 `/` 路由。项目工作目录位于顶部。系统信息在左、运行环境在右，概览内容较窄时纵向排列。

- [workspace-page.tsx](workspace-page.tsx) 组合[系统信息卡片](../system/system-info-card.tsx)和[运行环境卡片](../runtime-env/environment-card.tsx)，两张卡片各自独立刷新。
- [project-directory-bar.tsx](project-directory-bar.tsx) 在概览内展示工作目录、选择切换、复制路径、打开当前目录和恢复默认目录。
- [use-project-directory.ts](use-project-directory.ts) 管理工作目录初始化、选择校验、恢复默认和打开操作。

[业务模块索引](../index.md) · [项目架构](../../../ARCHITECTURE.md)
