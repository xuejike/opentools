## ADDED Requirements

### Requirement: 常驻与事件驱动
声明了 `background.events` 的插件 SHALL 不参与空闲卸载；宿主 MUST 以事件驱动投递，没有事件时不调度该实例。

#### Scenario: 空闲
- **WHEN** 后台插件长时间没有事件
- **THEN** 实例保持加载，CPU 占用为 0

### Requirement: 内存上限与超限终止
后台插件内存上限 SHALL 为 32 MB，超出时宿主 MUST 终止实例并提示用户。

#### Scenario: 超限
- **WHEN** 后台插件内存增长超过 32 MB
- **THEN** 实例被终止，并显示通知

### Requirement: 崩溃重启
后台实例崩溃后宿主 SHALL 按指数退避重启，最多 3 次，之后停用并通知用户。

#### Scenario: 连续崩溃
- **WHEN** 实例连续崩溃 4 次
- **THEN** 前 3 次依次延迟重启，第 4 次后插件被停用并通知

### Requirement: 事件风暴保护
单插件的事件队列 SHALL 有上限，超出时 MUST 合并相邻的同类事件并记录日志。

#### Scenario: 每秒上千次剪贴板变化
- **WHEN** 宿主在 1 s 内产生 1000 次 `clipboard.change`
- **THEN** 插件内存与宿主内存稳定，无事件丢失到不可恢复的程度（合并后仍投递最新状态）
