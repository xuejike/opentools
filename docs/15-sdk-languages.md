# 15 多语言 SDK：与 mygo-dsl 对齐的 ViewModel 规范

[14](14-sdk.md) 讲 MVVM 编程模型和 Go / TS 的写法。本文回答：**怎么让每种语言的 SDK 都贴近 mygo-dsl 的体验、都具备 MVVM 能力，并且行为一致、可验证、新增语言成本低。**

做法：先定一份**语言无关的 ViewModel 规范**（命名、类型、变更跟踪、生命周期），再给每种语言一套惯用的写法，用同一套**一致性测试**约束所有 SDK。

## 1. 设计原则

| 原则 | 落实 |
|---|---|
| 与 mygo-dsl 同一心智 | 字段=变量、无返回值方法=动作、`On<字段>Changed`、嵌套结构体=命名空间、切片=列表；命名规则与标签键与 mygo-dsl 一致（§2、§4） |
| 约定优于配置 | 能从语言类型推出来的不让人再写一遍；元数据由编译期代码生成/宏产生，**不依赖运行时反射**（TinyGo、AssemblyScript、Rust 都没有可用的反射） |
| 每种语言用自己的惯用写法 | Go 用结构体加标签，Rust 用 derive/属性宏，TS 用类加装饰器；不强求外观一致，要求**行为一致** |
| 行为可验证 | 一份与语言无关的一致性套件（§7），所有一级支持语言必须 100% 通过 |
| 最底层只有一个 API | 所有“约定/宏/生成”都只是在自动调用同一个 **Builder API**（§9），新语言可以先只实现它 |

## 2. 与 mygo-dsl 的对应关系

mygo-dsl 的约定来自其设计文档（`opentools/openspec/changes/extract-gui-dsl/design.md`）。下表是逐项对照；“不同”的几项是 wasm 沙箱带来的必要差异，原因写在备注里。

| mygo-dsl（宿主应用，Go） | 插件 SDK | 备注 |
|---|---|---|
| 导出字段 → 变量（可读写） | **相同** | 基本类型、切片、`map[string]T`、结构体 |
| 命名规则：`OpenAtLogin → openAtLogin`、`URL → url`、`HTTPServer → httpServer` | **相同**（规范化函数见 §4，由共享测试向量保证所有语言一致） | |
| 字段标签 `mgv:"name"`、`mgv:",readonly"`、`mgv:"-"` | **相同**，标签键仍是 `mgv`（Go）；其他语言的等价写法见 §3 | 同一个结构体可同时被 mygo-dsl 与 SDK 识别（§5） |
| 无返回值方法（或仅返回 `error`）→ 动作 | **相同** | 参数按位置从 JSON 还原 |
| `On<字段>Changed()`：字段被界面修改后回调，自己改字段不触发 | **相同** | |
| 嵌套/命名子结构体 → 命名空间（`settings.capacity`） | **相同** | |
| 切片 → `v-for` / `<list source key>`，元素字段小写首字母 | **相同** | `key` 取字段名 |
| `toggle('field')` 内置动作 | **相同** | 由宿主在状态树上执行，字段需为 `bool` |
| `ui.Handle` 字段 + `bind="input"`（焦点句柄） | 字段类型 `ot.Handle`（占位）；`Focus("input")` 请求聚焦 | 句柄是宿主对象，插件只能发请求 |
| `ui.ListState`（选中、滚动） | `ot.ListState{Selected int}` 可 `v-model`；`ScrollTo("clips", i)` | |
| **有返回值的方法 → 模板函数**（可带参，如 `preview(i)`、`rowBackground(i)`） | **不同**：见下 | 模板每帧求值，若每次都跨 wasm 调用，代价大且不确定 |
| `Host`：`Translate`、`Icon`、`Theme` | 文案放包内 `i18n/<lang>.json`，模板里 `t('key')` 由宿主解析；图标是包内 SVG；主题由宿主决定 | 插件不需要调用任何 `Host` API |
| `WithProvide(...)` 依赖注入 | 构造函数注入：`ot.Register(func(h *ot.Host) *TodoVM {…}, "main")` | |
| `dsl.Load(fs, files, WithViewModel("panel", vm))` | `ot.Register(vm, "panel")` | 视图名即 `<template name>` |
| 加载期校验（名字存在、`v-model` 类型匹配、动作参数个数） | `otp check` 用 `state.schema.json` 对模板做同类校验，错误格式同为 `文件:行:列: 信息` | |
| ViewModel 只在主线程读写 | wasm 单线程，天然成立 | |

### “有返回值的方法”如何替代（唯一的实质差异）

| mygo-dsl 里的写法 | 插件里的写法 |
|---|---|
| `func (vm *VM) Total() int`，模板 `{{ total() }}` | **无参、有单一返回值的方法 = 计算属性**，模板 `{{ total }}`；每次处理器返回后重算，变化才推送（[14 §4](14-sdk.md)） |
| `func (vm *VM) preview(i int) string`，模板 `{{ preview(i) }}`（列表行里） | **元素类型上的无参方法 = 元素计算字段**：`func (c Clip) Preview() string` 随元素序列化为 `preview`，模板写 `{{ item.preview }}` |
| 带参且有返回值的方法 | **不支持**，`otp gen` 报错，并提示改用计算属性、元素计算字段或把结果放进状态 |

这样 90% 的 mygo-dsl 写法可以原样迁移，剩下的是把“调用函数”改成“读一个已算好的值”。

## 3. 各语言的惯用写法

同一个概念，在各语言里这样写：

| 概念 | Go | Rust | TypeScript（AssemblyScript） |
|---|---|---|---|
| 状态字段 | 导出字段 `Query string` | `pub query: String`，结构体 `#[derive(ViewModel)]` | 公开属性 `query: string`，类 `@viewModel` |
| 双向绑定 | `mgv:"model"`（可省略） | `#[mgv(model)]` | `@model` |
| 只读 / 隐藏 | `mgv:",readonly"`、`mgv:"-"` | `#[mgv(readonly)]`、`#[mgv(skip)]` | `@readonly`、`@hidden` |
| 改名 | `mgv:"name"` | `#[mgv(name = "x")]` | `@name("x")` |
| 大字段不自动比较 | `mgv:",manual"` | `#[mgv(manual)]` | `@manual` |
| 动作 | 无返回值的导出方法 | `#[vm] impl` 里的 `pub fn`，无返回值 | 无返回值方法 |
| 计算属性 | 无参、有返回值的方法 | `pub fn x(&self) -> T` | `get x(): T` |
| 元素计算字段 | 元素类型上的无参方法 | 元素类型 `#[vm]` impl 里的 `pub fn` | 元素类的 `get` |
| 字段变更回调 | `OnQueryChanged()` | `fn on_query_changed(&mut self)` | `onQueryChanged()` |
| 生命周期 | `OnEnter(e ot.Enter)`、`OnExit()` | `fn on_enter(&mut self, cx, e)` | `onEnter(e)` |
| 宿主事件 | `OnClipboardChange(ev)` | `fn on_clipboard_change(&mut self, cx, ev)` | `onClipboardChange(ev)` |
| 宿主能力 | 嵌入 `ot.VM` 后 `vm.DB`；或注入 `*ot.Host` | 方法参数 `cx: &mut Ctx`（可省略），`cx.db()` | `this.db`（继承 `VM`） |
| 异步回调 | 闭包 | 闭包（`FnOnce`，装箱） | 方法名字符串（AS 暂不支持捕获闭包） |
| 注册 | `ot.Register(&TodoVM{}, "main")` | `register!(TodoVM, "main")` | `register(new TodoVM(), "main")` |
| 元数据来源 | `otp gen`（`go/ast`）生成胶水 | 过程宏，编译期展开，**不需要 gen** | asc transform |
| native 调试 | 有 | 有 | 无 |

### 同一个 ViewModel，三种写法

**Go（mygo-dsl 风格的普通结构体，无需嵌入任何类型）**

```go
type TodoVM struct {
	Query string                    // v-model="query"
	Items []Item                    // v-for
	Status string `mgv:",readonly"` // 只读，仅插件写入

	store Store                     // 未导出：不进入状态
}

func (vm *TodoVM) Add()                  { /* … */ }
func (vm *TodoVM) Remove(i int)          { /* … */ }
func (vm *TodoVM) OnQueryChanged()       { /* … */ }
func (vm *TodoVM) Remaining() int        { /* 计算属性 */ }
func (c Item) Overdue() bool             { /* 元素计算字段，模板 item.overdue */ }

func init() {
	ot.Register(func(h *ot.Host) *TodoVM { return &TodoVM{store: sqliteStore(h.DB)} }, "main")
}
```

**Rust**

```rust
use opentools::prelude::*;

#[derive(ViewModel, Default)]
struct TodoVM {
    #[mgv(model)] query: String,
    items: Vec<Item>,
    #[mgv(readonly)] status: String,
    #[mgv(skip)] store: Option<Store>,
}

#[vm]
impl TodoVM {
    fn on_query_changed(&mut self) { /* … */ }
    pub fn add(&mut self, cx: &mut Ctx) { /* … */ }
    pub fn remove(&mut self, cx: &mut Ctx, i: usize) { /* … */ }
    pub fn remaining(&self) -> usize { /* 计算属性 */ }
}

register!(TodoVM, "main");
```

**TypeScript（AssemblyScript）**

```ts
@viewModel
class TodoVM extends VM {
  @model query: string = "";
  items: Item[] = [];
  @readonly status: string = "";

  onQueryChanged(): void { /* … */ }
  add(): void { /* … */ }
  remove(i: i32): void { /* … */ }
  get remaining(): i32 { /* 计算属性 */ }
}
register(new TodoVM(), "main");
```

三者发给界面的状态与接受的动作**完全相同**（`query`、`items`、`status`、`remaining`；动作 `add`、`remove`）。

## 4. 命名规则（所有语言必须一致）

规范化函数 `lowerCamel(name)`，用于成员名（字段、方法、元素计算字段）：

1. 把 `snake_case`、`kebab-case`、`Pascal`/`camel` 统一拆成“词”；
2. 对连续大写字母的一段（缩写）：如果后面紧跟小写字母，缩写的**最后一个字母归下一个词**，其余转小写；否则整段转小写；
3. 首词全小写，后续词首字母大写，其余小写（缩写后面的词保持其首字母大写）。

| 输入 | 输出 |
|---|---|
| `OpenAtLogin`、`open_at_login` | `openAtLogin` |
| `URL` | `url` |
| `HTTPServer` | `httpServer` |
| `ID`、`id` | `id` |
| `IPv4Addr` | `iPv4Addr` |
| `Query` | `query` |

其他规则：

- 两个成员规范化后重名 → **生成期报错**，指出两处位置；
- 保留名不可用作成员名：`toggle`、`emit`、`t`、`len`、`range`、`icon`、`theme`、`prev`、`ans`、`sum`、`avg`；
- 元素计算字段与元素的同名字段冲突 → 报错；
- 以上规则写成 `sdk/spec/naming.json`（输入→输出的测试向量，数百条），**每个 SDK 的生成器与 mygo-dsl 的反射实现都要通过它**。mygo-dsl 实现完成后需要逐条核对本规则与其实际行为（目前依据的是其设计文档里的三个例子，细节待核实）。

## 5. 可移植的 ViewModel（仅 Go）

因为 SDK 选择“普通结构体、标签键 `mgv`、命名规则相同”，**一份 Go 的 ViewModel 逻辑可以同时被 mygo 应用与 openTools 插件使用**：

```
vm/todo.go           纯逻辑 ViewModel（不 import mygo、ui、ot）；外部依赖通过接口注入
cmd/app/main.go      mygo 应用：dsl.Load(..., dsl.WithViewModel("main", todo.New(realStore)))
plugin/main.go       openTools 插件：ot.Register(func(h *ot.Host) *todo.VM { return todo.New(sqliteStore(h.DB)) }, "main")
```

约束：

- ViewModel 里不引用 `ui.*`、`mygo.*`、`ot.*`；需要焦点、列表状态、剪贴板等宿主能力的，经**接口**注入，两边各给一个实现。
- `ui.Handle`、`ui.ListState` 这类宿主类型不可移植，用 §2 对应的 `ot.Handle`/`ot.ListState` 通过构建标签或薄包装隔离。
- 模板里使用了 mygo-dsl 的“带参函数”时不可直接移植，见 §2 的替代做法。
- 价值：例如 openDitto 迁移成 `clipboard-history` 插件时，面板的状态与动作逻辑可以直接复用。其他语言只共享概念，不共享代码。

## 6. 变更跟踪规范（语言无关）

每个 SDK 必须实现同一套行为，细节见 [14 §3](14-sdk.md)，规范化为：

| 规则 | 内容 |
|---|---|
| 提交时机 | 每个顶层处理器（动作、`On…`、异步回调）返回后提交一次；`Flush()` 可提前提交 |
| 快照 | 每个状态成员（字段、计算属性、元素计算字段）保留上次已提交的序列化值或其哈希 |
| 补丁 | 与快照不同的成员合并为**一个** `state_set`，语义为 JSON Merge Patch（RFC 7386，`null` 删除键）；数组整体替换，带键的数组元素按键增删改 |
| 回声抑制 | 来自界面的 `change` 事件先写入字段和快照，再调用 `On<字段>Changed`，不会回推 |
| 只读成员 | `readonly` 字段收到界面的 `change` 时忽略并记录警告 |
| 计算属性 | 提交前重算；顺序固定为“字段 → 元素计算字段 → 计算属性”；不得有副作用（`otp check` 静态检查 `ot.*` 调用） |
| `manual` | 不参与自动比较，仅在 `Touch(name)` 时提交 |
| 错误 | 处理器 panic/异常不会终止实例：回滚本次处理器对快照的更新，向宿主日志报告，界面保持上一次状态 |
| 类型 | 见下表 |

类型映射：

| 状态类型 | JSON | 说明 |
|---|---|---|
| 字符串、布尔 | string、bool | |
| 整数（≤ 32 位） | number | |
| 64 位整数 | number | 超过 2^53 的值在序列化时**报错**，建议这类 ID 用字符串 |
| 浮点 | number | `NaN`/`Infinity` 报错 |
| 列表 / 数组 / 切片 | array | 元素类型同样受限 |
| 映射（键为字符串） | object | 键顺序不保证 |
| 结构体 | object | 嵌套即命名空间 |
| 可空 / 可选 | 值或 `null` | Go 指针、Rust `Option`、AS 可空类型 |
| 枚举 | string | 取枚举名 |
| 时间 | number | 毫秒时间戳 |
| 二进制 | 不允许 | 大对象改用句柄（`ot.fs` 私有目录路径）|
| 函数、通道、含环结构 | 不允许 | 生成期报错 |

## 7. 规范与一致性套件

位置 `sdk/spec/`，所有语言共用：

| 内容 | 用途 |
|---|---|
| `naming.json` | §4 的命名向量 |
| `types.json` | §6 的类型映射向量（含越界、`NaN` 等失败用例） |
| `sequences/*.json` | **事件序列**：给定一组 ViewModel 的元数据与一串输入事件（`enter`、`change`、`action`、`component.mount`、异步完成…），期望 SDK 发出的 `call`/`state_set`/`results`，逐条比较 |
| `conformance-plugin/` | 每个 SDK 各自实现一个**固定的一致性插件**：计数器、带键列表、嵌套结构体、只读字段、计算属性与元素计算字段、异步回调、组件实例、错误回滚 |

运行：`otp sdk-conformance <plugin.wasm>`——语言无关，加载各语言编译出的 wasm，用假宿主回放序列并比对。一级支持语言必须 100% 通过，CI 作为门禁；任何约定变更都先改套件，再改各语言实现。

## 8. Host API 的单一来源（IDL）

`sdk/idl/host.api.json` 以机器可读的形式描述 [06](06-host-api.md) 的全部宿主方法：命名空间、方法名、参数与返回的 JSON Schema、同步/异步、所需权限、引入版本、是否可在后台插件使用。由它生成：

| 产物 | 说明 |
|---|---|
| 各语言的类型化 `ot.*` 绑定 | 避免每个 SDK 手写一遍，保证方法名、参数、权限一致 |
| `otp check` 的“方法 → 权限”表 | 用来审计插件实际调用的方法与声明的权限是否匹配 |
| `ottest` 假宿主的桩 | 参数校验、权限检查与真实宿主共用同一份规则 |
| 06 的方法表 | 以后由 IDL 生成，不再手写，避免文档与实现漂移 |

示例条目：

```json
{ "ns": "net", "method": "fetch", "async": true, "permission": "net:<host>",
  "since": 1, "background": true,
  "params": { "url": "string", "method": "string?", "headers": "map<string,string>?", "body": "bytes?", "timeoutMs": "int?" },
  "result": { "status": "int", "headers": "map<string,string>", "body": "bytes" } }
```

## 9. Builder API：所有语言的最底层

“字段标签、宏、装饰器”最终都只是自动写下面这个 API。它也是**没有宏或代码生成的语言**（C、C++、Zig 等）和**想完全手写**的人使用的接口，也是新语言接入的最小目标：

```go
// Go 示例；其他语言结构相同
d := ot.Define("main")
d.Field("query", &vm.Query, ot.Model)
d.Field("items", &vm.Items)
d.Field("status", &vm.Status, ot.ReadOnly)
d.Computed("remaining", func() any { return vm.Remaining() })
d.Action("add", func(args ot.Args) { vm.Add() })
d.Action("remove", func(args ot.Args) { vm.Remove(args.Int(0)) })
d.OnChanged("query", func() { vm.OnQueryChanged() })
d.OnEnter(func(e ot.Enter) { vm.OnEnter(e) })
ot.Register(d)
```

宏/生成器的职责就是从类型定义生成这几行，并在生成期做校验（重名、类型不可序列化、带参有返回值的方法等）。

## 10. Schema-first（可选）

不想依赖某语言的宏或生成器、或团队里多种语言并存时，可以先写 `vm.schema.json`（也可由代码模式导出），再生成各语言的骨架：

```
otp gen --schema vm.schema.json --lang rust|go|ts   # 生成类型定义与处理器桩（Builder 调用）
otp gen --export                                    # 从现有代码导出 vm.schema.json（供 otp check、预览使用）
```

模板与 mock 的校验始终基于同一份 `state.schema.json`，所以不论 code-first 还是 schema-first，界面侧体验一致。

## 11. 语言矩阵

| 语言 | 级别 | 工具链 | 元数据 | native 调试 | 测试 | 说明 |
|---|---|---|---|---|---|---|
| Go（标准 Go / TinyGo） | **一级** | `otp build`（TinyGo 或 Go） | `otp gen` | 有 | `go test` + `ottest` | 与 mygo-dsl 体验最近；可移植 ViewModel（§5） |
| Rust | **一级** | `cargo` + `wasm32-wasip1` | 过程宏 | 有 | `cargo test` + `opentools-test` | 体积与内存最小，适合后台插件 |
| TypeScript（AssemblyScript 子集） | **一级，受限** | `asc` + transform | transform | 无 | 在 Node 里加载 wasm + `@opentools/sdk/testing` 假宿主 | **不是完整 TypeScript**（[14 §10](14-sdk.md)）；待确认是否需要完整 TS |
| Zig、C、C++（wasi-sdk） | 二级（社区） | 各自 | 手写 Builder API | 无 | `otp test` 场景测试 | 官方提供规范、IDL 与一致性套件，运行时由社区实现 |
| Swift（SwiftWasm）、Kotlin、C#（.NET） | 候选，**不推荐** | — | — | — | — | 运行时/标准库体积大，不适合 KB～MB 量级的插件 |
| Python、JavaScript、Lua | **不提供** | — | — | — | — | 需要把解释器打进每个插件或在宿主里内置（QuickJS 方案已否决） |

所有语言共享的、不依赖语言的测试手段：`otp test` 的**场景测试**直接加载 `plugin.wasm`，因此任何语言都可以写场景测试；`otp sdk-conformance` 用于 SDK 作者。

## 12. 接入一门新语言（二级）

最小实现清单：

| # | 内容 | 规模（估计） |
|---|---|---|
| 1 | ABI 绑定：`ot_alloc` / `ot_free` / `ot_on_*` 导出；`call` / `result` / `state_set` / `results` / `log` 导入 | 100～200 行 |
| 2 | JSON 编解码（或用该语言已有的小型库） | 0～500 行 |
| 3 | Builder API（§9）：成员表、快照、差异、批量提交 | 400～800 行 |
| 4 | 事件分发：`enter`、`search`、`action`、`change`、宿主事件、`done` 回调、组件实例 | 200～400 行 |
| 5 | 从 IDL 生成类型化 `ot.*` | 生成器模板 |
| 6 | 一致性插件，跑通 `otp sdk-conformance` | 200～400 行 |
| 7 | `otp init -t <lang>` 模板与构建脚本 | 模板 |

估计总量 1.5k～3k 行（含测试），**不含**宏/代码生成（可后补）。数字为估算，非承诺。

## 13. 开发体验对照

| 能力 | Go | Rust | TS（AS） | 二级语言 |
|---|---|---|---|---|
| 同一份 ViewModel 驱动模板、预览、`otp check` | ✓ | ✓ | ✓ | ✓（Builder） |
| 改字段自动更新界面 | ✓ | ✓ | ✓ | ✓ |
| `otp dev` 热重载、控制台、`otp emit` | ✓ | ✓ | ✓ | ✓ |
| native 后端断点调试 | ✓ | ✓ | ✗ | ✗ |
| 语言内单元测试直接 new 一个 ViewModel | ✓ | ✓ | 受限 | 视语言 |
| 场景测试（wasm） | ✓ | ✓ | ✓ | ✓ |
| 编译期校验（重名、不可序列化、带参返回） | `otp gen` | 宏 | transform | 手写时无 |

## 14. 里程碑与验收

| 阶段 | 内容 |
|---|---|
| M2 | `sdk/spec`（命名、类型向量）、`sdk/idl/host.api.json`、`otp sdk-conformance`、Go SDK（list 模式 ViewModel、Builder API）；**与 mygo-dsl 逐条核对命名规则** |
| M3 | Go SDK 的 dsl ViewModel、组件 ViewModel；Rust SDK（宏）；TS（AS）SDK（list + dsl）；一致性套件扩展到组件序列 |
| M4 | Schema-first 工具；`opentools-test`（Rust）、TS 假宿主发布；二级语言接入指南与样例（Zig 或 C） |

验收：

- 同一个待办 ViewModel 分别用 Go、Rust、TS 写出，三者对同一事件序列发出的状态补丁与接受的动作**完全一致**（由一致性套件判定）。
- 命名向量在三种语言的生成器与 mygo-dsl 的实现上通过率 100%。
- mygo-dsl 风格的 Go ViewModel（不含带参函数）**无需改动**即可在插件里注册使用（§5 的示例跑通）。
- 带参且有返回值的方法、不可序列化字段在各语言的生成/宏阶段给出一致的错误（同一错误码与文案）。

## 15. 风险与待确认

| 项 | 说明 |
|---|---|
| mygo-dsl 实现与设计文档的差异 | 命名规则、标签集合、`ListState` 等以其实际实现为准，需在其 M2 前后做一次对照，并把差异记录进 `naming.json` 与 §2 |
| 一致性套件的维护成本 | 每个新约定都要先写向量；用代码审查约束“先改套件再改实现” |
| Rust 过程宏的编译时间与调试难度 | 宏只做元数据生成，逻辑放在普通库里；提供 `cargo expand` 的排查说明 |
| AssemblyScript 的能力上限 | 见 [14 §10](14-sdk.md)；若要完整 TypeScript 需要 JS 引擎，属于重新评估 QuickJS |
| 二级语言质量参差 | 一致性套件通过才允许标注“兼容”；市场对使用二级语言的插件不做额外审核，但可显示所用 SDK 与一致性通过状态 |
| 多语言带来的文档与示例成倍增加 | 示例按“同一个待办 ViewModel”写成三语对照，文档以规范为主、语言页为辅 |
