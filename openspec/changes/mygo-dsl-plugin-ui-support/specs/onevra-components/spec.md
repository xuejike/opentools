## ADDED Requirements
### Requirement: 独立的扩展库
onevra 组件 SHALL 位于独立 Go module `github.com/xuejike/mygo-dsl-onevra`，依赖 `mygo-dsl`、`mygo`、`onevra/source`；导入该包即在 `init()` 中声明命名空间 `onevra` 并注册第一批组件。

#### Scenario: 导入启用
- **WHEN** 宿主 `import _ "github.com/xuejike/mygo-dsl-onevra"`
- **THEN** 模板中的 `onevra:` 标签可用

#### Scenario: 不导入
- **WHEN** 宿主只依赖 `mygo-dsl`
- **THEN** 构建产物不包含 onevra

### Requirement: 第一批 onevra 组件
扩展库 SHALL 提供下列 `onevra:` 标签，映射到 onevra `components` 同名组件：
操作与导航 `button icon-button toggle-button hold-to-confirm menu context-menu tabs breadcrumbs sidebar sidebar-item sidebar-section`；
文本输入 `text-box tag-input text rich-text`；
选择与数值 `checkbox switch radio select number-input slider rating calendar calendar-picker time-picker color-picker color-view`；
反馈与浮层 `dialog alert-dialog popover tooltip toasts badge progress progress-ring spinner skeleton stepper`；
布局 `accordion collapsible split scroll-view scroll-edge-bar`；
内容 `avatar image image-compare file-icon list grid-view tree tree-item table table-virtualized`。

#### Scenario: 按钮变体
- **WHEN** `<onevra:button variant="outline" @click="save">保存</onevra:button>`
- **THEN** 渲染 onevra 的描边按钮，点击调用 `save`

#### Scenario: 单选
- **WHEN** `<onevra:radio v-model="size" value="m" label="中" />`
- **THEN** `size` 为 `"m"` 时该项选中，点击后 `size` 变为 `"m"`

#### Scenario: 文本框
- **WHEN** `<onevra:text-box v-model="note" multiline leading-text="#" />`
- **THEN** 渲染多行文本框，带前缀 `#`，输入回写 `note`

#### Scenario: 对话框
- **WHEN** `<onevra:dialog v-model="open" title="确认">…</onevra:dialog>` 且 `open` 为真
- **THEN** 渲染对话框，关闭后 `open` 回到假

#### Scenario: 提示包裹
- **WHEN** `<onevra:tooltip text="设置"><icon src="./i.svg" /></onevra:tooltip>` 的图标被悬停
- **THEN** 显示 onevra 样式的提示“设置”

#### Scenario: 虚拟化表格
- **WHEN** `<onevra:table-virtualized>` 的数据为 1 万行
- **THEN** 只渲染可见行

### Requirement: 与 mygo 同名组件的区分
`onevra:` 与无前缀标签即使同名（如 `select`、`slider`、`tabs`），也 SHALL 是各自独立的组件与属性集合；使用不属于该命名空间的属性 MUST 报错。

#### Scenario: 属性不通用
- **WHEN** 对 `<onevra:tabs>` 写 mygo `tabs` 才有的属性
- **THEN** 加载报“未知属性”，并提示该属性属于无前缀组件

### Requirement: compat 包
扩展库 SHALL 提供 `compat` 包，导入后无前缀的 `button`、`switch`、`tabs`、`number-input` 解析到 onevra 实现，以保持 openDitto 的现有外观；`WithoutGlobals()` 加载 MUST NOT 受其影响。

#### Scenario: openDitto 不改模板
- **WHEN** openDitto 导入 `compat` 并加载现有 `ui/*.mgv`
- **THEN** 渲染结果与迁移前一致，现有 `ui.Tester` 测试全部通过

#### Scenario: 不导入 compat
- **WHEN** 只导入 `mygo-dsl-onevra`
- **THEN** `<button>` 渲染 mygo 的按钮，`<onevra:button>` 渲染 onevra 的按钮

### Requirement: 第二批组件不在本变更实现
`settings`、`honeycomb`、`card-stack`、`carousel`、`floating-button-group`、`avatar-group`、`pixel-grid`、着色器背景、命令面板、图表、关系图、树图、流程图、手势、对话 SHALL NOT 在本变更中实现；使用时加载错误 SHALL 说明“后续批次”。

#### Scenario: 使用未实现的组件
- **WHEN** 模板写 `<onevra:chart />`
- **THEN** 报错“onevra:chart 属于后续批次，尚未提供”
