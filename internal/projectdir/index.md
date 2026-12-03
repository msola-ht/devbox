# 指定目录与主目录覆盖

- [directory.go](directory.go) 解析和创建默认目录，校验并限制指定目录的操作范围。
- [home_env.go](home_env.go) 按平台为子进程构造极简用户主目录环境变量覆盖（Unix 覆盖 `HOME`，Windows 覆盖 `USERPROFILE` 与 `HOME`）。
- [service.go](service.go) 将目录选择、校验和文件管理器打开操作暴露给 MyGo 绑定。

[后端索引](../index.md) · [项目架构](../../ARCHITECTURE.md)
