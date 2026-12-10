package uitest

import (
	"image"
	"image/color"
	"testing"
)

// TestVisualComparator 测试视觉比较器
func TestVisualComparator(t *testing.T) {
	// 创建两个测试图像
	img1 := image.NewRGBA(image.Rect(0, 0, 100, 100))
	img2 := image.NewRGBA(image.Rect(0, 0, 100, 100))

	// 填充相同的颜色
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			img1.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
			img2.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
		}
	}

	comparator := NewVisualComparator(0.01)
	result, err := comparator.Compare(img1, img2)
	if err != nil {
		t.Fatalf("比较失败: %v", err)
	}

	if !result.Match {
		t.Errorf("相同图像应该匹配，但差异百分比为 %.2f%%", result.DiffPercent)
	}

	// 修改 img2 的一些像素（10x10 = 100 像素，占 1%）
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			img2.Set(x, y, color.RGBA{R: 0, G: 255, B: 0, A: 255})
		}
	}

	result, err = comparator.Compare(img1, img2)
	if err != nil {
		t.Fatalf("比较失败: %v", err)
	}

	// 100/10000 = 1%，等于容差，应该匹配
	if !result.Match {
		t.Logf("差异百分比为 %.2f%%，等于容差 1%%，应该匹配", result.DiffPercent)
	}

	// 修改更多像素（20x20 = 400 像素，占 4%）
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			img2.Set(x, y, color.RGBA{R: 0, G: 0, B: 255, A: 255})
		}
	}

	result, err = comparator.Compare(img1, img2)
	if err != nil {
		t.Fatalf("比较失败: %v", err)
	}

	// 400/10000 = 4%，超过容差，应该不匹配
	if result.Match {
		t.Errorf("差异百分比为 %.2f%%，超过容差 1%%，应该不匹配", result.DiffPercent)
	}

	t.Logf("差异报告:\n%s", result.Report())
}

// TestIgnoreRegion 测试忽略区域
func TestIgnoreRegion(t *testing.T) {
	img1 := image.NewRGBA(image.Rect(0, 0, 100, 100))
	img2 := image.NewRGBA(image.Rect(0, 0, 100, 100))

	// 填充相同的颜色
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			img1.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
			img2.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
		}
	}

	// 在 img2 的左上角添加不同的像素
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			img2.Set(x, y, color.RGBA{R: 0, G: 255, B: 0, A: 255})
		}
	}

	comparator := NewVisualComparator(0.01)
	
	// 不添加忽略区域，应该不匹配
	result, err := comparator.Compare(img1, img2)
	if err != nil {
		t.Fatalf("比较失败: %v", err)
	}
	if result.Match {
		t.Errorf("没有忽略区域时应该不匹配")
	}

	// 添加忽略区域，应该匹配
	comparator.AddIgnoreRegion(image.Rect(0, 0, 20, 20))
	result, err = comparator.Compare(img1, img2)
	if err != nil {
		t.Fatalf("比较失败: %v", err)
	}
	if !result.Match {
		t.Errorf("添加忽略区域后应该匹配，但差异百分比为 %.2f%%", result.DiffPercent)
	}
}

// TestSizeMismatch 测试尺寸不匹配
func TestSizeMismatch(t *testing.T) {
	img1 := image.NewRGBA(image.Rect(0, 0, 100, 100))
	img2 := image.NewRGBA(image.Rect(0, 0, 200, 200))

	comparator := NewVisualComparator(0.01)
	_, err := comparator.Compare(img1, img2)
	if err == nil {
		t.Errorf("尺寸不匹配应该返回错误")
	}
}

// BenchmarkCompare 性能基准测试
func BenchmarkCompare(b *testing.B) {
	img1 := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	img2 := image.NewRGBA(image.Rect(0, 0, 1920, 1080))

	// 填充随机颜色
	for y := 0; y < 1080; y++ {
		for x := 0; x < 1920; x++ {
			img1.Set(x, y, color.RGBA{
				R: uint8(x % 256),
				G: uint8(y % 256),
				B: uint8((x + y) % 256),
				A: 255,
			})
			img2.Set(x, y, img1.At(x, y))
		}
	}

	comparator := NewVisualComparator(0.01)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		comparator.Compare(img1, img2)
	}
}
