# Devbox

Devbox 是面向 macOS、Windows 和 Linux 的桌面开发工具箱。它以原生界面查看系统与开发环境、安装本机工具，并为选定工作区管理隔离工具。

主要功能：

- 查看系统信息、运行环境及已安装工具的版本、路径、来源和错误。
- 按平台渠道安装或维护开发工具。
- 在全局环境与工作区间切换；工作区支持独立的 Node.js/npm、pnpm、Python `.venv`、uv，以及 Windows PortableGit。
- 配置 Devbox 应用代理，并按需配置 Unix 登录 Shell PATH。
- 在 macOS 和 Windows 从工作区打开终端，使用核验后的工作区工具路径。

界面使用 Go 和 MyGo 原生控件；界面直接调用 Go 业务服务。

## 开发

准备 [`go.mod`](go.mod) 对应版本的 Go 和 MyGo 平台构建依赖。

```sh
go tool mygo dev
go tool mygo build
```

构建产物位于 `build/`。Linux 桌面需要 GTK 4.14 或更新版本。

## 文档

- [项目规则](AGENTS.md)
- [文档导航](docs/README.md)
- [当前架构](ARCHITECTURE.md)
