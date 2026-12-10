## Why
用户有多台设备，需要在不自建服务器的前提下同步设置与插件列表。`docs/13-sync.md` 设计了“每设备追加日志”的同步引擎：不依赖锁与条件写，默认端到端加密，后端可换。M3 先交付引擎核心加 WebDAV（坚果云），M4 再接 S3 与 Git。

## What Changes
- 同步引擎：每设备只写自己的目录（`heads/<deviceId>.head`、`devices/<id>/log|snapshot`），一次列目录探测所有设备更新；分段哈希校验；快照与日志压缩。
- 变更模型：`{hlc, device, ns, table, pk, op, cols}`，混合逻辑时钟，按行 LWW，墓碑保留 30 天，被覆盖版本进 `_ot_conflicts` 保留 30 天，应用幂等。
- 加密：Argon2id 派生主密钥，XChaCha20-Poly1305，路径作为附加认证数据；口令与后端凭据只存系统凭据库；恢复密钥。
- 调度：本地变更防抖 30 s，两次上传间隔 ≥ 60 s，定时拉取（WebDAV 10 min），启动、唤醒、网络恢复立即同步，失败指数退避，认证失败暂停。
- `Remote` 接口与 WebDAV 实现（`PROPFIND`、`GET`、`PUT`、`DELETE`、`MKCOL`），坚果云预设，不使用锁与 `If-Match`，`Probe` 测试连接。
- 同步范围：宿主设置、已安装插件列表（授权不跨设备）。
- 备份导入导出（兜底）。
- 同步设置页的基础版本：选择后端、填凭据、口令、测试连接、立即同步、状态。
- 对 `ot-launcher-core` 的设置表字段复用（修改时间、设备 ID）。

## Capabilities
### New Capabilities
- `sync-engine`: 日志、head、快照、HLC、冲突、调度。
- `sync-encryption`: 密钥派生、对象加密、凭据保存、恢复密钥。
- `sync-webdav-backend`: `Remote` 接口与 WebDAV/坚果云实现。
- `sync-scope-backup`: 同步范围、设置页基础版、导入导出。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增 `internal/sync`、`internal/sync/remote/webdav`、`internal/store` 的 outbox 与 HLC。
- 依赖 `ot-launcher-core`（`store`）与 `ot-dsl-plugin-ui` 的宿主 `.mgv` 能力。
- 插件数据同步、S3、Git 在 `ot-sync-s3-git`。
