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

```
安装   → 解析 manifest，只常驻“指令表”进核心匹配器（不加载 wasm）
命中   → 懒加载：编译缓存（wazero 磁盘缓存）→ 实例化 → ot_on_enter
隐藏   → ot_on_exit，实例进入冻结（不再被调度）
空闲   → 30 s 无调用，关闭实例释放内存
卸载   → 删除包；可选删除数据（SQLite 文件、授权记录）
```

只有被触发的插件才占用内存，未使用的插件成本只有一行指令表。

### 后台插件

manifest 声明了 `background.events` 的插件（如剪贴板历史监听 `clipboard.change`）不参与空闲卸载，实例常驻：

- 宿主以事件驱动投递（mygo 的剪贴板监听、定时器），空闲时不调度、不占 CPU。
- 安装时单独提示“常驻后台”，并需用户授权对应权限（如 `clipboard.watch`）。
- 内存上限 32 MB，超出则终止实例并提示；崩溃后宿主指数退避重启（最多 3 次，之后停用并通知）。
- 目前可订阅的事件：`clipboard.change`、`window.shown`、`window.hidden`、`timer`（`ot.timer`，最小间隔 1 s）。

### 实例与并发

- 每个插件一个 wasm 实例，**单线程**；宿主对同一实例的调用串行化，不会重入。
- 一次调用超过超时（默认 3 s）即终止实例，下次触发重新实例化；插件状态不保留，需持久化的数据请写 `ot.db`。
- 编译结果按 wasm 内容哈希缓存在磁盘（wazero 的 compilation cache），二次启动免编译。
