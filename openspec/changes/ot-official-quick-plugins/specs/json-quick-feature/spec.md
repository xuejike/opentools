## ADDED Requirements

### Requirement: 命中与结果项
输入以 `{` 或 `[` 开头的文本 SHALL 命中快速处理；有效时返回“格式化并复制”“压缩并复制”“在 JSON 工具中打开”；无效时返回错误位置提示。

#### Scenario: 有效 JSON
- **WHEN** 用户输入 `{"name":"openTools"}`
- **THEN** 结果含“格式化并复制”与“压缩并复制”，描述显示预览与统计

#### Scenario: 无效 JSON
- **WHEN** 输入 `{"a":}`
- **THEN** 结果项显示“JSON 无效：第 1 行第 6 列”

### Requirement: 不像 JSON
错误出现在前 3 个字符内且无 `{`、`[` 结构时，插件 SHALL 返回空结果。

#### Scenario: 普通文本
- **WHEN** 输入 `hello`
- **THEN** 返回空结果

### Requirement: 可修复时提供修复版
输入无效但可自动修复时，SHALL 额外提供“复制修复后的版本”。

#### Scenario: 单引号
- **WHEN** 输入 `{'a':1}`
- **THEN** 出现“复制修复后的版本”，复制内容为 `{"a":1}` 的格式化文本
