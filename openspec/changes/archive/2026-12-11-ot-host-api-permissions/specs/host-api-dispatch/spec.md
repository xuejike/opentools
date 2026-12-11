## ADDED Requirements

### Requirement: 统一入口与方法表
所有 `call` SHALL 经过同一分发器；每个方法 MUST 在方法表中登记同步/异步、所需权限与参数 Schema。

#### Scenario: 参数不合法
- **WHEN** 插件调用 `db.get` 且缺少 `k`
- **THEN** 返回 `{ok:false,error:{code:"invalid_argument"}}`，不执行任何数据库操作

#### Scenario: 未知方法
- **WHEN** 插件调用方法表中没有的方法
- **THEN** 返回 `unsupported`

### Requirement: 同步与异步
同步方法 SHALL 在调用内返回结果；异步方法 MUST 立即返回 handle，并在完成后投递 `done` 事件。

#### Scenario: 异步文件读取
- **WHEN** 插件调用 `fs.read`
- **THEN** 立即得到 handle，读取完成后收到 `done`

### Requirement: 限流与超时
分发器 SHALL 对每个插件限制 `call` 频率为每秒 1000 次；异步方法 MUST 有各自的超时。

#### Scenario: 网络超时
- **WHEN** `net.fetch` 的 `timeoutMs` 到期仍未响应
- **THEN** 完成事件携带 `timeout` 错误
