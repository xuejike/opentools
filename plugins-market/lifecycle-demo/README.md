# Lifecycle Demo 插件

综合功能演示插件，展示 OpenTools 插件系统的核心能力和最佳实践。

## 功能特性

### 1. 生命周期管理
- 完整的生命周期钩子：`app.start` → `init` → `ready` → `activate` → `deactivate` → `suspend` → `resume` → `destroy` → `app.stop`
- 状态持久化：自动保存/恢复计数器、待办事项、剪贴板历史
- 实时事件日志：所有生命周期事件可视化展示

### 2. 插件间通信
- 导出函数供其他插件调用：`add`、`multiply`、`getCounter`、`setCounter`
- 调用其他插件的导出函数
- 列出所有可用的插件函数

### 3. 数据持久化
- KV 存储：待办事项、计数器历史、剪贴板历史
- 同步支持：`todos`、`counter-history` 可跨设备同步
- 状态恢复：插件重启后自动恢复数据

### 4. 剪贴板集成
- 读写剪贴板内容
- 监听剪贴板变化事件（`system.clipboard.change`）
- 剪贴板历史记录（最多 20 条）

### 5. 状态管理
- DSL 模板状态绑定
- 动作处理（计数器增减、待办事项管理）
- 搜索功能（list 模式）

## 代码结构

```
lifecycle-demo/
├── plugin.json          # 插件清单（权限、功能声明）
├── go.mod              # Go 模块定义
├── README.md           # 本文档
├── plugin.wasm         # 编译产物（自动生成）
├── templates/
│   └── demo.mgv        # UI 模板
└── wasm/
    ├── main.go         # 入口：初始化、回调注册
    ├── state.go        # 全局状态定义
    ├── types.go        # 数据类型定义
    ├── lifecycle.go    # 生命周期处理器
    ├── actions.go      # 动作注册（UI 交互处理）
    ├── exported_funcs.go  # 导出函数（插件间通信）
    ├── helpers.go      # 辅助函数（日志、搜索、工具）
    ├── render.go       # 渲染函数（状态更新）
    └── storage.go      # 持久化（KV 存储读写）
```

### 模块职责

| 文件 | 职责 | 关键内容 |
|------|------|----------|
| `main.go` | 入口与初始化 | `init()` 函数、状态初始化、回调注册 |
| `state.go` | 全局状态 | `app`、`counter`、`todos`、`clipboardHistory` 等 |
| `types.go` | 数据类型 | `EventLog`、`Todo`、`CounterRecord`、`ClipboardItem` |
| `lifecycle.go` | 生命周期处理 | `LifecycleHandler` 实现所有生命周期钩子 |
| `actions.go` | 动作注册 | `registerActions()` 注册所有 UI 动作处理器 |
| `exported_funcs.go` | 导出函数 | `funcAdd`、`funcMultiply`、`funcGetCounter`、`funcSetCounter` |
| `helpers.go` | 辅助工具 | `logEvent`、`doSearch`、`contains` 等工具函数 |
| `render.go` | 状态渲染 | `renderAll`、`renderCounter`、`renderTodos` 等 |
| `storage.go` | 数据持久化 | `loadTodos`、`saveTodos`、`loadCounterHistory` 等 |

## 开发指南

### 构建插件

```bash
# 在插件目录构建
cd plugins/lifecycle-demo
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm

# 或使用 buildbuiltin 脚本（推荐，编译所有内置插件）
cd opentools
go run ./scripts/buildbuiltin
```

### 测试插件

```bash
# 运行插件运行时测试
go test ./internal/pluginruntime -v

# 运行端到端测试
go test ./internal/pluginruntime -run TestBuiltinPlugins -v
```

### 调试技巧

1. **查看生命周期事件**：打开插件后切换到"生命周期"标签，查看所有事件日志
2. **状态检查**：使用 `app.Get(key)` 读取状态，`app.Set(key, value)` 更新状态
3. **日志输出**：使用 `wasmrt.Log(level, message)` 输出调试日志（level: 1=信息, 2=警告, 3=错误）

## 插件清单说明

```json
{
  "id": "com.opentools.plugindemo",
  "name": "插件功能演示",
  "version": "1.0.0",
  "apiVersion": 1,
  "main": "plugin.wasm",
  "memoryMB": 32,
  "features": [
    {
      "code": "demo-main",
      "explain": "综合演示插件的所有功能",
      "cmds": [
        { "type": "keyword", "match": "演示", "label": "功能演示" },
        { "type": "keyword", "match": "demo", "label": "功能演示" },
        { "type": "keyword", "match": "插件", "label": "功能演示" }
      ],
      "ui": {
        "mode": "dsl",
        "templates": ["templates/demo.mgv"],
        "view": "demo",
        "state": [/* 状态变量列表 */],
        "actions": [/* 动作列表 */]
      }
    },
    {
      "code": "demo-search",
      "explain": "搜索模式演示",
      "cmds": [
        { "type": "keyword", "match": "搜索演示", "label": "搜索演示" },
        { "type": "keyword", "match": "search demo", "label": "搜索演示" }
      ],
      "ui": { "mode": "list" }
    }
  ],
  "lifecycle": {
    "hooks": ["app.start", "app.stop", "init", "ready", "activate", "deactivate", "suspend", "resume", "destroy"]
  },
  "provides": ["add", "multiply", "getCounter", "setCounter"],
  "permissions": ["db", "clipboard.read", "clipboard.write"],
  "subscribes": ["system.clipboard.change"],
  "publishes": ["counter.changed", "todo.changed"],
  "sync": { "kv": ["todos", "counter-history"] }
}
```

### 清单字段说明

| 字段 | 说明 |
|------|------|
| `id` | 插件唯一标识符（反向域名格式） |
| `apiVersion` | API 版本号 |
| `memoryMB` | wasm 实例内存限制（MB） |
| `features` | 功能列表，每个功能有触发命令和 UI 配置 |
| `features[].cmds` | 触发命令（关键字匹配） |
| `features[].ui.mode` | UI 模式：`dsl`（模板渲染）或 `list`（列表模式） |
| `features[].ui.state` | 状态变量列表（模板可引用） |
| `features[].ui.actions` | 动作列表（模板可触发） |
| `lifecycle.hooks` | 订阅的生命周期事件 |
| `provides` | 导出的函数列表（供其他插件调用） |
| `permissions` | 权限声明 |
| `subscribes` | 订阅的系统事件 |
| `publishes` | 发布的插件事件 |
| `sync.kv` | 可同步的 KV 键列表 |

## 导出函数 API

### add
加法运算
```json
// 请求
{"a": 10, "b": 20}
// 响应
{"result": 30}
```

### multiply
乘法运算
```json
// 请求
{"a": 5, "b": 3}
// 响应
{"result": 15}
```

### getCounter
获取计数器当前值
```json
// 请求
{}
// 响应
{"value": 42}
```

### setCounter
设置计数器值
```json
// 请求
{"value": 100}
// 响应
{"ok": true, "value": 100}
```

### 调用示例

```go
// 在其他插件中调用
var result struct {
    Result int `json:"result"`
}
err := wasmrt.CallPluginFunc("com.opentools.plugindemo/add", map[string]int{
    "a": 10,
    "b": 20,
}, &result)
// result.Result = 30
```

## 状态变量

| 变量名 | 类型 | 说明 |
|--------|------|------|
| `tab` | string | 当前标签页（lifecycle/counter/todo/clipboard/funcs/search） |
| `lifecycleEvents` | []EventLog | 生命周期事件日志 |
| `lifecycleCount` | int | 事件数量 |
| `counter` | int | 计数器当前值 |
| `counterHistory` | []CounterRecord | 计数器历史（最多 20 条） |
| `todoInput` | string | 待办输入框内容 |
| `todos` | []Todo | 待办事项列表 |
| `todoCount` | int | 待办数量 |
| `searchQuery` | string | 搜索关键字 |
| `searchResults` | []map | 搜索结果 |
| `funcName` | string | 要调用的函数名 |
| `funcArgs` | string | 函数参数（JSON 字符串） |
| `funcResult` | string | 函数调用结果 |
| `availableFuncs` | []map | 可用函数列表 |
| `clipboardText` | string | 剪贴板当前文本 |
| `clipboardHistory` | []ClipboardItem | 剪贴板历史（最多 20 条） |
| `settings` | map | 设置对象 |
| `theme` | string | 主题（light/dark） |
| `language` | string | 语言（zh-CN/en-US） |

## 动作列表

| 动作名 | 说明 |
|--------|------|
| `switchTab` | 切换标签页 |
| `incrementCounter` | 计数器 +1 |
| `decrementCounter` | 计数器 -1 |
| `resetCounter` | 重置计数器 |
| `addTodo` | 添加待办事项 |
| `toggleTodo` | 切换待办完成状态 |
| `deleteTodo` | 删除待办事项 |
| `clearTodos` | 清空所有待办 |
| `search` | 执行搜索 |
| `clearSearch` | 清除搜索 |
| `callFunc` | 调用插件函数 |
| `listFuncs` | 列出可用函数 |
| `selectFunc` | 选择函数 |
| `readClipboard` | 读取剪贴板 |
| `writeClipboard` | 写入剪贴板 |
| `selectClipboardItem` | 选择剪贴板历史项 |
| `saveSettings` | 保存设置 |
| `resetSettings` | 重置设置 |
| `clearLifecycleLog` | 清空生命周期日志 |

## 最佳实践

### 1. 代码组织
- **单一职责**：每个文件只负责一个明确的功能领域
- **清晰分离**：wasm 特定代码在 `wasm/`，纯逻辑可提取到独立包
- **命名规范**：文件名反映功能，便于快速定位

### 2. 状态管理
- 使用 `state.go` 集中管理全局状态
- 状态变更通过 `app.Set()` 触发 UI 更新
- 复杂状态使用结构体类型（定义在 `types.go`）

### 3. 生命周期
- 在 `init` 中初始化状态和注册处理器
- 在 `suspend` 中保存重要数据
- 在 `resume` 中恢复状态
- 在 `destroy` 中清理资源

### 4. 错误处理
- 所有 `wasmrt.Call()` 调用都应检查错误
- 使用 `wasmrt.Log()` 记录错误信息
- 用户可见的错误通过状态传递给 UI

### 5. 性能优化
- 历史记录限制数量（如剪贴板历史最多 20 条）
- 避免频繁的大数据序列化
- 使用 `render.go` 批量更新状态

## 参考资源

- [插件开发指南](../../docs/plugin-development.md)
- [wasmrt SDK 文档](../../sdk/go/wasmrt/README.md)
- [插件清单规范](../../docs/plugin-manifest.md)
- [其他插件示例](../)

## 许可证

MIT License
