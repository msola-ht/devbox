# 概览与作用范围索引

对应 `/` 路由，并提供应用级「全局环境 / 工作区」作用范围上下文与切换器。

- [environment-scope.tsx](environment-scope.tsx) 管理 `global` / `project` 模式、当前与最近目录、目录校验和打开操作，并协调终端准备、取消与反馈。
- [scope-switcher.tsx](scope-switcher.tsx) 提供侧栏和顶栏共用的菜单，支持切回全局、切换目录、复制路径和在文件管理器中打开。
- [terminal-preference.tsx](terminal-preference.tsx) 由设置页、页头和打开操作共享终端偏好的保存状态及反馈。
- [workspace-terminal-button.tsx](workspace-terminal-button.tsx) 在 macOS 和 Windows 的应用页头提供「终端」按钮，打开当前工作区。
- [workspace-page.tsx](workspace-page.tsx)：概览页，组合[系统信息卡片](../system/system-info-card.tsx)和[运行环境卡片](../runtime-env/environment-card.tsx)，两张卡片各自独立刷新。

[业务模块索引](../index.md) · [项目架构](../../../ARCHITECTURE.md)
