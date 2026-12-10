## Why
M2 只有终端版 dev 输出。`docs/11-dev-mode.md` 的 GUI 开发者控制台、状态树编辑、模拟器与会话录制要等 dsl 界面可用（M3）后实现。它把手工测试固化成场景测试，是 dev 体验验收的另一半。

## What Changes
- 开发者控制台窗口（`.mgv`），每个 dev 插件一个标签页，仅 dev 模式出现，发布版宿主不含入口。
- 面板：时间线、状态树（可编辑）、模拟器、权限、资源、数据库（只读）、日志、录制。
- 会话录制：开始/停止，导出为 `tests/*.scenario.json`，可被 `otp test` 回放。
- 预览联动：`--ui-only` 的 mock 切换、状态树编辑、事件日志、组件画廊集成到控制台。
- 后台插件的事件吞吐与资源面板。

## Capabilities
### New Capabilities
- `dev-console-panels`: 各面板的行为。
- `session-recording`: 录制与导出场景。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增 `internal/dev/console`，与 `ot-otp-dev-toolchain` 的 dev 通道对接。
- 依赖 `ot-dsl-plugin-ui`、`ot-otp-dev-toolchain`、`ot-background-host-events`（后台事件面板）。
