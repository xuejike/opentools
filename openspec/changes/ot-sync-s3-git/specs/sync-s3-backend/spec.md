## ADDED Requirements

### Requirement: 最小操作集
S3 后端 SHALL 只使用 `PutObject`、`GetObject`、`HeadObject`、`DeleteObject`、`ListObjectsV2`（失败回退 V1），签名 MUST 为 SigV4；MUST NOT 使用多段上传、条件头、对象标签。

#### Scenario: List 回退
- **WHEN** 服务端不支持 `ListObjectsV2`
- **THEN** 回退到 V1 并成功列出

### Requirement: 配置与预设
配置 SHALL 包含 endpoint、region、bucket、AK/SK、寻址风格；七牛云预设 MUST 给出区域域名示例与获取密钥的步骤说明；凭据只存系统凭据库。

#### Scenario: 七牛预设
- **WHEN** 选择七牛云预设
- **THEN** 表单预填 S3 域名模板与说明，AK/SK 为空待填

### Requirement: 探测
“测试连接”SHALL 依次探测写、读、列、删、列分页与含中文及特殊字符的键，并报告具体失败项。

#### Scenario: 特殊字符键失败
- **WHEN** 服务端对中文键签名失败
- **THEN** 结果指出“特殊字符键”这一项失败，其余项照常报告

### Requirement: 分段大小
上传分段 SHALL 控制在数百 KB 以内。

#### Scenario: 大批变更
- **WHEN** 一次产生很多变更
- **THEN** 被拆成多个小分段上传
