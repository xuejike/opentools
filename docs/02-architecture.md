# 02 总体架构

## 进程与模块

单进程，插件作为 WASM 实例在进程内运行，无子进程、无 IPC 序列化开销。

```
┌─────────────────────────── openTools（单进程）───────────────────────────┐
│ shell/   MyGo 壳：托盘、全局快捷键、面板窗口、设置窗口、单实例            │
│ ui/      宿主自身界面（面板、设置，均为 .mgv 模板）+ 插件界面渲染          │
│   └ dsl/ mygo-dsl 运行时：加载 .mgv、渲染为 MyGo ui、事件分发             │
│ core/    路由与匹配：输入 → 候选（内置应用 / 插件指令）→ 排序             │
│ index/   应用/文件索引、拼音、使用频次（MRU）                            │
│ plugin/  插件管理：安装、校验、生命周期、权限                            │
│   ├ host/  wazero 运行时封装：实例池、内存/CPU 限额、调用调度             │
│   ├ api/   宿主函数实现（clipboard、fs、net、db、notify、window…）        │
│   └ pkg/   .otp 包解析、签名校验、市场索引                               │
│ store/   配置、每插件 SQLite 文件管理（带 HLC 与变更 outbox）             │
│ sync/    同步引擎：日志/快照/加密/调度；remote/{webdav,s3,git}          │
└──────────────────────────────────────────────────────────────────────────┘
        ▲ wasm（逻辑 + 状态）。.mgv 模板由宿主渲染，插件不绘制任何像素
   ┌────┴──────┬────────────┬──────────────────────────────┐
   │ 插件 A     │ 插件 B      │ 官方插件（clipboard-history …）│
   └───────────┴────────────┴──────────────────────────────┘
```

### 一次搜索的流程

1. `Alt+Space` → `shell` 显示已创建的面板（不重建），输入框获得焦点。
2. 每次输入变化 → `core` 同步在内存里匹配：应用索引 + 全部插件的指令表（正则预编译）。
3. 命中结果按 匹配分 × 使用频次 排序后交给原生列表渲染。此路径**不进入任何 wasm**，保证延迟。
4. 用户选中插件指令 → `plugin/host` 懒加载实例 → 投递 `ot_on_enter`。
5. 插件通过 `results`（列表模式）或 `state_set`（DSL 模式）回应；面板隐藏时投递 `ot_on_exit`。

## 技术选型

| 项 | 选择 | 理由 / 备选 |
|---|---|---|
| GUI | MyGo 原生 UI（`ui` 包）+ `Panel` 窗口 | 官方 `docs/launchers.md` 已有启动器范式；零 cgo，内存低 |
| 界面描述 | mygo-dsl：Vue 风格 `.mgv` 模板（开发中，设计见 `opentools/openspec/changes/extract-gui-dsl`） | 宿主与插件共用同一套声明式界面；模板无函数能力，天然适合沙箱；见 [05](05-plugin-ui.md) |
| WASM 运行时 | wazero（编译器模式） | 纯 Go、零依赖、可限内存、可按 context 终止；备选 wasmtime-go 需 cgo，否决 |
| 宿主/插件接口 | 核心 WASM + WASI preview1 + 自定义导入模块 `opentools` | wazero 暂不支持 Component Model，先用稳定的核心规范（[04](04-wasm-abi.md)） |
| 数据存储 | SQLite（纯 Go 驱动 `modernc.org/sqlite`，零 cgo） | 已决策。宿主配置、应用索引、使用频次、每插件私有库；M1 基准测内存，超预算则评估 MyGo 官方 SQLite 插件 |
| 序列化 | JSON（控制面）；高频路径后续可换 MessagePack | 各语言 SDK 实现成本最低 |
| 拼音 | `go-pinyin`（openDitto 已验证），宿主统一提供 `ot.text.pinyin` | 避免每个插件各自打包拼音表 |

> MyGo 目前版本为 v0.11，mygo-dsl 仍在开发，二者 API 都在演进。`shell/` 层只做薄封装，业务逻辑不依赖 MyGo 类型，便于跟进升级。

## 仓库结构

```
opentools/
├─ cmd/opentools/        主程序入口
├─ cmd/otp/              插件 CLI：init / dev / check / test / build / pack / sign / publish
├─ internal/
│  ├─ shell/  ui/  core/  index/  store/  sync/
│  └─ plugin/{host,api,pkg}
├─ sdk/{go,ts,rust}/     插件 SDK（MVVM 风格，见 14；ts = AssemblyScript 子集）
├─ sdk/spec/             语言无关的 ViewModel 规范与一致性套件（见 15）
├─ sdk/idl/              Host API 的机器可读描述 host.api.json（见 15）
├─ templates/            otp init 使用的项目模板（go、rust、as）
├─ plugins/              官方插件（clipboard-history、calc-pad、json-tool ……）
├─ examples/plugins/     示例插件（hello、translate、text-tool）
├─ docs/                 设计与开发文档
├─ mygo.json             MyGo 应用配置
└─ .github/workflows/    CI：test、基准、打包、发布
```

## 构建、测试与发布

- 构建：`go tool mygo build`，产出 Windows 安装包和便携 zip（沿用 openDitto 的流程）。
- 测试：核心匹配器与插件宿主为纯 Go，可在无窗口环境单测；MyGo 视图可无窗口测试（`ui.Tester`）。
- 基准：CI 记录空闲内存、呼出延迟、插件冷启动时间，回归超过预算 20% 即失败。
- 发布：GitHub Releases + MyGo 自带签名自动更新；官方插件随安装包附带，也可在市场更新。
- 插件相关的构建与校验工具见 [08 插件开发方案](08-plugin-development.md)。
