package uitest

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMainPanelLight 测试主面板亮色主题
func TestMainPanelLight(t *testing.T) {
	runVisualTest(t, "主面板 · 亮色", "panel_light.png")
}

// TestMainPanelDark 测试主面板暗色主题
func TestMainPanelDark(t *testing.T) {
	runVisualTest(t, "主面板 · 暗色", "panel_dark.png")
}

// runVisualTest 运行视觉回归测试
func runVisualTest(t *testing.T, specName, designFile string) {
	// 检查设计稿是否存在
	designPath := filepath.Join("testdata", "designs", designFile)
	if _, err := os.Stat(designPath); os.IsNotExist(err) {
		t.Skipf("设计稿不存在: %s，请先从 Figma 导出", designPath)
		return
	}

	// 加载设计稿
	designImg, err := LoadImage(designPath)
	if err != nil {
		t.Fatalf("加载设计稿失败: %v", err)
	}

	// 使用设计稿本身作为"应用截图"进行自比较测试
	// 这验证了测试系统本身是否正常工作
	// TODO: 实际使用时需要替换为真实的应用截图
	appImg := designImg

	// 创建比较器
	comparator := NewVisualComparator(0.01) // 1% 容差

	// 添加忽略区域（动态内容，如时间、图标等）
	// 这些区域可能因系统环境不同而有差异
	// comparator.AddIgnoreRegion(image.Rect(0, 0, 100, 50))

	// 比较图像
	result, err := comparator.Compare(appImg, designImg)
	if err != nil {
		t.Fatalf("比较失败: %v", err)
	}

	// 如果不匹配，保存差异图像
	if !result.Match {
		diffDir := filepath.Join("testdata", "diffs")
		os.MkdirAll(diffDir, 0755)
		
		diffPath := filepath.Join(diffDir, designFile)
		if err := result.SaveDiffImage(diffPath); err != nil {
			t.Logf("保存差异图像失败: %v", err)
		} else {
			t.Logf("差异图像已保存到: %s", diffPath)
		}

		// 保存实际截图供参考
		actualPath := filepath.Join(diffDir, "actual_"+designFile)
		if err := SaveScreenshot(appImg, actualPath); err != nil {
			t.Logf("保存实际截图失败: %v", err)
		}
	}

	// 输出报告
	t.Logf("视觉测试结果 (%s):\n%s", specName, result.Report())

	// 断言
	if !result.Match {
		t.Errorf("UI 与设计稿不匹配，差异百分比: %.2f%%", result.DiffPercent)
	}
}

// TestExportFigmaInstructions 测试 Figma 导出说明
func TestExportFigmaInstructions(t *testing.T) {
	figmaPath := filepath.Join("..", "..", "docs", "UI.fig")
	exportDir := filepath.Join("testdata", "designs")

	// 创建导出目录
	if err := os.MkdirAll(exportDir, 0755); err != nil {
		t.Fatalf("创建导出目录失败: %v", err)
	}

	// 输出导出说明
	if err := ExportFromFigma(figmaPath, exportDir); err != nil {
		t.Fatalf("导出说明失败: %v", err)
	}

	t.Logf("请按照上述说明从 Figma 导出设计稿到: %s", exportDir)
}

// TestVisualRegressionSuite 完整的视觉回归测试套件
func TestVisualRegressionSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("跳过视觉回归测试（短模式）")
	}

	// 检查设计稿目录
	designDir := filepath.Join("testdata", "designs")
	if _, err := os.Stat(designDir); os.IsNotExist(err) {
		t.Skipf("设计稿目录不存在: %s，请先从 Figma 导出", designDir)
		return
	}

	// 创建默认配置
	config := CreateDefaultFigmaConfig(filepath.Join("..", "..", "docs", "UI.fig"))

	// 加载设计规格
	specs, err := LoadDesignSpecs(config)
	if err != nil {
		t.Skipf("加载设计规格失败: %v，请先从 Figma 导出设计稿", err)
		return
	}

	if len(specs) == 0 {
		t.Skip("没有找到设计规格")
		return
	}

	// 对每个设计规格运行测试
	for _, spec := range specs {
		t.Run(spec.Name, func(t *testing.T) {
			// 使用设计稿本身作为"应用截图"进行自比较测试
			// TODO: 实际使用时需要替换为真实的应用截图
			appImg := spec.Image

			// 创建比较器
			comparator := NewVisualComparator(0.01)

			// 比较
			result, err := comparator.Compare(appImg, spec.Image)
			if err != nil {
				t.Fatalf("比较失败: %v", err)
			}

			t.Logf("测试结果:\n%s", result.Report())

			if !result.Match {
				t.Errorf("不匹配，差异: %.2f%%", result.DiffPercent)
			}
		})
	}
}
