## Context
匹配必须在宿主内存里完成，不得触发 wasm 加载，否则面板输入路径会被插件拖慢。正则回溯是主要卡顿风险。

## Goals / Non-Goals
**Goals:**
- 清单解析与校验是一个独立 Go 包，宿主与 CLI 复用。
- 每个插件常驻成本只有一行指令表。
- 同一输入命中多个插件时排序稳定、可测试。

**Non-Goals:**
- 不做签名、市场（M4）。
- 不做 wasm 运行（`ot-wasm-runtime-abi`）。
- 不做权限授权界面（`ot-host-api-permissions`、`ot-background-host-events`）。

## Decisions
1. **清单校验独立成包 `internal/plugin/manifest`**：返回带路径的错误列表（如 `features[0].cmds[1].match`），便于 `otp check` 直接输出。
2. **正则只用 Go RE2，加载时编译并缓存**：编译失败视为清单错误，不允许安装。
3. **指令表是只读快照**：安装、卸载时整体替换，匹配线程无锁读取。
4. **`window` 指令只在前台应用变化时重算**，不随每次按键重算。
5. **未签名包标注“未验证”**：本变更先保留字段，M4 接入签名。

## Risks / Trade-offs
- `over` 指令会命中任意文本 → 排序靠后，并在 `otp check` 给警告。
- 插件 `id` 作为数据目录名，需防路径穿越 → 以正则限制字符集，并在解包时拒绝 `..` 与绝对路径。
