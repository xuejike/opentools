# 14 插件 SDK（Go / TypeScript）与 MVVM 编程模型

SDK 把 [04](04-wasm-abi.md) 的 wasm 接口整个封装起来：作者**不接触** `ot_alloc`、JSON 编解码、`call/result`、`state_set`，只写一个 ViewModel：**导出字段是状态，方法是动作，改字段界面自动更新**。体验对齐 [mygo-dsl 的 ViewModel 约定](../../opentools/openspec/changes/extract-gui-dsl/design.md)（约定优于配置），所以写宿主界面和写插件界面是同一套心智。

- Go SDK：`github.com/xuejike/opentools/sdk/go`（标准 Go 与 TinyGo 都能构建，dev 时可 native 断点调试，见 [12](12-local-dev-workflow.md)）。
- Rust SDK：`opentools` crate（过程宏，无需代码生成）。
- TS SDK：`@opentools/sdk`，**面向 AssemblyScript（TypeScript 语法子集）**，不是完整 TypeScript，限制见 §10。
- **语言无关的 ViewModel 规范、与 mygo-dsl 的逐项对照、各语言写法、一致性套件、新语言接入，见 [15](15-sdk-languages.md)。**
- 两套 SDK 的概念、命名与行为一一对应；底层事件 API（`OnEnter`、`ot.Net.Fetch` 等）保留为逃生口。

## 1. 分层

```
你的代码：ViewModel / 组件 ViewModel / logic/（纯逻辑）
    │  约定：字段=状态，方法=动作，On<事件>=回调
SDK API 层   ot.VM、ot.Comp、ot.DB、ot.Net、ot.Clipboard …（类型化的 ot.* 封装）
SDK 运行时   事件分发、状态快照与差异、批量提交、异步句柄→回调、组件实例表
生成的胶水   otp gen 产出：字段表、动作表、序列化代码（无运行时反射）
ABI 绑定     ot_alloc / ot_on_* 导出，call / result / state_set 导入（04）
```

用户代码只依赖最上两层；ABI 变化只影响最下两层，SDK 小版本升级即可兼容。

## 2. ViewModel 约定

| 你写的 | 含义（Go） | 含义（TS/AS） |
|---|---|---|
| 导出字段（`Query string`） | **状态**，名字转 lowerCamel（`query`）供模板绑定；基本类型、切片、`map[string]T`、结构体均可（可 JSON 化） | 公开属性（`query: string`） |
| 字段标签 `ot:"model"`（可省略） | 模板用 `v-model` 绑定时，界面修改会写回该字段并触发 `On<字段>Changed` | `@model` |
| 字段标签 `ot:"-"` | 不暴露 | `@hidden` |
| 字段标签 `ot:"manual"` | 大字段：不参与自动差异，需要时 `vm.Touch("Tree")` | `@manual` |
| 未导出字段 / `private` | 内部状态，不进入状态树 | `private` 成员 |
| 无返回值的方法（`Add()`、`Remove(i int)`） | **动作**，模板 `@click="remove(i)"` 直接调用；参数按位置从 JSON 还原 | 同 |
| 无参且返回单个值的方法（`Remaining() int`） | **计算属性**（见 §4），状态键 `remaining` | `get remaining(): i32` |
| `On<字段>Changed()` | 该字段被**界面**修改后回调（插件自己改字段不触发，避免回环） | `on<字段>Changed()` |
| 生命周期：`OnEnter(e)`、`OnExit()`、`OnShown()`、`OnHidden()` | 功能被触发、面板隐藏/显示 | 同 |
| 宿主事件：`OnClipboardChange(ev)`、`OnShortcut(name)`、`OnTimer(name)` | 约定 `On<事件名>`，需要对应权限/声明 | 同 |
| `list` 模式：`OnSearch(q) []ot.Result`、`OnSelect(id)` | 返回值即 `results()` | 同 |
| 其他有参且有返回值的方法 | **编译期报错**（模板不能调用插件函数，原因见 [05](05-plugin-ui.md)） | 同 |

命名规则（`OpenAtLogin → openAtLogin`、`URL → url`）与标签键 `mgv` 与 mygo-dsl 一致，细节与差异见 [15 §2、§4](15-sdk-languages.md)。VM 可以是**不嵌入 `ot.VM` 的普通结构体**（mygo-dsl 风格），宿主能力经构造函数注入。

注册：`ot.Register(&TodoVM{}, "main")`，第二个参数是 `<template name>`；`list` 功能用 `ot.RegisterFeature("quick", &QuickVM{})`。只有一个 ViewModel 时可省略名字。

### Go 示例（待办，dsl 模式）

```go
package main

import "github.com/xuejike/opentools/sdk/go/ot"

type Item struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type TodoVM struct {
	ot.VM                  // 嵌入：提供 Host 访问（DB、Net、Clipboard…）、Emit、Touch

	Query string           // 状态；模板 v-model="query"
	Items []Item           // 状态；模板 v-for / <list source="items">
}

func (vm *TodoVM) OnEnter(e ot.Enter) { vm.Items = loadItems(vm.DB) }

func (vm *TodoVM) Add() {
	if vm.Query == "" { return }
	vm.Items = append(vm.Items, Item{ID: ot.NewID(), Title: vm.Query})
	vm.Query = ""
	saveItems(vm.DB, vm.Items)
}

func (vm *TodoVM) Remove(i int) {
	vm.Items = append(vm.Items[:i], vm.Items[i+1:]...)
	saveItems(vm.DB, vm.Items)
}

func (vm *TodoVM) Remaining() int { return countUndone(vm.Items) } // 计算属性

func init() { ot.Register(&TodoVM{}, "main") }
func main() {}              // reactor 模式，不执行
```

对应模板里直接写 `{{ remaining }}`、`@click="remove(i)"`、`v-model="query"`。没有任何 `state_set`、JSON、事件分发代码。

### TS 示例（AssemblyScript）

```ts
import { VM, Enter, register, newId } from "@opentools/sdk";

class Item { id: string = ""; title: string = ""; done: bool = false; }

@viewModel
class TodoVM extends VM {
  query: string = "";
  items: Item[] = [];

  onEnter(e: Enter): void { this.items = loadItems(this.db); }

  add(): void {
    if (this.query == "") return;
    const it = new Item(); it.id = newId(); it.title = this.query;
    this.items.push(it);
    this.query = "";
    saveItems(this.db, this.items);
  }

  remove(i: i32): void { this.items.splice(i, 1); saveItems(this.db, this.items); }

  get remaining(): i32 { return countUndone(this.items); }
}

register(new TodoVM(), "main");
```

`@viewModel` 等装饰器由 `@opentools/sdk/transform`（asc 编译期转换）识别并生成胶水代码，不是运行时反射。

## 3. 状态同步：改字段，界面自动更新

每个**顶层处理器**（动作、`On…` 回调、异步回调、`list` 的 `OnSearch`）返回后，运行时做一次提交：

1. 对每个导出字段与计算属性，序列化后与“上次已提交的快照”比较（先比哈希，再必要时比内容）。
2. 把有变化的键合成**一个** `state_set` 补丁发出（同一次处理里改十次，也只发一次）。
3. 更新快照。

| 细节 | 说明 |
|---|---|
| 来自界面的修改 | `change` 事件到达时先更新字段与快照，再调 `On<字段>Changed`，所以不会把同一个值回推给界面 |
| 数组差异 | 元素有 `id`（或标签 `ot:"key=ID"`）时按键做增删改补丁，否则整体替换；补丁格式与 [05](05-plugin-ui.md) 的 `state_set` 协议一致 |
| 大字段 | 标 `manual` 的字段不自动比较，调用 `vm.Touch("Tree")` 才提交；用于树视图的几十万节点等 |
| 中途刷新 | `vm.Flush()` 立即提交当前变化（进度条这类需要中间状态的场景） |
| 上限 | 单次补丁 ≤ 4 MB；超出报错并提示改用 `manual` 或分页 |
| 开销 | 差异成本与“被改动字段的大小”成正比（未改动字段只比哈希）；目标：1000 项列表改一项 ≤ 2 ms（待实测） |

## 4. 计算属性

方法 `Remaining() int` 这类“无参且有返回值”的方法是计算属性：每次提交前自动重算（只在处理器之后，**不是每帧**，也不在界面渲染路径里），变化才推送。它解决“派生值不用手动写进状态”，同时不违反“渲染帧不进入 wasm”。模板里用它就像用普通变量：`{{ remaining }}`。

不依赖外部状态的纯函数式计算属性可以安全地被重复调用；SDK 不保证调用次数，**不要在里面做 IO**（`otp check` 会对其中调用 `ot.*` 报错）。

## 5. 异步与宿主能力

宿主能力在 VM 上是类型化的属性：`vm.DB`、`vm.Net`、`vm.Clipboard`、`vm.System`、`vm.Timer`、`vm.Shortcut`、`vm.Window`、`vm.Text`、`vm.Log`，对应 [06](06-host-api.md)；权限未声明时在 `otp check` 阶段就报错。

| | Go | TS（AS） |
|---|---|---|
| 同步调用 | `rows := vm.DB.Query(sql, args...)` | `this.db.query(sql, args)` |
| 异步调用（网络、文件） | 闭包回调 `vm.Net.Fetch(req, func(r ot.FetchResp, err error) { … })`，回调返回后自动提交状态 | **方法名回调**（AS 暂不支持捕获局部变量的闭包）：`this.net.fetch(req, "onWeather")`，同名方法 `onWeather(r: FetchResp, err: Err \| null): void` |
| 错误 | `error`，类型可断言 `ot.IsPermissionDenied(err)` | `Err` 对象，`code` 字段（`permission_denied` 等） |
| 并发 | 单线程协作式；TinyGo 的 goroutine 在 reactor 模式下行为需 M2 验证，**文档只承诺回调写法** | 无 |

## 6. 组件：把界面片段封装成“模板 + ViewModel”

模板声明、命名空间、可见范围、约束见 [05 的“插件自定义组件”](05-plugin-ui.md#插件自定义组件)。这里讲代码一侧。

| 组件类型 | 写什么 |
|---|---|
| 无逻辑的组合组件 | 只写 `<component name="item" props="…" emits="…">` 模板，无需任何代码 |
| 有逻辑/本地状态的组件 | 模板 + 组件 ViewModel（`ot.Comp`），按**短名**绑定 |

```go
// 组件 todo:item 的 ViewModel（可选）
type ItemComp struct {
	ot.Comp

	Title string `ot:"prop"`   // props：宿主把调用处的属性值写入，只读
	Done  bool   `ot:"prop"`
	Index int    `ot:"prop"`

	Hover bool                 // 无标签的导出字段：组件本地状态，仅这个实例可见
}

func (c *ItemComp) Toggle()                { c.Emit("toggle", c.Index) } // 事件发给使用处的 @toggle
func (c *ItemComp) OnPropsChanged()        {}                             // props 变化后
func (c *ItemComp) OnMount()               {}
func (c *ItemComp) OnUnmount()             {}

func init() { ot.RegisterComponent("item", func() ot.Comp { return &ItemComp{} }) }
```

- 有 ViewModel 时，`props` 与 `emits` 由代码推出（字段标签与 `Emit` 调用），模板的 `<component>` 里可以不再重复写（写了则必须一致，`otp check` 比对）。
- **实例**：组件第一次在界面中出现时，宿主投递 `component.mount`，SDK 创建实例；props 变化投递 `component.props`；消失时 `component.unmount`，SDK 释放实例。实例以“父路径 + `key`”标识（`v-for` 时请写 `:key`）。
- **状态隔离**：组件本地状态保存在宿主状态树中**该实例的子树**（`$c/<实例ID>`），模板里直接用字段名；不同实例互不可见，也不能读写父级状态。
- **动作路由**：组件模板里的 `@click="toggle"` 路由到该实例的方法（ABI 的动作事件带 `target=实例ID`）。
- **限额**：每个插件有状态的组件实例 ≤ 200 个，每个实例状态 ≤ 16 KB；大列表请用无状态的组合组件（加载期展开，没有实例）。

## 7. 生成的胶水代码

`otp gen` 读取 ViewModel / 组件定义，生成：

| 产物 | 内容 |
|---|---|
| `zz_ot_glue.go` / `ot_glue.ts` | 字段表、动作表（参数类型）、计算属性表、序列化/反序列化代码、`init` 里的注册；**无运行时反射**，TinyGo/AS 下体积可控 |
| `ui/state.schema.json` | 状态键与类型、动作名与参数，供 `otp check` 校验模板、供预览用 |
| `ui/mock.json`（首次生成骨架） | 示例状态；每个 props 组件在 `components` 段生成示例条目 |
| 组件 props/emits 清单 | 供 `otp check` 校验调用处 |

- Go 用 `go/ast` 解析；TS 用 AssemblyScript 编译器 transform。`otp dev` / `otp build` / `otp test` 会自动重新生成；模板里的 `//go:generate otp gen` 方便只用 `go` 命令的人。
- 生成文件加入 `.gitignore`，CI 里 `otp build` 会重新生成。
- 校验：有参且有返回值的方法、不可 JSON 化的字段类型（函数、`chan`、含循环引用）、保留名冲突，都在生成阶段报错并给出文件:行:列。

## 8. 与测试、调试的关系

- **同一份 VM 代码跑在 native 与 wasm 两个后端**，所以 `go test` 里可以直接 new 一个 VM，调用 `vm.Add()`，再断言字段，不需要任何宿主（[11](11-dev-mode.md)、[12](12-local-dev-workflow.md)）。
- `ottest` 假宿主接受 VM：`h := ottest.New(t, &TodoVM{})`；`h.Enter(...)`、`h.Set("query", "买牛奶")`（模拟界面 v-model，会触发 `OnQueryChanged`）、`h.Action("add")`；`h.State()` 返回**界面实际收到的状态树**（经过差异与补丁合并之后），`h.Calls()` 返回对 `ot.*` 的调用序列，`h.Mount("item", props)` 测试组件。
- Go 的断点调试走 native 后端；TS（AS）只能在 wasm 下用日志、时间线、状态树调试，见 §10。
- `otp dev` 的控制台里，状态树视图直接对应 VM 字段，改值等于模拟界面修改。

## 9. 版本与兼容

| 项 | 规则 |
|---|---|
| SDK 版本 ↔ `apiVersion` | SDK 声明支持的 ABI 范围；`otp build` 把 `apiVersion` 写入清单；SDK 小版本只增不破 |
| 约定变更 | 约定表（§2）的语义视为 API，破坏性改动只在 SDK 大版本，并提供 `otp migrate` |
| 逃生口 | 底层事件 API（`ot.OnEnter` / `ot.Net.Fetch` 等）长期保留，两种风格可以混用（一个插件里 ViewModel 与底层处理器并存） |

## 10. TypeScript SDK 的现实：它是 AssemblyScript

wasm 里不能直接跑 TypeScript。此前评估过“内置 QuickJS 运行时”的方案并**否决**（资源占用与复杂度），所以 TS SDK 的实现路径是 **AssemblyScript**：TypeScript 语法的一个子集，直接编译成 wasm。要诚实地知道它不是完整 TypeScript：

| 你熟悉的 TS 特性 | AssemblyScript 的现状 | SDK 的应对 |
|---|---|---|
| 类型系统 | 静态、严格；有 `i32/f64/bool/string`，没有 `any`，联合类型很有限 | 约定使用具体类型；VM 字段类型受限于可 JSON 化的子集 |
| `async/await`、`Promise` | 不支持 | 异步用“方法名回调” |
| 闭包 | 不能捕获局部变量（以当前版本为准，需实测） | 回调以方法名字符串分发；组件与处理器不依赖闭包 |
| 装饰器 | 只有编译器内置的几个；自定义装饰器需要 transform | SDK 提供 transform，`@viewModel` 等由它消费 |
| npm 生态 | 普通 JS 包不能用，只有 AssemblyScript 库 | 业务逻辑尽量自带，标准库精简但有 `Map/Set/Array/String` |
| 反射、`JSON.parse` 到类实例 | 无反射 | 胶水代码在编译期生成序列化 |
| 调试 | 没有 native 后端 | 日志、时间线、状态树、场景回放；source map 在终端报错里映射到 `.ts` |

定位：给熟悉 TS 语法、逻辑不复杂的前端开发者；复杂逻辑、高频后台插件、需要成熟库的，推荐 Go（TinyGo）或 Rust。**如果你要的是完整 TypeScript 语义（Promise、闭包、npm 生态），就必须有 JS 引擎，也就意味着重新评估 QuickJS 方案**，这是 §13 里待你确认的一项。

## 11. 资源与体积

| 项 | 目标 / 说明 |
|---|---|
| Go（TinyGo）空插件 | 数百 KB 量级；标准 Go 为数 MB（见 [08](08-plugin-development.md)） |
| 胶水与运行时 | 目标 ≤ 50 KB（TinyGo）；无反射，不引入 `encoding/json`（SDK 自带轻量编解码） |
| 提交开销 | 每次处理器返回做一次快照比较；大字段用 `manual`；差异成本见 §3 |
| 实例内存 | SDK 自身常驻 < 1 MB（目标，待实测）；组件实例按 §6 的限额 |

## 12. 里程碑

| 阶段 | 内容 |
|---|---|
| M2 | Go SDK：ABI 绑定、运行时、**`list` 模式 ViewModel**（`OnSearch`/`OnSelect`/`OnEnter`）、底层事件 API、`otp gen`（Go）、`ottest` 接入 VM；**AssemblyScript 可行性验证**（closure/装饰器/transform/体积/调试） |
| M3 | Rust SDK（宏）；Go SDK：**dsl 模式 ViewModel**（自动差异、计算属性、`On<字段>Changed`、`manual`/`Touch`/`Flush`）、**组件 ViewModel**（mount/props/unmount、本地状态、`Emit`）；TS（AS）SDK：list + dsl 的 ViewModel |
| M4 | TS（AS）SDK 的组件 ViewModel；`otp migrate`；SDK 文档站与模板完善 |

## 13. 验收与待确认

验收：

- 待办示例（§2）**≤ 60 行**（不含模板），不出现 JSON、`state_set`、事件分发或内存操作。
- 同一份 VM 在 native 与 wasm 下，场景测试结果一致。
- 改一个字段、一个动作内改多处，界面只收到一次补丁；`v-model` 回写不产生回声。
- 有参有返回值的方法、不可序列化字段在 `otp gen` 阶段被明确拒绝。

待确认：

| 项 | 说明 |
|---|---|
| TS 要不要完整 TypeScript | 完整 TS 需要 JS 引擎（重开 QuickJS 评估）；否则 TS SDK 就是 §10 的 AssemblyScript 子集 |
| AssemblyScript 的闭包与装饰器 | M2 可行性验证；不行时降级为“基类 + 手写注册表”的更啰嗦写法 |
| TinyGo 下的 goroutine/`reflect` | 影响 Go 异步写法与生成策略，M2 验证 |
| 组件 ViewModel 的 ABI 细节 | `component.mount/props/unmount`、`target` 字段，见 [04](04-wasm-abi.md) 草案 |
| 计算属性的重算频率 | 每个处理器后全量重算是否够快，必要时增加依赖追踪（M3 实测） |
