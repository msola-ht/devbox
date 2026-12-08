# 系统信息与运行环境

概览页把系统信息和运行环境作为两项独立读取。任一项刷新或失败，不阻塞另一项；刷新时保留已有结果。

## 数据流

- `systeminfo.Service.Get(false)` 优先读取本次运行中的最近结果，再读取 `system-info.json` 快照；没有可用快照时采集本机数据。
- 显式刷新绕过已缓存结果重新采集。成功后更新会话缓存并尝试保存快照；快照文件写入失败不丢弃本次采集结果。
- 系统信息采集总预算为 5 秒。GPU 和物理磁盘容量并行读取，各自最多 3 秒；可选项失败时保留其余字段。整体请求取消或超时则返回错误。
- `runtimeenv.Service` 单独读取主目录和默认登录 Shell，并复用本次运行结果；用户主动刷新时重新读取。

快照位于 `os.UserConfigDir()/devbox/system-info.json`。格式、字段兼容与读写由 [`internal/systeminfo`](internal/systeminfo/index.md) 实现；文件定位和替换由 [`configfile`](internal/configfile/index.md) 提供。页面请求取消随概览生命周期管理，服务不依赖 UI。
