## ADDED Requirements

### Requirement: 必填字段与格式
清单 SHALL 包含 `id`、`name`、`version`、`apiVersion`、`main`、`features[]`。`id` MUST 匹配 `^[a-z0-9]+(\.[a-z0-9-]+)+$`，`version` MUST 是语义化版本，`features[].code` 在插件内 MUST 唯一。

#### Scenario: 非法 id
- **WHEN** `id` 为 `Hello`
- **THEN** 校验失败，错误指向 `id` 字段

#### Scenario: 重复 code
- **WHEN** 两个 feature 的 `code` 相同
- **THEN** 校验失败，错误指向第二个 feature

### Requirement: 内存与版本范围
`memoryMB` 默认 64，最大 256；声明了 `background.events` 的插件上限 32。`apiVersion` MUST 在宿主支持的 `[min, current]` 内。

#### Scenario: 内存超限
- **WHEN** `memoryMB` 为 512
- **THEN** 校验失败并提示最大值 256

#### Scenario: 后台插件上限
- **WHEN** 声明了 `background.events` 且 `memoryMB` 为 64
- **THEN** 校验失败并提示后台插件上限 32

#### Scenario: 不支持的 ABI
- **WHEN** `apiVersion` 高于宿主支持的最大值
- **THEN** 拒绝安装并提示升级宿主

### Requirement: 界面与命名空间声明
`ui.mode` SHALL 取 `none`、`list`、`dsl`；`dsl` 模式必须有 `ui.templates` 与 `ui.view`。`ui.namespace` MUST 匹配 `^[a-z][a-z0-9]{1,15}$` 且不得是保留字（`ot` `mgv` `host` `official` `plugin` `app`）。

#### Scenario: 保留字
- **WHEN** `ui.namespace` 为 `host`
- **THEN** 校验失败

#### Scenario: 功能级覆盖
- **WHEN** 某个 `features[].ui` 声明了 `list`，插件级为 `dsl`
- **THEN** 该功能使用 `list`，其他功能仍用 `dsl`

### Requirement: i18n 覆盖
`i18n` SHALL 能按语言覆盖 `name` 与各 feature 的 `explain`。

#### Scenario: 语言回退
- **WHEN** 当前语言没有对应条目
- **THEN** 显示清单中的默认文本
