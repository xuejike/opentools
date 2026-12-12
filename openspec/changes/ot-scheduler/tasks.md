## 1. 宿主调度内核

- [x] 1.1 `internal/scheduler`：数据模型、存储层（SQLite WAL）、Clock 抽象
- [x] 1.2 调度引擎：最小堆 + 单时钟 goroutine、注册/取消/触发后重算堆顶
- [x] 1.3 启动恢复：加载全部 enabled 任务重算堆、misfire 策略
- [x] 1.4 睡眠/时钟跳变检测：心跳 ticker 比较墙钟与单调钟，跳变时全量重算
- [x] 1.5 触发投递：定向 `ot_on_event` + 总线 `system.timer.fired` + 可选 `notify`
- [x] 1.6 配额与历史裁剪：每插件 ≤50 任务、每任务保留最近 200 条且不超过 7 天
- [x] 1.7 单元测试：fake clock、注册/覆盖/取消、堆推进、once/every、misfire、时钟跳变、配额、持久化重开

## 2. 宿主 API

- [x] 2.1 `internal/plugin/host/hostapi/timer.go`：`timer.register/cancel/list`（权限 `timer`）
- [x] 2.2 `host.timer.*` 特权方法：`listAll/setEnabled/remove/triggerNow/history`（权限 `host.timer.manage`）
- [x] 2.3 接线到 `internal/pluginruntime/runtime.go`：创建 Scheduler、注入投递函数、注册方法
- [ ] 2.4 单元测试：权限拒绝、命名空间隔离、配额超限、特权拒绝（第三方调 `host.timer.*`）

## 3. SDK

- [x] 3.1 `sdk/go/wasmrt/timer.go`：`TimerAfter/TimerEvery/TimerAt/TimerCancel`
- [x] 3.2 能力探测 `Has("timer.register")` 降级

## 4. 第一个消费方

- [x] 4.1 设置插件接入定时同步：注册 `sync-pull` every 任务、`OnEvent` kind=timer 触发同步流程
- [x] 4.2 用户在设置页改间隔 = 同名覆盖注册

## 5. 任务中心插件（P2）

- [x] 5.1 `plugins/scheduler/`：manifest、模板、wasm
- [x] 5.2 任务列表、历史抽屉、启停/删除/立即触发
- [x] 5.3 订阅 `system.timer.fired` 刷新界面

## 6. 测试与文档

- [ ] 6.1 e2e 测试（`internal/pluginruntime`）：注册→推进假时钟→断言 `ot_on_event` 载荷；实例未运行时自动拉起；插件崩溃后退避期间任务不丢
- [x] 6.2 文档更新：docs/06 §ot.timer 扩写；docs/07 增加 `timer` 权限说明；`plugins/README.md` 内置插件表加一行
