# 插件文档更新总结

## 更新日期
2026-12-11

## 更新内容

本次文档更新主要添加了**插件生命周期功能**的详细说明，包括应用级事件和实例级事件。

## 更新的文档

### 1. `docs/03-plugin-model.md`

**更新内容：**

- ✅ 更新了 `plugin.json` 示例，添加 `lifecycle` 字段
- ✅ 更新了字段说明表格，添加 `lifecycle`、`provides`、`requires` 字段说明
- ✅ 重写了"生命周期"章节，包含：
  - 生命周期概览流程图
  - 应用级事件说明（`app.start`、`app.stop`）
  - 实例级事件说明（`init`、`ready`、`activate`、`deactivate`、`suspend`、`resume`、`destroy`）
  - 完整的生命周期流程图
  - 实现示例代码
  - 后台插件说明
  - 实例与并发说明

**新增章节：**
- [生命周期事件](#生命周期事件)
- [应用级事件](#应用级事件)
- [实例级事件](#实例级事件)
- [生命周期流程](#生命周期流程)
- [实现示例](#实现示例)

### 2. `docs/08-plugin-development.md`

**更新内容：**

- ✅ 在"5.1 事件驱动"后新增"5.1.1 生命周期回调"章节
- ✅ 添加了生命周期清单声明示例
- ✅ 添加了完整的生命周期实现示例代码
- ✅ 添加了生命周期事件一览表
- ✅ 添加了注意事项说明
- ✅ 在"6. 数据与状态"章节添加了状态保存与恢复的示例

**新增章节：**
- [5.1.1 生命周期回调](#511-生命周期回调)
- [状态保存与恢复](#状态保存与恢复)

### 3. `docs/plugin-func.md`

**更新内容：**

- ✅ 添加了"插件生命周期"完整章节
- ✅ 添加了应用级事件和实例级事件的详细说明
- ✅ 添加了清单声明示例
- ✅ 添加了完整的实现示例
- ✅ 添加了生命周期流程图
- ✅ 添加了注意事项

**新增章节：**
- [插件生命周期](#插件生命周期)
- [生命周期阶段](#生命周期阶段)
- [清单声明](#清单声明-1)
- [实现示例](#实现示例-1)
- [生命周期流程图](#生命周期流程图)
- [注意事项](#注意事项)

## 文档结构

### 生命周期相关内容分布

| 文档 | 内容定位 | 详细说明 |
|------|----------|----------|
| `03-plugin-model.md` | 清单结构、生命周期概览 | 完整的字段说明、事件列表、流程图 |
| `08-plugin-development.md` | 开发指南、编程模型 | 如何在插件中使用生命周期回调 |
| `plugin-func.md` | 插件间函数与生命周期 | 完整的 API 文档、示例、注意事项 |

### 交叉引用

- `03-plugin-model.md` → `plugin-func.md#插件生命周期`
- `08-plugin-development.md` → `03-plugin-model.md#生命周期事件`
- `08-plugin-development.md` → `plugin-func.md#插件生命周期`

## 新增内容统计

| 文档 | 新增章节数 | 新增代码示例数 | 新增表格数 |
|------|-----------|---------------|-----------|
| `03-plugin-model.md` | 5 | 1 | 2 |
| `08-plugin-development.md` | 2 | 2 | 1 |
| `plugin-func.md` | 6 | 2 | 2 |
| **总计** | **13** | **5** | **5** |

## 关键概念

### 应用级事件 vs 实例级事件

| 特性 | 应用级事件 | 实例级事件 |
|------|-----------|-----------|
| 触发频率 | 应用生命周期一次 | 实例生命周期一次 |
| 作用范围 | 所有插件 | 单个插件 |
| 事件 | `app.start`、`app.stop` | `init`、`ready`、`activate` 等 |
| 典型用途 | 全局初始化/清理 | 实例资源管理 |

### 生命周期流程

```
应用启动
    ↓
[所有插件实例创建] → init → ready
    ↓
ot_on_app_start (全局初始化)
    ↓
[插件运行期间]
    ↓
ot_on_app_stop (全局清理)
    ↓
[所有插件实例销毁] → destroy
    ↓
应用关闭
```

## 使用场景示例

### 1. 全局资源管理

```go
func (h *LifecycleHandler) OnAppStart() int {
    // 初始化全局共享资源
    globalData = make(map[string]interface{})
    return 0
}

func (h *LifecycleHandler) OnAppStop() int {
    // 保存全局状态
    wasmrt.Call("db.kv.set", map[string]interface{}{
        "key": "global-state", "value": globalData,
    }, nil)
    return 0
}
```

### 2. 状态保存与恢复

```go
func (h *LifecycleHandler) OnSuspend() int {
    // 空闲挂起前保存状态
    wasmrt.Call("db.kv.set", map[string]interface{}{
        "key": "work-state", "value": currentWork,
    }, nil)
    return 0
}

func (h *LifecycleHandler) OnResume() int {
    // 从挂起恢复时恢复状态
    var result struct {
        Value json.RawMessage `json:"value"`
    }
    wasmrt.Call("db.kv.get", map[string]string{"key": "work-state"}, &result)
    json.Unmarshal(result.Value, &currentWork)
    return 0
}
```

## 验证结果

- ✅ 所有测试通过
- ✅ 文档交叉引用正确
- ✅ 代码示例语法正确
- ✅ 表格格式正确

## 后续建议

1. **添加视频教程**：制作生命周期功能的使用教程视频
2. **完善示例插件**：在 `plugins/` 目录下添加更多生命周期示例
3. **FAQ 文档**：创建生命周期相关的常见问题文档
4. **最佳实践**：总结生命周期使用的最佳实践和常见陷阱

## 相关链接

- [插件模型文档](./03-plugin-model.md)
- [插件开发指南](./08-plugin-development.md)
- [插件间函数与生命周期](./plugin-func.md)
- [生命周期实现总结](../APP_LIFECYCLE_IMPLEMENTATION.md)
- [生命周期演示插件](../plugins/lifecycle-demo/README.md)
