## ADDED Requirements

### Requirement: ed25519 签名与校验
`otp sign` SHALL 用 ed25519 私钥对包内容签名并写入 `SIGNATURE`；宿主安装时 MUST 校验签名与索引记录的 SHA-256。

#### Scenario: 篡改
- **WHEN** 包内容在签名后被修改一个字节
- **THEN** 校验失败，安装被拒绝

#### Scenario: 哈希不符
- **WHEN** 下载的包 SHA-256 与索引记录不一致
- **THEN** 安装被拒绝并提示

### Requirement: ID 与公钥绑定
同一插件 ID SHALL 只接受登记过的公钥；同一 ID 换了公钥 MUST 被视为异常并拒绝自动更新。

#### Scenario: 换钥
- **WHEN** 新版本的签名公钥与已登记的不同，且没有旧钥签名的轮换声明
- **THEN** 更新被拒绝并提示

### Requirement: 未验证标注
未签名或未收录的本地包 SHALL 被标注“未验证”，安装前 MUST 要求显式允许。

#### Scenario: 侧载
- **WHEN** 用户安装未签名的 `.otp`
- **THEN** 显示“未验证”并要求确认

### Requirement: 官方插件
官方插件 SHALL 由项目密钥签名，公钥内置在宿主。

#### Scenario: 官方验证
- **WHEN** 安装官方 `clipboard-history`
- **THEN** 使用内置公钥验证通过
