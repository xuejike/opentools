# 开发者工具插件

本目录存放面向插件开发者的调试与开发工具插件。与 `plugins/` 下的内置 wasm 插件（settings、clipboard 等）走同一条加载链路（wasm + plugin.json + templates），但有以下区别：

1. **仅在开发者模式开启时登记加载**：普通用户看不到入口，发布版宿主可通过构建标签排除产物
2. **特权权限**：可申请 `host.dev.*` 等特权权限（内置或官方签名可获），用于调试其他插件
3. **崩溃隔离**：控制台自身崩溃不影响宿主与被调试插件

## 当前插件

| 插件 | ID | 说明 | 权限 |
|---|---|---|---|
| devconsole | `com.opentools.devconsole` | 开发者控制台：时间线、状态树编辑、模拟触发、故障注入、录制场景 | `host.dev.*`、`db` |

## 目录约定

```
plugins/dev/<name>/
├── plugin.json        # 清单：权限、功能、ui.state / ui.actions
├── templates/*.mgv    # DSL 模板
├── wasm/main.go       # wasm 入口：用 sdk/go/wasmrt 注册处理器
└── 纯逻辑包           # 可脱离宿主单元测试
```

## 分发策略（两步走）

| 阶段 | 分发 | 特权授予 | 前提 |
|---|---|---|---|
| **当前** | 内置内嵌（`go:embed`），dev 门控登记 | 内置特权自动授予 | 无 |
| **将来** | 官方签名 `.otp`，市场收录 | 官方密钥签名校验 | 市场/密钥就绪 |

两阶段插件代码完全一致，迁移只改来源（Origin）与授予路径。

## 开发流程

```bash
# 编译所有内置 wasm 插件（含 dev/ 下的）
go run ./scripts/buildbuiltin

# 开发期覆盖（免重编主程序）
OT_BUILTIN_DIR=plugins/dev/devconsole go run ./cmd/opentools

# 端到端测试
go test ./internal/pluginruntime
```

## 关联文档

- [docs/19-devconsole-dev-plan.md](../../docs/19-devconsole-dev-plan.md)：开发者控制台专项开发方案
- [docs/11-dev-mode.md](../../docs/11-dev-mode.md)：dev 模式设计
- [docs/17-builtin-as-wasm.md](../../docs/17-builtin-as-wasm.md)：内置插件 WASM 化方案
