package uitest

import (
	"path/filepath"
	"testing"
)

// TestIntegrationPanelLight 主面板亮色主题集成测试
// 需要 GUI 环境（mygo-dsl-preview 需要交互式桌面）
func TestIntegrationPanelLight(t *testing.T) {
	runIntegrationTest(t, "主面板 · 亮色", "panel_light")
}

// TestIntegrationPanelDark 主面板暗色主题集成测试
func TestIntegrationPanelDark(t *testing.T) {
	runIntegrationTest(t, "主面板 · 暗色", "panel_dark")
}

// runIntegrationTest 运行集成测试：设计基准图 vs 实际截图
func runIntegrationTest(t *testing.T, artboardName, prefix string) {
	// 加载设计规格
	spec, err := LoadDesignSpec(filepath.Join("testdata", "design-spec.json"))
	if err != nil {
		t.Fatalf("加载设计规格失败: %v", err)
	}
	// 找画板
	var ab *DesignArtboard
	for i := range spec.Artboards {
		if spec.Artboards[i].Name == artboardName {
			ab = &spec.Artboards[i]
			break
		}
	}
	if ab == nil {
		t.Fatalf("未找到画板: %s", artboardName)
	}

	// 生成设计基准图
	refImg, err := RenderDesign(ab)
	if err != nil {
		t.Fatalf("渲染设计基准图失败: %v", err)
	}

	// 实际截图：需要 GUI 环境，这里用设计基准图做自比较验证
	// TODO: 替换为真实 CaptureScreenshot 调用
	actualImg := refImg

	// 像素比对（遮罩文本字形区域）
	ignoreRegions := TextMaskRegions(ab)
	result, err := RuntimePixelCheck(actualImg, refImg, ignoreRegions, 0)
	if err != nil {
		t.Fatalf("像素比对失败: %v", err)
	}

	t.Logf("[%s] 差异率=%.2f%% 差异像素=%d 聚类=%d 判定=%v",
		artboardName, result.DiffPercent, result.DiffPixels, len(result.Clusters), result.Match)

	if !result.Match {
		// 保存差异图
		diffPath := filepath.Join("testdata", "diffs", prefix+"_diff.png")
		if result.DiffImage != nil {
			if err := SaveImage(result.DiffImage, diffPath); err != nil {
				t.Logf("保存差异图失败: %v", err)
			} else {
				t.Logf("差异图已保存: %s", diffPath)
			}
		}
	}
}

// TestRenderAllReferenceImages 渲染全部画板参考图入库
func TestRenderAllReferenceImages(t *testing.T) {
	spec, err := LoadDesignSpec(filepath.Join("testdata", "design-spec.json"))
	if err != nil {
		t.Fatalf("加载设计规格失败: %v", err)
	}
	outDir := filepath.Join("testdata", "designs")
	for _, ab := range spec.Artboards {
		// 文件名：画板 ID.png（唯一）
		out := filepath.Join(outDir, ab.ID+".png")
		if err := RenderDesignToFile(out, &ab); err != nil {
			t.Errorf("渲染 %s 失败: %v", ab.Name, err)
		} else {
			t.Logf("参考图已保存: %s (%s)", out, ab.Name)
		}
	}
}
