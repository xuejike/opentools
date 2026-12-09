# 05 插件界面

界面描述统一使用 mygo-dsl 的 `.mgv` 模板（Vue 风格，设计见仓库外的 `openspec/changes/extract-gui-dsl/design.md`）。插件只提供逻辑与状态，**不绘制任何像素**，渲染由宿主完成。宿主自身的界面（面板、设置页）也用 `.mgv` 编写，与 openDitto 的迁移方式一致。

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
| 自定义组件 | 插件不能注册 Go 组件。由宿主提供一组官方组件（如热键录制框 `<recorder>`、缩略图 `<thumbnail>`），插件按标签使用 |
| 静态资源 `<icon src>` / `<image src>` | 路径相对模板，从 `.otp` 内的 `fs.FS` 读取；仅相对路径，不可越出包根，无网络（与 mygo-dsl 决策 11 一致） |
| 动态位图（如缩略图） | 状态里放资源句柄，由宿主官方组件 `<thumbnail>` 读取插件存放的数据 |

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

## 宿主官方组件（供插件模板使用）

| 标签 | 作用 | 阶段 |
|---|---|---|
| 内置：`column` `row` `text` `button` `switch` `text-input` `number-input` `list` `tabs` `divider` `scroll` `icon` `image` | mygo-dsl 内置组件 | M3 |
| `<recorder>` | 热键录制框，事件 `@done(acc)` | M3 |
| `<thumbnail>` | 显示由插件存放的位图（属性 `:handle`、`size`） | M3 |
| `<line-sheet>` | 逐行结果的多行等宽编辑器（左输入、右结果、错误下划线、500 行虚拟化），供 [calc-pad](plugins/calc-pad.md) 使用 | M3 |
| `<code-editor>` | 多行等宽代码编辑器：行号、语法着色（`language=\

官方组件通过 mygo-dsl 的全局 `dsl.Register` 在宿主 `init()` 注册；插件模板用 `WithoutGlobals()` 加载并只开放白名单组件，插件不能引入新组件。

## 对 mygo-dsl 的需求（需与其设计对齐）

| 需求 | 现状 | 备注 |
|---|---|---|
| 动态 ViewModel（`Resolver` 对外可实现） | 设计里 `Resolver` 为内部接口 | 需作为公开扩展点；用于 `PluginResolver` |
| 加载自 `fs.FS`（含 zip 内文件） | 已支持 `fs.FS` | 直接用 `zip.Reader` 包装 |
| 变更回调通用化 | 现为 `On<字段>Changed` 方法 | 需要按字段名回调的通用钩子 |
| 官方组件由宿主注册 | 全局 `dsl.Register` | 校验按注册表执行 |
| 禁止插件使用未白名单组件 | 全局注册表 | 插件加载用 `WithoutGlobals()` + 宿主白名单 |

mygo-dsl 仍在开发，M3 开始前需确认以上扩展点；若进度不匹配，M3 先以插件 JSON 状态 + 宿主内置少量固定布局过渡（不影响 `list` 模式）。
