## ADDED Requirements

### Requirement: 宿主注册表
库 SHALL 提供 `Host` 注册表，让宿主注册不属于 ViewModel 的能力：自定义组件、命名图标与位图、翻译函数、主题应用函数。同时 `Host` SHALL 保留手动注册变量、函数、动作的接口，用于无法用结构体表达的特殊情况。状态与行为的默认来源是 ViewModel（见 `dsl-viewmodel`）。

#### Scenario: 重复注册
- **WHEN** 同一名字被注册两次
- **THEN** 第二次注册返回错误，不覆盖第一次

#### Scenario: 名字空间
- **WHEN** 变量与动作使用同名 `foo`
- **THEN** 两者互不冲突：表达式里 `foo` 取变量，`@click="foo"` 取动作

### Requirement: 双向绑定
`v-model="name"` SHALL 把 ViewModel 字段（或 Host 注册的变量）的指针交给对应 mygo 控件，使用户输入直接更新宿主变量。`bind="name"` SHALL 把 ViewModel 的 `ui.Handle` 字段绑定到控件。

#### Scenario: 文本输入
- **WHEN** `<text-input v-model="query">`，用户输入 "abc"
- **THEN** ViewModel 字段 `Query` 在同一帧结束前等于 "abc"

#### Scenario: 开关
- **WHEN** `<switch v-model="openAtLogin">`，用户点击开关
- **THEN** ViewModel 字段 `OpenAtLogin` 取反

#### Scenario: 类型不符
- **WHEN** 把字符串变量绑定到 `<number-input v-model>`
- **THEN** 加载失败，错误指出类型不符

### Requirement: 命名动作与事件
事件属性（`@click`、`@change`、`@submit`）SHALL 引用 ViewModel 的动作方法（或 Host 注册的动作），可带表达式参数，如 `@click="removeIgnore(i)"`。事件触发当帧 SHALL 同步调用动作，参数在触发时求值。

#### Scenario: 带参数点击
- **WHEN** `<button @click="removeIgnore(i)">`，作用域内 `i == 2`，用户点击
- **THEN** ViewModel 方法 `RemoveIgnore` 被调用一次，参数为 2

#### Scenario: change 事件
- **WHEN** `<text-input @change="requestReload">`，用户修改文本
- **THEN** `requestReload` 被调用一次，调用时变量已是新值

#### Scenario: submit 事件
- **WHEN** 输入框聚焦时用户按 Enter，且设置了 `@submit="pasteSelected"`
- **THEN** `pasteSelected` 被调用一次，Enter 不再被其他快捷键重复处理

### Requirement: 内置 toggle 动作
库 SHALL 提供内置动作 `toggle('name')`，对 ViewModel 的 `bool` 字段取反。该字段 MUST 在加载时校验为 `bool` 且非只读。

#### Scenario: 点击文字切换开关
- **WHEN** `<text @click="toggle('openAtLogin')">` 被点击
- **THEN** `openAtLogin` 取反

#### Scenario: 变量非布尔
- **WHEN** `toggle('query')` 且 `query` 是字符串变量
- **THEN** 加载失败，错误指出位置与类型

### Requirement: 快捷键声明
`<shortcuts>` 块 SHALL 包含 `<shortcut mod key @press>` 列表，可选 `:when`（表达式）与 `global`（对应 `c.OnShortcut`）。声明顺序 MUST 即求值顺序。

#### Scenario: when 条件
- **WHEN** `<shortcut key="Escape" :when="selActive" @press="clearSelection">` 且 `selActive` 为假
- **THEN** 按 Esc 不调用该动作

#### Scenario: 顺序
- **WHEN** 同一帧按下 Esc，声明顺序为 A（多选时清除选择）、B（有搜索词时清空）
- **THEN** 先判定 A，再判定 B，行为与迁移前 `view` 中调用顺序一致

#### Scenario: 键名无效
- **WHEN** `key="Foo"` 不是已知键名
- **THEN** 加载失败，错误指出位置与可用键名

### Requirement: 自定义组件全局注册
库 SHALL 提供全局注册函数 `dsl.Register(prototype, opts...)`，组件包在 `init()` 中调用一次即可，使用方只需空导入该包。注册 MUST NOT 要求标签名、属性清单等额外配置：标签名、属性、事件、子节点、默认值、依赖 SHALL 由类型推导。注册出错（无 `Render` 方法、重名、tag 不合法）时 `Register` SHALL panic 并指出类型与包路径；库 SHALL 同时提供返回 `error` 的 `dsl.TryRegister`。内置组件 SHALL 使用同一注册机制。

#### Scenario: init 注册
- **WHEN** 包 `uicomp` 的 `init()` 调用 `dsl.Register(&Recorder{Height: 32})`，应用 `import _ "openditto/internal/uicomp"`
- **THEN** 之后 `dsl.Load` 的模板里可使用 `<recorder />`，无需任何 `Host` 配置

#### Scenario: 未导入包
- **WHEN** 模板使用 `<recorder />`，但程序没有导入注册它的包
- **THEN** 加载失败，错误指出位置，提示"是否忘了 `import _ \"组件包\"`"，并列出已注册的全部标签

#### Scenario: 重名 panic
- **WHEN** 两个包各注册了类型名 `Recorder`
- **THEN** 第二次 `Register` panic，信息含两个类型的包路径

#### Scenario: 用 As 避让
- **WHEN** 第二个注册写 `dsl.Register(&Recorder{}, dsl.As("key-recorder"))`
- **THEN** 两者共存，模板分别使用 `<recorder>` 与 `<key-recorder>`

#### Scenario: TryRegister 返回错误
- **WHEN** 测试里用 `dsl.TryRegister` 注册没有 `Render` 的类型
- **THEN** 返回 error，不 panic

#### Scenario: 缺少 Render
- **WHEN** 注册的类型没有 `Render(*ui.Context)` 方法
- **THEN** `Register` panic，指出类型名

#### Scenario: 与内置重名
- **WHEN** 注册类型 `Text`
- **THEN** panic，指出 `text` 与内置组件冲突

### Requirement: 自定义组件属性推导
导出字段 SHALL 成为属性，名字为字段名的 kebab-case 或 camelCase；属性类型 SHALL 支持 `string`、`int`、`float64`、`bool`、`dsl.Color`、`[]float64`。注册时原型的字段初始值 SHALL 是默认值。字段 tag `mgv:",required"` SHALL 使属性必填；未导出字段与 `mgv:"-"` 字段 MUST NOT 暴露。

#### Scenario: 属性推导
- **WHEN** 结构体含 `Height float64`，模板写 `<recorder height="32">` 或 `:height="h"`
- **THEN** 渲染前字段被设为 32 或表达式结果

#### Scenario: 默认值取自原型
- **WHEN** 注册 `&Recorder{Height: 32}`，模板未写 `height`
- **THEN** 渲染时 `Height` 为 32

#### Scenario: 必填属性
- **WHEN** 字段带 `mgv:",required"`，模板未提供该属性
- **THEN** 加载失败，错误指出位置与缺少的属性

#### Scenario: 未知属性与类型不符
- **WHEN** 模板写 `<recorder hieght="32">` 或 `height="abc"`
- **THEN** 加载失败，错误指出位置，并提示相近属性或期望类型

#### Scenario: 未导出字段不暴露
- **WHEN** 结构体含未导出字段 `focus`，模板写 `<recorder focus="x">`
- **THEN** 加载失败，错误指出属性不存在

### Requirement: 自定义组件宿主依赖注入
导出的、类型既不是属性类型也不是 `func` 与 `dsl.Children` 的字段（接口类型或结构体指针类型）SHALL 被视为宿主依赖，MUST NOT 作为模板属性暴露。`Load` SHALL 按可赋值性从 `WithProvide(...)` 提供的对象中注入；多个提供者都满足时 SHALL 取传入顺序中的第一个。找不到提供者时，字段未带 `mgv:",optional"` 则 `Load` SHALL 失败，错误指出组件、字段与接口类型。

#### Scenario: 按类型注入
- **WHEN** `Thumbnail` 含字段 `Thumbs ThumbSource`，应用 `Load` 时 `WithProvide(a)` 且 `a` 实现了 `ThumbSource`
- **THEN** 渲染时 `t.Thumbs` 指向 `a`

#### Scenario: 缺少提供者
- **WHEN** 没有任何提供者实现 `ThumbSource`，字段未标 optional
- **THEN** 加载失败，错误指出 `Thumbnail.Thumbs` 需要 `ThumbSource`

#### Scenario: 可选依赖
- **WHEN** 字段带 `mgv:",optional"` 且无提供者
- **THEN** 加载成功，字段为 nil

#### Scenario: 依赖不是模板属性
- **WHEN** 模板写 `<thumbnail thumbs="x">`
- **THEN** 加载失败，错误指出属性不存在

### Requirement: 自定义组件事件
自定义组件的 `On<名字>` 且类型为 `func(...)` 的导出字段 SHALL 成为事件 `@<名字>`。事件值未写括号时，组件调用传出的参数 SHALL 原样传给 ViewModel 动作；写了括号时，SHALL 只使用模板里写的参数。

#### Scenario: 透传参数
- **WHEN** `OnDone func(acc string)`，模板写 `@done="applyShortcut"`，组件调用 `OnDone("Ctrl+A")`
- **THEN** ViewModel 的 `ApplyShortcut("Ctrl+A")` 被调用

#### Scenario: 模板参数优先
- **WHEN** 模板写 `@done="applyShortcut(slot)"`，组件调用 `OnDone("Ctrl+A")`
- **THEN** 动作只收到 `slot`，组件传出的参数被丢弃

#### Scenario: 事件名不存在
- **WHEN** 模板写 `@finish="x"` 而组件没有 `OnFinish`
- **THEN** 加载失败，错误指出位置与可用事件

### Requirement: 自定义组件子节点、绑定与实例
类型为 `dsl.Children` 的导出字段 SHALL 使组件成为容器，调用它即在该位置渲染模板子节点；没有该字段的组件在模板里带子节点时 MUST 加载失败。`Model` 指针字段 SHALL 在模板写 `v-model` 时被注入；`Handle *ui.Handle` 字段 SHALL 在写 `bind` 时被注入。模板中每个标签位置（含 `v-for` 每次循环）SHALL 拥有独立实例，由全局原型浅拷贝而来，跨帧保留，节点消失后回收；实例创建时 SHALL 在依赖注入后调用可选的 `Init()`。

#### Scenario: 容器组件
- **WHEN** `Card` 含 `Body dsl.Children`，模板 `<card><text>x</text></card>`，`Render` 里调用 `Body()`
- **THEN** 文本 `x` 渲染在 `Body()` 被调用的位置

#### Scenario: 非容器带子节点
- **WHEN** `Thumbnail` 没有 `dsl.Children` 字段，模板写 `<thumbnail><text>x</text></thumbnail>`
- **THEN** 加载失败，错误指出该组件不接受子节点

#### Scenario: v-model 注入
- **WHEN** `ShortcutBox` 含 `Model *string`，模板写 `<shortcut-box v-model="shortcut">`
- **THEN** 渲染时 `Model` 指向 ViewModel 的 `Shortcut` 字段

#### Scenario: 实例状态不串
- **WHEN** `v-for` 渲染 3 个 `<recorder>`，其中一个内部状态 `focus` 改变
- **THEN** 另外两个实例的 `focus` 不变，且下一帧各自保持

#### Scenario: 全局原型不被污染
- **WHEN** 两次 `Load` 各自渲染同一组件并写入属性
- **THEN** 全局原型的字段保持注册时的值

#### Scenario: Init 在依赖之后
- **WHEN** 组件实现 `Init()` 并访问注入的依赖字段
- **THEN** 调用时依赖已就绪

#### Scenario: 实例回收
- **WHEN** `v-if` 使某个组件节点消失后又出现
- **THEN** 重新出现时是新实例，`Init()` 再次被调用

### Requirement: 函数式组件
库 SHALL 提供 `dsl.RegisterFunc(name, fn)` 全局注册函数组件，`fn` 接收 `*ui.Context` 与 `dsl.Props`，属性通过 `Props` 读取；函数组件 MUST NOT 做属性与类型校验。

#### Scenario: 读取属性
- **WHEN** 注册 `badge`，模板写 `<badge text="新"/>`，函数里 `p.String("text")`
- **THEN** 得到 "新"

### Requirement: 全局注册表的隔离与可见性
`Load` SHALL 在调用时取全局注册表快照。库 SHALL 提供 `dsl.WithoutGlobals()` 加载选项，使该次 `Load` 忽略全局注册表、只用 `Host.Components(...)` 传入的组件，用于测试隔离。`Host.Components` 注册的组件与全局同名时 `Load` MUST 失败。库 SHALL 提供 `dsl.ListComponents()`，返回已注册组件的标签、属性及类型、事件、是否容器、依赖。

#### Scenario: 测试隔离
- **WHEN** 测试用 `WithoutGlobals()` 加载，并通过 `Host.Components(&FakeRecorder{})` 提供假组件
- **THEN** 模板里的 `<recorder>` 渲染假组件，全局的真实组件不参与

#### Scenario: 列出组件
- **WHEN** 调用 `dsl.ListComponents()`
- **THEN** 返回每个组件的标签名、属性及类型、事件、是否容器与依赖类型

#### Scenario: Host 与全局同名
- **WHEN** `Host.Components` 注册 `Recorder`，而全局已有 `recorder`，且未使用 `WithoutGlobals`
- **THEN** 加载失败，错误指出两个来源
### Requirement: 国际化引用
表达式 SHALL 提供 `t('key', args...)` 内置函数，委托宿主注册的翻译函数。

#### Scenario: 带参数文案
- **WHEN** `{{ t('settings.quickItem', i + 1) }}` 且 `i == 0`
- **THEN** 调用宿主翻译函数，参数为 `'settings.quickItem'` 和 1

#### Scenario: 语言切换后刷新
- **WHEN** 宿主切换语言后下一帧渲染
- **THEN** 界面文案使用新语言，无需重新加载文档
