# Shell 环境配置索引

管理 Unix 登录 Shell 配置文件中的 Devbox `PATH` 标记块，支持检测、显式写入与一键移除。

- [service.go](service.go) 提供 `ShellEnvService`，检查目录是否在 `PATH` 或标记块中，并以原子替换方式维护 `# >>> devbox path >>>` 标记块。

[后端索引](../index.md) · [项目架构](../../ARCHITECTURE.md)
