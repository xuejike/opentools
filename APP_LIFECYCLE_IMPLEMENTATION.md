# 应用级生命周期事件实现总结

## 概述

在原有插件实例级生命周期事件的基础上，新增了**应用级生命周期事件**，允许插件在应用启动和关闭时执行全局初始化和清理操作。

## 新增事件

### 应用级事件

| 事件 | 导出函数 | 触发时机 | 用途 |
|------|----------|----------|------|
| `app.start` | `ot_on_app_start` | 应用启动，所有插件初始化后 | 全局初始化、注册全局资源 |
| `app.stop` | `ot_on_app_stop` | 应用关闭，所有插件销毁前 | 全局清理、保存全局状态 |

### 与实例级事件的区别

- **应用级事件**：在整个应用生命周期中只触发一次，作用于所有已加载的插件
- **实例级事件**：在插件实例创建/销毁时触发，作用于单个插件实例

## 实现内容

### 1. 清单声明

在 `plugin.json` 中声明应用级事件：

```json
{
  "lifecycle": {
    "hooks": ["app.start", "app.stop", "init", "ready", "destroy"]
  }
}
```

### 2. SDK 接口

`LifecycleHandler` 接口新增两个方法：

```go
type LifecycleHandler interface {
    // 应用级事件
    OnAppStart() int  // 应用启动时调用
    OnAppStop() int   // 应用关闭时调用
    
    // 实例级事件（保持不变）
    OnInit() int
    OnReady() int
    OnActivate() int
    OnDeactivate() int
    OnSuspend() int
    OnResume() int
    OnDestroy() int
}
```

### 3. Wasm 导出函数

新增两个 wasm 导出函数：

```go
//go:wasmexport ot_on_app_start
func otOnAppStart() int32 { return dispatchAppStart() }

//go:wasmexport ot_on_app_stop
func otOnAppStop() int32 { return dispatchAppStop() }
```

### 4. 宿主支持

在 `Loader` 中新增 `FireAppLifecycle` 方法，遍历所有已加载的插件触发应用级事件：

```go
func (l *Loader) FireAppLifecycle(ctx context.Context, hook string) {
    // 获取所有已加载的插件
    l.mu.Lock()
    entries := make(map[string]*entry, len(l.entries))
    for id, e := range l.entries {
        entries[id] = e
    }
    l.mu.Unlock()

    // 遍历所有插件，触发应用级事件
    for id, e := range entries {
        l.fireLifecycle(ctx, id, e.pkg.Manifest, hook)
    }
}
```

## 使用示例

### 清单声明

```json
{
  "id": "com.example.app",
  "name": "应用",
  "lifecycle": {
    "hooks": ["app.start", "app.stop", "init", "destroy"]
  }
}
```

### 插件实现

```go
package main

import (
    "github.com/xuejike/opentools/sdk/go/wasmrt"
)

func init() {
    app = wasmrt.NewApp()
    wasmrt.RegisterLifecycle(&LifecycleHandler{})
}

type LifecycleHandler struct {
    globalData map[string]interface{}
}

// 应用级事件
func (h *LifecycleHandler) OnAppStart() int {
    // 应用启动，所有插件已初始化
    // 可以执行全局初始化，如注册全局资源、建立连接等
    h.globalData = make(map[string]interface{})
    wasmrt.Log(1, "应用启动，执行全局初始化")
    return 0
}

func (h *LifecycleHandler) OnAppStop() int {
    // 应用关闭，所有插件即将销毁
    // 可以执行全局清理，如保存全局状态、关闭连接等
    wasmrt.Log(1, "应用关闭，执行全局清理")
    h.globalData = nil
    return 0
}

// 实例级事件
func (h *LifecycleHandler) OnInit() int {
    // 插件实例初始化
    wasmrt.Log(1, "插件实例初始化")
    return 0
}

func (h *LifecycleHandler) OnDestroy() int {
    // 插件实例销毁
    wasmrt.Log(1, "插件实例销毁")
    return 0
}
```

## 生命周期流程

```
应用启动
    │
    ▼
[所有插件实例创建]
    │
    ▼
ot_on_app_start ──► 全局初始化（所有插件已初始化）
    │
    ▼
[插件运行期间]
    │
    ▼
ot_on_app_stop ──► 全局清理（所有插件即将销毁）
    │
    ▼
[所有插件实例销毁]
    │
    ▼
应用关闭
```

## 触发时机

### 应用启动流程

1. 加载所有插件清单
2. 创建所有插件实例（触发 `init`、`ready`）
3. **触发 `app.start`**（所有插件已就绪）
4. 应用进入运行状态

### 应用关闭流程

1. 应用开始关闭
2. **触发 `app.stop`**（所有插件仍在运行）
3. 销毁所有插件实例（触发 `destroy`）
4. 应用退出

## 测试验证

运行测试后，所有生命周期事件都被正确触发：

```
✓ [生命周期] app.start - 已触发
✓ [生命周期] init - 已触发
✓ [生命周期] ready - 已触发
✓ [生命周期] activate - 已触发
✓ [生命周期] deactivate - 已触发
✓ [生命周期] destroy - 已触发
✓ [生命周期] app.stop - 已触发
```

## 修改的文件

### 核心实现

- `internal/plugin/manifest/manifest.go`: 添加 `app.start`、`app.stop` 常量
- `sdk/go/wasmrt/wasmrt.go`: 添加 `OnAppStart`、`OnAppStop` 接口方法
- `sdk/go/wasmrt/abi_wasip1.go`: 添加 wasm 导出函数
- `internal/pluginsource/loader.go`: 添加 `FireAppLifecycle` 方法

### 文档和示例

- `docs/plugin-func.md`: 更新生命周期文档
- `plugins/lifecycle-demo/plugin.json`: 更新示例清单
- `plugins/lifecycle-demo/wasm/main.go`: 更新示例实现

## 使用场景

### 1. 全局资源管理

```go
func (h *LifecycleHandler) OnAppStart() int {
    // 初始化全局共享资源
    h.globalData = make(map[string]interface{})
    
    // 注册全局事件监听
    wasmrt.Call("event.subscribe", map[string]string{
        "event": "app.global.update",
    }, nil)
    
    return 0
}

func (h *LifecycleHandler) OnAppStop() int {
    // 保存全局状态
    wasmrt.Call("db.kv.set", map[string]interface{}{
        "key":   "global-state",
        "value": h.globalData,
    }, nil)
    
    return 0
}
```

### 2. 跨插件协调

```go
func (h *LifecycleHandler) OnAppStart() int {
    // 通知其他插件应用已启动
    wasmrt.Call("event.publish", map[string]interface{}{
        "event": "app.started",
        "data": map[string]interface{}{
            "timestamp": time.Now().Unix(),
        },
    }, nil)
    
    return 0
}
```

### 3. 全局缓存预热

```go
func (h *LifecycleHandler) OnAppStart() int {
    // 预加载常用数据到缓存
    cache := make(map[string]interface{})
    
    // 从持久化存储加载
    var result struct {
        Value json.RawMessage `json:"value"`
    }
    if err := wasmrt.Call("db.kv.get", map[string]string{
        "key": "hot-data",
    }, &result); err == nil {
        json.Unmarshal(result.Value, &cache)
    }
    
    h.cache = cache
    return 0
}
```

## 注意事项

1. **触发顺序**：`app.start` 在所有插件 `init`/`ready` 之后触发
2. **实例要求**：应用级事件需要插件实例已启动才能触发
3. **执行时间**：应用级事件应该快速完成，避免阻塞应用启动/关闭
4. **错误处理**：返回非 0 值会记录日志，但不会阻止其他插件接收事件
5. **幂等性**：应用级事件可能因重启而多次触发，确保实现幂等

## 与现有事件的关系

| 事件类型 | 触发频率 | 作用范围 | 典型用途 |
|---------|---------|---------|---------|
| `app.start`/`app.stop` | 应用生命周期一次 | 所有插件 | 全局初始化/清理 |
| `init`/`destroy` | 实例生命周期一次 | 单个插件 | 实例资源管理 |
| `activate`/`deactivate` | 功能激活时 | 单个插件 | 功能状态管理 |
| `suspend`/`resume` | 空闲管理 | 单个插件 | 状态保存/恢复 |

## 后续优化建议

1. 添加应用级事件的超时控制
2. 支持应用级事件的优先级（某些插件先于其他插件接收）
3. 添加应用级事件的状态查询 API
4. 提供应用级事件的调试和监控工具
