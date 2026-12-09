# 10 路线图、风险与决策

## 路线图

| 里程碑 | 内容 | 验收 |
|---|---|---|
| M0 规划 | 文档、仓库、协议、CI 骨架 | 文档评审通过 |
| M1 启动器 | 托盘、`Alt+Space`、面板、应用索引、拼音搜索 | 达到资源预算；可替代基础启动器 |
| M2 插件内核 | 官方 `calc-pad` 的快速计算与 `json-tool` 的快速处理（均为 `list` 模式，作为首批官方示例插件验证 ABI）、wazero 宿主、manifest、ABI v1、`list` 模式、`ot.db`（KV+SQL）、Go/TinyGo SDK（MVVM 的 list 模式 ViewModel）、SDK 规范/一致性套件/Host API IDL（[15](15-sdk-languages.md)）、**native 开发后端（管道传输、IDE 断点调试）、状态契约与 `otp gen`**、`otp init/dev/emit/check/test/build/pack`、dev 模式（附着/独立/headless、假宿主、故障注入）、`ottest` 与场景测试、示例插件 | 示例插件运行；空闲卸载、权限拒绝、超时与内存限制生效 |
| M3 DSL 界面、同步核心与剪贴板插件 | `dsl` 模式（对接 mygo-dsl）、后台插件与事件、`ot.clipboard` / `ot.shortcut` / `ot.timer` / `ot.text`、权限 UI、开发者控制台与会话录制、官方 `clipboard-history`、`calc-pad` 稿纸与 `json-tool` 工具窗口（界面组件由插件自带，基于 `text-area` 等宿主原语）、**插件自定义组件**（`<component>`、命名空间 `<ns:name>`，仅当前插件可见，依赖 mygo-dsl 扩展）、**多语言 MVVM SDK**（Go 的 dsl ViewModel 与组件 ViewModel、Rust、TS(AS)，见 [14](14-sdk.md)、[15](15-sdk-languages.md)）、**同步引擎核心 + WebDAV（坚果云）+ 设置/插件列表同步 + 备份导入导出**（[13](13-sync.md)） | 剪贴板历史作为插件完整可用，且不改主程序；后台插件内存 ≤ 32 MB |
| M4 生态 | **S3（七牛云）、Git（Gitee）同步后端与插件数据同步**、Git 索引市场、`otp sign/publish/install/verify`、签名校验、Rust/AssemblyScript SDK | 第三方可发布并被用户安装插件 |
| M5 扩展 | macOS / Linux、可选 WebView 模式、截图/OCR、同步的文件 blob / Git 历史整理 / 冲突记录界面 | 三平台发布 |

## 风险与对策

| 风险 | 对策 |
|---|---|
| MyGo 版本较新，API 可能变动 | `shell/` 薄封装；锁定版本；及时反馈上游 |
| Go 编译的 wasm 体积大（数 MB）、启动慢 | 推荐 TinyGo / Rust；wazero 编译缓存；SDK 默认模板用 TinyGo |
| TinyGo 对 `wasmexport` 与标准库支持有限 | M2 开工前验证最低版本并写入文档；SDK 自带轻量 JSON；标准 Go 作为备选 |
| wasm 内无线程，长任务卡顿 | 异步宿主调用；单次调用超时；后台任务由宿主调度 |
| 前端开发者门槛（不提供 JS/TS 运行时） | AssemblyScript 可选；评估
| 全局快捷键与其他启动器冲突 | 默认 `Alt+Space` 可改；注册失败给出提示（MyGo 文档已有范式） |
| mygo-dsl 仍在开发，扩展点（动态 ViewModel、通用变更钩子）可能不匹配 | M3 前对齐 [05](05-plugin-ui.md) 的需求表；必要时由 openTools 贡献到 mygo-dsl；过渡方案见 05 |
| 后台常驻插件吃内存、读取敏感内容 | 单独授权与提示；内存上限与超限终止；保密内容不投递；事件驱动无轮询 |
| wasm 内处理图片/大文本剪贴板内存压力 | 事件只带摘要，正文按需读取；大对象落盘由宿主管理，插件只拿路径句柄 |
| 恶意插件 / 供应链攻击 | 签名 + 哈希 + 权限变更审核 + 撤下机制（[07](07-security.md)、[09](09-marketplace.md)） |
| 无 Component Model | ABI 版本号 `apiVersion`；待 wazero 支持后迁移，保留向后兼容层 |
| SQLite 纯 Go 驱动内存/体积偏大 | M1 基准测量；超预算评估 MyGo 官方 SQLite 插件或精简构建 |

## 已确认的决策

1. 默认全局快捷键 `Alt+Space`，用户可改；注册失败时提示。
2. 数据层使用 SQLite（宿主配置与索引；每个插件独立的 SQLite 文件）。
3. 剪贴板功能由**插件**提供（官方 `clipboard-history` wasm 插件，M3），不内置在主程序；宿主只提供 `ot.clipboard`、`clipboard.change` 事件、`ot.shortcut`、`ot.text.pinyin` 等通用能力和后台插件机制。openDitto 的逻辑移植到插件中。
4. 插件市场使用 Git 索引仓库（索引文件 + 包哈希 + 签名，通过 PR 收录）。
5. 项目协议：MIT。
6. 插件界面使用 mygo-dsl 的 `.mgv` 模板（Vue 风格），插件负责状态与逻辑，宿主负责渲染；列表搜索结果走原生 `list` 模式。
7. 同步支持 WebDAV（推荐坚果云）、S3（推荐七牛云）、Git（推荐 Gitee 私有仓库）三种后端；每设备追加日志模型，不依赖锁与条件写；默认端到端加密。详见 [13](13-sync.md)。

8. 插件可以**自带组件**（模板，可选配组件 ViewModel），范围限定为当前插件并带命名空间（引用写 `<ns:name>`）；宿主只提供原语，不再提供高层组件；不开放原生渲染代码的注册，不支持跨插件共享组件（组件库以源码包形式复制进插件）。详见 [05](05-plugin-ui.md#插件自定义组件)。
9. 插件 SDK 采用 **MVVM 编程模型**（导出字段=状态、方法=动作、改字段自动更新），**与 mygo-dsl 的 ViewModel 约定对齐**；一级支持 Go、Rust、TypeScript（实际为 AssemblyScript 子集），其他语言可基于语言无关的规范与一致性套件接入；ABI 对作者不可见。详见 [14](14-sdk.md)、[15](15-sdk-languages.md)。

## 待定

- `text-area` 原语（decorations / @viewport）的形态与 `features[].ui` 清单字段（M3，calc-pad、json-tool 依赖）；`math/big` 在 TinyGo 下的支持（M2）。
- 管道协议帧格式与 wasm ABI 的共用 Schema（M2）。
- TinyGo 的 `wasmexport` 最低版本与 `encoding/json` 可用范围（M2 验证）。
- `state_set` 对大数组的局部更新协议（M3 实现时确认，见 05）。
- 索引仓库的正式名称与镜像策略。
- 插件自定义组件与新原语（`text-area` 等）需要 mygo-dsl 扩展，且与其“不做插槽”的非目标冲突（见 [05](05-plugin-ui.md#插件自定义组件)）；不被接受时的退路是只做 props + emits。
- SDK 命名规则与 mygo-dsl 实际实现的逐条核对（其实现完成后，见 [15 §4](15-sdk-languages.md)）。
- TS SDK 是否需要完整 TypeScript（需 JS 引擎）：当前为 AssemblyScript 子集，待你确认（[14 §13](14-sdk.md)）。
- AssemblyScript 的闭包/装饰器可行性、TinyGo 的 goroutine/reflect（M2 验证）。
