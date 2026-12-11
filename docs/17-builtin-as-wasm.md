# 17 内置插件 WASM 化方案

状态：方案（待评审）。关联文档：[03 插件模型](03-plugin-model.md)、[04 WASM ABI](04-wasm-abi.md)、[06 宿主 API](06-host-api.md)、[07 权限与安全](07-security.md)。

## 1. 目标

1. 内置插件（`settings`、`clipboard`）与普通插件走同一条加载链路：wasm + `plugin.json` + 模板。
2. 内置插件崩溃、死循环、内存超限只影响自身，不影响主程序。
3. 内置插件同样受权限检查。权限不够时，宿主可以通过新增方法或新增权限暴露更多能力，不改 ABI。

## 2. 现状

| 项 | 现状 | 问题 |
|---|---|---|
| 注册 | `internal/builtin/builtin.go` 的 `init()` 把 `settings.Plugin`、`cbplugin.Plugin` 注册到 `pluginregistry.GlobalRegistry` | 编译期绑定，主程序必须 import 插件包 |
| 运行 | `shell/launcher.go`、`shell/plugin_manager.go` 通过 `builtin.Get(id)` 取插件，在主进程内 `NewViewModel(db)` | 插件 panic 会带崩主程序 |
| 依赖 | 插件直接 import `internal/store`、`internal/clipboard`、`internal/eventbus`、`internal/pluginmanager` | 绕过权限，无法脱离主程序编译 |
| 权限 | `plugin.json` 写了 `clipboard:read`、`settings:write`、`sync`，但内置路径不检查 | 声明形同虚设；且文档用 `clipboard.read`，清单用 `clipboard:read`，命名不一致 |
| wasm 运行时 | `internal/plugin/host`（wazero、ABI、dispatcher、`permstore`）已实现 | `shell` 没有调用它：`grep NewHost/LoadInstance` 在 `internal/shell`、`internal/vm` 下无结果，普通 wasm 插件的启动链路尚未接入 |
| 其他 | `settings` 通过 `PluginManager` 接口直接操作启动器 | 需要“特权能力”，目前 `ot.*` 没有对应方法 |

结论：前置工作是把普通 wasm 插件接入 `shell`；内置插件 WASM 化是在这条链路上去掉 `builtin` 特例。

## 3. 总体设计

```
              ┌──────────────── 主程序（宿主）────────────────┐
 plugin.json  │  PluginSource ──► PluginLoader ──► host.Host    │
 + .wasm      │  ├ EmbedSource   (内置，go:embed)   │  wazero   │
 + templates  │  └ DirSource     (已安装，.otp)     │  每插件一实例│
              │                                     ▼           │
              │  Dispatcher ──► Capability Registry ──► 各 xxxapi│
              │       ▲  权限检查（统一入口）                     │
              └───────┼─────────────────────────────────────────┘
                      │ opentools.call / result / state_set / results / log
                 ┌────┴─────┐
                 │ wasm 插件 │  settings / clipboard / 第三方，无区别
                 └──────────┘
```

### 3.1 统一来源：PluginSource

新增 `internal/pluginsource`，取代 `pluginregistry` + `builtin`：

```go
type Source interface {
    List() []Package            // 返回清单 + wasm 字节/路径 + 模板 fs.FS
}
type Package struct {
    Manifest  *manifest.Manifest
    Wasm      func() ([]byte, error) // 懒读取
    Templates fs.FS
    Origin    Origin               // OriginBuiltin | OriginInstalled | OriginDev
}
```

- `EmbedSource`：主程序用 `//go:embed assets/builtin/*` 内嵌每个内置插件的 `plugin.json`、`plugin.wasm`、`templates/`。
- `DirSource`：扫描 `PluginDir`，即现有的安装目录。
- `PluginLoader` 只认 `Package`，之后的实例化、模板加载、关键字索引、事件订阅、UI 渲染都不再区分来源。`launcher.go`、`plugin_manager.go`、`core/engine.go` 里的 `builtin.Get/List` 全部改为 `loader`。
- `Origin` 只影响三件事：不可卸载、签名视为宿主信任（内嵌即由主程序签名保证，不做 ed25519 校验）、可申请特权权限（见 4.3）。

### 3.2 内置插件的构建

- `plugins/settings`、`plugins/clipboard` 改为 `GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared`，入口用 `sdk/go`（`viewmodel`、`dslviewmodel`、`component`），导出 `ot_on_enter`、`ot_on_event` 等。
- 产物由 `otp build` 生成，经 `scripts/build-builtin.ps1`（及 CI）复制到 `internal/builtin/assets/<id>/`。`go generate ./internal/builtin` 触发该脚本。
- 插件包不得再 import `internal/*`。允许依赖：`sdk/go/*` 与纯算法子包（如 `calc`、`jsonengine`）。CI 增加一条检查：`go list -deps` 中出现 `opentools/internal/` 即失败。
- 开发便利：`OT_BUILTIN_DIR=<目录>` 环境变量让 `DirSource` 覆盖同 ID 的内嵌包，改插件不必重编主程序（沿用 [11](11-dev-mode.md) 的 dev 机制）。

### 3.3 隔离

| 风险 | 措施 |
|---|---|
| 插件 panic/trap | wazero 把 trap 转成 error。`Instance.Call` 返回错误后，实例标记为 `crashed`，主程序不受影响 |
| 死循环 | 沿用单次调用超时（默认 3 s，`WithCloseOnContextDone`），超时终止实例 |
| 内存 | 每实例 `memoryMB` 上限；超出分配时 trap |
| 宿主回调 panic | `Dispatcher.Dispatch` 外层 `defer recover`，转成 `internal` 错误结果，不向上传播 |
| 崩溃恢复 | `PluginLoader` 加 supervisor：崩溃后指数退避重启，10 分钟内超过 3 次则置为 `failed` 并停止重启 |
| UI 表现 | 插件视图崩溃时，宿主渲染固定的“插件已停止响应，[重载]”占位页，数据与关键字索引不受影响 |
| 关键内置插件 | 搜索与启动器本身（`core`、`index`）不属于插件，不 WASM 化；设置插件崩溃时用户仍能唤起面板、搜索、重载设置 |

### 3.4 状态与数据

- 数据：内置插件使用 `db.*`（私有 SQLite，按插件 ID 命名）。`clipboard` 的历史记录从 `vm.HistoryStore(db *store.DB)` 迁移为 `db.exec/db.query`。
- 迁移：首版保持表名不变，宿主在首次加载时把主库中 `clipboard_*` 表的数据复制到插件私有库一次（`internal/migrate` 增加一步），成功后写标记。
- 事件：`system.clipboard.change` 由宿主按 `subscribes` 与 `clipboard.watch` 权限转成 `ot_on_event({kind:"clipboard.change"})`；`eventbus` 保留在宿主内部，插件不直接接触。

## 4. 权限与能力扩展

### 4.1 统一权限入口

现在的权限检查分散在各 `xxxapi` 内部。改为在 Dispatcher 层统一检查，方法表声明所需权限：

```go
type MethodSpec struct {
    Name    string
    Perm    string   // 需要的权限，空表示无需权限
    Tier    Tier     // TierNormal | TierPrivileged
    Async   bool
    Handler MethodHandler
}
registry.Register(MethodSpec{Name: "clipboard.readText", Perm: "clipboard.read", Handler: ...})
```

`Dispatch` 流程：查方法 → 检查 `Perm`（`permstore.IsGranted`）→ 限流 → 调 `Handler`。内置与第三方走同一函数，不存在“内置免检”的分支。

### 4.2 权限命名

统一为点号小写（与 [07](07-security.md) 一致）：`clipboard.read`、`clipboard.write`、`clipboard.watch`、`net:<host>`、`fs:<scope>`。清单加载时做一次兼容映射（`clipboard:read` → `clipboard.read`）并记 warning；内置插件的 `plugin.json` 同步改掉。

### 4.3 特权权限（Tier）

内置插件需要的能力比普通插件多，例如设置插件要管理其他插件。新增 `host.*` 命名空间，权限分两级：

| 级别 | 示例 | 谁能获得 |
|---|---|---|
| 普通 | `db`、`clipboard.read`、`net:<host>`、`notify` | 任何插件，用户授权 |
| 特权 | `host.plugins.manage`、`host.settings`、`host.sync`、`host.shortcut.global`、`host.dev.*` | 仅 `Origin==OriginBuiltin`，或签名公钥属于官方密钥列表的插件 |

- 第三方清单声明了特权权限：安装时直接拒绝并提示，不进入授权对话框。
- 内置插件的特权权限与清单中声明的普通权限，在首次加载时以 `grantedBy:"system"` 自动授予，写入 `permstore`；用户仍可在设置里撤销非必需权限（撤销后调用返回 `permission_denied`）。`host.plugins.manage` 等设置页自身必需的权限标记为 `locked`，不可撤销。
- `HighRisk` 判定（`permission.isHighRisk`）改为查表，不再用正则前缀；特权权限在 UI 上单独标识。

### 4.4 “权限不够时可以暴露更多”

扩展点只有一个：往 Capability Registry 加 `MethodSpec`，不改 ABI、不改 wasm 导入。流程：

1. 内置插件发现缺能力 → 在 `internal/plugin/host/<name>api/` 新增方法，声明 `Perm` 与 `Tier`。
2. 在 `permission` 的权限表里登记新权限（名称、描述、风险、级别、是否可撤销）。
3. 在需要它的内置插件 `plugin.json` 的 `permissions` 里加上。
4. 宿主升级后首次启动，内置插件新增权限自动授予；第三方插件新增权限仍按 [07](07-security.md) 要求“重新征得用户同意”。
5. 插件侧用 `ot.has("host.plugins.list")` 探测，旧宿主返回 `unsupported` 时降级。

运行时授权（普通权限）：`permission_denied` 错误体增加 `required` 字段，SDK 提供 `ot.permission.request(perm)`，宿主弹出自己绘制的授权对话框，结果通过 `done` 事件回给插件。特权权限不支持运行时申请。

### 4.5 settings 插件需要的新增方法

由现有 `pluginmanager.PluginManager` 接口映射，作为特权方法：

| 方法 | 权限 | 对应现有接口 |
|---|---|---|
| `host.plugins.list` / `host.plugins.get` | `host.plugins.manage` | `ListPlugins`、`GetPlugin` |
| `host.plugins.enable` / `disable` / `start` / `stop` / `uninstall` | `host.plugins.manage` | 对应同名方法（内置不可卸载由宿主判断） |
| `host.plugins.permissions` / `grant` / `revoke` | `host.plugins.manage` | `GetPermissions`、`GrantPermission` 等 |
| `host.settings.get` / `set` | `host.settings` | 主库设置表 |
| `host.shortcut.list` / `set` | `host.shortcut.global` | 快捷键配置 |
| `host.sync.status` / `run` / `configure` | `host.sync` | 见下 |

同步（`plugins/settings/sync`：blob、data、Argon2id 加密、S3/WebDAV）的处理：加密与凭据库访问属于宿主敏感能力，且 [07](07-security.md) 规定"插件不能访问同步通道与凭据"。因此同步引擎保留在宿主（移到 `internal/sync`），设置插件只通过 `host.sync.*` 驱动，只拿到状态与进度，拿不到密钥。

### 4.6 devconsole 插件需要的新增方法

开发者控制台（`plugins/dev/devconsole`，面向第三方插件开发者的调试工具）需要的特权方法，详见 [docs/19-devconsole-dev-plan.md](19-devconsole-dev-plan.md) §5.1：

| 方法 | 权限 | 用途 |
|---|---|---|
| `host.dev.status` | `host.dev` | 开发者模式/dev 连接状态 |
| `host.dev.plugins.list` | `host.dev` | 当前 dev 插件列表 |
| `host.dev.timeline.poll` | `host.dev` | 批量拉取时间线（含关联调用聚合） |
| `host.dev.state.get` / `set` | `host.dev` | 状态树快照 / 编辑回注（投递 change） |
| `host.dev.emit` | `host.dev` | 模拟触发（与 `otp emit` 同一入口） |
| `host.dev.fault.toggle` | `host.dev` | 故障注入开关 |
| `host.dev.perms.list` / `revoke` | `host.dev` | 权限页：dev 插件权限逐项开关 |
| `host.dev.db.query` | `host.dev` | 只读 SQL（dev 插件私有库） |
| `host.dev.stats` / `logs` | `host.dev` | 内存/耗时统计、日志流 |
| `host.dev.reload` | `host.dev` | 手动热重载目标插件 |
| `host.dev.export` | `host.dev` | 场景文件导出 |

**安全边界**：
- 所有 `host.dev.*` 方法只允许操作 `OriginDev` 插件与 `dev/<插件ID>/` 数据目录，对已安装生产插件一律拒绝
- 「设置 → 开发者」未开启时，宿主不登记控制台实例、不启用 `host.dev.*`
- 控制台自身豁免故障注入（`host.dev.fault.*` 只作用于目标 dev 插件）

## 5. 迁移步骤

| 阶段 | 内容 | 验收 |
|---|---|---|
| P0 | 把普通 wasm 插件接入 `shell`：启动时 `host.NewHost`，`LoadInstance`，`ot_on_enter/ot_on_event` 驱动 `dsl` 视图，`state_set`/`results` 真正落地（目前 `abi.go` 里是 TODO） | 用 `plugins/ottest` 编出的 wasm 在面板里能显示并响应点击 |
| P1 | 权限统一：`MethodSpec` + Dispatcher 统一检查、权限命名统一、`Tier`、特权拒绝逻辑 | `permission_denied`、特权拒绝、撤销生效的单元测试 |
| P2 | 引入 `pluginsource`，`launcher`、`plugin_manager`、`core/engine` 改用 `loader`；`builtin` 暂时作为 `OriginBuiltin` 的适配实现保留 | 现有行为不变，全部测试通过 |
| P3 | `clipboard` WASM 化：历史存 `db.*`，事件投递，复制回写走 `clipboard.write`，数据迁移 | 杀掉 clipboard 实例，面板与搜索正常，重载后历史仍在 |
| P4 | `host.*` 特权方法 + `settings` WASM 化；同步引擎迁到 `internal/sync` | 设置页全部 tab 可用；人为让设置插件 panic，主程序存活 |
| P5 | 删除 `internal/builtin` 的编译期 import、`pluginregistry.GlobalRegistry`；CI 增加“插件包不得依赖 internal”的检查；更新 `plugins/README.md`（其中“注册到主程序”一节已不适用）与 [03](03-plugin-model.md) | `go list -deps` 检查通过；主程序不再 import `plugins/*` |

P0 与 P1 互不依赖，可并行。

## 6. 影响文件

- 新增：`internal/pluginsource/`、`internal/builtin/assets/`、`scripts/build-builtin.ps1`、`internal/sync/`、`internal/plugin/host/hostapi/`（`host.*` 方法）。
- 修改：`internal/plugin/host/{dispatcher*.go,abi.go}`、`internal/plugin/permission/permission.go`、`internal/plugin/permstore`、`internal/shell/{launcher.go,plugin_manager.go}`、`internal/core/engine.go`、`plugins/{settings,clipboard}`（入口改为 sdk/go）、各 `plugin.json`。
- 删除（P5）：`internal/pluginregistry`、`internal/builtin` 的注册逻辑。

## 7. 风险与取舍

| 项 | 说明 | 处理 |
|---|---|---|
| 体积与启动 | Go 编译的 wasm 每个约 2–4 MB，实例化有成本 | 编译缓存（`CacheDir`）、懒加载、空闲卸载；关键字索引来自清单，不需要先实例化插件。可选：内置插件改用 TinyGo 减小体积，但需核实 `wasmexport` 支持 |
| 性能 | 视图交互多一层 JSON 往返 | `state_set` 帧内合并（已有设计）；基准放进 `benchmarks/` |
| 剪贴板监听 | 后台插件，需常驻 | 内置 clipboard 声明 `clipboard.watch`，由 `background` 管理器托管，内存上限独立 |
| 开发体验 | 改内置插件需要重编 wasm | `OT_BUILTIN_DIR` 覆盖，`otp dev` 热重载 |
| 范围 | `plugins/` 下还有 `calcpad`、`jsontool`、`marketplace`、`devconsole` 等，不在内置注册表中 | 本方案只改 `settings`、`clipboard`。其余按同一模式后续迁移 |
| 兼容 | 旧清单的 `clipboard:read` 写法 | 加载时兼容映射并告警，一个版本后移除 |

## 8. 需要确认

1. 同步引擎留在宿主（本方案默认）还是整体放进 wasm？后者需要给插件开放凭据库，与现有安全文档冲突。
2. 内置插件的普通权限是否允许用户撤销？本方案默认可撤销，仅设置页自身必需权限锁定。
3. P0（普通 wasm 插件接入 shell）是否已有分支在做？避免重复。

## 9. 实施状态

已实现并有测试覆盖（`go test ./...` 通过）：

| 项 | 位置 | 说明 |
|---|---|---|
| wasm 运行时胶水（SDK） | `sdk/go/wasmrt` | `wasmexport`/`wasmimport` 绑定、`App`（状态补丁、动作、v-model）、panic 兜底 |
| 宿主运行时修复 | `internal/plugin/host` | 注册 `opentools` 导入模块（原先从未注册）、`WithCloseOnContextDone` 使超时真正生效、`Send`、`LoadInstanceBytes`、内存上限校验、崩溃回调、分发器 panic 兜底、结果句柄淘汰 |
| 权限分级 | `internal/plugin/permission/tier.go` | `Origin`、特权权限（`host.*`）、`RegisterBuiltin`、锁定权限、旧写法规范化 |
| 统一方法表 | `dispatcher_enhanced.go` | `MethodSpec{Name,Perm,Handler}`、`ot.has` 返回 `granted`、`permission_denied` 带 `required`、`AdoptFull` 接入真实 db/fs/net/system 实现 |
| 统一来源与监督 | `internal/pluginsource` | `EmbedSource`/`DirSource`、`Loader`（懒加载、崩溃退避、3 次/10 分钟后 failed、手动重载、启停、权限授予/撤销） |
| 界面桥 | `internal/remoteui` | JSON Merge Patch 状态树 + `dsl.Resolver`，v-model/动作转事件 |
| 适配与组装 | `pluginsource/adapter.go`、`internal/pluginruntime` | wasm 插件适配为 `BuiltinPlugin`，启动器/搜索/插件管理无需区分类型 |
| 启动器接入 | `internal/shell/wasm_plugins.go`、`plugin_manager.go` | 启动运行时、剪贴板监听、`OnOpen`/`OnClose`、真实的运行状态与权限 |
| 特权宿主方法 | `internal/plugin/host/hostapi` | `host.plugins.*`（权限 `host.plugins.manage`） |
| 内置插件 | `plugins/{clipboard,jsontool,calcpad,settings}` | 全部为 wasm，由 `scripts/buildbuiltin` 生成并内嵌；主程序不再编译任何插件代码 |
| 权限持久化 | `permission/persist.go` | 只保存用户的显式决定（授予/撤销）到 `<数据目录>/permissions.json`；内置插件新增的权限仍自动授予，用户撤销过的重启后保持撤销；特权权限锁定 |
| 设置与同步迁入插件 | `plugins/settings`、`hostapi/{settings,data}.go` | 主程序只提供 `host.settings.*`（设置存储）、`host.plugins.*`、`host.data.*`（按插件 `sync` 声明访问其数据）与 `net.fetch`（新增 `bodyBase64` 二进制收发）；同步引擎、加密、WebDAV/S3 客户端都在插件里 |
| 插件级超时 | `manifest.timeoutSec`、`Host.SetPluginTimeout` | 同步需要多次网络往返，设置插件声明 120 秒（上限 120） |

设置插件迁移的设计决定（取代第 4.5 节与第 8 节第 1 条“同步引擎留在宿主”）：

- 同步在插件内实现，宿主不感知同步；宿主只保证插件只能拿到对方声明可同步的数据。
- 远端格式：`meta.json`（明文：Argon2id 参数、盐、口令校验块）+ 每台设备一个加密快照 `devices/<设备ID>.bin`（AAD 为设备 ID，防止改名冒充）。每台设备只写自己的文件，因此 WebDAV/S3 不需要锁或条件写入。
- 合并：按键最后写入胜出，时间戳为 HLC + 设备 ID（全序）；删除用墓碑，保留 30 天。新设备首次加入时，远端已有的键优先于本机默认值；关闭某类数据的同步不会删除远端数据。
- 后端口令与同步口令保存在设置插件的私有数据库（本机，不参与同步）。

测试中发现并修复的既有缺陷：宿主从未注册 `opentools` 导入模块；`DefaultTimeout` 因未开启 `CloseOnContextDone` 不生效；`db.kv.get` 在首次写入前报 `no such table`；`calc` 引擎把 `0.1+0.2` 显示为 `0.3000000000`；剪贴板插件原模板不是合法 mgv 且从未接入事件总线与系统剪贴板；`DBManager.GetDB` 未校验插件 ID，可借 `../` 访问数据目录之外的文件。

### 未完成

| 项 | 状态 |
|---|---|
| 自动同步 | 只有“完成配置后同步一次”和“立即同步”按钮；宿主还没有定时器（`ot.timer`），无法后台定时同步 |
| 凭据保护 | WebDAV/S3 密码与同步口令以明文存放在设置插件的私有 SQLite（本机用户可读）；系统凭据库尚未提供给插件 |
| 同步时其他插件正在运行 | 同步写入对方数据后不会通知对方；计算稿纸若正打开，会在下次进入时才读到新内容，期间的编辑可能覆盖同步来的数据 |
| 设置插件体积 | wasm 约 12.5 MB（`net/http` + 加密库），首次编译较慢，之后走磁盘编译缓存 |
| Git 后端 | 旧代码中未接入的 Git 后端（`sync/git`）与旧同步数据层（`sync/data`、`sync/engine`、`sync/blob`）已删除，界面只提供 WebDAV 与 S3 |
| 已安装插件的加载入口 | `DirSource` 与 `Loader` 已支持，但安装目录扫描只在启动时进行，安装/卸载后的热更新、`.otp` 签名校验未接入 `Loader` |
| 界面实机验证 | 模板通过了 `dsl.Check`（含 `ui.state/actions` 一致性），状态与交互经 wasm 端到端测试；**没有**在真实窗口里目视验证渲染与输入手感 |
| list 模式快速入口 | jsontool/calcpad 规格里的“主面板粘贴即处理/快速计算”未实现 |
