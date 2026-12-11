# 08 插件开发方案

本文面向插件作者，同时约束 `otp` 工具链与各语言 SDK 的设计。示例中的 SDK API 为**设计草案**，M2 实现时以实际为准，并同步更新本文。

## 1. 开发目标

| 目标 | 做法 |
|---|---|
| 5 分钟跑通第一个插件 | `otp init` 生成可运行模板，`otp dev` 一条命令热重载 |
| 业务逻辑可脱离宿主测试 | SDK 把宿主接口抽象为 `Host`，逻辑可在原生环境 `go test` / `cargo test` |
| 打包期发现错误 | `otp check` 校验清单、模板名字、权限、体积；`otp verify` 发布前总验证 |
| 多语言 | Go（含 TinyGo）、Rust；AssemblyScript 可选。dev 时 Go/Rust 可用 native 后端断点调试（[12](12-local-dev-workflow.md)） |
| 发布流程自动化 | `otp pack` → `otp sign` → `otp publish`，配套 GitHub Actions 模板 |

## 2. 语言选型

| 语言 | 产物体积量级 | 启动 | 适用 | 注意 |
|---|---|---|---|---|
| **TinyGo**（推荐默认） | 百 KB 级 | 快 | 大多数插件；与宿主同属 Go 生态 | 标准库子集，`encoding/json` 与反射支持有限，SDK 自带轻量 JSON 编解码；需版本支持 `wasmexport`（M2 核实最低版本） |
| Go（标准工具链） | MB 级 | 较慢（首次编译有缓存） | 需要完整标准库、移植现有 Go 代码（如 openDitto 逻辑） | 体积与内存都偏大，后台插件慎用 |
| Rust | 最小、最快 | 最快 | 计算密集、对内存敏感的后台插件 | `wasm32-wasip1`，`cdylib` |
| AssemblyScript（TS 语法子集） | 小 | 快 | 熟悉 TS 语法的前端开发者 | 不是完整 TS，无 npm 生态；无 native 后端，只能在 wasm 下调试；仅作可选 |

选择流程：默认 Go（dev 用标准 Go 做 native 开发，发布可选 TinyGo 减小体积）；需要完整标准库或移植现有 Go 代码用标准 Go 的 wasm；追求极限资源或高频后台插件用 TinyGo/Rust；熟悉 TS 语法且逻辑简单可选 AssemblyScript。**TS SDK 实际是 AssemblyScript 子集，不是完整 TypeScript**（QuickJS 方案已否决，限制与待确认项见 [14 §10](14-sdk.md)）。

## 3. 环境与工具链

`otp` 是随 openTools 发布的单文件 CLI（`cmd/otp`），不依赖宿主进程即可 `check` / `build` / `pack` / `sign`；`dev` 与 `test --wasm` 需要宿主二进制（同一安装包内）。

| 命令 | 作用 |
|---|---|
| `otp init [-t go\|rust\|as] [--ui none\|list\|dsl] <dir>` | 生成项目模板 |
| `otp gen` | 由状态契约（Go 结构体）生成 `state.schema.json`、`mock.json` 骨架与处理器骨架，见 [12](12-local-dev-workflow.md) |
| `otp dev [dir]` | 开发模式：附着到运行中的宿主（或 `--standalone` 独立实例）加载目录，监听变更并热重载，详见 [11](11-dev-mode.md) |
| `otp emit <kind> ...` | 向 dev 插件模拟触发：enter、search、action、change、clipboard、shortcut、timer 等 |
| `otp check [dir]` | 静态校验（见 §7） |
| `otp test` | 运行测试：原生单元与处理器测试 + 场景测试（真实 wasm + headless 宿主夹具）；`--unit` / `--scenario` 只跑一类 |
| `otp verify` / `otp bench` | 发布前验证（检查、测试、权限审计、性能预算、干净安装、升级、压力）；性能详情 |
| `otp install <pkg>` / `otp uninstall <id>` / `otp list` | 本地侧载、卸载、列出已安装插件 |
| `otp build [--release]` | 编译 wasm；`--release` 开启体积优化（如 `wasm-opt -Oz`，若已安装） |
| `otp pack` | 生成 `.otp` 包 |
| `otp key gen` / `otp sign <pkg>` | 生成 ed25519 密钥；对包签名 |
| `otp inspect <pkg>` | 查看清单、权限、体积、哈希 |
| `otp publish` | 生成向市场索引仓库提交的 PR（见 [09](09-marketplace.md)） |

## 4. 项目结构（TinyGo / Go 模板）

```
my-plugin/
├─ plugin.json           清单（见 03）
├─ otp.toml              构建配置：语言、编译命令、优化选项
├─ main.go               入口：在 init() 中注册处理器
├─ exports.go            模板生成，把 wasmexport 转发给 SDK，一般不改
├─ logic/                纯业务逻辑，不依赖宿主，可原生 go test
│  ├─ logic.go
│  └─ logic_test.go
├─ ui/                   dsl 模式：模板与示例数据
│  ├─ components/        插件自己的组合组件（<component>，命名空间见 05），随 templates 通配符加载
│  ├─ main.mgv
│  └─ mock.json          预览用示例值
├─ assets/               只读资源
└─ .github/workflows/release.yml   打包、签名、发布（模板自带）
```

约定：**把业务逻辑放进 `logic/`，宿主交互只出现在 `main.go`**。这样 90% 的代码不需要 wasm 就能测试。

## 5. 编程模型

> **推荐使用 ViewModel 风格**（导出字段是状态、方法是动作、改字段界面自动更新），见 [14 插件 SDK](14-sdk.md)。下面的示例使用底层事件 API，是 SDK 的逃生口，两种风格可以混用。

### 5.1 事件驱动

插件没有 `main` 循环，只响应宿主投递的事件（[04](04-wasm-abi.md)）：`enter`、`search`、`action`、`change`、宿主事件、`exit`。每个处理函数应在毫秒级返回；耗时操作用异步宿主调用。

### 5.1.1 生命周期回调

插件可以声明并实现生命周期回调，在关键阶段执行初始化和清理操作。详见 [03 插件模型](03-plugin-model.md#生命周期事件) 和 [插件间函数与生命周期](plugin-func.md#插件生命周期)。

**清单声明**（`plugin.json`）：

```json
{
  "lifecycle": {
    "hooks": ["app.start", "app.stop", "init", "ready", "suspend", "resume", "destroy"]
  }
}
```

**实现示例**：

```go
func init() {
    app = wasmrt.NewApp()
    wasmrt.RegisterLifecycle(&LifecycleHandler{})
}

type LifecycleHandler struct{}

// 应用级事件：应用启动时调用（所有插件已初始化）
func (h *LifecycleHandler) OnAppStart() int {
    wasmrt.Log(1, "应用启动，执行全局初始化")
    return 0
}

// 应用级事件：应用关闭时调用（所有插件即将销毁）
func (h *LifecycleHandler) OnAppStop() int {
    wasmrt.Log(1, "应用关闭，执行全局清理")
    return 0
}

// 实例创建后调用
func (h *LifecycleHandler) OnInit() int {
    // 初始化资源
    return 0
}

// 空闲挂起前调用，保存状态
func (h *LifecycleHandler) OnSuspend() int {
    wasmrt.Call("db.kv.set", map[string]interface{}{
        "key": "state", "value": myState,
    }, nil)
    return 0
}

// 从挂起恢复时调用，恢复状态
func (h *LifecycleHandler) OnResume() int {
    var result struct {
        Value json.RawMessage `json:"value"`
    }
    wasmrt.Call("db.kv.get", map[string]string{"key": "state"}, &result)
    json.Unmarshal(result.Value, &myState)
    return 0
}

// 销毁前调用，清理资源
func (h *LifecycleHandler) OnDestroy() int {
    myState = nil
    return 0
}
```

**生命周期事件一览**：

| 类别 | 事件 | 触发时机 | 典型用途 |
|------|------|----------|----------|
| 应用级 | `app.start` | 应用启动，所有插件初始化后 | 全局初始化 |
| 应用级 | `app.stop` | 应用关闭，所有插件销毁前 | 全局清理 |
| 实例级 | `init` | 实例创建后 | 初始化资源 |
| 实例级 | `ready` | 初始化完成 | 准备接收请求 |
| 实例级 | `activate` | 功能激活前 | 准备用户交互 |
| 实例级 | `deactivate` | 功能停用后 | 清理交互状态 |
| 实例级 | `suspend` | 空闲挂起前 | 保存状态 |
| 实例级 | `resume` | 从挂起恢复 | 恢复状态 |
| 实例级 | `destroy` | 销毁前 | 释放资源 |

**注意事项**：
- 只声明需要的事件，未声明的事件不会被调用
- 所有生命周期函数返回 0 表示成功，非 0 为错误码
- `suspend` 时保存状态，`resume` 时恢复，确保插件在空闲回收后能恢复工作状态

### 5.2 `list` 模式示例（Go SDK 草案）

关键字 `weather` 触发，输入城市名返回结果列表。

`plugin.json`（节选）：

```json
{ "id": "dev.example.weather", "name": "天气", "version": "0.1.0", "apiVersion": 1,
  "main": "plugin.wasm", "permissions": ["net:wttr.in"],
  "features": [{ "code": "weather", "explain": "查天气", "cmds": ["weather", "tq"] }],
  "ui": { "mode": "list" } }
```

`main.go`：

```go
package main

import (
	"example.com/weather/logic"
	"github.com/xuejike/opentools/sdk/go/ot"
)

func init() {
	ot.OnEnter(func(e ot.Enter) error {
		return ot.Window.SetSubInput("输入城市，如：北京")
	})

	ot.OnSearch(func(q string) error {
		if q == "" {
			return ot.Results(nil)
		}
		// 异步网络请求：完成后回调，期间不阻塞宿主
		return ot.Net.Fetch(ot.FetchReq{URL: logic.URL(q)}, func(r ot.FetchResp, err error) {
			if err != nil {
				ot.Results([]ot.Result{{ID: "err", Title: "查询失败", Desc: err.Error()}})
				return
			}
			ot.Results(logic.ToResults(r.Body))
		})
	})

	ot.OnAction("select", func(a ot.Action) error {
		return ot.Clipboard.WriteText(a.String(0)) // 选中即复制
	})
}

func main() {} // reactor 模式，不执行
```

`logic/logic.go` 不 import `ot`，只有纯函数，因此可直接 `go test`。

### 5.3 `dsl` 模式示例

`plugin.json` 的 `ui`：`{ "mode": "dsl", "templates": ["ui/main.mgv"], "view": "main", "state": ["query","items"], "actions": ["add","remove"] }`

`ui/main.mgv`：

```html
<template name="main">
  <column fill padding="12" gap="8">
    <row gap="8">
      <text-input v-model="query" grow="1" :placeholder="t('todo.placeholder')" @submit="add" />
      <button @click="add">{{ t('todo.add') }}</button>
    </row>
    <list source="items" grow="1">
      <item>
        <row gap="8" align="center">
          <text grow="1">{{ item.title }}</text>
          <button variant="outline" @click="remove(i)">{{ t('todo.remove') }}</button>
        </row>
      </item>
      <empty><text :color="theme.textMuted">{{ t('todo.empty') }}</text></empty>
    </list>
  </column>
</template>
```

`main.go`：

```go
func init() {
	var items []logic.Todo
	ot.OnEnter(func(ot.Enter) error {
		items = logic.Load(ot.DB) // 从私有 SQLite 读取
		return ot.State.Set(ot.M{"query": "", "items": logic.View(items)})
	})
	ot.OnChange("query", func(v ot.Value) error { return nil }) // 需要时才监听
	ot.OnAction("add", func(a ot.Action) error {
		q := ot.State.GetString("query")
		items = logic.Add(ot.DB, items, q)
		return ot.State.Set(ot.M{"query": "", "items": logic.View(items)})
	})
	ot.OnAction("remove", func(a ot.Action) error {
		items = logic.Remove(ot.DB, items, a.Int(0))
		return ot.State.Set(ot.M{"items": logic.View(items)})
	})
}
```

要点：派生值（`title`、预览文本）由 `logic.View` 算好放进状态；模板里只做展示。

### 5.4 后台插件

`plugin.json` 声明 `"background": {"events": ["clipboard.change"]}` 与 `clipboard.watch` 权限：

```go
ot.OnEvent("clipboard.change", func(ev ot.ClipboardChange) error {
	if logic.ShouldIgnore(ev) { return nil }
	return logic.Record(ot.DB, ev, ot.Clipboard) // 摘要入库，按需读取全文
})
```

后台插件的约束：常驻内存 ≤ 32 MB；事件处理必须快速返回；不要在事件里做重计算；崩溃会被宿主退避重启。完整案例见 [clipboard-history](plugins/clipboard-history.md)。

## 6. 数据与状态

| 数据 | 放哪里 | 说明 |
|---|---|---|
| 持久数据 | `ot.db`（SQLite） | 用 `PRAGMA user_version` 做迁移；事务批量写 |
| 界面状态 | `ot.State`（`dsl`） | 内存态，实例被回收后丢失；入口 `enter` 时从 DB 重建 |
| 大文件 / 图片 | `ot.fs.data(name)` 私有目录 | 数据库只存路径与元数据 |
| 用户设置 | `ot.db` 的 `kv` 表 | 默认值在 `logic` 里集中定义 |

实例会在空闲 30 秒后被回收（非后台插件），所以**不要依赖内存变量跨会话存活**。

**状态保存与恢复**：如果插件需要在空闲回收后恢复工作状态，可以使用生命周期回调：

```go
// 在 suspend 回调中保存状态
func (h *LifecycleHandler) OnSuspend() int {
    wasmrt.Call("db.kv.set", map[string]interface{}{
        "key": "work-state", "value": currentWork,
    }, nil)
    return 0
}

// 在 resume 回调中恢复状态
func (h *LifecycleHandler) OnResume() int {
    var result struct {
        Value json.RawMessage `json:"value"`
    }
    wasmrt.Call("db.kv.get", map[string]string{"key": "work-state"}, &result)
    json.Unmarshal(result.Value, &currentWork)
    return 0
}
```

详见 [生命周期事件](03-plugin-model.md#生命周期事件)。

## 7. 校验（`otp check`）

| 检查 | 说明 |
|---|---|
| 清单 | JSON Schema 校验必填、`id` 格式、版本号、`apiVersion` 范围 |
| 指令 | 正则能否按 RE2 编译；关键字是否重复；`files` 扩展名格式 |
| 权限 | wasm 导入表里实际使用的宿主方法与声明权限对照：用了未声明的权限报错；声明了未使用的权限警告 |
| 模板 | `mygo-dsl check`（宽松模式）：语法、组件、属性、资源路径；`ui.state` / `ui.actions` 与模板里的名字对照 |
| 体积 | wasm 与包体积阈值（默认 5 MB 警告、20 MB 报错） |
| 兼容 | `minHostVersion`、`apiVersion` 与当前宿主 |
| i18n | 模板里 `t('key')` 是否都有对应语言条目 |

权限与方法的对照依赖 SDK 在 wasm 中保留的方法名表（自定义段 `ot.methods`），M2 一并实现。

## 8. 测试

> 完整方案（场景文件格式、录制、快照、故障注入、`otp verify`）见 [11 本地开发、测试与验证方案](11-dev-mode.md)，本节为摘要。

| 层级 | 工具 | 覆盖 |
|---|---|---|
| 单元 | 原生 `go test` / `cargo test` | `logic/` 纯逻辑，不需要 wasm |
| 处理器 | SDK 的 `ottest` 假宿主 | 在原生环境里调用 `OnEnter/OnSearch/OnAction`，断言 `Results`、`State`、对 `ot.*` 的调用；可注入网络响应、时钟、剪贴板内容 |
| 集成（场景） | `otp test` | 真实 `plugin.wasm` + wazero + 宿主测试夹具（内存 SQLite、假网络），验证导出/导入、权限拒绝、超时与内存限制 |
| 界面 | `otp dev` 内置预览库 | 用 `ui/mock.json` 看 `.mgv` 布局；后续可加截图对比 |

`ottest` 示例：

```go
func TestSearch(t *testing.T) {
	h := ottest.New(t)
	h.Net.Stub("https://wttr.in/北京?format=j1", okJSON)
	h.Search("北京")
	h.AssertResults(t, "北京")
}
```

## 9. 开发与调试

> 开发者控制台、模拟触发、假宿主能力、热重载规则的完整说明见 [11](11-dev-mode.md)，本节为摘要。

**开发模式**：`otp dev` 启动宿主（`opentools --dev-plugin <dir>`），直接加载目录而非 `.otp` 包，开发模式下自动授予 manifest 声明的权限，窗口顶部显示“开发中”标记。

| 变更 | 行为 |
|---|---|
| 改源码 | `otp dev` 调用构建命令，成功后宿主重新实例化 wasm，并复用当前视图与状态树 |
| 改 `.mgv` / 资源 | 预览库热更新，不重建 wasm |
| 改 `plugin.json` | 重新解析指令表与权限；新增权限时提示 |
| 构建失败 | 保留上一次可用版本，终端与宿主内显示错误 |

| 调试手段 | 说明 |
|---|---|
| `ot.Log.Info/Warn/Error` | 实时输出到 `otp dev` 终端，并写入宿主日志文件 |
| `otp dev --trace` | 打印每次 ABI 调用与事件（方法、参数摘要、耗时、返回码），不含敏感内容 |
| `otp dev --stats` | 实时显示内存占用、调用次数、最长调用耗时，对照 64 MB / 32 MB 上限 |
| trap 报告 | wasm panic/trap 时输出函数名栈（开发构建保留 name 段） |
| 超时/内存超限 | 明确提示是哪次调用、哪项限制 |

## 10. 打包、签名与发布

```
otp check && otp test && otp build --release && otp pack
otp sign my-plugin-0.1.0.otp --key ~/.otp/key
```

发布流程（模板里的 GitHub Actions 已包含）：

1. 打 tag `v0.1.0` → CI 运行 `check/test/build/pack`。
2. CI 用仓库 Secret 里的私钥签名，上传 `.otp` 到 GitHub Release。
3. `otp publish` 向市场索引仓库提交 PR，新增该版本记录（URL、SHA-256、权限、`minHostVersion`、更新说明）。
4. 索引仓库 CI 校验签名、哈希、权限变化后合并；用户在市场里即可更新。

细节见 [09](09-marketplace.md)。

## 11. 最佳实践

- **界面片段复用用组合组件**：重复出现的行、卡片抽成 `<component>`，在模板里写 `<ns:name>`；无逻辑的组件只靠 props 和 `emit`，需要本地状态时再配组件 ViewModel；数据显式通过 props 传入。宿主只提供原语，高层组件自己用原语搭，或用组件库源码包（M4）。见 [05](05-plugin-ui.md#插件自定义组件)。
- **要同步就按同步的规则建表**：UUID/ULID 主键（`ot.app.newId()`）、真实 `DELETE`、不放本机特有数据，见 [13](13-sync.md#34-本地捕获变更对插件透明)。
- **快**：搜索路径每次按键都会调用，处理函数 1 ms 级返回；用 `ot.text.match` 让宿主做匹配排序；列表只返回前 50 项。
- **省**：状态补丁只发变化的键；大列表分页；不要在内存里缓存全部历史，查询交给 SQLite。
- **稳**：所有 `ot.*` 调用检查错误；对 `unsupported` 降级；事件处理幂等。
- **隐私**：只申请必要权限；`net:` 只列真实用到的域名；不记录用户内容到日志。
- **界面**：文案走 `t('key')` 并提供中英两种；颜色用 `theme.*`，不硬编码，适配亮暗主题。
- **升级**：数据库迁移向前兼容；不删除用户数据，除非用户明确操作；新增权限会触发重新授权，慎重。

## 12. 从 uTools 迁移

uTools 插件无法直接运行；下表给出 API 对应关系，供作者改写：

| uTools | openTools |
|---|---|
| `utools.onPluginEnter` | `ot_on_enter` / `ot.OnEnter` |
| `utools.setSubInput` | `ot.window.setSubInput` + `ot_on_search` |
| `utools.hideMainWindow` | `ot.window.hide` |
| `utools.copyText` | `ot.clipboard.writeText` |
| `utools.showNotification` | `ot.system.notify` |
| `utools.shellOpenExternal` / `shellOpenPath` | `ot.system.open` |
| `utools.db.put/get/remove` | `ot.db.put/get/del`（另有 SQL） |
| `utools.dbStorage` | `ot.db` KV |
| `utools.getPath('userData')` | `ot.fs.data(name)` |
| `window.preload.js` + Node API | 无；用 `ot.fs` / `ot.net` / `ot.system`，权限受限 |
| HTML/CSS/JS 界面 | `.mgv` 模板，或 M5 的 `web` 模式 |

没有对应关系的：Node 原生模块、`simulateKeyboardTap`（`input.paste` 之外的模拟输入）、插件内任意网络与文件访问。

## 13. 官方示例与 SDK 路线

| 项 | 阶段 |
|---|---|
| Go/TinyGo SDK、`otp init/dev/check/build/pack`、`hello`（list）示例 | M2 |
| `ottest`、`otp test --wasm`、`text-tool`、`translate` 示例 | M2 |
| `dsl` 模板示例（todo）、官方 `clipboard-history` | M3 |
| MVVM SDK（Go：list/dsl ViewModel、组件 ViewModel）、规范与一致性套件、Rust / TS（AS）SDK，见 [14 §12](14-sdk.md)、[15 §14](15-sdk-languages.md) | M2 / M3 / M4 |
| native 开发后端、`otp gen`、`otp dev` 断点调试（详见 [12](12-local-dev-workflow.md)） | M2 |
| TS（AssemblyScript）SDK、Rust SDK、`otp sign/publish` | M4 |
