## Context
native 后端让开发者用 `go build` 与 IDE 断点，但会带来“native 正常、wasm 异常”的风险。因此管道消息与 wasm ABI 必须同源，场景测试默认双后端。

## Goals / Non-Goals
**Goals:**
- 从 `otp init` 到面板里看到插件响应 ≤ 5 条命令、≤ 5 分钟。
- Go 插件改一行逻辑到看到效果约 1–2 s；改模板 < 300 ms。
- 同一份场景在 native 与 wasm 下结果一致。

**Non-Goals:**
- 不做 GUI 控制台（`ot-dev-console`）。
- 不做 `otp verify` 的干净安装与压力步骤（`ot-marketplace-signing`）。
- 不做 Rust 的 native 后端（随 Rust SDK）。

## Decisions
1. **管道协议为按行分隔的 JSON**：帧类型 `hello/event/call/ret/state`；与 ABI 共用消息 Schema 与同一分发器。
2. **dev 通道只在“开发者模式”开启后接受连接**，使用 Windows 命名管道，仅当前用户可访问。
3. **dev 数据目录独立**：`dev/<插件ID>/`，不污染已安装的同名插件。
4. **场景文件为 JSON**：初始环境、触发步骤、每步期望；期望含状态契约断言。
5. **未匹配的网络请求默认拒绝**：避免测试时悄悄访问外网。

## Risks / Trade-offs
- native 与 wasm 行为分叉 → 双后端默认、`--wasm-compat`、`otp verify` 强制 wasm。
- 状态契约依赖 Go 结构体解析 → 先支持 Go，允许手写 `state.schema.json` 作为后备。
- IDE 配置差异 → 提供 VS Code 与 GoLand 模板，其余给 `dlv` 命令说明。
