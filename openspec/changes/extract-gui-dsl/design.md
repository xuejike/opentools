## Context

openDitto 使用 mygo（`github.com/egoist/mygo`）。mygo 的 `ui` 是即时模式：每帧调用 `view(c *ui.Context)`，用 `ui.Column(c).Padding(..).Children(func(){...})` 链式构建界面，交互结果（`Clicked()`、`Changed()`、`Submitted()`）在构建时同步返回。组件库来自 `github.com/oneo-me/onevra/source/components` 与 `theme`。

当前 `openDitto/main.go` 共约 1700 行，其中与界面直接相关的有：

- `view` / `row`：快捷面板（搜索框、虚拟化 `ui.List`、页脚、标签编辑态、多选高亮）。
- `settingsView` / `settingsGeneral` / `settingsKeys` / `settingsIgnore` / `quickRow` / `recorderRow`：设置页（Tabs、Switch、NumberInput、Button、TextInput、热键录制）。
- 快捷键处理（`c.Shortcut`、`c.OnShortcut`）与界面构建交织在 `view` 中。
- 状态在 `app` 结构体中，带 `ui.Handle`、`ui.ListState`、`*ui.Bitmap` 缩略图等 UI 类型字段。

已有一批 `ui.Tester` 无窗口测试覆盖面板与设置页，是迁移的回归基线。

约束：

- 只有一个二进制，不能依赖运行时外部文件。
- 面板每次按键都会重绘，解释执行的每帧成本必须可控。
- Go 1.27，mygo 需要的 `go tool mygo` 流程不变。
- DSL 使用者希望"像写 Vue 模板一样上手"。

## Goals / Non-Goals

**Goals:**

- `mygo-dsl/` 是独立 Go module（`github.com/xuejike/mygo-dsl`），不 import openDitto 任何包，可被其他 mygo 应用复用。
- 界面结构、布局、样式、文案引用、事件映射全部写在 Vue 风格的模板里；Go 侧采用 MVVM，定义一个 ViewModel 结构体即可自动绑定状态、动作、函数，不再逐项手写注册。
- 提供解析与校验：错误指出文件、行、列，并能在不开窗口的情况下校验。
- 迁移后 openDitto 现有 `ui.Tester` 测试通过，界面行为不变。
- 提供自定义组件扩展点，承载不适合声明式描述的控件（热键录制框、带缩略图的行）。

**Non-Goals:**

- 不做可视化编辑器，不做热重载（`Load` 接受 `io/fs.FS`，之后可传 `os.DirFS`）。
- **DSL 不具备函数能力**：不能定义函数，不能写赋值或多语句，没有 `<script>` 块。DSL 里只能调用宿主注册的函数和动作。
- 不实现 Vue 的响应式系统、组件生命周期、插槽、`computed`、`watch`、`v-html`、`v-show`。状态变化仍由宿主变量与即时模式每帧重绘决定。
- 不替换 mygo 的 `ui` 或 onevra 组件库，只是它们的上层声明层。
- 不改变业务逻辑（剪贴板监听、粘贴、存储、更新检查）。
- 不覆盖托盘菜单（`buildTrayMenu`，非 `ui` 视图）；不覆盖原生模块。

## Decisions

### 1. 语法：Vue 模板风格，自写轻量解析器

文件扩展名 `.mgv`。一个文件可含多个 `<template name="...">` 视图和一个可选的 `<shortcuts>` 块。模板内用类 HTML 标签表示组件，沿用 Vue 的指令与绑定写法：

| 写法 | 含义 |
|---|---|
| `<column gap="12">` | 静态属性，值按组件 schema 转成数字、布尔、字符串 |
| `<column fill>` | 无值属性等于布尔 `true` |
| `:gap="theme.space(2)"` | 属性绑定，值是表达式 |
| `v-model="query"` | 双向绑定宿主变量（值只能是已注册变量名，不是表达式） |
| `@click="removeIgnore(i)"` | 事件，值只能是对宿主动作的调用 |
| `v-if` / `v-else-if` / `v-else` | 条件渲染 |
| `v-for="i in range(10)"`、`v-for="(rule, i) in ignore"` | 循环渲染 |
| `{{ t('settings.title') }}` | 文本插值，只出现在 `<text>` 的内容里 |
| 属性名 `font-size` 或 `fontSize` | 两种写法等价，内部统一为 camelCase |

```html
<template name="panel">
  <column fill>
    <row padding="16 18" gap="12" align="center">
      <icon src="./icons/search.svg" size="20" :color="theme.textMuted" />
      <text-input v-model="query" bind="input" grow="1" font-size="20"
                  :placeholder="t('panel.searchPlaceholder')"
                  @change="requestReload" @submit="pasteSelected" />
    </row>
    <divider />
    <list source="clips" grow="1" padding="6">
      <item>
        <row padding="6 10" gap="12" align="center" radius="8" :background="rowBackground(i)">
          <text font-size="11" width="12">{{ quickBadge(i) }}</text>
          <text single-line>{{ preview(i) }}</text>
        </row>
      </item>
      <empty>
        <text :color="theme.textMuted" padding="16">{{ emptyMessage() }}</text>
      </empty>
    </list>
  </column>
</template>

<shortcuts>
  <shortcut mod="Shift" key="Down" :when="!tagEditing" @press="extendSelectionNext" />
  <shortcut mod="Cmd" key="Q" global @press="quit" />
</shortcuts>
```

**为什么自写解析器而不用 `encoding/xml` 或 `golang.org/x/net/html`：**

- `encoding/xml` 不接受无值属性（`<column fill>`），也不保留属性顺序与属性行列。
- `x/net/html` 是 HTML5 容错解析：会把属性名转小写（丢失 `fontSize`）、对 `<button>`、`<p>` 等标签做隐式闭合、重组结构，不符合"所见即所得"。
- 自写扫描器规模小（标签、属性、注释、插值、自闭合），严格要求标签成对闭合、属性名大小写保持原样，并且天然带行列。

**备选：**

- YAML + `{{ }}`（上一版方案）：不需要自写解析器，但对不熟 YAML 的人不如 HTML 直观，嵌套深时缩进易错。
- QML 风格：最接近原生界面代码，但没有 Vue 熟悉度，词法和语法工作量更大。
- JSON：无注释，嵌套括号多。
- 嵌入脚本（Lua / JS）：违背"DSL 无函数能力、逻辑留在 Go"。

### 2. 表达式：受限子集，无函数定义

`:prop="..."`、`v-if`、`v-for` 的右侧、`{{ }}` 内部、`@事件` 的参数使用同一套表达式。支持：字面量（数字、字符串、布尔、数组 `[a, b]`）、标识符、成员访问（`theme.accent`）、一元与二元运算（`! - + - * / % == != < <= > >= && ||`）、三元 `a ? b : c`、函数与方法调用（`t('key', n)`、`len(x)`、`theme.accent.alpha(0.85)`、宿主注册的函数）。

不支持：赋值、箭头函数与函数表达式、多语句、模板字符串、对象字面量。

内置函数：`t`、`len`、`range`、`icon`。其余函数必须由宿主注册。

事件值是**单个动作调用**，不是表达式：`@click="removeIgnore(i)"` 合法，`@click="a = !a"` 不合法。需要取反布尔变量时用内置动作 `toggle('openAtLogin')`（变量必须已注册为布尔绑定，加载时校验）。

### 3. 宿主接口：ViewModel 结构体自动绑定（MVVM）

采用 MVVM：`.mgv` 模板是 View，宿主定义的 Go 结构体是 ViewModel，`Load` 时通过反射**一次性**完成绑定，模板里直接用字段名和方法名。不需要再逐个 `BindString`、`Action` 注册。

```go
type SettingsVM struct {
    Tab         int          // → 可读写变量 tab，v-model="tab"
    Capacity    float64      // → capacity
    OpenAtLogin bool         // → openAtLogin
    LangIndex   int
    IgnoreDraft string
    IgnoreInput ui.Handle    // → 句柄，<text-input bind="ignoreInput">
    Ignore      []string     // → 只读序列，v-for="(rule, i) in ignore"
    Recording   bool         `mgv:",readonly"` // 模板只读，不能 v-model
    internal    *app         // 未导出字段不暴露
    Debug       bool         `mgv:"-"`          // 显式隐藏
}

// 无返回值的导出方法 → 动作，用于 @click / @press / @change
func (vm *SettingsVM) AddIgnore()            { ... }
func (vm *SettingsVM) RemoveIgnore(i int)    { ... }
// 有返回值的导出方法 → 只读函数，用于表达式与插值
func (vm *SettingsVM) ShortcutLabel() string { ... }
// On<字段>Changed：字段被界面修改后自动调用（见下）
func (vm *SettingsVM) OnCapacityChanged()    { vm.app.applyCapacity() }
```

绑定规则：

| Go 侧 | 模板侧 |
|---|---|
| 导出字段 `string`、`float64`、`int`、`bool` | 可读写变量，名字为字段名首字母小写（`OpenAtLogin` → `openAtLogin`，`URL` → `url`，`HTTPServer` → `httpServer`） |
| 导出字段 `ui.Handle` | 句柄，供 `bind="name"` |
| 导出字段 `ui.ListState` | 列表状态，供 `<list state="name">` |
| 导出字段切片、map、其他结构体 | 只读值；结构体与指针展开为 `a.b` 路径；切片可 `len()`、`v-for`、`<list source>` |
| 嵌入或命名的子结构体字段 | 命名空间，如 `settings.capacity` |
| 导出方法，无返回值（或仅返回 `error`） | 动作 |
| 导出方法，有返回值 | 只读函数 |
| 字段 tag `mgv:"name"` | 改名 |
| 字段 tag `mgv:",readonly"` | 模板只读 |
| 字段 tag `mgv:"-"` | 不暴露 |
| 未导出字段与方法 | 不暴露 |

**自动变更通知。** 运行时在每帧结束后，对比被 `v-model` 绑定的字段与上一帧快照；只有当变化来自界面输入时，才调用对应的 `On<字段>Changed()` 方法（若存在）。这取代现有设置页手写的 `applied*` 字段比较模式（`appliedCapacity`、`appliedLogin`、`appliedLang` 等可以删除）。Go 代码自己修改字段不触发回调，避免回环。

**列表。** `<list source="clips" key="ID" state="list" v-model="chosen" :label="preview(i)">`：`source` 指向切片字段；`key` 是元素的字段名（用于稳定 key）；`state` 指向 `ui.ListState` 字段；`v-model` 绑定选中项索引字段。`<item>` 内 `i` 是索引，`item` 是元素（`{{ item.Preview }}` 或 `item.preview`，字段名按同一规则小写首字母）。

**加载期校验。** `Load` 把模板里出现的全部标识符对照 ViewModel 反射信息：名字不存在报错并给出相近名字；`v-model` 的字段类型与控件不匹配报错（如 `string` 绑 `<number-input>`）；动作与函数的参数个数与类型能静态判断时校验；`toggle('x')` 的目标必须是 `bool` 字段。

**反射成本。** 反射只发生在加载期：字段取一次类型化指针（`*string`、`*bool`、`*float64`、`*int`），渲染期直接读写，无反射；切片元素、嵌套结构体用加载期解析好的字段下标访问；方法调用用预构建的调用器。

**线程。** ViewModel 只在主线程读写。数据库等耗时操作仍在 goroutine 完成后经 `Window.Update` 发布，与现有做法一致。

**多个 ViewModel。** 每个视图绑定一个 ViewModel：`dsl.WithViewModel("settings", &vm)` 绑定到 `<template name="settings">`。多个视图要共享状态时，共享的部分放进被两者引用的子结构体（指针字段），表现为命名空间。

**与 `Host` 的分工。** `Host` 保留，只负责不是"状态与行为"的东西：命名图标与位图、翻译函数、主题应用函数，以及无法用结构体表达时的手动覆盖。自定义组件不走 `Host`，用全局注册（见决策 14），`Host.Components` 仅在测试里想隔离全局注册表时使用。同名冲突时 `Load` 报错，不静默覆盖。

**备选：**

- 纯显式 `Host` 注册（上一版）：每个状态都要写一行注册，漏写靠加载校验发现；MVVM 方案去掉了这部分样板。
- `go generate` 代码生成：渲染期零反射、类型更强，但多一步生成流程。本变更先用加载期反射，`ViewModel` 描述接口留出位置，之后可以换成生成代码而不改模板。
- 要求结构体实现接口（如 `Bindings() []Binding`）：显式但冗长，等于回到手写注册。
### 4. 渲染：解释执行预编译的节点树

加载阶段：`.mgv` → 节点树（组件类型、属性已按 schema 转换、表达式已编译、指令已展开、引用已校验）。渲染阶段：每帧 `Renderer.Render(c *ui.Context, view string)` 深度优先遍历，把节点翻译成 mygo `ui` 链式调用。每个内置组件有一个 Go 函数把属性应用到对应 builder。`Children(func(){...})` 的闭包由递归实现。

每帧性能手段：表达式预编译，常量属性在加载时折叠；节点属性按类型存成结构体字段，不用 `map[string]any`；渲染路径避免为每个节点分配 map 或切片（作用域用定长栈）。

### 5. 列表、循环、条件

- `<list source="clips">`：对应 `ui.List`，需要宿主注册 `ListSource`；`<item>` 子树对每个可见项渲染，作用域内有 `i`（索引）；`<empty>` 子树在项数为 0 时渲染。虚拟化由 `ui.List` 完成。
- `v-for`：非虚拟化循环，用于忽略规则、快速粘贴 10 槽位这类小集合。
- `v-if` / `v-else-if` / `v-else`：条件渲染，必须是相邻兄弟节点。设置页 tab 用 `v-if="settingsTab == 1"` 链实现，不单独提供 `switch`。

### 6. 事件与快捷键

组件事件属性：`@click`（`text`、`button`）、`@change`、`@submit`（输入类）。字段被界面修改后的回调不再写在模板里，由 ViewModel 的 `On<字段>Changed()` 方法自动承接（见决策 3）。

快捷键在 `<shortcuts>` 块里声明，用 `<shortcut mod key @press>`，可选 `:when`（表达式）与 `global`（对应 `c.OnShortcut`）。声明顺序即求值顺序，与现有 `view` 中 `c.Shortcut` 调用顺序一致。

### 7. 自定义组件承载非声明式部分

下列部分保留 Go 实现，按"全局注册 + 约定优于配置"的方式注册（见决策 14），模板里以 `<recorder />`、`<thumbnail />` 使用，可传属性（已求值）与子节点：

- 热键录制框（`recorderRow`、`captureRecording`）：依赖 `c.KeysDown()`、`c.Modifiers()`、焦点句柄。
- 剪贴板条目缩略图（`ui.Image` 加 `*ui.Bitmap` 缓存）。

### 8. 主题 token

`theme.*` 在表达式里解析为 `c.Theme()` 的字段：`theme.text`、`theme.textMuted`、`theme.accent`、`theme.accentText`、`theme.surface`、`theme.background`、`theme.danger`；`theme.space(n)`；常量 `transparent`。颜色值支持 `.alpha(x)`。`<template name="x" theme="onevra">` 触发宿主注册的主题应用函数，避免 DSL 库强依赖 onevra。

### 9. 模块布局与依赖

```
mygo-dsl/                # module github.com/xuejike/mygo-dsl
  go.mod
  dsl/                   # 对外 API：Load、WithViewModel、Host、Renderer
  internal/viewmodel/    # 反射：字段、方法 → 变量、动作、函数；变更快照
  internal/parser/       # .mgv 扫描与解析，行列错误
  internal/expr/         # 表达式词法、语法、求值
  internal/schema/       # 组件与属性表，校验
  internal/render/       # 节点 → mygo ui 调用
  internal/preview/      # 预览：MockResolver、文件监听、错误条、示例值
  cmd/mygo-dsl/          # check 子命令：校验 .mgv 文件，不开窗口
  cmd/mygo-dsl-preview/  # 独立预览工具（mygo 应用），热更新
```

依赖：`github.com/egoist/mygo`、`github.com/oneo-me/onevra/source`、`github.com/fsnotify/fsnotify`（仅预览工具使用）。**不再依赖 YAML 库。** openDitto 通过 `go.work`（开发期）或 `replace`（`openDitto/go.mod`）引用 `mygo-dsl`，发布后可改为正常版本依赖。

### 10. 测试策略

- `mygo-dsl` 自身：解析器、表达式、校验的表驱动单元测试；渲染用 `ui.Tester` 做无窗口测试。
- openDitto：保留现有 Tester 测试作为回归基线；迁移时测试改为通过渲染入口，不再调用已删除的绘制方法。

### 11. 静态资源引用

模板里的静态文件（SVG 图标、PNG/JPG 图片）按相对路径引用，路径相对于**引用它的 `.mgv` 文件**，从加载时传入的 `fs.FS` 读取。因此资源与模板一样通过 `go:embed` 内嵌，单文件分发不变。

```
openDitto/ui/
  panel.mgv
  settings.mgv
  icons/
    search.svg
    file.svg
  images/
    logo.png
```

```html
<!-- ui/panel.mgv -->
<icon src="./icons/search.svg" size="20" :color="theme.textMuted" />
<image src="./images/logo.png" width="34" height="34" />
```

规则：

- **仅静态路径**：`src="..."` 是字面量，加载时就解析并读取，不允许写成 `:src="表达式"` 去拼路径。动态图片（如剪贴板缩略图）走宿主注册的位图源（见下文），不走文件路径。
- **路径限制**：只允许 `./` 或 `../` 开头的相对路径，且解析后不能越出传入 `fs.FS` 的根；绝对路径、`http://`、`file://` 一律拒绝。这样模板不能读取运行机器上的任意文件，也没有网络请求。
- **类型按扩展名识别**：`<icon>` 只接受 `.svg`，用 mygo 的 SVG 解析（`stroke="currentColor"` 继承 `color`，和现有 `searchIcon` 等一致）；`<image>` 接受 `.png`、`.jpg`、`.jpeg`，用 mygo 位图解码。扩展名与组件不匹配时报错。
- **加载期校验**：文件不存在、解码失败、路径越界都在 `Load` 时报错，带模板行列，不会拖到渲染时才发现。
- **缓存**：同一路径只读取并解码一次，所有引用共享。
- **宿主命名资源**：不适合放文件的资源（运行时生成的图标、位图缓存）通过 `h.Icon(name, *ui.SVG)` 与 `h.Image(name, func(i int) *ui.Bitmap)` 注册，模板用 `:src="icon('search')"`、`<thumbnail :source="thumb(i)" />` 引用。同一界面里两种方式可以混用。

### 12. 使用方式（宿主应用接入）

以 openDitto 设置页为例，完整接入流程：

**第 1 步：引入模块**

```
// openDitto/go.mod（开发期用 go.work 或 replace 指向本地目录）
require github.com/xuejike/mygo-dsl v0.0.0
replace github.com/xuejike/mygo-dsl => ../mygo-dsl
```

**第 2 步：定义 ViewModel**

```go
type SettingsVM struct {
    Tab         int
    Capacity    float64
    OpenAtLogin bool
    LangIndex   int
    UpdateAuto  bool
    Ignore      []string
    IgnoreDraft string
    IgnoreInput ui.Handle
    app         *app
}

func (vm *SettingsVM) OnCapacityChanged()    { vm.app.applyCapacity() }
func (vm *SettingsVM) OnOpenAtLoginChanged() { vm.app.applyLogin() }
func (vm *SettingsVM) OnLangIndexChanged()   { vm.app.applyLanguage() }
func (vm *SettingsVM) CheckUpdate()          { go vm.app.checkUpdate(true) }
func (vm *SettingsVM) AddIgnore()            { vm.app.addIgnore() }
func (vm *SettingsVM) RemoveIgnore(i int)    { vm.app.removeIgnore(i) }
```

**第 3 步：写模板并内嵌**

```html
<!-- ui/settings.mgv -->
<template name="settings" theme="onevra">
  <column fill>
    <text-input v-model="ignoreDraft" bind="ignoreInput" :placeholder="t('settings.ignorePlaceholder')" />
    <button variant="outline" @click="addIgnore">{{ t('settings.ignoreAdd') }}</button>
    <row v-for="(rule, i) in ignore" gap="8">
      <text grow="1" single-line>{{ rule }}</text>
      <button variant="outline" @click="removeIgnore(i)">{{ t('settings.ignoreRemove') }}</button>
    </row>
    <row gap="8" align="center">
      <switch v-model="openAtLogin" hide-label />
      <text cursor="pointer" @click="toggle('openAtLogin')">{{ t('settings.login') }}</text>
    </row>
  </column>
</template>
```

```go
//go:embed ui
var uiFS embed.FS
```

**第 4 步：加载并渲染**

```go
func (a *app) initUI() error {
    a.settingsVM = &SettingsVM{app: a, Capacity: defaultCapacity}

    h := dsl.NewHost() // 只放非状态的东西
    h.Translate(i18n.T)
    h.Theme("onevra", theme.Apply)
    // 自定义组件已在各自包的 init() 里全局注册，main.go 只需 import _ "openditto/internal/uicomp"（见决策 14）

    doc, err := dsl.Load(uiFS, []string{"ui/panel.mgv", "ui/settings.mgv"},
        dsl.WithHost(h),
        dsl.WithViewModel("panel", a.panelVM),
        dsl.WithViewModel("settings", a.settingsVM),
        dsl.WithProvide(a)) // 组件声明的宿主依赖（如 ThumbSource）按类型从 a 注入
    if err != nil {
        return err // 错误含 文件:行:列，一次列出全部问题
    }
    a.ui = doc
    return nil
}

func (a *app) settingsView(c *ui.Context) { a.ui.Render(c, "settings") }
```

窗口创建时把 `settingsView`、`panelView` 作为视图回调传给 mygo。

**第 5 步：无窗口校验与测试**

- 命令行：`go run github.com/xuejike/mygo-dsl/cmd/mygo-dsl check -vm ./... ui/*.mgv`，通过反射 ViewModel 类型校验模板，不开窗口，错误以 `文件:行:列: 信息` 输出，适合放进 CI。
- 单元测试：`dsl.Load` 后用 `ui.Tester` 渲染视图并断言；直接改 ViewModel 字段即可模拟状态，调用 ViewModel 方法即可模拟动作。

**写一个新界面的最短路径**：定义一个 ViewModel 结构体 → 写 `.mgv` 模板，直接用字段名与方法名 → `WithViewModel` 绑定 → `Render` 接到窗口。`Load` 报错就按提示改名或补字段。

### 13. 独立预览工具（只看布局与样式，热更新）

预览以**库**的形式提供（包 `github.com/xuejike/mygo-dsl/preview`），项目把它引入自己的预览入口并注册自己的自定义组件，这样 `.mgv` 里用到的 `<recorder />` 等组件能被真实渲染。同时保留通用命令 `cmd/mygo-dsl-preview`（只是这个库的薄封装，不注册任何自定义组件，遇到自定义标签画占位框）。预览用来在开发时直接看 `.mgv` 的布局和样式，**不接任何 ViewModel、不执行任何业务逻辑**。

```
go run github.com/xuejike/mygo-dsl/cmd/mygo-dsl-preview ui/panel.mgv
go run github.com/xuejike/mygo-dsl/cmd/mygo-dsl-preview ./ui --view settings --size 680x480 --theme dark
```

**用法与行为：**

- 参数：一个或多个 `.mgv` 文件，或一个目录（加载其中全部 `.mgv`）。`--view` 指定初始视图，不给则取第一个；`--size 宽x高` 设窗口内容区尺寸（默认 680x480）；`--theme light|dark`；`--mock 文件.json` 指定可选的示例值。
- 从磁盘读取（`os.DirFS`），模板和引用到的 SVG/PNG 变化都会触发重载。
- 窗口内快捷键：`F5` 手动重载，`Ctrl+D` 切换亮暗主题，`Ctrl+]` / `Ctrl+[` 切换视图，`Ctrl+B` 显示或隐藏各节点边框（布局调试）。
- 不提供编辑能力，不保存任何东西。

**热更新：**

- 用 `fsnotify` 监听模板所在目录（含子目录里已被引用的资源）。编辑器保存常是"写临时文件再重命名"，所以监听目录而不是单个文件；事件做 100ms 防抖。
- 重载失败（语法错误、未知组件、资源缺失）时**保留上一次成功的界面**，并在窗口顶部叠加一条错误条，列出全部错误的 `文件:行:列: 信息`；修好后错误条自动消失。预览工具不会因为模板写错而退出。
- 重载成功后保留预览态：当前视图、主题、窗口大小、mock 值（含输入框里临时输入的内容、列表选中项）按名字保留。

**不含数据绑定逻辑，如何渲染：**

预览使用宽松模式（lenient）：加载器不要求 ViewModel 或 Host，所有标识符都解析为 **mock 值**，渲染器照常运行。

| 模板中的东西 | 预览时的表现 |
|---|---|
| 未知变量、字段、函数、动作 | 不报错，解析为 mock 值 |
| `{{ preview(i) }}`、`{{ rule }}` | 显示占位文本 `⟨preview(i)⟩`、`⟨rule⟩`，让文本宽度、换行、省略号可见 |
| `t('settings.title')` | 显示 key 本身 |
| `v-if`、`:when` 的条件含 mock 值 | 视为真，内容可见；`v-else` 分支因此不显示。需要看另一分支时在 mock 文件里写 `{"recording": false}` |
| `v-for` 的集合是 mock | 重复渲染 3 次（`--repeat N` 可改），`i` 为 0 到 N-1 |
| `<list source>` 是 mock | 渲染 5 个 `<item>`，第 1 项为选中态；`<empty>` 子树不显示（mock 里把 source 设为 `[]` 可看空态） |
| `v-model` | 每个名字有一个预览内存里的临时值，控件可输入、可点击，仅用于视觉反馈，不会触发任何动作 |
| `@click`、`@change` 等事件 | 不执行；在窗口右下角状态区记录"触发 click: removeIgnore(i)"，只用于确认点击目标对不对 |
| 自定义组件（项目预览入口已导入其组件包，全局注册生效） | 运行真实的 `Render`，属性为模板求值结果，事件回调替换为"只记录"（见 13.1） |
| 自定义组件（未注册，如用通用命令预览） | 画虚线占位框，显示标签名与已求值的属性 |
| `<shortcuts>` | 忽略 |
| `theme.*`、`.alpha()` | 真实主题，随亮暗切换 |
| 静态 SVG/PNG | 真实加载，随文件变化热更新 |

mock 值的运算规则：显示为 `⟨名字⟩`；作为条件为真；与任何值 `==` 为真、`!=` 为假；算术与成员访问、方法与函数调用的结果仍是 mock 值。这样模板里的 `settingsTab == 1`、`theme.space(a + 1)` 这类表达式不会让预览中断。

**可选的示例值文件**（`--mock`）：一个 JSON 对象，键是模板里用的名字，值覆盖对应 mock，用来预览特定状态，例如：

```json
{ "recording": false, "clips": [{"preview": "示例文本 1"}, {"preview": "示例文本 2"}], "query": "hello", "settingsTab": 2 }
```

mock 文件只提供**静态示例值**，不含表达式、函数或任何逻辑；写错的键被忽略并在状态区提示。

**实现要点：**

- 渲染器通过 `Resolver` 接口解析标识符、调用函数、触发事件。正式运行用 `ViewModelResolver`（反射绑定），预览用 `MockResolver`。这样预览与真实运行走同一条渲染路径，所见即所得。
- 加载器增加 `WithLenient()` 选项：跳过"名字必须存在""v-model 类型匹配""动作与函数分类"这类依赖 ViewModel 的校验，保留语法、组件、属性、资源路径校验。
- 预览库不依赖 openDitto，也不引用任何 ViewModel；通用命令只是 `preview.Run` 的一行封装。

#### 13.1 作为库引入项目：预览自定义组件

通用预览命令编译时不含项目的组件包，不认识项目里的自定义组件。解决办法是让预览成为库：项目写一个很小的预览入口，**导入自己的组件包即可**（组件在 `init()` 里已全局注册），然后用项目自己的构建方式运行。

**项目结构（以 openDitto 为例）**

```
openDitto/
  main.go                       # 应用入口
  ui/                           # .mgv 模板与资源
  internal/uicomp/              # 自定义组件（Recorder、Thumbnail ...），独立的包
  preview/
    main.go                     # 预览入口，十几行
    mygo.json                   # 预览应用自己的 mygo 配置
```

自定义组件放进独立的包 `internal/uicomp`，应用与预览入口各用一行空导入引入，不能留在 `package main`（别的 main 包 import 不到）。

**预览入口**

```go
// openDitto/preview/main.go
package main

import (
    "github.com/xuejike/mygo-dsl/preview"
    _ "openditto/internal/uicomp" // 导入即注册 Recorder、Thumbnail ...
)

func main() {
    preview.Run(preview.WithDir("../ui")) // 其余全用默认值
}
```

**运行**

```
cd openDitto
go tool mygo dev preview        # mygo dev 接受目录参数；preview 目录里有自己的 mygo.json
```

得到两层热更新：

- 改 `.mgv` 或资源：预览库自己的文件监听立即刷新，窗口不重启，临时输入保留。
- 改自定义组件的 Go 代码：`mygo dev` 检测到 Go 变更，自动重建并重新拉起窗口（它本来就这么工作，窗口回到原位）。

**组件在预览里的运行方式**

- 预览运行组件的真实 `Render`，因此组件的绘制效果可信。
- 组件上的事件回调字段（`On*`）被预览替换为只记录的空函数，组件调用 `OnDone("Ctrl+A")` 时状态区记录 `done("Ctrl+A")`，不会触达任何业务逻辑。
- 组件的宿主依赖（导出的接口字段，如 `Thumbs ThumbSource`）在预览里没有提供者，字段为 nil，因此组件 MUST 对依赖为空做兜底：`if t.Thumbs == nil { 画简化版本 }`。想让预览更接近真实，可以 `preview.WithProvide(fakeThumbs{})` 提供一个假实现，它按类型注入，与应用里 `dsl.WithProvide` 是同一机制。
- 可选：组件实现 `RenderPreview(c *ui.Context)` 时，预览调用它而不是 `Render`，用来画一份不依赖宿主的示例内容（如缩略图用占位位图）。没有这个方法就调用 `Render`，不需要任何配置。
- 兜底保护：预览中组件的 `Render` 若 panic（例如忘了判空），预览捕获它，在该位置画红色虚线框和错误信息，其他界面照常渲染，不退出。
- 内部状态（`focus` 之类）与实例规则同决策 14，热更新重载后按节点位置保留；组件代码变更导致重建时重置。

**与通用命令的关系**

- 通用命令 `mygo-dsl-preview`：不用写 Go 代码，适合只用内置组件的模板；遇到自定义标签画虚线占位框。
- 项目预览入口：多写十几行，换来真实的自定义组件预览。
- 两者共用同一个 `preview` 库，行为一致。

**预览库的选项**

| 选项 | 作用 | 是否必须 |
|---|---|---|
| `WithDir(path)` | 模板与资源目录，也可传文件列表 | 否，默认当前目录下的 `ui` 或当前目录 |
| `WithProvide(...)` | 提供假的宿主依赖，按类型注入组件的接口字段 | 否 |
| `WithSize(w, h)` | 窗口内容区尺寸 | 否，默认 680x480 |
| `WithMock(file)` | 示例值文件 | 否 |
| 命令行参数 | `--view`、`--theme`、`--repeat`、`--mock` 同样可用 | 否 |

未传的选项都有约定默认值；最短的预览入口是 `preview.Run()`（加一行 `import _ "组件包"`）。自定义组件不需要传给预览，导入包就注册了。预览入口加 `--components` 参数时，打印当前已注册的全部组件（标签、属性、事件、是否容器）后退出。

**备选：**

- 在 openDitto 里加一个"预览模式"启动参数：会带上全部业务依赖（数据库、剪贴板监听），且不能预览别的应用的模板。拒绝。
- 用浏览器渲染 HTML 近似预览：字体、布局、onevra 主题与真实 mygo 渲染不一致，预览不可信。拒绝。
- 监听用定时轮询 mtime：不需要依赖，但有延迟且空转；`fsnotify` 依赖小，选用。

### 14. 自定义组件注册：全局注册 + 约定优于配置

原则：**能从 Go 类型推出来的，一律不让人再写一遍；注册是全局的，导入即生效。** 组件包在 `init()` 里调用一次 `dsl.Register`，之后任何 `dsl.Load`（应用、预览、测试）都能用，类似 `database/sql` 的驱动注册。标签名、属性、事件、子节点、默认值、依赖都由类型推出，没有标签字符串、没有属性清单。

**注册**

```go
// internal/uicomp/recorder.go
package uicomp

func init() {
    dsl.Register(&Recorder{Height: 32}) // 全部配置：类型 + 默认值
}
```

使用方只需要导入组件包：

```go
// openDitto/main.go 和 openDitto/preview/main.go 里各一行
import _ "openditto/internal/uicomp"
```

- `dsl.Register(prototype, opts...)`：全局注册。出错（没有 `Render` 方法、类型名与已注册组件或内置组件重名、字段 tag 不合法）时 **panic**，信息含类型与包路径；`init()` 没有返回值，与 `database/sql.Register` 的做法一致。
- `dsl.TryRegister(...)`：返回 `error` 的版本，供测试使用。
- 唯一的可选配置：`dsl.As("key-recorder")` 改标签名，用于不同包里出现同名类型时避让。
- 注册表是进程级的，读写加锁；`Load` 在调用时取一份快照。注册应放在 `init()` 里，`Load` 之后的新注册只影响之后的 `Load`。
- 内置组件（`column`、`text`、`button` 等）也是在 `dsl` 包自己的 `init()` 里用同一个 `Register` 注册，没有第二套机制。

**约定表**

| 想要的效果 | 约定写法 | 配置量 |
|---|---|---|
| 注册 | `func init() { dsl.Register(&X{}) }` + 使用方 `import _ "pkg"` | 1 行 |
| 标签名 | 类型名转 kebab-case：`Recorder` → `<recorder>`，`KeyRecorder` → `<key-recorder>` | 0 |
| 属性 | 导出字段：`Height float64` → `height`，支持 `string`、`int`、`float64`、`bool`、`dsl.Color`、`[]float64`（如 `padding="16 18"`） | 0 |
| 默认值 | 注册时原型的初始值：`&Recorder{Height: 32}` | 0 |
| 必填属性 | 字段 tag `mgv:",required"` | 1 个 tag |
| 事件 | 以 `On` 开头、类型为 `func(...)` 的导出字段：`OnDone func(string)` → `@done` | 0 |
| 子节点 | 类型为 `dsl.Children` 的字段：有则组件是容器 | 0 |
| 双向绑定 | 字段 `Model *string`（或 `*bool`、`*int`、`*float64`）：模板写 `v-model` 时自动注入指针 | 0 |
| 句柄 | 字段 `Handle *ui.Handle`：模板写 `bind="x"` 时自动注入 | 0 |
| **宿主依赖** | **导出的接口类型字段**（不是属性类型、不是 `func`）：加载时按类型从 `Provide` 的对象里自动注入 | 0 |
| 渲染 | 实现 `Render(c *ui.Context)`，唯一必须写的方法 | 1 个方法 |
| 初始化 | 可选 `Init()`，实例创建时调用一次（依赖已注入） | 可选 |
| 隐藏字段 | 未导出字段（放内部状态）或 tag `mgv:"-"` | 0 |

**宿主依赖注入。** 全局注册发生在 `init()`，那时应用对象还不存在，所以依赖不能写进原型。约定改为：组件声明它需要什么（导出的接口字段），宿主在 `Load` 时提供。

```go
// 组件包里：只声明需要的能力，用小接口
type ThumbSource interface{ Thumb(id int64) *ui.Bitmap }

type Thumbnail struct {
    Size   float64     `mgv:",required"` // 属性：<thumbnail size="34">
    Id     int64       `mgv:",required"` // 属性：<thumbnail :id="item.id">
    Thumbs ThumbSource                    // 接口类型 → 依赖，自动注入，模板里没有这个属性
}
```

```go
// 宿主：Load 时提供
doc, err := dsl.Load(uiFS, files,
    dsl.WithViewModel("panel", a.panelVM),
    dsl.WithProvide(a))   // a 实现了 ThumbSource，按类型赋给所有需要它的组件
```

- 注入按"可赋值"匹配：提供的对象里第一个实现该接口的赋给字段；多个提供者都满足时，按 `WithProvide` 传入顺序取第一个。
- 应用里 `Load` 找不到某个依赖的提供者：报错，指出组件、字段、接口类型；字段带 `mgv:",optional"` 时留空。
- 预览里不提供宿主依赖：字段留空，组件 `Render` 必须对 nil 兜底（见 13.1），也可以用 `preview.WithProvide(fake)` 提供一个假的实现。

**示例 1：热键录制框（有事件、有内部状态）**

```go
type Recorder struct {
    Height   float64           // <recorder height="32">
    Hint     string            // <recorder :hint="...">
    OnDone   func(acc string)  // <recorder @done="applyShortcut">
    OnCancel func()            // <recorder @cancel="cancelRecording">

    focus ui.Handle            // 未导出：内部状态，跨帧保留
}

func init() { dsl.Register(&Recorder{Height: 32}) }

func (r *Recorder) Render(c *ui.Context) {
    // 原 recorderRow / captureRecording 的逻辑，直接用 r.Height、r.OnDone
}
```

```html
<recorder grow="1" @done="applyShortcut" @cancel="cancelRecording" />
```

`@done="applyShortcut"` 没写括号，组件调用 `OnDone("Ctrl+A")` 时，参数原样传给 ViewModel 的 `ApplyShortcut(acc string)`；写成 `@done="applyShortcut(slot)"` 则只用模板里写的参数，组件传出的参数丢弃。

**示例 2：缩略图（属性 + 依赖）**

```go
func init() { dsl.Register(&Thumbnail{}) }

func (t *Thumbnail) Render(c *ui.Context) {
    if t.Thumbs != nil {
        if b := t.Thumbs.Thumb(t.Id); b != nil {
            ui.Image(c, b).Size(t.Size, t.Size)
            return
        }
    }
    ui.Icon(c, imageIcon).FontSize(t.Size) // 依赖为空（预览）时的简化绘制
}
```

**示例 3：容器组件（带子节点）**

```go
type Card struct {
    Title string
    Body  dsl.Children   // 有 Children 字段，就是容器
}

func init() { dsl.Register(&Card{}) }

func (k *Card) Render(c *ui.Context) {
    ui.Column(c).Padding(10).Radius(8).Background(c.Theme().Surface).Children(func() {
        ui.Text(c, k.Title).Bold()
        k.Body()          // 在此位置渲染模板里的子节点
    })
}
```

```html
<card title="帮助"><text>{{ t('settings.ignoreHelp1') }}</text></card>
```

**示例 4：带 v-model 的输入类组件**

```go
type ShortcutBox struct {
    Model *string        // 模板写 v-model="shortcut" 时自动注入
    Label string
}
func init() { dsl.Register(&ShortcutBox{}) }
func (s *ShortcutBox) Render(c *ui.Context) { /* 读写 *s.Model */ }
```

```html
<shortcut-box label="主热键" v-model="shortcut" />
```

**示例 5：极简函数组件**

```go
func init() {
    dsl.RegisterFunc("badge", func(c *ui.Context, p dsl.Props) {
        ui.Text(c, p.String("text")).FontSize(11)
    })
}
```

属性靠 `p.String("text")`、`p.Float("size")` 读取，不做类型与未知属性校验。适合很小的组件；需要校验、事件、依赖时用结构体写法。

**示例 6：成套组件作为库发布**

```go
// 组件库包 mycomponents 里每个文件各自 init() 注册；使用方：
import _ "github.com/someone/mycomponents"
```

**运行规则**

- **实例化**：全局注册的是原型。每次 `Load`，按文档里的标签位置建立实例，由原型浅拷贝而来，再注入依赖；`v-for` 每次循环各有一个实例，跨帧保留，节点消失后回收，重新出现是新实例（`Init()` 再次调用）。
- **属性注入**：每帧渲染前，把求值后的属性写入实例字段，再调用 `Render`。
- **校验**：加载时按字段推导 schema：未知属性、类型不符、缺少必填属性、`v-model` 目标类型与 `Model` 字段不符、没有 `Children` 字段的组件带了子节点、依赖无提供者，都带行列。
- **找不到组件**：模板用了未注册的标签时，错误信息提示"是否忘了 `import _ "组件包"`"，并列出已注册的全部标签名。
- **测试隔离**：`dsl.WithoutGlobals()` 加载选项让一次 `Load` 忽略全局注册表，只用传入的 `Host.Components(...)`，便于测试里用假组件。`Host.Components` 仍可用于不想全局注册的场景；与全局同名时报错。
- **内置组件也用同一套**：schema 由结构体字段推出，不单独维护属性表。
- **预览**：预览入口导入组件包即可自动获得全部已注册组件，不需要再逐个传入（见 13.1）；通用命令 `mygo-dsl-preview` 编译时不含项目组件包，遇到自定义标签画虚线占位框。

**备选：**

- 每个 `Host`/`Load` 显式传入组件（上一版 `h.Components(...)`）：应用和预览入口各写一遍清单，漏一处就出现"应用里有、预览里没有"；全局注册后两处只需各导入一次包，且组件包新增组件无需改入口。
- 全局注册的代价：全局状态、测试之间会互相影响、注册顺序依赖包初始化。缓解：`TryRegister` 与 `WithoutGlobals` 供测试隔离；冲突在 `init()` 时立即 panic，不会拖到运行时。
- 显式注册 `h.Component("recorder", fn, dsl.Props{...})`：标签名、属性清单和类型与结构体重复，改字段还要同步改注册。拒绝。
- 在模板里声明组件 props（像 Vue 的 `defineProps`）：模板里出现 Go 类型信息，违背"模板只描述界面"。拒绝。
- 用 tag 配置全部（`mgv:"name=...,type=..."`）：只保留 `required`、`optional`、`readonly`、`-`、改名五种。
## Risks / Trade-offs

- [预览用 mock 值与真实数据差异大，布局在真实数据下仍可能溢出或错位] → 预览显示占位文本并可通过 mock 文件放入长文本；预览是布局辅助，不替代 openDitto 的 Tester 测试与手动验证。
- [预览入口是 mygo 应用，纯 `go run` 是否能直接开窗未验证] → `mygo dev [dir]` 已确认接受目录参数（`go tool mygo dev -h`），预览入口作为带自己 `mygo.json` 的子目录运行；实现前仍先做最小验证，不行则改用 `go tool mygo dev <dir>`。
- [约定过隐式，使用者不知道字段为何成了属性] → 加载错误信息写明推导来源（如"属性 height 来自字段 Recorder.Height"）；`mygo-dsl` 提供 `components` 子命令，列出已注册组件的推导结果（标签、属性、事件、是否容器）。
- [自写解析器可能有边界缺陷（引号内的 `>`、注释、`{{ }}` 内的 `<`）] → 解析器只支持严格子集并写足表驱动测试，不识别的语法直接报错而不是猜测。
- [用户误以为能用完整 Vue（`computed`、`v-show`、插槽）] → 校验遇到未支持的指令明确报错并给出支持列表；README 单列"与 Vue 的差异"。
- [解释执行每帧开销高于直接 Go 调用] → 预编译表达式、常量折叠、避免每帧分配；加基准测试，目标不劣于迁移前 1.2 倍（`perf_test.go` 已有基线）。
- [`ui.Tester` 和 mygo 链式 API 变动可能让渲染器映射失效] → 每个内置组件映射有单元测试；mygo 版本固定在 `go.mod`。
- [反射绑定把字段改名或删除的错误推迟到加载期，而不是编译期] → `Load` 一次性校验全部标识符并给出相近名字，`mygo-dsl check` 与单元测试覆盖；后续可换成 `go generate` 生成代码获得编译期检查。
- [自动变更通知的快照对比增加每帧开销] → 只对被 `v-model` 绑定的标量字段比较，数量以几十个计，开销可忽略。
- [方法命名决定是动作还是函数（有无返回值），容易误用] → 加载期校验：动作不能在表达式里使用，函数不能作为事件处理。
- [DSL 无函数，展示逻辑被迫塞进宿主函数，函数数量膨胀] → 约定"布局与样式在模板、数据与业务在 Go"；迁移完成后评估宿主函数数量。
- [名字拼写错误只在运行时发现] → 加载时对照 ViewModel 与 Host 校验所有标识符、动作名、组件名，`mygo-dsl check` 与 openDitto 单元测试都会执行。
- [同时重构界面与引入库，回归面大] → 分阶段迁移（先设置页，再面板），每阶段跑完整测试后再进入下一步。
- [onevra 组件有些行为（Switch 隐藏标签、Button 的 `Label` 无障碍名）需要对应属性] → schema 提供一一对应的属性（`hide-label`、`label`），缺的记为已知差距。

## Migration Plan

1. 建立 `mygo-dsl` module 与 `go.work`，实现解析器、表达式、校验，不接 UI。
2. 实现渲染器，覆盖设置页用到的组件（column、row、text、button、switch、tabs、number-input、text-input、scroll、divider）。
3. 迁移设置页，跑 `settings_tab_test.go` 等测试。
4. 实现独立预览工具（宽松加载、MockResolver、热更新），之后设计模板时即可直接预览。
5. 实现 list、shortcuts、自定义组件；迁移面板与列表行。
6. 删除 `main.go` 中旧绘制代码，更新测试入口，跑全量测试与 `perf_test.go`。
7. 回滚：每个阶段单独提交；如果阶段 3 或 4 的回归无法修复，可保留旧绘制函数并让 DSL 版本按开关启用，直到修复。

## Open Questions

- 文件扩展名 `.mgv` 是否合适？编辑器可手动关联为 Vue 或 HTML 以获得语法高亮。
- 是否需要开发期热重载？本变更不做。
- 托盘菜单是否也纳入 DSL？本变更排除。
- 预览工具里 `v-if` 条件默认全部为真是否合适？当前靠 mock 文件切换分支；如果觉得麻烦，后续可加窗口内的"条件开关面板"。
