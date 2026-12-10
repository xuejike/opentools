## ADDED Requirements

### Requirement: 独立模块
`mygo-dsl/` SHALL 是独立的 Go module，module 路径为 `github.com/xuejike/mygo-dsl`，拥有自己的 `go.mod`，且 MUST NOT import `openditto` 下的任何包。

#### Scenario: 模块独立构建
- **WHEN** 在 `mygo-dsl/` 目录执行 `go build ./...` 和 `go test ./...`
- **THEN** 构建与测试成功，且不需要 openDitto 的源码

#### Scenario: 无反向依赖
- **WHEN** 检查 `mygo-dsl` 全部 Go 文件的 import
- **THEN** 不存在以 `openditto/` 开头的导入路径

### Requirement: Vue 风格模板文档
DSL 文档 SHALL 是 `.mgv` 文件，含一个或多个 `<template name="...">` 视图，和至多一个 `<shortcuts>` 块。模板内容用类 HTML 标签表示组件，标签 MUST 成对闭合或自闭合，属性名大小写 MUST 保持原样，注释使用 `<!-- -->`。

#### Scenario: 解析合法文档
- **WHEN** 加载含 `column`、`row`、`text` 嵌套的合法模板
- **THEN** 得到与文档结构一致的节点树，每个节点与属性保留源文件行列

#### Scenario: 标签未闭合
- **WHEN** `<row>` 没有对应的 `</row>`
- **THEN** 加载失败，错误包含文件名、`<row>` 的行列与"标签未闭合"

#### Scenario: 无值属性
- **WHEN** 写作 `<column fill>`
- **THEN** 等价于布尔属性 `fill` 为 `true`

#### Scenario: 属性名两种写法
- **WHEN** 分别写 `font-size="11"` 与 `fontSize="11"`
- **THEN** 两者解析为同一属性

#### Scenario: 视图重名
- **WHEN** 同一文件内有两个 `<template name="panel">`
- **THEN** 加载失败，错误指出两处位置

### Requirement: Vue 指令与绑定语法
解析器 SHALL 支持：`:prop="expr"`（属性绑定）、`v-model="name"`（双向绑定，值为已注册变量名）、`@event="action(args)"`（事件）、`v-if`、`v-else-if`、`v-else`、`v-for`，以及文本内容中的 `{{ expr }}` 插值。其他 `v-*` 指令（`v-show`、`v-html`、`v-bind`、`v-on` 完整写法等）MUST 被拒绝。

#### Scenario: 不支持的指令
- **WHEN** 节点写作 `<text v-show="a">`
- **THEN** 加载失败，错误指出位置，并列出支持的指令

#### Scenario: v-else 位置
- **WHEN** `v-else` 节点前一个兄弟节点没有 `v-if` 或 `v-else-if`
- **THEN** 加载失败，错误指出位置

#### Scenario: v-for 语法
- **WHEN** 写作 `v-for="(rule, i) in ignore"`
- **THEN** 子树作用域内可用 `rule` 与 `i`

#### Scenario: v-model 值必须是变量名
- **WHEN** 写作 `v-model="a + b"`
- **THEN** 加载失败，错误指出 `v-model` 只能绑定已注册变量名

### Requirement: 不具备函数能力
DSL MUST NOT 提供函数定义、赋值、多语句、`<script>` 块。表达式 MUST NOT 包含赋值、箭头函数、对象字面量。事件值 MUST 是单个动作调用。

#### Scenario: 事件内赋值
- **WHEN** 写作 `@click="a = !a"`
- **THEN** 加载失败，错误指出事件值只能是动作调用

#### Scenario: script 块
- **WHEN** 文档含 `<script>`
- **THEN** 加载失败，错误指出位置与"不支持 script"

### Requirement: 组件与属性校验
加载时 SHALL 按组件 schema 校验：标签必须是内置或已注册的自定义组件；属性名必须属于该组件；静态属性值 MUST 可转换为期望类型（数字、布尔、字符串、颜色、数字列表如 `padding="16 18"`）。校验 SHALL 一次报告全部错误，而不是遇到第一个就停止。

#### Scenario: 未知组件
- **WHEN** 出现 `<fancy-box>` 且宿主未注册
- **THEN** 加载失败，错误指出位置与未知组件名

#### Scenario: 未知属性
- **WHEN** `<text>` 含属性 `paddng`
- **THEN** 错误指出位置，并在存在近似属性时提示 `padding`

#### Scenario: 静态值类型不匹配
- **WHEN** `gap="abc"` 且 `gap` 要求数字
- **THEN** 错误指出位置与期望类型，不静默转为 0

#### Scenario: 多个错误一次返回
- **WHEN** 文档含三处不同错误
- **THEN** 加载返回的错误包含这三处，各带位置

### Requirement: 表达式语法
绑定属性、`v-if`、`v-for` 右侧、插值与事件参数 SHALL 使用同一套表达式，在加载时编译。表达式 SHALL 支持字面量（数字、字符串、布尔、数组）、标识符、成员访问、方法调用、函数调用、一元与二元运算符、三元运算符。

#### Scenario: 三元与比较
- **WHEN** 表达式为 `i == chosen ? theme.accent : theme.surface`，且 `i == chosen` 为真
- **THEN** 求值结果为 `theme.accent`

#### Scenario: 语法错误
- **WHEN** 表达式为 `a +`
- **THEN** 加载失败，错误包含属性所在行列与表达式内偏移

#### Scenario: 字符串内的特殊字符
- **WHEN** 属性值含引号内的 `>` 或 `<`，如 `:when="a > 1"`
- **THEN** 解析正确，不把 `>` 当作标签结束

### Requirement: 引用校验
加载时 SHALL 对照 ViewModel 与宿主 `Host`，校验模板引用的变量、函数、动作、图标、自定义组件均存在。

#### Scenario: 引用未注册动作
- **WHEN** `@click="nosuchAction"` 且 ViewModel 与 Host 均无该动作
- **THEN** 加载失败，错误指出位置与动作名

#### Scenario: 引用未注册变量
- **WHEN** 表达式引用变量 `foo`，ViewModel 与 Host 均无该名字
- **THEN** 加载失败，错误指出位置与变量名

### Requirement: 无窗口校验命令
库 SHALL 提供 `mygo-dsl check <file...>` 命令，通过反射 ViewModel 类型（或清单文件）取得可用名字，在不创建窗口的情况下校验 `.mgv` 文件，并以非零退出码报告错误。

#### Scenario: 校验通过
- **WHEN** 对合法模板与匹配的清单运行 `mygo-dsl check`
- **THEN** 退出码为 0

#### Scenario: 校验失败
- **WHEN** 模板含未知组件
- **THEN** 退出码非零，标准错误输出含 `文件:行:列` 的错误行

### Requirement: 静态资源引用
`<icon src>` 与 `<image src>` 的静态路径 SHALL 相对于引用它的 `.mgv` 文件解析，并从 `Load` 传入的 `fs.FS` 读取。路径 MUST 以 `./` 或 `../` 开头，解析后 MUST NOT 越出 `fs.FS` 根；绝对路径与带协议的 URL（`http://`、`file://`）MUST 被拒绝。`<icon>` SHALL 只接受 `.svg`，`<image>` SHALL 接受 `.png`、`.jpg`、`.jpeg`。资源 SHALL 在加载时读取并校验，同一路径只解码一次。

#### Scenario: 引用内嵌 SVG
- **WHEN** `ui/panel.mgv` 写 `<icon src="./icons/search.svg">`，且 `ui/icons/search.svg` 存在于 `fs.FS`
- **THEN** 加载成功，渲染时显示该图标，颜色继承 `color` 属性

#### Scenario: 文件不存在
- **WHEN** `src="./icons/missing.svg"` 不存在
- **THEN** 加载失败，错误含模板行列与"资源不存在"及解析后的路径

#### Scenario: 路径越界
- **WHEN** `src="../../secret.png"` 解析后超出 `fs.FS` 根
- **THEN** 加载失败，错误指出路径越界

#### Scenario: 绝对路径与 URL
- **WHEN** `src="C:\a.png"` 或 `src="https://x/a.png"`
- **THEN** 加载失败，错误指出只允许相对路径

#### Scenario: 扩展名与组件不匹配
- **WHEN** `<icon src="./a.png">`
- **THEN** 加载失败，错误指出 `<icon>` 只接受 `.svg`

#### Scenario: 不允许表达式路径
- **WHEN** 写作 `<image :src="'./' + name + '.png'">`
- **THEN** 加载失败，错误指出 `src` 必须是静态路径；动态图片应使用宿主注册的位图源

#### Scenario: 同一资源只解码一次
- **WHEN** 三处引用同一 `./icons/search.svg`
- **THEN** 该文件只被读取并解析一次

### Requirement: 宿主命名资源
宿主 SHALL 能通过 `h.Icon(name, *ui.SVG)` 与 `h.Image(name, fn)` 注册运行时资源，模板以 `:src="icon('name')"` 或自定义组件引用。文件路径方式与命名资源方式 MAY 混用。

#### Scenario: 命名图标
- **WHEN** 宿主注册 `h.Icon("tag", tagIcon)`，模板写 `<icon :src="icon('tag')">`
- **THEN** 渲染出该图标

#### Scenario: 引用未注册图标
- **WHEN** 模板写 `icon('nosuch')` 且未注册
- **THEN** 加载失败，错误指出位置与图标名

### Requirement: 接入与使用文档
`mygo-dsl/README.md` SHALL 提供中文使用指南，覆盖：引入模块、内嵌模板与资源、注册宿主能力、`Load` 与 `Render`、`mygo-dsl check` 命令、写一个新界面的最短路径、与 Vue 的差异。

#### Scenario: 示例可运行
- **WHEN** 按 README 的最小示例（一个视图、一个变量、一个动作）接入
- **THEN** 示例能编译并通过 `ui.Tester` 渲染
