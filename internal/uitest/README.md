# UI 视觉验证

本目录包含 openTools 的 UI 视觉验证工具，自动比较应用界面与设计稿（OpenPencil）。

## 能力

- **静态一致性验证**（headless）：节点级布局/配色差异清单，可进 CI 做门禁
- **运行时视觉验证**（GUI）：像素级比对 + 区域配色采样，抗锯齿感知
- **三形态报告**：JSON（机器判定）、Markdown（PR 摘要）、HTML（人眼审查）

## 快速开始

### 1. 导出设计规格

```bash
node scripts/export-design-spec.mjs
```

输出 `internal/uitest/testdata/design-spec.json`（20 画板，确定性）。

### 2. 运行验证

**一键脚本（Windows）：**
```bash
scripts\visual-test.bat "主面板" light
```

**一键脚本（Linux/macOS）：**
```bash
chmod +x scripts/visual-test.sh
./scripts/visual-test.sh "主面板" light
```

**直接使用 go test：**
```bash
go test -v ./internal/uitest/
```

**CLI 入口：**
```bash
go run ./cmd/uitest -iface "主面板" -theme light -out internal/uitest/testdata/reports
```

### 3. 查看报告

输出目录 `internal/uitest/testdata/reports/`：
- `report_<界面>_<主题>.json` - 机器可读结果
- `report_<界面>_<主题>.md` - Markdown 摘要
- `report_<界面>_<主题>.html` - 自包含 HTML 报告
- `diff.png` - 差异图（运行时验证失败时）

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

### 算法单测
- `TestDeltaE2000` - CIEDE2000 色差
- `TestVisualComparator` - 像素比对
- `TestSampleRegion` - 区域主色提取
- `TestClusters` - 差异聚类

## 工作原理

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
实际截图         ──→ CapturePage() ─────────┘
                                           └──→ 区域配色采样（bbox 主色提取）
```

1. 按 design-spec.json 渲染设计参考图（frame/text/圆角/描边）
2. 调用 `mygo-dsl-preview --capture` 生成实际截图（逻辑像素，精确尺寸）
3. 像素比对：YIQ 感知色差 + 抗锯齿邻域判定，文本 bbox 遮罩字形区域
4. 配色采样：按设计节点 bbox 提取背景主色，与设计 fill 做 ΔE 比对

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

### 整体判定
- 有失败级配色或超容差布局或缺失节点 → **失败**（退出码 1）
- 仅警告 → **通过**（退出码 0）
- 否则 → **通过**（退出码 0）

## 文件说明

- `deltae.go` - CIEDE2000 色差算法
- `visual.go` - 像素比对器（YIQ + 抗锯齿）
- `sampling.go` - 区域主色提取
- `cluster.go` - 差异连通域聚类
- `designspec.go` - 设计规格加载器
- `inspect.go` - 模板树 JSON 加载器
- `layout.go` - 模板布局解析器
- `matcher.go` - 节点匹配器
- `theme.go` - 主题颜色求值
- `conformance.go` - 静态一致性比对
- `render.go` - 设计参考图渲染
- `capture.go` - 预览器截图封装
- `runtime_color.go` - 运行时配色采样
- `runtime_pixel.go` - 像素兜底比对
- `report.go` - 报告生成（JSON/MD/HTML）
- `verify.go` - 验证入口

## 注意事项

1. **设计规格导出**：依赖 OpenPencil CLI v0.7.6+，`op get --file` 无需运行实例
2. **运行时截图**：需要 GUI 环境（`windows-latest`），CI 用 `continue-on-error`
3. **字体回退**：Latin → Segoe UI、CJK → 微软雅黑，粗体用对应 bold 字体
4. **方言阻塞**：jsontool/calcpad 模板用了 `fill="parent"`/`width="50%"`/`===`/tree 事件，当前 mygo-dsl 不支持，运行时验证仅用主面板

## 相关文档

- [视觉验证设计文档](../../openspec/changes/ui-design-verify/design.md)
- [任务清单](../../openspec/changes/ui-design-verify/tasks.md)
- [MyGo 文档](https://github.com/egoist/mygo)
