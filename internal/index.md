# 后端索引

Go 本机业务与基础模块。[main.go](../main.go) 注册系统信息、运行环境、Shell 环境、开发工具、项目目录、工作区终端和代理服务，前端通过 MyGo 生成接口调用。

- [ui](ui/index.md) 提供迁移期间的 MyGo 原生窗口预览。
- [systeminfo](systeminfo/index.md)：系统信息采集、快照存储与服务接口。
- [runtimeenv](runtimeenv/index.md) 提供运行环境读取。
- [shellenv](shellenv/index.md) 提供 Unix 登录 Shell 的 `PATH` 标记块检测、显式写入与移除。
- [devtools](devtools/index.md) 提供开发工具检测、按平台本机安装与工作区隔离安装服务。
- [projectdir](projectdir/index.md) 提供工作区目录选择与校验、文件管理器打开与子进程独立用户主目录（Home）环境变量覆盖。
- [workspaceterminal](workspaceterminal/index.md) 管理终端宿主偏好并组装工作区独立会话。
- [proxy](proxy/index.md) 提供代理设置、路由解析和连接检查。
- [configfile](configfile/index.md) 提供 Devbox 配置文件定位和 JSON 写入。
- [localcmd](localcmd/index.md) 运行可取消的本机命令。
- [readcache](readcache/index.md) 协调同项读取并复用会话结果。

[项目架构](../ARCHITECTURE.md) · [前端索引](../src/index.md)
