## ADDED Requirements

### Requirement: 默认零权限
插件 SHALL 默认没有文件、网络与系统访问；`db`、`notify`、`window` 默认授予，其余权限 MUST 在清单声明并经用户确认。

#### Scenario: 未声明
- **WHEN** 插件没有声明 `net:api.example.com` 却调用 `net.fetch`
- **THEN** 返回 `permission_denied`，日志提示缺少的权限

### Requirement: 安装确认与撤销
安装时宿主 SHALL 列出所有申请的权限，高风险（`clipboard.watch`、`input.paste`、`shell`）MUST 单独高亮；用户 MAY 随时撤销，撤销后相关 `call` 立即返回 `permission_denied`。

#### Scenario: 撤销生效
- **WHEN** 用户撤销 `fs:D:\docs`
- **THEN** 插件下一次 `fs.read` 返回 `permission_denied`，无需重启插件

#### Scenario: 拒绝安装
- **WHEN** 用户在确认对话框选择取消
- **THEN** 插件不被安装

### Requirement: 数据隔离与配额
每个插件 SHALL 有独立 SQLite 文件与私有目录，并 MUST 有磁盘配额；日志 MUST NOT 记录 `ot.db` 参数与剪贴板内容。

#### Scenario: 超出配额
- **WHEN** 私有目录占用超过配额
- **THEN** 写入返回 `limit_exceeded`

### Requirement: 升级不静默新增权限
插件升级后清单新增了权限，宿主 SHALL 要求用户重新确认；权限不变则 MAY 静默更新。

#### Scenario: 新增权限
- **WHEN** 新版本新增 `net:evil.com`
- **THEN** 更新被挂起，等待用户确认
