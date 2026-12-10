## Context
SDK 分三层：底层 ABI 绑定、Builder API（事件与状态的函数式接口）、ViewModel（反射或生成）。TinyGo 对 `reflect` 与 goroutine 支持有限，生成代码比反射更稳妥。ViewModel 约定要与 mygo-dsl 一致，使同一份 Go ViewModel 在两边都能用。

## Goals / Non-Goals
**Goals:**
- 待办示例 ≤ 60 行（不含模板），不出现 JSON、`state_set`、事件分发或内存操作。
- 同一份 ViewModel 在 native 与 wasm 下结果一致。
- 命名规则有可机器检查的向量。

**Non-Goals:**
- 不做 dsl 模式的自动差异与组件 ViewModel（M3）。
- 不做 Rust 与 TS SDK（M3、M4）。

## Decisions
1. **以生成为主、反射为辅**：`otp gen` 产出胶水代码（字段表、动作表、差异函数），避免 TinyGo 下的 `reflect`。
2. **命名规则先写成向量再写实现**：`sdk/spec/naming.json` 是共同来源，Go 生成器、将来的 Rust 宏与 mygo-dsl 都要通过。
3. **Host API 类型化封装由 IDL 生成**：新增 API 只改方法表，SDK 重新生成。
4. **带参且有返回值的方法一律拒绝**：模板函数不能由插件提供，错误码与文案各语言一致。
5. **Builder API 作为最底层**：ViewModel 与二级语言接入都建立在它之上。

## Risks / Trade-offs
- TinyGo 下 `encoding/json` 能力有限 → SDK 自带轻量 JSON，标准 Go 作为备选。
- 与 mygo-dsl 实现有差异 → 以其实际实现为准，差异写入 `naming.json` 并在文档注明。
- 一致性套件维护成本 → 约定先改套件再改实现，用代码评审约束。
