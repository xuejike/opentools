# 05 插件界面

界面描述统一使用 mygo-dsl 的 `.mgv` 模板（Vue 风格，设计见仓库外的 `opentools/openspec/changes/extract-gui-dsl/design.md`）。插件只提供逻辑与状态，**不绘制任何像素**，渲染由宿主完成。宿主自身的界面（面板、设置页）也用 `.mgv` 编写，与 openDitto 的迁移方式一致。

## 三种模式

| 模式 | 实现 | 资源 | 阶段 |
|---|---|---|---|
| `list` | 插件通过 `results` 返回 `[{id, title, desc, icon}]`，宿主用原生虚拟列表渲染（不走 DSL，保证搜索路径最快） | 极低 | M2 |
| `dsl` | 插件包内带 `.mgv` 模板，宿主加载并渲染；状态由插件推送，用户操作回传给插件 | 低 | M3 |
| `web`（可选） | 系统 WebView 加载 `assets/` 页面，经宿主桥与 wasm 通信 | 高，默认关闭 | M5 |

选择建议：结果是“一串可选项”用 `list`；有表单、详情、多区域布局用 `dsl`；只有移植现成网页应用才考虑 `web`。

## `list` 模式

- `ot_on_search({query})` 之后插件调用 `results([...])`；宿主在 1 帧内渲染。
- 选中某项：宿主投递 `{kind:"action", name:"select", args:[id]}`；回车默认触发 `select`，`Shift+Enter` 触发 `alt-select`（可选）。
- 每项可带 `actions: [{name, label}]`，在右侧快捷菜单中展示。

```json
[{ "id": "42", "title": "北京", "desc": "天气 18°C", "icon": "assets/city.png",
   "actions": [{ "name": "copy", "label": "复制" }] }]
```

## `dsl` 模式的数据流（MVVM）

mygo-dsl 的 ViewModel 是 Go 结构体，靠反射绑定；wasm 插件没有 Go 结构体可供反射，所以宿主为每个插件视图提供一个**动态 ViewModel**（键值状态树）。它对应 mygo-dsl 设计里的 `Resolver` 接口：正式运行用 `ViewModelResolver`，预览用 `MockResolver`，这里新增 `PluginResolver`。

```
插件 wasm ──state_set(补丁)──▶ 宿主状态树 ──▶ .mgv 模板（每帧渲染）
    ▲                                  │
    └── ot_on_event(action/change) ◀───┘  用户点击、输入、v-model 变更
```

| mygo-dsl 概念 | 插件侧对应 |
|---|---|
| 变量（字段） | 状态树中的键；插件用 `state_set` 写入，模板用 `{{ }}`、`:prop` 读取 |
| `v-model="query"` | 用户修改后宿主先更新本地状态树，再投递 `{kind:"change", name:"query", value}`（等价于 `On<字段>Changed`） |
| 动作 `@click="remove(i)"` | 投递 `{kind:"action", name:"remove", args:[i]}`，插件异步处理后再 `state_set` |
| 列表 `<list source="items">`、`v-for` | 状态树中的数组；大列表由 `ui.List` 虚拟化 |
| 函数（有返回值的方法） | **不支持由插件提供**。每帧同步跨 wasm 调用代价高且不确定；派生值（如预览文本）由插件算好写进状态。模板只能用内置 `t`、`len`、`range`、`icon` 与 `theme.*` |
| 自定义组件 | 插件**自带组件**：用 `<component>` 声明模板，可选配一个组件 ViewModel（本地状态、逻辑），**只在当前插件内可见并带命名空间**（引用写 `<ns:name>`）；宿主只提供原语，不再提供 recorder、line-sheet 这类高层组件，见下文“宿主原语”和“插件自定义组件” |
| 静态资源 `<icon src>` / `<image src>` | 路径相对模板，从 `.otp` 内的 `fs.FS` 读取；仅相对路径，不可越出包根，无网络（与 mygo-dsl 决策 11 一致） |
| 动态位图（如缩略图） | 状态里放资源句柄（插件写入私有目录的文件路径），模板用原语 `image :handle` 显示 |

### 状态补丁

`state_set` 接收 JSON 补丁，按键合并（RFC 7386 JSON Merge Patch 语义，`null` 删除键）；数组整体替换，大列表用 `{"$splice": [start, deleteCount, items...]}` 做局部更新（M3 实现时确认，必要时简化为整体替换 + 宿主 diff）。

```json
{ "query": "", "items": [{"id": 1, "preview": "hello"}], "selected": 0 }
```

### 要点

- **安全性**：DSL 无赋值、无脚本、无函数定义，只能引用状态和触发命名动作；模板本身不能执行逻辑，插件不可信也无法借模板越权。
- **性能**：动作是异步事件，一次交互最多一次 wasm 调用；渲染帧不进入 wasm。补丁只传变化的键。
- **预览与调试**：`otp dev` 直接复用 mygo-dsl 的预览库，用 `--mock` 示例值看布局，改 `.mgv` 热更新；改 wasm 则热重载实例（见 [08](08-plugin-development.md)）。
- **校验**：`otp check` 在打包前调用 `mygo-dsl check` 的宽松模式（不要求 ViewModel）；对照 `plugin.json` 的 `ui.state` / `ui.actions` 校验模板里的名字，拼写错误在打包期而不是运行期暴露。

## 宿主原语（内置组件）

宿主只提供**原语**：布局、文本、基础控件、虚拟化列表、图片与图标，以及几个必须由原生层完成的底层原语（多行编辑、键盘捕获、指针区域）。**更高层的组件一律由插件自己提供**（见下一节），宿主不会为某个具体插件场景增加专用组件。

| 类别 | 原语 | 说明 | 阶段 |
|---|---|---|---|
| 布局 | `column` `row` `grid` `stack` `scroll` `split` `spacer` `divider` | `split` 可拖拽分栏 | M3 |
| 文本 | `text` `rich-text` | `rich-text` 接受带样式的片段（颜色、粗细、斜体、下划线、背景），用于着色文本 | M3 |
| 输入 | `text-input` `number-input` `checkbox` `switch` `select` `segmented` `slider` | | M3 |
| 多行编辑 | `text-area` | 受控的多行文本：`v-model` 全文；`monospace`、固定行高、`wrap="off"`、行号槽（`gutter`）、只读；`decorations`（行/列范围 + 样式：颜色、粗体、背景、波浪下划线）；事件 `@viewport(from, to)`（可见行范围，用于按需计算着色）、`@caret`、`@selection`；内部虚拟化（≥ 10 万行） | M3 |
| 列表 | `list` | 虚拟化；`<item>` / `<empty>` | M3 |
| 反馈 | `button` `progress` `tabs` `menu` `popover` `tooltip` `dialog` | | M3 |
| 媒体 | `icon`（SVG）、`image`（包内路径，或 `:handle` 指向插件写入私有目录的位图） | | M3 |
| 底层输入 | `key-capture` `pointer-area` | `key-capture` 获得焦点后上报原始按键（含修饰键），用于快捷键录制；`pointer-area` 上报点击、悬停、滚轮、拖拽 | M3 |
| 绘制（候选） | `canvas` | 声明式绘制指令（线、矩形、路径、文字），用于图表；不承诺 | 候选 |

之前规划为“宿主官方组件”的几个，现在改由插件用原语自行实现：

| 原计划的官方组件 | 现在的做法 |
|---|---|
| `<recorder>`（热键录制框） | `key-capture` + 组件 ViewModel 里 20 行左右的按键拼接逻辑 |
| `<thumbnail>` | 直接用 `image :handle` |
| `<line-sheet>`（calc-pad） | `text-area`（等宽、行号槽、`decorations` 标错误）+ 右侧结果列，做成 calc-pad 自己的组件 `<calc:sheet>` |
| `<code-editor>`（json-tool） | `text-area` + 插件按 `@viewport` 计算可见行的着色，做成 `<json:editor>` |
| `<json-tree>`（json-tool） | `list`（虚拟化）+ 缩进行组件，做成 `<json:tree>` |
| `<split>` `<segmented>` | 原语 |

风险与应对：`text-area` 的着色需要“宿主上报可见范围 → 插件计算 → 回传 `decorations`”一次往返，首屏和快速滚动时可能先出现无着色文本再补上。应对：宿主在滚动期间保留上一次的着色、插件按可见范围上下各预算 2 页、对大文件分块；实测不达标时的退路是给 `text-area` 增加 **内置词法着色**（`language="json"`）这类**纯原语能力**，不是专用组件。
## 插件自定义组件

插件可以**自带组件**，不需要宿主提供高层组件。组件**只在当前插件内可见，并带命名空间**，不会与宿主原语、其他插件的组件冲突。代码一侧（组件 ViewModel、SDK 写法）见 [14 §6](14-sdk.md)。

### 两种组件

| 类型 | 组成 | 特点 |
|---|---|---|
| 组合组件 | 只有 `<component>` 模板 | **无状态**，输出只由 props 决定；加载期内联展开，没有运行时实例，开销最小；适合列表行、卡片、设置项 |
| 有逻辑的组件 | `<component>` 模板 + 一个组件 ViewModel（插件代码） | 有**本地状态**与动作（如悬停、展开、编辑中），有 `OnPropsChanged`/`OnMount`/`OnUnmount`；以**实例**形式存在，数量有上限 |

两者的边界：**不是原生渲染代码**。组件的渲染永远由宿主用原语完成，插件只提供模板和逻辑（wasm 不会被逐帧回调去绘制）。需要自定义绘制的（图表等）走将来的声明式 `canvas` 原语，不在本期。

### 声明

用 `<component>` 块，写在 `ui.templates` 列出的任意 `.mgv` 里（建议 `ui/components/*.mgv`，`templates` 支持通配符）：

```html
<!-- ui/components/todo-item.mgv -->
<component name="item" props="title:string, done:bool=false, index:int" emits="toggle, remove">
  <row padding="8 12" gap="8" align="center" radius="10"
       :background="done ? theme.surface : transparent">
    <icon :src="done ? './icons/check.svg' : './icons/circle.svg'" @click="emit('toggle', index)" />
    <text grow="1">{{ title }}</text>
    <slot />
    <button variant="ghost" @click="emit('remove', index)">{{ t('todo.remove') }}</button>
  </row>
</component>
```

使用（**必须带命名空间前缀** `todo:`）：

```html
<todo:item v-for="(it, i) in items" :key="it.id" :title="it.title" :done="it.done" :index="i"
           @toggle="toggle" @remove="remove">
  <text :color="theme.textMuted">{{ it.due }}</text>   <!-- 默认插槽 -->
</todo:item>
```

| 部分 | 规则 |
|---|---|
| `name` | 组件**短名**，`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`，≤ 32 字符；同一插件内唯一；声明时**不写命名空间** |
| `props` | `名字:类型[=默认值]`，逗号分隔；类型 `string` `int` `float` `bool` `color` `list` `any`；没有默认值即必填；≤ 16 个；props 在组件内**只读**。有组件 ViewModel 时可省略，由 ViewModel 字段推出（写了则必须一致） |
| `emits` | 组件可发出的事件名（≤ 8 个）；模板里用内置 `emit('事件', 参数…)`，ViewModel 里用 `Emit(...)`；**只会发给使用处的 `@事件` 处理器**，参数 ≤ 4 个 |
| 默认插槽 | `<slot />` 至多一个；没有具名插槽、作用域插槽 |
| 组件内可用的名字 | props、本地状态（有 ViewModel 时）、内置函数（`t` `len` `range` `icon`）、`theme.*`、`emit`；**看不到插件状态树**，需要什么必须通过 props 传入 |
| 样式 | 没有作用域样式；调用处不能覆盖内部样式（要定制就加 prop） |

### 命名空间与可见范围

| 规则 | 说明 |
|---|---|
| 命名空间 | 每个插件有一个命名空间 `ns`，默认取插件 ID 最后一段（`dev.example.todo` → `todo`），可用 `plugin.json` 的 `ui.namespace` 修改；格式 `^[a-z][a-z0-9]{1,15}$`；保留字：`ot` `mgv` `host` `official` `plugin` `app` |
| 引用写法 | 一律 `<ns:name>`。**宿主原语没有冒号**，所以宿主将来新增任何原语，都不会与插件组件重名 |
| 解析顺序 | 无冒号标签 → 宿主原语；带 `ns:` 的标签 → `ns` 必须等于**当前插件的命名空间**，再到本插件声明的组件里找。其他命名空间一律报错：“命名空间 xxx 不属于当前插件，插件之间不能互相使用组件” |
| 隔离方式 | 每个插件的模板单独 `Load`，组件注册表属于该次 `Load` 的 `Document`；不进入 mygo-dsl 的全局注册表，不会泄漏到别的插件 |
| 完整名 | 日志、控制台时间线、错误信息里显示 `插件ID/ns:name`，如 `dev.example.todo/todo:item` |
| 不支持 | 跨插件共享组件、导入其他插件的组件。若将来需要，要用显式依赖声明（`ui.imports`）和更严格的版本、权限规则另行设计，**不在本期范围**。组件复用通过“组件库源码包”解决，见下文 |

### 实例与数据流（有逻辑的组件）

```
父模板出现 <todo:item :key="…">          插件（wasm）
  宿主 ──component.mount {id, name, props}──▶ SDK 创建组件 ViewModel 实例（OnMount）
  宿主 ──component.props {id, props}───────▶ 写入 prop 字段（OnPropsChanged），状态差异自动提交
  界面事件 ──action {target:id, name}──────▶ 路由到该实例的方法
  组件 Emit ──call ui.emit {target,name,args}──▶ 宿主转投给父级的 @事件 处理器（一个普通 action）
  父模板不再渲染 ──component.unmount {id}──▶ SDK 释放实例（OnUnmount）
```

- 实例由“父路径 + `:key`”标识；`v-for` 里请写 `:key`，否则按下标，重排时本地状态会错位。
- 组件本地状态保存在宿主状态树中**该实例的子树**（`$c/<实例ID>`），不同实例互不可见，也不能读写父级状态。
- ABI 的变化见 [04](04-wasm-abi.md#组件实例)。

### 约束（防止滥用与卡顿）

| 项 | 限制 |
|---|---|
| 嵌套深度 | ≤ 16 层 |
| 递归 | **禁止**：加载时静态检测，组件直接或间接引用自己即报错（树形数据请用扁平列表加缩进行组件，见 json-tool 的 `<json:tree>`） |
| 每个视图展开后的节点数 | ≤ 5000（含组件内部节点） |
| 每个插件声明的组件数 | ≤ 64 |
| 有逻辑组件的实例数 | 每个插件 ≤ 200 个实例，每个实例状态 ≤ 16 KB；大列表请用无状态的组合组件 |
| 求值开销 | 组合组件在加载期内联展开，props 作为作用域变量，没有运行时调用开销 |

### 开发与校验

- **`otp check`**：
  - 名字：重复声明、短名格式、命名空间保留字。
  - 使用：未声明的组件、不属于当前插件的命名空间、缺少必填 prop、未知 prop、prop 字面量类型不符、`@事件` 不在 `emits` 里、插槽用法错误、`v-for` 里缺 `:key`（警告）。
  - 结构：组件环、嵌套深度、节点数估算；声明了但没用到的组件给警告；ViewModel 与模板声明不一致。
- **画廊预览**：`otp dev --ui-only --gallery` 单独渲染每个组件，示例 props 取自 `ui/mock.json` 的 `components` 段，同时展示多组 props（空、长文本、边界值），亮/暗主题切换；`emit` 只在状态区记录，不执行。

```json
{
  "components": {
    "todo:item": [
      { "title": "写设计文档", "done": false, "index": 0 },
      { "title": "一条特别特别长的待办……", "done": true, "index": 1 }
    ]
  }
}
```

- 控制台时间线里组件相关事件显示完整名；报错时带“组件完整名 + 使用处的文件:行:列”。

### 组件复用：组件库源码包（M4）

宿主不提供高层组件，但**官方可以发布组件库源码包**（例如 `@opentools/ui`，含 `key-recorder`、`thumbnail-grid`、`code-view`、`tree-view` 等，全部基于原语实现）。`otp add ui/key-recorder` 把所选组件的模板与 ViewModel 代码**复制进你的插件**（`ui/components/vendor/`），命名空间仍是你自己的（`<todo:key-recorder>`），版本锁定、随插件一起打包签名。好处：仍然满足“只在当前插件可见”，宿主不增加任何组件；代价：每个插件各带一份代码（体积与内存自负）。
## 对 mygo-dsl 的需求（需与其设计对齐）

| 需求 | 现状 | 备注 |
|---|---|---|
| 动态 ViewModel（`Resolver` 对外可实现） | 设计里 `Resolver` 为内部接口 | 需作为公开扩展点；用于 `PluginResolver` |
| 加载自 `fs.FS`（含 zip 内文件） | 已支持 `fs.FS` | 直接用 `zip.Reader` 包装 |
| 变更回调通用化 | 现为 `On<字段>Changed` 方法 | 需要按字段名回调的通用钩子 |
| 插件加载只开放原语 | 全局 `dsl.Register` + `WithoutGlobals()` | 插件加载用 `WithoutGlobals()` + 宿主原语白名单 |
| **新增原语** | 现有内置组件不含 `rich-text`、`text-area`（带 `decorations`/`@viewport`）、`key-capture`、`pointer-area`、`split`、`select`、`segmented`、`menu`、`popover` 等 | 宿主原语表见上；这是宿主不再提供高层组件的前提 |
| **模板内组件**（`<component>`、props/emits、默认 `<slot />`、`emit(...)` 内置、`ns:name` 标签、每次 `Load` 局部注册、静态环检测、深度/节点/组件数上限、画廊预览） | 设计里没有；其“非目标”还写着不做插槽 | 需新增。**与 mygo-dsl 现有非目标冲突**：若不接受插槽，退一步只做 props + emits；若连模板内组件都不接受，则本节作废，插件只能用原语 |
| **组件实例的作用域状态**（`PluginResolver` 支持 `$c/<实例ID>` 子树、实例 mount/unmount 回调） | 设计里没有 | 有逻辑的组件依赖它；无逻辑的组合组件不依赖 |

mygo-dsl 仍在开发，M3 开始前需确认以上扩展点；若进度不匹配，M3 先以插件 JSON 状态 + 宿主内置少量固定布局过渡（不影响 `list` 模式），并把“有逻辑的组件”推迟到 M4。