## ADDED Requirements
### Requirement: 免反射的求值路径
渲染器 SHALL 在加载期把表达式编译为带类型的求值函数，把标量字段绑定为类型化指针，并为 ViewModel 方法按签名预生成直接调用器。稳态帧中，命中这些路径的字段读取、方法调用与标量变更比较 MUST NOT 使用 `reflect` 与装箱分配。

#### Scenario: 常见签名直接调用
- **WHEN** ViewModel 方法签名为 `func(int) string`
- **THEN** 渲染期通过预生成的调用器调用，不经 `reflect.Value.Call`

#### Scenario: 未覆盖的签名
- **WHEN** 方法签名不在预生成列表内
- **THEN** 退回反射调用，行为不变，并在加载日志提示该方法走反射路径

#### Scenario: 标量变更比较
- **WHEN** `v-model` 绑定的 `int` 字段在帧间未变化
- **THEN** 变更检查只做整数比较，不调用 `reflect.DeepEqual`

### Requirement: 依赖失效缓存
只引用字段、循环变量与常量的表达式 SHALL 缓存其结果与依赖值快照；依赖值全部未变时 MUST 复用上一帧结果，任一依赖变化时 MUST 重新求值。含函数调用的表达式默认 MUST NOT 缓存。

#### Scenario: 依赖未变
- **WHEN** `:background="selected == i ? theme.accent : transparent"` 在连续两帧中 `selected` 与 `i` 不变
- **THEN** 第二帧不重新求值

#### Scenario: 依赖变化
- **WHEN** `selected` 在两帧之间改变
- **THEN** 第二帧重新求值，界面反映新值

#### Scenario: 含函数调用
- **WHEN** 表达式含 `preview(i)`
- **THEN** 每帧都调用该函数

#### Scenario: 显式声明为纯函数
- **WHEN** 宿主用 `WithPure("preview")` 声明，且其参数不变
- **THEN** 复用上一帧结果

### Requirement: 帧内记忆化
同一帧内同名同参的函数调用 SHALL 只执行一次，帧开始时清空记忆。

#### Scenario: 同一行多处引用
- **WHEN** 一行里三处引用 `preview(i)`，参数相同
- **THEN** 该函数在这一帧只被调用一次

#### Scenario: 下一帧
- **WHEN** 进入下一帧
- **THEN** 记忆被清空，函数再次被调用

### Requirement: 缓存可关闭且结果一致
`WithoutCache()` SHALL 关闭依赖失效缓存与帧内记忆化。开启与关闭缓存时，同一模板与同一状态序列 MUST 产生相同的界面。

#### Scenario: 对比测试
- **WHEN** 对同一模板施加同一组状态变化，分别用开启与关闭缓存的文档渲染多帧
- **THEN** 每一帧的输出一致

### Requirement: Resolver 槽位
Resolver MAY 实现 `Slots(names []string) SlotReader`，使渲染器在加载期把名字预解析为槽位索引；未实现时 SHALL 退回按名字查找。

#### Scenario: 预解析
- **WHEN** Resolver 实现 `Slots`
- **THEN** 渲染期按槽位索引读取，不做字符串查找

#### Scenario: 未实现
- **WHEN** Resolver 不实现 `Slots`
- **THEN** 渲染器按名字调用 `GetVar`，行为不变

### Requirement: 模板生成
`mygo-dsl gen` SHALL 读取 `.mgv` 与 ViewModel 的 Go 类型，生成直接调用 mygo `ui` 的 Go 源文件（`*_mgv_gen.go`）。生成代码 MUST NOT 使用 `reflect`，MUST NOT 含表达式解释。表达式按 Go 类型检查，错误 SHALL 指向 `.mgv` 的行列。

#### Scenario: 生成并使用
- **WHEN** 运行 `mygo-dsl gen -vm panel=PanelVM ./ui`
- **THEN** 生成 `panel_mgv_gen.go`，其 `init()` 调用 `dsl.RegisterCompiled("panel", …)`，`Document.Render` 使用它

#### Scenario: 类型错误
- **WHEN** 模板写 `{{ preview(i) }}` 而 `Preview` 方法要求 `string` 参数
- **THEN** `gen` 报类型错误，指向 `.mgv` 的该行列

#### Scenario: 不含反射
- **WHEN** 检查生成文件的 import
- **THEN** 不含 `reflect`

#### Scenario: 生成文件漂移
- **WHEN** 模板改了但没重新生成，运行 `mygo-dsl gen --check`
- **THEN** 报告不一致并以非零退出码结束

### Requirement: 生成代码的组件覆盖
`ext.Spec` MAY 提供 `Emit` 回调描述该组件的 Go 代码生成。mygo 核心组件 SHALL 全部提供 `Emit`。没有 `Emit` 的组件在 `gen` 时 MUST 报错；传 `--fallback` 时 SHALL 把该子树在生成函数里交给解释器渲染。

#### Scenario: 无 Emit 的组件
- **WHEN** 模板含宿主自己的 `<recorder />` 且未传 `--fallback`
- **THEN** `gen` 报错，说明该组件没有生成支持

#### Scenario: 回退到解释器
- **WHEN** 传 `--fallback`
- **THEN** 该子树由解释器渲染，其余部分仍由生成代码渲染

### Requirement: 解释器与生成代码一致
同一模板、同一状态序列下，解释器（含缓存）与生成代码 MUST 产生相同的界面，包括 `v-if`、`v-for`、`v-model`、`On<字段>Changed`、`t()`、`id` 查找与快捷键。

#### Scenario: 多帧对比
- **WHEN** 对面板模板与设置页模板各施加同一组输入与状态变化，用 `ui.Tester` 分别渲染两种实现
- **THEN** 每一帧的场景输出一致

### Requirement: 解释器保留
解释器 SHALL 保留用于预览、热更新、`Check`、Resolver 模式与动态加载的插件。`WithInterpreter()` MUST 强制使用解释器，即使已注册生成函数。

#### Scenario: 热更新
- **WHEN** 预览读取磁盘上的 `.mgv`
- **THEN** 使用解释器，不使用已提交的生成代码

#### Scenario: 插件模板
- **WHEN** 从 zip 包加载插件的 `.mgv`
- **THEN** 使用解释器与缓存，不要求生成

### Requirement: 性能门槛
实现 SHALL 满足 `extract-gui-dsl/baseline.md` 的面板阈值（每键耗时不高于基线 1.2 倍），解释器加缓存与生成代码各自达标；设置页“快捷键”tab 的 DSL 与手写比值 MUST 降到 1.2 倍以内。

#### Scenario: 面板基准
- **WHEN** 运行 `perf_test.go` 的四个面板场景
- **THEN** 每键耗时不高于对应阈值

#### Scenario: 快捷键 tab
- **WHEN** 运行 `settings_perf_test.go`
- **THEN** “快捷键”tab 的 DSL 每帧耗时不高于手写的 1.2 倍

#### Scenario: 稳态零分配
- **WHEN** 状态不变，渲染生成代码多帧
- **THEN** 由 DSL 引入的分配为 0
