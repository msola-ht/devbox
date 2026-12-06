# 开发工具后端索引

提供开发工具检测和 macOS、Windows、Ubuntu 的本机安装。

- [detection.go](detection.go) 定义检测结果、会话内缓存、共用版本探测和带超时的命令执行。
- [discovery.go](discovery.go) 按 PATH 和工具路径发现入口，在共同期限内并行探测并合并重复结果。
- [command_paths_windows.go](command_paths_windows.go) 补查持久 PATH、WinGet 入口和 Python 安装记录。
- [command_paths_other.go](command_paths_other.go) 补查 Linux 系统工具路径。
- [source.go](source.go) 定义安装来源，提供系统命令、Apple 开发工具和 Homebrew 的路径判定。
- [git.go](git.go) 提供 Git 检测和 macOS 系统 Git 定位。
- [utilities.go](utilities.go) 提供 jq、ripgrep 和 GitHub CLI 检测。
- [powershell.go](powershell.go) 在 Windows 上检测 PowerShell 和系统自带的 Windows PowerShell。
- [zsh.go](zsh.go) 在 macOS 和 Linux 上检测 Zsh。
- [uv.go](uv.go) 提供本机 uv 检测。
- [tool_install.go](tool_install.go) 管理安装任务的生命周期、渠道占用、输出、取消与应用退出清理。
- [install_catalog.go](install_catalog.go) 定义多渠道与工作区安装配方、缓存平台探测并提供全局与按作用域的检测/安装接口。
- [installer_engine.go](installer_engine.go) 定义支持作用域与多动作（安装/更新/卸载）的安装渠道引擎接口与渠道映射。
- [github_release.go](github_release.go) 提供基于 GitHub 网页 `/releases/latest` 302 跳转的免 API 限流版本解析。
- [package_install.go](package_install.go) 提供通用命令安装引擎，并实现 WinGet、APT 和 npm 安装渠道。
- [windows_package_managers.go](windows_package_managers.go) 检测 WinGet 和 Chocolatey，定位系统 Windows PowerShell。
- [winget_maintenance.go](winget_maintenance.go) 使用微软模块安装、修复和更新当前用户的 WinGet。
- [chocolatey_install.go](chocolatey_install.go) 通过原生授权运行 Chocolatey 官方安装程序。
- [user_uv_install.go](user_uv_install.go) 实现 Astral uv 渠道引擎及 Linux 用户目录安装。
- [scoped_binary_install.go](scoped_binary_install.go) 管理工作区二进制文件的安装、替换、更新、卸载和失败恢复。
- [scoped_binary_record.go](scoped_binary_record.go) 定义工作区工具入口，检查目录和安装记录，并核验文件摘要。
- [binary_release.go](binary_release.go) 提供共用的 HTTPS 下载客户端和校验清单读取，管理独立二进制的下载与提取。
- [binary_release_sources.go](binary_release_sources.go) 定义 uv、ripgrep、jq 和 GitHub CLI 的官方文件名、校验文件和包内入口。
- [node_release.go](node_release.go) 从官方索引和精确版本的校验清单选择 Node.js 22、24、26 LTS 平台发行包，在同一私有暂存文件上下载、校验并解包。
- [node_platform_darwin.go](node_platform_darwin.go)、[node_platform_windows.go](node_platform_windows.go)、[node_platform_other.go](node_platform_other.go) 核对官方 Node.js 渠道支持的最低系统版本。
- [workspace_bundle.go](workspace_bundle.go) 提供私有归档下载、目录摘要、整目录发布和回退，供 Node.js、pnpm 和工作区 Python 组合使用。
- [scoped_node_record.go](scoped_node_record.go) 校验活动的 Node.js 和 npm 入口与记录，定位可切回的上一套运行时。
- [scoped_node_install.go](scoped_node_install.go) 编排工作区 Node.js 和 npm 的安装、更新、版本切换、离线切回和卸载。
- [pnpm_release.go](pnpm_release.go) 从 npm Registry 验签并准备同版本的 pnpm 主程序与随附工具。
- [scoped_bundle_install.go](scoped_bundle_install.go) 汇总 pnpm 与 PortableGit 的工作区快照确认、安装、更新、离线卸载和结果复检。
- [scoped_pnpm.go](scoped_pnpm.go) 定义工作区 pnpm 的本地检测、关键文件和安装记录。
- [portable_git_release_windows.go](portable_git_release_windows.go) 选择并校验官方 PortableGit，自解压初始化后准备整套发行。
- [scoped_git_windows.go](scoped_git_windows.go)、[scoped_git_other.go](scoped_git_other.go) 提供工作区 PortableGit 的检测和记录，覆盖 Windows 实现及其他平台的能力声明。
- [terminal_paths.go](terminal_paths.go) 为工作区终端核验受管工具目录，并在启动前复核目录身份。平台文件列出 [macOS 发行](terminal_paths_darwin.go)与 [Windows 发行](terminal_paths_windows.go)。
- [pnpm_platform_darwin.go](pnpm_platform_darwin.go)、[pnpm_platform_linux.go](pnpm_platform_linux.go)、[pnpm_platform_windows.go](pnpm_platform_windows.go)、[pnpm_platform_other.go](pnpm_platform_other.go) 判断工作区渠道适用性，核对各平台候选二进制的兼容条件。
- [python.go](python.go) 查找 Python 3 并读取各解释器的路径与版本。
- [python_launcher.go](python_launcher.go) 查询 Windows Python 安装管理器的已有解释器。
- [workspace_python.go](workspace_python.go) 编排标准 `.venv` 的候选、确认、任务和目录提交。
- [workspace_python_backup.go](workspace_python_backup.go) 读取和核验保留的 Python 环境，管理备份记录与显式删除。
- [workspace_venv.go](workspace_venv.go) 校验环境归属与入口，复制已准备的空环境。
- [python_uv.go](python_uv.go) 通过已核验的工作区 uv 离线安装固定构建、准备并验证空环境；[候选目录](python_uv_builds.json)来自 uv 0.13.12 的官方元数据。
- [python_platform_darwin.go](python_platform_darwin.go)、[python_platform_windows.go](python_platform_windows.go)、[python_platform_other.go](python_platform_other.go) 选择支持的原生 Python 平台。
- [apple_tools.go](apple_tools.go) 为 Git 和 Python 定位 Apple 开发工具目录中的实际命令。
- [homebrew.go](homebrew.go) 检测 Homebrew，并保存安装后复检使用的路径和 Cellar 位置。
- [homebrew_install.go](homebrew_install.go) 执行 Homebrew 安装，协调同前缀任务，并复检已安装入口。
- [node.go](node.go) 检测 Node.js，为 Node.js 和 npm 查找已知版本目录并识别来源。
- [javascript.go](javascript.go) 提供 npm 和 pnpm 检测、Corepack 离线探测及 JavaScript 版本解析。
- [javascript_other.go](javascript_other.go) 在 Windows 以外直接执行 JavaScript 工具的版本命令。
- [javascript_windows.go](javascript_windows.go) 在 Windows 执行版本命令，支持 `npm.cmd` 和 `pnpm.cmd` 等批处理入口。

[后端索引](../index.md) · [前端模块](../../src/features/devtools/index.md) · [项目架构](../../ARCHITECTURE.md)
