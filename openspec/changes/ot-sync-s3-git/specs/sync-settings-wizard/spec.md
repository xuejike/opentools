## ADDED Requirements

### Requirement: 设置向导
向导 SHALL 引导选择后端（WebDAV、S3、Git）、填写凭据、设置口令并保存恢复密钥、测试连接、选择同步范围。

#### Scenario: 完整流程
- **WHEN** 用户按向导走完 S3 配置
- **THEN** 同步启用，状态页显示首次同步结果

### Requirement: 状态页
状态页 SHALL 显示后端、上次同步时间、待上传变更数、最近错误与各插件数据同步开关。

#### Scenario: 认证失败
- **WHEN** 后端返回认证错误
- **THEN** 状态页显示“已暂停：认证失败”并给出重新输入凭据的入口

### Requirement: 隐私提示
开启隐私敏感插件（如剪贴板历史）的数据同步前，宿主 SHALL 单独提示“内容会上传（加密）到你选择的位置”。

#### Scenario: 开启剪贴板历史同步
- **WHEN** 用户开启 `clipboard-history` 的数据同步
- **THEN** 先显示加密上传说明并要求确认
