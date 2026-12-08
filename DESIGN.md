# 产品范围

Devbox 是面向 macOS、Windows 和 Linux 的原生桌面开发工具箱。用户用它查看本机环境、管理开发工具，并按需要为工作区安装独立工具。

## 用户任务

1. 查看系统信息、运行环境和工具的版本、位置、来源及不可用原因。
2. 按平台支持的渠道安装或维护本机工具。
3. 在全局环境与选定工作区之间切换；工作区支持的工具由各自卡片管理。
4. 配置 Devbox 自身的代理，按需把常见工具目录加入 Unix 登录 Shell 的 PATH。
5. 在 macOS 和 Windows 从工作区打开终端，并按已核验的工作区工具设置会话 PATH。

原生界面以简短状态和明确操作呈现过程：检测失败保留已有结果；任务离开页面后继续并可回读；涉及配置写入、环境替换或删除时清楚显示目标和结果。页面行为与系统能力详见 [`ARCHITECTURE.md`](ARCHITECTURE.md) 及相应领域文档。

## 工具范围

工具按实际平台能力展示：

| 类别 | 工具 |
| --- | --- |
| 系统包管理器 | Homebrew、WinGet、Chocolatey |
| 基础工具 | Git、GitHub CLI、jq、ripgrep |
| Python | Python、uv |
| JavaScript | Node.js、npm、pnpm |
| Shell | macOS/Linux 的 Zsh；Windows 的 PowerShell |

本机安装渠道随平台提供，包括 Homebrew、WinGet、Chocolatey、Ubuntu APT 和官方发行包。工作区管理当前覆盖 uv、Node.js/npm、pnpm、Python `.venv`，以及 Windows PortableGit。版本、平台支持和目录行为分别维护在 [Node.js](WORKSPACE_NODE_DESIGN.md)、[pnpm](WORKSPACE_PNPM_DESIGN.md)、[Python](WORKSPACE_PYTHON_DESIGN.md)、[PortableGit](WORKSPACE_GIT_DESIGN.md) 文档中。

## 产品约束

- 默认检测现有环境；不把 Devbox 变成项目依赖、锁文件或全局 PATH 的隐式管理器。
- 用户安装的工具应能脱离 Devbox 使用。工作区工具只管理明确声明的入口和目录，项目依赖仍由项目工具管理。
- 配置变更可见且可恢复。工作区目录变化时核对目标；失败时保留可恢复内容并说明位置。
- 以组合复用现有检测、任务、下载和目录事务能力。新增渠道与引擎通过业务边界接入，不让 UI 绑定单一发行来源。
- 原生界面优先使用 MyGo 控件和 Base Nova 共享样式；主操作清晰，窄窗和键盘流程可用。

## 文档分工

- [`README.md`](README.md)：项目介绍和开发入口。
- [`AGENTS.md`](AGENTS.md)：开发协作、架构和验证规则。
- [`ARCHITECTURE.md`](ARCHITECTURE.md)：当前模块边界、依赖方向、调用与状态归属。
- 根目录领域文档：用户可见行为、关键约束和特定领域方案。
- `internal/**/index.md`：包职责及直属文件导航。

实现行为与本文不一致时，以代码为准，并在同一改动中修正对应文档。
