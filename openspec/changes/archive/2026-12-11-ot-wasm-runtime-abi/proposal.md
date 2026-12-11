## Why
插件是 wasm，宿主必须能安全、快速地加载它并与它通信。`docs/04-wasm-abi.md` 定义了 ABI v1，`docs/03-plugin-model.md` 定义了生命周期，`docs/05-plugin-ui.md` 定义了 `list` 模式。这是 M2 的核心，也是首批官方插件验证 ABI 的前提。

## What Changes
- `internal/plugin/host`：基于 wazero 的运行时，懒加载、磁盘编译缓存、每插件单线程实例、串行调用。
- ABI v1：导出（`ot_alloc` `ot_free` `ot_on_enter` `ot_on_search` `ot_on_event` `ot_on_exit` `ot_api_version`）与导入（`call` `result` `state_set` `results` `log`），WASI preview1 只挂载 `/assets` 与私有数据目录。
- 内存与编码：UTF-8、`(ptr,len)`、`result` 缓冲协商、4 MB 消息上限。
- 资源限制：线性内存、单次调用 3 s 超时、`call` 每秒 1000 次、`state_set` 帧内合并。
- 生命周期：命中时加载、隐藏时冻结、空闲 30 s 卸载、崩溃处理。
- 版本协商：`apiVersion` 范围、`ot.has(method)` 能力探测、未知方法返回 `unsupported`。
- `list` 模式：`results` 提交列表，选择与快捷操作事件，原生虚拟列表渲染。

## Capabilities
### New Capabilities
- `wasm-host-runtime`: wazero 实例管理、懒加载、缓存、限制、生命周期。
- `wasm-abi-v1`: 导出导入、内存约定、错误格式、版本协商。
- `plugin-list-mode`: `list` 模式的搜索、结果、选择与快捷操作。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增 `internal/plugin/host`、面板的 `list` 渲染。
- 依赖 `ot-plugin-manifest-matching`（清单与指令表）。
- 宿主 API 的具体方法在 `ot-host-api-permissions`；本变更只提供 `call` 分发的挂接点。
