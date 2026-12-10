## ADDED Requirements

### Requirement: ViewModel 结构体自动绑定
库 SHALL 提供 `WithViewModel(viewName, ptr)` 加载选项，把一个结构体指针绑定到 `<template name="viewName">`。`Load` SHALL 通过反射自动暴露该结构体的导出字段与导出方法，无需逐项手写注册。未导出字段与方法 MUST NOT 暴露。

#### Scenario: 字段自动成为变量
- **WHEN** ViewModel 含 `OpenAtLogin bool`，模板写 `<switch v-model="openAtLogin">`
- **THEN** 加载成功，用户点击开关后 `vm.OpenAtLogin` 取反，无需任何注册代码

#### Scenario: 方法自动成为动作
- **WHEN** ViewModel 含 `func (vm *VM) AddIgnore()`，模板写 `@click="addIgnore"`
- **THEN** 点击时调用该方法

#### Scenario: 未导出成员不暴露
- **WHEN** ViewModel 含未导出字段 `internal`，模板引用 `internal`
- **THEN** 加载失败，错误指出名字不存在

#### Scenario: 传入非指针
- **WHEN** `WithViewModel("x", vm)` 传入结构体值而非指针
- **THEN** `Load` 返回错误，说明需要结构体指针

### Requirement: 命名规则与 tag
暴露名 SHALL 取 Go 名字的首字母小写形式（`OpenAtLogin` → `openAtLogin`，`URL` → `url`，`HTTPServer` → `httpServer`）。字段 tag `mgv:"name"` SHALL 改名；`mgv:",readonly"` SHALL 使字段对模板只读；`mgv:"-"` SHALL 隐藏字段。

#### Scenario: 默认命名
- **WHEN** 字段名为 `HTTPServer`
- **THEN** 模板中以 `httpServer` 引用

#### Scenario: tag 改名
- **WHEN** 字段 `IgnoreDraft string` 带 tag `mgv:"draft"`
- **THEN** 模板用 `draft` 引用，`ignoreDraft` 不存在

#### Scenario: 只读字段
- **WHEN** 字段带 `mgv:",readonly"` 且模板写 `v-model` 绑定它
- **THEN** 加载失败，错误指出字段只读

#### Scenario: 隐藏字段
- **WHEN** 字段带 `mgv:"-"` 且模板引用它
- **THEN** 加载失败，错误指出名字不存在

#### Scenario: 命名冲突
- **WHEN** 两个成员暴露为同一名字
- **THEN** 加载失败，错误列出两个成员

### Requirement: 类型映射
`string`、`float64`、`int`、`bool` 导出字段 SHALL 成为可读写变量；`ui.Handle` 字段 SHALL 可用于 `bind`；`ui.ListState` 字段 SHALL 可用于 `<list state>`；切片、map、结构体字段 SHALL 成为只读值，结构体与指针字段展开为点路径（`settings.capacity`）。无返回值（或仅返回 `error`）的导出方法 SHALL 成为动作；有返回值的导出方法 SHALL 成为只读函数。

#### Scenario: 嵌套结构体
- **WHEN** ViewModel 含子结构体字段 `Settings`，其下有 `Capacity float64`
- **THEN** 模板可用 `v-model="settings.capacity"`

#### Scenario: 切片遍历
- **WHEN** ViewModel 含 `Ignore []string`，模板写 `v-for="(rule, i) in ignore"`
- **THEN** 对每个元素渲染，`rule` 是元素，`i` 是索引

#### Scenario: 函数用于表达式
- **WHEN** ViewModel 含 `func (vm *VM) Preview(i int) string`，模板写 `{{ preview(i) }}`
- **THEN** 渲染出该方法返回的字符串

#### Scenario: 动作用于表达式
- **WHEN** 模板写 `{{ addIgnore() }}`，而 `AddIgnore` 无返回值
- **THEN** 加载失败，错误指出动作不能用在表达式中

#### Scenario: 函数用于事件
- **WHEN** 模板写 `@click="preview"`，而 `Preview` 有返回值
- **THEN** 加载失败，错误指出函数不能作为事件处理

### Requirement: 自动变更通知
运行时 SHALL 在每帧结束后，对比被 `v-model` 绑定的标量字段与上一帧快照；当变化由界面输入引起时，SHALL 调用 ViewModel 上的 `On<字段名>Changed()` 方法（若存在）。Go 代码自身对字段的修改 MUST NOT 触发该方法。

#### Scenario: 界面修改触发回调
- **WHEN** 用户在 `<number-input v-model="capacity">` 中改了值，ViewModel 有 `OnCapacityChanged`
- **THEN** 该帧结束后 `OnCapacityChanged` 被调用恰好一次

#### Scenario: 代码修改不触发
- **WHEN** Go 代码直接把 `vm.Capacity = 300`
- **THEN** `OnCapacityChanged` 不被调用

#### Scenario: 未改变不触发
- **WHEN** 连续两帧该字段值相同
- **THEN** 不调用回调

#### Scenario: 无回调方法
- **WHEN** 字段被界面修改但 ViewModel 没有对应 `On...Changed`
- **THEN** 不报错，仅更新字段

### Requirement: 列表绑定
`<list>` SHALL 通过 `source` 引用切片字段，`key` 指定元素字段名作稳定 key，`state` 引用 `ui.ListState` 字段，`v-model` 绑定选中索引字段。`<item>` 内 SHALL 提供 `i`（索引）与 `item`（元素）。

#### Scenario: 元素字段访问
- **WHEN** 元素类型含 `Preview string`，模板写 `{{ item.preview }}`
- **THEN** 渲染该元素的 `Preview`

#### Scenario: 选中索引回写
- **WHEN** 用户用方向键移动选中项
- **THEN** `v-model` 绑定的选中索引字段随之更新

#### Scenario: key 字段不存在
- **WHEN** `key="ID"` 而元素类型没有 `ID` 字段
- **THEN** 加载失败，错误指出位置与可用字段

### Requirement: 加载期校验
`Load` SHALL 把模板里全部标识符对照 ViewModel 与 Host 校验：名字不存在报错并提示相近名字；`v-model` 字段类型与控件不匹配报错；动作与函数参数个数与类型可静态判断时报错；`toggle('x')` 的目标 MUST 是 `bool` 字段。一次返回全部错误。

#### Scenario: 拼写错误
- **WHEN** 模板写 `v-model="capcity"`，ViewModel 有 `Capacity`
- **THEN** 错误指出位置，并提示 `capacity`

#### Scenario: 控件类型不符
- **WHEN** `<number-input v-model="query">` 且 `Query` 是 `string`
- **THEN** 加载失败，错误指出期望数字

#### Scenario: 参数个数
- **WHEN** `@click="removeIgnore"` 而 `RemoveIgnore(i int)` 需要一个参数
- **THEN** 加载失败，错误指出缺少参数

### Requirement: 渲染期无反射
字段读写 SHALL 通过加载期缓存的类型化指针或预解析的字段下标完成；渲染期每帧 MUST NOT 做字段名查找。

#### Scenario: 基准
- **WHEN** 对含 50 个绑定字段的 ViewModel 渲染基准测试
- **THEN** 稳态每帧无字段名查找，分配次数不随绑定字段数增长

### Requirement: 线程约定
ViewModel SHALL 只在主线程读写。库文档 MUST 说明：后台 goroutine 修改 ViewModel 必须经 `Window.Update` 发布。

#### Scenario: 文档
- **WHEN** 阅读 `mygo-dsl/README.md`
- **THEN** 含线程约定一节，并给出 `Window.Update` 示例

### Requirement: 与 Host 并存
`WithHost` 注册的自定义组件、命名图标与位图、翻译函数、主题 SHALL 与 ViewModel 同时可用。ViewModel 成员与 Host 注册项同名时 `Load` MUST 报错，不静默覆盖。

#### Scenario: 同名冲突
- **WHEN** ViewModel 有方法 `Quit`，Host 也注册动作 `quit`
- **THEN** 加载失败，错误指出冲突名字与两个来源

#### Scenario: 并存
- **WHEN** 模板同时使用 ViewModel 字段与 Host 的 `<recorder />`
- **THEN** 加载与渲染成功
