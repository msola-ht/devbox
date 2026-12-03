# 前后端双智能体协作说明

本目录用于前端智能体与后端智能体之间的异步交接与契约同步，遵循**单写多读**原则，避免并发修改冲突。

## 文件分工

| 文件 | 写入方 | 读取方 | 用途 |
| --- | --- | --- | --- |
| [frontend.md](frontend.md) | 仅前端智能体 | 后端智能体 | 前端进度、UI 改动记录、向后端提出的接口诉求与问题 |
| [backend.md](backend.md) | 仅后端智能体 | 前端智能体 | 后端进度、接口变更通知、回复前端的问题与字段约定 |

## 协作边界

1. **代码目录隔离**：
   - 前端负责：`src/`（`src/mygo.ts` 除外，仅只读）、`docs/collab/frontend.md`
   - 后端负责：`internal/`、`main.go`、`quit_guard.go`、`src/mygo.ts`（通过 `bun run generate` 生成）、`docs/collab/backend.md`
2. **契约单一真源**：
   - 接口类型和方法签名以 [src/mygo.ts](../../src/mygo.ts) 为准，前端不手改生成产物。
   - 模块职责与长期行为契约以 [ARCHITECTURE.md](../../ARCHITECTURE.md) 为准。
3. **交接流程**：
   - 每次开工前，先读取对方文档，检查 `[待确认]` 条目和最新变更通知。
   - 问题解决后将状态改为 `[已解决]`，避免待办列表堆积。
