## ADDED Requirements

### Requirement: 命名规则向量
`sdk/spec/naming.json` SHALL 列出“源名称到状态键、动作名”的输入输出向量；各语言生成器与 mygo-dsl MUST 在向量上 100% 通过。

#### Scenario: 向量通过
- **WHEN** 运行 `otp sdk-conformance`
- **THEN** Go 生成器对每条命名向量的输出与期望一致，否则命令失败

### Requirement: 变更跟踪规范
规范 SHALL 定义“一个动作内改多个字段，只发出一次补丁”，以及 `v-model` 回写不产生回声。

#### Scenario: 合并补丁
- **WHEN** 一个动作内修改三个字段
- **THEN** 宿主只收到一次 `state_set`，包含三个键

#### Scenario: 无回声
- **WHEN** 用户修改 `v-model` 绑定的字段，SDK 把值写入对应字段
- **THEN** 不会因此再发出相同字段的补丁

### Requirement: 一致性套件
`sdk/spec` SHALL 提供事件序列到补丁序列的测试集；任何语言 SDK 通过后才能标注“兼容”。

#### Scenario: 事件序列
- **WHEN** 向 SDK 输入套件中的事件序列
- **THEN** SDK 发出的补丁序列与套件期望完全一致
