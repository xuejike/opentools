## ADDED Requirements

### Requirement: 对象加密
所有上传对象 SHALL 在本机用 XChaCha20-Poly1305 加密，nonce 每对象随机 24 字节，对象路径 MUST 作为附加认证数据；密钥由口令经 Argon2id 派生，参数与盐写在明文 `meta.json`。

#### Scenario: 后端无明文
- **WHEN** 检查后端上的所有对象
- **THEN** 除 `meta.json` 外都不含可读明文

#### Scenario: 对象被调换
- **WHEN** 把设备 A 的一个对象复制到另一个路径
- **THEN** 解密因附加认证数据不符而失败

#### Scenario: 口令错误
- **WHEN** 输入错误口令
- **THEN** 校验值不符，给出明确提示且不修改本地数据

### Requirement: 凭据保存
口令、派生密钥与后端凭据 SHALL 只存系统凭据库，MUST NOT 同步，日志中 MUST 脱敏。

#### Scenario: 日志
- **WHEN** 同步出错并写日志
- **THEN** 日志不含口令、令牌或密钥

### Requirement: 恢复密钥
首次设置口令时宿主 SHALL 强制展示由主密钥编码的恢复密钥，并要求用户确认已保存。

#### Scenario: 未确认
- **WHEN** 用户未确认已保存恢复密钥
- **THEN** 不允许完成同步设置
