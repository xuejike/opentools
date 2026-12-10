## ADDED Requirements
### Requirement: 名字集合校验
库 SHALL 提供 `dsl.Check(fsys, files, opts...)`，在宽松模式下加载并返回全部错误；传入 `WithSchema(Schema{Vars, Actions})` 时，模板中引用的变量与动作必须在集合内，否则报错并给出相近名字提示。

#### Scenario: 拼写错误
- **WHEN** Schema 含变量 `query`，模板写 `{{ qurey }}`
- **THEN** 报错“未知变量 qurey，你是否想写 query”，带行列

#### Scenario: 不传 Schema
- **WHEN** 不传 `WithSchema`
- **THEN** 只做语法、组件、属性、资源路径校验

#### Scenario: 内置名字
- **WHEN** 模板使用 `t`、`len`、`range`、`icon`、`theme.*`
- **THEN** 不要求出现在 Schema 里

### Requirement: 命令行校验
`mygo-dsl check` SHALL 支持 `--lenient`、`--schema 文件.json`、`--strict-ns`，错误以 `文件:行:列: 信息` 输出，有错误时退出码非零。

#### Scenario: CI 校验
- **WHEN** 运行 `mygo-dsl check --lenient --schema s.json ui/*.mgv` 且存在拼写错误
- **THEN** 输出错误并以非零退出码结束

### Requirement: 组件画廊预览
`mygo-dsl-preview --gallery` SHALL 为每个声明的模板内组件渲染一块区域，示例 props 取自 mock 文件的 `components` 段（键为完整名如 `todo:item`，值为 props 对象数组）；缺少示例时 SHALL 用类型零值。`emit` MUST 只记录到状态区，不执行动作。

#### Scenario: 多组 props
- **WHEN** mock 的 `components["todo:item"]` 含两组 props
- **THEN** 画廊中该组件渲染两次，分别使用各组 props

#### Scenario: 无示例
- **WHEN** mock 没有该组件的条目
- **THEN** 渲染一次，string 型 prop 显示 `⟨名字⟩`

#### Scenario: 点击触发 emit
- **WHEN** 在画廊中点击会 `emit('remove', 0)` 的元素
- **THEN** 状态区记录 `todo:item emit remove(0)`，不调用任何宿主动作
