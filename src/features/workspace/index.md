# 概览与作用范围索引

对应 `/` 路由，并提供应用级「全局环境 / 指定目录」作用范围上下文与顶栏切换入口。

- [environment-scope.tsx](environment-scope.tsx)：应用级作用范围上下文（`EnvironmentScopeProvider` / `useEnvironmentScope`），统一管理 `global` / `project` 模式、当前工作目录、最近目录历史与目录校验/打开/恢复操作。
- [scope-switcher.tsx](scope-switcher.tsx)：顶栏右侧的「全局环境 / 指定目录」下拉切换器，支持一键切回全局、切换最近目录、选择新目录、复制路径与打开目录。
- [workspace-page.tsx](workspace-page.tsx)：概览页，组合[系统信息卡片](../system/system-info-card.tsx)和[运行环境卡片](../runtime-env/environment-card.tsx)，两张卡片各自独立刷新。
- [project-directory-bar.tsx](project-directory-bar.tsx)：在概览内展示工作目录、选择切换、复制路径、打开当前目录和恢复默认目录。
- [use-project-directory.ts](use-project-directory.ts)：复用 `useEnvironmentScope` 的工作目录状态读取入口。

[业务模块索引](../index.md) · [项目架构](../../../ARCHITECTURE.md)
