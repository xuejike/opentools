# 16 实施计划

把 `docs/` 的设计拆成可执行的工作项。每个工作项有一个 GitHub 议题（含任务清单）和一个 OpenSpec change（含 proposal、design、specs、tasks）。总览议题是 [#19](https://github.com/xuejike/opentools/issues/19)。

> OpenSpec change 位于本仓库的 `openspec/changes/<change>/`。实施时用 `/opsx:apply <change>` 逐项推进，勾选 `tasks.md` 后同步勾选对应议题。

## UI 参考

界面设计稿是 [`UI.fig`](UI.fig)（Figma 文件）。布局、间距、配色与亮暗主题以设计稿为准，与文档描述不一致时先确认再实现。各工作项的 `design.md` 与议题里有“UI 参考”一节，`tasks.md` 末尾有“UI 对照”任务。

| 设计稿页面 | 画板 | 工作项 |
|---|---|---|
| Page 1（主面板） | 主面板 · 亮色 / 暗色 | 01 #1 |
| 02 插件界面 | list 模式 · 天气插件 | 03 #3 |
| 02 插件界面 | dsl 模式 · 待办插件（dev） | 08 #8 |
| 03 同步设置 | 1 选择后端、2 坚果云配置与测试连接、3 状态页 | 11 #12（基础版）、15 #15（S3、Git 扩展） |
| 04 安装与权限 | 安装确认 · 权限 | 09 #9 |
| 04 安装与权限 | 安装确认 · 侧载未验证包 | 09 #9、14 #14 |
| 05 开发者控制台 | 时间线、状态树 + 模拟器 | 12 #11 |
| 06 插件市场 | 浏览、插件详情 | 14 #14 |
| 07 计算稿纸 | 快速计算 · 主面板 | 07 #7 |
| 07 计算稿纸 | 计算稿纸 · 亮色 / 暗色 | 13 #13 |
| 08 JSON 工具 | 快速处理 · 主面板 | 07 #7 |
| 08 JSON 工具 | 文本视图、树视图 + JSONPath、错误与修复 | 13 #13 |

设计稿缺少的界面：宿主设置页（快捷键等）、clipboard-history 面板与设置页、控制台的权限/资源/数据库/日志/录制面板、S3 与 Git 的配置页。这些先按文档实现，补稿后再对照。

## 工作项与里程碑

| 议题 | 里程碑 | OpenSpec change | 内容 | 依赖 |
|---|---|---|---|---|
| [#1](https://github.com/xuejike/opentools/issues/1) | M1 | `ot-launcher-core` | 托盘、Alt+Space、面板、应用索引与拼音搜索、SQLite、资源预算 CI | 无 |
| [#2](https://github.com/xuejike/opentools/issues/2) | M2 | `ot-plugin-manifest-matching` | `.otp` 包、`plugin.json` 校验、六类指令匹配 | #1 |
| [#3](https://github.com/xuejike/opentools/issues/3) | M2 | `ot-wasm-runtime-abi` | wazero 宿主、ABI v1、生命周期与限制、`list` 模式 | #2 |
| [#4](https://github.com/xuejike/opentools/issues/4) | M2 | `ot-host-api-permissions` | 分发器、`db/fs/net/system/app/window/state`、权限模型 | #3 |
| [#5](https://github.com/xuejike/opentools/issues/5) | M2 | `ot-go-sdk-mvvm` | Go/TinyGo SDK、规范与一致性套件、Host API IDL、`otp gen` | #3 #4 |
| [#6](https://github.com/xuejike/opentools/issues/6) | M2 | `ot-otp-dev-toolchain` | `otp` 命令、dev 模式、native 后端、`ottest` 与场景测试 | #3 #4 #5 |
| [#7](https://github.com/xuejike/opentools/issues/7) | M2 | `ot-official-quick-plugins` | calc-pad 快速计算与引擎、json-tool 快速处理与引擎 | #3 #5 #6 |
| [#8](https://github.com/xuejike/opentools/issues/8) | M3 | `ot-dsl-plugin-ui` | `dsl` 模式、状态树、宿主原语、自定义组件 | #3 #4 |
| [#9](https://github.com/xuejike/opentools/issues/9) | M3 | `ot-background-host-events` | 后台插件、`clipboard/shortcut/timer/text`、权限界面 | #4 #8 |
| [#10](https://github.com/xuejike/opentools/issues/10) | M3 | `ot-sdk-multilang-dsl` | Go dsl/组件 ViewModel、Rust、TS(AS) | #5 #8 |
| [#11](https://github.com/xuejike/opentools/issues/11) | M3 | `ot-dev-console` | 开发者控制台、会话录制 | #6 #8 #9 |
| [#12](https://github.com/xuejike/opentools/issues/12) | M3 | `ot-sync-core-webdav` | 同步引擎、加密、WebDAV（坚果云）、设置与插件列表同步 | #1 #8 |
| [#13](https://github.com/xuejike/opentools/issues/13) | M3 | `ot-official-plugins-dsl` | clipboard-history、calc-pad 稿纸、json-tool 窗口 | #7 #8 #9 #10 |
| [#14](https://github.com/xuejike/opentools/issues/14) | M4 | `ot-marketplace-signing` | 签名、`otp publish/install/verify`、Git 索引市场、组件源码包 | #2 #4 #6 #8 |
| [#15](https://github.com/xuejike/opentools/issues/15) | M4 | `ot-sync-s3-git` | S3（七牛）、Git（Gitee）、插件数据同步、同步向导 | #12 #4 #6 |
| [#16](https://github.com/xuejike/opentools/issues/16) | M4 | 待拆 | TS 组件 ViewModel、`otp migrate`、Schema-first、二级语言 | #10 |
| [#17](https://github.com/xuejike/opentools/issues/17) | M4 | 待拆 | JSONPath 过滤表达式 | #13 |
| [#18](https://github.com/xuejike/opentools/issues/18) | M5 | 待拆 | macOS/Linux、WebView、截图/OCR、同步 blob/历史整理/冲突界面 | #14 #15 |

## 开发顺序

议题标题里的 `[M2·05]` 表示“里程碑·开发序号”。序号按依赖排好，单人开发时依次做即可。序号与议题编号只有 #11、#12 互换。

| 序号 | 议题 | change | 可并行 |
|---|---|---|---|
| 01 | #1 | `ot-launcher-core` | |
| 02 | #2 | `ot-plugin-manifest-matching` | |
| 03 | #3 | `ot-wasm-runtime-abi` | |
| 04 | #4 | `ot-host-api-permissions` | |
| 05 | #5 | `ot-go-sdk-mvvm` | AssemblyScript 可行性验证可与 03 并行 |
| 06 | #6 | `ot-otp-dev-toolchain` | |
| 07 | #7 | `ot-official-quick-plugins` | M2 收口 |
| 08 | #8 | `ot-dsl-plugin-ui` | |
| 09 | #9 | `ot-background-host-events` | 与 10、11 可并行 |
| 10 | #10 | `ot-sdk-multilang-dsl` | |
| 11 | #12 | `ot-sync-core-webdav` | 存储与引擎部分可在 01 之后提前做 |
| 12 | #11 | `ot-dev-console` | 依赖 09 |
| 13 | #13 | `ot-official-plugins-dsl` | M3 收口 |
| 14 | #14 | `ot-marketplace-signing` | 与 15 可并行 |
| 15 | #15 | `ot-sync-s3-git` | |
| 16 | #16 | 待拆 | |
| 17 | #17 | 待拆 | |
| 18 | #18 | 待拆 | M5 |

## 依赖图

```mermaid
graph LR
  L[#1 launcher-core] --> M[#2 manifest-matching]
  M --> W[#3 wasm-runtime-abi]
  W --> H[#4 host-api-permissions]
  W --> S[#5 go-sdk-mvvm]
  H --> S
  S --> T[#6 dev-toolchain]
  H --> T
  S --> Q[#7 quick-plugins]
  T --> Q
  W --> D[#8 dsl-plugin-ui]
  H --> D
  D --> B[#9 background-host-events]
  S --> X[#10 sdk-multilang-dsl]
  D --> X
  T --> C[#11 dev-console]
  D --> C
  B --> C
  L --> Y[#12 sync-core-webdav]
  D --> Y
  Q --> P[#13 official-plugins-dsl]
  B --> P
  X --> P
  D --> P
  T --> K[#14 marketplace-signing]
  D --> K
  Y --> G[#15 sync-s3-git]
  T --> G
```

## 实施顺序

1. **关键路径**：#1 → #2 → #3 → #4 → #5 → #6 → #7，完成即达到 M2。#3 开工前先做两项验证：TinyGo 的 `wasmexport` 最低版本、`math/big` 与 `encoding/json` 的可用范围（见 [10 待定](10-roadmap.md)）。
2. **可并行**：#1 完成后 #12（同步引擎的存储与引擎部分）可与 M2 并行；#5 的 AssemblyScript 可行性验证可与 #3 并行。
3. **M3 入口**：#8 依赖 mygo-dsl 的扩展点（见下）。#8 之后 #9、#10、#11、#12 可并行，#13 最后收口并作为 M3 验收。
4. **M4**：#14、#15 互相独立，#16、#17 在对应 M3 工作项完成后再拆 OpenSpec。

## 与 mygo-dsl 的衔接

`dsl` 模式依赖 mygo 工作区里的 change `mygo-dsl-plugin-ui-support`（`dsl/ext`、公开 `Resolver`、模板内组件、`Document.Find`、i18n、渲染性能）。它**明确不提供** `stack`、`key-capture`、`pointer-area`、`canvas`，以及 `text-area` 的行号槽、`decorations`、`@viewport`、`@caret`、`@selection`。#8 的处理方式是用 `dsl/ext` 在宿主侧注册这些原语，不强求并入 mygo-dsl 核心。若该 change 的进度与 M3 不匹配，退路见 [05](05-plugin-ui.md#对-mygo-dsl-的需求需与其设计对齐)：先用 JSON 状态加少量固定布局，“有逻辑的组件”推迟到 M4。

## 文档之间的不一致

| 项 | 说明 | 本计划的处理 |
|---|---|---|
| Rust / TS SDK 的里程碑 | [10](10-roadmap.md) 把“Rust/AssemblyScript SDK”列在 M4；[14 §12](14-sdk.md) 与 [15 §14](15-sdk-languages.md) 把 Rust SDK 与 TS(AS) 的 list + dsl 放在 M3，TS 的组件 ViewModel 放在 M4 | 按 14、15 执行：#10 在 M3 做 Rust 与 TS(AS) 的 list + dsl，#16 在 M4 做 TS 组件 ViewModel 等。官方插件的 M3 验收只依赖 Go SDK，不被 Rust/TS 拖住。需要的话调整 10 的表述 |
| `calc-pad`、`json-tool` 拆成两个里程碑 | 10 把快速版放 M2、界面版放 M3 | #7 与 #13 对应，引擎在 #7 完成，#13 复用 |
| 权限界面 | 07 要求安装确认，但完整界面依赖 dsl | #4 做最小可用确认，#9 做完整界面与后台提示 |

## 仍需确认（来自 10 待定）

| 待定项 | 落在 | 决策时点 |
|---|---|---|
| TinyGo `wasmexport` 最低版本、`encoding/json` 可用范围 | #3 任务 1.1 | #3 开工前 |
| `math/big` 在 TinyGo 下的支持 | #7 任务 1.1 | #7 开工前 |
| 管道协议帧格式与 ABI 共用 Schema | #3 任务 3.6、#6 任务 3.1 | M2 |
| AssemblyScript 闭包/装饰器可行性、TinyGo goroutine/`reflect` | #5 任务 1.1、1.2 | M2 |
| `state_set` 大数组局部更新协议（`$splice`） | #8 任务 2.3 | M3 实现时 |
| `text-area` 形态与 `features[].ui` 字段 | #8 任务 4.3 | M3 |
| TS SDK 是否要完整 TypeScript（需 JS 引擎） | #10 与 #16 | 需要你确认；当前按 AssemblyScript 子集 |
| 索引仓库正式名称与镜像策略 | #14 任务 2.1 | M4 |
| SDK 命名规则与 mygo-dsl 实现的逐条核对 | #5 任务 2.1 | mygo-dsl 实现完成后 |
