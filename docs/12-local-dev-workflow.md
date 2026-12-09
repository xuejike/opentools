# 12 界面与功能的本地开发、调试、测试

回答一个具体问题：作者在本地同时开发**界面（`.mgv`）**和**功能（插件逻辑）**，怎样最方便地写、调、测？本文给出方案，是 [11 dev 模式](11-dev-mode.md) 的补充：11 讲宿主提供哪些调试设施，本文讲怎么把它们组织成顺手的工作流，并新增两个关键设计：**native 运行后端**和**状态契约**。

## 1. 核心难点与对策

| 难点 | 原因 | 对策 |
|---|---|---|
| wasm 里**无法下断点**、单步 | wazero 没有调试器接口；TinyGo/Go 的 wasm 调试支持弱 | **native 后端**：dev 时插件作为普通原生进程运行，可用 Delve/IDE 直接断点调试（§3） |
| 界面和逻辑互相等对方 | 界面要有状态数据才能看，逻辑要有界面才能验证 | **状态契约**：先定义状态结构，界面用 mock 数据独立开发，逻辑用假宿主独立测试（§2） |
| wasm 构建慢、反馈慢 | TinyGo/Rust 编译 + 实例化 | dev 默认走 native（Go 增量构建通常 1 秒级），发布前才编译 wasm |
| “dev 正常、发布后出错” | native 与 wasm 行为差异（标准库子集、内存、超时） | 同一套场景测试在两个后端各跑一遍；`otp verify` 强制 wasm（§6） |
| 看不见发生了什么 | 事件、状态、宿主调用分散 | 开发者控制台时间线 + 状态树（[11](11-dev-mode.md)） |

## 2. 状态契约：让界面和功能可以并行开发

> 使用 [14 的 ViewModel 写法](14-sdk.md)时，**ViewModel 结构体本身就是状态契约**：导出字段是状态，方法是动作，`otp gen` 直接从它生成 `state.schema.json` 与 mock 骨架，不再需要单独写 `State` 与 `Actions` 接口。下面的 `State`/`Actions` 是不用 ViewModel 时的写法。

`dsl` 模式下，界面和逻辑之间只有两样东西：**状态**（插件推给界面的数据）和**动作**（界面通知插件的事件）。把它们显式写成契约，双方就能各自独立推进。

用 Go 结构体定义，作为单一来源：

```go
// state.go
type Item struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

type State struct {
	Query string `json:"query"`
	Items []Item `json:"items"`
}

// 动作：名字 + 参数类型，由 otp gen 读取
type Actions interface {
	Add()
	Remove(i int)
}
```

`otp gen` 从中生成：

| 产物 | 用途 |
|---|---|
| `ui/state.schema.json` | `otp check` 用它校验 `.mgv` 里引用的变量、`v-for` 的集合、动作名与参数个数，写错在保存时就提示，不用等运行 |
| `ui/mock.json` 骨架 | 界面开发用的示例状态，可复制出多套（空、少量、超长文本、大列表、错误态） |
| 处理器骨架（`OnAction` 接口实现的空函数） | 逻辑开发的起点 |

`plugin.json` 里的 `ui.state` / `ui.actions` 由契约自动生成，不再手写。

SDK 提供类型化状态：`ot.State[State]`，`state.Set(func(s *State){...})` 提交修改并自动合并为一次补丁；动作处理器的签名由 `Actions` 接口约束，漏实现编译不过。

## 3. 三个运行后端

同一份插件代码，三种运行方式：

| 后端 | 命令 | 插件怎么运行 | 适合做什么 |
|---|---|---|---|
| **native**（dev 默认） | `otp dev` | 作为普通原生进程（用 `go build`），通过本机管道与 dev 宿主交换消息 | 日常开发、断点调试、`go test`、完整标准库、race 检测 |
| **wasm** | `otp dev --wasm` | 编译为 wasm，在 wazero 里运行，带真实的内存/超时/权限限制 | 验证发布形态；排查只在 wasm 下出现的问题 |
| **headless** | `otp test`、`otp verify` | 无窗口宿主 + 真实 wasm（或 native） | CI、自动化测试 |

### native 后端如何工作

- SDK 抽象出 `Host` 接口。wasm 构建里它由导入函数实现（[04](04-wasm-abi.md)）；native 构建里由**本机管道传输**实现，**消息格式与 ABI 完全一致**（`call`、`results`、`state_set`、`ot_on_*` 事件，同一份 JSON）。宿主侧用同一个分发器处理两种后端，权限检查、参数校验、限流不分叉。
- 宿主按插件 manifest 校验权限：native 后端**同样拒绝未声明的权限**，不会因为“本地能跑”而漏声明。
- 不强制内存与超时限制（调试时断点会停很久）；宿主检测到调试器连接或加 `--no-timeout` 时挂起超时计时。可以用 `--mem`、`--timeout` 在 native 下提前模拟限制，但最终以 wasm 为准。
- 支持语言：Go、Rust（两者 SDK 都实现管道传输）。TinyGo 项目在 dev 时用标准 Go 工具链构建 native 版本，所以**业务代码需同时兼容 TinyGo**，`otp check --wasm-compat` 会用 TinyGo 试编译并报告不兼容的包。

### 管道协议（草案）

按行分隔的 JSON，每行一个帧，双向：

```json
{"t":"hello","plugin":"dev.example.todo","apiVersion":1}
{"t":"event","kind":"action","name":"add","args":[]}
{"t":"call","id":7,"method":"db.query","args":{"sql":"select 1"}}
{"t":"ret","id":7,"ok":true,"data":[[1]]}
{"t":"state","patch":{"items":[]}}
```

连接地址由环境变量 `OT_DEV_ADDR` 传给插件进程；宿主启动时若未连上，控制台提示“等待插件连接”。

## 4. 界面开发（UI 循环）

目标：**不写逻辑也能把界面做完**，保存即见。

```
otp dev --ui-only        # 只开预览，不启动插件
```

| 能力 | 说明 |
|---|---|
| 实时预览 | `.mgv`、图标、图片变更 **< 300 ms** 热更新（mygo-dsl 预览库），错误时保留上一帧并显示错误条（文件:行:列） |
| mock 状态 | 加载 `ui/mock.json`；支持多套命名状态，窗口内一键切换（空态、长文本、大列表、出错） |
| 多维度切换 | 亮/暗主题、窗口尺寸、中英文、字体缩放，快捷键切换；`Ctrl+B` 显示布局边框 |
| 状态树编辑 | 预览里直接改某个状态值，立刻看界面变化（等价于 mock 的即时版） |
| 事件日志 | 点击、输入触发的动作只**记录**不执行（`ui-only` 下），确认模板里的 `@click` 指向正确 |
| 名字校验 | 依据 `state.schema.json`：引用不存在的变量、动作名拼错、`v-model` 类型不符，立即报错并给出相近名字 |
| 组件画廊 | `otp dev --ui-only --gallery` 逐个渲染插件自己的组合组件，示例 props 来自 `ui/mock.json` 的 `components` 段，用于独立打磨组件的各种边界状态 |
| 联动真实逻辑 | 去掉 `--ui-only`，预览与插件同时运行：点按钮真的触发处理器，状态更新回到界面；改模板与改逻辑可同时进行 |

宿主原语（含 `text-area`、`image` 等）在预览里按真实渲染；插件自带的组件按模板渲染，其组件 ViewModel 在预览中**不运行**（只用 `mock.json` 里的 props 与本地状态示例）；依赖宿主能力的部分用假宿主数据提供。

## 5. 功能开发与调试（逻辑循环）

### 5.1 日常循环

```
otp dev                       # native 后端，监听源码
# 编辑 .go → 增量构建 → 重启插件进程 → 重放 enter → 状态树恢复
```

- 目标：改一行 Go 到看到效果 **约 1–2 s**（Go 增量构建）；`.mgv` 变更 < 300 ms。
- 重启后宿主保留状态树与当前视图，并把最近一次 `enter` 重放给新进程，你不用重新输入关键字。
- 构建失败：保留上一次运行的进程，错误显示在终端和宿主错误条。

### 5.2 断点调试（IDE）

```
otp dev --wait-debugger       # 宿主等待插件连接，不自动拉起插件进程
# 在 IDE 里按 F5：以调试模式启动插件，带 OT_DEV_ADDR
```

`otp init` 生成 VS Code 配置（GoLand 同理，也可用 `Run/Debug` 模板）：

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug plugin (native)",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}",
      "env": { "OT_DEV_ADDR": "${env:OT_DEV_ADDR}" },
      "preLaunchTask": "otp: dev wait"
    }
  ]
}
```

- 在 `OnSearch`、`OnAction` 等处理器里下断点；用 `otp emit` 或在面板里操作触发；停在断点时查看局部变量、调用栈，单步执行。
- 停在断点期间，宿主自动**挂起超时计时**，不会把你调试中的实例终止。
- 宿主侧的信息（这次调用的权限判定、返回的结果）同时显示在控制台时间线，与 IDE 里的现场对照。

### 5.3 没有断点时的观察手段

| 手段 | 用途 |
|---|---|
| `ot.Log.*` | 日志进入控制台面板与终端 |
| 时间线 | 按时间看每次事件、`ot.*` 调用、参数摘要、耗时、返回码 |
| 状态树 | 看每次 `state_set` 之后的状态，高亮变化键 |
| `otp dev --trace` | 终端打印调用与事件，便于远程/SSH 或日志归档 |
| 数据库面板 | 只读浏览插件 SQLite，核对写入 |
| 录制 | 把一次手工操作导出为场景文件，作为回归测试 |

### 5.4 wasm 专属问题排查

当“native 正常、wasm 异常”时：

1. `otp dev --wasm` 复现；控制台“资源”面板看内存是否逼近上限，时间线看是否有调用超时。
2. trap 时输出带函数名的栈（开发构建保留 name 段）。
3. `otp test --backend both` 对比两个后端的场景输出差异，差异处通常是：标准库子集、依赖反射/`encoding/json` 的行为、大对象内存、系统时间。
4. 用 `--mem`、`--timeout` 收紧限制定位是内存还是耗时问题。

## 6. 测试（沿用 11，补充后端矩阵）

| 层级 | 运行 | 后端 | 速度 |
|---|---|---|---|
| 单元 | `go test ./logic/...` | 原生 | 毫秒 |
| 处理器 | `go test`（`ottest` 假宿主） | 原生 | 毫秒 |
| 场景 | `otp test --backend native\|wasm\|both`（默认 `both`） | native + wasm | 百毫秒到秒 |
| 界面 | `ui.Tester` 无窗口渲染 + 状态快照 | 原生 | 毫秒 |
| 发布验证 | `otp verify`（强制 wasm，含干净安装、升级、压力） | wasm | 秒到分钟 |

要点：

- **同一份场景文件**在两个后端各跑一次，断言相同；任一后端失败就失败。这样 native 的调试便利不会掩盖 wasm 的问题。
- 场景里的“期望”除了结果和状态，还可断言**状态契约**：每次 `state_set` 的键都在 `state.schema.json` 里、类型匹配，防止界面拿到意外数据。
- 界面测试：对每套 `mock.json` 渲染并断言关键文本/按钮存在；开启快照后，布局变化会以差异形式出现在 PR 里。
- 本地一键：`otp test` 在提交前跑；CI 里 `otp verify`。

## 7. 一个完整的开发会话（Go 插件，dsl 模式）

```
otp init -t go --ui dsl todo && cd todo
otp gen                          # 由 state.go 生成 schema、mock 骨架、处理器骨架
otp dev --ui-only                # 1. 先把界面做出来：编辑 ui/main.mgv 和 ui/mock.json，保存即见
otp dev                          # 2. 接上逻辑：实现 Add/Remove，必要时 F5 断点调试
otp emit action add              #    不用手点界面也能触发
otp test                         # 3. 单元 + 场景（native + wasm 两个后端）
otp verify                       # 4. 发布前总验证
otp pack && otp install ./todo-0.1.0.otp   # 5. 侧载到真实宿主做最后验收
```

## 8. 语言覆盖与取舍

| 语言 | native 后端（可断点） | wasm 后端 | 说明 |
|---|---|---|---|
| Go（含 TinyGo 目标） | 支持 | 支持 | 首选；标准 Go 做 native 开发，TinyGo 做体积敏感的发布 |
| Rust | 支持 | 支持 | SDK 同样实现管道传输 |
| TypeScript（AssemblyScript 子集，[14](14-sdk.md)） | 不支持 | 支持 | 只能在 wasm 后端调试，靠日志、时间线、状态树；不是完整 TypeScript |

**不提供 JS/TS 运行时**（已评估并否决 QuickJS 方案）：前端开发者如果不想写 Go/Rust，可选 AssemblyScript（TS 语法子集），或等待后续评估“纯声明式插件”（只有清单 + `.mgv` + 内置动作，不写代码）覆盖简单场景。该方向目前**仅为候选想法，未纳入路线图**。

## 9. 宿主与工具需要实现的清单

| 能力 | 阶段 |
|---|---|
| 管道传输与统一分发器（native 与 wasm 共用权限/校验/限流） | M2 |
| `otp dev` 的 native/wasm 后端切换、`--wait-debugger`、超时挂起 | M2 |
| `otp gen`（状态契约 → schema、mock、骨架）、`otp check` 契约校验 | M2 |
| `--ui-only` 预览与多套 mock 切换 | M2（终端/预览库），M3（控制台内） |
| 场景测试后端矩阵 `--backend` | M2 |
| `otp check --wasm-compat`（TinyGo 试编译） | M2 |
| 状态树编辑、事件日志、录制的 GUI 版本 | M3 |

## 10. 验收

- 新手从 `otp init` 到在面板里看到自己插件响应：**≤ 5 条命令、≤ 5 分钟**。
- Go 插件改一行逻辑到看到效果：约 1–2 s；改模板：< 300 ms。
- 在 IDE 中对任意处理器下断点并命中，且不会因超时被终止。
- 不接逻辑即可完成并预览全部界面状态（含空态、错误态、长文本）。
- 同一份场景测试在 native 与 wasm 两个后端结果一致；不一致时能明确指出差异点。

## 11. 风险

| 风险 | 对策 |
|---|---|
| native 与 wasm 行为分叉，造成“开发正常、发布异常” | 管道消息与 ABI 同源；场景默认双后端；`otp verify` 强制 wasm；`--wasm-compat` 提前发现 |
| 管道协议与 wasm ABI 演进不同步 | 两者共用同一套消息 Schema 与分发器，ABI 变更同时覆盖两个传输 |
| 状态契约依赖 Go 结构体解析 | 先支持 Go（`go/ast`）；Rust 用属性宏或 `schemars` 生成；失败时允许手写 `state.schema.json` |
| IDE 配置因平台差异失效 | 提供 VS Code 与 GoLand 模板，其余用命令行 `dlv` 说明 |
| 调试时宿主挂起超时影响其他插件 | 超时挂起只作用于被调试的插件实例 |
