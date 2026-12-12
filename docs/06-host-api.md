# 06 宿主 API（`ot.*`）

通过 ABI 的 `call("<ns>.<method>", args)` 调用，参数与结果为 JSON，SDK 做类型化封装。表中“同步 / 异步”见 [04](04-wasm-abi.md#同步与异步)；“权限”见 [07](07-security.md)。

## ot.window

| 方法 | 同步 | 权限 | 说明 |
|---|---|---|---|
| `hide()` | 同步 | `window` | 隐藏面板 |
| `setHeight(n)` | 同步 | `window` | 调整面板高度（受上限约束） |
| `setSubInput(placeholder)` | 同步 | `window` | 启用子输入框并设占位文本，变化触发 `ot_on_search` |
| `show(view)` | 同步 | `window` | 切换 `dsl` 视图（模板里的 `<template name>`） |

## ot.state

| 方法 | 同步 | 说明 |
|---|---|---|
| `set(patch)` | 同步 | 等价于导入 `state_set`，提交状态补丁 |
| `get(key)` | 同步 | 读取宿主状态树里由界面修改的值（如 `v-model` 的最新值） |

## ot.clipboard

| 方法 | 同步 | 权限 | 说明 |
|---|---|---|---|
| `readText()` | 同步 | `clipboard.read` | 读文本 |
| `readHtml()` | 同步 | `clipboard.read` | 读 HTML |
| `readFiles()` | 同步 | `clipboard.read` | 读文件列表 |
| `readImage()` | 异步 | `clipboard.read` | 图片落盘，返回路径句柄 |
| `writeText(s)` / `writeFormats({...})` | 同步 | `clipboard.write` | 写入一种或多种格式（还原历史项时用） |

事件 `clipboard.change`（需 `clipboard.watch` 与 `background.events`）：

```json
{ "kind": "clipboard.change", "seq": 1024, "formats": ["text", "html"],
  "text": "前 200 字符摘要", "size": 5321, "files": 0, "image": false,
  "source": { "app": "chrome.exe", "title": "..." }, "concealed": false }
```

只带摘要；全文用 `readText()` 按需读取。宿主不向插件投递 `concealed:true` 的内容。

## ot.shortcut

| 方法 | 同步 | 权限 | 说明 |
|---|---|---|---|
| `register(name, accelerator)` | 同步 | `shortcut` | 注册全局快捷键；冲突返回 `invalid_argument`；触发时投递 `{kind:"shortcut", name}` |
| `unregister(name)` | 同步 | `shortcut` | 取消 |

## ot.timer

定时任务 API。插件可注册一次性或周期性任务，到期后宿主以事件通知归属插件执行。
任务持久化在宿主级 SQLite，重启应用后任务仍在。

| 方法 | 同步 | 权限 | 说明 |
|---|---|---|---|
| `timer.register` | 同步 | `timer` | 注册任务：`{name, kind, delayMs/at/intervalMs, payload?, misfire?, notify?}` → `{id, name, nextRunAt}` |
| `timer.cancel` | 同步 | `timer` | 取消任务：`{name}` 或 `{id}` |
| `timer.list` | 同步 | `timer` | 列出自己的任务 |

**任务类型**：
- `kind: "once"`：一次性任务，需指定 `delayMs`（相对延时）或 `at`（绝对时间，Unix 毫秒）
- `kind: "every"`：周期任务，需指定 `intervalMs`（最小 1000 ms）

**到期通知**：
- 定向投递 `ot_on_event`：`{kind:"timer", name, args:{taskId, payload, scheduledAt, firedAt, misfired}}`
- 总线事件 `system.timer.fired`：仅摘要，供 UI/调试
- 可选 `notify` 字段：触发时发布插件事件，实现跨插件通知

**misfire 策略**（错过触发的补偿）：
- `skip`（默认）：跳过，重新计算下次触发
- `fireOnce`：立即补发一次

**配额**：每插件 ≤50 任务，payload ≤4 KB。

**管理界面**：内置插件 `com.opentools.scheduler`（定时任务中心）提供任务列表、启停、删除、立即触发、执行历史查看。

## ot.text

| 方法 | 同步 | 说明 |
|---|---|---|
| `pinyin(s)` | 同步 | 返回 `{full, initials}`（全拼与首字母），供插件做拼音搜索 |
| `match(query, candidates)` | 同步 | 宿主侧的模糊/拼音匹配并排序，返回索引与分数 |
| `formatDate(ts, pattern)` / `formatNumber(n, opts)` | 同步 | 本地化日期与数字格式化（TinyGo 等环境的标准库本地化支持有限，由宿主统一提供） |

## ot.db（插件私有 SQLite）

每个插件一个独立文件，插件之间不可见。

| 方法 | 同步 | 说明 |
|---|---|---|
| `get(k)` `put(k, v)` `del(k)` `list(prefix)` | 同步 | KV 便捷接口（内部为 `kv` 表） |
| `exec(sql, args)` | 同步 | 执行写语句，返回 `{changes, lastInsertId}` |
| `query(sql, args)` | 同步 | 查询，返回行数组 |
| `tx(stmts)` | 同步 | 事务，`[{sql, args}]` 要么全成功要么回滚 |

限制：单库 256 MB（可由用户调整）；禁用 `ATTACH`、`load_extension`、`PRAGMA` 中的路径相关项；单次查询返回上限 4 MB。数据库迁移由插件自行用 `PRAGMA user_version` 管理。

## ot.fs

| 方法 | 同步 | 权限 | 说明 |
|---|---|---|---|
| `read(path, {offset, length})` | 异步 | `fs:<scope>` | 分块读取 |
| `write(path, data)` | 异步 | `fs:<scope>` | 写入 |
| `list(dir)` / `stat(path)` / `remove(path)` | 异步 | `fs:<scope>` | 目录与文件操作 |
| `data(name)` | 同步 | 无 | 取插件私有数据目录里的路径（图片缓存等，卸载时可随数据一起删除） |

`fs:<scope>` 的 scope 只能是用户在授权对话框里选定的目录；插件私有数据目录（`data()`）无需授权。

## ot.net

| 方法 | 同步 | 权限 | 说明 |
|---|---|---|---|
| `fetch({url, method, headers, body, timeoutMs})` | 异步 | `net:<host>` | 宿主代发，仅允许 manifest 列出的域名（含重定向目标检查）；响应体上限 16 MB |

## ot.system

| 方法 | 同步 | 权限 | 说明 |
|---|---|---|---|
| `open(pathOrUrl)` | 异步 | `shell`（URL 与文件管理器打开除外） | 用系统默认方式打开 |
| `notify(title, body)` | 同步 | `notify` | 系统通知 |
| `paste(text)` | 异步 | `input.paste` | 把文本粘贴到前台应用（先写入剪贴板再模拟粘贴，可选还原原剪贴板） |
| `pasteFormats({...})` | 异步 | `input.paste` | 粘贴多种格式 |

## ot.app

| 方法 | 同步 | 说明 |
|---|---|---|
| `version()` | 同步 | 宿主与 ABI 版本 |
| `locale()` / `theme()` | 同步 | 语言与亮暗主题，变更时投递事件 |
| `has(method)` | 同步 | 能力探测 |
| `newId()` | 同步 | 生成 ULID，作为参与同步的表的主键（[13](13-sync.md)） |
| `foreground()` | 同步 | 当前前台应用（进程名、标题），供“还原到来源应用”等场景 |

## ot.sync（只读）

| 方法/事件 | 同步 | 说明 |
|---|---|---|
| `status()` | 同步 | 是否启用同步、上次同步时间、是否有待上传变更 |
| 事件 `sync.applied` | - | 远端变更已写入本地：`{tables, count}`，仅投递给声明了 `sync` 的插件，插件应刷新界面状态 |

插件不能读写远端，也接触不到同步口令与后端凭据。

## ot.ui（组件，由 SDK 内部使用）

| 方法 | 同步 | 说明 |
|---|---|---|
| `emit(target, name, args)` | 同步 | 组件向父级模板发出事件；业务代码通过 SDK 的 `Emit(...)` 使用，不直接调用 |

## SDK 形态

SDK 以 `sdk/go`、`sdk/ts`（AssemblyScript 子集）、`sdk/rust` 提供，**编程模型是 MVVM（见 [14](14-sdk.md)）**：封装 `call`/`result` 的内存往返、`ot_alloc`/`ot_free`、异步 handle 到回调的映射、JSON 编解码。用法见 [08](08-plugin-development.md)。
