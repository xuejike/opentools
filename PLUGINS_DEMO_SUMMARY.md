# 综合功能演示插件实现总结

## 概述

创建了一个综合性的演示插件 `com.opentools.plugin-demo`，涵盖了 OpenTools 插件系统的所有功能。

## 实现的功能

### 1. 生命周期事件 ✅

**应用级事件：**
- `app.start` - 应用启动时触发
- `app.stop` - 应用关闭时触发

**实例级事件：**
- `init` - 实例创建后触发
- `ready` - 初始化完成后触发
- `activate` - 功能激活时触发
- `deactivate` - 功能停用时触发
- `suspend` - 空闲挂起前触发（保存状态）
- `resume` - 从挂起恢复时触发（恢复状态）
- `destroy` - 销毁前触发

**实现：**
```go
wasmrt.RegisterLifecycle(&LifecycleHandler{})

type LifecycleHandler struct{}
func (h *LifecycleHandler) OnAppStart() int { /* ... */ }
func (h *LifecycleHandler) OnAppStop() int { /* ... */ }
// ... 其他生命周期方法
```

### 2. 插件间函数 ✅

**导出函数：**
- `add` - 加法运算
- `multiply` - 乘法运算
- `getCounter` - 获取计数器值
- `setCounter` - 设置计数器值

**实现：**
```go
wasmrt.RegisterFunc("add", funcAdd)
wasmrt.RegisterFunc("multiply", funcMultiply)
wasmrt.RegisterFunc("getCounter", funcGetCounter)
wasmrt.RegisterFuncWithDesc("setCounter", "设置计数器值", funcSetCounter)
```

**调用其他插件函数：**
```go
wasmrt.CallPluginFunc("com.opentools.plugin-demo/add", args, &result)
wasmrt.ListPluginFuncs()  // 列出所有可用函数
```

### 3. KV 存储 ✅

**持久化数据：**
- `todos` - Todo 列表
- `counter-history` - 计数器历史记录
- `clipboard-history` - 剪贴板历史
- `demo-state` - 完整状态（用于 suspend/resume）

**实现：**
```go
// 保存
wasmrt.Call("db.kv.set", map[string]any{"key": "todos", "value": todos}, nil)

// 读取
wasmrt.Call("db.kv.get", map[string]string{"key": "todos"}, &result)

// 删除
wasmrt.Call("db.kv.del", map[string]string{"key": "settings"}, nil)
```

### 4. 剪贴板操作 ✅

**功能：**
- 读取剪贴板文本
- 写入剪贴板文本
- 监听剪贴板变更事件
- 剪贴板历史记录

**实现：**
```go
// 读取
wasmrt.Call("clipboard.readText", nil, &result)

// 写入
wasmrt.Call("clipboard.writeText", map[string]string{"text": text}, nil)

// 监听事件
app.OnEventKind("clipboard.change", func(e wasmrt.Event) error { /* ... */ })
```

### 5. 状态管理 ✅

**DSL 模板状态：**
- `tab` - 当前标签
- `lifecycleEvents` - 生命周期事件日志
- `counter` - 计数器值
- `todos` - Todo 列表
- `searchQuery` - 搜索关键词
- `funcName`、`funcArgs`、`funcResult` - 插件函数调用
- `clipboardText`、`clipboardHistory` - 剪贴板

**v-model 双向绑定：**
```go
app.OnChange("todoInput", func(v json.RawMessage) error { /* ... */ })
app.OnChange("searchQuery", func(v json.RawMessage) error { /* ... */ })
```

**动作处理：**
```go
app.Action("incrementCounter", func(args []json.RawMessage) error { /* ... */ })
app.Action("addTodo", func(args []json.RawMessage) error { /* ... */ })
```

### 6. 搜索功能 ✅

**list 模式：**
```go
app.OnSearchFn = func(query string) error {
    results := []map[string]any{ /* ... */ }
    wasmrt.Results(results)
    return nil
}
```

### 7. 事件订阅 ✅

**订阅事件：**
- `system.clipboard.change` - 剪贴板变更

**发布事件：**
- `counter.changed` - 计数器变更
- `todo.changed` - Todo 变更

**清单声明：**
```json
{
  "subscribes": ["system.clipboard.change"],
  "publishes": ["counter.changed", "todo.changed"]
}
```

### 8. 同步支持 ✅

**声明可同步的数据：**
```json
{
  "sync": { "kv": ["todos", "counter-history"] }
}
```

## 界面功能

### 6 个标签页

1. **生命周期** - 显示所有生命周期事件的触发日志
2. **计数器** - 计数器操作和历史记录
3. **Todo** - 待办事项管理
4. **剪贴板** - 剪贴板读写和历史
5. **插件函数** - 插件间函数调用
6. **搜索** - 搜索功能演示

### DSL 模板特性

- 标签切换
- 列表渲染（v-for）
- 条件渲染（v-if）
- 双向绑定（v-model）
- 事件处理（@click、@submit、@change）
- 主题适配（theme.*）
- 响应式布局

## 清单配置

```json
{
  "id": "com.opentools.plugin-demo",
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
        "state": [...],
        "actions": [...]
      }
    },
    {
      "code": "demo-search",
      "explain": "搜索模式演示",
      "cmds": [
        { "type": "keyword", "match": "搜索演示", "label": "搜索演示" }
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

## 文件结构

```
plugins/lifecycle-demo/
├── plugin.json          # 插件清单（已更新）
├── README.md           # 说明文档（已更新）
├── wasm/
│   └── main.go         # 插件实现（已重写）
└── templates/
    └── demo.mgv        # DSL 模板（新增）
```

## 构建结果

```
com.opentools.plugin-demo      4.6 MB
```

## 测试验证

所有测试通过：
- ✅ 清单校验测试
- ✅ 插件间函数测试
- ✅ 插件加载器测试

## 使用方式

### 触发插件

在启动器中输入：
- `演示` / `demo` / `插件` - 打开主界面
- `搜索演示` - 打开搜索模式

### 功能演示流程

1. **启动应用** → 触发 `app.start`
2. **打开插件** → 触发 `init`、`ready`、`activate`、`enter`
3. **切换标签** → 测试状态管理
4. **操作计数器** → 测试 KV 存储
5. **管理 Todo** → 测试数据持久化
6. **读写剪贴板** → 测试剪贴板操作
7. **调用插件函数** → 测试插件间函数
8. **关闭插件** → 触发 `exit`、`deactivate`
9. **空闲挂起** → 触发 `suspend`，保存状态
10. **恢复使用** → 触发 `resume`，恢复状态
11. **关闭应用** → 触发 `destroy`、`app.stop`

## 技术亮点

1. **完整的生命周期演示** - 所有 9 个生命周期事件都有实现和日志记录
2. **插件间函数** - 既导出函数供其他插件调用，也可以调用其他插件的函数
3. **状态持久化** - 使用 KV 存储持久化所有数据
4. **suspend/resume** - 完整的状态保存和恢复机制
5. **事件订阅** - 监听剪贴板变更事件
6. **多模式支持** - 同时支持 DSL 模式和 list 模式
7. **响应式界面** - 使用 v-model 和 v-for 实现响应式 UI
8. **主题适配** - 使用 theme.* 适配亮暗主题

## 总结

这个综合演示插件涵盖了 OpenTools 插件系统的所有核心功能：

✅ 生命周期管理（9 个事件）
✅ 插件间函数调用
✅ KV 存储持久化
✅ 剪贴板操作
✅ 状态管理（DSL + list）
✅ 事件订阅/发布
✅ 数据同步
✅ 权限管理
✅ 响应式 UI

是学习和测试插件系统的完整示例！
