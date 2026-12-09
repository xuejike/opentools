# openTools 总体设计方案

> 状态：草案 v0.1　　目标平台：Windows 优先，随后 macOS / Linux

## 1. 定位与目标

openTools 是 [uTools](https://u.tools) 的开源、纯 Go 实现：全局快捷键呼出输入框，输入关键字即可启动应用、调用插件、处理剪贴板内容。

| 目标 | 说明 |
|---|---|
| 纯 Go、零 cgo、单文件 | 基于 [MyGo](https://github.com/egoist/mygo) 原生 UI（GPU 渲染，无 WebView、无 Electron） |
| 低资源占用 | 见下方资源预算，作为验收指标写入 CI 基准测试 |
| 插件基于 WASM | 使用 [wazero](https://wazero.io)（纯 Go 运行时），沙箱隔离，多语言开发 |
| 开源 | MIT 协议，插件包格式与 API 公开 |

### 非目标

- 不兼容 uTools 现有插件（它们依赖 Electron/Node）。后续可提供 JS 垫片降低迁移成本（见 §9）。
- 不做账号体系、云同步服务（后续可选，数据层预留导出接口）。
- 首版不内置 WebView 插件界面（可选能力，默认关闭）。

### 资源预算（验收指标）

| 指标 | 目标 |
|---|---|
| 常驻空闲内存（无插件加载） | ≤ 40 MB |
| 常驻空闲 CPU | ≈ 0%（无轮询，事件驱动） |
| 快捷键到面板可见 | ≤ 50 ms（面板创建后隐藏复用，不销毁） |
| 冷启动到可用 | ≤ 300 ms |
| 主程序体积 | ≤ 25 MB |
| 单插件默认内存上限 | 64 MB（可在 manifest 申请，上限 256 MB） |
| 插件空闲卸载 | 面板隐藏 30 秒后释放实例 |

## 2. uTools 功能映射

| uTools 能力 | openTools 对应 | 阶段 |
|---|---|---|
| 超级面板（输入框 + 结果列表） | MyGo `Panel` 窗口 + 原生列表 | M1 |
| 应用启动搜索（含拼音） | 应用索引 + 拼音匹配 | M1 |
| 插件功能指令：关键字 | `cmds` 类型 `keyword` | M2 |
| 指令：正则 / 任意文本 / 图片 / 文件 / 窗口 | `regex` / `over` / `img` / `files` / `window` | M2 / M4 |
| 插件市场 | GitHub 索引仓库 + 签名包 | M4 |
| 内置 API（`utools.*`） | 宿主函数（`ot.*`），见 §6 | M2 |
| 独立数据库 `utools.db` | 每插件命名空间 KV | M2 |
| 剪贴板历史 | 内置原生模块（Go 实现，非 wasm），复用 openDitto 的采集/搜索/拼音逻辑，历史存 SQLite | M3 |
| 截图、取色、OCR | 内置插件，视平台能力 | M5 |
| 数据同步 | 导出/导入 + WebDAV（可选） | M5 |

## 3. 总体架构

单进程，插件作为 WASM 实例在进程内运行，无子进程、无 IPC 序列化开销。

```
┌──────────────────────────── openTools（单进程）────────────────────────────┐
│  shell/        MyGo 壳：托盘、全局快捷键、面板窗口、设置窗口、单实例        │
│  ui/           面板视图、结果列表、声明式视图渲染器（MyGo ui）              │
│  core/         路由与匹配：输入 → 候选（内置应用 / 插件指令）→ 排序          │
│  index/        应用/文件索引、拼音、使用频次（MRU）                         │
│  plugin/       插件管理：安装、校验、生命周期、权限                          │
│    ├ host/     wazero 运行时封装：实例池、内存/CPU 限额、调用调度            │
│    ├ api/      宿主函数实现（fs、net、db、notify、window…）       │
│    └ pkg/      .otp 包解析、签名校验、市场索引                              │
│  store/        配置 + 每插件 KV（SQLite）                                    │
└────────────────────────────────────────────────────────────────────────────┘
        ▲ wasm（wasip1 + opentools 导入模块）
   ┌────┴─────┬───────────┬───────────┐
   │ 插件 A    │ 插件 B     │ 内置 JS 运行时（QuickJS，M4）│
   └──────────┴───────────┴───────────┘
```

### 3.1 关键技术选型

| 项 | 选择 | 理由 / 备选 |
|---|---|---|
| GUI | MyGo 原生 UI（`ui` 包）+ `Panel` 窗口 | 官方 `docs/launchers.md` 已有启动器范式；零 cgo，内存低 |
| WASM 运行时 | wazero（编译器模式） | 纯 Go、零依赖、可限内存、可按 context 终止；备选 wasmtime-go 需 cgo，否决 |
| 宿主/插件接口 | 核心 WASM + WASI preview1 + 自定义导入模块 `opentools` | wazero 暂不支持 Component Model，先用稳定的核心规范 |
| 数据存储 | SQLite（纯 Go 驱动 `modernc.org/sqlite`，零 cgo） | 已决策。配置、每插件 KV、应用/文件索引、使用频次统一存储；M1 基准测内存，若超预算则评估 MyGo 官方 SQLite 插件 |
| 序列化 | JSON（控制面）；后续高频路径可换 MessagePack | 各语言 SDK 实现成本最低 |
| 拼音 | `go-pinyin`（openDitto 已验证） | |

> MyGo 目前版本为 v0.11，API 仍在演进。`shell/` 层只做薄封装，业务逻辑不依赖 MyGo 类型，便于跟进升级。

## 4. 插件模型

### 4.1 包结构（`.otp`，zip）

```
my-plugin.otp
├─ plugin.json      清单
├─ plugin.wasm      入口模块
├─ logo.png
└─ assets/...       可选资源，只读挂载到 wasm 的 /assets
```

### 4.2 `plugin.json`

```json
{
  "id": "dev.example.hello",
  "name": "你好",
  "version": "0.1.0",
  "apiVersion": 1,
  "main": "plugin.wasm",
  "logo": "logo.png",
  "memoryMB": 32,
  "permissions": ["db", "net:api.example.com"],
  "features": [
    {
      "code": "hello",
      "explain": "打招呼",
      "cmds": [
        "hello",
        { "type": "regex", "label": "转换数字", "match": "/^\\d+$/" },
        { "type": "files", "label": "处理文件", "extensions": ["png", "jpg"] }
      ]
    }
  ],
  "ui": "list"
}
```

`ui` 取值：`none`（仅后台执行）、`list`（搜索结果列表）、`view`（声明式视图）。

### 4.3 生命周期

```
安装 → 解析 manifest，只常驻“指令表”进核心匹配器（不加载 wasm）
匹配命中 → 懒加载：编译缓存（wazero 磁盘缓存）→ 实例化 → on_enter
面板隐藏 → on_exit，实例进入冻结（不再被调度）
空闲 30 s → 关闭实例释放内存
```

只有被触发的插件才占用内存，未使用的插件成本只有一行指令表。

### 4.4 WASM 接口（ABI v1）

插件导出（Go 用 `//go:wasmexport`，TinyGo / Rust / AssemblyScript 同理）：

| 导出 | 参数 | 作用 |
|---|---|---|
| `ot_alloc(size) → ptr` / `ot_free(ptr)` | | 宿主向插件内存写入数据 |
| `ot_on_enter(ptr, len)` | JSON：`{code, type, payload}` | 指令被触发 |
| `ot_on_search(ptr, len)` | JSON：`{query}` | 子输入框内容变化（`list` 模式） |
| `ot_on_event(ptr, len)` | JSON：`{id, kind, value}` | 视图事件（点击、输入、选择） |
| `ot_on_exit()` | | 面板隐藏 |

插件导入（模块名 `opentools`）：

| 导入 | 作用 |
|---|---|
| `call(method_ptr, method_len, args_ptr, args_len) → handle` | 通用宿主调用，参数/结果为 JSON；同步方法立即返回 |
| `result(handle, buf_ptr, buf_cap) → n` | 取回结果 |
| `render(ptr, len)` | 提交一棵视图树（`view` 模式）或结果列表（`list` 模式） |
| `log(level, ptr, len)` | 日志，进入宿主日志文件 |

异步（网络、文件等）：宿主函数返回 `handle`，完成后通过 `ot_on_event` 投递 `{kind:"done", id:handle}`。插件不阻塞，宿主不为插件开线程。

选择“一个通用 `call` + JSON”而非为每个 API 定义导入函数：新增 API 不改 ABI，各语言 SDK 只需包装一个函数。

### 4.5 界面方案

| 模式 | 实现 | 资源 | 阶段 |
|---|---|---|---|
| `list` | 插件返回 `[{title, desc, icon, id}]`，宿主用原生虚拟列表渲染 | 极低 | M2 |
| `view` | 插件返回声明式视图树（JSON），宿主映射到 MyGo `ui` 组件 | 低 | M3 |
| `web`（可选） | 宿主用系统 WebView 加载 `assets/` 页面，通过宿主桥与 wasm 通信 | 高，默认关闭 | M5 |

`view` 组件集：`Column` `Row` `Text` `Markdown` `Image` `Button` `Input` `TextArea` `Select` `Switch` `List` `Table` `Progress` `Spacer`。每个节点带稳定 `id`，事件按 `id` 回传；宿主以 `id` 做差异更新，避免整树重建。

## 5. 权限与安全

- 默认零权限：wasm 无文件、无网络、无时钟之外的任何系统能力。
- 能力白名单（manifest 声明，安装时用户确认，可随时在设置里撤销）：

| 权限 | 含义 |
|---|---|
| `clipboard.read` / `clipboard.write` | 读写剪贴板（M3 随剪贴板功能提供） |
| `fs:<scope>` | 仅限用户选择的目录，通过 WASI 预打开挂载 |
| `net:<host>` | 仅允许访问列出的域名，宿主侧代发请求 |
| `shell` | 启动外部程序（高危，单独提示） |
| `notify` / `window` / `db` | 通知、窗口控制、私有 KV（`db` 默认授予） |

- 资源隔离：每实例独立线性内存上限（`WithMemoryLimitPages`）；单次调用超时（默认 3 s，`WithCloseOnContextDone`）超时即终止实例。
- 供应链：`.otp` 使用 ed25519 签名，市场索引含哈希；未签名包需用户显式允许。
- 数据隔离：KV 按插件 ID 分桶，插件之间不可见。

## 6. 宿主 API（`ot.*`，首批）

| 命名空间 | 方法 |
|---|---|
| `ot.window` | `hide()` `setHeight(n)` `setSubInput(placeholder)` |
| `ot.clipboard` | `readText()` `writeText(s)` `readFiles()` `readImage()` |
| `ot.db` | `get(k)` `put(k,v)` `del(k)` `list(prefix)` |
| `ot.fs` | `read(path)` `write(path,data)` `list(dir)`（受 scope 限制） |
| `ot.net` | `fetch({url, method, headers, body})` |
| `ot.system` | `open(path\|url)` `notify(title, body)` `paste(text)` |
| `ot.app` | `version()` `locale()` `theme()` |

SDK 以 `sdk/go`、`sdk/rust`、`sdk/ts`（AssemblyScript）形式提供，对 `call` 做类型化封装。

## 7. 仓库结构

```
opentools/
├─ cmd/opentools/        主程序入口
├─ cmd/otp/              插件 CLI：init / build / pack / sign / dev
├─ internal/
│  ├─ shell/  ui/  core/  index/  store/
│  └─ plugin/{host,api,pkg}
├─ sdk/{go,rust,ts}/     插件 SDK
├─ examples/plugins/     示例插件（hello、translate、text-tool）
├─ docs/                 设计与开发文档
├─ mygo.json             MyGo 应用配置
└─ .github/workflows/    CI：test、基准、打包、发布
```

## 8. 构建、测试与发布

- 构建：`go tool mygo build`，产出 Windows 安装包和便携 zip（沿用 openDitto 的流程）。
- 测试：核心匹配器与插件宿主为纯 Go，可在无窗口环境单测；MyGo 视图可无窗口测试。
- 基准：CI 记录空闲内存、呼出延迟、插件冷启动时间，回归超过预算 20% 即失败。
- `otp dev`：监听插件目录，热重载 wasm，便于调试。
- 发布：GitHub Releases + MyGo 自带签名自动更新。

## 9. 路线图

| 里程碑 | 内容 | 验收 |
|---|---|---|
| M0 规划 | 本文档、仓库、协议、CI 骨架 | 文档评审通过 |
| M1 启动器 | 托盘、全局快捷键、面板、应用索引、拼音搜索 | 达到资源预算；可替代基础启动器 |
| M2 插件内核 | wazero 宿主、manifest、ABI v1、`list` 模式、KV、Go SDK、`otp` CLI | 示例插件运行；空闲卸载生效 |
| M3 视图与内置插件 | 声明式 `view`、剪贴板历史（内置原生模块）、`ot.clipboard` 与权限 UI | 复杂交互插件可用 |
| M4 生态 | 插件市场、签名、Rust/TS SDK、内置 QuickJS 运行时 + `utools` 兼容垫片 | 第三方可发布插件 |
| M5 扩展 | macOS / Linux、可选 WebView 模式、截图/OCR、WebDAV 同步 | 三平台发布 |

## 10. 风险与对策

| 风险 | 对策 |
|---|---|
| MyGo 版本较新，API 可能变动 | `shell/` 薄封装；锁定版本；及时反馈上游 |
| Go 编译的 wasm 体积大（数 MB）、启动慢 | 推荐 TinyGo / Rust；wazero 编译缓存；SDK 默认模板用 TinyGo |
| wasm 内无线程，长任务卡顿 | 异步宿主调用；单次调用超时；后台任务由宿主调度 |
| JS 开发者门槛 | M4 提供 QuickJS-in-wasm 运行时，JS 插件无需自行编译 wasm |
| 全局快捷键与其他启动器冲突 | 默认 `Alt+Space` 可改；注册失败给出提示（MyGo 文档已有范式） |
| 无 Component Model | ABI 版本号 `apiVersion`；待 wazero 支持后迁移，保留向后兼容层 |

## 11. 已确认的决策

1. 默认全局快捷键 `Alt+Space`，用户可改；注册失败时提示。
2. 数据层使用 SQLite。
3. 做剪贴板功能（M3）：作为内置原生模块，复用 openDitto 核心（采集、拼音搜索、标签、忽略规则）；需先把 openDitto 的 `internal/core`、`internal/storage` 抽成可导入的公共包。插件侧同步提供 `ot.clipboard` 与对应权限。
4. 插件市场使用 Git 索引仓库（索引文件 + 包哈希 + 签名，通过 PR 收录）。
5. 项目协议：MIT（未提出异议，沿用）。