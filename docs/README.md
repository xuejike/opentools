# openTools 文档

> 状态：草案 v0.2　　目标平台：Windows 优先，随后 macOS / Linux

| 文档 | 内容 | 读者 |
|---|---|---|
| [01-overview.md](01-overview.md) | 定位、目标与非目标、资源预算、uTools 功能映射 | 所有人 |
| [02-architecture.md](02-architecture.md) | 总体架构、技术选型、仓库结构、构建测试发布 | 核心开发者 |
| [03-plugin-model.md](03-plugin-model.md) | 插件包结构、`plugin.json`、指令匹配、生命周期 | 核心开发者、插件作者 |
| [04-wasm-abi.md](04-wasm-abi.md) | WASM 接口（ABI v1）：导出、导入、内存与编码、错误、版本 | 核心开发者、SDK 作者 |
| [05-plugin-ui.md](05-plugin-ui.md) | 插件界面：`list` / `dsl` 模式、数据流、对 mygo-dsl 的需求 | 核心开发者、插件作者 |
| [06-host-api.md](06-host-api.md) | 宿主 API（`ot.*`）参考 | 插件作者 |
| [07-security.md](07-security.md) | 权限模型、沙箱、签名、数据隔离 | 所有人 |
| [08-plugin-development.md](08-plugin-development.md) | **插件开发方案**：语言选型、`otp` 工具链、开发/测试/调试/发布流程、最佳实践 | 插件作者 |
| [09-marketplace.md](09-marketplace.md) | 插件市场：Git 索引仓库、收录流程、更新机制 | 插件作者、维护者 |
| [10-roadmap.md](10-roadmap.md) | 路线图、风险与对策、已确认的决策 | 所有人 |
| [11-dev-mode.md](11-dev-mode.md) | **本地开发、测试与验证方案**：dev 模式、开发者控制台、模拟触发、假宿主、场景测试、`otp verify` | 插件作者、核心开发者 |
| [12-local-dev-workflow.md](12-local-dev-workflow.md) | **界面与功能的本地开发、调试、测试**：native 后端与 IDE 断点、状态契约、UI 预览循环、后端矩阵测试 | 插件作者 |
| [13-sync.md](13-sync.md) | **数据同步**：WebDAV（坚果云）/ S3（七牛云）/ Git（Gitee）、E2EE、冲突策略、插件参与方式 | 所有人 |
| [14-sdk.md](14-sdk.md) | **插件 SDK（Go / TS）与 MVVM 编程模型**：ViewModel 约定、自动状态同步、组件 ViewModel、代码生成、TS(AssemblyScript) 的限制 | 插件作者 |
| [15-sdk-languages.md](15-sdk-languages.md) | **多语言 SDK 规范**：与 mygo-dsl 的对照、命名与类型规则、各语言写法、一致性套件、Host API IDL、新语言接入 | 插件作者、SDK 作者 |
| [16-implementation-plan.md](16-implementation-plan.md) | **实施计划**：工作项与 GitHub 议题、OpenSpec change 的对应、依赖图、实施顺序、文档不一致与待确认项 | 开发者、维护者 |
| [18-plugin-ui-dev-plan.md](18-plugin-ui-dev-plan.md) | **插件 UI 开发方案**：基于 OpenPencil 设计稿的画板盘点、设计 token、差距分析、任务分解与验收 | 开发者、插件作者 |
| [19-devconsole-dev-plan.md](19-devconsole-dev-plan.md) | **开发者控制台专项开发方案**：设计规格、接线缺口、时间线/状态树/模拟器对齐、任务分解与验收 | 核心开发者 |
| [plugins/calc-pad.md](plugins/calc-pad.md) | 官方插件设计：计算稿纸（逐行计算、变量、百分比、单位换算、快速计算） | 插件作者、核心开发者 |
| [plugins/json-tool.md](plugins/json-tool.md) | 官方插件设计：JSON 工具（格式化、压缩、校验、转义、树视图、JSONPath） | 插件作者、核心开发者 |
| [plugins/clipboard-history.md](plugins/clipboard-history.md) | 官方插件设计：剪贴板历史 | 插件作者、核心开发者 |
| [plugins/scheduler.md](plugins/scheduler.md) | 官方插件设计：定时任务中心（宿主调度内核 + `timer.*` API + 事件通知） | 插件作者、核心开发者 |

## 术语

| 术语 | 含义 |
|---|---|
| 宿主 | openTools 主程序 |
| 插件 | 以 WASM 运行、由 `.otp` 包分发的扩展 |
| 指令（cmd） | 触发插件功能的匹配规则，如关键字、正则、文件类型 |
| 功能（feature） | 一个插件可含多个功能，每个功能有若干指令 |
| `.mgv` | mygo-dsl 的界面模板文件（Vue 风格） |
| 后台插件 | 声明了 `background.events`、常驻内存并订阅宿主事件的插件 |
