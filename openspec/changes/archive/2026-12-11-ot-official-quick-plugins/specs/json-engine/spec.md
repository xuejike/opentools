## ADDED Requirements

### Requirement: 保留原始数字文本
格式化与压缩 SHALL 按原始文本输出数字。

#### Scenario: 数字不变
- **WHEN** 输入含 `1.0`、`1E+2`、`-0`
- **THEN** 输出中保持相同写法

### Requirement: 格式化选项
格式化 SHALL 支持缩进（2 空格、4 空格、Tab）、紧凑短数组、排序键、非 ASCII 转义与还原；空对象与空数组 MUST 始终单行。

#### Scenario: 排序键
- **WHEN** 开启排序键，输入 `{"b":1,"a":2}`
- **THEN** 输出键顺序为 `a`、`b`，数组元素顺序不变

### Requirement: 严格与宽松校验
默认严格模式（RFC 8259）；宽松模式 SHALL 接受注释、尾逗号、单引号、无引号键、`+1`、`.5`、`NaN/Infinity`，输出 MUST 是标准 JSON 并列出已修复的处数。

#### Scenario: 尾逗号
- **WHEN** 宽松模式输入 `{"a":1,}`
- **THEN** 输出 `{"a":1}`，提示已修复 1 处

#### Scenario: 错误位置
- **WHEN** 严格模式输入缺少逗号的文本
- **THEN** 错误包含行、列、字节偏移、期望内容与上下文脱字符

### Requirement: 限制
引擎 SHALL 拒绝超过 8 MB 的输入与嵌套深度超过 1000 的输入。

#### Scenario: 过深
- **WHEN** 输入嵌套 2000 层数组
- **THEN** 报“嵌套过深”

### Requirement: 转义与反转义
引擎 SHALL 支持把文本转义为 JSON 字符串字面量，以及把字面量还原。

#### Scenario: 转义
- **WHEN** 对 `{"a":1}` 执行转义
- **THEN** 输出 `"{\"a\":1}"`
