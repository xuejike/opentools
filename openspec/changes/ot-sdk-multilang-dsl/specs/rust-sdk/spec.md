## ADDED Requirements

### Requirement: 过程宏
Rust SDK SHALL 用过程宏从结构体生成元数据（字段表、动作表）；宏 MUST 只生成元数据，业务逻辑留在普通库中。

#### Scenario: 展开
- **WHEN** 对 ViewModel 运行 `cargo expand`
- **THEN** 可看到生成的元数据，且不包含业务逻辑

### Requirement: 一致性
同一待办 ViewModel 的 Rust 版本 SHALL 通过一致性套件，补丁序列与 Go 版本完全一致。

#### Scenario: 套件
- **WHEN** 运行 `otp sdk-conformance --lang rust`
- **THEN** 所有向量与事件序列通过

### Requirement: 构建
Rust 插件 SHALL 以 `wasm32-wasip1` 与 `cdylib` 构建，并导出 ABI 要求的函数。

#### Scenario: 构建
- **WHEN** 用模板构建 Rust 插件
- **THEN** 产出的 wasm 导出 `ot_alloc`、`ot_free`、`ot_on_*`
