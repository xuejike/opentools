# UI 视觉回归测试

本目录包含 openTools 的 UI 视觉回归测试工具，用于自动比较应用界面与 Figma 设计稿。

## 文件说明

- `visual.go` - 核心视觉比较器，实现像素级图像比较
- `screenshot.go` - 截图工具，支持系统截图和模拟截图
- `figma.go` - Figma 设计稿处理工具
- `visual_test.go` - 单元测试
- `integration_test.go` - 集成测试，包含实际的 UI 对照测试

## 快速开始

### 1. 导出 Figma 设计稿

```bash
# 创建设计稿目录
mkdir -p testdata/designs

# 打开 Figma 文件并导出 PNG
# 文件位置: ../../docs/UI.fig
```

导出以下画板：
- 主面板亮色 → `panel_light.png`
- 主面板暗色 → `panel_dark.png`

### 2. 运行测试

**Windows:**
```bash
..\..\scripts\visual-test.bat
```

**Linux/macOS:**
```bash
chmod +x ../../scripts/visual-test.sh
../../scripts/visual-test.sh
```

**直接使用 go test:**
```bash
go test -v ./internal/uitest/
```

### 3. 查看结果

测试会输出详细的比较报告，如果失败会生成差异图像：
- `testdata/diffs/panel_light.png` - 标记差异的图像
- `testdata/diffs/actual_panel_light.png` - 实际截图

## 测试用例

### TestMainPanelLight
测试主面板亮色主题与设计稿的一致性。

### TestMainPanelDark
测试主面板暗色主题与设计稿的一致性。

### TestVisualRegressionSuite
完整的视觉回归测试套件，自动测试所有设计规格。

## 自定义测试

### 添加新的测试用例

在 `integration_test.go` 中添加：

```go
func TestMyFeature(t *testing.T) {
    runVisualTest(t, "功能名称", "feature.png")
}
```

### 调整容差

```go
// 在测试代码中
comparator := NewVisualComparator(0.05) // 5% 容差
```

### 添加忽略区域

```go
// 忽略动态内容区域
comparator.AddIgnoreRegion(image.Rect(0, 0, 100, 50))
```

## 工作原理

1. **加载设计稿**：从 `testdata/designs/` 加载 Figma 导出的 PNG
2. **截取应用**：使用截图工具捕获应用界面
3. **像素比较**：逐像素比较两张图像
4. **生成报告**：输出差异百分比和差异图像

## 注意事项

1. **Figma 导出**：必须先从 Figma 导出 PNG 设计稿
2. **截图工具**：当前使用模拟截图，实际使用时需要集成 MyGo 的截图 API
3. **容差设置**：根据实际需要调整容差，避免误报
4. **忽略区域**：将动态内容（时间、图标等）添加到忽略列表

## 故障排除

### 测试被跳过
- 检查设计稿目录是否存在
- 确认设计稿文件已导出

### 测试失败
- 查看差异图像，确认是真实差异还是误报
- 调整容差或添加忽略区域

### 加载图像失败
- 确认文件是有效的 PNG 格式
- 检查文件路径和权限

## 相关文档

- [视觉回归测试指南](../../docs/visual-testing.md)
- [MyGo 文档](https://github.com/egoist/mygo)
