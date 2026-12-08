# Devbox

Devbox 是一个面向 macOS、Windows 和 Linux 的桌面开发环境工具箱，用于查看本机系统信息、检测和安装开发工具，以及管理全局与工作区环境。

主要功能：

- 查看系统信息和运行环境，使用本地快照并按需刷新。
- 检测 Git、Python、uv、Node.js 等开发工具，查看版本、路径、来源和失败原因。
- 通过 macOS Homebrew、Windows WinGet 和 Ubuntu 安装渠道安装工具；在工作区内安装、更新和卸载 uv。
- 切换全局与工作区作用范围，选择系统代理、手动代理或直连，并按需配置 Shell PATH。

项目使用 MyGo、Go 和 React 构建。

## 开发

准备 Go（版本见 [go.mod](go.mod)）、Bun 和 MyGo 对应平台的构建依赖，然后执行：

```sh
bun install
bun run dev
```

当前 Linux 桌面入口需要 GTK 4.14 或更新版本及 WebKitGTK 6.0。

[项目规则](AGENTS.md) · [当前架构](ARCHITECTURE.md) · [产品设计](DESIGN.md) · [代理设计](PROXY_DESIGN.md)
