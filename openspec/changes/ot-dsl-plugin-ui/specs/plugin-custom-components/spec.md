## ADDED Requirements

### Requirement: 组件声明
插件 SHALL 能用 `<component name props emits>` 声明组件；`name` MUST 匹配 `^[a-z][a-z0-9]*(-[a-z0-9]+)*$` 且不超过 32 字符，同一插件内唯一；`props` 不超过 16 个，`emits` 不超过 8 个，默认插槽至多一个。

#### Scenario: 重名
- **WHEN** 同一插件声明两个同名组件
- **THEN** 校验失败并指出第二个声明的位置

### Requirement: 命名空间与可见范围
组件引用 SHALL 写作 `<ns:name>`；`ns` 必须等于当前插件的命名空间，否则报错“命名空间 xxx 不属于当前插件”。无冒号标签 MUST 解析为宿主原语。

#### Scenario: 引用其他插件
- **WHEN** 模板写 `<other:item>` 而当前命名空间为 `todo`
- **THEN** 加载失败并给出该错误信息

#### Scenario: 不覆盖原语
- **WHEN** 插件声明名为 `button` 的组件并以 `<todo:button>` 使用
- **THEN** 与宿主原语 `<button>` 互不影响

### Requirement: 实例与数据流
有逻辑的组件 SHALL 以实例存在：首次出现投递 `component.mount`，props 变化投递 `component.props`（只含变化的键），不再渲染投递 `component.unmount`；组件事件 MUST 带 `target`，`ui.emit` 转投给父级模板的 `@事件`。

#### Scenario: 挂载与卸载
- **WHEN** 列表新增一项再删除
- **THEN** 依次收到 `component.mount` 与 `component.unmount`

#### Scenario: emit
- **WHEN** 组件内点击触发 `emit('remove', index)`
- **THEN** 父级模板的 `@remove` 处理器收到一个普通 `action`

### Requirement: 隔离
组件 SHALL 看不到插件状态树，只能通过 props 取数；组件本地状态 MUST 位于 `$c/<实例ID>` 且互不可见。

#### Scenario: 读取父级状态
- **WHEN** 组件模板引用未作为 prop 传入的变量 `items`
- **THEN** 加载报“未定义”

### Requirement: 约束
加载 SHALL 检测并拒绝组件递归；嵌套深度 MUST ≤ 16，每视图节点 ≤ 5000，每插件组件 ≤ 64，有逻辑组件实例 ≤ 200，每实例状态 ≤ 16 KB。

#### Scenario: 递归
- **WHEN** 组件 A 直接或间接引用 A
- **THEN** 加载失败并列出环

#### Scenario: 实例超限
- **WHEN** 有逻辑组件实例数超过 200
- **THEN** 超出的实例不创建并记录 `limit_exceeded`

### Requirement: 校验与画廊
`otp check` SHALL 校验重名、命名空间保留字、缺少必填 prop、未知 prop、`@事件` 不在 `emits`、`v-for` 缺 `:key`（警告）、组件环与未使用的组件（警告）。`otp dev --ui-only --gallery` SHALL 用 `ui/mock.json` 的 `components` 段逐个渲染组件。

#### Scenario: 缺少必填 prop
- **WHEN** 使用处没有传入必填 prop `title`
- **THEN** `otp check` 报错并指出使用处的文件:行:列
