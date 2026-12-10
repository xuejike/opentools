## 1. 对齐与前置

- [x] 1.1 核对 `mygo-dsl-plugin-ui-support` 的交付：`dsl/ext`、公开 `Resolver`、模板内组件、`Document.Find`
- [x] 1.2 对照 `docs/05` 需求表，列出仍缺的扩展点并决定自建或回馈上游

## 2. PluginResolver 与状态树

- [x] 2.1 宿主状态树与 `PluginResolver`
- [x] 2.2 `state_set` 合并补丁、帧内合并、60 次/秒限流
- [x] 2.3 `$splice` 局部更新实测，确定最终协议
- [x] 2.4 `action`、`change`、`done` 事件与回声抑制

## 3. 模板加载

- [x] 3.1 从 `.otp` 的 `fs.FS` 加载，路径越界检查
- [x] 3.2 `WithoutGlobals()` 与原语白名单
- [x] 3.3 `image :handle` 与资源句柄
- [ ] 3.4 `features[].ui` 覆盖与 `ui.state/actions` 校验

## 4. 原语

- [x] 4.1 布局与输入类原语（`grid` `stack` `split` `select` `segmented` `slider` 等）
- [ ] 4.2 `rich-text`
- [ ] 4.3 `text-area`（虚拟化、`decorations`、`@viewport`、`@caret`、`@selection`、`gutter`）
- [ ] 4.4 `key-capture`、`pointer-area`
- [ ] 4.5 `menu`、`popover`、`tooltip`、`dialog`

## 5. 自定义组件

- [x] 5.1 命名空间解析与隔离
- [x] 5.2 组合组件加载期内联
- [x] 5.3 有逻辑组件实例：`mount/props/unmount`、`$c/<id>`、`ui.emit`、`target` 路由
- [x] 5.4 约束与递归检测
- [ ] 5.5 `otp check` 组件规则与 `--gallery`

## 6. 测试

- [x] 6.1 `ui.Tester` 无窗口渲染与快照
- [ ] 6.2 性能：补丁合并、大列表、10 万行 `text-area`

## 7. UI 对照

- [ ] 7.1 对照 `UI.fig` 的上述画板实现界面，逐画板截图与设计稿比对（含亮暗主题）
