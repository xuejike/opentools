## Context
opentools 插件界面（`opentools/docs/05-plugin-ui.md`）用 `.mgv` 描述，状态来自 wasm 插件推送的键值树。mygo-dsl 当前状态：
- 内置标签 13 个：`column row scroll divider text icon image button switch tabs number-input text-input list`，由 `internal/schema` 注册表描述、`internal/render` 解释执行。
- `button switch tabs number-input` 渲染 onevra `components`，所以核心库 `go.mod` 依赖 `github.com/oneo-me/onevra/source`。
- `Resolver` 在 `internal/render`，外部无法实现；`WithViewModel` 是唯一状态入口。
- 全局 `dsl.Register`（结构体约定）、`WithoutGlobals()`、`WithLenient()`、`fs.FS` 加载已具备。
- mygo `ui` 包约 90 个以 `*Context` 开头的构造函数（`api_gen.go`），onevra `components` 包约 60 个，另有 `chart chat command flow gesture graph treemap shaders` 子包（来源：本地模块缓存 `mygo@v0.11.1`、`onevra/source@v0.2026.19`；onevra 组件页 https://oneo-me.github.io/onevra/zh/docs/components 的分类与之对应）。
约束：mygo-dsl 只提供 mygo 与 onevra 已有的控件，没有的不定义；mygo 与 onevra 要用命名空间区分；mygo-dsl 拆成核心库与 onevra 扩展库。

## Goals / Non-Goals
**Goals:**
- 核心库 `mygo-dsl` 不依赖 onevra；onevra 组件放在独立的 `mygo-dsl-onevra`。
- mygo `ui` 基础组件全量映射到无前缀标签；onevra 组件映射到 `onevra:` 标签。
- 用同一套公开的 `dsl/ext` 注册 API，核心内置组件与扩展库都走它，第三方也可复用。
- 宿主能用自定义 Resolver 驱动 `.mgv`；模板内组件、`dsl.Check`、画廊预览可用。

**Non-Goals:**
- 不实现 `PluginResolver`、状态补丁、`state_set`、wasm ABI（属于 opentools）。
- 不定义 mygo/onevra 都没有的控件：`stack`、`key-capture`、`pointer-area`、`canvas`；不给 `text-area` 加行号槽、`decorations`、`@viewport`、`@caret`、`@selection`。
- 不映射必须传 Go 对象的控件（见决策 2、3 的排除项）。
- 不在 mygo-dsl 内保存组件实例状态；不做具名插槽、作用域插槽、跨插件组件。
- 不修改 mygo 与 onevra 源码。

## Decisions
### 1. 两个库与依赖方向
```
mygo-dsl/            module github.com/xuejike/mygo-dsl         依赖 mygo
  dsl/               Load、Resolver、Check、Register（Go 结构体约定）
  dsl/ext/           Spec 与 Define、ClaimNamespace（公开扩展 API）
  internal/mygoui/   mygo 基础组件的 Spec 定义（无前缀）
mygo-dsl-onevra/     module github.com/xuejike/mygo-dsl-onevra  依赖 mygo-dsl、mygo、onevra/source
  onevra.go          init() 里 ClaimNamespace("onevra") 并 Define 全部 onevra 组件
  compat/            把无前缀 button switch tabs number-input 重指向 onevra 实现
```
`go.work` 增加 `mygo-dsl-onevra`。宿主启用 onevra 组件的方式是 `import _ "github.com/xuejike/mygo-dsl-onevra"`，与现有 `dsl.Register` 的“导入即注册”一致；预览工具库同样靠导入获得组件。
**备选：**
- 同一 module、用 build tag 开关：仍然带依赖，go.mod 无法去掉 onevra，放弃。
- 动态插件加载：Go 不适合，放弃。

### 2. mygo 基础组件（无前缀，核心库）
标签使用 kebab-case，属性为 `ui.Element` 方法的子集（沿用现有 `padding gap grow fill width align radius background border` 等通用属性，并新增通用属性 `tooltip`、`disabled`、`hidden`）。`v-model` 绑定的变量类型必须与控件匹配，加载期校验。
| 类别 | 标签 | 对应 mygo | 说明 |
|---|---|---|---|
| 布局 | `column` `row` `grid` `box` `scroll` `scroll-both` `scroll-horizontal` `spacer` `divider` `toolbar` | `Column Row Grid Box Scroll ScrollBoth ScrollHorizontal Spacer Divider Toolbar` | `grid` 属性 `columns`、`gap` |
| 分栏 | `split` | `Split SplitVertical SplitPercent SplitVerticalPercent` | `vertical`、`percent` 属性；`v-model` 为 float；子槽 `<first>`、`<second>` |
| 表单 | `form` `field` `fieldset` | `Form Field Fieldset` | `field` 属性 `label`，`fieldset` 属性 `legend` |
| 文本 | `text` `rich-text` `link` `editable-text` | `Text RichText Link EditableText` | `link` 属性 `label`、`url`；`rich-text` 的 `:spans` 见 dsl-mygo-components |
| 文本输入 | `text-input` `text-area` `search-field` `autocomplete` `token-field` | `TextInput TextArea SearchField Autocomplete TokenField` | `autocomplete` `:suggestions`；`token-field` 的 `v-model` 为字符串数组 |
| 数值与日期 | `number-input` `decimal-input` `date-input` `time-input` `calendar` `color-picker` `color-well` | 同名 | `decimal-input` 的 `v-model` 为字符串，`lo hi step` 为字符串；日期值用 RFC 3339 字符串在 Resolver 中传递 |
| 选择 | `checkbox` `checkbox-group` `switch` `toggle` `toggle-group` `segmented` `select` `combobox` | 同名 | `select`、`combobox` 的 `v-model` 为字符串（选中项文本），`:options` 为字符串数组 |
| 滑块 | `slider` `range-slider` `step-slider` `stepper` `rating` | 同名 | `range-slider` 用 `v-model:low`、`v-model:high` |
| 指示 | `progress` `spinner` `meter` `badge` `avatar` | 同名 | `meter` 属性 `value lo hi`；`avatar` 属性 `name`，位图 `:handle` |
| 按钮 | `button` `primary-button` `menu-button` `popover-menu-button` | `Button PrimaryButton MenuButton PopoverMenuButton` | 菜单项用子标签 `<menu-item label action disabled>`、`<menu-separator />`，选中触发 `@select`，参数为 `action` 名 |
| 浮层 | `popover` `modal` `alert-dialog` | `Popover Modal AlertDialog` | `popover` 子槽 `<anchor>`、`<content>`，`v-model` 开关；`alert-dialog` 属性 `title message :buttons`，`@choose` 参数为按钮索引 |
| 折叠 | `accordion` `accordion-item` `collapsible` | 同名 | `accordion-item` 属性 `title`，`v-model` 开关 |
| 导航 | `tabs` `breadcrumbs` `sidebar` `sidebar-item` `sidebar-section` `tree` `tree-item` `find-bar` | 同名 | `tabs` 属性 `:labels`；`tree-item` 属性 `label`，`v-model` 开关 |
| 数据 | `list`（已有） `table` `grid-view` `image`（已有） `icon`（已有） | 同名 | `table` 子标签 `<column-def title width>` 与 `<cell>`；`grid-view` 属性 `min-width`、`height` |
**排除（无声明式对应或必须传 Go 对象）：**
| mygo 构造 | 原因 |
|---|---|
| `NativeView` `WebView` `Video` | 参数是平台对象或播放器对象 |
| `Themed` `Overlay` | 参数是 Go 主题对象或绘制回调；主题已由 `<template theme>` 与 Host 承担 |
| `*Base` 系列（`ButtonBase`、`TabsBase`、`MenuBase`、`DialogBase`、`PopoverBase`、`TooltipBase`、`ToastBase`、`ToastViewportBase`、`CheckboxStateBase` 等） | 返回部件对象供 Go 自行组装 |
| `TextAreaBuffer` `TextInputBuffer` 及其 `Base` | 参数是 `TextBuffer` 对象 |
| `BackButton` `ForwardButton` | 需要 `Router` 对象 |
| `CheckboxState` | 三态 `CheckState` 对象 |
| `RadioGroup` | mygo 没有单项控件，单项在 onevra 的 `onevra:radio` |
| `SplitButton` `PrimarySplitButton` | 返回部件对象，后续批次再评估 |
| `ContextMenuBase` | 同 `*Base`；右键菜单由 `onevra:context-menu` 提供 |
`Tooltip` 不作为标签，作为通用属性 `tooltip="文字"`。
没有对应控件、因此不定义的：`stack`、`key-capture`、`pointer-area`、`canvas`。

### 3. onevra 组件（`onevra:`，扩展库）
第一批（标量、数组、`v-model`、子槽即可表达）：
| 类别 | `onevra:` 标签 | 对应 `components` |
|---|---|---|
| 操作与导航 | `button`（`variant`） `icon-button` `toggle-button` `hold-to-confirm` `menu` `context-menu` `tabs`（`variant` 下划线/分段/高亮） `breadcrumbs` `sidebar` `sidebar-item` `sidebar-section` | `Button IconButton ToggleButton HoldToConfirm MenuButton ContextMenu Tabs Breadcrumbs Sidebar*` |
| 文本输入 | `text-box`（`multiline`、`read-only`、`leading-text`） `tag-input` `text` `rich-text` | `TextBox TagInput Text RichText` |
| 选择与数值 | `checkbox` `switch` `radio` `select` `number-input` `slider` `rating` `calendar` `calendar-picker` `time-picker` `color-picker` `color-view` | 同名 |
| 反馈与浮层 | `dialog` `alert-dialog` `popover` `tooltip`（包裹锚点子节点，属性 `text`） `toasts` `badge` `progress` `progress-ring` `spinner` `skeleton` `stepper` | 同名 |
| 布局 | `accordion` `collapsible` `split`（`percent`） `scroll-view` `scroll-edge-bar` | 同名 |
| 内容 | `avatar` `image` `image-compare` `file-icon` `list` `grid-view` `tree` `tree-item` `table` `table-virtualized` | 同名 |
第二批（本变更不实现，仅列出，各自需要另行设计其数据模型）：`settings`（`SettingsCategory` 定义对象）、`honeycomb`、`card-stack`、`carousel`、`floating-button-group`、`avatar-group`、`pixel-grid`、着色器背景、命令面板（`command` 子包）、图表（`chart`）、关系图（`graph`）、树图（`treemap`）、流程图（`flow`）、手势（`gesture`）、对话（`chat`）。
`onevra:` 下与 mygo 同名的组件是不同实现、不同外观，靠前缀区分，属性集合分别声明。
**compat 包：**`import _ "github.com/xuejike/mygo-dsl-onevra/compat"` 后，无前缀的 `button switch tabs number-input` 解析到 onevra 实现。该操作进程级、只在导入时发生；`WithoutGlobals()` 加载时不受其影响。

### 4. 命名空间解析
1. 无冒号：核心库（mygo）表，其次是 `dsl.Register` 的全局 Go 组件。
2. `onevra:name` 等已声明的扩展命名空间：只在该命名空间的表中查找。
3. 其他 `ns:name`：只在本次 `Load` 的模板内组件表中查找，`ns` 必须等于 `WithNamespace` 指定的当前文档命名空间。
扩展命名空间由库通过 `ext.ClaimNamespace(name)` 声明，重复声明报错。保留（不可用于模板内组件）：`ui`、`onevra`、`ot`、`mgv`、`host`、`official`、`plugin`、`app`，以及任何已被 `ClaimNamespace` 声明的名字。`ui:` 前缀不接受。

### 5. 扩展 API：`dsl/ext`
```go
type Spec struct {
    Tag      string
    Props    []Prop            // 名字、类型（含 string int float bool color list any）、默认值、必填
    Model    *Model            // v-model：类型 string/int/float/bool/[]string/time，可带名字参数（v-model:low）
    Events   []string          // click change submit select choose ...
    Slots    []string          // 具名子槽，空表示普通子节点
    Render   func(c *ui.Context, n *Node)   // 读属性、读写 Model、渲染子槽、触发事件
}
func ClaimNamespace(ns string) error
func Define(ns string, s Spec) error   // ns 为空表示核心无前缀
```
`Node` 提供：求值后的属性、`Model(name)` 的指针、`Slot(name)` 的渲染函数、`Emit(event, args…)`。渲染器负责表达式求值、`v-model` 回写与 `ChangeNotifier`，扩展只写“如何调用控件”。核心 mygo 组件同样用 `Define("", spec)` 写在 `internal/mygoui`，由此取代 `internal/schema` 里手写的属性表。
`Spec` 是结构化数据，因此 `mygo-dsl components`、预览占位、`Check` 的属性校验、画廊都直接使用，无需扩展额外代码。
`dsl.Register`（Go 结构体约定）保留，用于宿主私有组件，不能占用已声明的命名空间。
**备选：**
- 全部用结构体约定写 onevra 组件：不能表达 `v-model:low`、具名子槽、数组 `v-model`，放弃。
- 让扩展直接实现 `Renderer` 内部接口：泄漏渲染器内部，放弃。

### 6. 公开 `Resolver`
`render.Resolver` 公开为 `dsl.Resolver`（`GetVar`、`CallFunc`、`CallAction`、`SetField`），新增 `WithResolver(view, r)`，与 `WithViewModel` 互斥；可选接口 `ChangeNotifier{ Changed(name string, val any) }`，在 `SetField` 之后调用，宿主自己改状态不触发。Resolver 模式下 `v-model` 每帧取值放入帧内临时变量，控件变化时回写。`<list source>` 接受 `[]any`，`ui.ListState` 由渲染器按节点路径持有。`<image>` 与 `<avatar>` 增加 `:handle`，位图由 `WithImageHandles(func(handle string) *ui.Bitmap)` 提供，未命中显示占位。`zip.Reader` 作为 `fs.FS` 加载，加测试，不加 API。

### 7. 模板内组件
语法与 05 文档一致：`<component name props emits>`、一个默认 `<slot />`、使用 `<ns:name>`。
- 只做无状态组合组件，加载期内联展开，props 作为作用域变量；组件内只能看到 props、`t len range icon emit`、`theme.*`。
- `emit('事件', 参数…)` 编译为对使用处 `@事件` 的动作调用，使用处没绑则空操作。
- 注册表属于 `Load` 返回的 `Document`，不进全局。
- 检测：重复声明、递归、深度 ≤ 16、展开后节点数 ≤ 5000、组件数 ≤ 64、props ≤ 16、emits ≤ 8、缺必填、未知 prop、字面量类型、`@事件` 不在 `emits`、`v-for` 缺 `:key`（警告）。限制可由 `WithComponentLimits` 调整。
- 插槽与 `extract-gui-dsl` “不做插槽”冲突：已确认接受，只引入组件内单个默认插槽，其他位置 `<slot>` 仍报错。
- 有状态组件：只定义可选接口 `ScopedResolver{ Mount, Props, Unmount, Scope }`，声明 `logic` 的组件在 Resolver 不实现它时加载报错；状态存储与上限由宿主负责。

### 8. 校验与预览
`dsl.Check(fsys, files, WithSchema(Schema{Vars, Actions}))` 在宽松模式下加载并对照名字集合，近似名提示。`mygo-dsl check --lenient --schema s.json`。预览 `--gallery` 按声明组件分块渲染，示例 props 取自 mock 的 `components` 段。预览库 `preview.Run` 通过导入 `mygo-dsl-onevra` 获得 `onevra:` 组件的真实渲染；未导入时遇到 `onevra:` 标签画占位框并提示“未导入 mygo-dsl-onevra”。

### 9. 按 id 查找组件：`Find` 与 `Handle`
mygo 是即时模式，每帧重建节点，没有常驻的组件对象。所以 `Handle` 不是指向控件的指针，而是“按 id 索引的一份状态记录”，由渲染器在每帧写入、读取。
**模板侧：**任意组件可写 `id="name"`（静态）或 `:id="表达式"`（`v-for` 内用）。同一视图内静态 id 必须唯一，加载期检查；动态 id 在渲染期重复时只记录一次错误，后者忽略。`<component>` 内部的 id 属于组件实例，不与外层冲突，通过外层 `Handle.Find(id)` 在子树内查找。
**宿主侧：**
```go
func (d *Document) Find(view, id string) (*Handle, bool)
func (h *Handle) Find(id string) (*Handle, bool)        // 子树内查找
func (h *Handle) Tag() string                           // 如 "text-input"、"onevra:select"
// 读取：来自上一帧的快照，组件尚未渲染过或本帧没出现时 Exists() 为 false
func (h *Handle) Exists() bool
func (h *Handle) Prop(name string) (any, bool)          // 已求值的属性
func (h *Handle) Value(name ...string) any              // v-model 当前值，带参数形式取 v-model:low
func (h *Handle) Rect() (x, y, w, h float32)            // 窗口内的位置与大小
func (h *Handle) State() State                          // Hovered、Focused、Pressed、Disabled、Visible
// 修改：写入覆盖层，下一帧生效，渲染器每帧在求值模板属性之后应用
func (h *Handle) SetProp(name string, v any) error
func (h *Handle) ClearProp(name string)                 // 取消覆盖，恢复模板值
func (h *Handle) SetValue(v any, name ...string) error  // 写 v-model，同时触发 ChangeNotifier
func (h *Handle) Focus()
func (h *Handle) ScrollIntoView()
```
- **覆盖层语义：**`SetProp` 只覆盖该属性，模板里的绑定表达式在被覆盖期间不再生效；`ClearProp` 后恢复。覆盖按 id 保存在 `Document`，组件消失后保留一帧再回收，避免 `v-if` 闪烁时丢失；`v-for` 动态 id 同理。属性名与类型按 `Spec` 校验，错误返回而不 panic。
- **`SetValue` 与 `v-model`：**经渲染器的同一条回写路径，在 ViewModel 模式写字段，在 Resolver 模式调用 `SetField` 与 `Changed`；因此与用户输入行为一致。
- **`Focus` 与 `ScrollIntoView`：**渲染器按 id 自动持有 `ui.Handle` 与滚动请求，下一帧执行。不要求模板写 `bind=`。
- **线程：**只能在主线程（`Window.Update` 回调或视图回调）里调用；非主线程调用返回 `ErrWrongThread`。
- **自定义组件：**`ext.Node` 增加 `ID()`，扩展组件可把控件内部状态通过 `Spec.Inspect`（可选回调，返回 `map[string]any`）暴露给 `Handle.Prop`；不提供则只暴露声明的属性。
- **Resolver 场景：**`Find` 是宿主 Go API，wasm 插件不能直接调用；若 opentools 要让插件使用，由 opentools 在其 ABI 里包装（不在本库范围）。
- **预览：**预览中 `Find` 同样可用，事件与覆盖不触发业务动作。
**备选：**
- 返回 `ui.Element` 让宿主直接改：元素只在当前帧构建闭包内有效，无法跨帧持有，放弃。
- 用命名动作与变量代替查找：已有机制，但读取位置、焦点、滚动、属性覆盖做不到，所以仍需要 `Find`。
- 允许改子树结构（增删节点）：会绕开模板，破坏“模板是唯一界面描述”，不做。

### 10. 多语言：沿用 mygo 官方消息目录
参考 mygo 文档 `docs-zh/i18n.md`，不自创格式，直接使用 mygo 的 `i18n` 包。
**消息目录格式（与 mygo 一致）：**
- 目录里每种语言一个 `<BCP 47 规范标记>.json`（`en.json`、`zh-Hans.json`、`pt-BR.json`），ARB 格式，键扁平（字母开头，后接字母、数字、`_`，不含点），消息用 ICU MessageFormat（`plural`、`select`、`selectordinal`、`number`、`date`、`time`）。
- 源语言目录带 `@键` 元数据（`description`、`placeholders` 及其 `type`）；`@@locale` 可选。
- 源语言默认 `en`，其他语言缺键时回退到它。
**加载：**
```go
dsl.Load(fsys, files,
    dsl.WithLocales("locales", "zh-Hans"))   // 目录相对 fsys，第二个参数是源语言，默认 "en"
```
- `WithLocales` 对 `fsys` 的子目录调用 `i18n.NewCatalog(sub, source)`，目录不存在则不启用。该目录除语言 JSON 外不放别的文件，与 mygo 的约定一致。
- 目录属于这次 `Load` 的 `Document`，**不调用** `i18n.Register`，因此不会进入 mygo 的全局目录，也不会改变应用的语言（插件之间互不干扰）。需要共享应用级目录的宿主（如 openDitto）可改用 `WithCatalog(*i18n.Catalog)` 传入自己的目录。
- 配置来源：与 mygo 的 `mygo.json` 的 `i18n.dir`、`i18n.source` 同名同义；opentools 的 `plugin.json` 用 `ui.i18n: {dir, source}`，由 opentools 转成 `WithLocales` 调用，本库不解析 `plugin.json`。
**`t()` 语义：**
- `t('key')`、`t('key', a, b)`：位置参数按 mygo 生成函数的顺序对应占位符，即先按 `@键.placeholders` 的顺序，再按消息中首次出现的顺序。内部转成 `Catalog.Format(locale, key, map[string]any)`。
- 参数类型按占位符 `type` 转换：`int`、`double`/`num`、`String`、`DateTime`（接受 `time.Time` 或 RFC 3339 字符串）。转换失败渲染期记录一次错误，使用原值。
- 语言取 `ui.Context.Locale()`，所以随 `mygo.App.SetLocale` 与系统语言变化自动重绘，无需额外订阅；Resolver 与 ViewModel 模式一致。
- 回退顺序与 mygo 相同：请求语言的最匹配项（`zh-TW` 用 `zh-Hant`），其 CLDR 父级，再源语言；键仍不存在时显示键本身，渲染期只记录一次。
- 无参数消息按 `(语言, 键)` 缓存结果，与 mygo 生成函数的做法一致，避免每帧格式化。
- `t` 仍是内置函数；`Host.Translate(fn)` 保留，用于没有消息目录的宿主。同时配置时目录优先，键不在目录里再回退到 `Host.Translate`。
- 静态文本里的 `{{ t('…') }}` 与属性里的 `:placeholder="t('…')"` 写法不变。**不引入**模板里直接写的 `$t` 或 `v-t` 指令。
- 模板内组件内可用 `t`，键在使用该组件的文档的目录里查找。
**检查：**`mygo-dsl check` 加 `--locales <dir>` `--source <tag>`（或由 `Check` 的 `WithLocales` 提供），沿用 `mygo i18n check` 的规则：
- 错误：文件名不是规范标记或 `@@locale` 不符；消息无法解析；翻译里有源语言没有的键；翻译里有源语言消息没有的参数；占位符按类型不允许的方式使用；两个键映射到同一函数名。
- 警告：翻译缺少的消息（回退源语言）；翻译省略的参数；语言没有的或缺少的复数分支；消息中未使用的占位符。
- 模板侧：`t('key')` 的键必须在源语言目录里；参数个数必须与该消息的占位符个数一致，字面量参数类型与占位符 `type` 不符给出警告；键拼写相近时给提示。键写成非字面量（如 `t(k)`）时无法检查，只给警告。
**预览：**`--locales <dir>` 加载目录，`--lang <tag>` 选语言，窗口快捷键 `Ctrl+L` 在目录语言与伪区域设置之间循环；`en-XA`（加重音、变长三分之一、方括号）与 `ar-XB`（词序反转、从右到左布局）沿用 mygo 的伪区域设置规则，只作用于预览所选语言，不修改系统语言。
**与 mygo 自己的字符串的关系：**mygo 控件与菜单的文字（"Undo"、日期控件的月份）由 mygo 自己按应用语言处理，mygo-dsl 不插手；`mygo.<key>` 覆盖由应用的消息目录负责，不属于 `WithLocales` 的范围。
**备选：**
- 自定义 JSON 键值格式：没有复数与格式化，也无法复用 mygo 的检查，放弃。
- 用 `mygo generate` 生成的 Go 函数：键在编译期已知，而模板的键是运行期字符串，不适用。
- 注册进全局 `i18n.Register`：会改变整个应用的语言集合，插件之间泄漏，放弃。

### 11. 渲染性能：先缓存，再模板生成
**现状（读代码与 `baseline.md`）：**
- `Binding.GetVar` 每次做 map 查找加 `Value.Interface()`，会装箱分配。
- `Binding.CallFunc` 每次走 `reflect.Value.Call`，并为参数构造 `[]reflect.Value`。
- 表达式求值返回 `any`，成员访问经 `MemberAccessor`/`MethodCaller` 接口，算术结果统一为 `float64` 再收窄。
- 变更通知每帧用 `reflect.DeepEqual` 对比快照。
- 实测：设置页“快捷键”tab（10 行 `v-for`，每行多次 `t()` 与 VM 方法）是旧实现的 1.82 倍，面板 200 条每帧 0.77 到 2.3 毫秒，其中表达式密集处最明显。
两个方案不是二选一，而是先后关系：缓存适用于所有模式，生成只适用于编译期已知的 ViewModel。
**第一步：运行期免反射与缓存（所有模式都获益）**
1. **类型化求值**：表达式在加载期编译为闭包 `func(env *Env) Value`，`Value` 是不装箱的小结构（`kind` 加 `f float64`、`s string`、`p unsafe.Pointer` 或 `any` 兜底）。整数与浮点分开，不再统一经 `float64` 往返。
2. **字段读写**：加载期为每个标量字段取类型化指针（`*string *bool *int *float64`），读写不经 `reflect.Value`；变更通知对标量用直接比较，不用 `DeepEqual`；只有切片、结构体等才走兜底。
3. **方法调用器**：加载期用 `method.Interface()` 做一次类型断言，常见签名预生成直接调用：`func() T`、`func(int) T`、`func(string) T`、`func(int) bool` 等（`T` 取 `string int float64 bool ui.Color`）。命中则零反射、零分配；未命中才退到 `reflect.Call`，并在加载日志里提示“方法 X 走反射路径”。
4. **依赖失效缓存**：加载期静态分析每个表达式引用的字段、循环变量与函数。纯字段与常量表达式缓存其结果和依赖值快照，下一帧只对比依赖值（类型化指针直接比较），未变化则复用；含函数调用的表达式不缓存（函数可能有副作用或依赖外部状态）。需要缓存函数结果的宿主可显式声明 `dsl.WithPure("preview", …)`，声明后该函数只在参数与其所依赖字段不变时复用。
5. **每帧记忆化**：同一帧内同名同参的函数调用只执行一次（如 `preview(i)` 在同一行被多处引用），帧开始时清空。
6. **字符串与参数**：`t()` 无参数结果按（语言、键）缓存（见决策 10）；调用参数缓冲用定长栈，不为每次调用分配切片。
7. **Resolver 模式**：`GetVar` 返回 `any` 的开销无法消除，但表达式闭包、依赖对比与记忆化同样适用；键值树的读取按名字预解析为槽位（`Slot` 索引），加载期完成，渲染期不再做字符串查找，由 Resolver 可选实现 `Slots(names []string) SlotReader` 提供，没实现则退回按名字查找。
**第二步：模板生成 `mygo-dsl gen`**
```
//go:generate go run github.com/xuejike/mygo-dsl/cmd/mygo-dsl gen -vm panel=PanelVM -vm settings=SettingsVM ./ui
```
- 输入：`.mgv` 与 ViewModel 的 Go 类型（用 `go/packages` 读取类型信息）。输出：与 mygo 的 `catalog_gen.go` 同样提交到仓库的 `*_mgv_gen.go`，`go build` 与 `go test` 不依赖 CLI。
- 生成的是直接调用 mygo `ui` 的 Go 函数：`func renderPanel(c *ui.Context, vm *PanelVM)`。表达式变成带类型的 Go 表达式（`vm.Query`、`vm.Preview(i)`），`v-for`、`v-if` 变成 `for`、`if`，`v-model` 变成指针传入，`On<字段>Changed` 变成帧末的直接比较。没有反射、没有 `any`、没有表达式解释。
- 类型错误在 `gen` 时就报（表达式类型与方法签名按 Go 类型检查），错误指向 `.mgv` 的行列；这比运行期校验更严格。
- 注册：生成文件的 `init()` 调用 `dsl.RegisterCompiled("panel", renderPanel)`。`Document.Render` 优先用已注册的生成函数，没有则用解释器。`WithInterpreter()` 选项强制用解释器，供预览与热更新使用。
- 组件覆盖：`ext.Spec` 增加可选的 `Emit` 回调，描述如何生成该组件的 Go 代码；核心 mygo 组件全部提供 `Emit`。没有 `Emit` 的组件（如宿主自己的 Go 组件、onevra 第二批）在 `gen` 时报错，或用 `--fallback` 让该子树在生成函数里通过 `rt.Interpret(node)` 交给解释器渲染。
- `id` 查找、`Find`、快捷键、`<shortcuts>`、`t()` 在生成代码里通过 `dsl/rt` 的小函数实现（`rt.Enter(id)`、`rt.T(c, key, args…)`），行为必须与解释器一致。
- 模板内组件：生成时内联展开，与解释器同一展开结果。
- 不适用：Resolver 模式与动态加载的插件模板（运行时才知道类型），只能走第一步的缓存。
**一致性：**同一模板同一状态下，解释器（含缓存）与生成代码必须产生相同的界面。测试方式：同时渲染两者，用 `ui.Tester` 比较场景输出，并在状态变化多帧后继续比较；覆盖 mygo 全部组件与 `v-if v-for v-model`、`t`、`id`、快捷键。
**门槛（来自 `baseline.md`）：**
- 面板四个场景的每键耗时不高于基线的 1.2 倍（解释器加缓存与生成代码各自达标）。
- 设置页“快捷键”tab 的 DSL 与手写比值从 1.82 倍降到 1.2 倍以内。
- 稳态帧（状态不变）分配次数：生成代码为 0 次由 DSL 引入的分配；解释器的分配次数相比现状下降，具体阈值先跑基准、写入 `baseline.md` 后再定，不在此处凭空设数。
- 先做 `pprof` 剖析确认热点，第一步的每一项改动都用基准验证有收益再保留。
**备选：**
- 只做生成：插件模板与预览热更新无法使用，且生成需要编译期类型信息，放弃“只做生成”。
- 只做缓存：缓存无法消除 `any` 装箱与解释分发的固有开销，面板这类每键重绘的界面仍有差距，所以保留生成作为第二步。
- JIT 或 `unsafe` 魔法：风险与维护成本高，放弃。
- 为函数结果默认开启缓存：函数可能依赖外部状态，默认缓存会产生陈旧界面，所以只允许显式声明。

## Risks / Trade-offs
- [缓存导致界面陈旧] → 只缓存依赖字段可检测的表达式；含函数调用的默认不缓存；`WithPure` 需显式声明；提供 `WithoutCache()` 选项与测试对比缓存与不缓存的输出一致。
- [`unsafe` 类型化指针] → 只指向 ViewModel 自身的字段，`Bind` 时校验可寻址与类型，带 `-race` 测试；指针失效（VM 被替换）时重新绑定。
- [生成与解释行为分叉] → 一致性测试进 CI；生成代码里不放逻辑，只调用 `dsl/rt` 与 `ui`。
- [生成文件漂移] → `mygo-dsl gen --check` 在 CI 里比对，不一致即失败。

- [组件数量大，一次做完风险高] → 按批：核心与 `ext` API 先行，每批每个组件配 `ui.Tester` 测试，`mygo-dsl components` 输出作为清单对账。
- [无前缀 `button` 等外观变化] → `compat` 包保持 openDitto 外观；openDitto 只改一行 import。
- [`ext.Spec` 过度设计] → 先用核心 13 个现有组件迁移到 `Spec` 验证，通过后再加新组件；现有测试必须保持通过。
- [`rich-text` 的 `:spans` 是对象数组，字段错误渲染期才暴露] → 渲染期回退纯文本并只记录一次；`Check` 静态检查字面量数组。
- [插槽冲突] → 已确认接受，限定为单个默认插槽。
- [05 文档依赖的 `text-area` 装饰、`key-capture` 等 mygo 没有] → 本变更不提供，需反馈到 05 文档或推动 mygo。
- [Resolver 模式 `v-model` 每帧取值] → 按名字查表、无反射；基准不高于 ViewModel 模式 1.2 倍。

## Migration Plan
1. 新建 `ext` 包与 `Spec`，把现有 13 个组件迁到 `Spec`，渲染器改走 `Spec`，所有现有测试通过。
2. 核心库去掉 onevra 依赖；新建 `mygo-dsl-onevra` 与 `compat`，openDitto 改 import 并通过测试。
3. 加命名空间解析与 `ClaimNamespace`。
4. 批量加 mygo 基础组件，再加 onevra 第一批。
5. 公开 Resolver，再加模板内组件，最后 `Check` 与画廊。
回滚：每步独立合并；`compat` 可随时导入以恢复旧外观。

## Open Questions
已决定：
- 接受 `<component>` 内的单个默认插槽。
- 菜单项用 `<menu-item>`、`<menu-separator />` 子标签。
- onevra 第二批等基础（核心、`ext`、mygo 组件、onevra 第一批）完成后再单独设计。
- 日期类 `v-model` 按组件实现决定：mygo 与 onevra 的日期、时间控件都编辑 `*time.Time`，`Spec` 的 `Model` 类型为 time；渲染器持有帧内 `time.Time`，ViewModel 模式直接绑定 `time.Time` 字段，Resolver 模式在边界与 RFC 3339 字符串互转，解析失败时保留上一个值并记录一次错误。`decimal-input` 的控件本身编辑字符串，所以保持字符串。

仍待定：
- 05 文档中 `text-area` 装饰与 `key-capture` 的去向：等 mygo 提供，还是改成宿主 Go 组件。
