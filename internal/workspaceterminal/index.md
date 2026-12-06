# 工作区终端

以工作区为起始目录和工具搜索范围，打开独立的 macOS 或 Windows 终端会话。

- [service.go](service.go) 校验工作区，调用开发工具模块核验发行，并在交给平台前复核目录身份。
- [service_other.go](service_other.go) 为其他平台保留同名绑定并返回平台不支持。
- [launch_darwin.go](launch_darwin.go) 通过一次性启动文件在 macOS 系统「终端」打开工作区 zsh。
- [environment_windows.go](environment_windows.go) 构造仅供新会话使用的 PATH。
- [launch_windows.go](launch_windows.go) 通过 Windows 新控制台启动系统 PowerShell。

[后端索引](../index.md) · [项目架构](../../ARCHITECTURE.md#工作区终端)
