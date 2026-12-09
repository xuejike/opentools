# 12 TypeScript 插件开发方案

前端开发者是最大的潜在作者群，所以 **TypeScript 是一等公民**：不要求他们安装 Go/Rust 工具链，不要求理解 WASM，用熟悉的 `npm` + TS 就能写、调、测、发。本文定义方案；通用流程（dev 模式、场景测试、发布）见 [08](08-plugin-development.md) 与 [11](11-dev-mode.md)，本文只写 TS 特有的部分。

## 1. 方案选择

插件必须是 WASM（既定决策），但 TS 不能直接变成 WASM。可选路径：

| 方案 | 做法 | 优点 | 缺点 | 结论 |
|---|---|---|---|---|
| **A. 共享 JS 运行时** | 宿主内置 QuickJS（编译为 wasm 的 `ot-js` 运行时）；插件只带打包好的 `main.js` | 写 TS 就行，无需编译 wasm；插件包小（KB 级）；运行时只编译一次，所有 JS 插件共用；沙箱仍是 wasm | 解释执行，性能低于 TinyGo/Rust；每个 JS 插件实例有运行时基线内存 | **采用，作为 TS/JS 的默认路径** |
| B. AssemblyScript | TS 语法子集编译为 wasm | 产物小、快 | 不是真 TS：无闭包完整支持、无 npm 生态、类型系统不同 | 保留为可选，不作主推 |
| C. 每插件打包 QuickJS（Javy 风格） | 每个插件自带一份 JS 引擎 wasm | 无需宿主内置运行时 | 每个包 MB 级，重复编译与内存 | 否决（A 的劣化版） |
| D. WebView 模式 | 系统 WebView 跑前端页面 | 可用 React/Vue 全生态 | 资源占用高，违背低占用目标 | 仅作 M5 的可选 `web` 模式，见 [05](05-plugin-ui.md) |
| E. 宿主内嵌纯 Go JS 引擎（如 goja） | 在宿主进程里直接跑 JS | 简单、快启动 | 插件代码跑在宿主进程内，**失去 wasm 沙箱**与内存/超时硬限制 | 否决 |

决策：**方案 A**。界面仍由宿主用 `.mgv` 渲染，所以前端开发者不需要 React/Vue；`.mgv` 本身是 Vue 风格，Vue 开发者上手成本低。

## 2. 运行模型

```
plugin.json  (runtime: "js", main: "main.js")
     │
     ▼
宿主：共享 ot-js.wasm（QuickJS + 桥接层，一次编译、磁盘缓存）
     │  每个 JS 插件一个独立 wasm 实例（独立线性内存、独立限额）
     ▼
实例化 → 运行时读取插件 main.js → 执行顶层代码，注册处理器
     │
宿主事件 ──ot_on_*──▶ 运行时 ──调用 JS 处理器──▶ 微任务队列清空 ──▶ 返回
JS 调用 ot.* ──▶ 运行时 ──call/result──▶ 宿主（异步方法返回 Promise，done 事件时 resolve）
```

- 对宿主而言，JS 插件与其他 wasm 插件**用同一套 ABI**（[04](04-wasm-abi.md)），区别只是 `main` 是 JS 文件、模块由 `ot-js` 运行时提供。
- 权限、限额、超时、数据隔离与其他插件完全一致。
- 每次 `ot_on_*` 调用结束前，运行时会清空 Promise 微任务队列；仍在等待宿主异步结果的 Promise 保持挂起，结果到达（`done` 事件）时恢复执行。
- 一次调用超过超时仍会终止实例；JS 的死循环同样被打断。

### manifest 字段

```json
{
  "id": "dev.example.todo",
  "name": "待办",
  "version": "0.1.0",
  "apiVersion": 1,
  "runtime": "js",
  "main": "main.js",
  "sourcemap": "main.js.map",
  "memoryMB": 32,
  "permissions": ["db"],
  "features": [{ "code": "todo", "explain": "待办清单", "cmds": ["todo", "db"] }],
  "ui": { "mode": "dsl", "templates": ["ui/main.mgv"], "view": "main",
          "state": ["query", "items"], "actions": ["add", "remove"] }
}
```

`runtime` 取值：`wasm`（默认，`main` 为 wasm 文件）、`js`（`main` 为打包后的 JS）。

## 3. 项目模板（`otp init -t ts`）

```
my-plugin/
├─ plugin.json
├─ package.json            devDependencies：typescript、@opentools/sdk、vitest、eslint 配置
├─ tsconfig.json           target ES2022，strict，types 仅含 @opentools/sdk
├─ otp.toml                构建与 dev 配置
├─ src/
│  ├─ index.ts             入口：注册处理器
│  ├─ logic/               纯逻辑，不 import SDK 运行时，可在 Node 里直接测试
│  │  ├─ todo.ts
│  │  └─ todo.test.ts
│  └─ ot-env.d.ts          otp types 生成：状态键与动作名的类型（勿手改）
├─ ui/
│  ├─ main.mgv
│  └─ mock.json            预览示例状态
├─ tests/*.scenario.json   场景测试（见 11）
├─ dist/                   构建产物：main.js、main.js.map（不提交）
└─ .vscode/                tasks（dev/test/verify）、.mgv 高亮关联
```

构建：`otp build` **内置 esbuild**（esbuild 本身是 Go 写的，`otp` 直接链接其 Go API），所以**不需要 Node 也能打包**；类型检查与单元测试才需要 Node（`tsc`、`vitest`）。

| 步骤 | 工具 | 说明 |
|---|---|---|
| 打包 | 内置 esbuild | 入口 `src/index.ts` → 单文件 `dist/main.js`，目标 `es2020`，tree-shaking，release 时压缩；生成 source map |
| 类型检查 | `tsc --noEmit`（`otp check --types` 或 `npm run typecheck`） | 需要 Node；CI 里必跑 |
| 单元测试 | `vitest`（`npm test`） | 测试 `src/logic` 与处理器（SDK 的假宿主） |
| 产物检查 | `otp check` | 见 §8 |

## 4. SDK：`@opentools/sdk`

npm 包，包含类型声明和一个很薄的运行时封装（真正的桥接在宿主的 `ot-js` 里，SDK 在打包时被内联为轻量 JS）。API 为**设计草案**，M2 实现时以实际为准。

### 4.1 `list` 模式示例

```ts
import { onEnter, onSearch, onAction, ot } from "@opentools/sdk";
import { toResults, urlFor } from "./logic/weather";

onEnter(async () => {
  await ot.window.setSubInput("输入城市，如：北京");
});

onSearch(async (query) => {
  if (!query) return [];                       // 返回值即结果列表，SDK 负责调用 results()
  try {
    const res = await ot.net.fetch({ url: urlFor(query), timeoutMs: 3000 });
    return toResults(res.json());
  } catch (e) {
    return [{ id: "err", title: "查询失败", desc: String(e) }];
  }
});

onAction("select", async (id: string) => {
  await ot.clipboard.writeText(id);
  await ot.window.hide();
});
```

要点：处理器可以是 `async`；`ot.*` 异步方法直接返回 `Promise`；`onSearch` 返回结果数组即可。

### 4.2 `dsl` 模式示例（含响应式状态）

前端开发者习惯“改数据，界面自动变”。SDK 提供 `reactive`：对象属性被修改时，在当前处理器结束前**合并为一次 `state_set` 补丁**。

```ts
import { onEnter, defineActions, reactive, ot } from "@opentools/sdk";
import { loadTodos, addTodo, removeTodo, view } from "./logic/todo";

const state = reactive({ query: "", items: [] as { id: number; title: string }[] });

onEnter(async () => {
  state.items = view(await loadTodos(ot.db));
});

// 动作名与参数类型由 ot-env.d.ts 约束，漏写或多写会在编译期报错
export default defineActions({
  async add() {
    if (!state.query.trim()) return;
    await addTodo(ot.db, state.query);
    state.query = "";
    state.items = view(await loadTodos(ot.db));
  },
  async remove(i: number) {
    await removeTodo(ot.db, state.items[i].id);
    state.items.splice(i, 1);           // 数组变更被识别为局部更新，仍只发一次补丁
  },
});
```

- `v-model="query"` 的用户输入会写回 `state.query`（并触发可选的 `onChange("query", ...)`）。
- `reactive` 只追踪 JSON 可表示的值；不要放函数、类实例、`Map`/`Set`。
- 不使用 Proxy 的环境（极端情况）可退回 `state.set({ ... })` 的显式 API，行为相同。

### 4.3 后台插件

```ts
import { onEvent, ot } from "@opentools/sdk";
onEvent("clipboard.change", async (ev) => {
  if (ev.concealed) return;
  await ot.db.exec("INSERT INTO clip(created, preview) VALUES (?, ?)", [Date.now(), ev.text]);
});
```

可行，但 JS 实例常驻有基线内存成本；**高频、长期常驻的后台插件（如剪贴板历史）建议用 TinyGo/Rust**，JS 后台插件仅限轻量场景。`otp check` 对 `runtime: "js"` 且声明了 `background` 的插件给出提示。

### 4.4 SDK 模块一览

| 模块 | 内容 |
|---|---|
| `@opentools/sdk` | `onEnter/onSearch/onAction/onChange/onEvent/onExit`、`ot.*`（类型化封装）、`reactive`、`defineActions`、`results` |
| `@opentools/sdk/testing` | 假宿主（与 Go 的 `ottest` 同语义），在 Node 里调用处理器并断言结果、状态、`ot.*` 调用 |
| `@opentools/sdk/types` | 事件、结果、权限名等类型；`otp types` 生成的 `ot-env.d.ts` 扩展它 |

## 5. 运行时环境（能用什么）

`ot-js` 是 QuickJS，**不是浏览器也不是 Node**。

| 类别 | 可用 | 不可用 |
|---|---|---|
| 语言 | ES2020+ 主要特性（async/await、模块打包后为单文件、可选链、BigInt、解构、类） | `Intl`（用 `ot.text.formatDate/formatNumber`）、`eval`/`new Function`（禁用，防注入）、动态 `import()` 外部地址 |
| 全局对象 | `console`（→ `ot.Log`）、`Promise`、`JSON`、`Date`、`Math`、`TextEncoder/TextDecoder`、`URL/URLSearchParams`、`structuredClone`、`queueMicrotask`、`crypto.randomUUID/getRandomValues`、`setTimeout/clearTimeout`（映射 `ot.timer`，最小 1 ms 由运行时调度，跨调用的定时器受后台/最小间隔限制） | `window`、`document`、DOM、`localStorage`、`XMLHttpRequest`、全局 `fetch`（用 `ot.net.fetch`，也可在 SDK 里选择性提供 `fetch` 薄包装）、`WebSocket`、`Worker` |
| Node API | 无 | `fs`、`path`、`child_process`、`Buffer`、`process`、`require` 等一律不可用；用 `ot.fs`、`ot.system`、`ot.net` |
| npm 依赖 | 纯 JS、无副作用依赖，如 `dayjs`、`lodash-es`、`zod`、`fuse.js`、`nanoid` | 依赖 Node/DOM/原生模块的库 |

以上清单以 M2 实测为准，并在 `otp check` 中固化为规则（§8）。

## 6. 本地开发流程（TS）

```
npm create @opentools/plugin my-plugin   # 等价于 otp init -t ts my-plugin；也可 npx otp init
cd my-plugin && npm install
npx otp dev          # 或 npm run dev
```

| 项 | 行为 |
|---|---|
| 热重载 | 内置 esbuild 增量构建，改一行 TS 到插件重载 **目标 < 300 ms**（无需编译 wasm，比 TinyGo/Rust 更快）；`.mgv` 变更走预览库热更新 |
| source map | dev 模式带 source map；运行时抛出的异常、控制台“时间线”与错误条直接显示 **TS 源文件:行:列**，不是打包后的位置 |
| `console.log` | 进入控制台日志面板与终端，带级别与来源文件 |
| 状态树 / 模拟触发 / 权限开关 / 假宿主 / 录制 | 与其他语言完全相同，见 [11](11-dev-mode.md) |
| 调试器 | QuickJS 没有 DevTools 协议，不提供断点调试；用日志、时间线、状态树、场景回放替代。可选的后续项：在 dev 模式下支持 `debugger` 语句暂停并打印调用栈（M4 评估） |

`otp.toml`（TS 模板）：

```toml
[build]
lang = "ts"
entry = "src/index.ts"
out = "dist/main.js"
target = "es2020"
sourcemap = true          # release 构建默认不随包发布 source map，除非 sourcemap = "ship"

[dev]
replay_enter = true
mem_mb = 32
timeout = "3s"
```

## 7. 测试

| 层级 | 工具 | 说明 |
|---|---|---|
| 单元 | `vitest`（Node） | `src/logic` 纯函数，不依赖 SDK 运行时 |
| 处理器 | `vitest` + `@opentools/sdk/testing` | 假宿主：`h.enter("todo")`、`h.search("x")`、`h.action("add")`；断言 `h.results()`、`h.state()`、`h.calls()`；桩 `h.net.stub(...)`、冻结时钟、注入权限拒绝 |
| 场景 | `otp test` | 在 headless 宿主里用**真实 `ot-js` 运行时**回放 `tests/*.scenario.json`，覆盖 QuickJS 与 Node 的行为差异（见下） |
| 界面 | 预览库 + 无窗口渲染 | 同 [11 §5.4](11-dev-mode.md) |

```ts
import { createHost } from "@opentools/sdk/testing";
import "../src/index";                      // 加载被测插件，注册处理器

test("添加待办", async () => {
  const h = createHost({ manifest: "plugin.json" });
  await h.enter("todo");
  h.state.set("query", "买牛奶");
  await h.action("add");
  expect(h.state.get("items")).toHaveLength(1);
  expect(h.calls("db.exec")).toHaveLength(1);
});
```

**为什么场景测试不可省**：vitest 跑在 Node 里，QuickJS 缺少 `Intl`、部分 API 行为有差异、没有 Node 全局。单靠 Node 测试会出现“测试通过、插件里报错”。模板里的 ESLint 配置禁用 Node 内置模块与浏览器全局（`no-restricted-globals`、`no-restricted-imports`），`otp check` 再对打包产物做一次检查，最后由场景测试在真实运行时兜底。

## 8. `otp check` 对 TS/JS 的额外规则

| 检查 | 说明 |
|---|---|
| 禁用 API | 打包产物里出现 `require("fs")`、`process.`、`document.`、`window.`、`eval(`、`new Function` 等 → 报错并指出来源依赖 |
| 清单一致 | `ui.actions` 与 `defineActions` 的键、`ui.state` 与 `reactive` 的初始键对照；模板里引用了不存在的名字 → 报错 |
| 权限对照 | 扫描对 `ot.<ns>.<method>` 的静态调用，与 `permissions` 比较；动态调用无法静态分析时给警告 |
| 体积 | `main.js` 默认 > 512 KB 警告、> 2 MB 报错；`otp build --analyze` 输出依赖体积占比 |
| 运行时版本 | 产物不使用目标运行时之外的语法；`apiVersion` 与 `ot-js` 版本匹配 |
| 后台提示 | `runtime: "js"` + `background` → 提示评估改用 TinyGo/Rust |

## 9. 性能与资源

JS 插件的成本主要来自 `ot-js` 运行时，必须量化并受预算约束（以下为**待实测目标**，M2 用基准验证后写回 [01](01-overview.md)）：

| 项 | 目标 | 手段 |
|---|---|---|
| 运行时编译 | 首次安装/升级宿主时一次，之后命中 wazero 编译缓存 | 磁盘缓存；所有 JS 插件共享同一个已编译模块 |
| 单实例基线内存 | 尽量压低（目标：数 MB 量级，空载 JS 插件） | QuickJS 精简构建（去掉不用的内置库）；`memoryMB` 默认 32 |
| 冷启动（实例化 + 执行顶层代码 + 首个 `enter`） | ≤ 50 ms（小插件） | 预编译字节码：`otp build --release` 可用 QuickJS 编译为字节码（与运行时版本绑定，包内保留源码作回退）；顶层代码保持轻量 |
| 空闲 | 与其他插件相同，30 s 后卸载实例 | 非后台插件不常驻 |
| 搜索路径 | 每次按键调用处理器，目标 ≤ 5 ms（不含网络） | 重计算交给 `ot.text.match`、SQLite；结果只返回前 50 项 |

建议：热路径逻辑（搜索排序、大列表处理）用宿主提供的 `ot.text`/SQL 完成；避免在 JS 里做大数组/字符串拼接；大数据放 `ot.db`。

## 10. 5 分钟上手（前端开发者）

```
npm create @opentools/plugin hello   # 1. 生成项目
cd hello && npm install              # 2. 安装依赖（含类型）
npx otp dev                          # 3. 启动 dev 模式，Alt+Space 里输入 hello 即可看到
# 4. 编辑 src/index.ts，保存即热重载；`npx otp emit search "abc"` 模拟触发
npm test && npx otp verify           # 5. 测试并做发布前验证
```

需要的环境：Node 20+（仅用于类型检查与单元测试）；`otp` 本身是单文件，打包不依赖 Node。

## 11. 与 uTools 插件的迁移

M4 的 `utools` 兼容垫片（见 [08 §12](08-plugin-development.md)）建立在这套 JS 运行时之上：

| 迁移项 | 说明 |
|---|---|
| `utools.*` API | 垫片映射到 `ot.*`（`db`、`copyText`、`showNotification`、`hideMainWindow`、`setSubInput` 等） |
| 界面 | HTML/CSS 页面需改写为 `.mgv`，或等待 M5 的 `web` 模式 |
| `preload.js` 的 Node 能力 | 无法直接迁移，改用 `ot.fs`/`ot.net`/`ot.system` 并声明权限 |
| 工具 | `otp migrate-utools <dir>`（设想）扫描旧插件，生成 `plugin.json` 草稿并列出需手工处理的 API |

## 12. 风险

| 风险 | 对策 |
|---|---|
| 需要自行把 QuickJS 编译为 wasm 并维护桥接层 | 复用现成 QuickJS（C）+ wasi-sdk/zig cc 构建 `wasm32-wasip1` reactor；`ot-js` 在仓库内 `runtime/js/` 维护并有版本号，随宿主发布；M2 开工前先做可行性验证（编译、与 wazero 联调、基线内存与启动时间实测） |
| 基线内存/启动时间超预期 | 精简构建、字节码预编译、共享编译缓存；仍不达标则降低 JS 为“仅 `list`/前台插件”，后台插件限定 TinyGo/Rust |
| QuickJS 与 Node/浏览器行为差异 | 明确运行时环境清单；`otp check` 与 ESLint 规则；场景测试跑真实运行时 |
| `reactive` 的补丁生成与 `state_set` 协议耦合 | 先实现整体键替换，数组局部更新随 [05](05-plugin-ui.md) 的协议确认后再加 |
| 前端开发者期望 React/Vue 式界面 | `.mgv` 是 Vue 风格；复杂界面需求收集后评估官方组件扩展或 M5 `web` 模式 |
| 依赖生态不兼容 | 提供“已验证依赖”清单与 `otp build --analyze`，在文档里维护 |

## 13. 里程碑

| 阶段 | TS/JS 相关交付 |
|---|---|
| M2 | `ot-js` 运行时可行性验证与首版；`runtime: "js"`；`@opentools/sdk`（`list` 模式）、`@opentools/sdk/testing`；`otp init -t ts`、内置 esbuild 构建、source map 映射；场景测试跑 JS 运行时 |
| M3 | `dsl` 模式支持：`reactive`、`defineActions`、`otp types` 生成 `ot-env.d.ts`；字节码预编译；后台 JS 插件 |
| M4 | `utools` 兼容垫片、`otp migrate-utools`、`npm create @opentools/plugin` 发布、已验证依赖清单 |
