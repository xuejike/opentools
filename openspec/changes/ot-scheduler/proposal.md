## Why
设置插件的定时自动同步被阻塞（`docs/17` 明确记载），其他插件也需要定时能力（提醒、清理、轮询）。
现有 `ot.timer` 只有文档设计，未实现；`internal/hostevent.TimerAPI` 是内存版，未接线且每定时器一 goroutine。
插件是 WASM 实例，懒加载、可卸载、崩溃隔离——计时器放在任何 wasm 插件里都不可靠，必须由宿主提供持久化调度内核。

## What Changes
- **宿主调度内核**：`internal/scheduler`，持久化任务表（宿主级 SQLite）+ 最小堆 + 单时钟 goroutine，到期定向投递 `ot_on_event` 给归属插件（自动拉起实例）。
- **宿主 API**：`timer.register/cancel/list`（普通权限 `timer`）；`host.timer.*`（特权 `host.timer.manage`，仅内置任务中心插件）。
- **事件通知**：到期投递 `{kind:"timer", name, args{payload,...}}`；同时发布系统事件 `system.timer.fired`（仅摘要）；可选 `notify` 字段发布插件事件实现跨插件通知。
- **SDK**：`wasmrt.TimerAfter/TimerEvery/TimerAt/TimerCancel`。
- **任务中心插件**：`plugins/scheduler`，纯 UI/管理，自身不拥有任务、不参与计时。
- **第一个消费方**：设置插件接入定时同步（`sync-pull` every 任务）。

## Capabilities
### New Capabilities
- `scheduler-core`: 宿主调度内核、持久化、misfire 策略、配额。
- `timer-api`: `timer.*` 普通权限 API + `host.timer.*` 特权 API。
- `scheduler-plugin`: 任务中心插件（UI/管理）。

### Modified Capabilities
- `settings-plugin`: 接入定时同步。

## Impact
- 新增 `internal/scheduler`、`internal/plugin/host/hostapi/timer.go`。
- 新增 `plugins/scheduler/`（manifest、模板、wasm）。
- 修改 `internal/pluginruntime/runtime.go`（组装点）。
- 修改 `plugins/settings/wasm/main.go`（接入定时同步）。
- 新增 `sdk/go/wasmrt/timer.go`。
- 依赖 `ot-background-host-events`（后台插件机制已就绪）。
