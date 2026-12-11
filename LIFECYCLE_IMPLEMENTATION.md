# 插件生命周期功能实现总结

## 概述

本次实现为 OpenTools 插件系统添加了完整的生命周期管理功能，允许插件在关键阶段执行初始化和清理操作。

## 实现内容

### 1. 清单声明 (manifest)

在 `plugin.json` 中添加 `lifecycle` 字段：

```json
{
  "lifecycle": {
    "hooks": ["init", "ready", "activate", "deactivate", "suspend", "resume", "destroy"]
  }
}
```

**修改文件：**
- `internal/plugin/manifest/manifest.go`: 添加 Lifecycle 结构体和常量
- `internal/plugin/manifest/validate.go`: 添加生命周期校验逻辑
- `internal/plugin/manifest/lifecycle_test.go`: 添加单元测试

### 2. SDK 支持 (wasmrt)

提供 `LifecycleHandler` 接口供插件实现：

```go
type LifecycleHandler interface {
    OnInit() int
    OnReady() int
    OnActivate() int
    OnDeactivate() int
    OnSuspend() int
    OnResume() int
    OnDestroy() int
}
```

**修改文件：**
- `sdk/go/wasmrt/wasmrt.go`: 添加 LifecycleHandler 接口和分发函数
- `sdk/go/wasmrt/abi_wasip1.go`: 添加生命周期导出函数

### 3. 宿主支持 (host)

在插件实例中添加生命周期回调机制：

**修改文件：**
- `internal/plugin/host/host.go`: Instance 添加 suspended 状态和回调
- `internal/pluginsource/loader.go`: 添加 fireLifecycle 方法
- `internal/pluginsource/adapter.go`: OnOpen/OnClose 触发 activate/deactivate

### 4. 生命周期阶段

| 阶段 | 导出函数 | 触发时机 | 用途 |
|------|----------|----------|------|
| init | ot_on_init | 实例创建后 | 初始化资源 |
| ready | ot_on_ready | 初始化完成 | 准备接收请求 |
| activate | ot_on_activate | 功能激活前 | 准备用户交互 |
| deactivate | ot_on_deactivate | 功能停用后 | 清理交互状态 |
| suspend | ot_on_suspend | 空闲挂起前 | 保存状态 |
| resume | ot_on_resume | 从挂起恢复 | 恢复状态 |
| destroy | ot_on_destroy | 销毁前 | 释放资源 |

## Demo 插件

创建了 `plugins/lifecycle-demo` 示例插件，完整演示了所有生命周期回调的使用。

**文件结构：**
```
plugins/lifecycle-demo/
├── plugin.json          # 清单文件
├── wasm/
│   └── main.go         # 插件实现
└── README.md           # 使用说明
```

## 验证结果

运行测试后，所有生命周期事件都被正确触发：

```
✓ [生命周期] init - 已触发
✓ [生命周期] ready - 已触发
✓ [生命周期] activate - 已触发
✓ [生命周期] suspend - 已触发
✓ [生命周期] resume - 已触发
✓ [生命周期] deactivate - 已触发
✓ [生命周期] destroy - 已触发
```

## 使用示例

### 1. 声明生命周期

在 `plugin.json` 中声明需要的事件：

```json
{
  "lifecycle": {
    "hooks": ["init", "ready", "suspend", "resume", "destroy"]
  }
}
```

### 2. 实现回调

```go
type MyLifecycleHandler struct {
    data map[string]interface{}
}

func (h *MyLifecycleHandler) OnInit() int {
    h.data = make(map[string]interface{})
    wasmrt.Log(1, "初始化完成")
    return 0
}

func (h *MyLifecycleHandler) OnSuspend() int {
    // 保存到 db.kv
    wasmrt.Call("db.kv.set", map[string]interface{}{
        "key": "state",
        "value": h.data,
    }, nil)
    return 0
}

func (h *MyLifecycleHandler) OnResume() int {
    // 从 db.kv 恢复
    var result struct {
        Value json.RawMessage `json:"value"`
    }
    wasmrt.Call("db.kv.get", map[string]string{
        "key": "state",
    }, &result)
    json.Unmarshal(result.Value, &h.data)
    return 0
}
```

### 3. 注册处理器

```go
func init() {
    app = wasmrt.NewApp()
    wasmrt.Register(app)
    wasmrt.RegisterLifecycle(&MyLifecycleHandler{})
}
```

## 技术细节

### 1. 命名空间隔离

- 生命周期函数名使用 `ot_on_` 前缀
- 每个插件独立管理自己的生命周期状态
- 未声明的事件不会被调用

### 2. 状态管理

- `suspended` 标志位跟踪挂起状态
- 自动在调用时恢复（resume）
- 支持手动触发 suspend/resume

### 3. 错误处理

- 所有生命周期方法返回 0 表示成功
- 非 0 返回值记录日志但不中断流程
- 挂起/恢复失败不影响插件运行

## 测试覆盖

- 清单校验测试：验证 lifecycle 字段格式
- 生命周期触发测试：验证所有事件正确触发
- 状态管理测试：验证 suspend/resume 状态保持

## 后续优化建议

1. 添加生命周期超时控制
2. 支持异步生命周期回调
3. 添加生命周期事件统计
4. 提供生命周期调试工具

## 相关文件

- `docs/plugin-func.md`: 更新的使用文档
- `plugins/lifecycle-demo/`: 示例插件
- `internal/plugin/manifest/`: 清单解析
- `sdk/go/wasmrt/`: SDK 实现
- `internal/plugin/host/`: 宿主实现
- `internal/pluginsource/`: 插件加载器
