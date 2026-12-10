## ADDED Requirements

### Requirement: 搜索与结果
`list` 模式下，面板子输入框变化 SHALL 触发 `ot_on_search({query})`；插件通过 `results([...])` 返回 `[{id,title,desc,icon,actions?}]`，宿主 MUST 用原生虚拟列表在一帧内渲染。

#### Scenario: 返回结果
- **WHEN** 用户输入 `bj`，插件返回两项
- **THEN** 列表显示两项，不经过 DSL 渲染

#### Scenario: 大结果集
- **WHEN** 插件返回 10000 项
- **THEN** 列表仍可流畅滚动（虚拟化）

### Requirement: 选择与快捷操作
选中并回车 SHALL 投递 `{kind:"action",name:"select",args:[id]}`；`Shift+Enter` MAY 触发 `alt-select`；每项的 `actions` MUST 出现在右侧快捷菜单并投递对应 `name`。

#### Scenario: 回车选择
- **WHEN** 用户选中 id 为 `42` 的项并按回车
- **THEN** 插件收到 `select` 动作，参数为 `["42"]`

#### Scenario: 快捷菜单
- **WHEN** 某项带有 `{name:"copy",label:"复制"}`
- **THEN** 快捷菜单显示“复制”，点击后插件收到 `copy` 动作

### Requirement: 子输入框
插件 SHALL 能通过 `ot.window.setSubInput(placeholder)` 启用子输入框并设置占位文本。

#### Scenario: 启用
- **WHEN** 插件在 `ot_on_enter` 里调用 `setSubInput("输入城市")`
- **THEN** 面板显示子输入框与占位文本
