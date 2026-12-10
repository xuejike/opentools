## Why
M3 只有 WebDAV 后端，且只同步宿主设置与插件列表。M4 要补齐 S3（七牛云）与 Git（Gitee）后端，让插件数据（如稿纸、待办）也能逐个开启同步，并提供完整的设置向导与状态页。

## What Changes
- S3 后端：自带精简 SigV4 客户端，只用 `PutObject`、`GetObject`、`HeadObject`、`DeleteObject`、`ListObjectsV2`（失败回退 V1）；七牛云预设；首次“测试连接”探测（写、读、列、删、列分页、含中文与特殊字符的键）。
- Git 后端：`go-git` 纯 Go，HTTPS 加私人令牌，浅克隆，一次同步 = `fetch`、应用、提交、`push`；`push` 被拒时重新 `fetch` 再 `push`；Gitee 预设；仅在同步时加载。
- 插件数据同步：`plugin.json` 的 `sync` 声明（表、主键、`lww`、`kv`、`localOnlyPrefix`）；对声明的表安装触发器写 `_ot_outbox`；应用远端变更时关闭触发器；`sync.applied` 事件；`ot.sync.status()`；用户在“同步 → 插件数据”逐个开启；`otp check` 校验表主键等要求。
- schema 版本：高版本插件产生的记录放入 `_ot_pending`，等本机插件升级后再应用。
- 完整的设置向导与状态页。

## Capabilities
### New Capabilities
- `sync-s3-backend`: S3 协议最小操作集、七牛预设、探测。
- `sync-git-backend`: Git 后端流程、Gitee 预设、历史膨胀提示。
- `sync-plugin-data`: 插件数据同步的声明、触发器、事件、校验。
- `sync-settings-wizard`: 向导、状态页、逐插件开关。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增 `internal/sync/remote/{s3,git}`，扩展 `internal/sync` 与 `internal/plugin/api`（`ot.sync`）。
- 依赖 `ot-sync-core-webdav`、`ot-host-api-permissions`、`ot-otp-dev-toolchain`（`otp check` 规则）。
- 历史整理（孤儿提交重置）、文件 blob、冲突记录界面、按列合并留在 M5。
