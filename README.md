# openTools

**uTools 的开源 Go 原生版：快速、省资源、插件基于 WASM。**

> 状态：规划阶段（M0），尚无可用版本。

- **GUI**：[MyGo](https://github.com/egoist/mygo) 原生 UI，GPU 渲染，无 WebView，纯 Go、零 cgo、单文件。
- **插件界面**：[mygo-dsl](https://github.com/xuejike/mygo-dsl) 的 Vue 风格 `.mgv` 模板，插件管逻辑、宿主渲染。
- **插件**：WASM（[wazero](https://wazero.io) 运行时），沙箱隔离、权限白名单、按需加载、空闲卸载，可用 Go（含 TinyGo）/ Rust 开发，dev 时可用 IDE 断点调试。
- **低占用**：空闲内存目标 ≤ 40 MB，快捷键到面板可见 ≤ 50 ms。

## 文档

- [文档索引](docs/README.md)
  - [概述](docs/01-overview.md) · [架构](docs/02-architecture.md) · [插件模型](docs/03-plugin-model.md) · [WASM ABI](docs/04-wasm-abi.md)
  - [插件界面](docs/05-plugin-ui.md) · [宿主 API](docs/06-host-api.md) · [安全](docs/07-security.md)
  - **[插件开发方案](docs/08-plugin-development.md)** · [插件市场](docs/09-marketplace.md) · [数据同步](docs/13-sync.md) · [本地开发与测试](docs/11-dev-mode.md) · **[界面与功能的本地开发](docs/12-local-dev-workflow.md)** · [路线图与决策](docs/10-roadmap.md)

## 路线图

| 里程碑 | 内容 |
|---|---|
| M1 | 启动器：托盘、全局快捷键、面板、应用搜索（含拼音） |
| M2 | 插件内核：wazero 宿主、ABI v1、列表模式、KV、Go SDK、`otp` CLI |
| M3 | 同步核心（WebDAV/坚果云）、DSL 界面（mygo-dsl）、后台插件、官方剪贴板历史插件、权限 UI |
| M4 | S3（七牛云）/ Git（Gitee）同步、插件市场与签名、多语言 SDK、uTools 迁移指南 |
| M5 | macOS / Linux、可选 WebView 模式、截图/OCR、同步增强 |

## 参与

欢迎通过 Issue 讨论设计（决策记录见 [已确认的决策](docs/10-roadmap.md#已确认的决策)）。

## 协议

[MIT](LICENSE)
