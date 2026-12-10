## Why
`ot-go-sdk-mvvm` 只覆盖 Go 的 `list` 模式。M3 的 `dsl` 模式需要自动状态差异、计算属性、组件 ViewModel；同时 Rust 与 TypeScript（实际为 AssemblyScript 子集）作为一级语言，要与 Go 一样遵守同一份规范，并通过同一套一致性套件。

## What Changes
- Go SDK：`dsl` 模式 ViewModel（自动差异、计算属性、`On<字段>Changed`、`manual`/`Touch`/`Flush`）、组件 ViewModel（`OnMount`、`OnPropsChanged`、`OnUnmount`、本地状态、`Emit`）。
- Rust SDK：过程宏生成元数据，逻辑放普通库，提供 `cargo expand` 排查说明。
- TS（AssemblyScript）SDK：`list` 与 `dsl` 的 ViewModel；基于 `go-sdk-mvvm` 中的可行性验证结论决定写法（装饰器或基类加手写注册表）。
- 一致性套件扩展到组件事件序列；三语言的同一个待办 ViewModel 产生完全相同的补丁序列。
- 不可序列化字段与有参有返回值方法在三种语言给出一致的错误码与文案。

TS 是否需要完整 TypeScript（需 JS 引擎）仍待用户确认，本变更按 AssemblyScript 子集实施。

## Capabilities
### New Capabilities
- `go-dsl-viewmodel`: Go 的 dsl ViewModel 自动差异与计算属性。
- `component-viewmodel`: 组件 ViewModel 的生命周期与路由。
- `rust-sdk`: Rust SDK 宏与运行时。
- `ts-as-sdk`: AssemblyScript SDK 的 list 与 dsl。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增 `sdk/rust`、`sdk/ts`；扩展 `sdk/go`、`sdk/spec`。
- 依赖 `ot-go-sdk-mvvm`、`ot-dsl-plugin-ui`（组件事件与 `target`）。
- 模板 `templates/` 增加 Rust 与 AS 项目。
