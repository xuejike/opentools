## Context
`docs/02-architecture.md` 规定单进程、插件作为 wasm 在进程内运行；搜索路径不得进入 wasm，以保证延迟。MyGo 目前是 v0.11，API 可能变化。SQLite 纯 Go 驱动的内存与体积可能超预算（文档风险表已列）。

## Goals / Non-Goals
**Goals:**
- 达到 `01-overview` 的预算：常驻内存 ≤ 40 MB（无插件）、空闲 CPU ≈ 0%、快捷键到面板可见 ≤ 50 ms（二次呼出）、冷启动 ≤ 300 ms、安装包 ≤ 25 MB。
- 面板打开后输入到结果刷新在一帧内完成。

**Non-Goals:**
- 不做插件加载、指令匹配（`ot-plugin-manifest-matching`）。
- 不做同步（只预留字段）。
- 不做 macOS / Linux（M5）。

## Decisions
1. **面板窗口常驻、隐藏而非销毁**：二次呼出只需显示窗口，满足 ≤ 50 ms。代价是常驻内存，用预算基准约束。
2. **索引与匹配在内存**：启动时从 SQLite 读入索引，匹配用前缀、拼音、首字母三路，结果按 匹配精度 > 使用频次 排序。
3. **SQLite 先用 `modernc.org/sqlite`**：M1 做基准；超预算再评估 MyGo 官方 SQLite 或精简构建。
4. **设置表带 `updated_at`、`device_id`**：同步引擎（`ot-sync-core-webdav`）直接复用，不做迁移。
5. **基准写成 Go benchmark + 脚本**：CI 保存基线，回归 > 20% 失败。

## Risks / Trade-offs
- MyGo API 变动 → `shell/` 薄封装，锁版本。
- 应用索引的来源在 Windows 上有多种（`.lnk`、UWP、便携应用） → M1 只覆盖开始菜单与用户配置的目录，其余记为后续。
- 全局快捷键与其他启动器冲突 → 默认可改，注册失败给提示并打开设置。

## UI 参考

设计稿：`opentools/docs/UI.fig`（Figma 文件）。界面的布局、间距、配色与亮暗主题以设计稿为准；设计稿与文档描述不一致时，先确认再实现。

- 页面「01 主面板（文件内页面名为 Page 1）」
  - 画板「主面板 · 亮色」
  - 画板「主面板 · 暗色」

设计稿没有“设置页”（快捷键修改等），设置页先按 `.mgv` 通用控件实现，补稿后再对照。
