## ADDED Requirements

### Requirement: 同步范围
默认同步 SHALL 包含宿主设置与已安装插件列表；MUST NOT 包含账号凭据、同步口令与本机路径类设置；插件授权 MUST NOT 跨设备同步。

#### Scenario: 新设备
- **WHEN** 新设备同步到插件列表
- **THEN** 提示安装这些插件，且需要重新授权权限

#### Scenario: 本机路径
- **WHEN** 设置项被标记为本机专用
- **THEN** 不会出现在同步日志中

### Requirement: 设置页基础版
设置页 SHALL 支持选择 WebDAV 与坚果云预设、填写凭据与口令、测试连接、立即同步，并显示上次同步时间与状态。

#### Scenario: 立即同步
- **WHEN** 用户点击“立即同步”
- **THEN** 立刻执行一次拉取与推送，并更新状态

### Requirement: 导入导出
宿主 SHALL 提供设置与插件列表的导出与导入，作为同步失效时的兜底。

#### Scenario: 导入
- **WHEN** 用户导入先前导出的文件
- **THEN** 设置与插件列表恢复，冲突项按用户选择处理
