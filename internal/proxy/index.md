# 代理后端索引

提供 Devbox 的代理设置、路由解析和连接检查。

- [model.go](model.go)：配置、请求与校验。
- [store.go](store.go)：代理配置文件读写。
- [network.go](network.go) 为连接检查和应用下载配置 HTTP 代理路由。
- [command_environment.go](command_environment.go) 解析当前代理模式并转换为 Homebrew、npm、APT 与 Chocolatey 安装进程的代理参数或环境。
- [system_route.go](system_route.go) 通过可取消、限时的独立子进程解析系统路由，复用 `readcache` 协调同项读取并短期缓存。
- [service.go](service.go) 持有配置和系统代理展示缓存，提供读取、保存、恢复和检查接口。
- [system_darwin.go](system_darwin.go)：读取 macOS 系统代理配置。
- [system_other.go](system_other.go)：其他平台系统配置展示约定。

[后端索引](../index.md) · [项目架构](../../ARCHITECTURE.md)
