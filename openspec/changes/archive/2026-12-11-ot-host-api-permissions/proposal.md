## Why
插件通过 `call("<ns>.<method>", args)` 使用宿主能力，宿主必须在每次调用时检查权限。`docs/06-host-api.md` 列出 API，`docs/07-security.md` 定义权限模型与沙箱。M2 的验收要求“权限拒绝、超时、内存限制生效”，所以分发器、核心 API 与权限检查要放在同一个变更里。

## What Changes
- 统一分发器：按方法名路由到模块，做权限检查、参数校验、限流、同步/异步区分，wasm 与 native 管道共用。
- M2 范围内的核心 API：`ot.window`、`ot.state`、`ot.db`（KV + SQL + 事务）、`ot.fs`、`ot.net`、`ot.system`（`open`、`notify`、`paste`）、`ot.app`（`version` `locale` `theme` `has` `newId` `foreground`）。
- 权限模型：清单声明、安装时确认、可撤销、撤销后返回 `permission_denied`；高风险权限单独高亮。
- 数据隔离：每插件独立 SQLite 文件与私有目录，配额，日志不记录敏感参数。
- `net` 只允许清单中的域名并检查重定向目标，响应体上限 16 MB。

不在本变更：`ot.clipboard`、`ot.shortcut`、`ot.timer`、`ot.text`（见 `ot-background-host-events`）、`ot.sync`（见 `ot-sync-core-webdav`）。

## Capabilities
### New Capabilities
- `host-api-dispatch`: 分发器、同步/异步、限流、错误码、能力探测。
- `host-api-core-modules`: `window` `state` `db` `fs` `net` `system` `app` 的行为与限制。
- `permission-model`: 权限清单、授权与撤销、数据隔离、资源配额。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增 `internal/plugin/api`、`internal/plugin/perm`。
- 依赖 `ot-wasm-runtime-abi`（`call` 挂接点）与 `ot-plugin-manifest-matching`（`permissions` 字段）。
- 权限授权对话框先做最小可用版本，完整 UI 在 `ot-background-host-events`。
