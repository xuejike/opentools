package uitest

import (
	"path/filepath"
	"testing"
)

// TestRenderDesign 渲染主面板亮色画板并保存为参考图
func TestRenderDesign(t *testing.T) {
	spec, err := LoadDesignSpec(filepath.Join("testdata", "design-spec.json"))
	if err != nil {
		t.Fatalf("加载设计规格失败: %v", err)
	}
	// 找主面板亮色画板
	var ab *DesignArtboard
	for i := range spec.Artboards {
		if spec.Artboards[i].Name == "主面板 · 亮色" {
			ab = &spec.Artboards[i]
			break
		}
	}
	if ab == nil {
		t.Fatal("未找到主面板亮色画板")
	}
	img, err := RenderDesign(ab)
	if err != nil {
		t.Fatalf("渲染失败: %v", err)
	}
	b := img.Bounds()
	if b.Dx() != int(ab.Width) || b.Dy() != int(ab.Height) {
		t.Errorf("渲染尺寸 %dx%d, 期望 %dx%d", b.Dx(), b.Dy(), int(ab.Width), int(ab.Height))
	}
	// 保存参考图
	out := filepath.Join("testdata", "designs", "panel_light_ref.png")
	if err := RenderDesignToFile(out, ab); err != nil {
		t.Fatalf("保存参考图失败: %v", err)
	}
	t.Logf("参考图已保存: %s (%dx%d)", out, b.Dx(), b.Dy())
}

// TestRenderAllArtboards 渲染全部画板，验证不崩溃
func TestRenderAllArtboards(t *testing.T) {
	spec, err := LoadDesignSpec(filepath.Join("testdata", "design-spec.json"))
	if err != nil {
		t.Fatalf("加载设计规格失败: %v", err)
	}
	for _, ab := range spec.Artboards {
		ab := ab
		img, err := RenderDesign(&ab)
		if err != nil {
			t.Errorf("画板 %s(%s) 渲染失败: %v", ab.ID, ab.Name, err)
			continue
		}
		b := img.Bounds()
		if b.Dx() <= 0 || b.Dy() <= 0 {
			t.Errorf("画板 %s 渲染尺寸无效: %dx%d", ab.ID, b.Dx(), b.Dy())
		}
	}
}
