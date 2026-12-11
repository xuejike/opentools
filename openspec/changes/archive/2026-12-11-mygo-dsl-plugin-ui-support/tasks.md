## 1. 扩展 API 与核心迁移（dsl-extension-api）
- [x] 1.1 新增公开包 `mygo-dsl/dsl/ext`：`Spec`、`Prop`、`Model`（含 `v-model:name` 与数组、时间类型）、`Node`（属性、`Model`、`Slot`、`Emit`）、`Define`、`ClaimNamespace`
- [x] 1.2 解析器支持 `v-model:name` 参数写法与带冒号标签 `ns:name`，错误保留行列
- [x] 1.3 渲染器按 `Spec` 调度：表达式求值、`v-model` 回写、`ChangeNotifier`、具名子槽渲染、事件触发
- [x] 1.4 把现有 13 个内置组件（`column row scroll divider text icon image button switch tabs number-input text-input list`）迁到 `Spec`，放入 `internal/mygoui`，`internal/schema` 的手写属性表改为由 `Spec` 生成
- [x] 1.5 现有 `mygo-dsl` 与 `openDitto` 测试全部通过（无前缀 `button switch tabs number-input` 此时仍可暂时保持 onevra 实现，下一节再切开）
- [x] 1.6 `Spec` 驱动的属性与 `v-model` 类型校验、`mygo-dsl components` 清单、预览占位框
- [x] 1.7 单元测试：`Define` 错误（未声明命名空间、重复标签）、带参数 `v-model`、具名子槽

## 2. 拆出 onevra 扩展库（onevra-components）
- [x] 2.1 新建 `mygo-dsl-onevra/`（module `github.com/xuejike/mygo-dsl-onevra`），加入 `go.work`，`init()` 里 `ClaimNamespace("onevra")`
- [x] 2.2 把 `button switch tabs number-input` 的 onevra 渲染迁到扩展库的 `onevra:` 标签
- [x] 2.3 核心库无前缀的这四个标签改为 mygo `ui` 实现；`mygo-dsl/go.mod` 删除 onevra 依赖，`go list -deps` 检查进测试
- [x] 2.4 `compat` 包：导入后无前缀四个标签重指向 onevra；`WithoutGlobals()` 不受影响
- [x] 2.5 openDitto 增加对 `mygo-dsl-onevra` 与 `compat` 的引用与 import，运行其 `go test ./...` 确认外观与测试无回归
- [x] 2.6 预览库对未导入扩展库的 `onevra:` 标签画占位框并提示
- [x] 2.7 解析顺序与保留字（dsl-namespaces）：未声明命名空间、未知命名空间、`ui:` 提示、`WithNamespace` 校验、`Register` 重名与前缀限制，及其单元测试

## 3. mygo 基础组件（dsl-mygo-components）
- [x] 3.1 布局：`grid box scroll-both scroll-horizontal spacer toolbar`，通用属性 `tooltip disabled hidden`
- [x] 3.2 `split`（`vertical`、`percent`、`<first>`、`<second>`、float 型 `v-model`）
- [x] 3.3 表单：`form field fieldset`
- [x] 3.4 文本：`link editable-text rich-text`（`:spans` 字段映射到 `ui.Span`，未知字段报错，渲染期回退纯文本）
- [x] 3.5 输入：`text-area`（`monospace read-only lines wrap placeholder`，对 `gutter decorations` 等给专用报错）、`search-field autocomplete token-field decimal-input date-input time-input calendar color-picker color-well`
- [x] 3.6 选择：`checkbox checkbox-group toggle toggle-group segmented select combobox`
- [x] 3.7 数值：`slider range-slider step-slider stepper rating`
- [x] 3.8 指示：`progress spinner meter badge avatar`
- [x] 3.9 按钮与菜单：`primary-button menu-button popover-menu-button`、`<menu-item>`、`<menu-separator />`、`@select`
- [x] 3.10 浮层：`popover`（`<anchor>`、`<content>`）、`modal`、`alert-dialog`（`:buttons`、`@choose`）
- [x] 3.11 折叠与导航：`accordion accordion-item collapsible breadcrumbs sidebar sidebar-item sidebar-section tree tree-item find-bar`
- [x] 3.12 数据：`table`（`<column-def>`、`<cell>`）、`grid-view`
- [x] 3.13 排除清单与专用错误信息（`native-view web-view video themed overlay *Base` 等，以及 `stack key-capture pointer-area canvas`）
- [x] 3.14 每个新组件一个 `ui.Tester` 渲染测试，预览模式 mock 行为（占位、条件为真）补充
- [x] 3.15 `mygo-dsl components` 与 mygo `api_gen.go` 构造函数对账脚本（列出已映射与已排除，无遗漏）

## 4. onevra 第一批组件（onevra-components）
- [x] 4.1 操作与导航：`button icon-button toggle-button hold-to-confirm menu context-menu tabs breadcrumbs sidebar sidebar-item sidebar-section`
- [x] 4.2 文本输入：`text-box tag-input text rich-text`
- [x] 4.3 选择与数值：`checkbox switch radio select number-input slider rating calendar calendar-picker time-picker color-picker color-view`
- [x] 4.4 反馈与浮层：`dialog alert-dialog popover tooltip toasts badge progress progress-ring spinner skeleton stepper`
- [x] 4.5 布局：`accordion collapsible split scroll-view scroll-edge-bar`
- [x] 4.6 内容：`avatar image image-compare file-icon list grid-view tree tree-item table table-virtualized`
- [x] 4.7 同名属性集合隔离（`onevra:tabs` 不接受 mygo `tabs` 专有属性，并给提示）
- [x] 4.8 第二批组件（`settings honeycomb card-stack carousel floating-button-group avatar-group pixel-grid` 着色器背景、命令面板、图表、关系图、树图、流程图、手势、对话）统一报"后续批次"
- [x] 4.9 每个组件一个 `ui.Tester` 测试，并与 onevra 组件页分类对账（https://oneo-me.github.io/onevra/zh/docs/components）
- [x] 4.10 `mygo-dsl-onevra/README.md`（中文）：安装、命名空间、组件表、`compat`、第二批清单

## 5. 公开 Resolver（dsl-resolver-api）
- [x] 5.1 `render.Resolver` 公开为 `dsl.Resolver`；`ViewModelResolver`、`MockResolver` 作为公开实现
- [x] 5.2 `WithResolver(view, r)` 与 `WithViewModel` 互斥检测
- [x] 5.3 `ChangeNotifier`：`SetField` 后调用 `Changed`，宿主自改状态不触发
- [x] 5.4 Resolver 模式的 `v-model` 帧内临时值与回写
- [x] 5.5 Resolver 模式 `<list>`：`[]any` 源、渲染器持有 `ui.ListState`、`<empty>`、可见项渲染计数测试
- [x] 5.6 `<image :handle>`、`<avatar :handle>` 与 `WithImageHandles`，与 `src` 互斥，未命中占位且去重日志
- [x] 5.7 `zip.Reader` 作为 `fs.FS` 的加载测试与路径越界测试
- [x] 5.8 基准：Resolver 模式帧耗时与 ViewModel 模式比较，不高于 1.2 倍

## 6. 模板内组件（dsl-template-components）
- [x] 6.1 解析 `<component>`、`<slot />`，属性 `name props emits logic`
- [x] 6.2 props 声明解析（类型、默认值、必填）与名字、数量校验
- [x] 6.3 使用处校验：必填、未知 prop、字面量类型、`@事件` 在 `emits`、插槽用法、`v-for` 缺 `:key` 警告、未使用警告
- [x] 6.4 内联展开：props 作为作用域变量，隔离调用者变量，`emit` 编译为使用处动作调用
- [x] 6.5 递归检测与深度、节点数、组件数上限，`WithComponentLimits`
- [x] 6.6 注册表属于 `Document`，两个文档同名组件互不影响
- [x] 6.7 `ScopedResolver` 接口与 `logic` 组件的 mount、props、unmount 调用与路由；未实现时加载报错
- [x] 6.8 单元测试：展开结果、插槽、环、超限、隔离、有状态组件生命周期

## 7. 校验与画廊（dsl-check-gallery）
- [x] 7.1 `dsl.Check`、`Schema`、`WithSchema`，近似名提示
- [x] 7.2 `mygo-dsl check --lenient --schema`
- [x] 7.3 预览 `--gallery`：按组件分块渲染、mock 的 `components` 段、零值回退、`emit` 只记录
- [x] 7.4 `Check` 与画廊的测试

## 8. 按 id 查找组件（dsl-component-lookup）
- [x] 8.1 所有组件接受 `id` 与 `:id`；加载期静态 id 唯一性检查，渲染期动态 id 重复只记录一次
- [x] 8.2 渲染器每帧写入快照：已求值属性、`v-model` 值、`Rect`、`State`；`<component>` 实例内的 id 作用域隔离
- [x] 8.3 `Document.Find`、`Handle.Find`、`Tag`、`Exists`、`Prop`、`Value`、`Rect`、`State`
- [x] 8.4 覆盖层：`SetProp`、`ClearProp`，按 `Spec` 校验名字与类型，每帧在属性求值之后应用；消失后保留一帧再回收
- [x] 8.5 `SetValue` 走与用户输入相同的回写路径（ViewModel 字段或 `SetField` 加 `Changed`）
- [x] 8.6 `Focus`、`ScrollIntoView`：渲染器按 id 自动持有 `ui.Handle` 与滚动请求
- [x] 8.7 主线程检查与 `ErrWrongThread`
- [x] 8.8 `ext.Node.ID()` 与可选 `Spec.Inspect`
- [x] 8.9 预览中的 `Find`，覆盖只作用于预览内存
- [x] 8.10 `ui.Tester` 测试：读取、覆盖、取消覆盖、`v-if` 抖动、`v-for` 动态 id、组件内部 id、类型错误、焦点与滚动、错误线程
## 9. 多语言（dsl-i18n）
- [x] 9.1 `WithLocales(dir, source)` 与 `WithCatalog`：用 `i18n.NewCatalog` 读取子目录，目录归 `Document` 所有，不调用 `i18n.Register`；zip 作为 `fs.FS` 的测试
- [x] 9.2 `t()` 改为目录优先：位置参数到占位符的映射（`placeholders` 顺序再消息顺序）、类型转换、语言取 `ui.Context.Locale()`、无参数缓存；`Host.Translate` 作为回退
- [x] 9.3 回退与缺失：CLDR 父级、源语言、显示键并去重记录
- [x] 9.4 模板内组件的 `t` 使用所在文档目录
- [x] 9.5 `mygo-dsl check --locales --source` 与 `dsl.Check` 的目录检查：沿用 `mygo i18n check` 的错误与警告规则
- [x] 9.6 模板侧键与参数检查：键存在、参数个数、字面量类型、相近键提示、动态键警告
- [x] 9.7 预览：`--locales`、`--lang`、`Ctrl+L` 循环、`en-XA` 与 `ar-XB`（只作用于预览，不改系统语言）
- [x] 9.8 与 mygo 官方行为对账的测试：同一消息目录下，`t()` 输出与 `Catalog.Format` 一致，复数与数字日期格式随语言变化
- [x] 9.9 openDitto 现有 `i18n` 包与模板的衔接评估：保持 `Host.Translate` 可用，不强制迁移到消息目录
## 10. 渲染性能（dsl-render-performance）
- [x] 10.1 先剖析：用 `pprof` 跑面板与设置页"快捷键"tab 基准，记录热点与每帧分配次数，写入 `baseline.md` 的补充小节，作为后续每项改动的对照
- [x] 10.2 表达式编译为带类型闭包与 `Value` 小结构，整数与浮点分开，常量折叠保留
- [x] 10.3 字段类型化指针读写，标量变更直接比较，非标量才用 `DeepEqual`
- [x] 10.4 方法调用器：常见签名预生成直接调用，未命中退到反射并在加载日志提示
- [x] 10.5 依赖分析与失效缓存：字段、循环变量、常量；含函数调用的不缓存；`WithPure`；`WithoutCache`
- [x] 10.6 帧内记忆化：同名同参函数一帧只调一次
- [x] 10.7 调用参数缓冲改用定长栈，去掉每次调用的切片分配
- [x] 10.8 Resolver 的可选 `Slots`/`SlotReader` 与加载期名字预解析
- [x] 10.9 缓存开启与关闭的输出一致性测试，`-race` 测试
- [x] 10.10 基准：每项优化前后对比，无收益的改动不保留；达到 `baseline.md` 面板阈值与"快捷键"tab 1.2 倍
- [x] 10.11 `mygo-dsl gen`：用 `go/packages` 读取 ViewModel 类型，生成 `*_mgv_gen.go`，表达式按 Go 类型检查并映射回 `.mgv` 行列
- [x] 10.12 `ext.Spec.Emit`：mygo 核心组件全部提供代码生成；`--fallback` 把无 `Emit` 的子树交给解释器
- [x] 10.13 `dsl/rt`：生成代码调用的运行时小函数（`Enter(id)`、`T`、快捷键、`On<字段>Changed` 帧末比较），`dsl.RegisterCompiled` 与 `WithInterpreter`
- [x] 10.14 模板内组件、`id` 查找、`t()` 在生成代码中的支持
- [x] 10.15 `mygo-dsl gen --check` 加入 CI；生成代码不含 `reflect` 的检查
- [x] 10.16 解释器与生成代码的多帧一致性测试（面板、设置页、每个核心组件）
- [x] 10.17 openDitto 接入生成代码并通过全部 `ui.Tester` 测试与 `perf_test.go`；预览与热更新继续走解释器
- [x] 10.18 README 补充：缓存规则与 `WithPure` 的使用边界、`gen` 的用法、解释器与生成的选择
## 11. 文档与对齐
- [x] 11.1 更新 `mygo-dsl/README.md`：两库划分、命名空间表、mygo 组件表、排除清单、Resolver 用法、模板内组件
- [x] 11.2 更新 `opentools/docs/05-plugin-ui.md` 的"宿主原语"与"对 mygo-dsl 的需求"两节：`stack key-capture pointer-area canvas` 与 `text-area` 装饰类能力不由 mygo-dsl 提供；onevra 组件写 `onevra:` 前缀，宿主需导入 `mygo-dsl-onevra`
- [x] 11.3 运行 `mygo-dsl`、`mygo-dsl-onevra`、`openDitto` 的 `go test ./...` 与 `perf_test.go`，确认无回归
