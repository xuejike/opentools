## ADDED Requirements

### Requirement: ot.db
`ot.db` SHALL 提供 `get/put/del/list`（KV）、`exec`、`query`、`tx`。每个插件 MUST 使用独立 SQLite 文件。`ATTACH`、`load_extension` 与路径相关 `PRAGMA` MUST 被拒绝。

#### Scenario: 事务回滚
- **WHEN** `tx` 的三条语句中第二条失败
- **THEN** 三条语句均不生效，返回错误

#### Scenario: 插件之间隔离
- **WHEN** 插件 A 写入表 `t`，插件 B 查询表 `t`
- **THEN** B 查不到 A 的数据

#### Scenario: ATTACH
- **WHEN** 插件执行 `ATTACH DATABASE 'x.db' AS x`
- **THEN** 返回 `permission_denied` 或 `invalid_argument`

#### Scenario: 返回上限
- **WHEN** 查询结果超过 4 MB
- **THEN** 返回 `limit_exceeded`

### Requirement: ot.fs
`ot.fs` SHALL 只允许访问用户授权的目录与插件私有数据目录。`ot.fs.data(name)` MUST 返回私有目录下的路径且无需授权。

#### Scenario: 越界访问
- **WHEN** 授权目录为 `D:\docs`，插件读取 `D:\docs\..\secret.txt`
- **THEN** 规范化后越界，返回 `permission_denied`

### Requirement: ot.net
`ot.net.fetch` SHALL 只允许清单 `net:<host>` 列出的域名，并 MUST 在跟随重定向时再次检查目标域名；响应体上限 16 MB。

#### Scenario: 重定向到未授权域名
- **WHEN** 允许 `a.com`，`a.com` 重定向到 `b.com`
- **THEN** 请求被终止并返回 `permission_denied`

### Requirement: ot.system 与 ot.app
`ot.system` SHALL 提供 `open`、`notify`、`paste`；`ot.app` SHALL 提供 `version`、`locale`、`theme`、`has`、`newId`、`foreground`。`newId` MUST 返回 ULID。

#### Scenario: 生成 id
- **WHEN** 插件连续调用两次 `ot.app.newId()`
- **THEN** 得到两个不同的、按时间可排序的 ULID

#### Scenario: 无权限 paste
- **WHEN** 插件未声明 `input.paste` 却调用 `ot.system.paste`
- **THEN** 返回 `permission_denied`

### Requirement: ot.window 与 ot.state
`ot.window` SHALL 提供 `hide`、`setHeight`、`setSubInput`、`show`；`ot.state` SHALL 提供 `set` 与 `get`。`setHeight` MUST 受上限约束。

#### Scenario: 高度上限
- **WHEN** 插件调用 `setHeight(99999)`
- **THEN** 面板高度被限制为上限值
