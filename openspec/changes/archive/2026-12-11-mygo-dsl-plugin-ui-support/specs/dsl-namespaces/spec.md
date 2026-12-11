## ADDED Requirements
### Requirement: 标签命名空间解析
解析器 SHALL 按标签前缀确定组件来源：无冒号的标签只在核心库（mygo 基础组件）与 `dsl.Register` 的全局 Go 组件中查找；已声明扩展命名空间的前缀（如 `onevra:`）只在该命名空间的表中查找；其他 `ns:` 前缀只在当前 `Load` 的模板内组件表中查找。

#### Scenario: 无前缀标签
- **WHEN** 模板写 `<column>`
- **THEN** 解析为 mygo 基础组件 `column`

#### Scenario: 扩展命名空间
- **WHEN** 已导入 `mygo-dsl-onevra`，模板写 `<onevra:select v-model="city" :options="cities" />`
- **THEN** 解析为 onevra 的 Select 组件

#### Scenario: 未导入扩展库
- **WHEN** 未导入 `mygo-dsl-onevra`，模板写 `<onevra:select />`
- **THEN** 加载报错“命名空间 onevra 未声明，请导入 github.com/xuejike/mygo-dsl-onevra”

#### Scenario: 未知命名空间
- **WHEN** 模板写 `<other:item />` 且当前文档命名空间为 `todo`
- **THEN** 加载报错“命名空间 other 不属于当前文档”，带文件、行、列

#### Scenario: 前缀下组件不存在
- **WHEN** 模板写 `<onevra:nothing />`
- **THEN** 加载报错并列出该命名空间下可用组件，近似名给提示

### Requirement: 命名空间声明与保留
扩展库 SHALL 通过 `ext.ClaimNamespace(ns)` 声明命名空间，重复声明 MUST 报错。模板内组件的命名空间 SHALL 匹配 `^[a-z][a-z0-9]{1,15}$`，且 MUST NOT 取 `ui`、`onevra`、`ot`、`mgv`、`host`、`official`、`plugin`、`app` 或任何已被声明的命名空间。

#### Scenario: 使用保留字
- **WHEN** `WithNamespace("onevra")`
- **THEN** `Load` 返回错误，说明该名字被保留

#### Scenario: 重复声明
- **WHEN** 两个库先后 `ClaimNamespace("fancy")`
- **THEN** 第二次返回错误

#### Scenario: 写 ui 前缀
- **WHEN** 模板写 `<ui:column>`
- **THEN** 报错“无前缀即 mygo 基础组件，请去掉 ui:”

### Requirement: 全局自定义组件的命名限制
`dsl.Register` 注册的 Go 组件 MUST 保持无前缀，且 SHALL NOT 与核心库组件重名；名字带已声明或保留的命名空间前缀时 MUST 报错。

#### Scenario: 注册冲突
- **WHEN** `dsl.Register(&X{}, dsl.As("onevra:x"))`
- **THEN** 注册失败，信息说明命名空间被保留

#### Scenario: 与核心组件重名
- **WHEN** 注册名为 `button` 的 Go 组件
- **THEN** 注册失败，信息指出与 mygo 基础组件重名
