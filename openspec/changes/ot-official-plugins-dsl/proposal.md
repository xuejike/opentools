## Why
官方插件是插件体系的压力测试：`clipboard-history` 验证后台常驻、事件与大对象路径；`calc-pad` 稿纸与 `json-tool` 工具窗口验证 `text-area` 与自定义组件。验收标准是“剪贴板历史作为插件完整可用，且不改主程序”。

## What Changes
- `clipboard-history`：后台记录文本、HTML、图片、文件列表，多格式还原；快捷键呼出；搜索（子串、全拼、首字母、`#tag`）、固定、标签、删除、容量清理、忽略规则、快速粘贴；设置页（含 `<cb:recorder>`）。逻辑层不依赖 `ot`，openDitto 的 `internal/core` 测试大部分迁移。
- `calc-pad` 稿纸：`dsl` 模式、`<calc:sheet>`（`text-area` 加行号槽加结果列）、多张稿纸、自动保存、限制（50 张、每张 ≤ 64 KB、500 行）。
- `json-tool` 工具窗口：`<json:editor>`（`text-area` 加按可见范围着色）、`<json:tree>`（虚拟列表加缩进行，懒加载，≤ 20 万节点）、JSONPath 子集、校验与一键修复。
- 三个插件的数据模型、权限、资源限制与验收按各自文档。

## Capabilities
### New Capabilities
- `clipboard-history-plugin`: 后台记录、搜索、粘贴还原、忽略、清理、界面。
- `calc-pad-sheet`: 稿纸界面、存储、限制。
- `json-tool-window`: 编辑器、树视图、JSONPath、修复。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增或扩展 `plugins/clipboard-history`、`plugins/calc-pad`、`plugins/json-tool`。
- 依赖 `ot-dsl-plugin-ui`、`ot-background-host-events`、`ot-sdk-multilang-dsl`（Go dsl ViewModel 与组件 ViewModel）、`ot-official-quick-plugins`（引擎）。
- 同步默认不开启；开启 `sheet` 表同步依赖 `ot-sync-s3-git` 的插件数据同步。
