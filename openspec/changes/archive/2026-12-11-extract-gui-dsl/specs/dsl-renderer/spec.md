## ADDED Requirements

### Requirement: 渲染入口
库 SHALL 提供渲染入口，接受 `*ui.Context` 与视图名，在当前帧内构建对应界面。同一已加载文档 MUST 可在多个窗口、多帧中重复渲染。

#### Scenario: 逐帧渲染
- **WHEN** 对同一视图连续渲染两帧，期间宿主变量值改变
- **THEN** 第二帧界面反映新值，无需重新加载文档

#### Scenario: 多窗口共用文档
- **WHEN** 面板和设置页两个窗口分别渲染不同视图
- **THEN** 两者互不影响，各自的焦点与滚动状态独立

### Requirement: 内置组件
渲染器 SHALL 内置以下标签并映射到 mygo `ui` 与 onevra `components`：`column`、`row`、`scroll`、`text`、`icon`、`image`、`divider`、`text-input`、`number-input`、`button`、`switch`、`tabs`、`list`。

#### Scenario: 布局属性
- **WHEN** `<column padding="16 24" gap="12" fill>`
- **THEN** 渲染出的容器内边距上下 16、左右 24，子项间距 12，并填满父容器

#### Scenario: 文本样式
- **WHEN** `<text font-size="11" :color="theme.textMuted" single-line>`
- **THEN** 渲染出的文本为 11 号字、次要色、单行显示

#### Scenario: 文本插值
- **WHEN** `<text>{{ t('settings.quickItem', i + 1) }}</text>` 且 `i == 0`
- **THEN** 显示翻译函数以参数 1 返回的文案

#### Scenario: 按钮样式
- **WHEN** `<button variant="outline" label="删除第 1 项">`
- **THEN** 渲染为 `components.ButtonOutline` 样式，无障碍名为指定 label

### Requirement: 条件渲染
渲染器 SHALL 支持 `v-if`、`v-else-if`、`v-else`，只渲染命中的分支。

#### Scenario: v-if 为假
- **WHEN** `v-if="recording"` 且 `recording` 为假
- **THEN** 该节点及其子树不出现在界面

#### Scenario: 切换 tab
- **WHEN** 三个兄弟节点分别为 `v-if="settingsTab == 1"`、`v-else-if="settingsTab == 2"`、`v-else`，`settingsTab` 为 1
- **THEN** 只渲染第一个

### Requirement: 循环渲染
渲染器 SHALL 支持 `v-for`，遍历 `range(n)` 或宿主注册的序列，循环变量在子树作用域内可用。

#### Scenario: 遍历 10 个槽位
- **WHEN** `<row v-for="i in range(10)">` 的子树引用 `i`
- **THEN** 子树渲染 10 次，`i` 依次为 0 到 9

#### Scenario: 空集合
- **WHEN** 序列长度为 0
- **THEN** 不渲染任何子节点，且不报错

### Requirement: 虚拟化列表
`<list>` SHALL 使用 `ui.List` 虚拟化，仅为可见项渲染 `<item>` 子树，且 MUST 使用宿主注册的 `ListSource` 提供项数、稳定 key、无障碍标签、选中指针与 `ui.ListState`。

#### Scenario: 只渲染可见项
- **WHEN** 列表有 1000 项而可见窗口显示 12 项
- **THEN** `<item>` 子树每帧渲染次数不超过可见项加缓冲项数，而非 1000

#### Scenario: 空列表占位
- **WHEN** 项数为 0 且 `<list>` 含 `<empty>` 子树
- **THEN** 渲染 `<empty>` 子树

### Requirement: 主题 token
表达式中的 `theme.*` SHALL 解析为当前 `ui.Context` 主题字段，颜色值 SHALL 支持 `.alpha(x)`，并提供常量 `transparent`。`<template theme="...">` SHALL 在渲染前调用宿主注册的主题应用函数。

#### Scenario: 引用主题色
- **WHEN** `:background="theme.accent.alpha(0.85)"`
- **THEN** 背景色为当前主题强调色，透明度 0.85

#### Scenario: 毛玻璃背景
- **WHEN** 根节点 `:background="vibrancy ? transparent : theme.background"` 且宿主值 `vibrancy` 为真
- **THEN** 根背景为透明

### Requirement: 运行时错误不崩溃
渲染期的表达式求值错误（如调用返回错误、类型不符）SHALL NOT 使进程 panic；渲染器 SHALL 记录一次带位置的日志，并以该属性的零值继续渲染该帧。

#### Scenario: 函数返回错误
- **WHEN** 表达式调用的宿主函数返回 error
- **THEN** 进程不 panic，日志含模板位置，该属性取零值

#### Scenario: 同一错误不刷屏
- **WHEN** 同一位置的同一错误在连续 100 帧出现
- **THEN** 日志中该错误只出现一次

### Requirement: 每帧开销
渲染器 SHALL 在加载阶段预编译表达式并折叠常量；稳态渲染中，每个节点 SHOULD NOT 产生与节点数成比例的堆分配。

#### Scenario: 基准测试
- **WHEN** 运行面板视图 200 个条目的渲染基准
- **THEN** 每帧耗时不高于迁移前直接 Go 实现的 1.2 倍
