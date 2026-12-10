## ADDED Requirements

### Requirement: 时间线
时间线 SHALL 按时间展示每次 ABI 调用与事件：类型、方法名、参数/结果摘要、耗时、返回码；MUST 可过滤、搜索并展开 JSON。

#### Scenario: 找慢调用
- **WHEN** 按耗时降序排序
- **THEN** 最慢的调用排在最前并显示耗时

### Requirement: 状态树
状态树 SHALL 实时显示 `dsl` 插件的状态；编辑某个值 MUST 等价于修改 `v-model`，投递 `change` 事件；最近一次补丁变化的键 MUST 高亮。

#### Scenario: 编辑
- **WHEN** 在状态树把 `query` 改为 `abc`
- **THEN** 界面更新，插件收到 `change` 事件

### Requirement: 模拟器
模拟器 SHALL 提供 `otp emit` 支持的全部触发类型的表单。

#### Scenario: 剪贴板变化
- **WHEN** 选择“剪贴板变化”，填入文本与来源应用并勾选“保密”
- **THEN** 后台插件按真实规则处理（保密内容不投递）

### Requirement: 权限与资源
权限面板 SHALL 逐项开关声明的权限，并对“声明未使用/使用未声明”标红；资源面板 SHALL 显示内存当前与峰值、调用次数、最长与 P95 耗时、SQLite 大小。

#### Scenario: 测试拒绝路径
- **WHEN** 在权限面板关闭 `net:wttr.in`
- **THEN** 插件下一次联网返回 `permission_denied`

### Requirement: 数据库与日志
数据库面板 SHALL 只读浏览插件 SQLite 并允许执行只读 SQL；日志面板 SHALL 按级别过滤，并对 trap、超时、限额违规给出明确说明。

#### Scenario: 写语句
- **WHEN** 在数据库面板执行 `DELETE FROM clip`
- **THEN** 被拒绝并提示只读
