## Why
`list` 模式只能展示一串可选项。有表单、详情、多区域布局的插件需要 `dsl` 模式：插件包内带 `.mgv` 模板，宿主渲染，状态由 wasm 推送，用户操作回传。`docs/05-plugin-ui.md` 定义了动态 ViewModel、状态补丁、宿主原语与插件自定义组件。

## What Changes
- `PluginResolver`：把 mygo-dsl 的公开 `Resolver` 扩展点接到宿主状态树，支持 `v-model` 回写、动作事件、`<list>`、`<image :handle>`。
- 状态补丁：`state_set` 按 RFC 7386 合并，数组整体替换，`$splice` 局部更新；同一帧合并，超过 60 次/秒再合并后渲染。
- 事件：`action`、`change`、`done`，以及组件事件 `component.mount`、`component.props`、`component.unmount`、`viewport`；`action`/`change` 的可选 `target` 字段；导入 `ui.emit`。
- 模板加载：从 `.otp` 内的 `fs.FS` 读取，仅相对路径，不可越出包根，无网络；每次 `Load` 使用 `WithoutGlobals()` 加宿主原语白名单。
- 宿主原语：布局（`grid` `stack` `split` 等）、`rich-text`、输入控件、`text-area`（`decorations`、`@viewport`、`@caret`、`@selection`、虚拟化 ≥ 10 万行）、`key-capture`、`pointer-area`、`select`、`segmented`、`menu`、`popover` 等，通过 `dsl/ext` 注册。
- 插件自定义组件：`<component>`、命名空间 `<ns:name>`、props/emits/默认插槽；无状态的组合组件在加载期内联；有逻辑的组件以实例形式存在，状态位于 `$c/<id>`；限制深度、节点数、组件数、实例数。
- `ui.mode: dsl` 的 `features[].ui` 覆盖与 `ui.state/actions` 校验。

## Capabilities
### New Capabilities
- `dsl-plugin-resolver`: 动态状态树、补丁语义、事件、模板加载与隔离。
- `dsl-host-primitives`: 宿主原语集合与 `text-area` 行为。
- `plugin-custom-components`: 自定义组件声明、命名空间、实例、约束、校验与画廊。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增 `internal/ui/dsl`、`internal/plugin/host` 的 dsl 事件处理、`internal/ui/primitives`。
- 依赖 `opentools/openspec/changes/mygo-dsl-plugin-ui-support`（`dsl/ext`、公开 `Resolver`、模板内组件、i18n、渲染性能）。若其进度不匹配，按 `docs/05` 的过渡方案：先用 JSON 状态加少量固定布局，“有逻辑的组件”推迟到 M4。
- 依赖 `ot-wasm-runtime-abi`、`ot-host-api-permissions`。
