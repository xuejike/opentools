## Why

openDitto 的界面全部用 Go 硬编码在 `main.go`（约 1700 行）中：面板 `view`、列表行 `row`、设置页三个 tab 都直接调用 `ui.Column/Row/Text`、`components.*` 链式 API。界面布局、样式、文案绑定与业务状态、热键、粘贴逻辑混在同一个 `app` 结构体里，改一处按钮位置也要重新编译，界面也无法脱离业务单独预览或测试。把 GUI 描述抽成 DSL，并作为独立库放在 `mygo-dsl/`，可以让界面与业务分层，也让其他 mygo 应用复用同一套声明式界面能力。

## What Changes

- 新增独立 Go module `mygo-dsl/`：定义界面 DSL 的语法、解析器、校验器，以及把 DSL 渲染成 mygo `ui` 即时模式调用的运行时。
- DSL 采用 Vue 模板风格（`.mgv` 文件，类 HTML 标签 + `:prop`、`v-model`、`@click`、`v-if`、`v-for`、`{{ }}`），描述组件树（容器、文本、图标、图片、输入框、列表、开关、按钮、标签页、分隔线、滚动区等）与布局样式属性。DSL 不具备函数能力：不能定义函数、赋值或写脚本，只能调用宿主注册的函数和动作。
- DSL 支持数据绑定（读取与 `v-model` 双向写入宿主状态）、条件与循环渲染、虚拟化列表、i18n 文案引用，以及事件到宿主命名动作的映射（点击、变更、提交、快捷键）。
- 采用 MVVM：宿主定义一个 ViewModel 结构体，库通过反射自动绑定其导出字段（变量）与导出方法（动作、函数），支持 `On<字段>Changed()` 自动变更通知。`Host` 注册表只负责自定义组件、命名图标与位图、翻译、主题。DSL 库不依赖 openDitto 的任何包。
- 新增独立预览工具 `mygo-dsl-preview`：直接从磁盘读取 `.mgv`，只看布局与样式，监听文件变化热更新，不含数据绑定与业务逻辑（未知名字解析为占位 mock 值，可选 JSON 示例值文件），模板写错时保留上一次界面并显示错误条。
- 把 openDitto 的 `view`、`row`、`settingsView`、`settingsGeneral`、`settingsKeys`、`settingsIgnore`、`quickRow`、`recorderRow` 改写为 DSL 文档，`main.go` 只保留状态、动作与业务逻辑。
- 保持行为不变：现有的 `ui.Tester` 测试（`main_test.go`、`quick_test.go`、`multiselect_test.go`、`settings_tab_test.go` 等）在迁移后仍需通过。
- **BREAKING**（仅限内部）：`main.go` 中 `(*app).view`、`settingsView` 等绘制方法被移除，改由 DSL 运行时驱动；测试中直接调用这些方法的地方需改为通过运行时入口。

## Capabilities

### New Capabilities

- `dsl-language`: Vue 风格 `.mgv` 文档格式、指令与表达式语法、解析与校验（含错误定位到行列）、无函数能力约束。
- `dsl-renderer`: 运行时把已解析的 DSL 树在每帧渲染为 mygo `ui` 调用，涵盖内置组件映射、主题 token、条件、循环、虚拟化列表。
- `dsl-preview`: 独立预览工具：宽松模式加载、mock 值、热更新、错误条、示例值文件、事件不执行、窗口快捷键。
- `dsl-viewmodel`: ViewModel 结构体自动绑定：字段、方法映射规则、命名与 tag、自动变更通知、列表绑定、加载期校验。\n- `dsl-bindings-events`: `v-model` 双向绑定、事件与动作调用、`toggle`、快捷键、自定义组件与翻译的接口约定。
- `openditto-dsl-migration`: openDitto 面板与设置页迁移到 DSL 后必须保持的界面与交互行为。

### Modified Capabilities

<!-- 当前 opentools/openspec/specs/ 下没有已有 spec，无修改项。 -->

## Impact

- 新增目录：`mygo-dsl/`（独立 `go.mod`，module `github.com/xuejike/mygo-dsl`）。
- 修改：`openDitto/main.go`（移除绘制代码，新增 DSL 文档与宿主注册）、`openDitto/go.mod`（通过 `replace` 或 `go.work` 引用 `mygo-dsl`）、`openDitto/*_test.go`（适配入口）。
- 新增文件：`openDitto/ui/*.mgv`（经 `go:embed` 打包）。
- 依赖：`github.com/egoist/mygo`、`github.com/oneo-me/onevra/source`（组件与主题）、`github.com/fsnotify/fsnotify`（仅预览工具）。解析器自写，不引入 YAML 或脚本引擎依赖。
- 风险：mygo `ui` 是链式、闭包式的即时模式 API，DSL 需要在每帧解释执行，需要控制解释开销（面板列表每次按键都会重绘）。
- 打包：DSL 文档用 `go:embed` 内嵌，`mygo build` 产物仍是单文件，不引入运行时外部文件依赖。
