## ADDED Requirements

### Requirement: 拉取与搜索
客户端 SHALL 在启动后异步拉取 `index.json`，使用 ETag，间隔不低于 6 小时，镜像可配置；搜索 MUST 在本地对索引做拼音与关键字匹配，不请求服务端。

#### Scenario: 未变化
- **WHEN** 索引的 ETag 未变
- **THEN** 服务端返回未修改，客户端沿用本地缓存

#### Scenario: 本地搜索
- **WHEN** 用户输入拼音搜索插件
- **THEN** 不产生任何网络请求

### Requirement: 安装与回滚
安装 SHALL 依次下载、校验哈希与签名、展示权限确认、安装；任一步失败 MUST 回滚。

#### Scenario: 下载中断
- **WHEN** 下载到一半网络断开
- **THEN** 不留下半安装状态

### Requirement: 更新
更新 SHALL 在后台检查；无新增权限可静默更新（用户可关闭），有新增权限必须确认；更新后 MUST 保留上一版本，并支持一键回退。

#### Scenario: 静默更新
- **WHEN** 新版本权限不变，静默更新开启
- **THEN** 自动更新，不弹窗

#### Scenario: 回退
- **WHEN** 更新后用户点击“回退”
- **THEN** 恢复上一版本及其数据
