## Why
插件系统的第一层是“包长什么样、什么时候被命中”。`docs/03-plugin-model.md` 定义了 `.otp` 包与 `plugin.json`，以及六种指令类型。只有清单解析与匹配先落地，运行时（`ot-wasm-runtime-abi`）和工具链（`ot-otp-dev-toolchain`）才有共同的数据结构。

## What Changes
- `internal/plugin/pkg`：`.otp`（zip）解包、目录结构校验、安装与卸载、插件数据目录。
- `plugin.json` 解析与校验：必填字段、`id` 正则、版本、`apiVersion`、`memoryMB` 范围、`features[]`、`ui`、`sync`、`i18n`。
- 指令表：安装时只把指令表常驻内存，不加载 wasm。
- 指令匹配：`keyword`、`regex`（RE2）、`over`、`files`、`img`、`window`；排序按 匹配精度 > 使用频次 > 安装时间。
- 校验共享库：`otp check` 与宿主安装共用同一份校验代码。

## Capabilities
### New Capabilities
- `plugin-package`: `.otp` 包结构、安装、卸载、数据目录。
- `plugin-manifest`: `plugin.json` 字段与校验规则。
- `command-matching`: 六类指令的匹配、排序、`payload` 形态。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增 `internal/plugin/pkg`、`internal/plugin/manifest`、`internal/core` 中的指令匹配。
- 依赖 `ot-launcher-core` 的 `core`、`store`。
- 签名校验不在本变更内（见 `ot-marketplace-signing`），本变更只允许本地侧载并标注“未验证”。
