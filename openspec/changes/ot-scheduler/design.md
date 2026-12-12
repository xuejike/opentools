## Context
插件是 WASM 实例，懒加载、可卸载、崩溃隔离。计时器放在任何 wasm 插件里都不可靠（重启即丢、实例死了计时就停）。
`docs/06` 早已设计了 `ot.timer`，但一直没实现；`docs/17` 明确记载设置插件的定时自动同步因此被阻塞。
`internal/hostevent/api.go` 有个未接线的内存版 TimerAPI，每定时器一 goroutine，未持久化。

## Goals / Non-Goals
**Goals:**
- 任何插件声明 `timer` 权限后可注册定时任务（once/every）。
- 任务持久化：重启应用后任务仍在；关机/睡眠期间错过的触发有明确策略。
- 到期以事件通知归属插件（`ot_on_event`，`kind:"timer"`），实例未运行时自动拉起。
- 用户可见、可控：任务中心列出全部任务（归属插件、下次触发、启停、删除、历史）。
- 资源可控：单时钟 goroutine 调度全部任务，空闲零 CPU；每插件配额限制。
- 打通第一个消费方：设置插件的定时自动同步。

**Non-Goals:**
- 不做跨设备任务同步（任务是本地行为）。
- 不做"到点执行任意代码/命令"的通用 cron 服务——执行体永远是归属插件自己的 `OnEvent` 逻辑。
- P1 不做 cron 表达式（先 `once/every`，cron 放 P3）。

## Decisions
1. **时钟在宿主侧**：插件不可靠，宿主提供持久化调度内核；任务中心插件只做 UI/管理。
2. **单时钟 + 最小堆**：全部任务按 `next_run_at` 建堆，一个 goroutine 持 `time.Timer` 睡到堆顶到期；注册/取消/触发后重算堆顶并 `Reset`。空闲时零 CPU。
3. **可注入时钟**：`Clock` 接口（`Now() / NewTimer()`）供单测与 `otp test` 固定时钟使用。
4. **启动恢复**：进程启动时加载全部 `enabled` 任务重算堆；`once` 且 `at` 已过按 `misfire` 处理；`every` 以当前时间对齐下一次，错过的周期按 `misfire` 最多补发一次。
5. **睡眠/时钟跳变**：心跳 ticker（30 s）比较墙钟与单调钟差值，发现跳变即全量重算堆。
6. **触发与执行分离**：到期只做"投递 + 记账"，不等待插件执行结果。投递走适配器的非阻塞 `enqueue`；实例拉起、10 s 调用超时、崩溃退避全部复用 Loader 既有机制。
7. **禁用与卸载联动**：归属插件被用户禁用→任务保留但投递时跳过；被卸载→删除其全部任务。
8. **幂等注册**：同插件同名覆盖更新，插件重启后重注册不报错。
9. **misfire 策略**：`skip`（默认）直接置完成；`fireOnce` 立即补发一次，绝不风暴式补发。
10. **配额**：每插件 ≤50 任务、`every` 最小 1s、payload ≤4KB、单插件事件队列 256 上限（满则丢弃并记 `skipped(queue_full)`）。

## Risks / Trade-offs
- 单时钟 goroutine 崩溃→全部任务停摆→宿主进程崩溃，由宿主进程级重启兜底。
- 任务持久化增加磁盘 IO→WAL 模式、批量写入、历史裁剪（每任务保留最近 200 条且不超过 7 天）。
- 插件处理慢/崩溃→不影响时钟与其他任务（触发与执行分离）。
- 跨插件通知（`notify`）→受清单 `publishes` 校验约束，防止冒名发布。

## 数据模型
宿主级 SQLite 文件 `<DataDir>/scheduler/tasks.db`（WAL），不属于任何插件私有库。

```sql
CREATE TABLE tasks (
    id           TEXT PRIMARY KEY,      -- ULID
    owner        TEXT NOT NULL,         -- 归属插件 ID（取自调用 ctx）
    name         TEXT NOT NULL,         -- 插件内唯一
    kind         TEXT NOT NULL,         -- once | every
    spec         TEXT NOT NULL,         -- JSON：{"delayMs":...} / {"at":...} / {"intervalMs":...}
    payload      TEXT,                  -- 注册方自定义 JSON，≤ 4 KB
    notify       TEXT,                  -- 可选：触发时额外发布的插件事件名
    misfire      TEXT NOT NULL DEFAULT 'skip',  -- skip | fireOnce
    enabled      INTEGER NOT NULL DEFAULT 1,
    next_run_at  INTEGER,               -- Unix 毫秒
    last_run_at  INTEGER,
    last_status  TEXT,                  -- ok | skipped | error
    created_at   INTEGER NOT NULL,
    updated_at   INTEGER NOT NULL,
    UNIQUE(owner, name)
);

CREATE TABLE runs (
    task_id      TEXT NOT NULL,
    scheduled_at INTEGER NOT NULL,
    fired_at     INTEGER NOT NULL,
    status       TEXT NOT NULL,         -- delivered | skipped | failed
    detail       TEXT,
    PRIMARY KEY (task_id, scheduled_at)
);
```

## API 设计
### `timer.*`（普通权限 `timer`）
- `timer.register`：`{name, kind, delayMs/at/intervalMs, payload?, misfire?, notify?}` → `{id, name, nextRunAt}`
- `timer.cancel`：`{name}` 或 `{id}` → `{ok}`
- `timer.list`：`{}` → `{tasks:[...]}`（只列自己的）

### `host.timer.*`（特权 `host.timer.manage`）
- `host.timer.listAll`：全部任务（支持按 owner 过滤）
- `host.timer.setEnabled`：`{id, enabled}`
- `host.timer.remove`：`{id}`
- `host.timer.triggerNow`：`{id}`
- `host.timer.history`：`{taskId, limit}`

### 事件通知
- 到期投递 `ot_on_event`：`{kind:"timer", name, args:{taskId, payload, scheduledAt, firedAt, misfired}}`
- 总线事件 `system.timer.fired`：`{taskId, owner, name, firedAt}`（仅摘要）
- 可选 `notify`：触发时以归属插件身份发布插件事件 `com.opentools.settings.sync-tick`

## 实施分期
- **P1**：宿主内核 + API + SDK + 设置插件接入
- **P2**：任务中心插件（UI）
- **P3**：cron 表达式、otp 集成、多语言 SDK
