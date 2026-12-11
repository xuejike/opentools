# 11 本地开发、测试与验证方案（dev 模式）

目标：插件作者**不打包、不安装、不发布**就能完成「写 → 跑 → 触发 → 看状态 → 测试 → 验证」的完整闭环，并且每一步都有工具，不靠手工点击。本文定义宿主的 dev 模式、`otp` 的相关命令、开发者控制台和场景测试。与 [08 插件开发方案](08-plugin-development.md) 配套，08 讲怎么写插件，本文讲怎么调、怎么测、怎么验。

## 1. 开发闭环

```
otp init ─▶ otp dev ─▶ 编辑代码/模板 ─▶ 自动构建并热重载
                │                              │
                │            开发者控制台 / otp emit 模拟触发
                │                              │
                ▼                              ▼
        看日志、状态树、权限、资源 ◀── 录制会话 ─▶ 场景测试（回放）
                                                │
              otp test ─▶ otp verify ─▶ otp pack ─▶ otp install（本地侧载）─▶ otp publish
```

| 阶段 | 工具 | 是否需要打包/安装 |
|---|---|---|
| 编写与试跑 | `otp dev` | 否，直接加载目录 |
| 模拟各种触发 | 开发者控制台、`otp emit` | 否 |
| 自动化测试 | `otp test`、场景文件 | 否 |
| 发布前验证 | `otp verify` | 在临时环境里安装 |
| 最终人工验收 | `otp install ./x.otp` | 是，侧载到真实宿主 |

## 2. dev 模式的运行方式

> 后端：`otp dev` 默认以 **native** 后端运行插件（可断点调试），`--wasm` 切换为真实 wasm，详见 [12](12-local-dev-workflow.md)。

### 2.1 运行形态

| 形态 | 命令 | 适用 |
|---|---|---|
| **附着**（默认，宿主已在运行） | `otp dev` | 在真实环境下试：真实快捷键、真实前台应用、真实剪贴板 |
| **独立实例**（宿主未运行或要隔离） | `otp dev --standalone` | 启动一个独立 dev 宿主，独立数据目录与单实例锁，不影响已安装的宿主；默认快捷键 `Alt+Shift+Space`，避免冲突 |
| **无界面（headless）** | `otp dev --headless`、`otp test` | CI、自动化；不创建窗口，界面用 `ui.Tester` 做无窗口渲染 |

附着通过本机 IPC（Windows 命名管道，仅当前用户可访问）与运行中的宿主通信；宿主只在“设置 → 开发者模式”开启后才接受 dev 连接。

### 2.2 dev 插件的特殊待遇

- 直接加载目录，不需要 `.otp`；在搜索结果和插件列表里带 **DEV** 徽标，窗口标题栏显示“开发中”，避免误当作已发布插件。
- 权限：默认**自动授予**清单声明的权限，但会弹出一次性提示列出它们；可在控制台里逐项关闭，测试被拒绝的行为（见 §4.3）。未声明的权限一律拒绝，并在日志里明确提示“缺少权限 xxx，请在 plugin.json 声明”。
- 数据：使用独立目录 `dev/<插件ID>/`（SQLite、私有文件），不污染已安装的同名插件；`otp dev --reset-data` 一键清空，`--keep-data` 保留。
- 超时与限额：沿用真实限额，防止“开发时正常、发布后超限”；可用 `--mem 16`、`--timeout 500ms` 收紧来压测。
- 编译：不做签名校验；wasm 保留 name 段，trap 时给出函数名栈。

### 2.3 热重载规则

| 变更 | 行为 | 状态保留 |
|---|---|---|
| 源码（`.go/.rs`） | `otp dev` 调用 `otp.toml` 中的构建命令；成功后宿主重新实例化 wasm | 保留当前视图、状态树、最近一次 `enter` 的上下文，重放一次 `enter` 让插件重建内存状态 |
| `.mgv` 模板、`icons/`、`images/` | 预览库热更新，不重建 wasm | 完全保留 |
| `plugin.json` | 重新解析指令表、权限、模板列表 | 新增权限时提示；删除的权限立即收回 |
| `ui/mock.json`、`otp.dev.json` | 重新加载假数据与桩 | 保留 |
| 构建失败 | 保留上一次可用的 wasm，终端和宿主内显示错误条（文件:行:列） | 保留 |

热重载默认“重放 enter”，可用 `--no-replay` 关闭。重载耗时（构建、编译、实例化）显示在控制台，目标：TinyGo 小项目 < 2 s。

## 3. 开发者控制台

内置控制台插件（`com.opentools.devconsole`，位于 `plugins/dev/`）在 dev 模式下提供独立窗口（由 `.mgv` 编写，仅开发者模式开启时登记加载）。每个 dev 插件一个标签页，面板如下：

| 面板 | 内容 | 用途 |
|---|---|---|
| **时间线** | 每次 ABI 调用与事件按时间排列：事件类型、方法名、参数/结果摘要、耗时、返回码；可过滤、可搜索、可展开 JSON | 看清“发生了什么”“谁慢了” |
| **状态树**（`dsl`） | 当前状态树的实时视图；可直接**编辑某个值**，等价于用户修改 `v-model`，会投递 `change` 事件；可展开列表项；高亮最近一次补丁变化的键 | 验证模板绑定、复现边界状态 |
| **模拟器** | 触发表单，见 §4 | 不用真去复制、选文件、切应用就能触发 |
| **权限** | 声明的权限逐项开关；列出实际调用过的方法与对应权限；声明未使用/使用未声明会标红 | 测试拒绝路径、精简权限 |
| **资源** | 线性内存当前/峰值（对照上限）、调用次数、最长/P95 调用耗时、SQLite 文件大小、后台插件的事件吞吐 | 对照资源预算 |
| **数据库** | 只读浏览该插件的 SQLite：表、行、执行只读 SQL | 看写入是否符合预期 |
| **日志** | `ot.Log` 输出，按级别过滤；trap/超时/限额违规的明确说明 | 排错 |
| **录制** | 开始/停止录制会话，导出为场景文件（§5.3） | 把手工测试固化为自动测试 |

控制台只在 dev 模式出现，发布版宿主不含这些入口（但调试日志文件仍在，供用户排查）。

## 4. 模拟触发与故障注入

### 4.1 触发模拟器（控制台与 `otp emit`）

不需要真的去操作系统，就能触发插件的全部入口：

| 触发 | 控制台表单 | CLI |
|---|---|---|
| 输入关键字命中指令 | 选择功能与指令，输入文本 | `otp emit enter --code hello --text "北京"` |
| 文本类指令（`regex`/`over`） | 文本框 | `otp emit enter --code convert --text 12345` |
| `files` 指令 | 选择/拖入文件，或填路径 | `otp emit enter --code resize --files a.png b.png` |
| `img` 指令 | 选择图片文件 | `otp emit enter --code ocr --img shot.png` |
| `window` 指令 | 填进程名与标题 | `otp emit enter --code ctx --app chrome.exe --title "GitHub"` |
| 子输入框变化 | 输入框 | `otp emit search "bei"` |
| 动作 / 字段变更 | 选择动作名、填参数 | `otp emit action remove 0`、`otp emit change query "abc"` |
| 剪贴板变化 | 组合文本/HTML/图片/文件、来源应用、是否保密 | `otp emit clipboard --text "hello" --source chrome.exe --concealed` |
| 快捷键、定时器 | 选择已注册的名字，立即触发 | `otp emit shortcut main`、`otp emit timer sync` |
| 面板显示/隐藏、语言/主题切换 | 按钮 | `otp emit window shown`、`otp emit locale en`、`otp emit theme dark` |

`otp emit` 连接正在运行的 dev 宿主；也可用于脚本和测试。所有触发都标注“模拟”，插件收到的事件与真实触发完全一致。

### 4.2 假宿主能力（可重复、可离线）

`otp.dev.json` 配置：哪些宿主 API 用**真实实现**，哪些用**桩**。默认全部真实；需要稳定可重复或离线时切到桩。

```json
{
  "fake": {
    "net": {
      "stubs": [
        { "match": "https://wttr.in/*", "status": 200, "bodyFile": "testdata/beijing.json", "delayMs": 120 },
        { "match": "https://api.example.com/*", "error": "timeout" }
      ]
    },
    "clipboard": { "text": "初始剪贴板内容" },
    "foreground": { "app": "chrome.exe", "title": "GitHub" },
    "clock": { "now": "2027-01-10T09:00:00+08:00", "frozen": true },
    "locale": "zh-CN",
    "theme": "light"
  }
}
```

- 控制台“权限/能力”页可随时在真实与桩之间切换。
- `net` 桩可指定延迟、错误、分块响应；未匹配的请求默认拒绝并日志提示（避免测试时悄悄访问外网）。
- 固定时钟让“最近 N 天”之类的逻辑可重复测试。
- 桩数据放在 `testdata/`，随项目提交。

### 4.3 故障注入

用于验证插件在异常下的行为，控制台一键切换，`otp.dev.json` 的 `chaos` 或场景步骤里也可设置：

| 注入 | 验证什么 |
|---|---|
| 某权限被拒绝（`permission_denied`） | 插件是否降级、是否给用户明确提示 |
| 某宿主方法返回 `unsupported` | 能力探测与降级路径 |
| `net` 超时、5xx、断网 | 错误提示、重试、不卡死 |
| 数据库写满、写入失败 | 事务回滚、容量清理 |
| 人为变慢（给某方法加延迟，或在处理函数里 `sleep`） | 3 s 超时被终止后，下次触发能否恢复 |
| 收紧内存上限（`--mem 8`） | 大数据路径是否会 trap，能否改为落盘 |
| 事件风暴（每秒上千次 `clipboard.change`） | 后台插件的吞吐与内存是否稳定 |
| 实例被终止后重启 | 状态重建、重复事件幂等 |

## 5. 测试方案

### 5.1 四层测试（与 08 一致，补充实现细节）

| 层级 | 运行方式 | 环境 | 速度 |
|---|---|---|---|
| 单元 | 原生 `go test` / `cargo test` | 无 wasm、无宿主 | 毫秒 |
| 处理器 | 原生测试 + SDK 的 `ottest` 假宿主 | 无 wasm | 毫秒 |
| 集成（场景） | `otp test`（默认）运行 `tests/*.scenario.json` | 真实 `plugin.wasm` + wazero + headless 宿主夹具（内存 SQLite、桩网络、固定时钟） | 百毫秒级 |
| 端到端 | `otp dev` + 控制台，或 `otp emit` 脚本 | 真实宿主窗口 | 秒级，人工为主 |

`otp test` 默认依次跑：原生单元与处理器测试 → 场景测试；`otp test --unit` / `--scenario` 只跑一类。

### 5.2 `ottest` 假宿主（处理器层）

```go
func TestEnterAndSearch(t *testing.T) {
	h := ottest.New(t, ottest.WithManifest("plugin.json"))
	h.Net.Stub("https://wttr.in/*", ottest.File("testdata/beijing.json"))
	h.Clock.Freeze("2027-01-10T09:00:00+08:00")

	h.Enter("weather", ottest.Text("北京"))
	h.Search("北京")

	h.Results().AssertTitles(t, "北京 18°C")
	h.Perm.Deny("net:wttr.in")                // 注入权限拒绝
	h.Search("上海")
	h.Results().AssertFirstContains(t, "无法联网")
}
```

提供的断言与能力：`Results()`、`State()`（取状态树快照并断言键值、列表长度）、`Calls()`（断言对 `ot.*` 的调用序列与参数）、`DB()`（内存 SQLite，可直接查询）、`Clipboard`/`Net`/`Clock`/`Perm`/`Foreground` 的桩与注入。**与真实宿主共用同一份参数校验与权限检查**，避免“测试通过、真机失败”。

### 5.3 场景测试（集成层）

场景文件是 JSON，描述：初始环境 → 一系列触发步骤 → 每步后的期望。由 `otp test` 在 headless 宿主里用真实 wasm 回放。

`tests/search-beijing.scenario.json`：

```json
{
  "name": "搜索北京并复制",
  "env": {
    "fake": { "net": { "stubs": [{ "match": "https://wttr.in/*", "bodyFile": "testdata/beijing.json" }] },
              "clock": { "now": "2027-01-10T09:00:00+08:00", "frozen": true } },
    "permissions": ["net:wttr.in"]
  },
  "steps": [
    { "emit": "enter", "code": "weather", "text": "tq" },
    { "emit": "search", "query": "北京",
      "expect": { "results": [{ "title": "北京", "descContains": "18" }], "maxLatencyMs": 50 } },
    { "emit": "action", "name": "select", "args": ["0"],
      "expect": { "calls": [{ "method": "clipboard.writeText", "argsContain": "北京" }] } }
  ],
  "budget": { "peakMemoryMB": 16, "maxCallMs": 100 }
}
```

- `expect` 可断言：`results`、`state`（键路径与值、列表长度）、`calls`（宿主方法调用及参数）、`db`（只读 SQL 与期望行）、`log`、`error`（是否出现 trap/超时）、`maxLatencyMs`。
- `budget`：场景结束时检查内存峰值、最长调用，防止性能回退。
- **快照断言**：`"expect": {"state": "@snapshot"}` 首次运行写入 `tests/__snapshots__/`，之后对比差异；`otp test --update-snapshots` 更新。适合大状态树和列表。
- **录制生成**：控制台点“录制”，之后的手工触发与宿主返回被记录；停止后导出为场景文件，期望值取当时的实际结果，作者审阅后保留。把一次手工测试变成可重复的回归测试。
- 故障注入作为步骤使用：`{ "inject": { "net": "timeout" } }`，随后断言降级行为。
- 后台插件的场景可发送事件序列（如 1000 次 `clipboard.change`）并断言峰值内存与 DB 内容。

### 5.4 界面测试

| 手段 | 说明 |
|---|---|
| 预览 | `otp dev` 内置预览库，`ui/mock.json` 提供示例状态；可切换亮暗主题、窗口尺寸、中英文 |
| 无窗口渲染 | headless 下用 mygo `ui.Tester` 渲染 `.mgv`，场景里可断言“某文本可见”“某按钮存在并可点击” |
| 多状态覆盖 | `mock.json` 支持命名多套状态（空、少量、超长文本、大列表、错误态），一键切换 |

## 6. 发布前验证：`otp verify`

一条命令跑完发布前所有检查，输出报告（终端 + `verify-report.md`），CI 里用它做门禁。

| 步骤 | 内容 | 失败条件 |
|---|---|---|
| 1. `check` | 清单、指令、模板、权限对照（08 §7） | 任一错误 |
| 2. `test` | 单元 + 处理器 + 场景 | 任一失败 |
| 3. 构建 release | `otp build --release`，记录体积 | 超体积上限 |
| 4. 权限审计 | 场景运行中实际调用的方法 vs 声明权限 | 使用未声明；声明未使用给警告 |
| 5. 性能与资源 | 冷启动（编译+实例化+首个 `enter`）、各处理函数 P50/P95、内存峰值、后台事件吞吐 | 超出 [01 资源预算](01-overview.md) 或场景 `budget` |
| 6. 干净安装 | 在临时 profile 中安装 `.otp`（含签名校验）、运行场景、卸载并确认数据按选择删除 | 安装/卸载失败，数据残留 |
| 7. 升级 | 若给了上一版 `.otp`：安装旧版并写入数据 → 升级 → 运行场景；检查数据库迁移与权限变化提示 | 数据丢失、迁移失败 |
| 8. 兼容 | 在 `minHostVersion` 与当前宿主上各跑一次（若可用） | 任一失败 |
| 9. 压力 | 故障注入集合（§4.3）自动跑一遍：超时恢复、内存上限、事件风暴 | 实例无法恢复、泄漏 |

`otp bench` 单独输出详细性能数据（直方图、对比上次基线），`otp verify` 内部调用它。

## 7. 本地侧载：最终人工验收

```
otp pack && otp install ./my-plugin-0.1.0.otp     # 侧载到运行中的宿主（需“开发者模式”）
otp uninstall dev.example.weather [--purge]        # 卸载，可选清除数据
otp list                                           # 已安装插件与来源（市场/侧载/dev）
```

侧载包标注“未验证”，权限需用户逐项确认——这是真实用户的安装体验，用来最后确认授权对话框文案、图标、说明是否清楚。

## 8. 项目内的配置文件

| 文件 | 作用 | 提交到仓库 |
|---|---|---|
| `plugin.json` | 清单 | 是 |
| `otp.toml` | 构建命令、监听路径、优化选项、测试默认参数 | 是 |
| `otp.dev.json` | dev 模式的假宿主能力、故障注入默认值、权限开关 | 是（不含密钥） |
| `ui/mock.json` | 界面预览的示例状态（可多套） | 是 |
| `tests/*.scenario.json`、`testdata/`、`tests/__snapshots__/` | 场景、桩数据、快照 | 是 |
| `.otp/`（构建缓存、dev 数据） | 本地产物 | 否（`otp init` 写入 `.gitignore`） |

`otp.toml` 示例：

```toml
[build]
lang = "tinygo"
command = "tinygo build -o plugin.wasm -target=wasip1 -buildmode=c-shared ."
watch = ["**/*.go", "plugin.json"]

[dev]
standalone = false
replay_enter = true
mem_mb = 64
timeout = "3s"

[test]
scenarios = "tests/*.scenario.json"
snapshots = "tests/__snapshots__"
```

## 9. IDE 与 CI 支持

- `otp init` 生成：`plugin.json` 的 `$schema`（编辑器自动补全与校验）、`.vscode/settings.json`（`.mgv` 关联 Vue/HTML 语法高亮）、`.vscode/tasks.json`（dev、test、verify 任务）。
- 日志与时间线可在终端用 `otp dev --trace` 查看，不依赖 GUI，便于远程/SSH 开发。
- CI 模板（`.github/workflows/release.yml`）：安装 TinyGo/Rust 与 `otp` → `otp verify` → 打包签名 → 发布；PR 只跑 `otp check && otp test`。
- headless 宿主随 `otp` 一并发布，CI 不需要图形环境。

## 10. 宿主需要提供的 dev 能力（实现清单）

| 能力 | 说明 | 阶段 |
|---|---|---|
| dev 通道（IPC）与“开发者模式”开关 | 附着、`otp emit`、热重载指令 | M2 |
| 目录加载、独立数据目录、`--standalone` | 加载目录、dev profile | M2 |
| 调用/事件时间线与日志输出 | 终端版 `--trace` | M2 |
| 假宿主能力与故障注入 | `otp.dev.json`、权限开关 | M2 |
| headless 宿主夹具 | 场景测试、`otp test/verify` | M2 |
| `ottest` 与场景文件格式（含快照、预算） | | M2 |
| 开发者控制台 GUI（状态树编辑、模拟器、权限/资源/数据库面板） | `.mgv` 实现，依赖 mygo-dsl | M3 |
| 会话录制并导出场景 | 依赖控制台与场景格式 | M3 |
| `otp verify` 的干净安装/升级/压力步骤 | 依赖安装器与签名 | M4 |

## 11. 验收标准（dev 体验）

- 新手从 `otp init` 到在面板里看到自己的插件响应，**≤ 5 分钟、≤ 5 条命令**。
- 改一行代码到看到效果：TinyGo 小插件 **< 2 s**；改模板 **< 300 ms**。
- 不手工操作系统，即可触发 §4.1 表里的全部触发类型。
- 任一手工测试路径都能录制为可重复的场景测试。
- `otp verify` 能在无图形环境的 CI 中完整运行并产出报告。
