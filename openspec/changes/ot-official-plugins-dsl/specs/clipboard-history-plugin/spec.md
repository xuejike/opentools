## ADDED Requirements

### Requirement: 后台记录
插件 SHALL 在 `clipboard.change` 事件中按忽略规则记录文本、HTML、图片与文件列表，并保留多格式原始数据；内容哈希相同的最近记录 MUST 只更新时间；超过容量上限 MUST 在空闲时清理最旧的非固定项。

#### Scenario: 去重
- **WHEN** 连续两次复制同一段文本
- **THEN** 只有一条记录，`created` 被更新

#### Scenario: 容量清理
- **WHEN** 记录数超过上限
- **THEN** 最旧的非固定项及其文件被删除，固定项保留

#### Scenario: 忽略规则
- **WHEN** 内容命中大小写不敏感的忽略子串
- **THEN** 不记录

### Requirement: 大对象路径
图片 SHALL 只记录宿主落盘的路径；文本 MUST 只读取前 4 KB 用于搜索；超过 64 KB 的数据 MUST 落到私有目录文件。

#### Scenario: 图片
- **WHEN** 复制一张 5 MB 图片
- **THEN** 插件内存不增长 5 MB，数据库只存路径

### Requirement: 搜索
搜索 SHALL 支持子串、全拼、首字母与 `#tag` 过滤，结果分页，每页最多 50 项。

#### Scenario: 拼音
- **WHEN** 输入 `nh`，历史里有“你好”
- **THEN** “你好”出现在结果中

#### Scenario: 标签
- **WHEN** 输入 `#work`
- **THEN** 只显示带 `work` 标签的项

### Requirement: 粘贴还原
回车 SHALL 粘贴原始多格式，`Ctrl+Enter` MUST 纯文本粘贴；`Shift+↑/↓` 多选后 MUST 合并粘贴；`Ctrl+Alt+1..9/0` MUST 直接粘贴前 10 项。

#### Scenario: 多格式
- **WHEN** 选中一条含 HTML 与文本的记录并回车
- **THEN** 前台应用得到 HTML 与文本两种格式

### Requirement: 资源
后台实例 SHALL ≤ 32 MB 且无轮询；记录一条文本 ≤ 5 ms；面板呼出到可见 ≤ 100 ms。

#### Scenario: 空闲
- **WHEN** 长时间无剪贴板变化
- **THEN** CPU 占用为 0，内存不增长

### Requirement: 数据保留
禁用插件后历史数据 SHALL 保留，重新启用可继续使用；卸载时 MUST 询问是否删除数据。

#### Scenario: 卸载
- **WHEN** 用户卸载插件
- **THEN** 弹出是否删除历史数据的选择
