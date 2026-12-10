## Why
opentools 的插件界面（`opentools/docs/05-plugin-ui.md`）用 `.mgv` 模板描述，状态由 wasm 插件推送，没有 Go 结构体可供反射。mygo-dsl 现在只有 13 个内置标签，且其中 `button`、`switch`、`tabs`、`number-input` 实际渲染的是 onevra，核心库因此依赖 onevra。mygo 的 `ui` 包与 onevra 的 `components` 包各有几十个控件，两者来源、风格、依赖都不同。本变更做三件事：补齐 05 文档要求的 mygo-dsl 能力；把 mygo 基础组件完整纳入 mygo-dsl；把 onevra 组件拆到独立的扩展库，用 `onevra:` 命名空间区分。mygo 与 onevra 都没有的控件，不额外定义。

## What Changes
- **拆成两个库**：
  - `mygo-dsl`（现有 module `github.com/xuejike/mygo-dsl`）：语法、解析、表达式、渲染器、Resolver、模板内组件、校验与预览，加上 mygo `ui` 的基础组件（无前缀标签）。不再依赖 onevra。
  - `mygo-dsl-onevra`（新 module `github.com/xuejike/mygo-dsl-onevra`）：onevra `components` 的 DSL 映射，全部注册在 `onevra:` 命名空间。宿主 `import _ "github.com/xuejike/mygo-dsl-onevra"` 即启用。
- **扩展 API**：`mygo-dsl` 新增公开包 `dsl/ext`，用声明式 `Spec`（标签、属性、`v-model` 类型、事件、具名子槽、渲染函数）注册组件，并用 `ext.ClaimNamespace` 声明命名空间。mygo 基础组件与 onevra 组件都通过它注册。
- **mygo 基础组件全量纳入**（见 design 决策 2 的清单与排除项）。
- **onevra 组件纳入第一批**（见 design 决策 3），其余依赖 Go 状态对象或子包的组件列入后续批次。
- **公开 Resolver 扩展点**：`dsl.Resolver`、`WithResolver`、`ChangeNotifier`、Resolver 模式下的 `v-model` 与 `<list>`、`<image :handle>`。
- **模板内组件**：`<component>`（props、emits、单个默认 `<slot />`）、`ns:name`、每次 `Load` 局部注册、递归与上限检测；有状态组件只留 `ScopedResolver` 钩子。
- **按 id 查找组件**：模板里给组件写 `id`，宿主用 `Document.Find(view, id)` 取得句柄，读取上一帧的属性、`v-model` 值、位置与状态，或写入覆盖值、请求焦点与滚动，用于需要细节控制的场景。
- **多语言**：沿用 mygo 官方方案，`t('key', 参数…)` 从 `<dir>/<tag>.json` 消息目录（ARB 加 ICU MessageFormat）取文本，语言跟随 `ui.Context.Locale()`，按 CLDR 父级与源语言回退；`mygo-dsl check` 校验键、参数与各语言一致性；预览可切换语言与伪区域设置。
- **渲染性能**：两步走。第一步运行期缓存与免反射调用（对解释器、Resolver、插件都有效）：表达式编译为带类型的闭包，字段读写用类型化指针，ViewModel 方法按签名预生成直接调用器，字段依赖未变时复用上一帧的求值结果。第二步模板生成：`mygo-dsl gen` 把 `.mgv` 生成为 Go 源码，直接调用 mygo `ui`，不含反射与表达式解释；解释器保留给预览、热更新与动态加载的插件。
- **校验与预览**：`dsl.Check` 加 `Schema`、`--gallery`、`mygo-dsl components` 按命名空间分组。
- **明确不提供**：mygo 与 onevra 都没有对应控件的 `stack`、`key-capture`、`pointer-area`、`canvas`，以及 `text-area` 的行号槽、`decorations`、`@viewport`、`@caret`、`@selection`。
- **BREAKING（内部）**：`mygo-dsl` 的无前缀 `button`、`switch`、`tabs`、`number-input` 改为渲染 mygo `ui` 版本（外观与现在不同）。需要保持 onevra 外观的应用，导入 `mygo-dsl-onevra/compat`，它把这四个无前缀标签重新指向 onevra 实现；openDitto 导入该包，模板不用改。

## Capabilities
### New Capabilities
- `dsl-namespaces`: 标签命名空间、解析顺序、保留字、命名空间声明。
- `dsl-extension-api`: `dsl/ext` 的 `Spec` 与注册、`ClaimNamespace`、核心库不依赖 onevra、预览与 `check` 对扩展的可见性。
- `dsl-mygo-components`: mygo `ui` 基础组件的 DSL 映射、属性与事件，以及排除清单。
- `onevra-components`: `mygo-dsl-onevra` 库的组件映射（第一批）、`compat` 包、后续批次清单。
- `dsl-resolver-api`: 公开 `Resolver`、`WithResolver`、`ChangeNotifier`、动态值上的 `v-model` 与 `<list>`、`<image :handle>`、`fs.FS` 加载。
- `dsl-template-components`: `<component>` 声明、使用、插槽、校验、上限；`ScopedResolver`。
- `dsl-component-lookup`: 组件 `id`、`Document.Find`、`Handle` 的读取与修改能力、生命周期与线程约定。
- `dsl-i18n`: 消息目录加载、`t()` 语义、语言选择与回退、检查、预览语言切换。
- `dsl-render-performance`: 免反射求值与缓存、依赖失效规则、模板生成、解释与生成的一致性、性能门槛。
- `dsl-check-gallery`: `dsl.Check`、`Schema`、`--gallery`。

### Modified Capabilities
<!-- opentools/openspec/specs/ 下暂无已归档的 spec，无修改项。 -->

## Impact
- 新增目录：`mygo-dsl-onevra/`（独立 `go.mod`，加入 `go.work`）。
- 修改：`mygo-dsl/internal/schema`、`internal/render`（移除对 onevra 的 import，渲染改走 `ext.Spec`）、`internal/parser`、`dsl/`、`internal/preview`；新增 `mygo-dsl/dsl/ext`。
- 修改：`openDitto/go.mod`（新增对 `mygo-dsl-onevra` 的引用）与 `main.go` 的 import；模板不用改。
- 依赖：`mygo-dsl` 去掉 `github.com/oneo-me/onevra/source`；`mygo-dsl-onevra` 依赖 `mygo-dsl`、`github.com/egoist/mygo`、`github.com/oneo-me/onevra/source`。
- 前置：`extract-gui-dsl` 的 1 到 6 节（已完成）。
- 风险：组件数量大，按批实现并为每个组件配 `ui.Tester` 测试；插槽与 `extract-gui-dsl` 的“不做插槽”非目标冲突，详见 design 决策 6。
