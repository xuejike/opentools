## ADDED Requirements
### Requirement: 组件 id
任意组件 SHALL 支持 `id="name"` 或 `:id="表达式"`。同一视图内的静态 id MUST 唯一，重复时加载报错并列出两处位置；动态 id 在渲染期重复时 SHALL 只记录一次错误，后出现者被忽略。

#### Scenario: 静态 id 重复
- **WHEN** 同一视图有两个 `id="query"`
- **THEN** `Load` 报错，带两处行列

#### Scenario: v-for 动态 id
- **WHEN** `<row v-for="(r, i) in rows" :id="'row-' + i">`
- **THEN** 可用 `Find(view, "row-2")` 取得第 3 行

### Requirement: 查找
库 SHALL 提供 `Document.Find(view, id)` 与 `Handle.Find(id)`（子树内查找），返回 `*Handle` 与是否存在。模板内组件内部的 id MUST 属于组件实例，不与外层冲突，只能经外层句柄的 `Find` 到达。

#### Scenario: 找到组件
- **WHEN** 视图含 `<text-input id="query" v-model="q" />`，渲染过一帧后调用 `Find("panel", "query")`
- **THEN** 返回句柄，`Tag()` 为 `text-input`

#### Scenario: 未渲染过
- **WHEN** 组件在 `v-if` 为假的分支里
- **THEN** `Find` 返回句柄但 `Exists()` 为 false，读取类方法返回零值

#### Scenario: 不存在的 id
- **WHEN** 视图里没有该 id
- **THEN** `Find` 返回 `false`

#### Scenario: 组件内部 id
- **WHEN** 组件模板里有 `id="title"`，使用处 `<todo:item id="a" />`
- **THEN** `Find("v","title")` 找不到，`Find("v","a")` 后再 `.Find("title")` 找到

### Requirement: 读取
`Handle` SHALL 提供读取方法：`Prop(name)`（上一帧已求值的属性）、`Value(name...)`（`v-model` 当前值，带参数形式取 `v-model:low`）、`Rect()`（窗口内位置与大小）、`State()`（Hovered、Focused、Pressed、Disabled、Visible）。读取结果 MUST 来自上一帧快照。

#### Scenario: 读属性
- **WHEN** `<text :color="theme.accent" id="t">`，渲染后调用 `Prop("color")`
- **THEN** 返回求值后的颜色

#### Scenario: 读区间值
- **WHEN** `<range-slider id="r" v-model:low="a" v-model:high="b">`
- **THEN** `Value("low")` 返回 `a` 的当前值，`Value("high")` 返回 `b`

#### Scenario: 读位置
- **WHEN** 渲染一帧后调用 `Rect()`
- **THEN** 返回该组件在窗口内的位置与大小

### Requirement: 修改
`Handle` SHALL 提供修改方法：`SetProp`、`ClearProp`、`SetValue`、`Focus`、`ScrollIntoView`。修改 MUST 写入覆盖层，在下一帧生效；`SetProp` 与 `SetValue` 的名字与类型 MUST 按组件 `Spec` 校验，出错时返回错误且不 panic。

#### Scenario: 覆盖属性
- **WHEN** 调用 `SetProp("disabled", true)` 后渲染下一帧
- **THEN** 该组件被禁用，模板里 `:disabled` 的表达式在覆盖期间不再生效

#### Scenario: 取消覆盖
- **WHEN** 调用 `ClearProp("disabled")`
- **THEN** 下一帧恢复模板求值的结果

#### Scenario: 写入 v-model
- **WHEN** 对绑定 `q` 的输入框调用 `SetValue("abc")`
- **THEN** `q` 变为 `abc`；Resolver 模式下依次调用 `SetField("q","abc")` 与 `Changed("q","abc")`

#### Scenario: 类型错误
- **WHEN** 对 `number-input` 调用 `SetValue("x")`
- **THEN** 返回类型错误，状态不变

#### Scenario: 请求焦点
- **WHEN** 调用 `Focus()`，且模板没有写 `bind=`
- **THEN** 下一帧该组件获得焦点

#### Scenario: 滚动到可见
- **WHEN** 对滚动区内的组件调用 `ScrollIntoView()`
- **THEN** 下一帧滚动区滚动到使其可见

### Requirement: 覆盖层生命周期
覆盖层 SHALL 按 id 保存在 `Document`。组件从界面消失后覆盖 MUST 保留一帧再回收，以避免 `v-if` 抖动丢失；`Document` 释放时全部清除。

#### Scenario: 一帧内抖动
- **WHEN** 组件因条件在一帧消失、下一帧又出现
- **THEN** 覆盖仍然生效

#### Scenario: 长期消失
- **WHEN** 组件消失超过一帧
- **THEN** 覆盖被回收，重新出现时使用模板值

### Requirement: 线程约定
`Find` 与 `Handle` 的方法 SHALL 只在主线程调用；其他线程调用 MUST 返回 `ErrWrongThread`，不改变状态。

#### Scenario: goroutine 中调用
- **WHEN** 在后台 goroutine 里调用 `SetValue`
- **THEN** 返回 `ErrWrongThread`

### Requirement: 扩展组件的内部状态
`ext.Spec` MAY 提供可选的 `Inspect` 回调，返回组件内部状态的键值，`Handle.Prop` 可读取；`ext.Node` SHALL 提供 `ID()`。未提供 `Inspect` 的组件只暴露声明的属性。

#### Scenario: 读取内部状态
- **WHEN** 扩展组件的 `Inspect` 返回 `{"open": true}`
- **THEN** `Prop("open")` 返回 `true`

### Requirement: 预览中的查找
预览 SHALL 支持 `Find`，覆盖与回写只作用于预览内存，不触发任何宿主动作。

#### Scenario: 预览里写值
- **WHEN** 在预览中对某输入框调用 `SetValue`
- **THEN** 只更新预览内存里的临时值
