## ADDED Requirements
### Requirement: mygo 基础组件全量映射
核心库 SHALL 在无前缀下提供 mygo `ui` 包中可声明式表达的全部组件，标签为构造函数名的 kebab-case：
布局 `column row grid box scroll scroll-both scroll-horizontal spacer divider toolbar split`；
表单 `form field fieldset`；
文本 `text rich-text link editable-text`；
输入 `text-input text-area search-field autocomplete token-field number-input decimal-input date-input time-input calendar color-picker color-well`；
选择 `checkbox checkbox-group switch toggle toggle-group segmented select combobox slider range-slider step-slider stepper rating`；
指示 `progress spinner meter badge avatar`；
按钮 `button primary-button menu-button popover-menu-button`；
浮层 `popover modal alert-dialog`；
折叠 `accordion accordion-item collapsible`；
导航 `tabs breadcrumbs sidebar sidebar-item sidebar-section tree tree-item find-bar`；
数据 `list table grid-view image icon`。

#### Scenario: 清单对账
- **WHEN** 运行 `mygo-dsl components`
- **THEN** 上述每个标签都出现，并标注对应的 mygo 构造函数

#### Scenario: 分栏
- **WHEN** `<split v-model="side"><first>…</first><second>…</second></split>`
- **THEN** 渲染可拖拽分栏，拖动后 `side` 更新；`vertical` 与 `percent` 属性选择对应的 mygo 变体

#### Scenario: 分段控件
- **WHEN** `<segmented v-model="tab" :labels="['A','B']" />` 并点击第二项
- **THEN** `tab` 为 1

#### Scenario: 区间滑块
- **WHEN** `<range-slider v-model:low="a" v-model:high="b" min="0" max="10" />`
- **THEN** 渲染区间滑块，两端分别回写 `a`、`b`

### Requirement: 通用属性
所有 mygo 基础组件 SHALL 支持通用属性 `tooltip`（映射 `Element.Tooltip`）、`disabled`（映射 `Element.Disabled`）、`hidden`，以及现有的布局与样式属性。

#### Scenario: 悬停提示
- **WHEN** `<icon src="./i.svg" tooltip="设置" />` 被悬停
- **THEN** 显示提示文字“设置”

#### Scenario: 禁用
- **WHEN** `<button :disabled="busy">` 且 `busy` 为真
- **THEN** 按钮不可点击

### Requirement: 多行文本框
`text-area` SHALL 支持 `v-model`、`monospace`、`read-only`、`lines`（最小、最大行）、`wrap`、`placeholder`，事件 `@change`、`@submit`；MUST NOT 提供 `gutter`、`decorations`、`@viewport`、`@caret`、`@selection`。

#### Scenario: 只读等宽
- **WHEN** `<text-area v-model="log" monospace read-only wrap="false" />`
- **THEN** 渲染只读、等宽、不换行的多行文本

#### Scenario: 不支持的属性
- **WHEN** 模板写 `<text-area decorations="d" />`
- **THEN** 加载报“未知属性 decorations”，并说明 mygo 的 TextArea 不提供该能力

### Requirement: 富文本
`rich-text` SHALL 接受 `:spans`，值为数组，每项含 `text` 与可选的 `color`、`bold`、`italic`、`underline`、`background`，映射到 `ui.Span`。未知字段 MUST 报错；渲染期出错 SHALL 回退纯文本并只记录一次。

#### Scenario: 着色文本
- **WHEN** `:spans` 含 `{text:"error", color:"danger"}` 与 `{text:" ok"}`
- **THEN** 渲染两段，第一段为危险色

#### Scenario: 未知字段
- **WHEN** span 含 `{text:"x", glow:true}`
- **THEN** 报错指出 `glow` 不是 Span 字段

### Requirement: 菜单项与按钮菜单
`menu-button` 与 `popover-menu-button` SHALL 接受子标签 `<menu-item label action disabled>` 与 `<menu-separator />`，用户选择时触发 `@select`，参数为该项 `action`。

#### Scenario: 选择菜单项
- **WHEN** 菜单含 `<menu-item label="复制" action="copy" />` 且用户选择它
- **THEN** 调用 `@select` 绑定的动作，参数为 `"copy"`

### Requirement: 表格
`table` SHALL 通过 `<column-def title width>` 声明列，用 `<cell>` 子槽对每个可见单元格渲染，作用域内有 `row` 与 `col` 索引。

#### Scenario: 两列表格
- **WHEN** 声明两个 `<column-def>` 与一个 `<cell>`，数据 1000 行
- **THEN** 只渲染可见行的单元格

### Requirement: 排除清单
核心库 MUST NOT 提供：`native-view`、`web-view`、`video`、`themed`、`overlay`、所有 `*Base` 构造、`TextBuffer` 变体、`back-button`、`forward-button`、`checkbox-state`、`radio-group`、`split-button`、`primary-split-button`，以及 mygo 没有的 `stack`、`key-capture`、`pointer-area`、`canvas`。使用时加载错误 SHALL 说明原因，并建议用 `dsl.Register` 提供 Go 组件。

#### Scenario: 使用 key-capture
- **WHEN** 模板写 `<key-capture />`
- **THEN** 报错“未知组件 key-capture：mygo 无对应控件，可用 dsl.Register 自行提供”

#### Scenario: 使用 web-view
- **WHEN** 模板写 `<web-view />`
- **THEN** 报错说明该组件需要 Go 平台对象，不由 DSL 提供
