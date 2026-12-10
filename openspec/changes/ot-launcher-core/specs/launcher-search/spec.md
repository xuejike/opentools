## ADDED Requirements

### Requirement: 应用索引
应用 SHALL 在启动时建立 Windows 应用索引，来源至少包含开始菜单快捷方式；索引 MUST 持久化到 `store`，并在后台增量刷新。

#### Scenario: 首次启动
- **WHEN** 首次启动且索引为空
- **THEN** 面板可立即使用，索引在后台构建，完成后新应用出现在结果中

#### Scenario: 应用被卸载
- **WHEN** 索引中的应用快捷方式已不存在
- **THEN** 下次刷新后该项从结果中移除

### Requirement: 拼音与前缀匹配
匹配 SHALL 支持名称前缀、子串、拼音全拼与拼音首字母。匹配 MUST 在进程内存中完成，不调用 wasm。

#### Scenario: 拼音首字母
- **WHEN** 用户输入 `wx`，索引中有“微信”
- **THEN** “微信”出现在结果中

#### Scenario: 大小写不敏感
- **WHEN** 用户输入 `CHROME`，索引中有 `Google Chrome`
- **THEN** 该项出现在结果中

### Requirement: 排序与使用频次
结果 SHALL 按 匹配精度 > 使用频次 排序；用户启动某项后，该项的使用次数 MUST 增加并持久化。

#### Scenario: 常用项靠前
- **WHEN** 两个应用匹配精度相同，其中一个被启动过更多次
- **THEN** 启动更多的排在前面

### Requirement: 启动应用
用户在结果上按 `Enter` SHALL 启动对应应用并隐藏面板。

#### Scenario: 回车启动
- **WHEN** 选中“记事本”并按 `Enter`
- **THEN** 记事本被启动，面板隐藏，使用次数加一
