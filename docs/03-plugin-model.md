# 03 插件模型

## 包结构（`.otp`，zip）

```
my-plugin.otp
├─ plugin.json      清单
├─ plugin.wasm      入口模块
├─ logo.png
├─ ui/*.mgv         界面模板（ui.mode 为 dsl 时），及其引用的 icons/、images/
├─ assets/...       可选资源，只读挂载到 wasm 的 /assets
└─ SIGNATURE        ed25519 签名（otp sign 生成，见 07）
```

## `plugin.json`

```json
{
  "id": "dev.example.hello",
  "name": "你好",
  "version": "0.1.0",
  "apiVersion": 1,
  "minHostVersion": "0.2.0",
  "author": "example",
  "license": "MIT",
  "homepage": "https://github.com/example/hello",
  "main": "plugin.wasm",
  "logo": "logo.png",
  "memoryMB": 32,
  "background": { "events": ["clipboard.change"] },
  "permissions": ["db", "net:api.example.com"],
  "features": [
    {
      "code": "hello",
      "explain": "打招呼",
      "cmds": [
        "hello",
        { "type": "regex", "label": "转换数字", "match": "/^\\d+$/" },
        { "type": "files", "label": "处理文件", "extensions": ["png", "jpg"] }
      ]
    }
  ],
  "ui": {
    "mode": "dsl",
    "templates": ["ui/main.mgv"],
    "view": "main",
    "state": ["query", "items"],
    "actions": ["remove", "clear"]
  },
  "lifecycle": {
    "hooks": ["init", "ready", "destroy"]
  },
  "i18n": { "en": { "name": "Hello", "features": { "hello": "Say hello" } } }
}
```

### 字段说明

| 字段 | 必填 | 说明 |
|---|---|---|
| `id` | 是 | 反向域名风格，`^[a-z0-9]+(\.[a-z0-9-]+)+$`，全局唯一，也是数据目录名 |
| `name` / `version` | 是 | 显示名；语义化版本 |
| `apiVersion` | 是 | 插件使用的 ABI 版本，见 [04](04-wasm-abi.md#版本协商) |
| `minHostVersion` | 否 | 要求的宿主最低版本 |
| `main` | 是 | wasm 入口文件 |
| `memoryMB` | 否 | 线性内存上限，默认 64，最大 256；后台插件上限 32 |
| `background.events` | 否 | 需要常驻并订阅的宿主事件，见下文生命周期 |
| `permissions` | 否 | 申请的权限，见 [07](07-security.md) |
| `features[]` | 是 | 功能列表，每个功能有 `code`（插件内唯一）、`explain` 和 `cmds` |
| `features[].ui` | 否 | 功能级界面声明，格式同下方 `ui`，**覆盖插件级 `ui`**；一个插件的不同功能可用不同模式（如快速计算用 `list`、稿纸用 `dsl`），见 [calc-pad](plugins/calc-pad.md) |
| `ui.mode` | 否 | `none`（默认，仅后台/即时执行）、`list`、`dsl` |
| `ui.templates` / `ui.view` | `dsl` 必填 | 模板文件列表（支持通配符，如 `ui/components/*.mgv`）；默认打开的视图名（`<template name>`）。模板里可用 `<component>` 声明本插件的组合组件，见 [05](05-plugin-ui.md#插件自定义组件) |
| `ui.namespace` | 否 | 插件组件的命名空间，默认取插件 ID 最后一段；`^[a-z][a-z0-9]{1,15}$`，不能是保留字（`ot` `mgv` `host` `official` `plugin` `app`）；引用写法 `<ns:name>`，只在本插件内有效 |
| `ui.state` / `ui.actions` | 否 | 声明状态键与动作名，供 `otp check` 在打包期校验模板里的名字，不影响运行 |
| `sync` | 否 | 声明参与同步的表与 KV，见 [13](13-sync.md#6-插件如何参与同步)；表需使用 UUID/ULID 主键 |
| `lifecycle` | 否 | 声明插件需要接收的生命周期事件，见下文[生命周期事件](#生命周期事件) |
| `provides` | 否 | 暴露给其他插件调用的函数列表，见 [插件间函数](plugin-func.md#插件间函数调用) |
| `requires` | 否 | 依赖的其他插件函数列表（格式：`pluginID/funcName`），自动转换为权限 |
| `i18n` | 否 | 按语言覆盖 `name` 与 `features` 的 `explain` |

## 指令类型

| 类型 | 写法 | 匹配对象 | `ot_on_enter` 的 `payload` |
|---|---|---|---|
| `keyword` | 字符串 `"hello"` | 输入与关键字匹配（前缀、拼音全拼与首字母） | 无 |
| `regex` | `{type, label, match, minLength?}` | 输入文本匹配正则（Go RE2 语法，加载时编译） | `{text}` |
| `over` | `{type, label, exclude?}` | 任意文本（兜底，慎用，排序靠后） | `{text}` |
| `files` | `{type, label, extensions?, fileType?, minLen?, maxLen?}` | 用户已选中的文件/文件夹 | `[{path, name, isDir}]` |
| `img` | `{type, label}` | 选中的图片 | `{path}`（宿主落盘后的临时文件） |
| `window` | `{type, label, match}` | 当前前台应用（进程名、标题的正则） | `{app, title, pid}` |

- 文本类指令的输入来源：面板输入框，或“超级面板”选中的文本。
- 匹配在宿主内存里完成，不加载 wasm；正则必须使用 RE2 子集，避免回溯导致的卡顿。
- 同一输入命中多个插件时，按 匹配精度 > 使用频次 > 安装时间 排序。

## 生命周期

### 生命周期概览

```
安装   → 解析 manifest，只常驻"指令表"进核心匹配器（不加载 wasm）
命中   → 懒加载：编译缓存（wazero 磁盘缓存）→ 实例化 → 生命周期回调
隐藏   → ot_on_exit，实例进入冻结（不再被调度）
空闲   → 30 s 无调用，触发 suspend 回调，关闭实例释放内存
卸载   → 触发 destroy 回调，删除包；可选删除数据（SQLite 文件、授权记录）
```

只有被触发的插件才占用内存，未使用的插件成本只有一行指令表。

### 生命周期事件

插件可以在 `plugin.json` 中声明需要接收的生命周期事件：

```json
{
  "lifecycle": {
    "hooks": ["app.start", "app.stop", "init", "ready", "activate", "deactivate", "suspend", "resume", "destroy"]
  }
}
```

#### 应用级事件

| 事件 | 导出函数 | 触发时机 | 用途 |
|------|----------|----------|------|
| `app.start` | `ot_on_app_start` | 应用启动，所有插件初始化后 | 全局初始化、注册全局资源 |
| `app.stop` | `ot_on_app_stop` | 应用关闭，所有插件销毁前 | 全局清理、保存全局状态 |

#### 实例级事件

| 事件 | 导出函数 | 触发时机 | 用途 |
|------|----------|----------|------|
| `init` | `ot_on_init` | 实例创建后 | 初始化资源 |
| `ready` | `ot_on_ready` | 初始化完成 | 准备接收请求 |
| `activate` | `ot_on_activate` | 功能激活前（`ot_on_enter` 之前） | 准备用户交互 |
| `deactivate` | `ot_on_deactivate` | 功能停用后（`ot_on_exit` 之后） | 清理交互状态 |
| `suspend` | `ot_on_suspend` | 空闲挂起前 | 保存状态 |
| `resume` | `ot_on_resume` | 从挂起恢复时 | 恢复状态 |
| `destroy` | `ot_on_destroy` | 销毁前 | 释放资源 |

#### 生命周期流程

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

#### 实现示例

```go
package main

import (
    "github.com/xuejike/opentools/sdk/go/wasmrt"
)

func init() {
    app = wasmrt.NewApp()
    // 注册生命周期处理器
    wasmrt.RegisterLifecycle(&LifecycleHandler{})
}

type LifecycleHandler struct {
    data map[string]interface{}
}

// 应用级事件
func (h *LifecycleHandler) OnAppStart() int {
    wasmrt.Log(1, "应用启动，执行全局初始化")
    return 0
}

func (h *LifecycleHandler) OnAppStop() int {
    wasmrt.Log(1, "应用关闭，执行全局清理")
    return 0
}

// 实例级事件
func (h *LifecycleHandler) OnInit() int {
    h.data = make(map[string]interface{})
    wasmrt.Log(1, "插件初始化完成")
    return 0
}

func (h *LifecycleHandler) OnSuspend() int {
    // 保存状态到持久化存储
    wasmrt.Call("db.kv.set", map[string]interface{}{
        "key": "state", "value": h.data,
    }, nil)
    return 0
}

func (h *LifecycleHandler) OnResume() int {
    // 从持久化存储恢复状态
    var result struct {
        Value json.RawMessage `json:"value"`
    }
    wasmrt.Call("db.kv.get", map[string]string{"key": "state"}, &result)
    json.Unmarshal(result.Value, &h.data)
    return 0
}

func (h *LifecycleHandler) OnDestroy() int {
    h.data = nil
    wasmrt.Log(1, "插件即将销毁，清理资源")
    return 0
}
```

详细文档见 [插件间函数与生命周期](plugin-func.md#插件生命周期)。

### 后台插件

manifest 声明了 `background.events` 的插件（如剪贴板历史监听 `clipboard.change`）不参与空闲卸载，实例常驻：

- 宿主以事件驱动投递（mygo 的剪贴板监听、定时器），空闲时不调度、不占 CPU。
- 安装时单独提示"常驻后台"，并需用户授权对应权限（如 `clipboard.watch`）。
- 内存上限 32 MB，超出则终止实例并提示；崩溃后宿主指数退避重启（最多 3 次，之后停用并通知）。
- 目前可订阅的事件：`clipboard.change`、`window.shown`、`window.hidden`、`timer`（`ot.timer`，最小间隔 1 s）。

### 实例与并发

- 每个插件一个 wasm 实例，**单线程**；宿主对同一实例的调用串行化，不会重入。
- 一次调用超过超时（默认 3 s）即终止实例，下次触发重新实例化；插件状态不保留，需持久化的数据请写 `ot.db`。
- 编译结果按 wasm 内容哈希缓存在磁盘（wazero 的 compilation cache），二次启动免编译。
