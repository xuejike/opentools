## ADDED Requirements

### Requirement: 生成产物
`otp gen` SHALL 从 ViewModel 结构体生成 `ui/state.schema.json`、`ui/mock.json` 骨架与处理器骨架，并更新 `plugin.json` 的 `ui.state` 与 `ui.actions`。

#### Scenario: 生成 schema
- **WHEN** ViewModel 有字段 `Query string` 与 `Items []Item`、方法 `Remove(i int)`
- **THEN** schema 含键 `query`、`items` 与动作 `remove(i:int)`

### Requirement: 拒绝不支持的形态
`otp gen` MUST 拒绝带参且有返回值的方法与不可序列化字段，并给出统一的错误码与文案。

#### Scenario: 有返回值的方法
- **WHEN** ViewModel 方法 `Format(s string) string`
- **THEN** 生成失败，提示“派生值请写入状态字段”

#### Scenario: 不可序列化字段
- **WHEN** ViewModel 含 `chan int` 字段
- **THEN** 生成失败并指出字段名

### Requirement: 契约校验
`otp check` SHALL 用 `state.schema.json` 校验 `.mgv` 中引用的变量、`v-for` 集合、动作名与参数个数。

#### Scenario: 拼错动作名
- **WHEN** 模板写 `@click="remvoe(i)"`
- **THEN** 报错并提示相近名字 `remove`
