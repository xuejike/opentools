## Context
插件被视为不可信代码，最坏情况下只能做用户授权过的事，且不能拖垮宿主。TinyGo 标准库的本地化支持有限，所以日期与数字格式化由宿主提供（属于 M3 的 `ot.text`）。

## Goals / Non-Goals
**Goals:**
- 每个 `call` 都经过同一个权限检查入口，没有绕过路径。
- `ot.db` 隔离、限额、禁用危险语句。
- 拒绝与降级行为可测试（故障注入依赖这一点）。

**Non-Goals:**
- 不做授权对话框的完整视觉设计。
- 不做签名与市场权限审核（`ot-marketplace-signing`）。

## Decisions
1. **方法表驱动**：每个方法在表里登记 `同步/异步`、所需权限、参数 Schema；分发器只读该表。这张表同时是 Host API IDL 的来源（`ot-go-sdk-mvvm`）。
2. **权限在调用时检查，不在加载时检查**：撤销立即生效。
3. **`ot.db` 基于独立 SQLite 文件**：禁用 `ATTACH`、`load_extension` 与路径相关 `PRAGMA`；单库默认 256 MB；单次查询返回 4 MB。
4. **`ot.fs` 的 scope 由用户在授权时选择的目录决定**，私有数据目录无需授权。
5. **`ot.net` 由宿主代发**：只允许清单域名，重定向目标再次检查，不开放 socket。

## Risks / Trade-offs
- SQLite 驱动内存偏大 → 复用 `ot-launcher-core` 的基准结论。
- 路径穿越与符号链接 → `fs` 一律规范化后再比较 scope 前缀，并拒绝越界的符号链接。
- 授权疲劳 → 只对中高风险权限弹窗，`db`、`notify`、`window` 默认授予。
