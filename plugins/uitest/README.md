# UI 视觉验证与设计规范检查

本目录包含 openTools 的 UI 视觉验证与设计规范检查工具，自动比较应用界面与设计稿（OpenPencil），并检查设计稿的规范性。

## 能力

- **静态一致性验证**（headless）：节点级布局/配色差异清单，可进 CI 做门禁
- **运行时视觉验证**（GUI）：像素级比对 + 区域配色采样，抗锯齿感知
- **设计规范分析**：自动检查颜色一致性、字体规范性、间距网格符合度、组件复用性
- **设计版本对比**：结构差异检测 + 像素级视觉对比
- **设计规格导出**：从 OpenPencil .fig 文件直接导出设计规格 JSON
- **设计令牌导出**：导出 CSS/Tailwind/DTCG 格式的设计令牌
- **三形态报告**：JSON（机器判定）、Markdown（PR 摘要）、HTML（人眼审查）

## 快速开始

### 前置条件

安装 OpenPencil CLI：
```bash
npm install -g openpencil
# 或从 https://openpencil.dev/download 下载
```

### 1. 导出设计规格

从 .fig 文件导出设计规格：
```bash
./scripts/visual-test.sh export design.fig
# 或
go run ./cmd/uitest export -file design.fig -out internal/uitest/testdata/design-spec.json
```

### 2. 运行验证

**一键脚本（Windows）：**
```bash
scripts\visual-test.bat verify "主面板" light
```

**一键脚本（Linux/macOS）：**
```bash
chmod +x scripts/visual-test.sh
./scripts/visual-test.sh verify "主面板" light
```

**直接使用 go run：**
```bash
go run ./cmd/uitest verify -iface "主面板" -theme light
```

### 3. 分析设计规范

检查设计稿的颜色、排版、间距和组件规范性：
```bash
./scripts/visual-test.sh analyze design.fig 8
```

### 4. 对比设计版本

比较两个设计文件的差异：
```bash
./scripts/visual-test.sh diff v1.fig v2.fig "首页"
```

### 5. 导出设计令牌

导出设计系统的 CSS/Tailwind 令牌：
```bash
./scripts/visual-test.sh tokens design.fig css
./scripts/visual-test.sh tokens design.fig tailwind
```

### 6. 查看报告

输出目录 `internal/uitest/testdata/reports/`：
- `report_<界面>_<主题>.json` - 机器可读结果
- `report_<界面>_<主题>.md` - Markdown 摘要
- `report_<界面>_<主题>.html` - 自包含 HTML 报告
- `diff.png` - 差异图（运行时验证失败时）

## CLI 子命令

`uitest` CLI 支持以下子命令：

| 子命令 | 说明 |
|--------|------|
| `verify` | 执行 UI 视觉验证（静态 + 运行时） |
| `analyze` | 分析设计规范（颜色/排版/间距/聚类） |
| `diff` | 对比设计文件（结构差异 + 视觉对比） |
| `tokens` | 导出设计令牌（CSS/Tailwind/DTCG） |
| `export` | 从 .fig 文件导出设计规格 JSON |
| `help` | 显示帮助信息 |

### verify 选项

```bash
uitest verify -iface <界面名> -theme <light|dark> [选项]
  -spec <文件>          设计规格文件
  -template <目录>      模板目录（.mgv 文件）
  -view <视图名>        视图名（缺省用界面名）
  -mock <文件>          Mock 数据文件
  -out <目录>           输出目录
  -layout-tol <像素>    布局容差（默认 2）
  -pixel-tol <比例>     像素差异率门禁（默认 0.005）
  -node-map <文件>      节点映射文件
```

### analyze 选项

```bash
uitest analyze -file <设计文件> [选项]
  -grid <大小>          基准网格大小（默认 8）
  -color-limit <数量>   最大显示颜色数（默认 50）
  -color-threshold <值> 相似颜色聚类阈值（默认 15）
  -color-similar        显示相似颜色聚类
  -typo-group <方式>    排版分组方式
  -typo-limit <数量>    最大排版样式数（默认 50）
  -json                 输出 JSON 格式
```

### diff 选项

```bash
uitest diff -before <旧版> -after <新版> [选项]
  -page <页面>          页面名称
  -visual               执行视觉对比
  -from <id>            源节点 ID（视觉对比）
  -to <id>              目标节点 ID（视觉对比）
  -out <目录>           输出目录
```

### tokens 选项

```bash
uitest tokens -file <设计文件> [选项]
  -format <格式>        令牌格式: css, tailwind, dtcg（默认 css）
  -out <目录>           输出目录（dtcg 格式必填）
  -collection <名称>    按集合过滤
  -type <类型>          按类型过滤
```

### export 选项

```bash
uitest export -file <设计文件> [选项]
  -out <文件>           输出文件路径
  -depth <深度>         最大节点深度（默认 50）
  -warnings             包含警告信息
```

## 测试用例

### 静态验证
- `TestLoadDesignSpec` - 设计规格加载与校验
- `TestParseInspect` - 模板树 JSON 加载
- `TestResolveTemplate` - 布局解析
- `TestMatchNodes` - 节点匹配
- `TestStaticCheck` - 静态一致性比对

### 运行时验证
- `TestIntegrationPanelLight` - 主面板亮色
- `TestIntegrationPanelDark` - 主面板暗色
- `TestRenderAllReferenceImages` - 渲染全部画板参考图

### 设计分析
- `TestDetectThemeFromName` - 主题识别
- `TestInferInterfaceName` - 界面推断
- `TestAggregateAnalysisVerdict` - 判定聚合
- `TestGenerateAnalysisSummary` - 摘要生成
- `TestColorAnalysisIssues` - 颜色问题检测
- `TestTypographyAnalysisIssues` - 排版问题检测
- `TestSpacingAnalysisNonConforming` - 间距网格检查
- `TestClusterAnalysisSuggestions` - 组件聚类建议

### 设计对比
- `TestCountModified` - 修改计数
- `TestCountAdded` - 新增计数
- `TestCountRemoved` - 删除计数
- `TestDesignDiffResultIdentical` - 相同文件判定
- `TestDesignDiffResultDifferent` - 差异文件判定
- `TestStructuralDiffResult` - 结构对比结果
- `TestDiffVerdictAggregation` - 判定聚合

### 算法单测
- `TestDeltaE2000` - CIEDE2000 色差
- `TestVisualComparator` - 像素比对
- `TestSampleRegion` - 区域主色提取
- `TestClusters` - 差异聚类

## 工作原理

### 设计规格导出流程

```
design.fig ──→ openpencil pages ──→ 页面列表
                ├──→ openpencil tree ──→ 节点树
                └──→ openpencil node ──→ 节点详情
                                        │
                                        └──→ design-spec.json
```

1. 调用 `openpencil pages` 获取页面列表
2. 对每个页面调用 `openpencil tree` 获取节点树
3. 对关键节点调用 `openpencil node` 获取详细信息
4. 归一化坐标和样式，输出 `design-spec.json`

### 设计规范分析流程

```
design.fig ──→ openpencil analyze colors ──→ 颜色分析
                ├──→ openpencil analyze typography ──→ 排版分析
                ├──→ openpencil analyze spacing ──→ 间距分析
                └──→ openpencil analyze clusters ──→ 组件聚类
                                                      │
                                                      └──→ 分析报告
```

### 静态验证流程

```
design-spec.json ──┐
                    ├──→ 节点匹配（映射表>文本锚点>几何 IoU）──→ 布局/配色比对 ──→ 差异清单
inspect.json     ──┘
```

1. 加载设计规格（`design-spec.json`）与模板树（`inspect.json`）
2. 三级节点匹配：显式映射表 → 文本内容锚点 → 类型+几何 IoU 贪心
3. 布局比对：x/y/width/height/gap/padding/align/mode，±2px 容差
4. 配色比对：解析 `theme.xxx` 引用求值实际 hex，与设计 fill 做 ΔE2000 分级

### 运行时验证流程

```
design-spec.json ──→ 渲染参考图（Go 确定性渲染）
                                             ├──→ 像素比对（抗锯齿感知，≤0.5% 门禁）
实际截图         ──→ CapturePage() ──────────┘
                                             └──→ 区域配色采样（bbox 主色提取）
```

1. 按 design-spec.json 渲染设计参考图（frame/text/圆角/描边）
2. 调用 `mygo-dsl-preview --capture` 生成实际截图（逻辑像素，精确尺寸）
3. 像素比对：YIQ 感知色差 + 抗锯齿邻域判定，文本 bbox 遮罩字形区域
4. 配色采样：按设计节点 bbox 提取背景主色，与设计 fill 做 ΔE 比对

### 设计对比流程

```
v1.fig ──┐
          ├──→ openpencil diff files ──→ 结构差异报告
v2.fig ──┘
v1.fig ──┐
          ├──→ openpencil diff visual ──→ 像素对比图
v2.fig ──┘
```

## 判定规则

### 配色分级（CIEDE2000 ΔE）
- **通过**（GradePass）：ΔE < 2（人眼不可辨）
- **警告**（GradeWarn）：2 ≤ ΔE < 5
- **失败**（GradeFail）：ΔE ≥ 5

### 布局容差
- 默认 ±2px，可配置（`-layout-tol`）

### 像素门禁
- 默认 ≤0.5% 差异率，可配置（`-pixel-tol`）
- 文本字形区域自动遮罩（Non-Goal：不比字形）

### 设计规范检查
- **颜色**：相似颜色聚类 → 警告（建议使用令牌）
- **排版**：>3 种字体家族 → 警告；>10 种样式 → 建议建立排版比例
- **间距**：不符合基准网格的值 → 警告
- **聚类**：重复出现 ≥3 次的模式 → 建议提取为组件

### 整体判定
- 有失败级配色或超容差布局或缺失节点 → **失败**（退出码 1）
- 仅警告 → **通过**（退出码 0）
- 否则 → **通过**（退出码 0）

## 文件说明

### 核心模块
- `verify.go` - 验证入口
- `conformance.go` - 静态一致性比对
- `render.go` - 设计参考图渲染
- `capture.go` - 预览器截图封装
- `runtime_color.go` - 运行时配色采样
- `runtime_pixel.go` - 像素兜底比对
- `report.go` - 报告生成（JSON/MD/HTML）

### 设计分析（新增）
- `analysis.go` - 设计分析入口（颜色/排版/间距/聚类）
- `design_diff.go` - 设计对比（结构 diff + 视觉对比）
- `design_export.go` - 设计规格导出

### OpenPencil CLI 封装（新增）
- `openpencil/openpencil.go` - CLI 封装
- `openpencil/openpencil_test.go` - CLI 测试

### 算法
- `deltae.go` - CIEDE2000 色差算法
- `visual.go` - 像素比对器（YIQ + 抗锯齿）
- `sampling.go` - 区域主色提取
- `cluster.go` - 差异连通域聚类
- `designspec.go` - 设计规格加载器
- `inspect.go` - 模板树 JSON 加载器
- `layout.go` - 模板布局解析器
- `matcher.go` - 节点匹配器
- `theme.go` - 主题颜色求值

### 测试数据
- `testdata/design-spec.json` - 设计规格
- `testdata/designs/` - 参考图片
- `testdata/diffs/` - 差异图

## 注意事项

1. **OpenPencil CLI 依赖**：`openpencil` 命令需在 PATH 中，可通过 `npm install -g openpencil` 安装
2. **.fig 文件支持**：直接支持 OpenPencil .fig 文件，无需导出为 PNG
3. **运行时截图**：需要 GUI 环境（`windows-latest`），CI 用 `continue-on-error`
4. **字体回退**：Latin → Segoe UI、CJK → 微软雅黑，粗体用对应 bold 字体
5. **方言阻塞**：jsontool/calcpad 模板用了 `fill="parent"`/`width="50%"`/`===`/tree 事件，当前 mygo-dsl 不支持，运行时验证仅用主面板

## 相关文档

- [视觉验证设计文档](../../openspec/changes/ui-design-verify/design.md)
- [OpenPencil CLI 集成提案](../../openspec/changes/openpencil-cli-uitest-integration/proposal.md)
- [任务清单](../../openspec/changes/ui-design-verify/tasks.md)
- [MyGo 文档](https://github.com/egoist/mygo)
- [OpenPencil CLI 文档](https://openpencil.dev/reference/cli)
