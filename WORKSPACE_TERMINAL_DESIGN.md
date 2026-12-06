# 在工作区终端打开

## 用户操作

macOS 和 Windows 桌面端选中工作区后，点击应用右上角的「终端」。会话以工作区为当前目录，优先使用本次核验通过的 Node.js/npm 和 pnpm，Windows 同时接入 PortableGit。空工作区也能打开。两个工作区打开两次，各自使用点击时的目录和环境。退出 Devbox 后，终端继续使用。

在「设置 → 工作区终端」选择右上角按钮使用的宿主。选择后自动保存，所有工作区的后续打开操作共用该偏好。保存期间页头提示正在保存，完成后可打开新会话。macOS 提供系统「终端」、iTerm2 和 Ghostty，Windows 提供系统默认终端和 Windows Terminal。未检测到的选项标为「不可用」。已选宿主不可用时，可以在设置中改选。

「终端」按钮在各页面共用，窄窗显示图标。全局模式下按钮可聚焦，提示先选择工作区。准备阶段可以点击「取消」、关闭加载通知或切回全局。进入交付阶段后，通知显示「正在等待终端响应」，等待期间抑制重复打开。系统接受启动后关闭通知，由终端窗口反馈。工作区失效、工具核验失败或启动交付失败时，在原页面显示原因及处理方式。

## 跨端边界

| 层 | 职责 |
| --- | --- |
| 设置页 | 展示服务返回的宿主和可用性，保存用户选择并反馈结果。 |
| 工作区前端 | 从作用范围上下文取得当前目录，沿用既有请求取消、状态和错误反馈。前端只传目录，不拼命令、PATH 或执行文件路径。 |
| 工作区终端服务 | `WorkspaceTerminalService.getSettings()` 读取选择和当前可用性，`saveTerminal(id)` 保存平台宿主标识，`open(project, handoff)` 校验工作区与工具目录并启动会话，通过请求专属 Channel 报告即将交给的宿主。绑定集中在 `main.go`。 |
| 开发工具模块 | 从已打开的工作区解析支持的发行及其核验结果，提供启动前的目录身份复核。复用已有各工具的安装记录、活动条目和整树校验。工具模块无终端依赖。 |
| 平台启动 | 登记本平台可用的宿主及其发现和启动函数。Windows 通过默认控制台或 `wt.exe` 启动系统 PowerShell，macOS 通过各宿主的入口启动交互登录 zsh。 |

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

选择系统默认终端时，通过 Go 的 Windows `syscall.StartProcess` 交给 `CreateProcessW` 创建新控制台，用标准库处理命令行参数和 Unicode 环境块。Go 设置 `STARTF_USESTDHANDLES`，Devbox 提供三个空标准句柄槽并禁用句柄继承，Windows 创建新控制台时填入交互句柄。释放进程句柄后即报告系统已接受启动，终端同 Devbox 的任务和请求生命周期独立。当前 localcmd 的运行入口将命令纳入可取消的 Job 并隐藏窗口，继续用于安装和采集。 [Go Windows 启动实现](https://go.dev/src/syscall/exec_windows.go) · [新控制台句柄](https://learn.microsoft.com/en-us/windows/console/getstdhandle#attachdetach-behavior) · [PowerShell 5.1 启动参数](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_powershell_exe?view=powershell-5.1) · [localcmd 运行入口](internal/localcmd/output_windows.go)

显式选择 Windows Terminal 时，通过本机用户的 `wt.exe` 应用执行别名交付 `new-tab -d .`。工作区由进程工作目录传入，窗口或标签页由宿主设置决定。此参数组合在 Windows Terminal 1.0 已可用。系统 Windows PowerShell 用 `-NoExit -Command` 在交互前设置经组装的 PATH，覆盖宿主配置中的 PATH。PATH 值按 Base64 作为数据传递，超过 Windows 进程启动命令行长度时提示缩短 PATH 或改选系统默认终端。 [Windows Terminal 参数](https://learn.microsoft.com/en-us/windows/terminal/command-line-arguments) · [Windows Terminal 1.0 参数实现](https://github.com/microsoft/terminal/blob/v1.0.1401.0/src/cascadia/TerminalApp/AppCommandlineArgs.cpp#L293-L305)

## macOS 启动与反馈

应用由 LaunchServices 按各自的应用标识发现。系统「终端」通过 `open -b` 接收仅用户可读写执行的 `.command` 文件。文件开始执行时自行删除，进入共用的登录 zsh 启动流程。 [命令文件启动实现](internal/workspaceterminal/launch_darwin.go)

Ghostty 通过 `open -n -b … --args` 启动本次工作区的独立实例，由 `--working-directory` 设置目录。iTerm2 通过 AppleScript 的 `create window with default profile command` 创建窗口，启动命令切入工作区。macOS 可能在首次请求时询问是否允许 Devbox 控制 iTerm2，拒绝时在原页面提示系统设置入口。 [Ghostty 启动实现](internal/workspaceterminal/ghostty_darwin.go) · [iTerm2 启动实现](internal/workspaceterminal/iterm2_darwin.go)

三个宿主共用一次性的 `.zshenv`，接入宿主启用的 zsh 集成，恢复原有 `ZDOTDIR` 并加载用户启动配置。首次进入 zsh 行编辑器时，恢复工作区目录、应用工作区工具优先级并重绘提示符。关闭行编辑器时，在首轮 `precmd` 中设置目录和 PATH。初始化只执行一次，会话中的后续目录与环境由用户控制。 [登录 zsh 启动实现](internal/workspaceterminal/login_zsh_darwin.go)

Go 在交付失败或提前取消时清理临时启动文件。`open` 成功表示 LaunchServices 接受交付，iTerm2 通过 AppleScript 返回开窗结果，宿主随后管理窗口和会话。目录身份在派发前核验，宿主启动时使用这些路径当时对应的目录。启动文件由 Shell 在启动时清理，若宿主未启动 Shell，文件留在系统临时目录。

## 终端选择验收

1. 在设置页核对系统默认选项、已安装应用和不可用状态。切换宿主后重启 Devbox，确认设置和页头按钮沿用同一选择。模拟窗口聚焦时读取失败，检查上次读取的选项和重试入口。
2. 各选项分别在宿主未运行和已运行时打开工作区。确认窗口或标签页归属、起始目录、工作区工具优先级和退出 Devbox 后的会话存续。宿主提示确认执行 `.command` 时，确认后检查启动文件已移除。
3. 移除已选的第三方应用或关闭 Windows Terminal 的执行别名，再尝试打开。检查设置页能显示不可用状态并切回系统选项。核对配置文件损坏时可重新选择。换选后立即点击页头，确认保存期间有相应提示，保存成功后使用新宿主，失败时保留原选择。
4. 分别用 Windows Terminal 1.17 和当前版本开窗。给终端配置文件设置自定义 `PATH`，核对 PowerShell 的 `Get-Location`、`$env:Path` 和 `Get-Command git,node,npm,pnpm`。在宿主配置复用窗口时连续打开两个工作区，核对各标签页的 PATH 和目录。

## macOS 实机验收

1. 分别在系统「终端」未运行和已运行时打开工作区，包含空目录以及带空格、中文、单引号和美元符的路径。确认可输入、`pwd` 正确，启动文件已清理。
2. 安装 Node.js/npm 与 pnpm 后，通过 `command -v node npm pnpm` 核对入口并运行版本命令。确认全局工具如 Homebrew 的绝对路径仍可用，已有普通终端会话的环境保持原值。
3. 从两个工作区分别打开会话，检查目录与工具命中互不影响。验证取消准备、目录在启动前变化、失效发行、窄窗按钮和退出 Devbox 后的会话存续。
4. 在 Ghostty 和 iTerm2 未运行及已有窗口时分别打开工作区。三个宿主都核对日常 zsh 提示符、别名、`pwd` 和 `command -v node npm pnpm`。用启动配置切换目录、用首轮 `precmd` 加入全局工具目录，核对工作区目录和工具优先级。iTerm2 首次打开时验收等待授权、允许和拒绝的反馈。

## Windows 实机验收

Windows 页头按钮和绑定已接入，待用打包应用执行以下验收。

1. 从空工作区打开终端，确认 PowerShell 可输入并显示输出。用已受管、缺装、并发维护替换目录、额外入口、继承 `Path` 已含工作区目录及其常见路径变体的样本，检查加入的目录、错误与 PATH 顺序。
2. 测试含中文、空格、括号的工作区路径。检查 `Get-Location`，通过 `Get-Command git,node,npm,pnpm` 检查命令来源，并实际执行各自的 `--version`。检查外部终端中的原全局 Git 路径与用户 PATH。
3. 连续打开 A、B 两个工作区，确认会话互不影响，关掉 Devbox 后仍可输入、查看输出并退出终端。验证键盘操作、窄窗按钮与焦点、通知取消和切回全局，以及目录被移动、权限受限和原生启动报错时的反馈。覆盖 Windows 默认控制台和 Windows Terminal 作为系统默认宿主的实际表现。
4. 实测装有三套发行的工作区从点击到可输入的冷、热启动耗时，单独记录 PortableGit 约 441 MB 发行的整树核验时间。若三套发行合计影响日常启动，先量化只安装 PortableGit 时的耗时，再决定首版的发行范围。 [PortableGit 实机验收](WORKSPACE_GIT_DESIGN.md#验收)

## 独立方案复审

全量复审覆盖菜单与前端状态、MyGo 调用、目录与发行记录、PATH 继承、原生启动、退出生命周期和 Windows 验收。根据复审，区分准备超时与调用取消，清理继承 PATH 中当前工作区的已知入口，启动前轻量复核发行目录身份。已有发行核验失败时统一给出错误，普通缺装继续支持打开。

复杂度复核保留一个入口和一次普通调用。两端共用工具和工作区核验，平台分别选择发行并交付给终端宿主。macOS 各宿主共用 PATH 组装，终端内按各自启动方式应用。交付及会话反馈按平台边界验收。
