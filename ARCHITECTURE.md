# Devbox 架构

Devbox 使用 MyGo 承载 React 界面和 Go 本机服务。前端负责展示与交互，Go 负责系统访问、业务编排和业务数据持久化，双方通过自动生成的类型化接口通信。

开发与验证遵循 [项目规则](AGENTS.md)，产品目标和待实现功能见 [产品设计](DESIGN.md)及[全局代理模块设计](PROXY_DESIGN.md)。目录入口见 [前端索引](src/index.md) 和 [后端索引](internal/index.md)。各目录的 `index.md` 记录职责及直属文件、子目录入口，通信与行为契约集中在本文。

## 入口与职责

默认桌面入口使用 React。向构建后的应用可执行文件传入 `--native-preview` 会挂载 MyGo 原生界面，并沿用退出守卫。预览打开概览页，提供本机与工作区开发工具、代理设置，以及 macOS 和 Windows 的终端偏好与启动。导航、抽屉和工作区历史保存在窗口内，主题切换使用 MyGo 应用级外观设置。代理侧栏与表单共用已保存的配置，终端偏好沿用现有配置文件。[原生界面索引](internal/ui/index.md)

| 位置 | 职责 |
| --- | --- |
| [main.go](main.go) | 分派系统代理查询子命令，组装 Go 服务和退出清理，创建窗口并启动 MyGo 应用 |
| [quit_guard.go](quit_guard.go) | 将最后窗口关闭转为应用退出，管理退出阶段、会话结束标记与弹窗防重，支持注册式退出守卫 |
| [mygo.config.ts](mygo.config.ts) | 配置前端开发地址、构建命令、产物和接口生成路径 |
| [src/main.tsx](src/main.tsx) | 恢复上次路由，挂载 React、StrictMode、HashRouter、应用级配置状态和浮动提示 |
| [src/app.tsx](src/app.tsx) | 将合法路由映射为页面，组合应用外壳、导航和页面 |
| [src/app-routes.ts](src/app-routes.ts) | 定义路由及标题，校验路径，保存与恢复上次页面 |
| [src/features](src/features/index.md) | 按业务组织页面、组件、Hook 和业务内工具 |
| [src/features/runtime-env](src/features/runtime-env/index.md) | 概览页的运行环境展示 |
| [src/features/devtools](src/features/devtools/index.md) | 工具目录、检测卡片、安装详情与本机安装操作 |
| [src/features/settings](src/features/settings/index.md) | 代理设置、配置恢复、连接检查和工作区终端选择 |
| [src/components/ui](src/components/ui/index.md) | shadcn 基础组件，由业务组件组合使用 |
| [src/lib](src/lib/index.md) | 已被复用的通用前端工具 |
| [src/mygo.ts](src/mygo.ts) | MyGo 生成的 TypeScript 类型与服务调用入口 |
| [internal/systeminfo](internal/systeminfo/index.md) | 当前的系统信息业务，包括采集、快照存储与服务编排 |
| [internal/runtimeenv](internal/runtimeenv/index.md) | 用户主目录和默认登录 Shell 查询 |
| [internal/shellenv](internal/shellenv/index.md) | Unix 登录 Shell 配置文件的 Devbox `PATH` 标记块检测、写入与移除 |
| [internal/devtools](internal/devtools/index.md) | 本机开发工具检测与 macOS、Windows、Ubuntu 的安装 |
| [internal/projectdir](internal/projectdir/index.md) | 工作区目录校验、受限目录根打开、子进程独立 Home 覆盖与 `ProjectDialog` MyGo 绑定服务 |
| [internal/workspaceterminal](internal/workspaceterminal/index.md) | 终端偏好、可用宿主发现与工作区会话启动 |
| [internal/proxy](internal/proxy/index.md) | 代理配置、路由解析和连接检查 |
| [internal/configfile](internal/configfile/index.md) | 配置文件定位和 JSON 写入 |
| [internal/localcmd](internal/localcmd/index.md) | 本机命令执行、输出与子进程取消 |
| [internal/readcache](internal/readcache/index.md) | 同项读取协调与会话内结果复用 |

应用外壳通过属性接收侧栏、面包屑、页头操作区和页面内容。页面组合业务组件；导航组织入口与路由信息。新增业务沿用 `src/features/<业务>` 和 `internal/<业务>` 的组织方式。

## 模块边界与依赖方向

```mermaid
flowchart TD
    Entry[应用入口与路由] --> View[页面与业务组件]
    View --> UI[shadcn 基础组件]
    View --> Hook[业务 Hook]
    Hook --> Client[MyGo 生成接口]
    Client --> Service[Go Service]
    Service --> System[系统信息]
    Service --> Environment[运行环境]
    Service --> ShellEnv[Shell PATH 配置]
    ShellEnv --> Environment
    Service --> DevTools[开发工具检测与安装]
    Service --> ProjectDialog[项目目录绑定]
    Service --> WorkspaceTerminal[工作区终端]
    WorkspaceTerminal --> DevTools
    WorkspaceTerminal --> ProjectDirectory
    WorkspaceTerminal --> ConfigFile
    DevTools --> ProjectDirectory[项目目录]
    ProjectDialog --> ProjectDirectory
    Service --> Proxy[代理设置]
    System --> Collector[系统采集]
    System --> Snapshot[快照存储]
    System --> ReadCache[会话读取缓存]
    Environment --> ReadCache
    DevTools --> ReadCache
    Proxy --> ReadCache
    Proxy --> Network[路由解析与连接检查]
    Proxy --> Settings[代理配置存储]
    Snapshot --> ConfigFile[配置文件定位与 JSON 写入]
    Settings --> ConfigFile
    Collector --> Command[本机命令执行]
    Environment --> Command
    DevTools --> Command
    Network --> Command
```

- 页面负责组合刷新入口，卡片负责展示。[use-refreshable.ts](src/hooks/use-refreshable.ts) 协调系统信息、运行环境和开发工具的首次读取、手动刷新与取消。设置表单管理独立的读取、写入和连接检查。
- Go Service 组合具体采集与存储能力，负责业务顺序、超时和错误处理。被绑定服务的导出方法属于前端可调用契约。
- 采集模块负责系统接口与平台命令，存储模块负责文件格式与读写，二者通过数据模型协作。
- [localcmd](internal/localcmd/index.md) 执行本机命令并管理子进程，业务模块指定命令、环境和上下文，按需要捕获或实时接收输出。Windows 的显卡和磁盘采集共用 PowerShell JSON 查询入口。
- Go 业务服务持有各自的缓存。[readcache](internal/readcache/index.md) 复用最近成功的读取结果，协调同一项的并发读取。业务服务决定有效期与主动刷新的语义。
- 业务界面通过 shadcn 组件和内置变体组合。业务内的格式化和请求逻辑位于所属业务目录。
- 当前采用具体函数组合。公共模块与接口的提取以实际复用、替换实现或依赖解耦需求为依据。

## 通信与执行方式

### 当前通信入口

Go 在 `main.go` 中注册系统信息服务 `SystemService`、运行环境服务 `EnvironmentService`、Shell 环境服务 `ShellEnvService`、开发工具服务 `DevToolsService`、代理设置服务 `ProxyService`、目录操作 `ProjectDialog` 和工作区终端服务 `WorkspaceTerminalService`。前端通过 `src/mygo.ts` 中生成的接口调用它们。

`src/mygo.ts` 是生成产物，类型与方法签名以 Go 定义为源。修改 Go 对外契约后运行 `bun run generate`，同步调整调用方并检查类型。前端共用生成类型与调用入口。

MyGo 接口生成会执行应用入口直到 `App.Run`。入口中保持服务注册和应用组装；需要读写业务数据的初始化工作放在适当的应用生命周期或业务调用中。

### 同步与异步

前端调用返回 Promise，通过 `await` 等待结果，界面仍可响应。每次 MyGo 绑定调用在独立 goroutine 中执行；Go 服务内部按业务顺序执行，只有独立工作才并行。

概览和开发工具的缓存读取与重新采集共用普通调用。概览页的系统信息与运行环境卡片各自发起独立请求并按结果更新。Go 在系统信息采集中并行查询 GPU 和磁盘。原生页面直接调用相同的 Go 服务。MyGo 管理页面读取的后台执行和取消，界面保留每项最后一次成功的结果。原生工具卡片按工具和作用范围回读任务，切页停止观察，服务继续处理已提交的任务。

普通调用是当前默认方式；Channel、Event 和后台任务在出现对应需求时按下表引入。

| 实际需求 | 通信与生命周期约定 |
| --- | --- |
| 查询数据、保存配置、执行一次操作 | 普通调用返回结果或错误；明确成功是否包含持久化完成 |
| 单次调用持续产生日志、输出或进度 | 使用 MyGo Channel，随该次调用结束或取消 |
| 数据变化需要通知其他监听者或窗口 | 使用类型化 Event 通知变化，由所属业务协调查询与状态更新 |
| 页面离开后仍需运行的安装、构建等任务 | 由 Go 管理任务生命周期，启动返回任务标识，并提供状态查询和显式取消 |

通信方式与任务形式按输出形式、取消方式和任务与页面的生命周期关系选择。

### 取消、错误与并发

- 读取和连接检查使用 `AbortController`。刷新会取消同一项的旧请求，离开页面会取消页面关联读取。代理配置读取随应用生命周期取消。代理保存和恢复继续执行，完成后通过全局通知反馈。
- Go 耗时调用接收 `context.Context`，并传给支持取消的系统接口、外部命令和网络操作。每项采集由业务服务设置期限，等待同项缓存读取时也可取消。
- Go 返回的错误使前端 Promise 拒绝。Hook 将其转换为界面状态，组件展示提示并提供重试；取消的请求保持安静。
- 多个 MyGo 调用可以同时执行。同项快照读取、重新采集和保存串行执行，不同数据项可并行。文件使用临时文件写入后替换。
- `ProxyService` 持有代理配置，用互斥锁协调读取、保存与恢复。连接检查使用每次调用传入的表单草稿。

## 状态与持久化归属

| 数据 | 归属与保存方式 |
| --- | --- |
| 系统信息 | 本机采集为数据来源，`SystemService` 保留本次运行中最近一次采集结果，文件快照供下次启动读取 |
| 当前展示的快照、刷新中和错误 | 查询 Hook 的 React 内存状态 |
| 运行环境 | `EnvironmentService` 的会话内结果，由运行环境卡片独立刷新 |
| Shell PATH 标记块 | `ShellEnvService` 按用户显式操作读写 Unix 登录 Shell 配置文件（Zsh 的 `.zshrc`，Bash 的 `.bash_profile`、`.bash_login`、`.profile` 或 `.bashrc`）中的 `# >>> devbox path >>>` 标记块；修改已有文件时在同目录保留恢复副本 |
| 开发工具检测结果 | `DevToolsService` 的会话内结果，按工具单独刷新 |
| 工具安装任务与最近输出 | `DevToolsService` 按工具和作用范围保留本次运行中最近的任务与输出，页面负责查询与展示 |
| 工作区工具安装记录 | `DevToolsService` 按工具标识和规范工作区路径保存发行与入口核验信息。Python 另记录 `.venv` 的实例标识和基础构建，见[工作区工具隔离](#工作区工具隔离) |
| 工作区 Node.js 运行时记录 | `DevToolsService` 按规范工作区路径保存活动运行时和上一套可切回的运行时。记录包含发行包、Node.js/npm 版本、入口和整目录摘要 |
| 代理设置 | `ProxyService` 和 `os.UserConfigDir()/devbox/proxy.json` |
| 已保存的代理设置和写入状态 | 应用级 React Context，供侧栏与设置页读取 |
| 系统代理展示结果 | `ProxyService` 管理 30 秒缓存，前端共享最新展示结果 |
| 代理表单草稿和连接检查状态 | 设置页面的 React 内存状态 |
| 工作区终端偏好 | `WorkspaceTerminalService` 将宿主标识写入 `os.UserConfigDir()/devbox/terminal.json`。应用级 React Context 协调保存，设置页管理读取和显示 |
| 主题、侧栏展开状态、上次页面、作用范围模式、已确认的工作区目录、已确认的默认工作区目录与最近目录 | 前端 `localStorage`，分别由主题、外壳、路由和工作区作用范围模块管理 |

业务数据的存储格式、兼容性和采集策略由 Go 管理。前端本地存储用于界面偏好。主题在 [index.html](index.html) 中先恢复，再由主题模块切换；调整主题存储约定时需要同时核对这两个入口。

## 系统信息模块

### 后端组成

| 文件 | 职责 |
| --- | --- |
| [model.go](internal/systeminfo/model.go) | 定义 `SystemInfo`、`GPUInfo` 和带采集时间的 `SystemSnapshot` |
| [service.go](internal/systeminfo/service.go) | 提供 `Get`，协调内存、文件快照和重新采集 |
| [collector.go](internal/systeminfo/collector.go) | 采集本机数据，协调独立的 GPU、磁盘查询 |
| [snapshot_store.go](internal/systeminfo/snapshot_store.go) | 解析文件位置、读取和校验快照、写入并替换快照文件 |
| `graphics_<平台>.go` | 通过对应平台的系统命令读取 GPU 信息 |
| `storage_<平台>.go` | 读取物理磁盘总容量，按整块磁盘计数；此处的 storage 指磁盘采集 |

一次系统采集的预算为五秒，其中并行的 GPU 和磁盘查询各有三秒预算。可选项失败或超时仍保留其他字段。数值缺失为 `null`，GPU 列表缺失归一化为 `[]`。整体采集取消或超时时返回错误。

### 接口契约

| 前端调用 | 成功返回 | 行为与错误 |
| --- | --- | --- |
| `SystemService.get(false)` | `SystemSnapshot` | 依次使用内存快照、兼容的文件快照和本机采集。文件读取失败时记录日志并采集 |
| `SystemService.get(true)` | `SystemSnapshot` | 重新采集并更新快照。采集失败时保留已有快照，文件保存失败时记录日志并返回本次结果 |

`SystemSnapshot` 包含 `info` 和 `collectedAt`。`collectedAt` 是采集完成的 UTC 时间，经生成接口表示为字符串。

### 页面加载与刷新

[概览页](src/features/workspace/workspace-page.tsx) 分别读取系统信息和运行环境，两张卡片通过共用 [info-card.tsx](src/components/info-card.tsx) 各自提供独立刷新与失败重试。首次读取期间显示骨架占位，刷新期间保留已有数据。离开页面时取消两项读取。

### 快照文件

文件位置为 `os.UserConfigDir()/devbox/system-info.json`，macOS 对应 `~/Library/Application Support/devbox/system-info.json`。

当前文件格式版本为 `2`，包含 `version`、`info` 和 `collectedAt`。读取时校验版本、采集时间非零、操作系统和架构，额外的 JSON 字段会被忽略。旧格式或不兼容快照会在下次成功采集并写入后被替换。快照和代理设置通过 `configfile` 定位文件并写入同目录临时文件，完成编码和关闭后再替换目标文件。

## 运行环境

概览页在系统信息右侧显示[运行环境卡片](src/features/runtime-env/environment-card.tsx)，内容较窄时改为纵向排列。`EnvironmentService.get(false)` 使用本次运行中的结果，首次读取时查询用户主目录和默认登录 Shell。点击运行环境卡片的刷新按钮时调用 `get(true)` 重新读取。

`homeDir` 由 Go 的 `os.UserHomeDir` 读取，桌面端取自进程的 `HOME` 或 `USERPROFILE`。在 macOS 和 Linux 上，`loginShell` 通过 UID 查询系统账号，分别调用 `/usr/bin/dscacheutil` 和 `/usr/bin/getent`。查询期限为两秒。主目录缺失、默认登录 Shell 查询失败或平台不适用时，对应字段为空，页面显示“暂不可用”。

## 开发工具检测

前端的[工具目录](src/features/devtools/tool-catalog.ts) 定义开发工具页的分组、工具标识、名称、检测方法和展示范围。分组按主要用途和语言生态划分，平台限制按工具条目声明。前端通过 MyGo 运行时读取平台，隐藏无适用工具的分组。Go 检测服务负责平台校验和命令定位。

| 开发工具分组 | 当前工具 |
| --- | --- |
| 系统包管理器 | macOS 上的 Homebrew，Windows 上的 WinGet 和 Chocolatey |
| 基础工具 | Git、GitHub CLI、jq、ripgrep |
| Python | Python、uv |
| JavaScript | Node.js、npm、pnpm |
| Shell 与脚本 | macOS 和 Linux 上的 Zsh，Windows 上的 PowerShell |

开发工具按组展示卡片，每组每排最多四张，卡片平分所在行的可用宽度。系统包管理器和 Shell 与脚本同时适用时在页面顶部并排，内容区较窄时上下排列。[工具卡片](src/features/devtools/tool-card.tsx) 通过 [DevToolsService](src/mygo.ts) 中各自的检测方法读取结果。进入页面时优先使用最近一次检测结果，首次读取时执行检测。卡片的刷新图标只重新查询对应工具。开始同一工具的新请求或离开页面时取消旧请求。

Go 在 [devtools](internal/devtools/index.md) 内共用 `ToolDetection`、命令查找和命令执行。[发现与编排](internal/devtools/discovery.go) 按 Devbox 进程的 `PATH` 顺序收集绝对目录中的入口，再加入工具及平台特有的路径。Windows 补查注册表中的当前用户和系统 PATH、WinGet 链接目录、应用执行别名和 Python 官方注册路径。Linux 补查 `/usr/bin`，uv 和 pnpm 也检查用户的 `~/.local/bin`。每项检测最多并行探测四个入口，按发现顺序返回 `ToolDetection[]`。单个入口的失败随结果返回。相同入口只探测一次，指向同一实际路径且版本相同的成功结果只显示首次命中的一条。Python 按探测返回的解释器路径区分环境。

卡片以首个可用结果作为摘要，全部不可用时显示首条结果。标题行显示工具名称、可用版本和操作，名称提示包含工具说明和完整版本。可用时内容行并排显示已识别的安装来源和路径，未找到时显示状态，有已知入口时可在状态提示中查看路径。有多条检测结果时，点击刷新图标旁的数字可打开安装详情。详情按检测顺序列出各条结果，成功条目显示完整版本和已识别的来源，失败条目显示原因。有路径的条目在空间不足时单行截断，悬浮或键盘聚焦可查看完整路径。卡片的路径行沿用同样的展示方式。

Go 根据已知位置及解析符号链接后的实际路径识别来源。[通用来源判定](internal/devtools/source.go) 支持 macOS 系统命令、Apple 开发工具和 Homebrew 默认 Cellar。Windows PowerShell 的系统入口标注为系统自带。Python 按基础解释器归属标注来源，虚拟环境的路径与独立结果保留。Node.js 无法归属时显示「未知」，其他工具在来源字段为空时省略来源。

每项检测有六秒预算，单条命令最多运行五秒。查找入口阶段超时会返回整项错误。探测阶段超时时保留已取得的结果，等待中的入口标为尚未探测。调用方取消时停止探测。Unix 终止命令所在的进程组，Windows 终止命令所在的 Job Object。Windows 后台命令使用无控制台窗口模式。成功结果中的路径来自实际执行的入口或解释器。

- [Git](internal/devtools/git.go) 使用 `PATH` 中的绝对入口。在 macOS 上，入口解析为 `/usr/bin/git` 时，通过 `xcode-select --print-path` 查找当前开发工具目录，直接执行其中的 `usr/bin/git`，避免触发安装提示。
- [jq、ripgrep 和 GitHub CLI](internal/devtools/utilities.go) 分别查找 `jq`、`rg` 和 `gh` 并执行 `--version`。macOS 上还检查 `/opt/homebrew/bin` 和 `/usr/local/bin`。GitHub CLI 检测关闭版本更新检查。jq 和 ripgrep 还检查本次运行中安装任务读取到的 Homebrew 前缀。
- [Zsh](internal/devtools/zsh.go) 在 macOS 和 Linux 上执行 `zsh --version`。应用 `PATH` 之后检查 macOS 的常用包管理器路径以及 `/bin/zsh` 和 `/usr/bin/zsh`。
- [PowerShell](internal/devtools/powershell.go) 在 Windows 上查找 `pwsh`，并检查 PowerShell 7 和系统自带 Windows PowerShell 的默认安装路径。探测在不加载用户配置的非交互会话中读取 `$PSVersionTable.PSVersion`。
- [uv](internal/devtools/uv.go) 执行 `uv --version`，从 `PATH` 查找绝对入口。macOS 上，uv 与 ripgrep 还检查各自的常用安装路径和本次运行中安装任务读取到的 Homebrew 前缀。
- [Python](internal/devtools/python.go) 在 macOS 和 Linux 上查找 `python3`，在 Windows 上查找 `python.exe`。macOS 的 `/usr/bin/python3` 与 Git 共用 Apple 开发工具目录查询。Windows 的应用执行别名通过 `pymanager.exe list --one --format=json` 查询已安装解释器，探测为子进程关闭自动安装选项。探测在隔离模式中读取版本、当前解释器路径及可用的基础解释器路径，并识别 uv 的默认数据目录或 `UV_PYTHON_INSTALL_DIR` 中的解释器。
- [Homebrew](internal/devtools/homebrew.go) 在 macOS 上检测。`PATH` 入口之后，按应用进程架构检查 `/opt/homebrew/bin/brew` 和 `/usr/local/bin/brew`。
- [WinGet 和 Chocolatey](internal/devtools/windows_package_managers.go) 在 Windows 上用 `--version` 检测。WinGet 补查 App Installer 的执行别名。Chocolatey 补查安装目录和 `ProgramData` 下的默认入口。
- [Node.js](internal/devtools/node.go) 与 npm 共用已知版本目录的查找和来源识别。先查应用 `PATH`，再查 macOS 常用安装路径以及 Homebrew 默认及首个成功查询的 Cellar 中的 `node` 与 `node@*`、fnm 的 `node-versions`、nvm 的 `versions/node` 和 nvm-windows 安装目录。同一实际路径和版本经多个入口命中时，保留最先发现的入口。
- [npm 和 pnpm](internal/devtools/javascript.go) 执行 `--version`，优先使用入口同目录下的 Node.js。npm 与 Node.js 共用版本目录查找，pnpm 补查 macOS 常用安装路径和绝对路径 `PNPM_HOME`。Corepack 探测关闭联网、下载提示和项目版本选择，使用已配置或内置的默认版本。成功结果的入口解析到 Corepack 脚本时标注来源。Corepack 因离线而无法获取默认版本时，返回 `failed`、入口路径和 `corepack` 来源，提示先安装所需版本再刷新。pnpm 自身的按项目切换版本也在探测时关闭。Windows 上通过系统 `cmd.exe` 执行 `npm.cmd` 和 `pnpm.cmd` 等批处理入口，其子进程纳入同一个 Job Object。

| `status` | 含义 |
| --- | --- |
| `available` | 全局探测执行命令并识别版本；工作区检测通过安装记录和入口内容校验。均包含 `path` 和 `version` |
| `not_found` | 在查找范围内未找到入口，或从已知的 Python 启动别名未找到已安装解释器，包含 `message` |
| `failed` | 入口无法使用、命令执行失败或超时、版本格式未识别，或探测因整项期限尚未开始，包含 `message` 及已知的 `path` |
| `unsupported` | 当前平台不适用该项检测，包含 `message` |
| `project_unavailable` | 当前选中的工作区目录不可用或路径已变化，包含 `message` |
| `unverified` | 工作区有工具入口，已取得入口内容快照，但未通过安装记录校验；包含已知入口和提示 |
| `execution_blocked` | 已通过安装校验的工作区工具位于禁止执行的文件系统，保留版本、路径和卸载入口 |

未找到入口或平台不适用时，数组包含一条对应状态。检测结果保存在 Go 进程内。刷新期间显示上次结果，收到新结果后更新对应卡片。请求失败时保留上次结果并提示重试。一次请求失败只影响对应卡片。

## 本机工具安装

原生开发工具页使用 Go 返回的全局与工作区渠道。工作区 Python 直接使用服务返回的候选和备份，Node.js 从服务读取 LTS 选项和可切回版本。当前安装版本未变时，复检保留仍在候选列表内的 LTS 选择。工作区 npm 读取成套检测结果，维护由 Node.js 卡片提交。其他工具继续通过通用任务接口按渠道及作用范围启动操作。原生卡片按当前工作区检测修订号提交，从服务快照读取进度和日志。全局工具卡片在适用路径下提供 Shell PATH 配置，包括显示在工作区页面中的全局工具。[原生工具页](internal/ui/workspace_tool.go)

[Go 安装目录](internal/devtools/install_catalog.go) 定义支持的工具、固定包标识、平台和渠道。开发工具页用一次短调用读取适用渠道，通过[共用安装操作](src/features/devtools/tool-install-action.tsx)启动任务。已有可用版本时展示检测结果。Windows PowerShell 5.1 与 PowerShell 7 可并存，安装操作单独检查是否已有可用的 `pwsh`。Homebrew 自身通过卡片打开官方安装说明。Go [工具安装任务](internal/devtools/tool_install.go) 按工具或项目作用域登记最近任务，立即返回初始状态。各入口将已选定的安装或维护流程交给任务管理器后台执行。

| 前端调用 | 行为 |
| --- | --- |
| `DevToolsService.getToolInstallOptions()` | 返回各工具在当前平台全局模式下的有序安装渠道列表 |
| `DevToolsService.getScopedToolInstallOptions()` | 返回当前平台支持在工作区内安装的工具与渠道列表 |
| `DevToolsService.detectScopedTool(tool, project, refresh)` | 按 `(tool, project)` 作用域检测工具并复用会话缓存；`project` 为空或未实现目录隔离时回退全局检测 |
| `DevToolsService.startScopedToolAction(tool, channel, project, action, projectRevision)` | 启动全局安装与 WinGet 更新（版本传 `0`），或按工作区检测返回的快照版本启动 `install`、`replace`、`update`、`uninstall` 任务 |
| `DevToolsService.getScopedToolInstall(tool, project)` | 读取指定工具在该作用域下最近任务的标识、状态、是否可取消、下载进度、提示和最近 16 KiB 合并输出 |
| `DevToolsService.cancelScopedToolInstall(tool, project, id)` | 请求取消该作用域下标识匹配且尚可取消的任务 |

[Homebrew 安装](internal/devtools/homebrew_install.go) 选用首个可用的 Homebrew，通过绝对路径运行固定的 formula 安装命令。同一个解析后的前缀只运行一个 Devbox 安装任务。Go 将实际入口和 Cellar 位置存入检测模块的会话内路径表。Node.js 和 npm 由 `node@24` 提供，从 formula 的 `opt` 目录复检。子进程采用非交互模式，关闭自动更新、目标包自动升级、清理和已安装依赖方的检查。

[WinGet、APT 和 npm](internal/devtools/package_install.go) 分别使用平台包管理器。WinGet 固定社区源和包标识，跳过升级，由系统呈现安装器和授权。源或软件包需要接受条款时，卡片提示用户到终端查看并处理对应条款。Node.js 和 npm 指定 Wix 安装器。APT 首批支持 Ubuntu，使用固定包名和 `--no-remove`，普通用户通过系统认证代理运行。Ubuntu 的 pnpm 使用首个搭配 Node.js 18 或更新版本的 npm，安装 pnpm 12 到 `~/.local` 并验证 `~/.local/bin/pnpm`。同一渠道一次执行一个本机任务。[Ubuntu uv 安装](internal/devtools/user_uv_install.go) 复用官方发行包下载、SHA-256 核验和解包，在用户工具目录发布 `uv` 和 `uvx`，保留既有入口。Homebrew、npm 和发行包下载使用应用代理。WinGet 安装使用 Windows 系统连接设置，Ubuntu APT 安装在系统代理模式下沿用系统配置，手动和直连模式通过当次命令传入相应选项。

[WinGet 维护](internal/devtools/winget_maintenance.go) 使用系统自带 Windows PowerShell。缺少微软的 `Microsoft.WinGet.Client` 模块时，从官方 PowerShell Gallery 安装到当前用户。安装和修复调用 `Repair-WinGetPackageManager`，手动更新先查询微软最新稳定发布，再比较当前版本，只应用严格更新的版本。目标为当前用户，命令结束后复检 WinGet。缺少可用 WinGet 时，依赖它的工具提示先使用 WinGet 卡片。

[Chocolatey 安装](internal/devtools/chocolatey_install.go) 使用系统 UAC 启动同一份 Windows PowerShell，运行 Chocolatey 官方引导程序并复检版本。所有通过 Windows 包管理器安装工具的任务、WinGet 维护和 Chocolatey 安装共用一个任务槽位。WinGet 版本查询通过应用代理，PowerShell Gallery 及 Windows 原生安装器使用各自的连接设置。

页面在上一次活动状态读取完成 750 毫秒后再读取，离开时取消读取。返回时先等待正在提交的操作，再读取最近任务。提交被拒绝时通过全局通知反馈。Go 复检已安装入口并更新对应工具的检测缓存。卡片的安装后缓存读取等待正在进行的手动刷新。Homebrew 额外验证所选前缀的目标入口。Node.js 和 npm 安装结束后并行复检两项。缺少 Node.js 时由安装 Node.js 的操作同时安装 npm，只有 Node.js 已可用时才单独提供 npm 操作。命令完成但版本未检出时，卡片显示相应结果。Homebrew、npm、uv 下载和 WinGet 维护准备阶段可取消。WinGet、Chocolatey 和 APT 进入原生安装阶段后由系统控制授权和完成。用户此时请求退出会保留窗口，并收到等待安装结束及处理可能出现的授权窗口的提示。系统强制结束会话时，退出钩子取消可中断任务并跳过原生安装器等待。页面以检测结果展示当前状态，以最近任务结果展示历史。

系统自带工具禁止卸载。开发工具页支持本机检测、安装及 WinGet 手动维护。

最后窗口的用户关闭动作先阻止销毁，再交给应用退出流程。退出检查通过任务锁设置 `quitting`，与原生安装登记互斥；原生安装已登记时取消退出并保留窗口，退出获准时不再允许新原生安装进入。其他退出监听者取消退出时恢复门闩。系统结束会话沿用不可取消的退出路径。

### Shell PATH 可选配置

在 macOS 和 Linux 上，对于常见不在默认交互 Shell `PATH` 中的安装目录（Homebrew keg-only 的 `*/opt/*/bin` 和用户目录 `*/.local/bin`），[tool-path-action.tsx](src/features/devtools/tool-path-action.tsx) 组合 [use-shell-path.ts](src/features/devtools/use-shell-path.ts) 通过 `ShellEnvService` 提供状态检测、一键写入/移除和复制 `export PATH` 命令。

| 前端调用 | 行为 |
| --- | --- |
| `ShellEnvService.getPathStatus(dir)` | 检查目录是否在进程 `PATH`、用户配置文件或 Devbox 标记块中，返回目标配置文件与 `export PATH` 命令 |
| `ShellEnvService.addPath(dir)` | 校验绝对目录存在且无特殊字符后，解析符号链接目标并以原子方式追加到 `# >>> devbox path >>>` 标记块 |
| `ShellEnvService.removePath(dir)` | 仅从 Devbox 标记块移除该目录；块为空时整块删除，不改动用户其他配置 |

遇到未闭合或重复标记块时拒绝自动写入并报错；非 POSIX Shell（如 `fish`、`csh`、`tcsh`）返回 `supported: false`。共用同一目录的工具卡片通过模块级目录订阅实时同步状态。

卡片在当前目录的状态读取失败时显示错误并提供重试。读取成功且支持当前 Shell 时，卡片使用后端返回的命令提供复制；配置写入失败时仍可复制此命令。

默认登录 Shell 未知时返回错误，不猜测或写入 `.profile`；可在概览页刷新运行环境后重试。Zsh 配置目录通过默认 Zsh 的非交互查询确定，读取 `.zshenv` 中及继承环境中的 `ZDOTDIR`，未设置时使用 `HOME`。查询预算为两秒，随调用取消，不加载 `.zshrc` 中的交互配置。配置目录必须为绝对路径。状态读取、添加和移除共用这一定位，`profilePath` 在主目录内沿用 `~/.zshrc`，自定义配置目录返回完整路径。

macOS Bash 按 `.bash_profile`、`.bash_login`、`.profile` 的顺序选择首个可读的现有普通文件，仅在没有可用登录配置时使用 `.bash_profile`；Linux Bash 继续使用 `.bashrc`。配置文件允许符号链接，写入定位其实际目标。Unix 以非阻塞方式打开后确认普通文件，拒绝 FIFO 等特殊入口，读取期间及发布前核对身份、修改时间和内容。

新配置通过同文件系统硬链接无覆盖发布。更新已有配置时，macOS/Linux 分别通过原子交换发布新文件并保留被交换出的原入口，再核对实际替换的内容；发现并发变化时交换恢复，不无条件覆盖任何一份内容。旧文件保存在同目录的 `.<文件名>.devbox-backup-*`，保留原文件句柄上的后续写入；成功操作通过可选 `PathStatus.backupPath` 返回恢复副本的完整路径。恢复冲突或失败时错误包含保留位置。恢复副本不自动删除，用户确认不再需要后可清理。文件系统不支持无覆盖创建或原子交换时返回错误，不回退为无条件覆盖。提交开始后完成发布或恢复，不因 IPC 取消中断；提交前取消不写入配置。

Shell 提交登记与退出获准使用同一把生命周期锁。退出获准后禁止新提交，退出被取消时恢复登记；`OnQuit` 只等待已登记的文件发布与恢复，不等待普通状态读取、Zsh 查询或准备阶段。配置符号链接在操作开始时解析，快照和恢复保护该次解析出的实际目标。

## 工作区与作用范围

原生预览在宽窗侧栏和窄窗页头提供作用范围菜单。窗口共用选择、最近五个已确认目录和默认目录状态。选择时复用目录服务做校验，用户可以切回全局、复制路径或在文件管理器中打开。切换目录或再次打开时会取消尚未交付给文件管理器的请求。预览启动时进入全局，持久化和旧数据导入见迁移阶段 4。[原生作用范围](internal/ui/workspace_scope.go)

应用顶层通过 [environment-scope.tsx](src/features/workspace/environment-scope.tsx) 提供 `EnvironmentScopeProvider`，统一管理全局与工作区作用范围（`mode: "global" | "project"`）、当前确认的工作区目录和最近使用过的目录列表（最多 5 条）。默认处于 `global`（本机系统环境），不自动创建目录。侧栏顶部提供 [scope-switcher.tsx](src/features/workspace/scope-switcher.tsx) 作为主切换入口，窄窗口侧栏收起时顶栏右侧显示同一切换器，从抽屉成功切换作用范围后返回页面。选择并校验目录后切入工作区模式，支持一键切回全局、切换最近目录、复制路径与打开目录。目录历史、检测和任务均使用已确认的路径，保留目录名中的空格。启动恢复 `project` 模式时自动校验目录有效性，失效则回退到 `global` 并提示。

**默认工作区接口**：[ProjectDialog.ensureDefaultDirectory()](internal/projectdir/service.go) 校验并返回 `<用户主目录>/.heforge-devbox` 的规范绝对路径；目录缺失时仅创建该目录，已有目录和其中的内容保持原样。创建前检查取消；创建成功后保留目录，即使调用随后取消。作用范围菜单在「选择工作区目录…」上方提供「使用默认工作区」，仅在用户点击时调用该接口；当前请求仍有效时直接保存返回路径并切入工作区模式，不再二次校验或清理失效目录，失败时保留当前环境并提示错误；当已确认的默认工作区已出现在当前目录或最近目录列表中时隐藏该入口，移出列表或失效移除后重新显示。此接口不参与启动、恢复或自选目录流程。

[ProjectDialog.validateDirectory(path) 与 openDirectory(path)](internal/projectdir/service.go) 在目录校验的文件系统操作之间检查请求是否取消。`openDirectory` 在把打开请求交给系统文件管理器前再次检查取消，交付后由系统处理。

**子进程用户目录约定**：[home_env.go](internal/projectdir/home_env.go) 提供 `projectdir.ApplyHomeEnv(baseEnv, homeDir)`，供后续确实需要在工作区运行的子进程使用：
- `homeDir` 为空（全局模式）时原样返回环境变量，不做任何覆盖。
- `homeDir` 非空时先经 `projectdir.Open` 校验，再仅覆盖用户主目录变量：macOS / Linux 覆盖 `HOME`，Windows 覆盖 `USERPROFILE` 与 `HOME`，不改动 `XDG_*`、`APPDATA` 等其他系统变量。

开发工具页通过 `useEnvironmentScope()` 读取当前生效目录 `activeProject`，在工作区模式下展示就绪数、目录路径及复制／打开快捷操作。通用工具通过 `DevToolsService.getScopedToolInstallOptions()` 启用目录隔离，未支持的工具继续使用全局检测与渠道。工作区 Python 始终检测所选目录，创建资格不影响读取、任务回读或离线移除。确实需要在工作区运行的子进程可复用 `ApplyHomeEnv`；Python 的准备命令在应用私有目录运行。

### 工作区终端

macOS 和 Windows 桌面端在「设置 → 工作区终端」选择宿主。页面进入和窗口重新聚焦时通过 `WorkspaceTerminalService.getSettings()` 读取已保存的标识和当前平台选项，禁用不可用的选项。刷新失败时保留上次读取的选项并提供重试。`saveTerminal(id)` 复核该选项的可用性，用同目录临时文件替换配置，成功后更新选中项。保存可跨路由完成，期间页头显示保存中并暂停发起新的终端打开请求。偏好由所有工作区共用。配置缺失时 macOS 使用系统「终端」，Windows 由系统默认终端宿主接管 Windows PowerShell 控制台。配置无效时可在设置中重新选择。 [设置界面](src/features/settings/terminal-settings-card.tsx) · [保存状态](src/features/workspace/terminal-preference.tsx) · [偏好实现](internal/workspaceterminal/settings.go)

选中工作区后，页头「终端」通过 `WorkspaceTerminalService.open(project, handoff)` 读取本次宿主偏好并重新发现宿主。不可用时提示安装或重新选择。服务打开已确认的工作区目录，在 30 秒核验预算内读取当前平台支持的本地活动记录，复用入口和整树核验。两端接入 Node.js/npm 和 pnpm，Windows 另接入 PortableGit。工具缺装时仍可打开，记录与目录不一致或核验失败时提示对应工具。点击通知中的「取消」、关闭该通知或切回全局，都会取消尚在准备的调用。Go 复核目录身份后通过请求专属的 MyGo Channel 发送宿主名称，再执行原生交付。前端此时显示等待宿主响应，直到调用返回期间抑制重复打开。 [启动编排](internal/workspaceterminal/service.go) · [前端状态](src/features/workspace/environment-scope.tsx)

原生预览在页头提供同一启动操作，使用作用范围菜单选定的工作区。终端偏好保存状态由设置页与页头共用。原生入口通过回调接收交付通知，Web 入口通过现有 Channel 接收通知。两端在同一 Go 流程核验并交付。原生窗口在启动超过 300 毫秒时显示当前阶段，准备时可取消，交付后显示宿主响应状态，直到请求返回。切换工作区取消仍在准备的请求。[原生终端按钮](internal/ui/workspace_terminal.go) · [启动编排](internal/workspaceterminal/service.go)

两端从当前工作区启动独立会话。会话 PATH 优先使用已核验的入口，去除底座 PATH 中当前工作区的已知入口、相对路径和空项，其余绝对路径保持顺序。macOS 按应用标识发现系统「终端」、iTerm2 和 Ghostty。系统「终端」接收一次性 `.command`，iTerm2 通过原生 AppleScript 接口在默认配置下创建窗口，Ghostty 通过启动参数创建独立实例和窗口。三者共用交互登录 zsh 初始化，加载用户配置，在首次进入行编辑器时落实工作区目录和 PATH。Windows 两个选项共用基于 Devbox 进程 PATH 的组装逻辑。显式选择 Windows Terminal 时，通过 `wt.exe new-tab -d .` 交付工作区，由终端设置决定窗口或标签页。Windows PowerShell 在交互前设置本次会话的 PATH，自身的启动配置通过 `-NoProfile` 跳过。共享 `.local/bin` 和 Python `.venv` 由用户按需使用。 [macOS 宿主](internal/workspaceterminal/hosts_darwin.go) · [登录 zsh 启动](internal/workspaceterminal/login_zsh_darwin.go) · [Windows 宿主](internal/workspaceterminal/launch_windows.go)

平台宿主登记发现和启动函数。工作区与发行核验由服务共用，宿主选择和工具发行渠道独立扩展。Windows 的交付边界为进程创建。macOS 由 LaunchServices 接收系统「终端」与 Ghostty 的启动请求，iTerm2 通过 AppleScript 返回开窗请求结果，系统可能在首次请求时提示允许自动化控制。宿主管理已交付会话，独立于 Devbox 的安装任务、打开请求和退出守卫。 [终端方案与验收](WORKSPACE_TERMINAL_DESIGN.md)

### 工作区工具隔离

`DevToolsService` 使用统一的按作用域检测与多动作任务接口。macOS、Linux 和 Windows 的 amd64 与 arm64 支持 uv（`astral`）、ripgrep、jq 和 GitHub CLI（`github_release`）的工作区安装、替换、更新和卸载。工作区工具定义入口文件，渠道准备并校验文件，工作区事务负责发布、卸载和恢复。Node.js 和 npm 成套维护，pnpm 单独维护其发行目录，Python 只管理工作区的标准 `.venv`。工作区安装管理的是工具文件，例如 GitHub CLI 的登录和配置不随安装目录迁移。

- **落盘位置**：`<工作区>/.local/bin/`，入口为 `uv`、`uvx`、`rg`、`jq`、`gh`；Windows 使用对应的 `.exe`。检测返回会话内 `projectRevision`，工作区身份、入口身份或检测状态发生变化时更新版本；`unverified` 快照也绑定各现有入口的内容摘要，内容变化时即使文件元数据相同也更新版本。提交用该版本取得检测快照；替换要求快照为 `unverified`，并在下载前核对目录、入口身份和内容。前端在替换弹窗打开期间保留原快照版本；检测失败时暂停操作，检测恢复后若版本变化，要求用户重新确认再提交。任务通过受限目录根执行检查、暂存、发布和清理。目录发生变化或工具路径包含符号链接时，返回具体错误。同一工具目录的文件操作共用一个安装槽位。
- **下载与校验**：[binary_release.go](internal/devtools/binary_release.go) 复用 [github_release.go](internal/devtools/github_release.go) 通过应用代理从 GitHub 的最新发行版跳转取得版本，下载并核验官方 SHA-256。[发行配置](internal/devtools/binary_release_sources.go) 定义平台文件名、校验文件和包内入口：uv 和 ripgrep 使用各包的 `.sha256`，jq 和 GitHub CLI 从发行版校验清单匹配完整文件名。jq 发布独立可执行文件，归档发行包仅提取工具所需的普通文件。
- **Linux 兼容与更新**：uv 和 ripgrep 的 Linux 发行包选择 musl 构建。已核验安装的版本与发行文件名均匹配时跳过下载。uv 的旧记录保持兼容，Linux 缺少发行文件名的旧安装在显式更新时重新发布，macOS 和 Windows 保留同版本跳过行为。[uv 平台支持](https://docs.astral.sh/uv/reference/policies/platforms/)
- **提交与恢复**：[scoped_binary_install.go](internal/devtools/scoped_binary_install.go) 在应用私有临时目录解包，再复制到工具目录内的暂存位置。提交前复核目录和入口身份，随后以禁止覆盖重命名备份旧入口、发布新文件。替换在写安装记录前对实际移走的入口再次核对内容，读取失败或内容不同时回退。卸载使用相同的备份和恢复流程，在确认入口移除后删除记录。从工具目录移入私有暂存目录后若身份核对失败，先尝试将实际移走的入口放回原位，再回退其他已移动的入口。原位已被占用或恢复失败时保留暂存文件，在任务详情及日志中报告位置。清理只处理身份匹配的暂存文件，再移除空目录。提交成功后复检原来打开的目录，确认版本或卸载结果。
- **任务取消与退出**：打开目录、入口探测、摘要读取、解包和暂存复制在系统调用或分块读写之间检查取消。已进入的同步文件系统调用需要先返回。提交边界与取消请求和退出决策由同一把任务锁协调。应用退出时只等待已开始的文件和记录提交或恢复。阻塞在准备、临时文件清理或只读复检中的任务可以随应用结束，临时文件可能留下。提交后的任务按已发生的写入和复检结果反馈。
- **自动检测**：[scoped_binary_record.go](internal/devtools/scoped_binary_record.go) 按工作区规范路径将记录分别存入应用配置目录的 `scoped-uv/`、`scoped-ripgrep/`、`scoped-jq/` 和 `scoped-gh/`，按各工具的文件顺序保存摘要。卡片检测与任务共用文件摘要和身份校验，检测时不执行工作区入口。macOS 和 Linux 额外检查文件所在卷是否禁止执行。缺少记录、自装或内容已变化的入口需要用户明确选择替换。更新和卸载只面向文件校验通过的安装，运行受限的安装可以卸载。
- **检测与任务联动**：每项工作区任务结束时使该工具和目录的检测缓存失效。任务内复检用于判定任务结果，卡片重新读取终态时的磁盘状态。检测结果和目录身份作为同一份快照发布，取消检测请求时保留最近有效的快照。普通读取可直接取得已有快照，目录检测的五秒预算包含等待同项读槽的时间。页面按工具和目录挂载卡片，切换时取消原卡片读取，后台任务继续运行。发现终态时取消旧检测请求并读取当前结果，返回页面后可从管理弹窗查看该目录的最近任务和日志。刷新期间保留该卡片上次有效结果，等待当前检测后按实际状态提供安装、替换、更新、卸载或重新检测入口。目录模式的工具卡片省略全局 Shell `PATH` 写入入口。
- **跨作用域检测**：全局搜索路径可能包含工作区入口。工作区二进制工具的提交或回退结束后，Go 使对应工具的全局检测缓存失效。全局 Astral uv 写入同时对应工作区路径时，Go 也使该工作区的 uv 检测缓存失效。前端按工具和作用域订阅 `toolEntriesChanged`，`project` 为空表示全局。旧 `uvEntriesChanged` 保留兼容。工作区任务所属卡片通过任务终态刷新。

#### 工作区 Node.js 和 npm

`node_release` 在 macOS 13.5+、Windows 10+ 和 Ubuntu 20.04+ 的 amd64、arm64 上启用。在线安装和切换提供仍在维护的 Node.js 22、24、26 LTS，首装默认 24。更新跟踪当前主版本。后端从官方发行索引选择带 LTS 标记的最高稳定版本，再从该精确版本的 `SHASUMS256.txt` 匹配并校验平台发行包。结束维护的主版本退出在线安装和更新，本地检测、卸载和切回仍可用。

Node.js、npm 和 npx 整套发布到 `<工作区>/.local/opt/node`。终端入口位于 Unix 的 `bin/` 或 Windows 发行根，Windows 的 npm/npx 启动器直接调用随包的 `node.exe` 和 CLI。应用提示将入口目录放到当前终端 PATH 前面。`npm install -g` 需要另选前缀，以免把包写进受管目录并阻止后续维护。

两张卡片共用 `(node, project)` 任务和检测快照，分别展示 Node.js 和 npm 版本，管理入口在 Node.js 卡片。`detectScopedTool` 为 Node.js 返回 `workspaceNode`、`projectRevision` 和入口。首装指定主版本和跨主版本切换通过 `startWorkspaceNodeAction(project, action, major, projectRevision)` 提交，切回传 `restore_node` 和主版本参数 `0`。原调用继续处理默认安装、同主版本更新和卸载。检测按记录校验入口，本地读取和切回均可离线使用。任一卡片主动检测后，另一张读取共享快照。发布及回退后使工作区和全局相关缓存失效。

跨主版本发布后，活动记录同时引用本次移出的运行时，同主版本更新沿用已有引用。切回时按确认的修订号、目录身份和整树摘要核对上一套，将两套目录交换后更新同一份记录。备份校验失败时，会话内的检测结果通过 `workspaceNode.previousIssue` 返回原因和可核验的路径，并收起切回入口。主动刷新重新核验这套备份。旧版 24.x 安装记录可直接读取。更早的运行时沿用目录事务的保留方式，位置见任务日志。

下载写入目标文件系统的私有暂存目录，校验和解包使用同一个已打开的文件。Windows 创建时应用受保护的当前用户 ACL；macOS 按已打开的目录检查是否带有扩展 ACL，不能确认私有时停止。首次安装不覆盖已有目录；更新在下载前核对整树，同版本返回前复核入口和目录身份，更新或卸载移走旧目录后再核对实际移走的树。无覆盖发布整套目录并更新记录，失败时尝试恢复原目录；恢复未完成时报告实际保留位置。曾发布过的树不自动递归清理：更新和卸载后保留旧树，回退时保留已短暂发布的新树；确认没有进程使用后可手动清理。目录事务复用原有取消和退出边界，独立二进制的维护规则不变。

#### 工作区 pnpm

`pnpm_release` 提供 macOS 11+、Windows 10+ x64／Windows 11+ arm64 与 Ubuntu 20.04+ glibc 的工作区安装；macOS 与 Ubuntu 覆盖 amd64、arm64。沿用官方 npm Registry：以 `pnpm/latest-12` 固定当次版本，校验公共包和同版本入口包的签名及 SHA-512。发布前从实际 Mach-O、PE 或 ELF 核对架构和声明的系统条件；按两个阶段显示下载，不累加单包百分比。

pnpm 和 PortableGit 共用[目录安装流程](internal/devtools/scoped_bundle_install.go)，统一确认快照、整树复核、提交和终态复检。各发行渠道解析版本并准备文件，各工具定义记录和关键入口。离线卸载直接进入目录维护流程。

入口与 `dist/` 发布到 `<工作区>/.local/opt/pnpm`，不调用安装脚本，不修改 PATH、项目版本声明、依赖、缓存或用户配置。前端显示受管版本、可复制的终端目录和卸载保留提示。普通检测只读记录、主入口和随附 `node-gyp` 的启动器及脚本；不启动 pnpm。安装结果表示文件校验通过，不能替代原生运行验证。

本地检测和离线卸载不依赖发行服务或其当前主版本。首装前允许其他工具创建原来不存在的共享父目录，仍核对 pnpm 目标身份。更新与卸载前核验整树；安装和更新还须在双包准备与系统检查通过后才进入共用目录提交。同版本复检后不下载、不自动降级。未知或关键文件已变化的树不覆盖；只有确认目录身份后，卡片才提供可复制的原目录路径。提交失败尝试回退，未恢复时在任务输出标明保留位置。提交或回退后使本工作区及 pnpm 的全局检测缓存失效；全局检测的搜索路径、离线探测和安装渠道保持原样。

#### Windows 工作区 PortableGit

`portable_git` 在 Windows 10+ x64 和 Windows 11+ ARM64 上提供官方 PortableGit，按 Windows 原生架构选择发行文件。通过应用代理锁定 Git for Windows 最新稳定标签，使用该标签发行说明中对应文件的 SHA-256 校验下载。在应用私有目录安静解压并运行上游初始化，核对 Git 版本、原生入口和 MSYS 挂载表。Go 将整套发行复制到工作区同盘暂存，保留 `etc/mtab` 的 SYSTEM 属性，再通过目录事务发布到 `<工作区>/.local/opt/git`。卡片提供 `cmd` 目录，用于绝对路径调用或当前终端会话的 PATH。[发行与验收方案](WORKSPACE_GIT_DESIGN.md)

安装记录绑定活动目录身份、版本、平台、关键文件与整树摘要。普通检测和卸载可离线使用，检测不执行工作区命令。更新前核对工作区修订、目录身份和整树，同版本复检后跳过下载，发现未知目录或受管文件变化时提示手动备份。提交前可取消，提交失败由目录事务回退。更新和卸载保留旧目录，位置见任务输出。任务结束刷新工作区检测，发布或回退使 Git 全局检测缓存失效。全局 Git 保留现有平台渠道。安装过程无需更改系统或用户 PATH，Git 的正常使用沿用仓库、用户配置和凭据。

#### 工作区 Python

Python 卡片读取所选工作区根的 `.venv` 和该工作区已保留的环境。[`detectScopedTool("python", project, refresh)`](internal/devtools/install_catalog.go) 返回状态、`projectRevision`、新建候选及已核验的备份；主动刷新同时复检工作区 uv，普通读取复用已有结果。[`startWorkspacePythonAction(project, action, targetID, projectRevision)`](internal/devtools/workspace_python.go) 沿用确认时的快照：创建（`install`）和新建版本后切换（`update`）传构建 ID；移除当前环境（`uninstall`）传空串；恢复（`restore_venv`）和永久删除备份（`delete_venv_backup`）传备份 ID。任务按 `(python, project)` 回读与取消；全局 Python 不变。

[`python_uv`](internal/devtools/python_uv.go) 提供 macOS 13+、Windows 10 1709+ x64／Windows 11+ arm64、Ubuntu 20.04+ glibc amd64／arm64 的候选，兼容性还由私有运行验证确认。首版候选固定到 uv 0.13.12 元数据中的原生 CPython 3.11–3.14 稳定构建，适配器使用已核验的工作区 uv 0.13.12 或以上副本。ARM64 主机仿真运行 x64 版 Devbox 时，卡片提示换用 ARM64 版才可创建或切换；已有环境的检测和离线移除不受影响。Go 经应用代理下载并核验；uv 离线从单条本地清单安装到应用私有数据目录 `os.UserConfigDir()/devbox/python-runtime/`，再以精确补丁和平台创建空环境。已用构建保留原路径，Go 复制已验证的空环境到工作区同盘暂存；外部命令不访问工作区的项目配置或写入工作区。

安装记录绑定实例标记、基础构建、`pyvenv.cfg` 和解释器入口。检测不执行工作区入口，也不校验依赖目录；基础解释器缺失时，当前环境仍可移除，备份仍可删除。备份记录保存在应用配置中，目录仍在工作区同盘。备份列表独立限时，只读目录身份、实例标记及基础解释器状态；保留已读结果和当前环境状态。操作前复核确认的目录身份及完整入口记录。旧版无记录的目录和不明故障现场不自动接管。

新建、切换、移除和恢复沿用[目录事务](internal/devtools/workspace_bundle.go)：保存当前记录、移走旧目录、无覆盖发布、复核后写活动记录。恢复把选中的备份连同依赖移动到标准 `.venv`，若有受管活动环境则将其保留，后续可切回；非受管 `.venv` 阻止恢复。发布失败无覆盖退回原位，无法退回时保留现场并报告。永久删除在原受管备份容器内移入 `deleting` 再删除，不遍历链接或跨挂载；失败后标为「删除未完成」，可继续删除，不能恢复。恢复、删除、移除不依赖 uv 或网络。正常退出等待提交和回退，切页不取消任务。不会自动清理备份，也不修改项目声明、锁文件、系统 PATH 或用户级 Python 安装设置。

## 代理设置

设置页通过 [use-proxy-settings.ts](src/features/settings/use-proxy-settings.ts) 管理表单，使用 [proxy-settings-card.tsx](src/features/settings/proxy-settings-card.tsx) 展示代理模式。默认系统代理；手动模式选择 `127.0.0.1:7890`、`127.0.0.1:7897` 或自定义主机与端口，HTTP 和 SOCKS5 使用同一个地址。代理地址不包含认证信息。

[代理配置 Provider](src/features/settings/proxy-config.tsx) 在应用挂载时读取已保存配置，协调侧栏与设置页的写入。[侧栏底部](src/features/settings/proxy-mode-switcher.tsx) 展示已保存模式，选择其他模式后立即保存，手动模式使用上次保存的地址。设置页跟随最新配置并保留未保存的草稿，手动地址的草稿随手动模式一同保留。配置读取失败或无效时可重试。写入成功后更新共享配置，写入结果通过浮动提示反馈。设置页在写入期间禁用提交和发起连接检查，正在运行的检查仍可取消。草稿或已保存配置变更后，旧检查结果失效。已保存配置变更时也取消仍在执行的检查。

[系统代理状态](src/features/settings/system-proxy.tsx) 由设置页与侧栏共享。设置页展示系统模式、打开侧栏代理菜单或任一界面可见时窗口聚焦，都会请求读取。两处共用进行中的请求，最后一个订阅离开时取消读取。Go 复用 30 秒内的展示结果，前端刷新期间保留上次读取结果。侧栏菜单优先展示访问 `example.com` 的 HTTPS 或 HTTP 代理路由。没有代理路由时，展示示例直连或解析失败，并按 HTTPS、HTTP、SOCKS 的顺序单独标明可用的系统配置地址。设置页通过三列网格展示系统配置和示例路由。后端返回配置类型、路由状态、协议和去掉认证信息的地址。前端按这些字段合并重复项并生成中文标签。macOS 上有自动配置时单独列出实际路由。其他平台展示实际路由。

| 前端调用 | 行为 |
| --- | --- |
| `ProxyService.get()` | 返回已保存设置。文件缺失时返回默认值，文件内容无效或版本不兼容时返回 `null`，其他读取错误拒绝 |
| `ProxyService.getSystemInfo()` | 返回 30 秒内的结果，过期时读取系统配置和示例路由。取消可终止 macOS 配置查询、路由读取等待和平台解析子进程 |
| `ProxyService.save(settings)` | 验证并保存设置，成功后更新服务状态。非手动模式保留上次的手动地址 |
| `ProxyService.reset()` | 用系统模式和 `127.0.0.1:7890` 替换设置文件，成功后返回默认设置 |
| `ProxyService.check(settings)` | 用草稿对 `https://example.com/` 发起 HEAD 请求，成功时返回 `void`。请求使用十秒截止时间，可取消手动探测、子进程路由查询和网络请求 |

原生设置页首次进入和窗口重新聚焦时沿用系统代理展示缓存。手动刷新和失败重试重新采集系统设置与实际路由，刷新期间保留最近一次成功显示的结果。侧栏菜单打开后复用 Go 的展示缓存，系统模式显示示例路由及适用的系统配置地址，手动模式显示已保存地址。

代理配置保存在 `os.UserConfigDir()/devbox/proxy.json`，当前格式版本为 `1`。设置页识别无效文件后提供恢复默认设置操作。保存或恢复失败时保留当前配置。服务首次读取或保存时加载配置，服务注册和接口生成期间无需读取。

连接检查和 uv 发行包下载共用应用内的 HTTP 代理路由。连接检查使用表单草稿，uv 发行包下载使用已保存设置。应用按同一设置为 Homebrew 与 npm 设置子进程环境，为 Ubuntu APT 通过单次命令行 `-o Acquire::http::Proxy` / `Acquire::https::Proxy` 传入代理（直连传 `false`），为 Windows Chocolatey 引导在当次提权进程中透传 HTTP 代理（直连清空代理变量），WinGet 采用 Windows 系统连接设置。手动代理客户端首次请求通过 SOCKS5 握手识别所选地址，未识别到无认证 SOCKS5 时使用 HTTP，探测结果由客户端复用。应用内的系统和手动模式都绕过本机回环地址。连接检查在 HTTP `CONNECT` 阶段识别代理认证错误。

实际路由展示和连接检查共用系统代理解析。启动环境中的 `HTTP_PROXY`、`HTTPS_PROXY` 各自优先，`ALL_PROXY` 填补缺少的协议配置，`NO_PROXY` 匹配的目标直连。请求协议没有环境代理时，桌面端统一通过不继承代理变量的短命令调用 MyGo 的 `netproxy.Proxy` 按平台解析，等待同项读取和子进程解析共用六秒预算，随调用取消。父进程通过 `readcache` 按协议和主机协调并发读取，成功的代理和直连结果缓存五秒，错误不缓存；路由表最多保留 256 项。MyGo 返回空路由时直连，解析超时或子进程失败时返回错误。macOS 系统配置使用 `scutil --proxy` 读取。外部进程的代理适配见[代理设计](PROXY_DESIGN.md)。

## 修改与验证

功能修改先追踪页面、Hook、生成接口、Go Service 和具体能力的调用链。改变接口时同步处理 Go 定义、生成文件和全部调用方；改变文件格式时同步处理版本、读取规则和写入规则。

涉及职责划分、依赖方向、对外接口、状态归属、存储或生命周期的改动，需要同步更新本文。各章节记录当前实现，演进约定说明适用条件；代码、生成接口与文档保持一致。

按改动范围选择验证命令：

```sh
bun run generate
bun run build:web
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go build -o ./build/devbox .
git diff --check
```

`build:web` 包含 TypeScript 类型检查。上述检查覆盖接口生成、类型、静态检查和构建；界面交互与平台实际表现按项目规则另行验证。仅修改文档时，核对描述与源码、相对链接及 `AGENTS.md` 的文档入口。
