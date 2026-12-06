# 在工作区终端打开

## 用户操作

macOS 和 Windows 桌面端选中工作区后，点击应用右上角的「终端」。会话以工作区为当前目录，优先使用本次核验通过的 Node.js/npm 和 pnpm，Windows 同时接入 PortableGit。空工作区也能打开。两个工作区打开两次，各自使用点击时的目录和环境。退出 Devbox 后，终端继续使用。

「终端」按钮在各页面共用，窄窗显示图标。全局模式下按钮可聚焦，提示先选择工作区。发起操作后显示「正在打开工作区终端…」，准备期间抑制重复点击。点击「取消」、关闭加载通知或切回全局，都会取消尚在准备的请求。系统接受启动后关闭通知，由终端窗口反馈。工作区失效、工具核验失败或启动交付失败时，在原页面显示原因及处理方式。

## 跨端边界

| 层 | 职责 |
| --- | --- |
| 工作区前端 | 从作用范围上下文取得当前目录，沿用既有请求取消、状态和错误反馈。前端只传目录，不拼命令、PATH 或执行文件路径。 |
| 工作区终端服务 | 新增普通 MyGo 调用 `WorkspaceTerminalService.open(project)`，返回成功或错误。服务先确认平台，再校验并持有工作区目录，组合工具目录与当前环境，启动会话。绑定集中在 `main.go`。 |
| 开发工具模块 | 从已打开的工作区解析支持的发行及其核验结果，提供启动前的目录身份复核。复用已有各工具的安装记录、活动条目和整树校验。工具模块无终端依赖。 |
| 平台启动 | 接收已核验的目录与发行路径。Windows 直接启动系统 PowerShell 新控制台，macOS 将一次性启动文件交给系统「终端」。 |

工作区终端服务依赖 `projectdir` 与 `devtools`，共用目录和发行核验。工具目录解析在 `devtools` 内是一个普通 Go 入口。每个平台的启动实现使用相同的已核验工作区和发行路径，分别组装会话环境和交付给终端宿主。新增工具或发行渠道时，由工具模块提供已核验入口。

## 入口准入和会话环境

- 使用 [受限目录打开和位置核对](internal/projectdir/directory.go)，针对同一目录句柄现读本地记录和文件。复用 [PortableGit](internal/devtools/scoped_git_windows.go)、[Node.js](internal/devtools/scoped_node_record.go) 和 [pnpm](internal/devtools/scoped_pnpm.go) 的工作区检测与 [目录整树核验](internal/devtools/workspace_bundle.go)。卡片缓存、全局回退结果和前端路径都不能用于启动。探测只读，不启动工作区程序、查询发行服务或读取备份。
- 入口目录从通过核验的主入口推导。Windows 顺序为 Git 的 `cmd` 目录、Node.js 发行根和 pnpm 发行根。macOS 顺序为 Node.js 的 `bin` 和 pnpm 发行根。Node.js/npm 共用一项。整树校验沿用安装记录中的摘要和各工具的链接规则，避免单个入口正确时把同目录额外命令加入优先搜索范围。
- 目标和活动记录都缺失时视为普通缺装。已有目标或活动记录时，核验不过就报告具体工具和原因，请用户先重新检测、完成正在进行的维护，或按已有卡片提示处理。这样打开终端时不会在用户以为工作区 Git 已接入的情况下使用全局 Git。文件核验与系统执行策略由各自的入口判断，原生工具能否实际运行在终端验收。共享 `.local/bin` 可能包含自装或未核验的命令，首版不批量加入。Python `.venv` 由用户按需激活。
- 每个会话只改写自身的 PATH。前置本次核验通过的目录，去掉继承 PATH 中当前工作区的已知入口、空项和相对路径，其余绝对路径保留顺序。要加入的入口目录含平台 PATH 分隔符时返回明确信息。沿用当前用户主目录、配置和凭据。
- 当前平台的发行共用 30 秒核验预算，超时给出准备超时错误。打开工作区和启动前的目录身份复核使用外层调用上下文。目录变化时请用户重试，各发行的整树只读一次。外层取消会停止准备并关闭加载通知。会话只提供启动时的路径优先级，用户可以在终端内改目录或环境，路径上的发行内容仍可在之后更新。

## Windows 启动与反馈

以 Devbox 进程继承的环境为底座，按大小写不敏感的变量名读取并只写一个 PATH。比较入口目录时统一大小写、分隔符和结尾斜杠。

通过 Windows 系统目录 API 定位系统 `powershell.exe`，复用现有 [Windows PowerShell 定位代码](internal/localcmd/powershell_windows.go)里的系统相对位置。启动入口需要绝对路径，现有非交互调用的查找行为保留。参数固定 `-NoLogo -NoProfile`，使会话启动时不会因用户 Profile 重排 PATH。Windows PowerShell 5.1 自带交互能力，无需安装 PowerShell 7 或 Windows Terminal。

Windows 实现通过 Go 的 Windows `syscall.StartProcess` 交给 `CreateProcessW` 创建新控制台，用标准库处理命令行参数和 Unicode 环境块。Go 设置 `STARTF_USESTDHANDLES`，Devbox 提供三个空标准句柄槽并禁用句柄继承，Windows 创建新控制台时填入交互句柄。释放进程句柄后即报告系统已接受启动，终端同 Devbox 的任务和请求生命周期独立。当前 localcmd 的运行入口将命令纳入可取消的 Job 并隐藏窗口，继续用于安装和采集。 [Go Windows 启动实现](https://go.dev/src/syscall/exec_windows.go) · [新控制台句柄](https://learn.microsoft.com/en-us/windows/console/getstdhandle#attachdetach-behavior) · [PowerShell 5.1 启动参数](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_powershell_exe?view=powershell-5.1) · [localcmd 运行入口](internal/localcmd/output_windows.go)

## macOS 启动与反馈

Go 在用户的临时目录创建仅用户可读写执行的 `.command` 文件，通过 `open -b com.apple.Terminal` 交给系统「终端」。文件开始执行时自行删除，切入核验过的工作区，并用「终端」传入的 PATH 组装工作区环境。引号、空格和其他路径字符以 Shell 字面量传入。交互会话使用系统 zsh 的 `-fi`，跳过用户启动文件，用户配置的别名和提示符因此不会在这次会话中加载。系统级 `/etc/zshenv` 仍由 zsh 处理。全局工具继续使用继承 PATH 中的绝对路径。

Go 在交付失败或提前取消时移除启动文件。`open` 成功表示 LaunchServices 接受交付，窗口和会话随后由「终端」管理。目录身份在派发前核验，启动文件执行时使用这些路径当时对应的目录。交付后若系统未执行文件，文件留在系统临时目录。文件开始后的目录切换错误在终端内显示。 [macOS 启动实现](internal/workspaceterminal/launch_darwin.go)

## macOS 实机验收

1. 分别在系统「终端」未运行和已运行时打开工作区，包含空目录以及带空格、中文、单引号和美元符的路径。确认可输入、`pwd` 正确，启动文件已清理。
2. 安装 Node.js/npm 与 pnpm 后，通过 `command -v node npm pnpm` 核对入口并运行版本命令。确认全局工具如 Homebrew 的绝对路径仍可用，已有普通终端会话的环境保持原值。
3. 从两个工作区分别打开会话，检查目录与工具命中互不影响。验证取消准备、目录在启动前变化、失效发行、窄窗按钮和退出 Devbox 后的会话存续。

## Windows 实机验收

Windows 页头按钮和绑定已接入，待用打包应用执行以下验收。

1. 从空工作区打开终端，确认 PowerShell 可输入并显示输出。用已受管、缺装、并发维护替换目录、额外入口、继承 `Path` 已含工作区目录及其常见路径变体的样本，检查加入的目录、错误与 PATH 顺序。
2. 测试含中文、空格、括号的工作区路径。检查 `Get-Location`，通过 `Get-Command git,node,npm,pnpm` 检查命令来源，并实际执行各自的 `--version`。检查外部终端中的原全局 Git 路径与用户 PATH。
3. 连续打开 A、B 两个工作区，确认会话互不影响，关掉 Devbox 后仍可输入、查看输出并退出终端。验证键盘操作、窄窗按钮与焦点、通知取消和切回全局，以及目录被移动、权限受限和原生启动报错时的反馈。覆盖 Windows 默认控制台和 Windows Terminal 作为系统默认宿主的实际表现。
4. 实测装有三套发行的工作区从点击到可输入的冷、热启动耗时，单独记录 PortableGit 约 441 MB 发行的整树核验时间。若三套发行合计影响日常启动，先量化只安装 PortableGit 时的耗时，再决定首版的发行范围。 [PortableGit 实机验收](WORKSPACE_GIT_DESIGN.md#验收)

## 独立方案复审

全量复审覆盖菜单与前端状态、MyGo 调用、目录与发行记录、PATH 继承、原生启动、退出生命周期和 Windows 验收。根据复审，区分准备超时与调用取消，清理继承 PATH 中当前工作区的已知入口，启动前轻量复核发行目录身份。已有发行核验失败时统一给出错误，普通缺装继续支持打开。

复杂度复核保留一个入口和一次普通调用。macOS 方案复审确认，两端共用工具和工作区核验，平台分别选择发行并交付给系统终端宿主。macOS 使用临时命令文件传递单次会话的目录和 PATH，交付及会话反馈按各自的平台边界验收。
