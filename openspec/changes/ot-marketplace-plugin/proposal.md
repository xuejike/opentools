## Why

`ot-marketplace-signing` 提供了签名、索引仓库与 `otp` 命令行，但应用内没有市场界面：`plugins/marketplace` 目前是宿主侧 Go 模块，只被 `otp` 使用，其远程拉取与下载安装仍是占位实现。`UI.fig`「06 插件市场」两块画板（浏览、插件详情）给出了目标界面。市场作为**独立插件**（官方签名的 `.otp`，不内嵌主程序）交付：界面可独立迭代、不必随主程序发版，且与第三方插件走完全相同的安装/更新链路，是对市场管线自身的 dogfooding。这是 M4「第三方可发布并被用户安装插件」的最后一环：用户在应用内浏览、安装、更新、回退插件。

## What Changes

- 新增独立 wasm 插件 `com.opentools.marketplace`（`plugin.json` + `templates/*.mgv` + `wasm/`）：官方签名打包为 `.otp`，收录进索引仓库，经安装目录由 `DirSource` 加载，与第三方插件同一条路径；**不内嵌主程序**，可卸载、可独立更新（含自更新）。界面为分类浏览、拼音搜索、官方推荐、最近更新、插件详情（概述/权限/版本历史）、已安装与可更新入口，对照 `UI.fig` 两块画板实现。
- 预装与引导：应用分发携带官方签名的市场 `.otp`（资源文件，非 go:embed），首次启动宿主验签后落位安装目录（离线可完成）；市场被卸载后宿主保留「插件市场/marketplace」引导关键字，触发重新安装并打开。
- 特权权限规则扩展：落实 `docs/17` §4.3 的官方密钥分支——经内置官方公钥验签的已安装插件 SHALL 可声明特权权限并自动授予（锁定）；非官方签名的第三方声明仍直接拒绝。市场插件据此持有 `host.plugins.manage`、`host.settings`。
- 索引拉取与搜索在插件内完成：市场索引仓库为 GitHub 仓库 `xuejike/opentools-index`，默认经 GitHub Raw 以 `net.fetch` 带 ETag 拉取 `index.json`（间隔 ≥ 6 小时，镜像可配置），缓存到插件私有库；本地拼音/关键字搜索，离线可用缓存。
- 扩展 `host.plugins.*` 特权方法（复用现有 `host.plugins.manage`，**不新增权限**）：`install`、`update`、`updateAll`、`rollback`、`updates`、`revoked`、`refreshIndex`。下载、SHA-256 与 ed25519 校验、权限确认对话框（宿主绘制，复用 installer）、失败回滚、上一版本保留全部在宿主执行，与 `otp` 共用 `plugins/marketplace` 客户端库。
- 补齐客户端库的真实实现：远程索引拉取（ETag/镜像）、`.otp` 下载、安装记录与备份落盘（现为内存占位）。
- 安装/卸载/更新/回退后热更新 `DirSource` 与 `Loader`：重新扫描安装目录、加载新实例、刷新关键字索引；已安装 `.otp` 加载时接入签名校验（补 `docs/17` 未完成项）。市场自更新走同一管线：停实例 → 原子替换 → 热重载。
- 后台更新检查用 `timer`；无新增权限可静默更新（设置中可关闭），有新增权限必须经宿主确认；撤下（`revoked`）插件禁用并提示。
- 启用/禁用/卸载复用现有 `host.plugins.*`；镜像与静默更新开关经 `host.settings` 读写。

## Capabilities

### New Capabilities

- `marketplace-plugin-ui`: 市场插件的 DSL 界面：浏览、详情、已安装/可更新、安装/更新/回退交互与状态，对照 UI.fig 画板。
- `marketplace-index-cache`: 插件内索引拉取（ETag、间隔、镜像）、私有库缓存、本地拼音搜索与离线降级。
- `marketplace-host-api`: `host.plugins.*` 安装/更新扩展（复用 `host.plugins.manage`）：宿主侧安装管线（下载→校验→宿主确认→安装→回滚）、更新与权限差异、撤下、安装后热加载、官方签名特权规则。
- `marketplace-standalone`: 独立分发形态：官方签名 `.otp`、预装与首次落位、宿主引导入口、卸载与重装、自更新。

### Modified Capabilities

<!-- 无：openspec/specs 尚无已归档规格；ot-marketplace-signing 的 marketplace-client 行为不变，本变更落实其界面与宿主/插件分工 -->

## Impact

- 新增 `plugins/marketplace/{plugin.json,templates/,wasm/}`；`plugins/marketplace` 现有 Go 代码保留为纯逻辑客户端库（宿主与 otp 共用），补全远程拉取/下载/落盘。市场插件经 `otp build` + 官方密钥 `otp sign` + `otp publish` 收录进索引，**不走 `scripts/buildbuiltin` 内嵌**。
- 新增 `internal/market`（宿主侧市场服务，包装客户端库）、`internal/plugin/host/hostapi/market.go`（`host.plugins.*` 安装/更新扩展，复用 `PermPluginsManage`，不新增权限）。
- 修改 `internal/plugin/permission`（`ValidateForOrigin` 增加官方签名分支）、`internal/pluginsource`（Package 携带签名/keyID 元数据、`Loader.Add` 官方签名自动授予、DirSource 热重载）、`internal/shell`（安装确认对话框接线、引导关键字、安装后刷新关键字索引）。
- 应用分发新增预装资源目录（官方签名市场 `.otp`）；首次启动落位逻辑。
- 依赖 `ot-marketplace-signing`（签名/索引格式/官方公钥内置）、`ot-dsl-plugin-ui`（DSL 渲染）、`ot-wasm-runtime-abi`、`ot-host-api-permissions`、`ot-scheduler`（timer）。
- `plugins/README.md` 更新市场条目（独立官方签名插件，非内置注册表）。