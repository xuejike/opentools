## ADDED Requirements

### Requirement: 每设备只写自己的目录
设备 SHALL 只在 `devices/<自己>/` 与 `heads/<自己>.head` 下写入；写入顺序 MUST 为先写分段、再更新 head；读取方 MUST 只信任 head 指向的内容。

#### Scenario: 分段未写完
- **WHEN** 设备 B 读到 head 指向的分段哈希与内容不符
- **THEN** B 不应用该分段，稍后重试

#### Scenario: 两设备同时写
- **WHEN** 设备 A 与 B 同时上传
- **THEN** 各自写入各自目录，没有写冲突

### Requirement: 探测更新
同步 SHALL 通过一次列 `heads/` 得知所有设备更新；`seq` 比本地记录新才拉取缺失分段。

#### Scenario: 无更新
- **WHEN** 所有 head 的 `seq` 都不大于本地记录
- **THEN** 不下载任何分段

### Requirement: 冲突策略
引擎 SHALL 按行以 HLC 比较，最后写入者胜；删除 MUST 产生墓碑并保留 30 天；被覆盖的版本 MUST 进入 `_ot_conflicts` 并保留 30 天。

#### Scenario: 同时修改
- **WHEN** 两设备离线修改同一设置，上线后同步
- **THEN** HLC 较大的值生效，另一个版本出现在 `_ot_conflicts`

#### Scenario: 时钟超前
- **WHEN** 收到比本机当前时间超前 24 h 以上的记录
- **THEN** 该记录被拒绝并记录日志

### Requirement: 幂等
同一记录重复应用 SHALL 结果不变；已应用的 `(device, seq)` MUST 被记录以防重放。

#### Scenario: 重放
- **WHEN** 同一分段被应用两次
- **THEN** 数据与应用一次相同

### Requirement: 快照与压缩
设备 SHALL 定期把自己的日志合并为快照；已被所有已知设备确认或超过 90 天的分段 MAY 被删除；新设备 MUST 能由“最新快照加之后的分段”还原状态。

#### Scenario: 新设备加入
- **WHEN** 新设备首次同步
- **THEN** 下载各设备最新快照与之后的分段，按 HLC 顺序应用，得到与其他设备一致的状态

### Requirement: 调度
本地变更 SHALL 防抖 30 s 后上传，两次上传间隔不少于 60 s；启动、从睡眠恢复、网络恢复 MUST 立即同步一次；失败 MUST 指数退避（1 min 至 30 min），认证失败 MUST 暂停并提示。

#### Scenario: 认证失败
- **WHEN** 后端返回认证错误
- **THEN** 同步暂停并提示用户，不再自动重试
