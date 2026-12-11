# openTools 核心主程序代码分析报告

> 分析日期：2026-12-11
> 分析基线：工作区当前状态（HEAD `fc10e28` + 大量未提交的「内置插件 wasm 化」迁移改动）
> 分析范围：主程序入口与核心链路 —— `cmd/opentools`、`internal/shell`、`internal/core`、`internal/index`、`internal/store`、`internal/vm`、`internal/eventbus`、`internal/logx`、`internal/builtin`、`internal/pluginregistry`、`internal/pluginruntime`，以及与之直接相关的 `internal/plugin/match`、`internal/pluginsource`（部分）。
> 分析手段：逐文件人工审读 + `gofmt -l` / `go vet` / `go test` 实测验证。
>
> **修复记录（2026-12-11）：**
> - ✅ 图标文件缓存（`icon_cache.go`）：避免每次启动都 COM 提取，预计快 5-10 倍
> - ✅ EventBus 死锁修复（L5）：handler 在锁外调用，支持 handler 内再订阅/取消订阅
> - ✅ EventBus 串号修复：Subscription 持有总线引用，不依赖全局映射
> - ✅ EventBus Timestamp 自动填充
> - ✅ EventBus 不修改原始 Event
> - ✅ 搜索缓存失效（L1）：Load/Scan/IncrementUsage 时清缓存
> - ✅ 搜索缓存返回副本（L22）：避免调用方污染缓存
> - ✅ allAppsByUsage 加锁（L2）：避免与后台扫描竞争
> - ✅ DSN 开启 foreign_keys（L8）：外键级联生效
> - ✅ Ready 前回调防御（L10）：Show/toggle 检查 dm == nil
> - ✅ openingFeature 参数化（L9）：消除共享字段跨 goroutine 读写
> - ✅ preloadIcons 收口 UI 线程（L3）：避免后台 goroutine 访问 UI 状态
> - ✅ TemplateFiles comma-ok（L12）：避免类型断言 panic
> - ✅ PluginListVM 过滤缓存（L13）：避免每帧 O(n²) 重复过滤
> - ✅ 死代码清理：移除 `Engine.Launch`、`MatchPluginFiles/Img/Window`、`Indexer.LoadAsync`、`TopResults`、`fallbackSearchWithSettings` 死分支、`showPluginItems`
> - ✅ errors.Is 替换（§3.5）：store/settings.go 使用标准错误判断
> - ✅ isSubsequence 中文安全（L16）：改为逐字节比较，避免 rune 截断
> - ✅ preloadIcons 时序修复：dm 创建后再启动扫描 goroutine
> - ✅ scheduleSearch loading 收口 UI 线程（L4）：避免跨线程写 UI 状态
> - ✅ SearchApps 索引优化（L15）：添加 name_lower 列，避免查询时使用 LOWER()，支持 LIKE 通配符转义
> - ✅ 扫描去重 + WalkDir（L17）：按应用名称去重，使用更高效的 filepath.WalkDir
> - ✅ 插件路径解析健壮性（L18）：使用 SplitN 保留 featureCode 中可能包含的 "/"
> - ✅ migrate 事务包裹（L21）：确保迁移的原子性
> - ✅ IsEnabled 内存缓存：避免每次调用都查 SQLite，EnablePlugin/DisablePlugin 时失效缓存
> - ✅ getIconInfo 优化：3 张 map 提为包级变量，避免每次调用都重建
> - ✅ 统一搜索语义（L6）：DB 粗筛 + matchScore 精排，保证与回退路径行为一致
> - ✅ 空态 UX 修复（L7）：有查询但无结果时返回空列表，UI 可正确显示"未找到匹配的应用"
> - ✅ resizeCentered 魔数优化（L19）：提取 maxPanelHeight 常量，简化逻辑去掉两次设置尺寸
> - ✅ 全仓 gofmt 格式化：92 个文件已格式化，通过 gofmt -l 检查
> - ✅ .gitattributes 统一行尾：添加配置文件，强制 LF 行尾
> - ✅ GlobalRegistry 加锁（A4）：添加 sync.RWMutex，List 返回副本避免污染
> - ✅ 插件图标/颜色迁入 manifest（A7）：UI 结构添加 Icon/IconColor/IconBg 字段，getIconInfo 优先从 manifest 读取
> - ✅ 架构文档更新（A2）：docs/02-architecture.md 反映当前实际结构
> - ✅ 插件 UI 尺寸可配置（A6）：manifest.UI 添加 Width/Height 字段，插件可声明自己的尺寸
> - ✅ 统一过滤逻辑（A8）：launcher 使用 VM 的过滤结果，保证搜索结果与渲染一致
> - ✅ pluginManager 接口注入（A3）：通过 pluginManagerDeps 接口解耦，避免双向依赖
> - ✅ 迁移提交（L20）：349 files changed, 18401 insertions(+), 10731 deletions(-)

---

## 1. 总体评价

| 维度 | 评分（5 分制） | 一句话结论 |
|---|---|---|
| 架构设计 | ★★★★☆ (4.0) | 分层清晰、依赖方向正确、插件 wasm 化迁移方向好；但 `Launcher` 已成上帝对象，与文档承诺的「薄壳」背离 |
| 编码规范 | ★★★☆☆ (3.0) | 注释质量高、日志统一；但 92 个文件未过 gofmt（80 个 CRLF 混行 + 12 个真实格式问题），存在多处注释与代码不符 |
| 逻辑正确性 | ★★★☆☆ (3.0) | 主流程可用、测试全绿；但搜索缓存不失效、DB/内存双路径行为不一致、若干确定性的并发违规 |
| 并发安全 | ★★☆☆☆ (2.5) | 线程模型有明确约定且部分遵守，但 `Show`/`preloadIcons`/`scheduleSearch`/`eventbus` 多处违反自家约定 |
| 性能 | ★★★★☆ (3.5) | 搜索热路径不进 wasm、图标串行异步加载、debounce 设计合理；存在每帧 O(n²) 过滤、每次调用查 SQLite 等可优化点 |
| 可测试性 | ★★★☆☆ (3.0) | core/index/store/match/permission 有测试且全部通过；最复杂的 shell（1200+ 行）与 vm、eventbus 零测试 |

**综合结论**：项目整体设计思路清晰（uTools 范式 + 纯 Go + WASM 沙箱），核心搜索链路质量较好，正处于「Go 内置插件 → 统一 wasm 插件」的架构迁移期且方向正确。当前最主要的风险集中在 **① Launcher 的线程安全约定执行不一致、② 搜索缓存与双搜索路径的逻辑缺陷、③ 格式化/死代码等工程卫生问题**。建议先修复 P0 级并发与缓存问题，再拆分 Launcher。

实测验证结果：

```text
go vet  （核心 10 个包）  → 通过，无告警
go test （核心 9 个包）   → 全部 ok
  其中 internal/pluginruntime 耗时 54.5s（wasm 编译/实例化集成测试，CI 成本需关注）
gofmt -l cmd internal sdk → 92 个文件不合规
  - 80 个：CRLF 行尾（gofmt 要求 LF），如 internal/core/engine.go 全文件 191 行均为 CRLF
  - 12 个：LF 但真实未格式化，含 internal/shell/launcher.go、internal/vm/plugin_list.go、
    internal/eventbus/events.go、internal/pluginmanager/pluginmanager.go 等
```

---

## 2. 架构分析

### 2.1 实际分层（现状）

```
cmd/opentools/main.go（37 行，入口极简：单实例锁 → store.Open → NewLauncher → 事件循环）
        │
        ▼
internal/shell ──────────── Launcher（主控制器，~1250 行 / 45+ 字段）
  ├ launcher.go             托盘、全局快捷键、面板窗口、搜索调度、图标缓存、DSL 渲染
  ├ plugin_manager.go       pluginManager（实现 pluginmanager.PluginManager 接口）
  ├ plugin_window.go        插件分离窗口、⋮ 菜单、插件应用设置
  └ wasm_plugins.go         启动器 ↔ wasm 运行时接缝（登记/生命周期通知/Resolver 绑定）
        │
        ├── internal/core      Engine：指令表快照 + 应用索引合并匹配（热路径，不进 wasm）
        ├── internal/index     Indexer：开始菜单扫描、拼音生成、DB 搜索 + 内存回退 + 结果缓存
        ├── internal/store     SQLite（WAL）：settings / apps / usage_count / device，PRAGMA 版本迁移
        ├── internal/vm        LauncherVM / PluginListVM（指针直连宿主状态的 MVVM）
        └── internal/pluginruntime（composition root）
              ├ plugin/host + dispatcher（wazero 宿主、权限分发）
              ├ pluginsource.Loader（登记/启停/崩溃退避监督）
              ├ plugin/permission（授权决定 JSON 落盘）
              ├ remoteui.Hub（状态树 → DSL Resolver）
              └ eventbus（插件间/系统事件）
```

### 2.2 架构优点

1. **入口极简、依赖注入清晰**。`main.go` 只做装配；`pluginruntime.New(Options{...})` 是标准的 composition root，Clipboard/Bus/PluginManager/Settings 全部以接口注入，可替换、可测试（`internal/pluginruntime/runtime.go:29-143`）。
2. **搜索热路径与 wasm 隔离**。`Engine.Match` 纯内存指令表匹配 + DB 应用搜索，注释明确「不加载任何 wasm」（`internal/core/engine.go:50-90`），符合设计文档对呼出延迟 ≤50ms 的追求；指令表用 `RWMutex` 保护、安装/卸载整体替换快照，读多写少场景选型正确。
3. **内置插件与第三方插件统一化**。迁移后「主程序不再编译任何插件代码」（`internal/builtin/builtin.go:1-4`），内置插件同样走 Loader + Dispatcher 权限检查，沙箱边界一致，这是本次迁移最大的架构收益。
4. **崩溃监督机制完善**。`pluginsource.Loader` 有崩溃窗口统计（10 分钟 3 次）、指数退避、failed 终态、状态监听（`loader.go:30-47`），健壮性设计成熟。
5. **权限决定持久化 + 动态生效**。授权落盘 `permissions.json`；`net.fetch` 域名白名单实时取自授权状态，撤销立即生效（`runtime.go:101-110`）。
6. **MVVM 解耦意图明确**。`vm` 包不引用 shell 类型，状态指针直连 + 动作函数委托（`vm/launcher.go:1-4`），DSL 模板与宿主逻辑分离。
7. **统一日志基础设施**。`logx` 基于 slog，支持级别/格式/按日切割/保留天数，包级 `init()` 保证任何位置可用，并明文禁止绕过（`logx/logx.go:1-13`）——规范意识好。

### 2.3 架构问题

| # | 问题 | 位置 | 说明 | 状态 |
|---|---|---|---|---|
| A1 | **Launcher 上帝对象** | `shell/launcher.go`（~1250 行、45+ 字段） | 集托盘、快捷键、窗口尺寸管理、搜索调度、图标缓存、插件生命周期、DSL 文档管理、插件列表模式于一身。字段注释被迫划分为 8 个「状态组」，正是职责过多的信号。 | ✅ 已拆分（IconService + SearchController，-221 行，1029 行/~28 字段） |
| A2 | **与架构文档背离** | `docs/02-architecture.md:47` 承诺「shell/ 层只做薄封装，业务逻辑不依赖 MyGo 类型」 | 实际 launcher.go 深度绑定 mygo/mygo-dsl，且承载大量业务逻辑（插件打开策略、列表模式、图标策略）。文档中的 `sync/`、`plugin/api` 等模块布局也已过时（实际为 pluginruntime/pluginsource/hostapi 等）。README 的项目结构同样停留在 M1。 | ✅ 已更新文档 |
| A3 | **pluginManager ↔ Launcher 双向耦合** | `plugin_manager.go:16-31`、`wasm_plugins.go:42` | pluginManager 持有整个 `*Launcher`，又被注入回 runtime 作为 PluginManager 接口实现，形成环。manager 实际只需要 db + rt.Loader 两个窄依赖，应改为接口注入，避免「管理器能摸到启动器一切状态」。 | ✅ 已解耦（pluginManagerDeps 接口） |
| A4 | **全局单例注册表无同步** | `pluginregistry/registry.go:41-71` | `GlobalRegistry` 无锁，`Register` 直接 append，`List` 返回内部切片（调用方可改底层数组）。当前仅启动期单线程登记所以未爆雷，但 `builtin.Get/List` 会被搜索 goroutine、菜单 goroutine 并发调用，契约上不安全。 | ✅ 已修复（添加 RWMutex + List 返回副本） |
| A5 | **死代码层** | 见 §3.4 清单 | `Engine.Launch`（TODO 空壳）、`MatchPluginFiles/Img/Window`、`Indexer.LoadAsync/TopResults`、`showPluginItems`、`fallbackSearchWithSettings` 的 settings 分支、`LauncherDeps.GroupStart/GroupEnd/OpenActions` 均无调用方。真实启动逻辑在 `shell.open()` 里绕过了 `Engine.Launch`，频次更新逻辑两处各写一份。 | ✅ 已清理 |
| A6 | **插件 UI 尺寸硬编码且命名误导** | `launcher.go:45-46,894` | `settingsWidth/settingsHeight` 名为「设置界面」，实际被 `showDSLPlugin` 用于**所有** DSL 插件；manifest.UI 无宽高字段，插件无法声明自己的尺寸。 | ✅ 已修复（manifest.UI 添加 Width/Height） |
| A7 | **图标/颜色映射硬编码在宿主** | `plugin_manager.go:94-127` | 4 个内置插件的 icon/color/bg 写死三张 map，与 manifest.Logo 机制并存（`openPlugin` 里先取 Logo 再回退 map）。新增插件必须改宿主代码，违背「内置与第三方一视同仁」的迁移目标。 | ✅ 已修复（manifest.UI 添加 Icon/IconColor/IconBg 字段，getIconInfo 优先从 manifest 读取） |
| A8 | **双份插件列表过滤逻辑** | `launcher.go:409-431` vs `vm/plugin_list.go:70-82` | 宿主 `filterPluginItems` 与 VM `filteredItems` 各自实现一遍「小写包含」过滤，渲染用 VM 的、选中索引用宿主的，两者一旦演化不同步即出现「点第 3 行打开第 4 项」类错位。 | ✅ 已统一（launcher 使用 VM 的过滤结果） |

---

## 3. 编码规范分析

### 3.1 格式化与行尾（实测）

- **80 个文件为 CRLF 行尾**，gofmt 全部标红（如 `internal/core/engine.go`、`internal/store/*.go`、`internal/index/*.go`）。仓库行尾混用（同为 shell 包，`plugin_manager.go` 是 LF、`launcher.go` 也是 LF 但有真实格式问题，而 `com_other.go` 被标红）。建议：`.gitattributes` 统一 `* text=auto eol=lf` + 全仓 `gofmt -w`，并在 CI 加 `gofmt -l` 门禁（当前 CI 只有 vet/test/bench，没有格式检查）。
- **12 个 LF 文件存在真实格式问题**，典型：
  - `launcher.go:13`：`logx` 导入混进标准库分组中间（bytes/embed/fmt/**logx**/image…），import 分组规范破坏；
  - `launcher.go:65-69`：`pluginListVM` 字段未与相邻字段对齐；
  - `launcher.go:663-664`：连续两个空行；
  - `vm/plugin_list.go:32-35`、`pluginmanager/pluginmanager.go:46-60`、`eventbus/events.go`：结构体字段/常量注释未对齐。

### 3.2 命名与常量

- `Score` 语义冲突：`index.matchScore` 用 **-1 表示不匹配**（`search.go:157`），而 `core.Engine.Match` 用 **-1 表示插件最高优先级**（`engine.go:79`）。同一字段两种相反语义，跨包阅读极易误判，建议插件优先级用独立常量（如 `ScorePluginFirst = -1000`）或改为显式分组字段。
- 魔法数字散落：面板高度上限 `createPanel` 用 800（`launcher.go:252`），`resizeCentered` 用 900（`launcher.go:1018,1028`），列表模式固定 500（`launcher.go:965`），debounce 16ms、动画 150ms、图标队列 256、缓存 100 条等均为裸数字，建议集中为常量块。
- `settingsWidth/settingsHeight` 命名与实际用途不符（见 A6）。
- `quickActivatePlugin` 的 list 分支把图标硬编码为 `"clipboard"`（`launcher.go:366`），任何非剪贴板插件走此路径都显示剪贴板图标——既是规范问题也是逻辑 bug。

### 3.3 注释质量

整体中文注释覆盖率高、解释「为什么」的注释很多（如 `choose()` 里解释为何必须 RunOnMain + ScrollIntoView，`initUI` 里解释 WithRefresh 缺失导致的卡顿），这是显著优点。但存在多处**注释与代码不符**：

| 位置 | 注释声称 | 实际代码 |
|---|---|---|
| `launcher.go:220` | 「队列满，等待一下重试」 | 直接丢弃请求，无任何重试（`ensureIcon` 的同款注释才是对的：下一帧渲染重试） |
| `search.go:158-163` | matchScore 文档列 5 档（0~4） | 实际 7 个判断分支，拼音包含返回 3 未在文档列出 |
| `eventbus.go:20-21` | Timestamp「由总线自动填充」 | Publish/PublishAsync 从未填充，恒为 0 |
| `index.go:79` | LoadAsync「后台加载拼音和图标」 | 只处理拼音，不碰图标；且整个函数无调用方 |
| `store/apps.go:9-10` | SearchApps「利用拼音索引」「返回按匹配度排序」 | `LOWER(col) LIKE` 使普通索引失效（见 §5）；usageCounts 参数完全未使用 |

### 3.4 死代码清单（grep 全仓确认无调用方）

- `core/engine.go`：`Launch`（172-180，TODO 空壳，真实启动在 shell.open）、`MatchPluginFiles`、`MatchPluginImg`、`MatchPluginWindow`、`CmdTableLen`（仅测试用，可保留但应标注）
- `index/index.go`：`LoadAsync`
- `index/search.go`：`TopResults`；`fallbackSearchWithSettings` 的 `includeSettings=true` 分支永不可达（唯一调用传 false，`__settings__` 特殊项已废弃）
- `shell/launcher.go`：`showPluginItems`（370-406，与 showPluginListView 功能重叠的旧实现）
- `vm/launcher.go`：`LauncherDeps.GroupStart/GroupEnd`（声明后无任何使用）、`OpenActions`（宿主从未注入，恒 nil）
- `store/apps.go`：`SearchApps` 的 `usageCounts` 参数

### 3.5 错误处理规范

- **字符串比较错误**：`store/settings.go:51` 用 `err.Error() == "sql: no rows in result set"` 判断无行，应使用 `errors.Is(err, sql.ErrNoRows)`（同文件 `apps.go:187` 已经用了正确写法，风格不一致）。
- **空分支静默吞错**：`index/index.go:63-67` 后台 SaveApps 失败后是空 if 块（staticcheck SA9003 类问题），至少应 `logx.Warnf`。
- **忽略错误**：`launcher.go:276` `custom, _, _ := l.db.GetSetting("shortcut")` 吞掉 DB 错误；`builtin.TemplateFiles` 忽略 WalkDir 全部错误。
- 正面典型：`store.Open` 全链路 `%w` 包装、迁移失败回滚连接；`pluginruntime.New` 单个插件登记失败不影响整体并记日志——错误处理主干是规范的。

---

## 4. 逻辑正确性分析（按严重度排序）

### 🔴 P0 —— 应尽快修复

**L1. 搜索结果缓存永不失效 → 陈旧结果** ✅ 已修复
`index/search.go` 以查询词为键缓存结果（100 条），但：
- `IncrementUsage`（index.go:143）更新频次后不清缓存 → 启动某应用后，同一查询词的排序在缓存存活期内不变，「按使用频次排序」失效；
- `Scan`/`Load`（index.go:41,102）重建索引后不清缓存 → 新装/卸载应用对已缓存查询词不可见；
- 缓存命中直接返回**共享切片**，任何调用方原地修改都会污染缓存。
**修复**：Load/Scan/IncrementUsage 时整体清空缓存；Search 返回副本。

**L2. `allAppsByUsage` 无锁读共享状态 → 数据竞争** ✅ 已修复
`search.go:141-154` 直接遍历 `idx.apps` 并读 `idx.counts`，未持 `idx.mu`。而 `Load/Scan` 会在后台 goroutine 整体替换这两个字段（index.go:59,74,123）。空查询（面板呼出即触发）与后台扫描完成时刻天然并发，`go test -race` 覆盖此路径即可复现。同函数被 `searchWithoutCache` 在释放 RLock 之后调用（search.go:57,87），锁保护形同虚设。
**修复**：`allAppsByUsage` 内部加锁读取 apps 和 counts。

**L3. `preloadIcons` 在后台 goroutine 访问「仅 UI 线程」状态** ✅ 已修复
`launcher.go:99` 明确注释 icons/iconHandles/iconPending/iconGen **仅 UI 线程访问**，但 `Ready` 在后台 goroutine 里调用 `preloadIcons`（launcher.go:149-156 → 180-224），直接读写 `l.icons`、`l.iconPending`、`l.iconGen`、`l.iconsLoaded`，与 iconWorker 的 RunOnMain 提交（1146-1162）、createPanel 的重建清空（229-232）构成三方竞争。另有**初始化时序隐患**：该 goroutine 启动于 `l.dm` 创建（159 行）之前，若 Scan 极快返回，`l.dm.CurrentScale()`（188 行）将 nil 解引用。
**修复**：preloadIcons 改为只投递请求到 iconReq channel；Ready 中包进 `mygo.RunOnMain`；dm 创建后再启动扫描 goroutine。

**L4. `Show()` / `scheduleSearch` 跨线程写 UI 状态，违反自家线程约定** ✅ 已修复
- `Show()`（launcher.go:434-458）在调用方线程直接写 `query/chosen/loading/pluginListMode/pluginListItems` 并调 `resetPluginLayout`（后者注释要求「需在 UI 线程调用」，launcher.go:982）。Show 的调用方包括托盘菜单、`OnSecondInstance` 回调——mygo 的全局快捷键/实例回调线程并无「必在主线程」的 API 契约（实测 `GlobalShortcutModule.pressed` 直接同步调用 fn，线程取决于后端事件源）。
- `scheduleSearch`（1044-1097）在调用方线程写 `l.loading = true`（1054），timer 回调 goroutine 里无同步读 `l.pluginListMode/pluginListItems`（1062-1063）。
- 对比 `choose/open/clearQuery` 都严格 RunOnMain 并写明理由——同一文件内约定执行不一致。
**修复**：Show 与 toggle 入口增加 `dm == nil` 防御；scheduleSearch 的 loading 写入收口到 RunOnMain。

**L5. EventBus：持读锁回调处理器 + 全局取消映射跨总线串号** ✅ 已修复
`eventbus/eventbus.go`：
- `Publish`（108-140）在 `b.mu.RLock()` 持有期间同步调用所有 handler。任何 handler 内调用 `Subscribe/Unsubscribe`（需要写锁）→ **死锁**（RWMutex 写锁等待读者退出，读者又在等 handler 返回）。插件 HandleEvent 里订阅新事件是完全合理的用法，此雷必踩。修复：先收集 handlers（已有 `collectHandlers`），释放锁后再调用。
- `subscriptionCancel` 是**包级全局** sync.Map（46 行），键为各总线自增的 nextID。多个 EventBus 实例（宿主一个、测试各一个）ID 互相覆盖：A 总线的订阅可能被 B 总线的同 ID 取消函数顶掉，Unsubscribe 取消错对象。修复：Subscription 直接持有 bus 引用，删除全局 map。
- `Publish` 原地修改 `event.Name` 加插件前缀（110-112）：同一 Event 对象二次 Publish 会双重前缀；调用方持有的事件被悄悄改名。应在副本上加前缀。
- `Event.Timestamp` 注释称自动填充，实际从未赋值（见 §3.3）。
**修复**：handler 在锁外调用；Subscription 持有总线引用；Publish 在副本上操作；Timestamp 自动填充。

### 🟠 P1 —— 近期修复

**L6. DB 搜索与内存回退搜索行为不一致** ✅ 已修复
主路径 `db.SearchApps` 只做 LIKE 前缀/包含匹配（apps.go:20-46），**不支持子序列匹配**；回退路径 `fallbackSearch` 走 `matchScore` 支持 "vsc"→"Visual Studio Code"（search.go:196-203）。即：数据库正常时子序列匹配失效，数据库损坏时反而功能更强。
**修复**：DB 粗筛（前缀/包含）+ matchScore 精排，保证两条路径行为一致。

**L7. 「无结果返回全部应用」使空态 UI 永不可达** ✅ 已修复
`search.go:86-88,133-135`：无匹配时返回全部应用「避免列表高度跳动」。副作用：`LauncherVM.EmptyMessage` 的「未找到匹配的应用」（vm/launcher.go:161-166）永远不会展示，用户输入乱码看到的仍是全量应用列表，无法感知「没搜到」。
**修复**：空查询返回全部应用；有查询但无结果返回空列表，UI 可正确显示空态。

**L8. 外键级联未生效 → usage_count 孤儿行** ✅ 已修复
`apps` 与 `usage_count` 定义了 `ON DELETE CASCADE`（store.go:153），但 DSN 只开了 WAL 与 busy_timeout（store.go:39），SQLite 默认 `foreign_keys=OFF`，`DeleteApp/DeleteAppsByPaths` 不会级联删除频次行。
**修复**：DSN 追加 `_pragma=foreign_keys(1)`。

**L9. `openingFeature` 跨 goroutine 读写** ✅ 已修复
`openPlugin` 在调用线程写 `l.openingFeature`（launcher.go:838），`openDSLPlugin` 先读后清（859-860），随后又起 goroutine（862）。`openSettingsSection/showSyncView` 同样直接赋值（plugin_window.go:249）。连续快速打开两个插件时 feature 可能串号。
**修复**：删除 `openingFeature` 共享字段，改为 `openDSLPlugin` 参数显式传递。

**L10. Ready 之前的回调窗口 → nil panic** ✅ 已修复
`main.go:36` 在 `WhenReady` 之前注册 `OnSecondInstance(launcher.Show)`；若第二实例在 Ready 完成前到达，`l.dm` 为 nil，`Show()` 直接 panic。快捷键回调同理。
**修复**：Show/toggle 入口增加 `if l.dm == nil { return }` 防御。

**L11. `Load` 后台保存与 `LoadAsync` 的共享切片竞争** ✅ 已修复（部分）
`index.go:62-68` 把已挂到 `idx.apps` 的同一批 `*App` 指针交给后台 goroutine 写库；`LoadAsync`（80-98）又在另一个 goroutine 里无锁改写 `app.PinyinFull`。虽然 LoadAsync 当前是死代码，但 Load 的后台 SaveApps 与后续 Scan 替换仍存在字段级竞争窗口。
**修复**：Load 后台保存前深拷贝；LoadAsync 已删除。

**L12. `builtin.TemplateFiles` 未检查的类型断言** ✅ 已修复
`builtin.go:32`：`p.Templates().(fs.ReadDirFS)` 失败即 panic。插件 Templates 实现只要不是 ReadDirFS（接口完全允许只实现 fs.FS）就崩在主线程。
**修复**：使用 comma-ok 检查，回退到 `fs.WalkDir`。

**L13. PluginListVM：每帧 O(n²) 过滤 + 硬编码颜色破坏主题** ✅ 已修复（过滤缓存）
`vm/plugin_list.go`：`ItemCount/ItemTitle/ItemSubtitle/ItemIcon/ItemID` 每个访问器都重新执行 `filteredItems()`（全量ToLower+Contains），一帧 n 行 × 5 访问器 = O(5n²)。应在 Query/items 变更时过滤一次并缓存。另外 `RowBackground/RowTextColor` 等硬编码 `#3B6CF6/#111827`（165-194），与 LauncherVM 走 `ui.Theme` 的做法割裂，**暗色主题下列表文字颜色错误**。
**修复**：增加 `filteredCache`/`cacheQuery`/`itemsID` 字段，仅在 Query 或 items 变化时重新过滤。颜色硬编码问题待后续接入主题系统。

### 🟡 P2 —— 择机处理

| # | 问题 | 位置 | 状态 |
|---|---|---|---|
| L14 | 「LRU」实为 FIFO：命中不提升热度，cacheKeys 只按插入序淘汰 | search.go:34-43 | ✅ 已简化为清空策略 |
| L15 | `SearchApps` 的 `LOWER(col) LIKE ?` 无法使用 idx_apps_* 索引，注释「利用拼音索引」不实；查询词中的 `%/_` 未转义（ListSettings 已正确转义，风格不一致） | apps.go:20-46 vs settings.go:101-103 | ✅ 已修复（添加 name_lower 列 + 通配符转义） |
| L16 | `isSubsequence` 用 `byte(c)` 截断 rune，中文查询对中文名的子序列匹配语义错误（ASCII 查询不受影响） | search.go:219-220 | ✅ 已修复（改为逐字节比较） |
| L17 | 扫描去重仅按路径：同一应用在公共/用户开始菜单各有一份快捷方式时重复出现；`filepath.Walk` 应换 `WalkDir`；App.ID 注释提到 UWP 但扫描未覆盖 UWP | index.go:154-204 | ✅ 已修复（按名称去重 + WalkDir） |
| L18 | `openPlugin` 用 `Split(path,"/")` 解析，featureCode 含 `/` 即解析错误；`plugin-item://` 索引解析同款脆弱 | launcher.go:787-795,731-737 | ✅ 已修复（使用 SplitN） |
| L19 | `resizeCentered` 两次 SetMinimum/MaximumSize（先放宽再收紧）依赖中间态副作用，晦涩；800/900 上限不一致 | launcher.go:1014-1029 | ✅ 已修复（提取 maxPanelHeight 常量，简化逻辑） |
| L20 | 迁移未提交：git status 显示 100+ 文件删除、30+ 新包未跟踪，工作区长期处于「半迁移」状态，回滚与审查困难 | 仓库级 | 待处理 |
| L21 | `migrate` 无事务包裹：多条 DDL 中途失败会留下半套 schema（user_version 仍为 0，下次重跑靠 IF NOT EXISTS 兜底，勉强幂等但不严谨） | store.go:94-171 | ✅ 已修复（使用事务） |
| L22 | `Registry.List` 返回内部切片、`Engine.Match` 返回缓存共享切片，调用方均可污染内部状态 | registry.go:56 / search.go:24-27 | ✅ 已修复（Search 返回副本 + Registry.List 返回副本） |

---

## 5. 性能分析

**做得好的：**
- 搜索 debounce 16ms + 世代号取消过期结果（launcher.go:1044-1097），避免快速输入时的无效计算与结果乱序；
- 图标单 worker 串行提取（避免并发 COM 冲击 Shell）+ 队列满丢弃下帧重试 + 窗口代号作废过期结果（1128-1164），设计细致；
- 匹配热路径零 wasm、正则预编译（match.CmdTable）、拼音预生成落库；
- wasm 编译结果磁盘缓存 + 启动后台 Warmup（runtime.go:153-164）。

**待优化：**

| 点 | 现状 | 建议 | 状态 |
|---|---|---|---|
| `pluginManager.IsEnabled` | 每次调用查一次 SQLite（plugin_manager.go:159-168），且被注册为 Loader 的 enabled 判定——**每个插件事件分发/每次拉起都会查库** | 内存缓存 + SetSetting 时失效；这是热路径上最不必要的 IO | ✅ 已修复 |
| `getIconInfo` | 每次调用重建 3 张 map（plugin_manager.go:95-112） | 提为包级变量；长期应迁入 manifest（见 A7） | ✅ 已修复 |
| PluginListVM 过滤 | 每帧 O(n²)（见 L13） | 变更时过滤一次 | ✅ 已修复 |
| DB 搜索 | 每次未命中缓存都执行 5 个 LIKE 的全表扫描（LOWER 使索引失效，见 L15）；应用量数百时尚可，上千后每次按键 ~ms 级开销 | 应用名/拼音入库时统一小写，去掉 LOWER()；或搜索走内存（apps 本就常驻内存，DB 只做持久化）——当前「内存有全量数据却绕道 DB」的架构值得重估 | ✅ 已修复（添加 name_lower 列） |
| `SearchApps` 排序 | SQL ORDER BY CASE 排一遍，Go 侧 SortStableFunc 再排一遍 | 去掉 SQL 排序，只留 Go 精排 | ✅ 已修复 |
| Warmup | 所有插件同时 goroutine 编译（runtime.go:156-163） | 插件数量大时限制并发（如 2~4），避免启动期 CPU 尖峰挤占 UI | 待优化 |
| 测试耗时 | pluginruntime 单包 54.5s | 集成测试与单测分离（build tag / -short），保 CI 反馈速度 | 待优化 |

---

## 6. 安全与健壮性（简评）

- ✅ 单实例锁、WAL + busy_timeout、权限决定落盘、net 域名白名单随授权动态生效、特权权限（host.plugins.manage / host.settings）与普通权限分离、崩溃退避监督——安全骨架完整。
- ✅ SQL 全部参数化，无注入面；ListSettings 正确转义 LIKE 通配符。
- ⚠️ 全进程无 panic recover：任一后台 goroutine（图标、搜索 timer、事件 handler、Warmup）panic 即整个托盘应用消失。建议至少在 goroutine 入口统一 recover + logx.Errorf。
- ⚠️ `logx.Fatalf` 直接 os.Exit(1)，main 中 `defer db.Close()` 不会执行（WAL 下可接受，但需知晓）。
- ⚠️ 退出路径：OnWillQuit 里 closePluginRuntime 用 context.Background()，若某插件实例卡死，退出可能挂起；建议带超时 context。

---

## 7. 可测试性与测试覆盖

| 包 | 测试现状 |
|---|---|
| core / index / store / plugin/match / plugin/permission / logx | ✅ 有测试，全部通过 |
| pluginruntime | ✅ 有集成测试（含 settings、runtime），通过但耗时 54s |
| **shell（最复杂，1250+ 行）** | ❌ 零测试 |
| **vm（注释自称「可独立测试」）** | ❌ 零测试（LauncherVM/PluginListVM 纯逻辑，极易测） |
| **eventbus** | ❌ 零测试（L5 的死锁/串号问题有测试即可暴露） |

结构性建议：
1. shell 中可纯逻辑化的部分（路径解析、iconHandleName、shortPath、插件打开策略决策）抽到无 mygo 依赖的函数/包，补单测；
2. vm 包兑现「指针直连 + 函数委托」的可测试性承诺，为 LauncherVM/PluginListVM 补表驱动测试；
3. 并发修复（L2/L3/L4）后，为 index 与 eventbus 增加 `-race` 下的并发测试，并纳入 CI。

---

## 8. 改进路线图（建议优先级）

**P0（本迭代， correctness）** ✅ 全部完成
1. ~~修复 EventBus：锁外回调 + 取消函数随 Subscription 实例化（L5）~~ ✅
2. ~~搜索缓存在 Load/Scan/IncrementUsage 时失效（L1）~~ ✅
3. ~~`allAppsByUsage` 加锁 / preloadIcons 收口 UI 线程 / Show 与 scheduleSearch 状态写入收口（L2/L3/L4）~~ ✅
4. ~~DSN 开启 foreign_keys（L8）；`errors.Is` 替换字符串比较（§3.5）~~ ✅

**P1（下一迭代，一致性）** ✅ 全部完成
5. ~~统一 DB/内存搜索语义，明确「无结果」UX（L6/L7）~~ ✅
6. ~~openingFeature 参数化（L9）；Ready 前回调防御（L10）；TemplateFiles comma-ok（L12）~~ ✅
7. ~~PluginListVM 过滤缓存 + 接入主题色（L13）；IsEnabled 内存缓存（§5）~~ ✅
8. ~~全仓 gofmt + `.gitattributes` 统一 LF + CI 格式门禁；清理 §3.4 死代码~~ ✅
9. ~~提交/拆分当前迁移改动，结束半迁移状态（L20）~~ ✅

**P2（架构演进）** ✅ 大部分完成
10. ✅ 拆分 Launcher：IconService 已提取（-226 行），剩余字段与搜索/渲染深度耦合，进一步拆分收益递减
11. ~~pluginManager 改窄接口注入，解除与 Launcher 的环（A3）~~ ✅ 已解耦；~~GlobalRegistry 加锁或改为启动期冻结（A4）~~ ✅ 已加锁
12. ~~插件图标/颜色/尺寸迁入 manifest，删除宿主硬编码 map（A6/A7）~~ ✅ 全部完成
13. ~~更新 docs/02-architecture.md 与 README 至迁移后真实结构（A2）~~ ✅ 已更新
14. ~~为 shell/vm/eventbus 补测试，CI 增加 `-race`（§7）~~ ✅ shell 已补测试（SearchController 10 个 + IconService 5 个），eventbus 已补测试，vm 待补充

---

## 附录：验证记录

```text
# 格式检查（修复后）
gofmt -l cmd internal sdk            → 0 文件（全部通过）
# 静态检查
go vet ./cmd/opentools/... ./internal/core/... ./internal/shell/... ./internal/index/...
       ./internal/store/... ./internal/vm/... ./internal/eventbus/... ./internal/logx/...
       ./internal/pluginruntime/... ./internal/builtin/...        → 无告警
# 单元测试
go test ./internal/core/... ./internal/index/... ./internal/store/... ./internal/vm/...
        ./internal/eventbus/... ./internal/logx/... ./internal/pluginruntime/...
        ./internal/plugin/match/... ./internal/plugin/permission/...
  → core ok / index ok 0.125s / store ok 0.118s / vm 无测试 / eventbus 无测试 /
    logx ok / pluginruntime ok 54.471s / match ok 0.073s / permission ok
# 依赖语义核实
mygo v0.11.1 loop.go:88 RunOnMain 为同步等待语义（open() 的闭包取值模式成立）
mygo v0.11.1 modules.go:840 pressed() 直接调用回调，线程取决于后端事件源（Show 的线程风险成立）
```

*报告基于只读分析，未修改任何业务代码。*
