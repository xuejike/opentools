## Context
mygo-dsl 的 ViewModel 是 Go 结构体，靠反射绑定，wasm 插件没有结构体可供反射，所以宿主提供动态 ViewModel（键值状态树）。模板不可信也无法越权：DSL 无赋值、无脚本、无函数定义。`mygo-dsl-plugin-ui-support` 已规划公开 `Resolver`、`dsl/ext`、模板内组件，但明确不含 `stack`、`key-capture`、`pointer-area`、`text-area` 的行号槽与 decorations。

## Goals / Non-Goals
**Goals:**
- 一次交互最多一次 wasm 调用，渲染帧不进入 wasm。
- 补丁只传变化的键。
- 插件之间的组件与状态互相不可见。

**Non-Goals:**
- 不做 `web` 模式（M5）。
- 不做声明式 `canvas`（候选）。
- 不做跨插件共享组件；组件库源码包是后续（M4）。

## Decisions
1. **用 `dsl/ext` 在宿主侧注册原语**：缺的原语由 openTools 自己用 `ext.Define` 注册到宿主，不强求并入 mygo-dsl 核心。
2. **派生值由插件算好写进状态**：模板只能用内置 `t`、`len`、`range`、`icon` 与 `theme.*`，不支持插件提供的有返回值函数。
3. **组件状态放 `$c/<实例ID>` 子树**：不同实例互不可见，也不能读写父级状态。
4. **组合组件加载期内联**：没有运行时实例，开销最小；有逻辑组件的实例按“父路径 + `:key`”标识。
5. **`text-area` 着色一次往返**：宿主上报可见范围，插件计算，回传 `decorations`；滚动期间保留上一次着色，不达标时给 `text-area` 增加内置词法着色这种纯原语能力。
6. **`state_set` 的数组局部更新先做整体替换加宿主 diff**，`$splice` 在 M3 实测后确认。

## Risks / Trade-offs
- mygo-dsl 进度不匹配 → 过渡方案见 Impact。
- 大列表补丁成本 → 虚拟化 + `$splice`。
- 组件滥用造成卡顿 → 深度 ≤ 16、节点 ≤ 5000、组件 ≤ 64、实例 ≤ 200、每实例状态 ≤ 16 KB。

## UI 参考

设计稿：`opentools/docs/UI.fig`（Figma 文件）。界面的布局、间距、配色与亮暗主题以设计稿为准；设计稿与文档描述不一致时，先确认再实现。

- 页面「02 插件界面」
  - 画板「dsl 模式 · 待办插件（dev）」
