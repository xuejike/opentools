## ADDED Requirements

### Requirement: 假宿主
`ottest` SHALL 提供假宿主，支持 `Results()`、`State()`、`Calls()`、`DB()` 与 `Clipboard`/`Net`/`Clock`/`Perm`/`Foreground` 的桩与注入，且 MUST 与真实宿主共用参数校验与权限检查。

#### Scenario: 权限注入
- **WHEN** 测试中 `h.Perm.Deny("net:wttr.in")`
- **THEN** 插件对该域名的 `net.fetch` 返回 `permission_denied`

### Requirement: 场景测试
`otp test` SHALL 回放 `tests/*.scenario.json`，在 headless 宿主里用真实 wasm；`--backend native|wasm|both` MUST 可选，默认 `both`。

#### Scenario: 双后端一致
- **WHEN** 同一场景在 native 与 wasm 各跑一次
- **THEN** 断言相同；任一后端失败即失败，并指出差异点

#### Scenario: 状态契约断言
- **WHEN** 某步 `state_set` 含 schema 里没有的键
- **THEN** 场景失败并指出该键

### Requirement: 故障注入
`otp.dev.json` 与场景步骤 SHALL 支持注入权限拒绝、`unsupported`、网络超时与 5xx、数据库写满、人为变慢、收紧内存上限、事件风暴、实例终止后重启。

#### Scenario: 网络超时
- **WHEN** 注入 `net` 超时
- **THEN** 插件收到 `timeout` 错误，测试可断言其提示行为

### Requirement: 桩网络默认拒绝
未匹配任何桩的网络请求 SHALL 默认被拒绝并在日志提示。

#### Scenario: 未匹配
- **WHEN** 测试里插件请求了没有桩的 URL
- **THEN** 请求被拒绝，日志写明 URL
