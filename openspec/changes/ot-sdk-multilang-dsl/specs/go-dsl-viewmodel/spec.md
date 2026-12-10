## ADDED Requirements

### Requirement: 自动状态差异
动作处理器返回后，SDK SHALL 比较 ViewModel 字段快照与上次已提交值，并只把变化的键合并成一次 `state_set`。

#### Scenario: 一次动作改多处
- **WHEN** 一个动作内修改了三个字段
- **THEN** 宿主只收到一次补丁，含这三个键

#### Scenario: 无变化
- **WHEN** 动作没有改变任何字段
- **THEN** 不发出补丁

### Requirement: 计算属性
导出的只读派生字段 SHALL 在每个处理器后重算，并参与差异。

#### Scenario: 派生
- **WHEN** `Items` 变化，计算属性 `Count` 依赖它
- **THEN** 补丁同时含 `items` 与 `count`

### Requirement: 变更钩子与手动模式
SDK SHALL 在 `v-model` 的 `change` 事件到达时调用 `On<字段>Changed`；`manual` 标记的字段 MUST 只在 `Touch`/`Flush` 时参与差异。

#### Scenario: manual 大数组
- **WHEN** 字段 `Rows` 标为 `manual`，处理器修改后调用 `Touch("Rows")`
- **THEN** 补丁在下一次提交时包含 `rows`；不调用则不包含

### Requirement: 拒绝不支持的形态
有参且有返回值的方法与不可序列化字段 SHALL 在 `otp gen` 阶段被拒绝，错误码与文案与其他语言一致。

#### Scenario: 一致错误
- **WHEN** 同一违规写法分别出现在 Go、Rust、TS
- **THEN** 三者报告相同的错误码与文案
