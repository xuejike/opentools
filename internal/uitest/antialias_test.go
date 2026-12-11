package uitest

import (
	"image"
	"image/color"
	"testing"
)

// drawAABox 在白底上画黑色矩形，并在紧邻边缘画一圈灰色"抗锯齿"像素
// （不含对角四角，模拟真实渲染中边缘抗锯齿的形态）。
func drawAABox(img *image.RGBA, gray uint8) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	white := color.RGBA{255, 255, 255, 255}
	black := color.RGBA{0, 0, 0, 255}
	aa := color.RGBA{gray, gray, gray, 255}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			inBox := x >= 10 && x < 20 && y >= 10 && y < 20
			inRing := x >= 9 && x <= 20 && y >= 9 && y <= 20 && !inBox
			corner := (x == 9 || x == 20) && (y == 9 || y == 20)
			switch {
			case inBox:
				img.Set(x, y, black)
			case inRing && !corner:
				img.Set(x, y, aa)
			default:
				img.Set(x, y, white)
			}
		}
	}
}

// TestAntialiasIgnored 验证抗锯齿边缘的亮度差异不计入差异，
// 而平坦区域的真实变化会被计入。
func TestAntialiasIgnored(t *testing.T) {
	img1 := image.NewRGBA(image.Rect(0, 0, 40, 40))
	img2 := image.NewRGBA(image.Rect(0, 0, 40, 40))
	drawAABox(img1, 60)
	drawAABox(img2, 200) // 仅抗锯齿环亮度不同

	vc := NewVisualComparator(0.01)
	result, err := vc.Compare(img1, img2)
	if err != nil {
		t.Fatalf("比较失败: %v", err)
	}
	if result.DiffPixels != 0 {
		t.Errorf("抗锯齿差异应被忽略, 实际差异像素 %d", result.DiffPixels)
	}

	// IncludeAA=true 时应计入
	vc.IncludeAA = true
	result, err = vc.Compare(img1, img2)
	if err != nil {
		t.Fatalf("比较失败: %v", err)
	}
	if result.DiffPixels == 0 {
		t.Errorf("IncludeAA=true 时抗锯齿差异应计入")
	}
}

// TestRealChangeCounted 验证平坦区域的真实颜色变化不会被抗锯齿判定吞掉。
func TestRealChangeCounted(t *testing.T) {
	img1 := image.NewRGBA(image.Rect(0, 0, 40, 40))
	img2 := image.NewRGBA(image.Rect(0, 0, 40, 40))
	drawAABox(img1, 60)
	drawAABox(img2, 60)
	// 远离边缘的白底上放一个 3x3 黑块（真实差异）
	for y := 30; y < 33; y++ {
		for x := 30; x < 33; x++ {
			img2.Set(x, y, color.RGBA{0, 0, 0, 255})
		}
	}

	vc := NewVisualComparator(0.01)
	result, err := vc.Compare(img1, img2)
	if err != nil {
		t.Fatalf("比较失败: %v", err)
	}
	if result.DiffPixels != 9 {
		t.Errorf("真实差异应为 9 像素, 实际 %d", result.DiffPixels)
	}
	if result.DiffMask[31*40+31] != 1 {
		t.Errorf("差异掩码应标记真实变化像素")
	}
}