# 视觉回归测试指南

本文档说明如何使用 openTools 的视觉回归测试系统，确保应用 UI 与设计稿保持一致。

## 概述

视觉回归测试系统会自动比较应用的实际截图与 Figma 设计稿，检测 UI 变化并生成差异报告。

## 工作流程

```
1. 从 Figma 导出设计稿 (PNG)
   ↓
2. 运行应用并截取界面
   ↓
3. 自动比较截图与设计稿
   ↓
4. 生成差异报告
```

## 快速开始

### 1. 导出 Figma 设计稿

打开 Figma 文件 `docs/UI.fig`，按照以下步骤导出：

1. 选择要导出的画板（页面）
2. 在右侧面板中找到 "Export" 部分
3. 选择导出格式为 **PNG**
4. 设置导出比例为 **1x**（或根据需要调整）
5. 点击 "Export" 按钮
6. 将导出的 PNG 文件保存到 `internal/uitest/testdata/designs/`

**建议的文件命名：**
- 主面板亮色: `panel_light.png`
- 主面板暗色: `panel_dark.png`
- 设置页亮色: `settings_light.png`
- 设置页暗色: `settings_dark.png`

### 2. 运行视觉测试

```bash
# 运行所有视觉测试
./scripts/visual-test.sh

# 运行特定测试
./scripts/visual-test.sh TestMainPanelLight

# 或使用 go test
go test -v ./internal/uitest/
```

### 3. 查看结果

测试会输出详细的比较报告：

```
视觉比较报告
============
状态: ✅ 匹配
差异像素: 0 / 1000000
差异百分比: 0.00%
```

如果测试失败，差异图像会保存到 `internal/uitest/testdata/diffs/` 目录：
- `panel_light.png` - 标记了差异区域的图像（红色标记）
- `actual_panel_light.png` - 实际截图

## 测试配置

### 容差设置

默认容差为 1%（允许 1% 的像素差异）。可以在测试代码中调整：

```go
comparator := NewVisualComparator(0.01) // 1% 容差
comparator := NewVisualComparator(0.05) // 5% 容差
```

### 忽略区域

某些区域可能包含动态内容（如时间、图标等），可以添加到忽略列表：

```go
comparator.AddIgnoreRegion(image.Rect(0, 0, 100, 50))
```

## 自动化集成

### CI/CD 集成

在 GitHub Actions 中添加视觉测试步骤：

```yaml
- name: 导出 Figma 设计稿
  run: |
    # 使用 Figma API 自动导出
    # 或从缓存中恢复设计稿

- name: 运行视觉回归测试
  run: ./scripts/visual-test.sh

- name: 上传差异报告
  if: failure()
  uses: actions/upload-artifact@v4
  with:
    name: visual-diffs
    path: internal/uitest/testdata/diffs/
```

### Figma API 自动导出（高级）

可以使用 Figma API 自动导出设计稿：

```bash
# 需要设置 FIGMA_TOKEN 环境变量
export FIGMA_TOKEN="your-figma-token"

# 使用 Figma API 导出
curl -H "X-Figma-Token: $FIGMA_TOKEN" \
  "https://api.figma.com/v1/images/FILE_KEY?ids=NODE_IDS&format=png"
```

## 常见问题

### Q: 测试总是失败，即使 UI 看起来一样？

**A:** 可能是以下原因：
1. **字体渲染差异**：不同系统的字体渲染可能略有不同
2. **DPI 设置**：确保截图和设计稿的 DPI 一致
3. **抗锯齿**：某些元素的抗锯齿可能导致微小差异

**解决方案：**
- 增加容差：`NewVisualComparator(0.05)`
- 添加忽略区域：对于动态内容或系统相关元素

### Q: 如何测试暗色主题？

**A:** 确保应用支持主题切换，然后：
1. 切换到暗色主题
2. 截取暗色主题界面
3. 与 `panel_dark.png` 比较

### Q: 如何添加新的测试用例？

**A:** 在 `integration_test.go` 中添加：

```go
func TestNewFeature(t *testing.T) {
    runVisualTest(t, "新功能", "new_feature.png")
}
```

## 最佳实践

1. **定期更新设计稿**：每次 UI 设计变更后，重新导出设计稿
2. **使用基线图像**：将首次通过的截图作为基线
3. **审查差异**：每次测试失败时，仔细审查差异图像
4. **保持容差合理**：不要设置过高的容差，避免掩盖真实问题
5. **忽略动态内容**：将时间戳、随机图标等添加到忽略区域

## 工具参考

### 视觉比较器 API

```go
// 创建比较器
comparator := NewVisualComparator(tolerance float64)

// 添加忽略区域
comparator.AddIgnoreRegion(r image.Rectangle)

// 比较图像
result, err := comparator.Compare(actual, expected image.Image)

// 保存差异图像
err := result.SaveDiffImage(filename string)

// 生成报告
report := result.Report()
```

### 截图工具

```go
// 截取应用窗口
img, err := CaptureWindow("openTools")

// 保存截图
err := SaveScreenshot(img, "screenshot.png")
```

## 故障排除

### 测试跳过（Skip）

如果测试被跳过，检查：
1. 设计稿目录是否存在
2. 设计稿文件是否已导出
3. 是否在短模式下运行（`go test -short`）

### 加载图像失败

错误信息：`加载设计稿失败`

**解决方案：**
1. 检查文件路径是否正确
2. 确认文件是有效的 PNG 格式
3. 检查文件权限

### 尺寸不匹配

错误信息：`图像尺寸不匹配`

**解决方案：**
1. 确保截图和设计稿的尺寸一致
2. 检查 DPI 设置
3. 重新导出设计稿，使用相同的尺寸

## 相关资源

- [MyGo 文档](https://github.com/egoist/mygo)
- [Figma API 文档](https://www.figma.com/developers/api)
- [视觉回归测试最佳实践](https://www.browserstack.com/guide/visual-regression-testing)

## 更新日志

- 2026-12-10: 初始版本，支持基本的图像比较和差异报告
