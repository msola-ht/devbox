# 后端全面独立复审

审查日期：2026-12-03。审查对象：[PR #6](https://github.com/msola-ht/devbox/pull/6) 的后端修复，实现提交 `3f627fa`。由未参与实现的子代理独立审查，主代理核对发现对应的源码链路。

## 结论与处理顺序

首轮四项修复未发现新增后端回归。全量审查发现的 3 项原有 P2 和 1 项原有 P3 问题已完成下述修复；本轮独立复审追加的 Shell 提交退出等待缺口也已修复并通过定向复审，未发现剩余合并阻碍。

前端已在 PR #7 接入 [Shell PATH 定位失败反馈与恢复副本展示](docs/collab/backend.md#回复前端--需要前端配合)。对照生成接口静态核对了错误重试、复制命令、可选 `backupPath` 的展示与复制，以及字段缺失时的成功反馈。

## P2 最后窗口关闭与原生安装启动存在竞态

位置：[CanCloseWindow 与 PrepareQuit](internal/devtools/tool_install.go#L116)、[beginNativeInstall](internal/devtools/tool_install.go#L267)、[窗口关闭守卫](quit_guard.go)。

原问题：WinGet、Chocolatey 或 APT 尚在准备阶段时，窗口关闭检查可能先看到 `nativeJobs` 为空并允许关闭。该检查不设置 `quitting`，后台任务随后仍可进入原生安装。固定 MyGo v0.10.0 在最后窗口销毁后再排队调用应用退出；此时 `PrepareQuit` 看到原生任务而取消退出。

后果：主窗口已经消失，安装仍在运行，安装结束后也没有重新退出或恢复窗口的动作，可能留下无窗口进程。现有“原生安装期间保留窗口”的行为契约在该顺序下失效。

修复：最后窗口关闭先阻止销毁并发起应用退出，通过 `beforeQuit` 在同一任务锁下关闭原生安装登记入口。退出被取消时恢复退出阶段与任务门闩，系统结束会话直接走原有强制退出路径。

## P2 macOS Bash 首次写入会遮蔽原有登录配置

位置：[默认配置选择](internal/shellenv/service.go)、[Bash 配置读取](internal/shellenv/profile_store.go)。

原问题：当用户已有可读的 `.bash_login` 或 `.profile`，但没有 `.bash_profile` 时，代码固定创建 `.bash_profile`。Bash 登录启动按 `.bash_profile`、`.bash_login`、`.profile` 的顺序仅读取首个存在且可读的文件，因此用户原先生效的登录配置不再加载。移除 Devbox 标记块仍留下空文件，无法恢复原行为。

依据：本机 Bash 原始手册 `/usr/share/man/man1/bash.1` 的 INVOCATION 段，以及配置定位和原子写入实现。

修复：macOS Bash 按启动顺序选择首个现有、可读的普通文件；没有可用文件时才使用 `.bash_profile`。检测、添加和移除共用定位，Linux Bash 的 `.bashrc` 行为保留。

## P2 Shell 配置发布会覆盖期间发生的外部修改

位置：[读取与重写](internal/shellenv/service.go)、[配置快照与发布](internal/shellenv/profile_store.go)。

原问题：Devbox 读取配置后，编辑器、同步工具、dotfiles 管理器或另一个进程可能在最终 `os.Rename` 前修改或创建同一文件。发布无条件用旧快照生成的内容替换目标；服务内的互斥锁只覆盖当前服务实例。

后果：外部新增的配置会被静默丢弃，包括 Devbox 标记块之外的内容。

修复：快照包含身份、模式、修改时间和内容，读取及发布前均核对。新文件使用无覆盖创建；已有文件使用原子交换，并核对实际被交换出的原入口，冲突时交换恢复。恢复副本始终保留，使仍持有旧文件句柄的编辑器写入也有可恢复位置。成功写入返回可选 `backupPath`，冲突错误报告保留位置；不支持交换时明确失败。

本轮独立复审追加项：仅使用 `context.WithoutCancel` 无法阻止进程退出截断交换后的核对或恢复。已增加 [提交生命周期](internal/shellenv/lifecycle.go)，由与退出决策共用的锁登记提交；退出获准后拒绝新提交，取消退出时复位，`OnQuit` 等待已登记的发布/恢复完成。普通读取、Zsh 查询和准备阶段不纳入退出等待。

定向复审核对了登记与退出互斥、退出取消复位、页面取消、系统会话结束，以及只等待已开始提交的边界，未发现新的阻碍。配置符号链接在操作开始时解析，操作期间若另行改指向，保护对象仍是该次已解析出的实际文件。

## P3 PATH 状态读取特殊文件可能阻塞后续调用

位置：[状态读取](internal/shellenv/service.go)、[readProfile](internal/shellenv/profile_store.go)。

原问题：配置文件是 FIFO 或符号链接指向 FIFO 时，状态读取直接执行 `os.Open` 和 `io.ReadAll`，可能一直等待写入方，并持续持有服务互斥锁。前端取消请求不能终止这一文件读取；后续 PATH 状态、添加和移除调用也无法继续。

修复：Unix 非阻塞打开后以文件句柄核对普通文件，再读取内容；特殊入口立即返回错误，普通文件的符号链接继续支持。

## 前端接入仍属同一交接事项

`use-shell-path.ts` 将状态读取错误转成 `null`，`tool-path-action.tsx` 随后隐藏全部操作，运行环境刷新也不会让当前卡片重新读取。前端需保留错误状态、重试和手动复制命令入口。

首次读取失败时没有成功的 `PathStatus`，也没有本次返回的 `exportCommand`。复制入口需使用保留的有效结果或安全生成的命令，不能继续依赖失败请求返回完整状态。无需为此修改现有公共绑定签名。

## 覆盖与验证

独立审查覆盖 `main.go`、`quit_guard.go`、`internal/` 全部实现，相关前端调用、生成接口、架构及交接文档，并核对固定 MyGo v0.10.0 的窗口、退出、事件、主线程调度和平台代理源码。

本轮已通过 `CGO_ENABLED=0 go vet ./...`、macOS arm64 后端构建、Linux amd64 与 Windows amd64 交叉构建、`bun run generate`、`bun run build:web` 和差异检查。前端构建有现有的单包超过 500 kB 提示，不影响构建成功。复审依据静态源码执行链和固定依赖实现，未启动应用、执行真实安装、平台代理或用户配置写入验证。

## 工作区 ripgrep 分支复审

复审基线为 `main` 的 `920e8f9`，审查提交为 `feat/workspace-ripgrep` 的 `0ea1713`。以下修复在同一分支的工作区。

- **P2 已修复：替换快照漏掉保留时间戳的原地修改。** `unverified` 快照记录每个现有入口的内容摘要；下载前重新核对，提交安装记录前再核对暂存的旧入口。内容不同或无法读取时拒绝替换，已进入事务则回退。uv 和 ripgrep 共用这一保护。
- **P2 已修复：弹窗在检测失败后丢失固定版本。** 前端保留原快照 A，检测失败期间阻止替换，恢复为 B 时要求重新确认，再将 B 传给后端。本轮核对了失败恢复、关闭或切换作用域后的重置，以及确认版本从弹窗到 Go 的传递，见[交接记录](docs/collab/backend.md#ripgrep-工作区安装)。
- **P3 已修复：状态表与工作区检测契约不同步。** [架构文档](ARCHITECTURE.md#开发工具检测)已区分全局命令探测和工作区安装记录校验，并覆盖 uv 和 ripgrep。

本次后端修复通过 `CGO_ENABLED=0 go vet ./...` 和 macOS／Linux／Windows 的 amd64 和 arm64 开发工具包构建。前端修复通过 `bun run typecheck`，差异检查通过。复核采用源码与静态检查，未启动应用或执行真实安装。
