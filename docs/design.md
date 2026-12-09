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
| 独立数据库 `utools.db` | 每插件独立 SQLite 文件（KV + SQL） | M2 |
| 插件界面 | `.mgv` 声明式模板（mygo-dsl，Vue 风格），由宿主渲染 | M3 |
| 剪贴板历史 | **官方 wasm 插件**（后台常驻 + DSL 界面），移植 openDitto 逻辑，不内置在主程序 | M3 |
| 截图、取色、OCR | 内置插件，视平台能力 | M5 |
| 数据同步 | 导出/导入 + WebDAV（可选） | M5 |

## 3. 总体架构

单进程，插件作为 WASM 实例在进程内运行，无子进程、无 IPC 序列化开销。

```
┌──────────────────────────── openTools（单进程）────────────────────────────┐
│  shell/        MyGo 壳：托盘、全局快捷键、面板窗口、设置窗口、单实例        │
│  ui/           宿主自身界面（面板、设置，均为 .mgv 模板）+ 插件界面渲染       │
│    └ dsl/      mygo-dsl 运行时：加载 .mgv、渲染为 MyGo ui、事件分发          │
│  core/         路由与匹配：输入 → 候选（内置应用 / 插件指令）→ 排序          │
│  index/        应用/文件索引、拼音、使用频次（MRU）                         │
│  plugin/       插件管理：安装、校验、生命周期、权限                          │
│    ├ host/     wazero 运行时封装：实例池、内存/CPU 限额、调用调度            │
│    ├ api/      宿主函数实现（clipboard、fs、net、db、notify、window…）      │
│    └ pkg/      .otp 包解析、签名校验、市场索引                              │
│  store/        配置 + 每插件 KV（SQLite）                                    │
└────────────────────────────────────────────────────────────────────────────┘
        ▲ wasm（逻辑 + 状态）；.mgv 模板由宿主渲染，插件不绘制任何像素（wasip1 + opentools 导入模块）
   ┌────┴─────┬───────────┬───────────┐
   │ 插件 A    │ 插件 B     │ 内置 JS 运行时（QuickJS，M4）│
   └──────────┴───────────┴───────────┘
```

### 3.1 关键技术选型

| 项 | 选择 | 理由 / 备选 |
|---|---|---|
| GUI | MyGo 原生 UI（`ui` 包）+ `Panel` 窗口 | 官方 `docs/launchers.md` 已有启动器范式；零 cgo，内存低 |
| 界面描述 | mygo-dsl：Vue 风格 `.mgv` 模板（开发中，设计见 ``openspec/changes/extract-gui-dsl`） | 宿主与插件共用同一套声明式界面；模板无函数能力，天然适合沙箱；见 §4.5 |
| WASM 运行时 | wazero（编译器模式） | 纯 Go、零依赖、可限内存、可按 context 终止；备选 wasmtime-go 需 cgo，否决 |
| 宿主/插件接口 | 核心 WASM + WASI preview1 + 自定义导入模块 `opentools` | wazero 暂不支持 Component Model，先用稳定的核心规范 |
| 数据存储 | SQLite（纯 Go 驱动 `modernc.org/sqlite`，零 cgo） | 已决策。配置、每插件 KV、应用/文件索引、使用频次统一存储；M1 基准测内存，若超预算则评估 MyGo 官方 SQLite 插件 |
| 序列化 | JSON（控制面）；后续高频路径可换 MessagePack | 各语言 SDK 实现成本最低 |
| 拼音 | `go-pinyin`（openDitto 已验证） | |

> MyGo 目前版本为 v0.11，mygo-dsl 仍在开发，二者 API 都在演进。`shell/` 层只做薄封装，业务逻辑不依赖 MyGo 类型，便于跟进升级。

## 4. 插件模型

### 4.1 包结构（`.otp`，zip）

```
my-plugin.otp
├─ plugin.json      清单
├─ plugin.wasm      入口模块
├─ logo.png
├─ ui/*.mgv          界面模板（`ui: dsl` 时），及其引用的 icons/、images/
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
  "background": { "events": ["clipboard.change"] },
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
  "ui": { "mode": "dsl", "templates": ["ui/main.mgv"], "view": "main" }
}
```

`ui.mode` 取值：`none`（仅后台执行）、`list`（搜索结果列表）、`dsl`（`.mgv` 模板界面，见 §4.5）。`background.events` 声明需要常驻并订阅的宿主事件，见 §4.3。

### 4.3 生命周期

```
安装 → 解析 manifest，只常驻“指令表”进核心匹配器（不加载 wasm）
匹配命中 → 懒加载：编译缓存（wazero 磁盘缓存）→ 实例化 → on_enter
面板隐藏 → on_exit，实例进入冻结（不再被调度）
空闲 30 s → 关闭实例释放内存
```

只有被触发的插件才占用内存，未使用的插件成本只有一行指令表。

**后台插件**：manifest 声明了 `background.events` 的插件（如剪贴板历史监听 `clipboard.change`）不参与空闲卸载，实例常驻。宿主用事件驱动（mygo 的剪贴板监听、定时器），空闲时不调度、不占 CPU；安装时单独提示

### 4.4 WASM 接口（ABI v1）

插件导出（Go 用 `//go:wasmexport`，TinyGo / Rust / AssemblyScript 同理）：

| 导出 | 参数 | 作用 |
|---|---|---|
| `ot_alloc(size) → ptr` / `ot_free(ptr)` | | 宿主向插件内存写入数据 |
| `ot_on_enter(ptr, len)` | JSON：`{code, type, payload}` | 指令被触发 |
| `ot_on_search(ptr, len)` | JSON：`{query}` | 子输入框内容变化（`list` 模式） |
| `ot_on_event(ptr, len)` | JSON：`{kind, name, args, value}` | 视图动作（`kind:"action"`）、字段变更（`"change"`）、宿主事件（`"clipboard.change"` 等）、异步完成（`"done"`） |
| `ot_on_exit()` | | 面板隐藏 |

插件导入（模块名 `opentools`）：

| 导入 | 作用 |
|---|---|
| `call(method_ptr, method_len, args_ptr, args_len) → handle` | 通用宿主调用，参数/结果为 JSON；同步方法立即返回 |
| `result(handle, buf_ptr, buf_cap) → n` | 取回结果 |
| `state_set(ptr, len)` | 提交状态补丁（JSON，`dsl` 模式的 ViewModel 数据，见 §4.5） |
| `results(ptr, len)` | 提交搜索结果列表（`list` 模式） |
| `log(level, ptr, len)` | 日志，进入宿主日志文件 |

异步（网络、文件等）：宿主函数返回 `handle`，完成后通过 `ot_on_event` 投递 `{kind:"done", id:handle}`。插件不阻塞，宿主不为插件开线程。

选择“一个通用 `call` + JSON”而非为每个 API 定义导入函数：新增 API 不改 ABI，各语言 SDK 只需包装一个函数。

### 4.5 界面方案

界面描述统一使用 mygo-dsl 的 `.mgv` 模板（Vue 风格，设计见 `openspec/changes/extract-gui-dsl/design.md`）。插件只提供逻辑与状态，**不绘制任何像素**，渲染由宿主完成。

| 模式 | 实现 | 资源 | 阶段 |
|---|---|---|---|
| `list` | 插件通过 `results` 返回 `[{title, desc, icon, id}]`，宿主用原生虚拟列表渲染（不走 DSL，保证搜索路径最快） | 极低 | M2 |
| `dsl` | 插件包内带 `.mgv` 模板，宿主加载并渲染；状态由插件推送，用户操作回传给插件 | 低 | M3 |
| `web`（可选） | 系统 WebView 加载 `assets/` 页面，经宿主桥与 wasm 通信 | 高，默认关闭 | M5 |

#### dsl 模式的数据流（MVVM）

mygo-dsl 的 ViewModel 是 Go 结构体，靠反射绑定；wasm 插件没有 Go 结构体可供反射，所以宿主为每个插件视图提供一个**动态 ViewModel**（键值状态树），对应 mygo-dsl 设计里的 `Resolver` 接口（正式运行用 `ViewModelResolver`，预览用 `MockResolver`，这里新增 `PluginResolver`）：

```
插件 wasm ──state_set(补丁)──▶ 宿主状态树 ──▶ .mgv 模板（每帧渲染）
    ▲                                 │
    └── ot_on_event(action/change) ◀──┘  用户点击、输入、v-model 变更
```

| mygo-dsl 概念 | 插件侧对应 |
|---|---|
| 变量（字段） | 状态树中的键；插件用 `state_set` 写入，模板用 `{{ }}`、`:prop` 读取 |
| `v-model="query"` | 用户修改后宿主先更新本地状态树，再投递 `{kind:"change", name:"query", value}`（等价于 `On<字段>Changed`） |
| 动作 `@click="remove(i)"` | 投递 `{kind:"action", name:"remove", args:[i]}`，插件异步处理后再 `state_set` |
| 列表 `<list source="items">`、`v-for` | 状态树中的数组；大列表由 `ui.List` 虚拟化 |
| 函数（有返回值的方法） | **不支持由插件提供**。每帧同步跨 wasm 调用代价高且不确定；派生值（如预览文本）由插件算好写进状态。模板只能用内置 `t`、`len`、`range`、`icon` 与 `theme.*` |
| 自定义组件 | 插件不能注册 Go 组件。由宿主提供一组官方组件（如热键录制框 `<recorder>`），插件按标签使用 |
| 静态资源 `<icon src>` / `<image src>` | 路径相对模板，从 `.otp` 内的 `fs.FS` 读取；仅相对路径，不可越出包根，无网络（与 mygo-dsl 决策 11 一致） |
| 动态位图（如缩略图） | 状态树里放资源句柄，由宿主官方组件 `<thumbnail>` 读取插件通过 `ot.fs`/`ot.db` 存放的数据 |

要点：

- **安全性**：DSL 无赋值、无脚本、无函数定义，只能引用状态和触发命名动作；模板本身不能执行任何逻辑，插件不可信也无法借模板越权。
- **性能**：动作是异步事件，一次交互最多一次 wasm 调用；渲染帧不进入 wasm。状态补丁只传变化的键。
- **预览与调试**：`otp dev` 直接复用 mygo-dsl 的预览库，用 `--mock` 示例值看布局，改 `.mgv` 热更新；改 wasm 则热重载实例。
- **校验**：`otp check` 在打包前调用 `mygo-dsl check` 的宽松模式（不要求 ViewModel）；对照 `plugin.json` 里声明的状态键与动作名（`ui.state` / `ui.actions`，可选）做名字校验，拼写错误在打包期而不是运行期暴露。

#### 对 mygo-dsl 的需求（需与其设计对齐）

| 需求 | 现状 | 备注 |
|---|---|---|
| 动态 ViewModel（`Resolver` 对外可实现） | 设计里 `Resolver` 为内部接口 | 需作为公开扩展点；用于 `PluginResolver` |
| 加载自 `fs.FS`（含 zip 内文件） | 已支持 `fs.FS` | 直接用 `zip.Reader` 包装 |
| 变更回调通用化 | 现为 `On<字段>Changed` 方法 | 需要按字段名回调的通用钩子 |
| 官方组件由宿主注册 | 全局 `dsl.Register` | 宿主 `init()` 注册 `<recorder>`、`<thumbnail>`，插件模板可用；校验按注册表执行 |
| 禁用插件注册新组件 | 全局注册表 | 插件加载用 `WithoutGlobals()` + 宿主白名单组件 |

mygo-dsl 仍在开发，M3 开始前需确认以上扩展点；若进度不匹配，M3 先以插件 JSON 状态 + 宿主内置少量固定布局过渡（不影响 `list` 模式）。

宿主自身的界面（面板、设置页）也用 `.mgv` 编写，与 openDitto 的迁移方式一致。

## 5. 权限与安全

- 默认零权限：wasm 无文件、无网络、无时钟之外的任何系统能力。
- 剪贴板内容属于敏感数据：`clipboard.watch` 只在用户授权后生效；宿主不向未授权插件投递剪贴板事件，并跳过密码管理器标记为保密的内容（沿用 openDitto 的做法）。
- 能力白名单（manifest 声明，安装时用户确认，可随时在设置里撤销）：

| 权限 | 含义 |
|---|---|
| `clipboard.read` / `clipboard.write` | 读写剪贴板 |
| `clipboard.watch` | 订阅剪贴板变更（后台常驻，单独提示，需 `background.events`） |
| `shortcut` | 注册插件自己的全局快捷键（如呼出剪贴板历史） |
| `input.paste` | 向前台应用模拟粘贴（高危，单独提示） |
| `fs:<scope>` | 仅限用户选择的目录，通过 WASI 预打开挂载 |
| `net:<host>` | 仅允许访问列出的域名，宿主侧代发请求 |
| `shell` | 启动外部程序（高危，单独提示） |
| `notify` / `window` / `db` | 通知、窗口控制、私有 SQLite（`db` 默认授予） |

- 资源隔离：每实例独立线性内存上限（`WithMemoryLimitPages`）；单次调用超时（默认 3 s，`WithCloseOnContextDone`）超时即终止实例。
- 供应链：`.otp` 使用 ed25519 签名，市场索引含哈希；未签名包需用户显式允许。
- 数据隔离：每个插件独立的 SQLite 文件（按插件 ID 命名），插件之间不可见；卸载插件可选择同时删除数据。

## 6. 宿主 API（`ot.*`，首批）

| 命名空间 | 方法 |
|---|---|
| `ot.window` | `hide()` `show(view)` `setHeight(n)` `setSubInput(placeholder)` |
| `ot.state` | `set(patch)` `get(key)`（`dsl` 模式状态树，对应导入 `state_set`） |
| `ot.clipboard` | `readText()` `writeText(s)` `readFiles()` `readImage()`；事件 `clipboard.change`（含各格式摘要，按需再读全文/图片） |
| `ot.shortcut` | `register(accelerator, action)` `unregister(...)`，触发时投递动作事件 |
| `ot.text` | `pinyin(s)`（全拼 + 首字母，供插件做拼音搜索，避免各插件重复打包拼音表） |
| `ot.db` | KV：`get(k)` `put(k,v)` `del(k)` `list(prefix)`；SQL：`exec(sql, args)` `query(sql, args)` `tx(stmts)`（插件私有 SQLite） |
| `ot.fs` | `read(path)` `write(path,data)` `list(dir)`（受 scope 限制） |
| `ot.net` | `fetch({url, method, headers, body})` |
| `ot.system` | `open(path\|url)` `notify(title, body)` `paste(text)`（需 `input.paste`） |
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
├─ plugins/              官方插件（clipboard-history ……），随发布包附带安装包
├─ examples/plugins/     示例插件（hello、translate、text-tool）
├─ docs/                 设计与开发文档
├─ mygo.json             MyGo 应用配置
└─ .github/workflows/    CI：test、基准、打包、发布
```

## 8. 构建、测试与发布

- 构建：`go tool mygo build`，产出 Windows 安装包和便携 zip（沿用 openDitto 的流程）。
- 测试：核心匹配器与插件宿主为纯 Go，可在无窗口环境单测；MyGo 视图可无窗口测试。
- 基准：CI 记录空闲内存、呼出延迟、插件冷启动时间，回归超过预算 20% 即失败。
- `otp dev`：监听插件目录，热重载 wasm；`.mgv` 变更通过 mygo-dsl 预览库热更新。
- `otp check`：校验 manifest、模板（宽松模式）、权限声明与状态键/动作名。
- 发布：GitHub Releases + MyGo 自带签名自动更新。

## 9. 路线图

| 里程碑 | 内容 | 验收 |
|---|---|---|
| M0 规划 | 本文档、仓库、协议、CI 骨架 | 文档评审通过 |
| M1 启动器 | 托盘、全局快捷键、面板、应用索引、拼音搜索 | 达到资源预算；可替代基础启动器 |
| M2 插件内核 | wazero 宿主、manifest、ABI v1、`list` 模式、KV、Go SDK、`otp` CLI | 示例插件运行；空闲卸载生效 |
| M3 DSL 界面与剪贴板插件 | `dsl` 模式（对接 mygo-dsl）、后台插件与事件、`ot.clipboard` / `ot.shortcut` / `ot.text`、权限 UI、官方 `clipboard-history` 插件（移植 openDitto 的采集、拼音搜索、标签、忽略规则） | 剪贴板历史作为插件完整可用，且不改主程序；后台插件内存 ≤ 32 MB |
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
| mygo-dsl 仍在开发，扩展点（动态 ViewModel、通用变更钩子）可能不匹配 | M3 前对齐 §4.5 的需求表；必要时由 openTools 贡献到 mygo-dsl；过渡方案见 §4.5 |
| 后台常驻插件吃内存、读取敏感内容 | 单独授权与提示；内存上限与超限终止；保密内容不投递；事件驱动无轮询 |
| wasm 内处理图片/大文本剪贴板内存压力 | 事件只带摘要，正文按需读取；大对象存文件由宿主管理，插件只拿路径句柄 |
| 无 Component Model | ABI 版本号 `apiVersion`；待 wazero 支持后迁移，保留向后兼容层 |

## 11. 已确认的决策

1. 默认全局快捷键 `Alt+Space`，用户可改；注册失败时提示。
2. 数据层使用 SQLite。
3. 剪贴板功能由**插件**提供（官方 `clipboard-history` wasm 插件，M3），不内置在主程序；宿主只提供 `ot.clipboard`、`clipboard.change` 事件、`ot.shortcut`、`ot.text.pinyin` 等通用能力和后台插件机制。openDitto 的逻辑移植到插件中，不再要求把其 `internal` 包抽成公共包。
4. 插件市场使用 Git 索引仓库（索引文件 + 包哈希 + 签名，通过 PR 收录）。
5. 项目协议：MIT（未提出异议，沿用）。
6. 插件界面使用 mygo-dsl 的 `.mgv` 模板（Vue 风格），插件负责状态与逻辑，宿主负责渲染；列表搜索结果走原生 `list` 模式。
