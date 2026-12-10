## ADDED Requirements

### Requirement: 生命周期
SDK SHALL 在收到 `component.mount` 时创建组件 ViewModel 并调用 `OnMount`，收到 `component.props` 时写入 prop 字段并调用 `OnPropsChanged`，收到 `component.unmount` 时调用 `OnUnmount` 并释放。

#### Scenario: 创建与释放
- **WHEN** 宿主依次投递 `mount`、`props`、`unmount`
- **THEN** 回调依次被调用，实例被释放

### Requirement: 事件路由
带 `target` 的 `action`/`change` SHALL 路由到该实例的方法；没有 `target` 的 MUST 属于视图根 ViewModel。

#### Scenario: 路由
- **WHEN** 收到 `{kind:"action",name:"toggle",target:"c7"}`
- **THEN** 实例 `c7` 的 `Toggle` 被调用，根 ViewModel 不被调用

### Requirement: 本地状态与 Emit
组件本地状态变化 SHALL 以 `target` 提交补丁（`$c/<id>`）；`Emit(name,args...)` MUST 经 `ui.emit` 转投给父级。

#### Scenario: 本地状态
- **WHEN** 组件字段 `Hover` 变为 `true`
- **THEN** 补丁带 `target:"c7"`，只作用于该实例的状态子树

#### Scenario: Emit 限制
- **WHEN** 组件 `Emit` 超过 4 个参数
- **THEN** 调用被拒绝并返回 `invalid_argument`
