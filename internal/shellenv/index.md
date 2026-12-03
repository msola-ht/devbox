# Shell 环境配置索引

管理 Unix 登录 Shell 配置文件中的 Devbox `PATH` 标记块，支持检测、显式写入与一键移除。

- [service.go](service.go) 提供 `ShellEnvService`，定位默认 Shell 的配置文件（Zsh 查询 `ZDOTDIR`），检查目录是否在 `PATH` 或标记块中，并维护 `# >>> devbox path >>>` 标记块。
- [profile_store.go](profile_store.go) 选择 Bash 登录配置，读取普通文件快照，检测外部修改，通过无覆盖创建或原子交换发布配置并保留恢复副本。
- [lifecycle.go](lifecycle.go) 协调提交与应用退出，退出获准后禁止新提交，仅等待已开始的发布或恢复。
- [profile_file_darwin.go](profile_file_darwin.go)、[profile_file_linux.go](profile_file_linux.go) 提供非阻塞打开标志和原子交换；[profile_file_other.go](profile_file_other.go) 声明其他平台不支持配置交换。

[后端索引](../index.md) · [项目架构](../../ARCHITECTURE.md)
