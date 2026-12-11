## Context
wazero 不支持 Component Model，所以用核心 wasm + WASI preview1 + 自定义导入模块 `opentools`。TinyGo 的 `wasmexport` 最低版本需要先验证。管道协议（dev 的 native 后端）与本 ABI 要共用同一套消息 Schema，两者不能分叉。

## Goals / Non-Goals
**Goals:**
- 示例插件能加载、搜索、返回结果、被卸载。
- 超时、内存、频率限制在宿主侧强制执行。
- ABI 变更同时覆盖 wasm 与管道传输（统一分发器）。

**Non-Goals:**
- 不实现具体宿主 API 模块（`ot-host-api-permissions`）。
- 不实现 `dsl` 模式与组件实例（`ot-dsl-plugin-ui`）。
- 不实现后台常驻（`ot-background-host-events`）。

## Decisions
1. **一个通用 `call` + JSON**：新增 API 不改 ABI，SDK 只包装一个函数。
2. **统一分发器**：`call` 的方法路由、权限检查、限流在分发器内完成，wasm 与 native 管道共用。
3. **编译缓存按 wasm 内容哈希**：wazero 的 compilation cache 放在磁盘，二次启动免编译。
4. **超时用 `WithCloseOnContextDone`**：超时终止实例，下次触发重新实例化，状态不保留。
5. **`result` 句柄保留到下一次 `call` 或 `ot_on_*` 返回**：简化内存管理，文档已约定。
6. **先验证 TinyGo**：开工前记录 `wasmexport` 最低版本与 `encoding/json` 可用范围，写入文档。

## Risks / Trade-offs
- Go 编译的 wasm 体积大 → SDK 默认模板用 TinyGo，保留标准 Go 作为备选。
- wasm 无线程，长任务卡顿 → 异步宿主调用，单次调用超时，后台任务由宿主调度。
- 管道协议与 ABI 演进不同步 → 共用消息 Schema 与分发器，变更必须同时覆盖。

## UI 参考

设计稿：`opentools/docs/UI.fig`（Figma 文件）。界面的布局、间距、配色与亮暗主题以设计稿为准；设计稿与文档描述不一致时，先确认再实现。

- 页面「02 插件界面」
  - 画板「list 模式 · 天气插件」
