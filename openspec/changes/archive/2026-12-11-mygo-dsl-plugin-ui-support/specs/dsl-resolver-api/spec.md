## ADDED Requirements
### Requirement: 公开 Resolver 接口
库 SHALL 导出 `dsl.Resolver`（`GetVar`、`CallFunc`、`CallAction`、`SetField`），宿主 MAY 自行实现，并通过 `WithResolver(view, r)` 绑定到视图。同一视图 MUST NOT 同时使用 `WithViewModel` 与 `WithResolver`。

#### Scenario: 用键值状态驱动模板
- **WHEN** 宿主实现的 Resolver 对 `query` 返回 `"hello"`，模板含 `<text>{{ query }}</text>`
- **THEN** 渲染出 `hello`，无需任何 Go 结构体

#### Scenario: 重复绑定
- **WHEN** 同一视图既传 `WithViewModel` 又传 `WithResolver`
- **THEN** `Load` 返回错误

### Requirement: 通用变更回调
Resolver MAY 实现 `ChangeNotifier`。当界面输入修改了 `v-model` 绑定的变量时，渲染器 SHALL 先调用 `SetField(name, value)`，再调用 `Changed(name, value)`；宿主自己修改状态 MUST NOT 触发 `Changed`。

#### Scenario: 输入框变更
- **WHEN** 用户在 `<text-input v-model="query">` 输入新内容
- **THEN** 依次调用 `SetField("query", 新值)` 与 `Changed("query", 新值)`

#### Scenario: 未实现 ChangeNotifier
- **WHEN** Resolver 不实现 `ChangeNotifier`
- **THEN** 只调用 `SetField`，不报错

### Requirement: Resolver 模式下的列表
`<list source="x">` 在 Resolver 模式下 SHALL 接受 `GetVar("x")` 返回的 `[]any`，并由渲染器自己保存 `ui.ListState`；`<item>` 内的 `i` 与 `item` 作用域保持不变。

#### Scenario: 大列表只渲染可见项
- **WHEN** `x` 含 1000 项
- **THEN** 每帧只渲染可见项的 `<item>`

#### Scenario: 空列表
- **WHEN** `x` 为空数组
- **THEN** 渲染 `<empty>` 子树

### Requirement: 位图句柄
`<image>` SHALL 支持 `:handle="表达式"`，与 `src` 二选一；宿主通过 `WithImageHandles(func(handle string) *ui.Bitmap)` 提供位图，未命中时渲染占位。

#### Scenario: 显示缩略图
- **WHEN** `<image :handle="it.thumb" width="40" height="40" />` 且宿主对该句柄返回位图
- **THEN** 渲染该位图

#### Scenario: 同时写 src 与 handle
- **WHEN** `<image src="./a.png" :handle="h" />`
- **THEN** 加载报错

#### Scenario: 句柄不存在
- **WHEN** 宿主对句柄返回 nil
- **THEN** 渲染占位框，不 panic，同一句柄只记录一次日志

### Requirement: 从 fs.FS 加载
`Load` SHALL 接受任意 `io/fs.FS`，包括由 `zip.Reader` 提供的文件系统，模板与引用的静态资源从同一 `fs.FS` 读取，路径不得越出该 FS 的根。

#### Scenario: zip 包内模板
- **WHEN** 把 `zip.Reader` 作为 `fsys` 传入 `Load`
- **THEN** 模板与其引用的 SVG、PNG 均能加载
