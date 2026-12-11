package uitest

import (
	"image"
	"image/color"
	"testing"
)

// TestSampleFlatRegion 纯色区域：背景即主色，无文本
func TestSampleFlatRegion(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	bg, _ := ParseHexColor("#f3f4f7")
	fillRect(img, image.Rect(0, 0, 40, 40), bg)

	s, err := SampleRegion(img, image.Rect(5, 5, 35, 35))
	if err != nil {
		t.Fatalf("采样失败: %v", err)
	}
	if s.Background != bg {
		t.Errorf("背景 = %v, 期望 %v", s.Background, bg)
	}
	if s.HasText {
		t.Errorf("纯色区域不应检出文本")
	}
	if s.BackgroundCoverage != 1 {
		t.Errorf("背景覆盖率应为 1, 实际 %f", s.BackgroundCoverage)
	}
}

// TestSampleTextWithAA 背景 + 黑色字形 + 灰色抗锯齿环：
// 背景取众数，文本取黑色而非抗锯齿灰。
func TestSampleTextWithAA(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	bg, _ := ParseHexColor("#f3f4f7")
	fillRect(img, image.Rect(0, 0, 40, 40), bg)
	// 抗锯齿环（灰色）
	fillRect(img, image.Rect(14, 14, 21, 26), color.RGBA{128, 128, 128, 255})
	// 字形核心（黑色，5x10）
	fillRect(img, image.Rect(15, 15, 20, 25), color.RGBA{0, 0, 0, 255})

	s, err := SampleRegion(img, image.Rect(10, 10, 30, 30))
	if err != nil {
		t.Fatalf("采样失败: %v", err)
	}
	if s.Background != bg {
		t.Errorf("背景 = %v, 期望 %v", s.Background, bg)
	}
	if !s.HasText {
		t.Fatalf("应检出文本色")
	}
	if s.Text != (color.RGBA{0, 0, 0, 255}) {
		t.Errorf("文本色 = %v, 期望黑色（而非抗锯齿灰）", s.Text)
	}
}

// TestSampleColoredText 彩色文本 + 抗锯齿过渡色：文本色应接近设计值
func TestSampleColoredText(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	bg, _ := ParseHexColor("#fef2f2")
	text, _ := ParseHexColor("#b91c1c")
	fillRect(img, image.Rect(0, 0, 40, 40), bg)
	// 抗锯齿过渡色（文本与背景 50% 混合）
	mix := color.RGBA{
		uint8((int(text.R) + int(bg.R)) / 2),
		uint8((int(text.G) + int(bg.G)) / 2),
		uint8((int(text.B) + int(bg.B)) / 2), 255,
	}
	fillRect(img, image.Rect(14, 14, 22, 28), mix)
	fillRect(img, image.Rect(15, 15, 21, 27), text) // 核心 6x12

	s, err := SampleRegion(img, image.Rect(10, 10, 30, 32))
	if err != nil {
		t.Fatalf("采样失败: %v", err)
	}
	if !s.HasText {
		t.Fatalf("应检出文本色")
	}
	if de := DeltaE2000(s.Text, text); de >= DefaultDeltaEWarn {
		t.Errorf("文本色 %v 与设计值 ΔE=%.2f, 应 <2", s.Text, de)
	}
}

// TestSampleEmptyRegion 空区域应报错
func TestSampleEmptyRegion(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if _, err := SampleRegion(img, image.Rect(20, 20, 30, 30)); err == nil {
		t.Errorf("无交集区域应报错")
	}
}