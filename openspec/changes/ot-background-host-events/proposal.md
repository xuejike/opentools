## Why
剪贴板历史这类插件需要常驻后台、订阅事件、注册全局快捷键，并读写剪贴板。剪贴板功能由插件提供，宿主只提供通用能力和后台机制（`docs/10` 已确认的决策 3）。这些能力同时是高风险权限，授权界面必须清楚。

## What Changes
- 后台插件：`background.events` 声明的插件不参与空闲卸载，实例常驻；内存上限 32 MB，超限终止并提示；崩溃后指数退避重启，最多 3 次，之后停用并通知；事件驱动，空闲时不占 CPU。
- 事件：`clipboard.change`、`window.shown`、`window.hidden`、`timer`、`shortcut`。
- 宿主 API：`ot.clipboard`（读写文本、HTML、文件、图片落盘，多格式写入）、`ot.shortcut`、`ot.timer`、`ot.text`（`pinyin`、`match`、`formatDate`、`formatNumber`）。
- 剪贴板事件只带摘要，不向插件投递 `concealed` 内容，大对象落盘由宿主管理。
- 权限界面：安装对话框、后台常驻提示、高风险高亮、设置页的授权管理与撤销、插件详情页常驻显示。
- 界面欺骗防护：窗口标题栏固定显示插件名与图标，授权对话框与设置由宿主绘制。

## Capabilities
### New Capabilities
- `background-plugins`: 后台常驻生命周期、重启与内存限制。
- `host-event-apis`: `ot.clipboard`、`ot.shortcut`、`ot.timer`、`ot.text` 与事件。
- `permission-ui`: 授权对话框、后台提示、设置页、界面欺骗防护。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增 `internal/plugin/background`、`internal/plugin/api` 的四个模块、`internal/ui` 的授权界面。
- 依赖 `ot-host-api-permissions`、`ot-wasm-runtime-abi`、`ot-dsl-plugin-ui`（授权界面用 `.mgv`）。
