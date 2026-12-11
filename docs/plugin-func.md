# 插件间函数调用

插件可以注册函数暴露给其他插件调用，实现跨插件功能复用。

## 命名空间隔离

每个插件的函数自动以 `pluginID` 作为命名空间前缀，确保：
- 提供方只能注册自己命名空间下的函数
- 调用方必须声明完整的 `pluginID/funcName`
- 函数名不能包含 `/`，防止跨命名空间注册

## 清单声明

### 提供方（暴露函数）

在 `plugin.json` 中声明 `provides`：

```json
{
  "id": "com.example.calc",
  "name": "计算器",
  "provides": ["add", "subtract", "multiply"]
}
```

### 调用方（依赖函数）

在 `plugin.json` 中声明 `requires`：

```json
{
  "id": "com.example.app",
  "name": "应用",
  "requires": ["com.example.calc/add", "com.example.calc/multiply"]
}
```

`requires` 格式为 `pluginID/funcName`，宿主会自动转换为 `plugin.func:<fullName>` 权限。

## 提供方实现（Go 插件）

```go
package main

import (
    "encoding/json"
    "github.com/xuejike/opentools/sdk/go/wasmrt"
)

func init() {
    // 注册导出函数
    wasmrt.RegisterFunc("add", funcAdd)
    wasmrt.RegisterFuncWithDesc("multiply", "乘法函数", funcMultiply)
    
    // 注册处理器
    wasmrt.Register(&MyHandler{})
}

// 加法函数
func funcAdd(args json.RawMessage) (json.RawMessage, error) {
    var req struct {
        A int `json:"a"`
        B int `json:"b"`
    }
    if err := json.Unmarshal(args, &req); err != nil {
        return nil, err
    }
    
    result, _ := json.Marshal(map[string]int{"result": req.A + req.B})
    return result, nil
}

// 乘法函数
func funcMultiply(args json.RawMessage) (json.RawMessage, error) {
    var req struct {
        A int `json:"a"`
        B int `json:"b"`
    }
    if err := json.Unmarshal(args, &req); err != nil {
        return nil, err
    }
    
    result, _ := json.Marshal(map[string]int{"result": req.A * req.B})
    return result, nil
}

type MyHandler struct{}

func (h *MyHandler) OnEnter(e wasmrt.Enter) int { return 0 }
func (h *MyHandler) OnSearch(query string) int  { return 0 }
func (h *MyHandler) OnEvent(e wasmrt.Event) int { return 0 }
func (h *MyHandler) OnExit() int                { return 0 }
```

## 调用方实现（Go 插件）

```go
package main

import (
    "fmt"
    "github.com/xuejike/opentools/sdk/go/wasmrt"
)

func init() {
    wasmrt.Register(&MyHandler{})
}

type MyHandler struct{}

func (h *MyHandler) OnEnter(e wasmrt.Enter) int {
    // 检查函数是否可用
    if !wasmrt.HasPluginFunc("com.example.calc/add") {
        wasmrt.Log(2, "计算器插件未就绪")
        return 1
    }
    
    // 调用其他插件的函数
    var result struct {
        Result int `json:"result"`
    }
    err := wasmrt.CallPluginFunc("com.example.calc/add", map[string]int{
        "a": 10,
        "b": 20,
    }, &result)
    if err != nil {
        wasmrt.Log(3, "调用失败: "+err.Error())
        return 1
    }
    
    fmt.Printf("10 + 20 = %d\n", result.Result)
    return 0
}

func (h *MyHandler) OnSearch(query string) int  { return 0 }
func (h *MyHandler) OnEvent(e wasmrt.Event) int { return 0 }
func (h *MyHandler) OnExit() int                { return 0 }
```

## 宿主 API

插件可以通过宿主 API 直接操作函数注册表：

| 方法 | 说明 |
|------|------|
| `plugin.func.register` | 注册函数（自动使用调用方 pluginID 作为命名空间） |
| `plugin.func.unregister` | 注销函数（只能注销自己命名空间下的函数） |
| `plugin.func.call` | 调用其他插件的函数 |
| `plugin.func.has` | 检查函数是否可用 |
| `plugin.func.list` | 列出全部已注册函数 |
| `plugin.func.listByNamespace` | 列出指定命名空间下的函数 |
| `plugin.func.namespaces` | 列出全部命名空间 |

## 权限控制

- 提供方注册函数：无需额外权限
- 调用方调用函数：需要在清单 `requires` 中声明，自动转换为 `plugin.func:<fullName>` 权限
- 注销函数：只能注销自己命名空间下的函数

## 错误处理

| 错误 | 说明 |
|------|------|
| `函数名格式不合法` | funcName 包含非法字符（如 `/`） |
| `函数已注册` | 同名函数已存在 |
| `函数不存在` | 调用的函数未注册 |
| `函数提供方未就绪` | 提供方插件未启动或已崩溃 |
| `命名空间不匹配` | 尝试注销其他插件的函数 |
| `权限不足` | 调用方未在清单中声明依赖 |

---

# 插件生命周期

插件可以声明需要接收的生命周期事件，宿主会在对应阶段调用导出函数。

## 生命周期阶段

### 应用级事件

| 阶段 | 导出函数 | 触发时机 | 用途 |
|------|----------|----------|------|
| `app.start` | `ot_on_app_start` | 应用启动，所有插件初始化后 | 全局初始化、注册全局资源 |
| `app.stop` | `ot_on_app_stop` | 应用关闭，所有插件销毁前 | 全局清理、保存全局状态 |

### 实例级事件

| 阶段 | 导出函数 | 触发时机 | 用途 |
|------|----------|----------|------|
| `init` | `ot_on_init` | 实例创建后 | 初始化资源 |
| `ready` | `ot_on_ready` | 初始化完成 | 准备接收请求 |
| `activate` | `ot_on_activate` | 功能激活前 | 准备用户交互 |
| `deactivate` | `ot_on_deactivate` | 功能停用后 | 清理交互状态 |
| `suspend` | `ot_on_suspend` | 空闲挂起前 | 保存状态 |
| `resume` | `ot_on_resume` | 从挂起恢复 | 恢复状态 |
| `destroy` | `ot_on_destroy` | 销毁前 | 释放资源 |

## 清单声明

在 `plugin.json` 中声明 `lifecycle`：

```json
{
  "id": "com.example.app",
  "name": "应用",
  "lifecycle": {
    "hooks": ["init", "ready", "activate", "deactivate", "suspend", "resume", "destroy"]
  }
}
```

只声明需要的事件，未声明的事件不会被调用。

## 实现示例

```go
package main

import (
    "github.com/xuejike/opentools/sdk/go/wasmrt"
)

func init() {
    // 注册主处理器
    wasmrt.Register(&MyHandler{})
    
    // 注册生命周期处理器
    wasmrt.RegisterLifecycle(&MyLifecycleHandler{})
}

// 主处理器
type MyHandler struct{}

func (h *MyHandler) OnEnter(e wasmrt.Enter) int { return 0 }
func (h *MyHandler) OnSearch(query string) int  { return 0 }
func (h *MyHandler) OnEvent(e wasmrt.Event) int { return 0 }
func (h *MyHandler) OnExit() int                { return 0 }

// 生命周期处理器
type MyLifecycleHandler struct {
    // 插件状态
    data map[string]interface{}
}

// 应用级事件
func (h *MyLifecycleHandler) OnAppStart() int {
    // 应用启动，所有插件已初始化
    wasmrt.Log(1, "应用启动，执行全局初始化")
    return 0
}

func (h *MyLifecycleHandler) OnAppStop() int {
    // 应用关闭，所有插件即将销毁
    wasmrt.Log(1, "应用关闭，执行全局清理")
    return 0
}

// 实例级事件
func (h *MyLifecycleHandler) OnInit() int {
    // 初始化资源
    h.data = make(map[string]interface{})
    wasmrt.Log(1, "插件初始化完成")
    return 0
}

func (h *MyLifecycleHandler) OnReady() int {
    // 就绪，可以接收请求
    wasmrt.Log(1, "插件已就绪")
    return 0
}

func (h *MyLifecycleHandler) OnActivate() int {
    // 功能被激活
    wasmrt.Log(1, "功能已激活")
    return 0
}

func (h *MyLifecycleHandler) OnDeactivate() int {
    // 功能被停用
    wasmrt.Log(1, "功能已停用")
    return 0
}

func (h *MyLifecycleHandler) OnSuspend() int {
    // 保存状态
    wasmrt.Log(1, "插件即将挂起，保存状态")
    // 这里可以保存数据到 db.kv 或 fs
    return 0
}

func (h *MyLifecycleHandler) OnResume() int {
    // 恢复状态
    wasmrt.Log(1, "插件从挂起恢复，恢复状态")
    // 这里可以从 db.kv 或 fs 恢复数据
    return 0
}

func (h *MyLifecycleHandler) OnDestroy() int {
    // 清理资源
    wasmrt.Log(1, "插件即将销毁，清理资源")
    h.data = nil
    return 0
}
```

## 生命周期流程图

```
应用启动
    │
    ▼
ot_on_app_start ──► 全局初始化（所有插件已初始化）
    │
    ▼
实例创建
    │
    ▼
ot_on_init ──► 初始化资源
    │
    ▼
ot_on_ready ──► 可以接收请求
    │
    ▼
ot_on_activate ──► 功能激活
    │
    ▼
ot_on_enter ──► 处理业务逻辑
    │
    ▼
ot_on_exit ──► 功能停用
    │
    ▼
ot_on_deactivate
    
    ... 空闲超时 ...
    
ot_on_suspend ──► 保存状态
    │
    ▼
(挂起中)
    │
    ▼
ot_on_resume ──► 恢复状态（下次调用时自动触发）
    
    ... 插件卸载 ...
    
ot_on_destroy ──► 清理资源
    │
    ▼
实例销毁
    │
    ▼
ot_on_app_stop ──► 全局清理（所有插件已销毁）
    │
    ▼
应用关闭
```

## 注意事项

1. **app.start 和 app.stop**：应用级事件，在所有插件初始化后/销毁前触发，用于全局初始化和清理
2. **init 和 ready**：在实例创建后立即调用，用于初始化资源
3. **activate 和 deactivate**：在 `ot_on_enter` 前后调用，用于功能级别的状态管理
4. **suspend 和 resume**：用于空闲管理，suspend 时保存状态，resume 时恢复
5. **destroy**：在实例销毁前调用，用于清理资源
6. 所有生命周期函数返回 0 表示成功，非 0 为错误码
7. 未声明的生命周期事件不会被调用
8. 应用级事件需要在插件实例启动后才能触发
