## ADDED Requirements

### Requirement: 声明与触发器
`plugin.json` 的 `sync` SHALL 声明参与同步的表、主键与策略（目前只有 `lww`）、`kv` 与 `localOnlyPrefix`；宿主 MUST 在这些表上安装触发器，把变更写入 `_ot_outbox`；应用远端变更时 MUST 临时关闭触发器。

#### Scenario: 无回声
- **WHEN** 应用一批远端变更
- **THEN** 这些变更不会再次进入 `_ot_outbox`

#### Scenario: 本机专用键
- **WHEN** `kv` 键以 `local:` 开头
- **THEN** 不参与同步

### Requirement: 表要求校验
`otp check` SHALL 要求参与同步的表使用 `id TEXT PRIMARY KEY`，不使用 `AUTOINCREMENT` 与 `rowid`，外键引用也使用这些 `id`。

#### Scenario: 自增主键
- **WHEN** 声明同步的表主键为 `INTEGER PRIMARY KEY AUTOINCREMENT`
- **THEN** `otp check` 报错并提示改用 `ot.app.newId()`

### Requirement: 事件与状态
宿主 SHALL 向声明了 `sync` 的插件投递 `sync.applied`（`{tables,count}`），并提供只读 `ot.sync.status()`；插件 MUST NOT 能读写远端或接触口令与凭据。

#### Scenario: 刷新
- **WHEN** 远端变更写入本地
- **THEN** 插件收到 `sync.applied` 并刷新界面状态

### Requirement: 逐插件开关
插件数据同步 SHALL 默认关闭，用户 MUST 在“同步 → 插件数据”逐个开启；关闭后保留本地数据且不再上传；授权 MUST NOT 随同步传播。

#### Scenario: 关闭
- **WHEN** 用户关闭某插件的数据同步
- **THEN** 本地数据保留，新变更不再上传

### Requirement: schema 版本
带有更高 `PRAGMA user_version` 的远端记录 SHALL 先放入 `_ot_pending`，待本机插件升级后应用；低版本记录向后兼容应用。

#### Scenario: 插件较旧
- **WHEN** 收到含本地未知列的记录
- **THEN** 记录暂存，不丢失也不报错
