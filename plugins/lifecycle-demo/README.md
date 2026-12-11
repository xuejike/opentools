# 生命周期演示插件

这是一个演示插件生命周期回调的示例插件。

## 功能说明

该插件实现了完整的生命周期回调接口，展示了插件在不同阶段可以执行的操作：

- **init**: 插件初始化，分配资源
- **ready**: 插件就绪，可以接收请求
- **activate**: 功能激活，准备处理用户交互
- **deactivate**: 功能停用，清理交互状态
- **suspend**: 插件挂起，保存状态到持久化存储
- **resume**: 插件恢复，从持久化存储恢复状态
- **destroy**: 插件销毁，释放所有资源

## 构建插件

```bash
cd opentools
go run ./scripts/buildbuiltin
```

## 运行测试

```bash
cd opentools
go run test_lifecycle_full.go
```

测试会验证所有生命周期事件是否被正确触发。

## 代码结构

- `plugin.json`: 插件清单，声明支持的生命周期事件
- `wasm/main.go`: 插件实现，包含 LifecycleHandler 接口实现

## 关键代码

### 清单声明

```json
{
  "lifecycle": {
    "hooks": ["init", "ready", "activate", "deactivate", "suspend", "resume", "destroy"]
  }
}
```

### 实现 LifecycleHandler

```go
type LifecycleHandler struct{}

func (h *LifecycleHandler) OnInit() int {
    // 初始化资源
    return 0
}

func (h *LifecycleHandler) OnReady() int {
    // 插件就绪
    return 0
}

// ... 其他生命周期方法
```

### 注册处理器

```go
func init() {
    app = wasmrt.NewApp()
    wasmrt.RegisterLifecycle(&LifecycleHandler{})
}
```

## 预期输出

运行测试后，应该看到类似以下的日志：

```
[插件 com.opentools.lifecycle-demo] INFO [生命周期] init - 插件初始化完成
[插件 com.opentools.lifecycle-demo] INFO [生命周期] ready - 插件已就绪
[插件 com.opentools.lifecycle-demo] INFO [生命周期] activate - 功能即将激活
[插件 com.opentools.lifecycle-demo] INFO [生命周期] suspend - 插件即将挂起
[插件 com.opentools.lifecycle-demo] INFO [生命周期] resume - 插件从挂起恢复
[插件 com.opentools.lifecycle-demo] INFO [生命周期] deactivate - 功能已停用
[插件 com.opentools.lifecycle-demo] INFO [生命周期] destroy - 插件即将销毁
```

## 注意事项

1. 所有生命周期方法返回 0 表示成功，非 0 表示错误
2. `suspend` 阶段应该保存状态，`resume` 阶段应该恢复状态
3. `destroy` 阶段应该释放所有资源
4. 生命周期事件按声明的顺序触发，但实际触发时机由宿主控制
