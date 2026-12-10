## Why
openTools 要先有一个能独立使用的启动器：托盘常驻、全局快捷键呼出面板、搜索应用并启动。它是后面所有插件能力的载体，也是资源预算（`docs/01-overview.md`）的第一个检验点。里程碑 M1 的验收是“可替代基础启动器”。

## What Changes
- 新建 Go 工程骨架（`cmd/opentools`、`internal/{shell,ui,core,index,store}`），模块路径 `github.com/xuejike/opentools`，MyGo 版本锁定，`shell/` 只做薄封装。
- `shell`：托盘、全局快捷键（默认 `Alt+Space`，可改，注册失败给提示）、面板窗口的显示与隐藏、设置窗口入口。
- `ui`：面板与设置页用 `.mgv` 模板编写（依赖 `mygo-dsl-plugin-ui-support` 的成果），搜索结果走原生列表。
- `index`：Windows 应用索引（开始菜单快捷方式等）、拼音全拼与首字母匹配、使用频次（MRU）。
- `core`：输入到结果的同步内存匹配，不加载任何 wasm。
- `store`：SQLite（纯 Go 驱动）保存设置、索引、使用频次；设置表带修改时间，预留设备 ID 与混合逻辑时钟，为同步做准备（只预留，不实现同步）。
- CI：测试、资源基准（常驻内存、冷启动、呼出延迟、安装包体积），回归超过预算 20% 即失败。

## Capabilities
### New Capabilities
- `launcher-shell`: 托盘、全局快捷键、面板窗口生命周期、设置入口。
- `launcher-search`: 应用索引、拼音匹配、使用频次排序、结果列表。
- `launcher-store`: SQLite 存储、设置表、同步预留字段。
- `launcher-budget`: 资源预算与 CI 基准。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增仓库目录与 `go.mod`、`mygo.json`、`.github/workflows/ci.yml`。
- 依赖 MyGo v0.11、`mygo-dsl`、`modernc.org/sqlite`、`go-pinyin`。
- 本变更之后，插件相关变更（`ot-plugin-manifest-matching` 起）才有宿主可挂接。
