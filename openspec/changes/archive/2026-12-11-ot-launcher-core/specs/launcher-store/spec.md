## ADDED Requirements

### Requirement: SQLite 存储
宿主 SHALL 使用单个 SQLite 文件保存设置、应用索引与使用频次，并用 `PRAGMA user_version` 管理迁移。

#### Scenario: 升级迁移
- **WHEN** 新版本启动，数据库 `user_version` 低于当前版本
- **THEN** 按顺序执行迁移并更新版本，失败时保留原文件并报告错误

### Requirement: 设置表带同步预留字段
设置表 SHALL 为每条记录保存修改时间与修改设备 ID；宿主 MUST 在首次运行时生成并保存稳定的设备 ID。

#### Scenario: 修改设置
- **WHEN** 用户修改某项设置
- **THEN** 该行的修改时间与设备 ID 被更新

#### Scenario: 设备 ID 稳定
- **WHEN** 应用重启
- **THEN** 设备 ID 与上次相同
