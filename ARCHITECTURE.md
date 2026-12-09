# Devbox 架构

Devbox 是 Go 服务驱动的 MyGo 原生桌面应用。`internal/ui` 负责界面组合和窗口状态；各业务包负责系统访问、业务规则、任务与持久化。UI 通过 MyGo 生成的类型化接口调用 Go 服务。

本文记录稳定的模块边界、依赖方向和状态归属。具体业务行为由对应领域文档维护；目录文件导航见 [`internal/index.md`](internal/index.md)。

## 入口与依赖

```mermaid
flowchart TD
    Main[main.go / 应用生命周期] --> UI[internal/ui 原生界面]
    UI --> BaseNova[heforge-mygoui-shadcn/basenova 主题与控件]
    UI --> SystemInfo[systeminfo]
    UI --> DevTools[devtools]
    UI --> Proxy[proxy]
    UI --> Runtime[runtimeenv]
    UI --> ShellEnv[shellenv]
    UI --> Terminal[workspaceterminal]
    UI --> ProjectDir[projectdir]
    SystemInfo --> Config[configfile]
    SystemInfo --> LocalCmd[localcmd]
    SystemInfo --> ReadCache[readcache]
    DevTools --> Config
    DevTools --> LocalCmd
    DevTools --> ProjectDir
    DevTools --> ReadCache
    Proxy --> Config
    Proxy --> LocalCmd
    Proxy --> ReadCache
    Runtime --> LocalCmd
    Runtime --> ReadCache
    ShellEnv --> LocalCmd
    ShellEnv --> Runtime
    Terminal --> Config
    Terminal --> DevTools
    Terminal --> LocalCmd
    Terminal --> ProjectDir
```

| 边界 | 职责 |
| --- | --- |
| [`main.go`](main.go)、[`quit_guard.go`](quit_guard.go) | 组装服务、创建窗口、分派代理查询子命令并协调退出生命周期 |
| [`internal/ui`](internal/ui/index.md) | 组合窗口、页面与业务控件；管理导航、表单草稿、当前展示值和请求状态 |
| [`heforge-mygoui-shadcn/basenova`](heforge-mygoui-shadcn/basenova/index.md) | 零业务依赖的 Base Nova 独立子模块与可复用原生控件，不依赖 Devbox 服务 |
| [`internal/systeminfo`](internal/systeminfo/index.md)、[`internal/runtimeenv`](internal/runtimeenv/index.md) | 系统信息和运行环境读取 |
| [`internal/devtools`](internal/devtools/index.md) | 工具检测、安装渠道、工作区发行管理和安装任务 |
| [`internal/proxy`](internal/proxy/index.md) | 应用代理配置、路由解析与连接检查 |
| [`internal/workspaceterminal`](internal/workspaceterminal/index.md) | 终端宿主偏好、平台发现、工作区会话准备与交付 |
| [`internal/projectdir`](internal/projectdir/index.md)、[`internal/shellenv`](internal/shellenv/index.md) | 工作区目录与文件操作；Unix 登录 Shell PATH 配置 |
| [`internal/localcmd`](internal/localcmd/index.md)、[`internal/configfile`](internal/configfile/index.md)、[`internal/readcache`](internal/readcache/index.md) | 可取消的本机命令、配置文件读写、会话读取协调 |

依赖由 UI 指向业务服务，再由业务服务组合通用基础能力。基础能力不反向依赖 UI；`basenova` 不依赖业务包。当前优先使用具体类型与函数组合。仅当真实复用、实现替换或依赖解耦需要时才提取接口。

## 调用、任务与状态

- UI 直接调用类型化 Go 接口。短读取返回结果；耗时读取按请求生命周期取消，并通过窗口更新只发布仍有效的结果。
- 页面负责展示、草稿和当前请求；Go 服务负责本机数据、业务判断、缓存期限、持久化及提交结果。
- 可跨页面继续的安装由 Go 任务管理器持有。页面离开停止观察，不停止任务；重返页面读取任务快照。用户取消遵循任务当前可取消阶段。
- 工作区读取和任务以规范工作区路径及工具为作用域。切换目录时取消仍有效的旧读取；提交操作携带检测修订信息，由服务核对确认时的目标。
- 可并行读取的独立页面项各自反馈结果。刷新保留最近一次成功值；单项失败不清除其他项的结果。

## 状态与持久化

| 状态 | 所有者与位置 |
| --- | --- |
| 系统信息快照 | `SystemService` 会话缓存；文件快照位于 `os.UserConfigDir()/devbox/system-info.json` |
| 代理设置 | `ProxyService`；`os.UserConfigDir()/devbox/proxy.json` |
| 工作区终端宿主 | `WorkspaceTerminalService`；`os.UserConfigDir()/devbox/terminal.json` |
| 桌面主题、导航和工作区偏好 | 原生窗口状态；按序保存至 `os.UserConfigDir()/devbox/desktop.json` |
| 工具检测和最近任务 | `DevToolsService` 会话状态；任务及输出在应用运行期间可回读 |
| 工作区工具记录 | `DevToolsService` 按工具和规范工作区路径保存；Python 环境以标准 `.venv` 管理 |
| 表单草稿、展示值和瞬时加载/错误状态 | 原生页面或窗口状态，不作为业务数据持久化 |

业务服务拥有各自文件格式和校验；[`configfile`](internal/configfile/index.md) 只提供路径及文件写入能力。页面偏好不再读取旧 Web 存储。

## 领域文档

| 领域 | 当前设计与行为 |
| --- | --- |
| 产品目标、支持平台和工具范围 | [`DESIGN.md`](DESIGN.md) |
| 系统信息与运行环境 | [`SYSTEM_INFO_DESIGN.md`](SYSTEM_INFO_DESIGN.md) |
| 工具检测、渠道与任务 | [`DEVTOOLS_DESIGN.md`](DEVTOOLS_DESIGN.md) |
| 原生界面系统与交互约束 | [`internal/ui/index.md`](internal/ui/index.md)、[`heforge-mygoui-shadcn/basenova/index.md`](heforge-mygoui-shadcn/basenova/index.md) |
| 工作区工具隔离 | [`WORKSPACE_NODE_DESIGN.md`](WORKSPACE_NODE_DESIGN.md)、[`WORKSPACE_PNPM_DESIGN.md`](WORKSPACE_PNPM_DESIGN.md)、[`WORKSPACE_PYTHON_DESIGN.md`](WORKSPACE_PYTHON_DESIGN.md)、[`WORKSPACE_GIT_DESIGN.md`](WORKSPACE_GIT_DESIGN.md) |
| 工作区终端 | [`WORKSPACE_TERMINAL_DESIGN.md`](WORKSPACE_TERMINAL_DESIGN.md) |
| 应用代理 | [`PROXY_DESIGN.md`](PROXY_DESIGN.md) |

领域文档说明用户可见行为、必要约束和模块协作边界。实现路径以代码为准；全局边界、依赖或跨域契约变化时更新本文与相关领域文档，单一领域行为变化更新对应领域文档。目录索引只负责导航，不复制详细契约。

## 验证

修改前沿调用方和平台实现核对行为；改动后运行与影响相称的静态检查或构建，并按 [`AGENTS.md`](AGENTS.md#验证) 处理真实桌面和业务验证。文档修改检查链接、规则入口与内容是否仍符合当前代码。
