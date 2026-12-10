## Why
没有工具链，插件作者就无法在 5 分钟内跑起第一个插件。`docs/08`、`11`、`12` 规定了 `otp` 命令、dev 模式、native 后端与测试方案，是 M2 验收“示例插件运行”的前提。

## What Changes
- `cmd/otp`：`init`、`dev`、`emit`、`check`、`test`、`build`、`pack`（`sign`、`publish`、`install`、`verify` 在 `ot-marketplace-signing`）。
- dev 模式宿主：附着（本机管道，需开启“开发者模式”）、独立实例（`--standalone`）、headless；DEV 徽标；自动授予清单权限但提示；独立数据目录；热重载规则。
- native 后端：与 wasm ABI 同源的管道协议、`OT_DEV_ADDR`、`--wait-debugger`、调试期间挂起超时。
- `otp emit`：模拟全部触发类型；终端版时间线（`--trace`）。
- 假宿主与故障注入：`otp.dev.json` 的 `fake` 与 `chaos`。
- `ottest` 假宿主与场景测试：`tests/*.scenario.json`，`--backend native|wasm|both`。
- `otp check --wasm-compat`（TinyGo 试编译）、`--ui-only` 预览（M2 终端/预览库）。
- 示例插件（`hello`、`translate`、`text-tool`）与项目模板（Go/TinyGo）。

## Capabilities
### New Capabilities
- `otp-cli`: 命令集、项目模板、校验、构建、打包。
- `dev-mode-host`: dev 宿主形态、热重载、权限与数据待遇。
- `native-backend-pipe`: 管道协议、调试支持、与 ABI 的一致性。
- `ottest-scenarios`: 假宿主、故障注入、场景文件与后端矩阵。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增 `cmd/otp`、`templates/`、`examples/plugins/`、`internal/dev`、`ottest` 包。
- 依赖 `ot-wasm-runtime-abi`、`ot-host-api-permissions`、`ot-go-sdk-mvvm`。
- GUI 控制台与会话录制在 `ot-dev-console`。
