# Base Nova 原生组件库

独立于业务服务的 MyGo Base Nova（Neutral、Lucide）主题与基础控件包，仅依赖标准库与 `github.com/egoist/mygo`，默认使用中文内置提示文案，可直接跨项目复用。

## 文字缩放

`Setup()` 在窗口根部读取 `ui.Context.Preferences().TextScale`，先同步设置库内缩放值，再安装主题；之后系统设置变化时由响应式监听更新。`1x` 保持现有视觉，`1.5x`、`2x` 时标题、正文、说明和工具提示按同一比例放大，层级关系不变。macOS 的系统 `TextScale` 为 1，Windows 和 GNOME 等桌面才可能给出更大的值。

- 显式排版令牌（`CardDescStyle`、`CaptionStyle`、`SmallBodyStyle`、`SubTitleStyle`、`SectionTitleStyle`、`FieldLabelStyle`、`MonoStyle` 相关令牌等）通过 MyGo `NumberValue` 动态字号跟随缩放。
- 这些排版令牌是响应式样式，应传给 `ui.Text(...).Style(...)`；MyGo 的 `BaseStyle` 只接受常量样式。
- 控件 `BaseStyle` 中的内边距、间距、最小尺寸和固定高度/宽度通过 `Theme.Spacing = 4 × TextScale` 跟随缩放；圆角、边框以及滑块、进度条、度量条、分隔线等纯绘制几何保持原尺寸，不随文字放大。
- 文字相邻的图标、菜单项、标签页、徽章、提示条、对话框/抽屉留白和侧栏切换器使用同一缩放值；高度仍优先由内容加内边距撑开。
- 直接组合 `ButtonStyle` 时，SM/XS 的基础字号仍是 1x 常量；优先使用 `Button`、`ActionButton`、`MenuButton` 等构造函数获得动态字号。
- `Table`、`List` 的默认行高随 `TextScale` 自动更新，无需重建页面（自定义 `.RowHeight(...)` 若需跨缩放保持，应在 `TextScale` 变更时重新设置）。
- 控件最小尺寸和图标盒会随 `TextScale` 放大；使用固定高度顶栏、固定宽度侧栏或固定高度容器的应用需要让容器适配内容，否则 1.5x/2x 下可能裁切。

组件索引：

- [theme.go](theme.go) 提供浅深色与语义色令牌、排版与过渡动效预设、正交按钮与容器样式、全局滚动条/Tooltip 配置及 `Setup()` 入口。
- [icons.go](icons.go) 提供 `Lucide` SVG 构造器与跨页复用的语义图标。
- [controls.go](controls.go) 提供泛型按钮（`Button`、`IconTextButton`、`IconButton`）、带加载态按钮（`ActionButton`、`LoadingIconButton`、`RefreshButton`）、弹出菜单按钮与菜单项（`MenuButton`、`MenuSectionLabel`、`MenuAction`、`MenuChoice`、`MenuPathChoice`、`MenuChoiceDynamic`）、内联加载提示（`InlineLoading`）、骨架屏、状态点、徽章、进度条、正交提示条（`Alert`）、图标提示、截断路径、网格、信息字段、卡片与侧栏切换器。
- [inputs.go](inputs.go) 提供表单与输入控件：单/多行输入（`TextInput`、`TextArea`、`SearchInput`、`NumberInput`）、表单字段（`Field`）、复选框与三态复选框组（`Checkbox`、`CheckboxState`、`CheckboxGroup`）、开关（`Switch`）、切换按钮组（`Toggle`、`ToggleGroup`）、单选与受控异步选择组（`RadioGroup`、`ChoiceGroup`）、下拉单/多选与可过滤组合框（`Select`、`MultiSelect`、`Combobox`）以及滑块（`Slider`）。
- [navigation.go](navigation.go) 提供导航、折叠与数据展示控件：标签页与分段控制器（`Tabs`、`Segmented`，支持共享几何滑动指示器）、可折叠区与手风琴（`Collapsible`、`Accordion`，支持原生 `Collapse` + `Opacity` 与箭头旋转过渡）、面包屑（`Breadcrumbs`）、头像（`Avatar`）、链接（`Link`）、度量条（`Meter`）、分隔线（`Separator`）及预配样式的虚拟化表格与列表（`Table`、`List`）。
- [overlays.go](overlays.go) 提供带进出场过渡和焦点管理的自适应模态弹窗（`Dialog`）、确认弹窗（`ConfirmDialog`）、四向滑出抽屉（`Sheet`）、附着弹层与悬浮预览卡（`Popover`、`PreviewCard`）、窗口内右键菜单（`ContextMenu`）以及全局 Base Nova Toast 视口。
