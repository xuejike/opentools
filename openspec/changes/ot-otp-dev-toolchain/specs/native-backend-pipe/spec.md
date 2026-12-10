## ADDED Requirements

### Requirement: 管道协议与 ABI 同源
native 后端 SHALL 使用按行分隔的 JSON 帧（`hello`、`event`、`call`、`ret`、`state`），消息内容 MUST 与 wasm ABI 的 JSON 一致，并由同一个分发器处理。

#### Scenario: 权限一致
- **WHEN** native 插件调用未声明权限的方法
- **THEN** 与 wasm 后端一样返回 `permission_denied`

### Requirement: 连接与调试
宿主 SHALL 通过环境变量 `OT_DEV_ADDR` 向插件进程传递地址；`--wait-debugger` 时 MUST 不自动拉起插件进程，并在调试器连接期间挂起超时计时，且只作用于被调试的插件。

#### Scenario: IDE 断点
- **WHEN** 在 `OnAction` 处设断点并触发动作
- **THEN** 停在断点期间宿主不会终止该插件实例

#### Scenario: 其他插件不受影响
- **WHEN** 一个插件因调试而挂起
- **THEN** 其他插件的超时与调度照常

### Requirement: 重启与重放
native 进程被重启后，宿主 SHALL 保留状态树与当前视图，并把最近一次 `enter` 重放给新进程。

#### Scenario: 改代码
- **WHEN** 开发者保存了 `.go` 文件，构建成功
- **THEN** 进程重启，约 1–2 s 内界面恢复并响应
