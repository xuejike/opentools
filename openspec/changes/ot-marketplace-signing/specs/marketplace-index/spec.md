## ADDED Requirements

### Requirement: 索引结构
索引仓库 SHALL 含 `index.json`、`plugins/<id>/plugin.json`、`publisher.json`、`versions/*.json` 与 `schema/`。

#### Scenario: Schema 校验
- **WHEN** PR 提交了不符合 Schema 的 `versions/0.2.0.json`
- **THEN** CI 失败并指出字段

### Requirement: 收录 CI
CI SHALL 下载 `.otp` 并核对 SHA-256、大小、签名；解包后 MUST 核对 `id`、`version`、`permissions` 与索引记录一致、`apiVersion` 受支持；执行 `otp check`。

#### Scenario: 清单与索引不一致
- **WHEN** 包内 `permissions` 比索引记录多一项
- **THEN** CI 失败

### Requirement: 权限变化审核
对比上一版本新增权限时，CI SHALL 给 PR 打 `permission-change` 标签，且需要维护者人工确认；`clipboard.watch` 与任意 `net:*` 同时出现 MUST 被标记为特别审核。

#### Scenario: 新增网络权限
- **WHEN** 新版本在 `clipboard.watch` 之外新增 `net:example.com`
- **THEN** PR 被打上 `permission-change` 与特别审核标记

### Requirement: 撤下
索引 SHALL 支持 `revoked` 列表（插件 ID、版本、原因）。

#### Scenario: 撤下版本
- **WHEN** 某版本被加入 `revoked`
- **THEN** 客户端下次刷新后禁用该版本并提示原因
