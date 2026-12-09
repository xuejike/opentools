# 01 概述

## 定位

openTools 是 [uTools](https://u.tools) 的开源、纯 Go 实现：全局快捷键呼出输入框，输入关键字即可启动应用、调用插件、处理文本和文件。

| 目标 | 说明 |
|---|---|
| 纯 Go、零 cgo、单文件 | 基于 [MyGo](https://github.com/egoist/mygo) 原生 UI（GPU 渲染，无 WebView、无 Electron） |
| 低资源占用 | 见下方资源预算，作为验收指标写入 CI 基准测试 |
| 插件基于 WASM | 使用 [wazero](https://wazero.io)（纯 Go 运行时），沙箱隔离，多语言开发 |
| 开源 | MIT 协议，插件包格式与 API 公开 |

## 非目标

- 不兼容 uTools 现有插件（它们依赖 Electron/Node）。迁移指南见 [08 §12](08-plugin-development.md)。
- 不做账号体系、不自建云同步服务：同步使用用户自己的 WebDAV / S3 / Git 存储，端到端加密（[13](13-sync.md)）。
- 首版不内置 WebView 插件界面（可选能力，默认关闭）。

## 资源预算（验收指标）

| 指标 | 目标 |
|---|---|
| 常驻空闲内存（无插件加载） | ≤ 40 MB |
| 常驻空闲 CPU | ≈ 0%（无轮询，事件驱动） |
| 快捷键到面板可见 | ≤ 50 ms（面板创建后隐藏复用，不销毁） |
| 冷启动到可用 | ≤ 300 ms |
| 主程序体积 | ≤ 25 MB |
| 单插件默认内存上限 | 64 MB（可在 manifest 申请，上限 256 MB） |
| 后台插件内存上限 | 32 MB |
| 插件空闲卸载 | 面板隐藏 30 秒后释放实例 |

## uTools 功能映射

| uTools 能力 | openTools 对应 | 阶段 |
|---|---|---|
| 超级面板（输入框 + 结果列表） | MyGo `Panel` 窗口 + 原生列表 | M1 |
| 应用启动搜索（含拼音） | 应用索引 + 拼音匹配 | M1 |
| 插件功能指令：关键字 | `cmds` 类型 `keyword` | M2 |
| 指令：正则 / 任意文本 / 图片 / 文件 / 窗口 | `regex` / `over` / `img` / `files` / `window` | M2 / M4 |
| 插件市场 | Git 索引仓库 + 签名包（[09](09-marketplace.md)） | M4 |
| 内置 API（`utools.*`） | 宿主函数（`ot.*`），见 [06](06-host-api.md) | M2 |
| 独立数据库 `utools.db` | 每插件独立 SQLite 文件（KV + SQL） | M2 |
| 插件界面 | `.mgv` 声明式模板（mygo-dsl，Vue 风格），由宿主渲染 | M3 |
| 剪贴板历史 | **官方 wasm 插件**（后台常驻 + DSL 界面），移植 openDitto 逻辑，不内置在主程序 | M3 |
| 计算 | **官方 wasm 插件**：计算稿纸（快速计算 + 逐行稿纸），见 [plugins/calc-pad.md](plugins/calc-pad.md) | M2 / M3 |
| JSON 格式化 | **官方 wasm 插件**：JSON 工具（快速处理 + 工具窗口），见 [plugins/json-tool.md](plugins/json-tool.md) | M2 / M3 |
| 截图、取色、OCR | 官方插件，视平台能力 | M5 |
| 数据同步 | 端到端加密同步：WebDAV（推荐坚果云）、S3（推荐七牛云）、Git（推荐 Gitee 私有仓库），详见 [13](13-sync.md) | M3 / M4 |
