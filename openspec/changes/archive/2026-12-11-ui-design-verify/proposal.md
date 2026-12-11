## Why

UI 开发目前靠人眼对照 `docs/UI.op` 设计稿调整 `.mgv` 模板，无法自动回答"实现与设计差在哪"。`internal/uitest` 已有像素比对雏形，但截图是占位实现、比对算法会被抗锯齿误报，且只能给出差异百分比，说不出布局偏移与配色错误。设计稿侧数据已验证可完整获取（`op layout` 提供解析后的几何，`op get` 提供 fill 颜色、字体与自动布局规则），MyGo v0.11.1 提供 `Window.CapturePage()` 内容截图 API，自动化验证的条件已经具备。

## What Changes

- 新增设计规格导出：合并 `op layout` 与 `op get` 输出，按画板归一化为 `design-spec.json`（相对坐标、填充色、字体、gap/padding/对齐规则）。
- 新增节点级一致性验证，双维度输出差异：
  - **布局**：静态比对 `.mgv` 声明的结构与布局属性；运行时以截图差异聚类定位偏移区域；
  - **配色**：静态解析主题引用求值实际 hex；运行时按设计节点 bbox 采样截图主色，用 CIEDE2000 色差（ΔE）判定。
- 节点匹配：命名映射表 + 文本内容锚点 + 类型/几何 IoU 兜底。
- 升级 `internal/uitest` 像素比对为抗锯齿感知（pixelmatch 式 YIQ 色差），差异像素聚类为包围盒，作为布局差异的兜底信号。
- 跨仓库改动（`../mygo-dsl`）：预览器新增 `--capture/--exit`（基于 `CapturePage`），CLI 新增模板树 JSON 导出（`inspect`），补齐 `--theme/--mock`。
- 验证报告：JSON（CI 判定）+ Markdown（PR 摘要）+ HTML（设计/实际/diff 三联动叠加图），阈值门禁。
- 非目标：不做像素级 100% 一致强制、不比对字体渲染形状、不自动修改设计稿或模板。

## Capabilities

### New Capabilities

- `design-spec-export`: 从 OpenPencil 设计稿导出归一化的布局与配色规格，供验证消费。
- `ui-conformance-check`: 设计节点与实现组件的匹配，及布局、配色双维度的一致性判定（静态 + 运行时）。
- `ui-verify-report`: 差异报告生成、阈值门禁与 CI 集成。

### Modified Capabilities

<!-- 无：openspec/specs/ 目前为空，不涉及既有规格修改 -->

## Impact

- `internal/uitest`：比对算法升级、差异聚类、设计规格加载；现有 `screenshot.go` 系统截图路径被预览器截图取代。
- 新增验证入口（`scripts/` 导出脚本 + Go 验证命令/测试）。
- 跨仓库依赖 `../mygo-dsl`（go.mod replace）：预览器截图模式、模板树导出、主题/mock 参数；需与其演进对齐，参照 `mygo-dsl-plugin-ui-support` 的协作方式。
- 外部工具依赖：OpenPencil CLI（`@zseven-w/openpencil`，已安装 v0.7.6）；设计基准 PNG 导出可选 Playwright。
- CI：`.github` 新增视觉验证 workflow（Windows runner，GUI 渲染需要）。
- 关联变更：`ot-official-plugins-dsl`、`ot-dsl-plugin-ui` 的 UI 任务验收可直接消费本验证报告。