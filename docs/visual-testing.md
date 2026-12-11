# UI 视觉验证指南

本文档说明如何使用 openTools 的 UI 视觉验证系统，确保应用 UI 与设计稿（OpenPencil）保持一致。

## 概述

视觉验证系统包含两层：

1. **静态一致性验证**（headless）：节点级布局/配色差异清单，可进 CI 做门禁
2. **运行时视觉验证**（GUI）：像素级比对 + 区域配色采样，抗锯齿感知

## 工作流程

```
1. 导出设计规格（design-spec.json）
   ↓
2. 导出模板树（inspect.json）
   ↓
3. 静态验证：节点匹配 → 布局/配色比对 → 差异清单
   ↓
4. 运行时验证：渲染参考图 ↔ 实际截图 → 像素比对 + 配色采样
   ↓
5. 生成报告（JSON/MD/HTML）
```

## 快速开始

### 1. 导出设计规格

```bash
node scripts/export-design-spec.mjs
```

输出 `internal/uitest/testdata/design-spec.json`（20 画板，确定性）。

### 2. 导出模板树

```bash
mygo-dsl inspect --out internal/uitest/testdata/inspect.json ui/*.mgv
```

### 3. 运行验证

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

### 4. 查看报告

输出目录 `internal/uitest/testdata/reports/`：
- `report_<界面>_<主题>.json` - 机器可读结果
- `report_<界面>_<主题>.md` - Markdown 摘要（可贴 PR）
- `report_<界面>_<主题>.html` - 自包含 HTML 报告（人眼审查）
- `diff.png` - 差异图（运行时验证失败时）

## 验证能力

### 静态验证

- **节点匹配**：显式映射表 > 文本内容锚点 > 类型+几何 IoU 贪心
- **布局比对**：x/y/width/height/gap/padding/align/mode，±2px 容差可配置
- **配色比对**：解析 `theme.xxx` 引用求值实际 hex，与设计 fill 做 ΔE2000 分级
- **缺失/多余**：未匹配的设计节点报"缺失"，未匹配的实现节点报"多余"（v-for 动态项豁免）

### 运行时验证

- **设计参考图**：按 design-spec.json 确定性渲染（Go 实现，无外部依赖）
- **实际截图**：`mygo-dsl-preview --capture` 生成（逻辑像素，精确尺寸）
- **像素比对**：YIQ 感知色差 + 抗锯齿邻域判定，文本 bbox 遮罩字形区域，≤0.5% 门禁
- **配色采样**：按设计节点 bbox 提取背景主色，与设计 fill 做 ΔE 比对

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

## CI 集成

GitHub Actions workflow `.github/workflows/ui-verify.yml`：

```yaml
# 静态检查：headless，任意 runner
static-check:
  runs-on: ubuntu-latest
  steps:
    - 导出设计规格
    - 运行静态验证

# 运行时验证：需要 GUI 环境
runtime-check:
  runs-on: windows-latest
  needs: static-check
  steps:
    - 渲染设计参考图
    - 运行运行时验证
    - 上传报告 artifact
```

## 设计稿更新

当 `docs/UI.op` 变更后：

```bash
# 重新导出设计规格
node scripts/export-design-spec.mjs

# 验证确定性（连续两次输出一致）
node scripts/export-design-spec.mjs --out /tmp/run1.json
node scripts/export-design-spec.mjs --out /tmp/run2.json
diff /tmp/run1.json /tmp/run2.json  # 应无差异

# 提交更新
git add internal/uitest/testdata/design-spec.json
git commit -m "更新设计规格"
```

## 常见问题

### Q: 静态验证报大量"缺失"节点？

**A:** 节点匹配采用三级策略：
1. 显式映射表（`testdata/node-map.json`）- 人工维护
2. 文本内容锚点 - 自动匹配 text 节点
3. 几何 IoU 兜底 - 类型+位置匹配

未匹配的节点报"缺失"。可补充映射文件或调整模板结构。

### Q: 运行时验证失败，但 UI 看起来一样？

**A:** 可能原因：
1. **字体渲染差异**：不同系统字体渲染略有不同（已用抗锯齿感知 + 文本 bbox 遮罩）
2. **主题默认值差异**：设计 hex 与 mygo 主题默认值不同（如 textMuted）
3. **间距偏离**：gap/padding 实现与设计不一致

查看 HTML 报告确认具体差异。

### Q: 如何添加新的界面验证？

**A:** 
1. 在 `docs/UI.op` 添加画板
2. 重新导出设计规格
3. 在 `integration_test.go` 添加测试用例：
```go
func TestIntegrationNewFeature(t *testing.T) {
    runIntegrationTest(t, "新界面 · 亮色", "new_feature_light")
}
```

### Q: jsontool/calcpad 模板为什么没有运行时验证？

**A:** 这些模板用了 `fill="parent"`/`width="50%"`/`===`/tree 事件，当前 mygo-dsl 不支持（方言阻塞）。运行时验证仅用主面板（panel.mgv）。静态验证已覆盖全部模板。

## 工具参考

### CLI 参数

```
go run ./cmd/uitest [选项]

选项:
  -spec string        设计规格文件 (default "internal/uitest/testdata/design-spec.json")
  -template string    模板目录（.mgv 文件）
  -view string        视图名（缺省用界面名）
  -iface string       界面名（用于查找画板）
  -theme string       主题（light/dark） (default "light")
  -mock string        Mock 数据文件
  -out string         输出目录 (default "internal/uitest/testdata/reports")
  -layout-tol float   布局容差（像素） (default 2)
  -pixel-tol float    像素差异率门禁 (default 0.005)
  -node-map string    节点映射文件
```

### Go API

```go
// 静态验证
spec, _ := LoadDesignSpec("design-spec.json")
inspect, _ := LoadInspect("inspect.json")
staticRes := StaticCheck(ab, v.Root, nm, 2)

// 运行时验证
refImg, _ := RenderDesign(ab)
actualImg, _ := CaptureScreenshot(cfg)
pixelRes, _ := RuntimePixelCheck(actualImg, refImg, nil, 0.005)

// 生成报告
report := NewVerifyReport()
report.Static = staticRes
report.Runtime = &RuntimeResult{Pixel: pixelRes}
report.SaveHTML("report.html")
```

## 相关资源

- [内部 README](../internal/uitest/README.md)
- [设计文档](../openspec/changes/ui-design-verify/design.md)
- [任务清单](../openspec/changes/ui-design-verify/tasks.md)
- [MyGo 文档](https://github.com/egoist/mygo)
- [OpenPencil 文档](https://github.com/zseven-w/openpencil)

## 更新日志

- 2026-12-11: 升级为节点级验证系统（静态 + 运行时双轨），支持 design-spec.json 确定性导出与 Go 渲染参考图
- 2026-12-10: 初始版本，支持基本的图像比较和差异报告
