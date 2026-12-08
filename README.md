# Devbox

Devbox 是一个面向 macOS、Windows 和 Linux 的桌面开发环境工具箱，用于查看本机系统信息、检测和安装开发工具，以及管理全局与工作区环境。

主要功能：

- 查看系统信息和运行环境，使用本地快照并按需刷新。
- 检测 Git、Python、uv、Node.js 等开发工具，查看版本、路径、来源和失败原因。
- 通过 macOS Homebrew、Windows WinGet 和 Ubuntu 安装渠道安装工具；在工作区内安装、更新和卸载 uv。
- 切换全局与工作区作用范围，选择系统代理、手动代理或直连，并按需配置 Shell PATH。

项目使用 Go 和 MyGo 原生界面。

## 开发

准备 [go.mod](go.mod) 对应版本的 Go 和 MyGo 平台构建依赖。

```sh
go tool mygo dev
go tool mygo build
```

构建产物在 `build/`。Linux 桌面需要 GTK 4.14 或更新版本。Windows 发布构建可使用 `GOFLAGS=-tags=mygo_nowebview go tool mygo build -platform windows/amd64` 省去 WebView2 加载器。

[项目规则](AGENTS.md) · [当前架构](ARCHITECTURE.md) · [产品设计](DESIGN.md) · [代理设计](PROXY_DESIGN.md)
