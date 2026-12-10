## ADDED Requirements

### Requirement: 原语集合
宿主 SHALL 提供布局（`column` `row` `grid` `stack` `scroll` `split` `spacer` `divider`）、文本（`text` `rich-text`）、输入（`text-input` `number-input` `checkbox` `switch` `select` `segmented` `slider`）、列表（`list`）、反馈（`button` `progress` `tabs` `menu` `popover` `tooltip` `dialog`）、媒体（`icon` `image`）、底层输入（`key-capture` `pointer-area`）。宿主 MUST NOT 提供面向某个具体插件场景的高层组件。

#### Scenario: 原语无冒号
- **WHEN** 模板使用 `<split>` 标签
- **THEN** 解析为宿主原语

### Requirement: text-area
`text-area` SHALL 是受控的多行文本：`v-model` 全文，支持 `monospace`、固定行高、`wrap="off"`、`gutter`、只读、`decorations`（行/列范围加样式）、事件 `@viewport(from,to)`、`@caret`、`@selection`，并 MUST 内部虚拟化，支持不少于 10 万行。

#### Scenario: 可见范围
- **WHEN** 用户滚动到第 5000 行
- **THEN** 宿主投递 `viewport` 事件，`from`、`to` 覆盖可见行

#### Scenario: 着色
- **WHEN** 插件在状态里回传某行范围的 `decorations`
- **THEN** 该范围按指定样式（颜色、粗体、背景、波浪下划线）显示

#### Scenario: 滚动期间保留着色
- **WHEN** 快速滚动，新的 `decorations` 尚未到达
- **THEN** 宿主保留上一次着色，不闪烁成无着色文本

### Requirement: key-capture 与 pointer-area
`key-capture` SHALL 在获得焦点后上报原始按键（含修饰键）；`pointer-area` SHALL 上报点击、悬停、滚轮、拖拽。

#### Scenario: 录制快捷键
- **WHEN** `key-capture` 获得焦点，用户按下 `Ctrl+Shift+K`
- **THEN** 事件携带按键与修饰键信息

### Requirement: rich-text
`rich-text` SHALL 接受带样式的片段（颜色、粗细、斜体、下划线、背景）。

#### Scenario: 着色片段
- **WHEN** 状态提供三个带不同颜色的片段
- **THEN** 同一行内按各自颜色显示
