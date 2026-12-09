# heforge-mygoui-shadcn

基于 `github.com/egoist/mygo` 的 Base Nova（Neutral、Lucide）原生桌面组件库，零业务依赖，可作为独立 Go 模块被本机多个项目直接复用。

组件目录索引见 [basenova/index.md](basenova/index.md)。

## 在其他本地项目接入

### 方式一：`go.mod` 本地 `replace`（推荐）

在目标项目的 `go.mod` 中添加：

```go
require heforge-mygoui-shadcn v0.0.0

replace heforge-mygoui-shadcn => /path/to/devbox/heforge-mygoui-shadcn
```

### 方式二：Go Workspace（`go.work`）

在多项目上级目录执行：

```bash
go work init ./your-app /path/to/devbox/heforge-mygoui-shadcn
```

## 最小使用示例

```go
import "heforge-mygoui-shadcn/basenova"

func view() {
	basenova.Setup() // 在窗口根部调用一次，安装主题、滚动条、Tooltip 与 Toast 视口，并跟随系统文字缩放

	basenova.Card(func() {
		basenova.CardBody(func() {
			basenova.CardHeader("示例卡片", "Base Nova 原生组件", nil)
			basenova.Button("确定", basenova.SizeMD, basenova.VariantPrimary)
		})
	})
}
```
