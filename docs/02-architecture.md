# 02 总体架构

## 进程与模块

单进程，插件作为 WASM 实例在进程内运行，无子进程、无 IPC 序列化开销。

```
┌─────────────────────────── openTools（单进程）───────────────────────────┐
│ cmd/     主程序入口（单实例锁、store.Open、NewLauncher、事件循环）         │
│ shell/   Launcher 主控制器：托盘、全局快捷键、面板窗口、搜索调度、图标缓存  │
│          插件生命周期管理、DSL 文档管理、插件列表模式                       │
│ ui/      宿主自身界面（面板、设置，均为 .mgv 模板）+ 插件界面渲染          │
│   └ dsl/ mygo-dsl 运行时：加载 .mgv、渲染为 MyGo ui、事件分发             │
│ core/    路由与匹配：输入 → 候选（内置应用 / 插件指令）→ 排序             │
│ index/   应用/文件索引、拼音、使用频次（MRU）、搜索结果缓存               │
│ store/   SQLite（WAL）：settings / apps / usage_count / device            │
│ vm/      LauncherVM / PluginListVM（指针直连宿主状态的 MVVM）             │
│                                                                           │
│ pluginruntime/  Composition root：wazero 宿主、权限分发、插件装配          │
│   ├ pluginsource/  Loader：登记/启停/崩溃退避监督                          │
│   ├ plugin/host/   wazero 运行时封装 + 宿主 API 分发                      │
│   │   ├ appapi/    应用管理 API                                           │
│   │   ├ dbapi/     数据库 API                                            │
│   │   ├ fsapi/     文件系统 API                                          │
│   │   ├ netapi/    网络 API（域名白名单随授权动态生效）                    │
│   │   ├ clipapi/   剪贴板 API                                            │
│   │   ├ stateapi/  状态 API                                              │
│   │   ├ windowapi/ 窗口 API                                              │
│   │   └ hostapi/   宿主控制 API                                          │
│   ├ plugin/permission/  授权决定 JSON 落盘                                │
│   └ remoteui/      状态树 → DSL Resolver                                 │
│                                                                           │
│ eventbus/   插件间/系统事件总线（死锁安全、多实例隔离）                     │
│ logx/       统一日志基础设施（slog 封装，按日切割）                         │
│ builtin/    内置插件注册表（wasm 形式，从 assets/ 加载）                    │
│ pluginregistry/  插件注册表（线程安全）                                    │
│ pluginmanager/   插件管理接口                                              │
└──────────────────────────────────────────────────────────────────────────┘
        ▲ wasm（逻辑 + 状态）。.mgv 模板由宿主渲染，插件不绘制任何像素
   ┌────┴──────┬────────────┬──────────────────────────────┐
   │ 插件 A     │ 插件 B      │ 内置插件（clipboard, settings…）│
   └───────────┴────────────┴──────────────────────────────┘
```

### 一次搜索的流程

1. `Alt+Space` → `shell.Show()` 显示已创建的面板（不重建），输入框获得焦点。
2. 每次输入变化 → `scheduleSearch` debounce 16ms → `core.Match` 同步在内存里匹配：
   - 应用索引（`index.Search`，DB 粗筛 + matchScore 精排）
   - 全部插件的指令表（`match.CmdTable`，正则预编译）
3. 命中结果按 匹配分 × 使用频次 排序后交给原生列表渲染。此路径**不进入任何 wasm**，保证延迟。
4. 用户选中插件指令 → `shell.openPlugin` → `pluginruntime` 懒加载实例 → 投递 `ot_on_enter`。
5. 插件通过 `results`（列表模式）或 `state_set`（DSL 模式）回应；面板隐藏时投递 `ot_on_exit`。

## 技术选型

| 项 | 选择 | 理由 / 备选 |
|---|---|---|
| GUI | MyGo 原生 UI（`ui` 包）+ `Panel` 窗口 | 官方 `docs/launchers.md` 已有启动器范式；零 cgo，内存低 |
| 界面描述 | mygo-dsl：Vue 风格 `.mgv` 模板 | 宿主与插件共用同一套声明式界面；模板无函数能力，天然适合沙箱 |
| WASM 运行时 | wazero（编译器模式） | 纯 Go、零依赖、可限内存、可按 context 终止 |
| 宿主/插件接口 | 核心 WASM + WASI preview1 + 自定义导入模块 `opentools` | wazero 暂不支持 Component Model，先用稳定的核心规范 |
| 数据存储 | SQLite（纯 Go 驱动 `modernc.org/sqlite`，零 cgo） | 宿主配置、应用索引、使用频次；WAL + busy_timeout + foreign_keys |
| 序列化 | JSON（控制面） | 各语言 SDK 实现成本最低 |
| 拼音 | `go-pinyin` | 宿主统一提供，避免每个插件各自打包拼音表 |
| 日志 | `logx`（slog 封装） | 统一日志基础设施，支持级别/格式/按日切割/保留天数 |

> **注意**：`shell/` 层当前承载了较多业务逻辑（Launcher 上帝对象），后续计划拆分为窗口管理、图标服务、搜索控制器、插件视图控制器等独立组件。

## 仓库结构

```
opentools/
├─ cmd/opentools/        主程序入口
├─ cmd/otp/              插件 CLI：init / dev / check / test / build / pack / sign / publish
├─ internal/
│  ├─ shell/             Launcher 主控制器（托盘、快捷键、窗口、搜索、图标、插件管理）
│  ├─ core/              路由与匹配引擎
│  ├─ index/             应用索引与搜索
│  ├─ store/             SQLite 数据持久化
│  ├─ vm/                ViewModel（LauncherVM, PluginListVM）
│  ├─ pluginruntime/     插件运行时（composition root）
│  ├─ pluginsource/      插件加载器（崩溃监督）
│  ├─ plugin/
│  │   ├─ host/          wazero 宿主 + API 分发（appapi, dbapi, fsapi, netapi...）
│  │   ├─ manifest/      插件清单解析与校验
│  │   ├─ match/         指令表匹配
│  │   └─ permission/    权限管理
│  ├─ builtin/           内置插件注册表（wasm 形式）
│  ├─ pluginregistry/    插件注册表（线程安全）
│  ├─ pluginmanager/     插件管理接口
│  ├─ eventbus/          事件总线
│  ├─ logx/              日志基础设施
│  └─ remoteui/          状态树 → DSL Resolver
├─ sdk/go/               Go 插件 SDK
├─ plugins/              插件源码（编译为 wasm 后放入 internal/builtin/assets/）
├─ scripts/              构建脚本（buildbuiltin 等）
├─ docs/                 设计与开发文档
├─ mygo.json             MyGo 应用配置
└─ .github/workflows/    CI：test、基准、打包、发布
```

## 构建、测试与发布

- 构建：`go tool mygo build`，产出 Windows 安装包和便携 zip。
- 内置插件构建：`go generate ./internal/builtin/assets/` 将 `plugins/` 编译为 wasm 并复制到 `assets/`。
- 测试：核心匹配器与插件宿主为纯 Go，可在无窗口环境单测；MyGo 视图可无窗口测试。
- 基准：CI 记录空闲内存、呼出延迟、插件冷启动时间，回归超过预算 20% 即失败。
- 发布：GitHub Releases + MyGo 自带签名自动更新。

## 关键设计决策

1. **内置插件 wasm 化**：内置插件与第三方插件统一走 Loader + Dispatcher 权限检查，沙箱边界一致。
2. **搜索热路径不进 wasm**：`Engine.Match` 纯内存匹配，保证呼出延迟 ≤50ms。
3. **图标文件缓存**：按 `{hash}_{size}.png` 存储到磁盘，避免每次启动都 COM 提取。
4. **EventBus 死锁安全**：handler 在锁外调用，支持 handler 内再订阅/取消订阅。
5. **崩溃监督**：`pluginsource.Loader` 有崩溃窗口统计（10 分钟 3 次）、指数退避、failed 终态。
6. **权限决定持久化**：授权落盘 `permissions.json`，`net.fetch` 域名白名单实时取自授权状态。
