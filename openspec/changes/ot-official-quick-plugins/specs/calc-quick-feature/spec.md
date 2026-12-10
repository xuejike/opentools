## ADDED Requirements

### Requirement: 命中与结果
快速计算 SHALL 通过 `regex` 指令命中像算式的输入，并返回主结果项（标题 `= 4,416`，描述为规范化算式）。回车 MUST 复制不带千分位的结果。

#### Scenario: 计算
- **WHEN** 用户输入 `(1280 + 15%) * 3`
- **THEN** 结果项显示 `= 4,416`，回车复制 `4416`

### Requirement: 不像算式
当输入只有一个数，或形如日期、时间、版本号、电话号码、IP，插件 SHALL 返回空结果。

#### Scenario: 日期
- **WHEN** 用户输入 `2027-01-10`
- **THEN** 插件返回空结果，宿主不展示该插件的项

#### Scenario: 未输完
- **WHEN** 用户输入 `12 +`
- **THEN** 继续显示上一次结果，不报错

### Requirement: 附加操作
结果项 SHALL 提供 `copy-display`、`copy-expr`、`open-pad` 操作。

#### Scenario: 复制算式
- **WHEN** 用户选择 `copy-expr`
- **THEN** 剪贴板内容为 `(1280 + 15%) * 3 = 4416`
