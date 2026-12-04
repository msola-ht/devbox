# 工作区 pnpm 安装方案

工作区 pnpm 卡片负责安装、更新和卸载一套独立的 pnpm 12。它和工作区 Node.js/npm 各自管理：安装 pnpm 不要求预先安装 Node.js、npm 或 Corepack；项目有自己的包管理器版本约定时，Devbox 不改写它。

## 发行选择：沿用官方 npm Registry 流程

- [pnpm 官方构建](https://github.com/pnpm/pnpm/blob/v12.26.0/.github/workflows/release.yml#L442-L479)将原生入口和 `dist/` 一起发布；CLI 从入口相邻的 `dist/` 找随附的 `node-gyp`。因此不采用只复制一个二进制到 `.local/bin` 的方案。
- 使用与[官方安装器](https://github.com/pnpm/get.pnpm.io/blob/main/install.sh)相同的公开来源。读取 `registry.npmjs.org` 的 `pnpm/latest-12`，锁定稳定的 12.x 版本；该响应提供公共 `pnpm` 包的元数据。再取同一精确版本的 `@pnpm/exe.<平台>` 元数据。前者只提取 `package/dist/`，后者只提取 `package/pnpm`（Windows 为 `package/pnpm.exe`）。不运行 npm、安装脚本或 `pnpm setup`，不跟随项目中的 registry 设置。
- 两包分别验证 [npm Registry 签名](https://docs.npmjs.com/about-registry-signatures/)和 `dist.integrity` 中的 SHA-512。验签绑定包名、精确版本和完整性字段，使用官方安装器固定的公开 ECDSA 密钥。签名不包含下载 URL；元数据、归档和重定向只允许 `https://registry.npmjs.org`。应用代理与 HTTPS 策略复用现有实现。未知密钥提示更新 Devbox，签名或摘要无效、网络失败按失败反馈，不改用其他来源。实际查得 `latest-12` 返回 12.26.0；公共包和首版六个入口包均通过元数据验签，摘要字段均为 SHA-512。GitHub 匿名 Releases API 在本次代理查询中耗尽额度，不作为运行时依赖。
- 渠道面向 macOS 11+、Windows 10+ x64／Windows 11+ arm64、Ubuntu 20.04+ glibc；macOS 和 Ubuntu 覆盖 amd64、arm64。Ubuntu 与[上游安装器](https://github.com/pnpm/get.pnpm.io/blob/main/install.sh#L243-L280)一致选 glibc 构建，不切换 libc。每次发布前从实际候选的 Mach-O、PE 或 ELF 核对架构和系统兼容字段；Ubuntu 核对加载器和必需的 glibc 版本。候选不匹配时保留旧目录，不自动修复系统。静态校验结果不包含系统安全软件对可执行文件的运行判定。

## 目录与职责

- 运行时和 `dist/` 成套放在 `<工作区>/.local/opt/pnpm`。前端收到真实入口路径，通过现有卡片交互让用户复制终端路径；不自动写 PATH、Shell 配置、Windows 用户环境或 `PNPM_HOME`。正常使用时的项目约定、依赖、缓存及 Node.js/Python/编译工具链仍由工具和用户管理。
- 发行渠道只负责上游元数据、验签与归档准备。工作区 pnpm 拥有本地检测、记录和离线卸载；目录事务只接收准备好的目录，不认识上游渠道。Node.js 与 pnpm 共用私有文件句柄上的下载、校验、目录核验、无覆盖发布、回退和副本保留。Node.js 保留版本线、原记录格式和 npm/npx 规则；uv、rg、jq、gh 继续走原有单二进制事务。
- 复用现有渠道注册、任务、取消/退出、缓存和作用域事件。生成绑定、前端渠道表和后端的 `pnpm_release` 能力同批交付，不新增 IPC 方法或任务状态。双包使用现有任务的阶段文案，不上报虚假百分比；终端目录和卸载通知复用目录类渠道的既有展示。

## 状态和维护

- 安装记录归应用配置，绑定工作区规范路径，保存版本、平台、关键入口和发行树摘要。记录校验接受稳定版本，不依赖渠道当前跟踪的主版本。普通检测校验记录、CLI、`dist/` 和随附 `node-gyp` 的关键文件，不联网、不执行工作区文件、不做整树扫描。卡片显示受管发行版本，不是项目按 `packageManager` 切换后的执行版本。
- 目标目录不存在才开放首装。若原快照中共享父目录还不存在，其他工具之后创建它不会使 pnpm 首装失败；仍核对实际路径和 pnpm 目标身份。未知或关键文件已变化的目录返回 `failed`，不开放替换：能确认目录身份时，允许复制原目录路径并提示手动备份；遇到符号链接等无法确认的情况时，提示检查目录或改选工作区。整树其他变化在维护时检出。已验证安装若受文件系统执行限制，返回 `execution_blocked` 并仍可卸载。版本相同复检后不下载，也不自动降级。
- 提交边界前可取消。提交失败时尝试恢复原目录；未能恢复时保留暂存目录并报告位置。更新、卸载保留旧树，回退保留已发布过的新树；用户可在任务输出查看路径，只自动清理从未发布的内容。
- 用工具标识统一索引 pnpm 的全局检测缓存，将现有 `DetectPNPM` 接入 `globalBinaryCacheFor(toolPNPM)` 和现有失效路径，保留搜索路径与离线探测行为。发布或回退后使本工作区缓存及可能发现同一入口的全局缓存失效，供卡片切回或重进页面读取。
- 管理只覆盖这套发行文件。不编辑 `package.json`、`pnpm-workspace.yaml` 或锁文件，不运行项目命令或随包脚本，不清理依赖、缓存、用户配置或全局安装。已安装文件如果被用户自行更新，回到“非受管或已变化”状态，提示备份恢复。

## 验收与交接

- 已核对 12.26.0 公共包与六个平台入口包的签名、归档摘要及成员类型；布局不符时停止安装。macOS arm64 隔离验证通过：实际解包与候选检查、无 Node.js 的 CLI 启动、离线本地依赖安装，以及项目脚本使用随附的 `node-gyp` 12.3.0。原生依赖构建需要的 Node.js、Python 或编译器由该项目提供。
- macOS 临时工作区里，共用目录事务通过首次发布、记录写入失败回退、更新保留旧包及卸载保留旧包的验证。生成绑定、前端构建、Go 静态检查及 macOS／Windows／Linux 的 amd64、arm64 后端包构建通过。
- 合入发布前，仍需验收桌面内的工作区切换、任务终态与日志，以及 Windows／Ubuntu 的原生安装和运行。pnpm [上游发布流程](https://github.com/pnpm/pnpm/blob/v12.26.0/.github/workflows/release.yml#L805-L899)对目标二进制覆盖原生启动和依赖安装；本次没有运行 Windows 或 Ubuntu 上的 Devbox。

## 独立方案复审

复审覆盖全局与工作区安装、渠道、下载校验、检测修订、缓存、发布回退、取消退出和前端消费者。实现按复审拆分了渠道和本地管理；快速检测覆盖随附工具的启动器和脚本，pnpm 全局检测接入现有失效机制，双包显示阶段而非单包百分比。Ubuntu 使用上游默认 glibc；验签和 URL 约束各自负责完整性和来源。

复杂度结论：只复用 Node.js 与 pnpm 都需要的私有下载和目录发布原语，保留各自的发行布局、记录与探测；不引入通用发行框架或新任务系统。
