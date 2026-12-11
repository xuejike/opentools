package uitest

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
)

// FigmaConfig Figma 设计稿配置
type FigmaConfig struct {
	// Figma 文件路径（.fig 文件）
	FigmaPath string
	// 导出的 PNG 图片目录
	ExportDir string
	// 画板名称映射（设计稿中的页面名称 -> 导出的文件名）
	Artboards map[string]string
}

// FigmaSpec 旧版 Figma PNG 设计规格占位（已被 designspec.go 的结构化 DesignSpec 取代，
// 仅保留供旧占位测试编译，5.4 将替换）。
type FigmaSpec struct {
	// 名称
	Name string
	// 设计稿图像
	Image image.Image
	// 主题（亮色/暗色）
	Theme string
	// 忽略区域（动态内容）
	IgnoreRegions []image.Rectangle
}

// LoadDesignSpecs 从 Figma 导出的 PNG 加载设计规格
// 注意：Figma .fig 文件是专有格式，需要先从 Figma 导出为 PNG
func LoadDesignSpecs(config FigmaConfig) ([]*FigmaSpec, error) {
	var specs []*FigmaSpec

	// 检查导出目录是否存在
	if _, err := os.Stat(config.ExportDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("导出目录不存在: %s，请先从 Figma 导出 PNG 图片", config.ExportDir)
	}

	// 加载所有设计稿
	for name, filename := range config.Artboards {
		path := filepath.Join(config.ExportDir, filename)
		img, err := LoadImage(path)
		if err != nil {
			return nil, fmt.Errorf("加载设计稿 %s 失败: %v", name, err)
		}

		// 确定主题
		theme := "light"
		if contains(name, "暗色") || contains(name, "dark") {
			theme = "dark"
		}

		specs = append(specs, &FigmaSpec{
			Name:  name,
			Image: img,
			Theme: theme,
		})
	}

	return specs, nil
}

// contains 检查字符串是否包含子串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && 
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || 
		findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ExportFromFigma 从 Figma 导出 PNG 的说明
// 这个函数只是提供指导，实际导出需要手动在 Figma 中完成
func ExportFromFigma(figmaPath, exportDir string) error {
	instructions := `
请按照以下步骤从 Figma 导出设计稿：

1. 打开 Figma 文件: %s
2. 选择要导出的画板（页面）
3. 在右侧面板中找到 "Export" 部分
4. 选择导出格式为 PNG
5. 设置导出比例为 1x（或根据需要调整）
6. 点击 "Export" 按钮
7. 将导出的 PNG 文件保存到: %s

建议的文件命名规则：
- 主面板亮色: panel_light.png
- 主面板暗色: panel_dark.png
- 设置页亮色: settings_light.png
- 设置页暗色: settings_dark.png

导出完成后，运行视觉回归测试。
`
	fmt.Printf(instructions, figmaPath, exportDir)
	return nil
}

// CreateDefaultFigmaConfig 创建默认的 Figma 配置
func CreateDefaultFigmaConfig(figmaPath string) FigmaConfig {
	return FigmaConfig{
		FigmaPath: figmaPath,
		ExportDir: "testdata/designs",
		Artboards: map[string]string{
			"主面板 · 亮色": "panel_light.png",
			"主面板 · 暗色": "panel_dark.png",
		},
	}
}
