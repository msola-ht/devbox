# 工作区目录与主目录覆盖

- [directory.go](directory.go) 按需准备默认工作区，打开规范绝对路径的受限目录根，并核对路径仍指向已打开的目录。
- [filesystem.go](filesystem.go) 提供私有暂存目录、校验文件打开、无覆盖重命名和文件系统执行限制查询。
- [remove_tree.go](remove_tree.go) 读取目录身份并删除已确认的目录，不遍历链接或跨挂载。
- [file_identity_unix.go](file_identity_unix.go) 读取 macOS 和 Linux 的目录文件身份。
- [private_directory_unix.go](private_directory_unix.go) 创建 Unix 暂存目录，校验身份、所有者和权限；macOS 的扩展 ACL 校验由平台实现。
- [filesystem_darwin.go](filesystem_darwin.go)、[filesystem_linux.go](filesystem_linux.go)、[filesystem_windows.go](filesystem_windows.go)、[filesystem_other.go](filesystem_other.go) 实现对应平台的文件系统调用。
- [home_env.go](home_env.go) 按平台为子进程构造极简用户主目录环境变量覆盖（Unix 覆盖 `HOME`，Windows 覆盖 `USERPROFILE` 与 `HOME`）。
- [service.go](service.go) 将默认目录准备、目录选择、校验和文件管理器打开操作暴露给 MyGo 绑定。

[后端索引](../index.md) · [项目架构](../../ARCHITECTURE.md)
