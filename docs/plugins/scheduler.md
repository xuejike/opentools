# 官方插件设计：定时任务中心（scheduler）

> 状态：设计草案 v0.1　　插件 ID：`com.opentools.scheduler`
>
> 一句话：宿主提供持久化调度内核与 `timer.*` API，任何插件都能注册定时任务；
> 到期后宿主以事件通知归属插件执行；内置「定时任务中心」插件提供统一的管理界面。

## 1. 背景与现状

| 现状 | 位置 | 说明 |
|---|---|---|
| `ot.timer` 已有文档设计，未实现 | `docs/06-host-api.md` §ot.timer | `after/every/cancel`，最小间隔 1 s，到期投递 `{kind:"timer", name}` |
| 内存版 TimerAPI 已存在，未接线 | `internal/hostevent/api.go` | `After/Every/Cancel/CancelAll/ListTimers`，每个定时器一个 goroutine，无持久化，未注册进方法分发器 |
| 后台插件机制已定义 | `openspec/changes/ot-background-host-events` | `background.events` 含 `timer`；常驻、32 MB 上限、崩溃退避重启 |
| 插件间函数调用已实现 | `internal/plugin/host/hostapi/pluginfunc.go` | `plugin.func.register/call`，清单 `provides/requires` 声明 |
| 事件总线已实现 | `internal/eventbus` | 系统事件 `system.*` + 插件事件 `{pluginID}.{name}`，清单 `subscribes` 自动订阅 |
| 事件可唤醒未运行的插件 | `internal/pluginsource/loader.go` `send → ensure` | `ot_on_event` 投递前自动实例化，经适配器串行队列（256 上限，满则丢弃） |
| 真实需求被阻塞 | `docs/17-builtin-as-wasm.md` | 设置插件「自动同步」做不了：宿主还没有定时器，无法后台定时同步 |

**结论**：缺的不是"一个会跑定时器的插件"，而是宿主侧的调度能力 + 一个管理入口。

## 2. 目标与非目标

**目标**

1. 任何插件（内置 / 第三方）声明 `timer` 权限后，可注册一次性、周期性定时任务。
2. 任务持久化：重启应用后任务仍在；关机 / 睡眠期间错过的触发有明确策略。
3. 到期以事件通知归属插件（`ot_on_event`，`kind:"timer"`），实例未运行时自动拉起。
4. 用户可见、可控：任务中心列出全部任务（归属插件、下次触发、启停、删除、历史）。
5. 资源可控：单时钟 goroutine 调度全部任务，空闲零 CPU；每插件配额限制。
6. 打通第一个消费方：设置插件的定时自动同步。

**非目标**

- 不做跨设备任务同步（任务是本地行为，见 §12 开放问题）。
- 不做"到点执行任意代码 / 命令"的通用 cron 服务——执行体永远是归属插件自己的 `OnEvent` 逻辑。
- 不在 P1 做 cron 表达式（先 `once/every`，cron 放 P3）。
- 不替代前台插件的瞬时延时需求（`setTimeout` 语义由 `once` 覆盖即可）。

## 3. 关键决策：时钟为什么必须在宿主侧

插件是 WASM 实例：懒加载、可挂起 / 卸载、崩溃只终止自身（`docs/17`）。
若把计时器放在某个 wasm 插件里（包括"定时任务插件"自己）：

- 实例被卸载 / 崩溃后计时丢失，重启应用后更是全部清零；
- wasm 内没有可靠的线程与时钟，`time.Sleep` 会占住调用线程直至超时被宿主终止；
- 注册方调用"定时插件"还得先把它拉起，多一跳 wasm 调用，失败面翻倍。

因此采用**两层结构**：

```
┌────────────────────────────────────────────────────────────────┐
│ 宿主（Go 进程）                                                  │
│                                                                │
│  internal/scheduler（新增，调度内核）                             │
│   · tasks 表（宿主级 SQLite，持久化）                             │
│   · 最小堆 + 单 timer goroutine（唯一时钟）                       │
│   · 启动恢复 / 睡眠唤醒 / misfire 策略                            │
│        │                                                       │
│        ├─ 到期 ──► WasmPlugin.enqueue ──► ot_on_event            │
│        │           {kind:"timer", name, args}（自动拉起实例）      │
│        └─ 到期 ──► EventBus.PublishSystemEvent                   │
│                    "system.timer.fired"（仅摘要，供 UI/调试）      │
│                                                                │
│  internal/plugin/host/hostapi/timer.go（新增，方法注册）           │
│   · timer.*        普通权限 timer，所有插件可调                    │
│   · host.timer.*   特权 host.timer.manage，仅内置任务中心插件       │
└────────────────────────────────────────────────────────────────┘
┌────────────────────────────────────────────────────────────────┐
│ 内置 wasm 插件 com.opentools.scheduler（任务中心，纯 UI/管理）      │
│   · 任务列表 / 启停 / 删除 / 立即触发 / 执行历史                    │
│   · 经 host.timer.* 读写内核；订阅 system.timer.fired 刷新界面      │
└────────────────────────────────────────────────────────────────┘
```

### 方案对比

| 方案 | 描述 | 结论 |
|---|---|---|
| **A. 宿主内核 + 管理插件（推荐）** | 注册走宿主方法 `timer.*`；计时、持久化、投递全在宿主；插件只做管理界面 | 可靠（不依赖任何 wasm 实例存活）、路径最短、复用既有权限/事件/懒加载机制 |
| B. 纯插件中介 | 定时插件经 `plugin.func.register` 暴露 `schedule/register` 等函数，其他插件 `plugin.func.call` 注册 | 字面上"调用插件"，但持久化与时钟仍须宿主兜底，等于 A 之上多一层 wasm 转发；注册依赖定时插件实例可用，崩溃时注册失败。仅作为 A 之上的可选门面，后续有生态需要再加 |
| C. 各插件自己计时 | 每个插件在自己的 wasm 里跑循环 | 不可行：实例生命周期不受自己控制，重启即丢，且空转耗 CPU |

> 对调用方而言，方案 A 的 `timer.*` 就是"调用定时服务注册定时器"；
> 服务由宿主实现、由任务中心插件呈现，这与剪贴板（宿主 `clipboard.*` + 剪贴板插件）的分工完全一致。

## 4. 数据模型

内核使用**宿主级** SQLite 文件 `<DataDir>/scheduler/tasks.db`（WAL），
不属于任何插件私有库——插件卸载不能连带删掉调度器自身的账本。

```sql
-- 任务表
CREATE TABLE tasks (
    id           TEXT PRIMARY KEY,      -- ULID，内核生成
    owner        TEXT NOT NULL,         -- 归属插件 ID（注册方，取自调用 ctx，不可伪造）
    name         TEXT NOT NULL,         -- 插件内唯一的名字，取消与事件投递都用它
    kind         TEXT NOT NULL,         -- once | every | cron(P3)
    spec         TEXT NOT NULL,         -- JSON：{"delayMs":...} / {"at":...} / {"intervalMs":...} / {"cron":"..."}
    payload      TEXT,                  -- 注册方自定义 JSON，≤ 4 KB，触发时原样带回
    notify       TEXT,                  -- 可选：触发时额外发布的插件事件名（见 §6.3）
    misfire      TEXT NOT NULL DEFAULT 'skip',  -- skip | fireOnce，错过触发的补偿策略
    enabled      INTEGER NOT NULL DEFAULT 1,
    next_run_at  INTEGER,               -- Unix 毫秒；once 触发后清空
    last_run_at  INTEGER,
    last_status  TEXT,                  -- ok | skipped(disabled|crashed|queue_full) | error
    created_at   INTEGER NOT NULL,
    updated_at   INTEGER NOT NULL,
    UNIQUE(owner, name)
);

-- 执行历史（每任务保留最近 200 条，且不超过 7 天，写入时裁剪）
CREATE TABLE runs (
    task_id      TEXT NOT NULL,
    scheduled_at INTEGER NOT NULL,      -- 计划触发时间
    fired_at     INTEGER NOT NULL,      -- 实际投递时间
    status       TEXT NOT NULL,         -- delivered | skipped | failed
    detail       TEXT,                  -- 跳过/失败原因（不含 payload 内容）
    PRIMARY KEY (task_id, scheduled_at)
);
```

约束与配额（超限返回 `invalid_argument` / `quota_exceeded`）：

| 项 | 限制 | 理由 |
|---|---|---|
| 每插件任务数 | ≤ 50 | 防滥用；任务中心可见全部 |
| `every` 最小间隔 | 1000 ms | 与 docs/06 既有决策一致，避免空转 |
| `once` 最小延时 | 0（立即排队）| 等价 setTimeout(0) |
| payload | ≤ 4 KB | 事件载荷走内存队列，必须小 |
| 单插件事件队列 | 复用适配器 256 上限 | 满则丢弃并记 `skipped(queue_full)`，不阻塞时钟 |

## 5. 调度引擎

新增 `internal/scheduler`，对宿主其余部分只暴露一个小接口：

```go
// Scheduler 调度内核。
type Scheduler interface {
    Register(ctx context.Context, owner string, req RegisterRequest) (Task, error)
    Cancel(ctx context.Context, owner, name string) error
    List(ctx context.Context, owner string) ([]Task, error)
    // 特权管理（host.timer.* 使用）
    ListAll(ctx context.Context) ([]Task, error)
    SetEnabled(ctx context.Context, id string, enabled bool) error
    Remove(ctx context.Context, id string) error
    TriggerNow(ctx context.Context, id string) error
    History(ctx context.Context, taskID string, limit int) ([]Run, error)
    Close() error
}
```

实现要点：

1. **单时钟**：全部任务按 `next_run_at` 建最小堆，一个 goroutine 持 `time.Timer`
   睡到堆顶到期；注册 / 取消 / 触发后重算堆顶并 `Reset`。
   空闲时零 CPU，一万任务也只有一个 goroutine（替换 `hostevent.TimerAPI` 每定时器一 goroutine 的做法）。
2. **可注入时钟**：`Clock` 接口（`Now() / NewTimer()`）供单测与 `otp test` 固定时钟使用（docs/11）。
3. **启动恢复**：进程启动时加载全部 `enabled` 任务重算堆：
   - `once` 且 `at` 已过 → 按 `misfire` 处理（`skip` 直接置完成；`fireOnce` 立即补发一次）；
   - `every` → 以当前时间对齐下一次（`now + interval`），错过的周期按 `misfire` 最多补发一次，绝不风暴式补发。
4. **睡眠 / 时钟跳变**：心跳 ticker（30 s）比较墙钟与单调钟差值，发现跳变（休眠恢复、改系统时间）
   即全量重算堆；`every` 重新对齐，`once` 走 misfire。
5. **触发与执行分离**：到期只做"投递 + 记账"，不等待插件执行结果。
   投递走适配器的非阻塞 `enqueue`；实例拉起、10 s 调用超时、崩溃退避全部复用 Loader 既有机制。
   插件处理慢 / 崩溃不影响时钟与其他任务。
6. **触发后状态推进**：`once` 删除堆节点并置 `next_run_at = NULL`；`every` 计算下一次入堆；
   每次触发写 `runs` 历史并更新 `last_*`。
7. **禁用与卸载联动**：
   - 归属插件被用户禁用：任务保留但投递时跳过，记 `skipped(disabled)`；插件重新启用即恢复；
   - 归属插件被卸载：内核删除其全部任务（由插件管理流程调用 `RemoveByOwner`，或监听卸载事件）。

## 6. API 与事件通知

### 6.1 `timer.*`（普通权限 `timer`，所有插件可调）

方法名与参数风格对齐现有 `clipboard.*`（`internal/plugin/host/clipapi`）。
`owner` 一律取自调用上下文，不接受参数传入（命名空间隔离，同 `plugin.func.register`）。

| 方法 | 参数 | 返回 | 说明 |
|---|---|---|---|
| `timer.register` | 见下 | `{id, name, nextRunAt}` | 同名重复注册 = 覆盖更新（幂等，插件重启后重注册不报错） |
| `timer.cancel` | `{name}` 或 `{id}` | `{ok}` | 只能取消自己的任务 |
| `timer.list` | `{}` | `{tasks:[...]}` | 只列自己的任务 |

`timer.register` 参数：

```json
{
  "name": "sync-pull",            // 必填，插件内唯一；事件投递与取消都用它
  "kind": "every",                // once | every（cron 见 P3）
  "delayMs": 600000,              // once：相对延时（与 at 二选一）
  "at": 1765500000000,            // once：绝对时间，Unix 毫秒
  "intervalMs": 600000,           // every：周期，≥ 1000
  "payload": { "reason": "auto" },// 可选，≤ 4 KB，触发时原样带回
  "misfire": "skip",              // 可选：skip（默认）| fireOnce
  "notify": "sync-tick"           // 可选：触发时额外发布插件事件，见 §6.3
}
```

注册示例（消费方 wasm，`sdk/go/wasmrt`）：

```go
// 注册每 10 分钟一次的同步任务（幂等：同名覆盖）
err := wasmrt.Call("timer.register", map[string]any{
    "name":       "sync-pull",
    "kind":       "every",
    "intervalMs": 10 * 60 * 1000,
    "payload":    map[string]any{"reason": "auto"},
}, nil)
```

能力探测沿用 `wasmrt.Has("timer.register")`，旧宿主返回 `unsupported`，插件可降级为仅手动同步。

### 6.2 到期通知归属插件（主路径）

内核到期后向归属插件投递 `ot_on_event`（经 `WasmPlugin.enqueue` 串行队列，实例未运行自动拉起）：

```json
{
  "kind": "timer",
  "name": "sync-pull",
  "args": {
    "taskId": "01JG8XY0Z3M4N5P6Q7R8S9T0AB",
    "payload": { "reason": "auto" },   // 注册时的 payload 原样带回
    "scheduledAt": 1765500000000,      // 计划触发时间
    "firedAt": 1765500000123,          // 实际投递时间
    "misfired": false                  // 是否为错过后的补偿触发
  }
}
```

消费方在 `OnEvent` 里按 `kind == "timer"` + `name` 分发：

```go
func (h *handler) OnEvent(e wasmrt.Event) int {
    if e.Kind == "timer" && e.Name == "sync-pull" {
        return h.doSync() // 执行同步；返回值非 0 会记入调用日志
    }
    return 0
}
```

> 与 docs/06 既有设计 `{kind:"timer", name}` 完全兼容，只是 args 里多了任务元数据。
> 插件不需要在 `subscribes` 里声明任何东西——timer 事件是宿主定向投递，不走总线订阅。

### 6.3 总线事件（旁路通知）

每次触发同时发布系统事件（**只带摘要，不带 payload 数据**，遵循 `internal/eventbus/events.go`
"事件只用于通知"的原则）：

```
system.timer.fired
{ "taskId": "...", "owner": "com.opentools.settings", "name": "sync-pull", "firedAt": ... }
```

用途：任务中心插件订阅它刷新"上次触发"列；devconsole 记入调用时间线。

**跨插件通知（可选 `notify` 字段）**：注册时声明 `notify: "sync-tick"`，
触发时内核额外以归属插件身份发布插件事件 `com.opentools.settings.sync-tick`（摘要同上）。
其他插件在清单 `subscribes` 里声明该事件即可收到——这就是"到时间事件通知触发执行"的
跨插件形态：A 注册定时器，B/C 订阅事件各自执行。
`notify` 事件名受清单 `publishes` 校验约束，防止插件冒名发布。

### 6.4 `host.timer.*`（特权，仅内置任务中心插件）

权限 `host.timer.manage`，内置插件首次加载自动授予并锁定（同 `host.plugins.manage` 模式）。

| 方法 | 说明 |
|---|---|
| `host.timer.listAll` | 全部任务（含归属插件名、下次触发、上次状态），支持按 owner 过滤 |
| `host.timer.setEnabled` | `{id, enabled}` 用户启停任意任务 |
| `host.timer.remove` | `{id}` 用户删除任意任务 |
| `host.timer.triggerNow` | `{id}` 立即触发一次（不影响原周期） |
| `host.timer.history` | `{taskId, limit}` 执行历史 |

## 7. 权限与安全

1. **`timer` 为普通权限**：任何插件可在 `plugin.json` 声明，安装时用户确认，可随时撤销；
   撤销后 `timer.*` 返回 `permission_denied`，已注册任务停止投递（保留数据，重新授权即恢复）。
   权限白名单已含 `timer`（`internal/plugin/manifest/validate.go`），无需新增校验代码。
2. **授权对话框文案**必须说明后台行为："该插件可注册定时任务，到期时即使界面未打开也会被唤醒执行"。
   周期任务实质是后台常驻行为，与 `background.events` 同级提示（docs/07 高风险高亮）。
3. **命名空间隔离**：注册 / 取消 / 列表只能操作自己的任务；`owner` 取自 ctx。
4. **配额**（§4）防任务爆炸与事件风暴；队列满丢弃并记账，绝不阻塞时钟。
5. **payload 不落日志**：历史与 devconsole 只记任务名、时间、状态（对齐剪贴板"日志不记内容"的做法）。
6. **特权锁定**：`host.timer.manage` 仅内置插件可获得，第三方清单声明即拒绝（既有机制）。
7. **卸载清理**：插件卸载删除其任务，防止"僵尸唤醒"已不存在的插件。

## 8. 任务中心插件形态

目录结构遵循 `plugins/README.md` 约定（`buildbuiltin` 自动发现，无需改 Go 注册代码）：

```
plugins/scheduler/
├── plugin.json
├── templates/scheduler.mgv      # 任务列表 + 历史抽屉
└── wasm/main.go                 # 状态与动作，经 host.timer.* 管理
```

`plugin.json`（要点）：

```json
{
  "id": "com.opentools.scheduler",
  "name": "定时任务中心",
  "version": "0.1.0",
  "apiVersion": 1,
  "main": "plugin.wasm",
  "memoryMB": 32,
  "features": [
    {
      "code": "scheduler",
      "explain": "查看和管理所有插件的定时任务",
      "cmds": [
        { "type": "keyword", "match": "定时", "label": "定时任务" },
        { "type": "keyword", "match": "任务", "label": "定时任务中心" },
        { "type": "keyword", "match": "scheduler", "label": "定时任务" },
        { "type": "keyword", "match": "timer", "label": "定时任务" }
      ],
      "ui": {
        "mode": "dsl",
        "templates": ["templates/scheduler.mgv"],
        "view": "tasks",
        "state": ["tasks", "history", "filter", "count"],
        "actions": ["toggle", "remove", "runNow", "showHistory", "setFilter"]
      }
    }
  ],
  "subscribes": ["system.timer.fired", "system.plugin.loaded", "system.plugin.unloaded"],
  "permissions": ["host.timer.manage"]
}
```

界面（DSL，亮暗主题跟随宿主）：

- **任务列表**：按归属插件分组；每行 = 任务名 / 归属插件 / 类型与周期 / 下次触发（倒计时）/ 上次状态 / 启停开关 / 删除。
- **历史抽屉**：点任务展开最近触发记录（计划时间、实际时间、状态、跳过原因）。
- **空态**：说明"其他插件注册的定时任务会出现在这里"。
- 订阅 `system.timer.fired` 后仅刷新对应行的 `lastRun`（拉 `host.timer.listAll` 或增量补丁），不整页重绘。

任务中心自身**不拥有任何任务、不参与计时**，被卸载 / 崩溃不影响任何定时触发——这是方案 A 的核心收益。

## 9. SDK 与工具链配套

1. **`sdk/go/wasmrt` 新增 `timer.go`** 类型化封装：

   ```go
   // TimerAfter 注册一次性延时任务；到期 OnEvent 收到 kind="timer"、name 对应事件。
   func TimerAfter(name string, delay time.Duration, payload any) error
   // TimerEvery 注册周期任务（最小 1 s）。
   func TimerEvery(name string, interval time.Duration, payload any) error
   // TimerAt 注册绝对时间任务。
   func TimerAt(name string, at time.Time, payload any) error
   // TimerCancel 取消任务。
   func TimerCancel(name string) error
   ```

   内部统一走 `Call("timer.register", ...)`；`Has("timer.register")` 探测降级。
   多语言 SDK 按 docs/15 的 IDL 流程补同名 API（P2）。

2. **`otp emit timer <name>`**（docs/11 已规划）：开发模式下立即向指定插件投递一次 timer 事件，
   不等真实到期；`otp test` 场景夹具用固定时钟验证注册→到期→投递全链路。
3. **devconsole**：`timer.*` 调用与 `system.timer.fired` 进入既有调用时间线。
4. **文档更新**（实现时）：docs/06 §ot.timer 按本方案扩写；docs/07 增加 `timer` 权限说明；
   `plugins/README.md` 内置插件表加一行。

## 10. 与现有模块的关系

| 模块 | 处理 |
|---|---|
| `internal/hostevent.TimerAPI` | 未接线的内存实现。P1 由 `internal/scheduler` 取代其职责；TimerAPI 保留给宿主内部纯内存延时（或直接删除，避免两套时钟），迁移时确认无引用后清理 |
| `internal/background` | 后台插件常驻机制不变。timer 投递本身会拉起实例，普通插件无需声明 `background` 也能收到定时事件；`background.events: ["timer"]` 语义保持兼容 |
| `internal/pluginruntime` | 组装点新增：创建 Scheduler（注入 DataDir、Clock、投递函数、Bus），注册 `hostapi.RegisterTimer(disp, sched)` 与 `hostapi.RegisterHostTimer(disp, sched)`；投递函数绑定到各 `WasmPlugin.enqueue` |
| 设置插件（第一个消费方） | `permissions` 加 `timer`；注册 `sync-pull` every 任务（间隔读设置项，默认 10 min，WebDAV/S3 按 docs/13）；`OnEvent` kind=timer 触发既有同步流程；用户在设置页改间隔 = 同名覆盖注册 |
| `plugin.func.*` | 不改。方案 B 门面若将来需要，由任务中心插件 `plugin.func.register` 包一层 `timer.*` 即可，内核不动 |

## 11. 实施计划与测试

**P1 — 宿主内核（先打通能力）**
- `internal/scheduler`：存储、最小堆引擎、启动恢复、misfire、配额、Clock 抽象
- `hostapi/timer.go`：`timer.register/cancel/list`（权限 `timer`）
- 投递接线：定向 `ot_on_event` + `system.timer.fired` + 可选 `notify`
- SDK `wasmrt/timer.go`；设置插件接入定时同步
- 测试：
  - 单测（fake clock）：注册/覆盖/取消、堆推进、once/every、misfire 两策略、时钟跳变、配额、持久化重开
  - e2e（`internal/pluginruntime`，真实 wasm）：注册→推进假时钟→断言 `ot_on_event` 载荷；实例未运行时自动拉起；插件崩溃后退避期间任务不丢

**P2 — 任务中心插件**
- `host.timer.*` 特权方法 + `plugins/scheduler/`（manifest、模板、wasm）
- 执行历史 UI、启停/删除/立即触发
- 测试：`go test ./internal/pluginruntime` 覆盖特权拒绝（第三方调 `host.timer.*` 必须 `permission_denied`）；uitest 截图验证列表/历史/空态

**P3 — 增强**
- `kind:"cron"`（5 字段，宿主侧解析，最小粒度 1 min；时区按本地）
- `otp emit timer` / otp 场景夹具集成、多语言 SDK
- 睡眠唤醒精细化（Windows `WM_POWERBROADCAST` 事件驱动重算，替代心跳兜底）

## 12. 风险与开放问题

| # | 问题 | 建议 |
|---|---|---|
| 1 | 注册 API 走宿主方法（A）还是插件函数中介（B）？ | **A**。B 可作为后续门面叠加，不影响内核 |
| 2 | cron 是否 P1 就要？ | 否。once/every 已覆盖同步、提醒类需求；cron 放 P3 |
| 3 | 任务是否参与设置插件的跨设备同步？ | 不同步。任务含本地行为语义（唤醒本机插件），跨设备复制会造成重复执行；仅同步"同步间隔"这类设置项 |
| 4 | 插件卸载时任务保留还是删除？ | 删除（防僵尸唤醒）；禁用则保留并跳过投递 |
| 5 | 每插件 50 任务 / 1 s 最小间隔是否合适？ | 先按此实现，配额常量集中放置便于调整 |
| 6 | 系统时间被用户回拨 | 心跳检测跳变后全量重算；`once.at` 未到则继续等，`every` 重新对齐，不补发 |