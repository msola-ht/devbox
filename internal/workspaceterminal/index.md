# 工作区终端

以工作区为起始目录和工具搜索范围，创建独立的 Windows PowerShell 会话。

- [service_windows.go](service_windows.go) 校验工作区，调用开发工具模块核验发行，组合启动所需的环境。
- [service_other.go](service_other.go) 为其他平台保留同名绑定并返回平台不支持。
- [environment_windows.go](environment_windows.go) 构造仅供新会话使用的 PATH。
- [launch_windows.go](launch_windows.go) 通过 Windows 新控制台启动系统 PowerShell。

[后端索引](../index.md) · [项目架构](../../ARCHITECTURE.md#工作区终端)
