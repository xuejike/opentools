## ADDED Requirements
### Requirement: 声明模板内组件
文档 SHALL 支持 `<component name props emits>`，写在任意 `.mgv` 中，与 `<template>` 同级。`name` 为短名（`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`，≤ 32 字符，同文档内唯一）；`props` 为 `名字:类型[=默认值]` 列表，类型限 `string int float bool color list any`，≤ 16 个，没有默认值即必填；`emits` ≤ 8 个事件名。

#### Scenario: 合法声明
- **WHEN** `<component name="item" props="title:string, done:bool=false" emits="toggle">…</component>`
- **THEN** 加载成功并以 `ns:item` 注册到当前 `Document`

#### Scenario: 重复声明
- **WHEN** 两处声明同名组件
- **THEN** 加载报错，列出两处位置

### Requirement: 使用并内联展开
使用处 `<ns:name>` SHALL 在加载期内联展开，props 作为组件内作用域变量。组件内部 MUST 只能访问 props、内置函数 `t len range icon`、`theme.*` 与 `emit`，MUST NOT 访问调用者的变量或动作。

#### Scenario: 传入 props
- **WHEN** `<todo:item :title="it.title" :done="it.done" />`
- **THEN** 组件模板里的 `{{ title }}` 显示 `it.title`

#### Scenario: 访问外部变量
- **WHEN** 组件模板引用未声明为 prop 的 `query`
- **THEN** 加载报错“组件内看不到外部变量，请通过 prop 传入”

### Requirement: 事件与默认插槽
组件内 `emit('事件', 参数…)` SHALL 调用使用处对应 `@事件` 的动作，参数 ≤ 4 个；使用处没有绑定时为空操作。组件 MAY 含至多一个 `<slot />`，使用处的子节点替换它；`<slot>` 出现在组件之外或超过一个时 MUST 报错。

#### Scenario: 触发事件
- **WHEN** 组件内 `@click="emit('remove', index)"`，使用处 `@remove="remove"` 且 `index` 为 3
- **THEN** 调用动作 `remove`，参数为 3

#### Scenario: emit 未声明的事件
- **WHEN** 组件 `emits="toggle"` 却调用 `emit('remove')`
- **THEN** 加载报错

#### Scenario: 默认插槽
- **WHEN** 使用处写 `<todo:item …><text>到期</text></todo:item>`
- **THEN** `到期` 渲染在组件的 `<slot />` 位置

### Requirement: 校验
加载 SHALL 检查：必填 prop 缺失、未知 prop、字面量类型不符、`@事件` 不在 `emits`、使用处缺 `:key`（`v-for` 内，警告）、声明了但未使用的组件（警告）。

#### Scenario: 缺必填 prop
- **WHEN** 使用 `<todo:item />` 而 `title` 必填
- **THEN** 报错并带使用处位置

### Requirement: 上限与递归
加载 SHALL 拒绝：直接或间接的递归引用；嵌套深度超过 16；展开后单视图节点数超过 5000；单文档组件数超过 64。限制值 MAY 通过 `WithComponentLimits` 调整，默认值如上。

#### Scenario: 递归
- **WHEN** 组件 a 引用 b，b 又引用 a
- **THEN** 加载报“组件环：todo:a → todo:b → todo:a”

#### Scenario: 节点超限
- **WHEN** 展开后某视图有 5001 个节点
- **THEN** 加载报错，给出节点数与上限

### Requirement: 组件隔离
模板内组件 SHALL 只存在于该次 `Load` 返回的 `Document`，不进入全局注册表；不同文档之间 MUST NOT 互相可见。

#### Scenario: 两个文档同名组件
- **WHEN** 文档甲与文档乙各自声明 `todo:item`
- **THEN** 互不影响，各自渲染自己的版本

### Requirement: 有状态组件钩子
mygo-dsl SHALL 定义可选接口 `ScopedResolver`（`Mount`、`Props`、`Unmount`、`Scope`）。声明了 `logic` 的组件 MUST 在 Resolver 实现该接口时才可加载；渲染器 SHALL 在组件首次出现时调用 `Mount`，props 改变时调用 `Props`，不再出现时调用 `Unmount`，并把组件内的变量与动作路由到 `Scope(id)`。mygo-dsl MUST NOT 自行保存组件状态。

#### Scenario: 挂载与卸载
- **WHEN** `v-for` 的列表从 3 项变成 2 项
- **THEN** 对被移除项的实例调用一次 `Unmount`

#### Scenario: Resolver 不支持
- **WHEN** 组件声明 `logic` 而 Resolver 未实现 `ScopedResolver`
- **THEN** 加载报错
