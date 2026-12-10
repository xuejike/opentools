## ADDED Requirements

### Requirement: 录制与导出
控制台 SHALL 支持开始/停止录制，并把会话导出为场景文件；导出的文件 MUST 能被 `otp test` 回放。

#### Scenario: 导出并回放
- **WHEN** 录制一次“输入关键字、点击删除”并导出
- **THEN** `otp test` 回放该场景通过

### Requirement: 不稳定字段处理
导出 SHALL 用固定时钟替换时间戳并提示作者核对期望。

#### Scenario: 时间戳
- **WHEN** 录制期间状态含当前时间
- **THEN** 导出的场景使用固定时钟，并在文件注释里提示核对
