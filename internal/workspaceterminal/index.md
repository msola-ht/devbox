# 工作区终端

以工作区为起始目录和工具搜索范围，打开独立的 macOS 或 Windows 终端会话。

- [service.go](service.go) 解析宿主、核验工作区和工具发行，在交付前回调请求方。
- [service_other.go](service_other.go) 为其他平台返回平台不支持。
- [settings.go](settings.go) 读取和保存宿主偏好，汇总本平台的宿主可用性。
- [settings_types.go](settings_types.go) 定义共享的服务和设置返回类型。
- [hosts_darwin.go](hosts_darwin.go) 登记和发现系统「终端」、iTerm2 和 Ghostty。
- [launch_darwin.go](launch_darwin.go) 维护 macOS 共用的 PATH 组装与宿主交付，向系统「终端」交付一次性命令文件。
- [login_zsh_darwin.go](login_zsh_darwin.go) 为三个 macOS 宿主准备登录 zsh，在首次交互时应用工作区目录和 PATH。
- [ghostty_darwin.go](ghostty_darwin.go) 通过 Ghostty 启动参数打开工作区窗口。
- [iterm2_darwin.go](iterm2_darwin.go) 通过 iTerm2 的 AppleScript 接口打开工作区窗口。
- [environment_windows.go](environment_windows.go) 构造仅供新会话使用的 PATH。
- [launch_windows.go](launch_windows.go) 发现系统启动入口，启动 Windows PowerShell。显式选择 Windows Terminal 时，由 PowerShell 在进入交互前应用所准备的 PATH。

[后端索引](../index.md) · [项目架构](../../ARCHITECTURE.md) · [终端领域说明](../../WORKSPACE_TERMINAL_DESIGN.md)
