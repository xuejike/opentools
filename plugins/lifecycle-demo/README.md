# 插件功能综合演示

这是一个综合性的演示插件，展示了 OpenTools 插件系统的所有功能。

## 功能列表

### 1. 生命周期事件
- **应用级事件**: `app.start`、`app.stop`
- **实例级事件**: `init`、`ready`、`activate`、`deactivate`、`suspend`、`resume`、`destroy`
- 实时显示所有生命周期事件的触发日志

### 2. 插件间函数
- **导出函数**: `add`、`multiply`、`getCounter`、`setCounter`
- 可以调用其他插件导出的函数
- 列出所有可用的插件间函数

### 3. KV 存储
- 持久化存储 Todo 列表
- 持久化存储计数器历史
- 持久化存储剪贴板历史
- 支持状态保存和恢复（suspend/resume）

### 4. 剪贴板操作
- 读取剪贴板内容
- 写入剪贴板内容
- 监听剪贴板变更事件
- 剪贴板历史记录

### 5. 状态管理
- DSL 模板状态绑定
- v-model 双向绑定
- 动作（Action）处理
- 状态持久化

### 6. 搜索功能
- list 模式搜索
- 实时过滤结果
- 关键字匹配

### 7. 事件订阅
- 订阅 `system.clipboard.change` 事件
- 发布 `counter.changed`、`todo.changed` 事件

## 使用方法

### 触发插件

在启动器中输入以下关键字：
- `演示` - 打开主界面
- `demo` - 打开主界面
- `插件` - 打开主界面
- `搜索演示` - 打开搜索模式

### 界面标签

1. **生命周期** - 查看所有生命周期事件的触发日志
2. **计数器** - 测试计数器功能，查看历史记录
3. **Todo** - 管理待办事项，支持添加、完成、删除
4. **剪贴板** - 读写剪贴板，查看历史记录
5. **插件函数** - 调用其他插件的导出函数
6. **搜索** - 测试搜索功能

## 插件间函数

本插件导出以下函数供其他插件调用：

| 函数名 | 说明 | 参数 | 返回值 |
|--------|------|------|--------|
| `add` | 加法 | `{a: number, b: number}` | `{result: number}` |
| `multiply` | 乘法 | `{a: number, b: number}` | `{result: number}` |
| `getCounter` | 获取计数器值 | `{}` | `{value: number}` |
| `setCounter` | 设置计数器值 | `{value: number}` | `{ok: boolean, value: number}` |

### 调用示例

```go
// 调用加法函数
var result struct {
    Result int `json:"result"`
}
err := wasmrt.CallPluginFunc("com.opentools.plugin-demo/add", map[string]int{
    "a": 10,
    "b": 20,
}, &result)
// result.Result = 30
```

## 技术实现

### 清单声明

```json
{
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

### 生命周期处理器

```go
type LifecycleHandler struct{}

func (h *LifecycleHandler) OnAppStart() int { /* ... */ }
func (h *LifecycleHandler) OnAppStop() int { /* ... */ }
func (h *LifecycleHandler) OnInit() int { /* ... */ }
func (h *LifecycleHandler) OnReady() int { /* ... */ }
func (h *LifecycleHandler) OnActivate() int { /* ... */ }
func (h *LifecycleHandler) OnDeactivate() int { /* ... */ }
func (h *LifecycleHandler) OnSuspend() int { /* 保存状态 */ }
func (h *LifecycleHandler) OnResume() int { /* 恢复状态 */ }
func (h *LifecycleHandler) OnDestroy() int { /* 清理资源 */ }
```

### 导出函数

```go
wasmrt.RegisterFunc("add", funcAdd)
wasmrt.RegisterFunc("multiply", funcMultiply)
wasmrt.RegisterFunc("getCounter", funcGetCounter)
wasmrt.RegisterFuncWithDesc("setCounter", "设置计数器值", funcSetCounter)
```

### 状态管理

```go
app.Set("counter", counter)
app.Set("todos", todos)
app.OnChange("todoInput", func(v json.RawMessage) error { /* ... */ })
app.Action("addTodo", func(args []json.RawMessage) error { /* ... */ })
```

## 构建

```bash
cd opentools
go run ./scripts/buildbuiltin
```

## 测试

```bash
cd opentools
go test ./internal/plugin/manifest/... ./internal/pluginfunc/... -v
```

## 文件结构

```
plugins/lifecycle-demo/
├── plugin.json          # 插件清单
├── README.md           # 说明文档
├── wasm/
│   └── main.go         # 插件实现
└── templates/
    └── demo.mgv        # DSL 模板
```

## 功能演示流程

1. **启动应用** - 触发 `app.start` 事件
2. **打开插件** - 触发 `init`、`ready`、`activate`、`enter` 事件
3. **切换标签** - 测试状态管理和动作处理
4. **操作计数器** - 测试 KV 存储和状态持久化
5. **管理 Todo** - 测试数据持久化
6. **读写剪贴板** - 测试剪贴板操作和事件订阅
7. **调用插件函数** - 测试插件间函数调用
8. **关闭插件** - 触发 `exit`、`deactivate` 事件
9. **空闲挂起** - 触发 `suspend` 事件，保存状态
10. **恢复使用** - 触发 `resume` 事件，恢复状态
11. **关闭应用** - 触发 `destroy`、`app.stop` 事件

## 注意事项

1. 所有生命周期事件都会被记录并显示在界面上
2. 数据会自动保存到 KV 存储，重启后恢复
3. 插件间函数调用需要知道完整的函数名（`pluginID/funcName`）
4. 剪贴板操作需要 `clipboard.read` 和 `clipboard.write` 权限
5. 状态会在 `suspend` 时保存，在 `resume` 时恢复
