# 04 WASM 接口（ABI v1）

核心 WASM 模块 + WASI preview1 + 自定义导入模块 `opentools`。不使用 Component Model（wazero 暂不支持）。

## 模块形态

- **Reactor 模块**（无 `main`、不退出）：实例化后由宿主调用 `_initialize`（如导出），再调用下方导出函数。
- Go 1.24+：`GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared`，用 `//go:wasmexport` 标注导出。
- TinyGo：`-target=wasip1 -buildmode=c-shared`（需版本支持 `wasmexport`，M2 开工前核实并记录最低版本）。
- Rust：`wasm32-wasip1`，`crate-type = ["cdylib"]`，导出用 `#[unsafe(no_mangle)] pub extern "C" fn`。
- AssemblyScript（可选）：`export function` 直接导出。
- dev 时的 native 后端不走本 ABI 的导入/导出，而是用同源消息的管道传输，见 [12](12-local-dev-workflow.md)。

## 导出（插件实现，宿主调用）

| 导出 | 签名 | 作用 |
|---|---|---|
| `ot_api_version` | `() → i32` | 返回插件编译所用 ABI 版本（可选，缺省取 manifest 的 `apiVersion`） |
| `ot_alloc` | `(size: i32) → ptr: i32` | 分配 `size` 字节，宿主向其中写入数据 |
| `ot_free` | `(ptr: i32)` | 释放宿主让插件分配的缓冲 |
| `ot_on_enter` | `(ptr, len) → i32` | 指令触发。JSON：`{code, type, payload}` |
| `ot_on_search` | `(ptr, len) → i32` | 子输入框内容变化（`list` 模式）。JSON：`{query}` |
| `ot_on_event` | `(ptr, len) → i32` | 事件。JSON：`{kind, name, args, value, id}`，见下 |
| `ot_on_exit` | `() → i32` | 面板隐藏 |

返回值：`0` 成功；非 0 为插件自定义错误码，宿主记录日志，不影响实例存活。

### `ot_on_event` 的 `kind`

| kind | 含义 | 字段 |
|---|---|---|
| `action` | `.mgv` 里 `@click` 等触发的命名动作 | `name`、`args` |
| `change` | `v-model` 绑定的状态被界面修改 | `name`、`value` |
| `done` | 异步宿主调用完成 | `id`（对应调用返回的 handle） |
| `clipboard.change` | 剪贴板变更（后台插件） | 各格式摘要，见 [06](06-host-api.md) |
| `shortcut` | 插件注册的全局快捷键触发 | `name` |
| `timer` | `ot.timer` 到期 | `name` |
| `window.shown` / `window.hidden` | 面板显示/隐藏 | 无 |

## 组件实例

插件自带的“有逻辑的组件”（[05](05-plugin-ui.md#插件自定义组件)）以实例形式存在，ABI 为此做了最小扩展，其余机制不变：

| 项 | 说明 |
|---|---|
| 事件 `component.mount` | `{id, ns, name, key, props}`：该组件的一个实例首次出现，SDK 据此创建组件 ViewModel |
| 事件 `component.props` | `{id, props}`：调用处的属性值变化（只传变化的键） |
| 事件 `component.unmount` | `{id}`：实例不再渲染，SDK 释放 |
| `action` / `change` 事件新增可选字段 `target` | 组件内部的点击、`v-model` 变更带上实例 `id`，SDK 路由到该实例；没有 `target` 即属于视图根 ViewModel |
| 事件 `viewport` | `{target, from, to}`：`text-area` 的可见行范围（`@viewport`），用于按需计算着色 |
| 导入方法 `ui.emit` | `call("ui.emit", {target, name, args})`：组件发出事件，宿主转投给**父级模板里对应的 `@事件`**（表现为父级的一个普通 `action` 事件） |
| `state_set` 的 `target` | 补丁作用于该实例的本地状态子树 `$c/<id>` |

没有 `target` 的事件与补丁与此前完全一致；不使用组件的插件不受影响。
## 导入（宿主实现，模块名 `opentools`）

| 导入 | 签名 | 作用 |
|---|---|---|
| `call` | `(method_ptr, method_len, args_ptr, args_len) → handle: i64` | 通用宿主调用。方法名如 `"db.query"`，参数为 JSON |
| `result` | `(handle: i64, buf_ptr, buf_cap) → n: i32` | 取回结果，见下 |
| `state_set` | `(ptr, len)` | 提交状态补丁（JSON，`dsl` 模式）；补丁可带 `target`（组件实例 ID），不带则作用于视图根状态 |
| `results` | `(ptr, len)` | 提交搜索结果列表（`list` 模式） |
| `log` | `(level, ptr, len)` | 日志，进入宿主日志文件 |

选择“一个通用 `call` + JSON”而非为每个 API 定义导入函数：新增 API 不改 ABI，各语言 SDK 只需包装一个函数。

## 内存与编码

- 所有字符串/JSON 为 **UTF-8**，用 `(ptr, len)` 传递，不以 `\0` 结尾。
- **宿主 → 插件**：宿主调用 `ot_alloc(len)` 取得缓冲，写入数据，再把 `(ptr, len)` 传给 `ot_on_*`；插件在函数返回前或之后用 `ot_free` 释放（约定：`ot_on_*` 返回后由宿主调用 `ot_free`，插件不得保留指针，需要的话自行拷贝）。
- **插件 → 宿主**：插件传入自己内存里的 `(ptr, len)`，宿主立即拷贝，返回后插件即可复用。
- **结果取回**：`result(handle, buf, cap)` 返回实际字节数 `n`；`n > cap` 表示缓冲不足，插件按 `n` 重新分配后再调用一次（结果在 handle 上保留至下一次 `call` 或 `ot_on_*` 返回）。`n < 0` 表示 handle 无效。
- 大对象（图片、大文本）不通过 JSON 往返：宿主写入文件，向插件返回路径句柄（见 06 的 `ot.fs`），插件按需用 WASI 文件或 `ot.fs.read` 分块读取。

## 同步与异步

- `call` 对**同步方法**（`db.*`、`text.*`、`app.*`、`clipboard.readText` 等本地且快速的操作）立即得到结果，`handle` 可直接 `result`。
- 对**异步方法**（`net.fetch`、`fs.*`、`system.openWith` 等可能阻塞的操作），`call` 立即返回 `handle`，完成后宿主投递 `ot_on_event({kind:"done", id:handle})`，插件再 `result(handle)` 取结果。
- 方法是同步还是异步写在 [06](06-host-api.md) 的方法表里，插件 SDK 把异步方法封装为回调或 `async/await` 风格。
- 插件不阻塞，宿主不为插件开线程；wasm 内没有线程。

## 错误格式

`result` 取回的 JSON 统一为：

```json
{ "ok": true,  "data": { } }
{ "ok": false, "error": { "code": "permission_denied", "message": "缺少权限 net:api.example.com" } }
```

`code` 取值：`permission_denied`、`invalid_argument`、`not_found`、`timeout`、`limit_exceeded`、`unsupported`、`internal`。

## 资源限制

| 项 | 限制 |
|---|---|
| 线性内存 | `memoryMB`（`WithMemoryLimitPages`），超出分配即 trap |
| 单次调用时长 | 默认 3 s（`WithCloseOnContextDone`），超时终止实例 |
| 单个 JSON 消息 | 4 MB |
| `state_set` 频率 | 同一帧内合并；超过 60 次/秒的补丁合并后再渲染 |
| `call` 频率 | 每插件 1000 次/秒，超出返回 `limit_exceeded` |

## 版本协商

- `apiVersion` 为整数，向后兼容的新增（新方法、新事件、新字段）不升版本；破坏性变更才升。
- 宿主支持 `[min, current]` 范围，超出范围拒绝安装并提示升级宿主或插件。
- 未知的 `call` 方法返回 `unsupported`，插件应据此降级；SDK 提供 `ot.has("method")` 能力探测。
