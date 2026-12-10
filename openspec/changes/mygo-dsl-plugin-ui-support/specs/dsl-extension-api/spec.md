## ADDED Requirements
### Requirement: 核心库不依赖 onevra
`mygo-dsl` 的 `go.mod` MUST NOT 依赖 `github.com/oneo-me/onevra/source`；渲染器与内置组件 MUST NOT import onevra 的任何包。

#### Scenario: 依赖检查
- **WHEN** 在 `mygo-dsl` 运行 `go list -deps ./...`
- **THEN** 输出中不含 `oneo-me/onevra`

### Requirement: 声明式组件注册
库 SHALL 提供公开包 `dsl/ext`，用 `Spec`（标签、属性表、可选 `Model`、事件列表、具名子槽、渲染函数）和 `Define(ns, spec)` 注册组件。核心库的 mygo 基础组件 MUST 通过同一接口注册，`ns` 为空表示无前缀。

#### Scenario: 注册扩展组件
- **WHEN** 扩展库 `ClaimNamespace("onevra")` 后 `Define("onevra", Spec{Tag:"badge", …})`
- **THEN** 模板可写 `<onevra:badge>`，属性按 Spec 校验

#### Scenario: 未声明命名空间
- **WHEN** 对未声明的命名空间调用 `Define`
- **THEN** 返回错误

#### Scenario: 标签重复
- **WHEN** 同一命名空间下两次 `Define` 同名标签
- **THEN** 第二次返回错误

### Requirement: Spec 驱动校验与工具
属性校验、`v-model` 类型校验、`mygo-dsl components` 清单、预览占位框、画廊 SHALL 全部读取 `Spec`，不为单个组件写额外代码。

#### Scenario: 属性类型校验
- **WHEN** Spec 声明属性 `max` 为 int，模板写 `max="abc"`
- **THEN** 加载报错，带行列

#### Scenario: 清单输出
- **WHEN** 运行 `mygo-dsl components`
- **THEN** 按命名空间分组列出标签、属性、事件、`v-model` 类型

### Requirement: v-model 带参数与数组值
`Spec.Model` SHALL 支持无名称（`v-model`）与带名称（`v-model:low`）两种写法，值类型至少含 string、int、float、bool、`[]string`、时间。

#### Scenario: 区间滑块
- **WHEN** `<range-slider v-model:low="a" v-model:high="b" min="0" max="100" />`
- **THEN** 拖动后 `a`、`b` 各自更新

#### Scenario: 类型不符
- **WHEN** `v-model` 绑定的变量类型与 Spec 不符
- **THEN** 加载期报错（ViewModel 模式）或渲染期记录一次错误（Resolver 模式）

### Requirement: 预览中的扩展组件
预览 SHALL 渲染已导入扩展库的组件；遇到未声明命名空间的标签 MUST 画占位框并提示需要导入的库。

#### Scenario: 导入后预览
- **WHEN** 预览入口导入了 `mygo-dsl-onevra`
- **THEN** `<onevra:badge text="新">` 真实渲染

#### Scenario: 未导入
- **WHEN** 通用预览命令遇到 `<onevra:badge>`
- **THEN** 显示占位框，状态区提示“未导入 mygo-dsl-onevra”
