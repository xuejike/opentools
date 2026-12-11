## 1. 设计规格导出（design-spec-export）

- [x] 1.1 编写 `scripts/export-design-spec.mjs`：调用 `op page list` / `op layout --file` / `op get --file --depth` 采集全部画板与节点数据（仅 `--file` 模式，不依赖运行实例）
- [x] 1.2 实现按节点 id 合并 layout 几何与 get 详情（fill/字体/自动布局规则），坐标转画板相对值，`fill_container` 采用 layout 解析值
- [x] 1.3 实现画板主题识别（亮色/暗色 → light/dark）与界面归属，输出 `internal/uitest/testdata/design-spec.json`，节点顺序稳定
- [x] 1.4 验证确定性：对同一 `.op` 连续导出两次结果一致；将规格文件提交入库

## 2. 比对核心算法（纯 Go，无外部依赖）

- [x] 2.1 在 `internal/uitest` 实现 CIEDE2000 色差（ΔE）函数，单测覆盖标准色对与分级阈值（<2 通过 / 2~5 警告 / ≥5 失败）
- [x] 2.2 升级 `VisualComparator`：YIQ 感知色差 + 抗锯齿邻域判定（pixelmatch 式），保持现有 API 兼容，`visual_test.go` 全部通过
- [x] 2.3 实现差异像素网格连通域聚类，输出差异包围盒列表；单测验证成片偏移产生聚类、抗锯齿边缘不计入
- [x] 2.4 实现区域主色提取（直方图众数 + 文本反差色簇，剔除抗锯齿边缘像素），单测用合成图验证背景/文本采样

## 3. mygo-dsl 跨仓库扩展（../mygo-dsl）

- [x] 3.1 `cmd/mygo-dsl` 新增 `inspect` 子命令：加载 `.mgv` 导出模板树 JSON（tag/id/props 原始值/文本字面量/children），附 schema 说明与测试
- [x] 3.2 `mygo-dsl-preview` 新增 `--capture <path> --exit`：设定窗口尺寸 → 等待渲染稳定 → `Window.CapturePage()` → 落盘退出；确认返回尺寸为逻辑还是物理像素并记录
- [x] 3.3 补齐预览器预留参数 `--theme`（亮/暗主题切换）与 `--mock`（示例数据文件），用 JSON 结果截图验证生效
- [x] 3.4 opentools 更新 go.mod replace 指向的 mygo-dsl 版本，消费 inspect JSON 时做 schema 校验，版本不匹配报清晰中文错误

## 4. 静态一致性验证（ui-conformance-check 静态层）

- [x] 4.1 实现 design-spec.json 加载器与 `.mgv` inspect JSON 加载器（Go 结构体 + 校验）
- [x] 4.2 实现节点匹配：显式映射表（`testdata/node-map.json`）> 文本内容锚点 > 类型+几何 IoU 贪心兜底；未匹配报缺失/多余（动态列表项豁免）
- [x] 4.3 实现静态布局比对：结构对应、gap/padding/对齐、声明尺寸，±2px 容差可配置；单测覆盖不符/容差内/缺失三类
- [x] 4.4 实现静态配色比对：解析 `theme.xxx` 引用求值实际 hex（对接 mygo-dsl 主题定义），与设计 fill 做 ΔE 分级；单测覆盖主题求值与三级判定
- [x] 4.5 对已完成的 JSON 工具、计算稿纸模板跑静态验证，产出首份真实差异清单并修复确认属实的差异

## 5. 运行时验证（ui-conformance-check 运行时层）

- [x] 5.1 封装预览器截图调用：按画板尺寸/主题/mock 生成实际截图，物理像素时归一化缩放到画板尺寸；替换 `screenshot.go` 系统截图路径
- [x] 5.2 实现运行时配色采样：按设计节点 bbox 调用主色提取，与设计 fill 做 ΔE 比对；布局聚类显著时标注低可信度
- [x] 5.3 实现像素兜底比对：抗锯齿感知全图比对 + 差异聚类，忽略区域遮罩动态内容，整体差异率门禁默认 ≤0.5%
- [x] 5.4 替换 `integration_test.go` 占位自比较用例为真实设计对照（亮/暗主题各一），本机跑通

## 6. 报告与门禁（ui-verify-report）

- [x] 6.1 定义 JSON 结果结构（节点级布局/配色差异、缺失/多余、整体 verdict 聚合规则）并实现序列化
- [x] 6.2 实现 Markdown 摘要（节点差异表格，可贴 PR）
- [x] 6.3 实现自包含 HTML 报告：设计/实际/diff 三联动，布局红框、配色橙色填充附期望/实际色块，亮暗主题各一份
- [x] 6.4 实现阈值门禁退出码（失败非零/警告与通过为零），阈值可配置；更新 `scripts/visual-test.bat/sh` 一键入口

## 7. CI 与收尾

- [x] 7.1 新增 `.github` 视觉验证 workflow：静态检查 headless 跑；运行时验证用 windows-latest，失败上传 HTML/JSON artifact，截图失败重试一次
- [x] 7.2 更新 `internal/uitest/README.md` 与 `docs/visual-testing.md`：新流水线、命令、阈值说明、设计稿更新后的重导出步骤
- [x] 7.3 全量回归：`go test ./internal/uitest/` 通过，对 8 页设计稿中已实现的界面完成一轮验证并归档报告