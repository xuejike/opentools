## Why
第三方要能发布插件并被用户安装，同时保证供应链安全。`docs/09-marketplace.md` 设计了 Git 索引仓库，`docs/07-security.md` 规定了 ed25519 签名、哈希校验与撤下机制。这是 M4 的验收：“第三方可发布并被用户安装插件”。

## What Changes
- `otp sign`、`otp publish`、`otp install`、`otp verify`（干净安装、升级、压力，强制 wasm，可在无图形环境的 CI 运行）。
- 签名与校验：`.otp` 使用 ed25519；插件 ID 与公钥绑定；未签名或未收录的包标注“未验证”；官方插件的公钥内置在宿主。
- 索引仓库 `xuejike/opentools-index`：`index.json`、`plugins/<id>/{plugin.json,publisher.json,versions/*.json}`、Schema、校验工作流。
- 索引 CI：下载 `.otp` 核对哈希、大小、签名；核对清单与索引记录一致；新增权限打 `permission-change` 标签；禁止的权限组合（如 `clipboard.watch` 加任意 `net:*`）需特别审核。
- 客户端：带 ETag 拉取 `index.json`（间隔 ≥ 6 小时，可配置镜像）、本地拼音/关键字搜索、安装流程（下载、校验、权限确认、失败回滚）、后台更新（无新增权限可静默）、保留上一版本并一键回退、`revoked` 列表禁用与提示。
- 组件库源码包：`otp add ui/<组件>` 把模板与 ViewModel 复制到 `ui/components/vendor/`，命名空间仍是插件自己的。

## Capabilities
### New Capabilities
- `package-signing`: 签名、校验、密钥绑定与轮换。
- `otp-publish-verify`: `sign`、`publish`、`install`、`verify`。
- `marketplace-index`: 索引仓库结构与 CI。
- `marketplace-client`: 拉取、搜索、安装、更新、回滚、撤下。
- `component-source-pack`: `otp add` 与组件库源码包。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增 `internal/plugin/pkg` 的签名校验、`internal/market`、`cmd/otp` 子命令、独立仓库 `opentools-index`。
- 依赖 `ot-plugin-manifest-matching`、`ot-host-api-permissions`、`ot-otp-dev-toolchain`、`ot-dsl-plugin-ui`（组件源码包）。
