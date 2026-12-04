# 概览与作用范围索引

对应 `/` 路由，并提供应用级「全局环境 / 工作区」作用范围上下文与切换器。

- [environment-scope.tsx](environment-scope.tsx)：应用级作用范围上下文（`EnvironmentScopeProvider` / `useEnvironmentScope`），统一管理 `global` / `project` 模式、当前工作区目录、最近目录历史与目录校验/打开操作。
- [scope-switcher.tsx](scope-switcher.tsx) 提供侧栏顶部和顶栏右侧共用的下拉菜单，支持切回全局、切换最近目录、使用默认工作区、选择新目录、复制路径与打开目录。
- [workspace-page.tsx](workspace-page.tsx)：概览页，组合[系统信息卡片](../system/system-info-card.tsx)和[运行环境卡片](../runtime-env/environment-card.tsx)，两张卡片各自独立刷新。

[业务模块索引](../index.md) · [项目架构](../../../ARCHITECTURE.md)
