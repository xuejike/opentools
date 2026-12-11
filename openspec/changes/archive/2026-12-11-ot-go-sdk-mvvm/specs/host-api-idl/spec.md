## ADDED Requirements

### Requirement: 单一来源
`sdk/idl/host.api.json` SHALL 描述每个宿主方法的名称、参数、返回、同步/异步、所需权限与引入的 ABI 版本，并 MUST 由宿主方法表导出。

#### Scenario: 新增方法
- **WHEN** 方法表新增 `text.pinyin`
- **THEN** 重新导出的 IDL 含该方法，SDK 重新生成后出现类型化封装

### Requirement: IDL 与宿主一致
CI SHALL 检查导出的 IDL 与仓库中提交的 `host.api.json` 一致。

#### Scenario: 漂移
- **WHEN** 方法表被修改但 IDL 未更新
- **THEN** CI 失败并提示重新导出
