# Windows 工作区 PortableGit

Windows 上选中工作区后，Git 卡片提供 PortableGit 的按需安装、更新和卸载。在全局模式下仍由 WinGet 安装 Git。macOS 和 Linux 沿用各自的 Git 渠道。工作区安装管理工具文件，使用 Git 时仍按 Git 的规则读取仓库配置、用户配置和凭据。

## 官方发行包

- 服务复用应用代理和 GitHub 最新稳定发行版跳转，固定本次 `vX.Y.Z.windows.N` 标签。发行号 `N=1` 的文件名用 `X.Y.Z`，后续发行号用 `X.Y.Z.N`。按原生平台选 `64-bit` 或 `arm64`。Windows x64 最低 Windows 10，ARM64 最低 Windows 11；不支持的系统不提供该渠道。[平台要求](https://gitforwindows.org/requirements.html)
- 从固定版本的官方发行说明取文件名对应的 SHA-256。只接受精确且唯一的文件名记录，通过下载大小、超时和摘要校验后才准备安装。更新按数值比较四段标签版本，已是同一版本时复检后跳过下载，服务端版本较旧时保留现有安装。
- 在应用私有目录中运行已核验的 SFX，使用上游的 `-y -gm2` 和包内默认 `%%S\\PortableGit`，避免把工作区路径作为自解压参数。启动前核对包内目标声明。解压与 `post-install.bat` 继承仅供该子进程使用的私有用户配置和临时目录，并随任务取消。检查上游脚本完成标记、Git 实际版本及随附程序，随后用目录句柄把普通文件复制到工作区同盘暂存。复制保留 MSYS 用来标记 `/etc/mtab` 的 Windows SYSTEM 属性。最终用目录事务发布到工作区。[安静解压说明](https://gitforwindows.org/zip-archives-extracting-the-released-archives.html) · [上游自解压构建](https://github.com/git-for-windows/build-extra/blob/main/portable/release.sh) · [便携版说明](https://github.com/git-for-windows/build-extra/blob/main/portable/root/README.portable)

## 目录、操作和交接

- 整套发行放在 `<工作区>/.local/opt/git`。Git 卡片复用既有工作区检测和任务接口，管理弹窗提供可复制的 `cmd` 目录。用户可以通过完整路径运行，或者在当前终端会话选择该目录。应用不写入用户或系统 PATH、Shell 配置或 Git 配置，不注册文件关联。项目根 `.git` 和不同工作区各自独立。
- 安装记录存应用配置，保存版本、架构、关键入口及目录树摘要。普通检测离线核对本地记录和关键文件，无需执行工作区命令。未知目录或关键文件变化时报告恢复提示，不提供覆盖操作。更新、卸载核验受管目录和确认快照，旧目录保留位置记录在任务输出。卸载和本地检测直接读取受管记录，无需访问发行服务。发布与失败回退复用目录事务，终态刷新所在工作区的卡片，并使可能命中该路径的 Git 全局检测缓存失效。
- 后端使用工作区专用渠道 `portable_git`。PortableGit 与 pnpm 共用目录维护流程，各渠道独立解析发行和准备文件。前端安装策略通过渠道在 Git 卡片的工作区管理入口和弹窗呈现 PortableGit，并复用终端目录复制、任务和卸载确认。

## 维护与验收关注点

核对 x64 与 ARM64 官方资源、摘要和包内入口。Windows 实机覆盖含中文及空格的工作区路径、安装后运行 Git、工作区隔离、更新失败回退、离线卸载和文件占用。发行来源负责准备和核验内容；目录发布、恢复和检测复用既有工作区事务。
