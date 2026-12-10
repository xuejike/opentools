## Why
插件作者不应接触 JSON、`ot_alloc` 或事件分发。`docs/14-sdk.md` 与 `docs/15-sdk-languages.md` 规定了 MVVM 编程模型：导出字段是状态，方法是动作，改字段自动更新界面，并要求与 mygo-dsl 的 ViewModel 约定对齐。M2 先交付 Go/TinyGo 的 `list` 模式 ViewModel、语言无关的规范与一致性套件、Host API IDL，以及 `otp gen`。

## What Changes
- `sdk/go`：ABI 绑定、运行时、`list` 模式 ViewModel（`OnSearch`/`OnSelect`/`OnEnter`）、底层事件 API（Builder API）。
- `sdk/spec`：语言无关的命名规则与类型向量、变更跟踪规范、一致性套件；`otp sdk-conformance` 运行它。
- `sdk/idl/host.api.json`：Host API 的单一来源，由 `ot-host-api-permissions` 的方法表导出，SDK 由它生成类型化封装。
- `otp gen`（Go）：从 ViewModel 结构体生成 `ui/state.schema.json`、`ui/mock.json` 骨架与处理器骨架，并拒绝有参且有返回值的方法与不可序列化字段。
- 验证项：AssemblyScript 的闭包与装饰器可行性、TinyGo 的 goroutine 与 `reflect`、计算属性的重算成本，结论写入文档。
- 与 mygo-dsl 的命名规则逐条核对，差异记入 `naming.json`。

## Capabilities
### New Capabilities
- `go-sdk-runtime`: Go SDK 的 ABI 绑定、`list` 模式 ViewModel、Builder API、异步封装。
- `viewmodel-spec`: 命名规则、类型向量、变更跟踪、一致性套件。
- `host-api-idl`: `host.api.json` 的格式与生成。
- `state-contract-gen`: `otp gen` 的输入、产物与错误规则。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增 `sdk/go`、`sdk/spec`、`sdk/idl`、`cmd/otp` 的 `gen` 与 `sdk-conformance` 子命令。
- 依赖 `ot-wasm-runtime-abi`、`ot-host-api-permissions`；与 mygo-dsl 的 ViewModel 约定对齐。
- dsl 模式 ViewModel、组件 ViewModel、Rust、TS 在 `ot-sdk-multilang-dsl`。
