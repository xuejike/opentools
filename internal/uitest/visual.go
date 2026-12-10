// Package uitest 提供 UI 视觉回归测试工具
package uitest

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

// VisualComparator 用于比较应用截图与设计稿
type VisualComparator struct {
	// 容差阈值（0-1），表示允许的颜色差异比例
	Tolerance float64
	// 忽略区域（如动态内容、时间戳等）
	IgnoreRegions []image.Rectangle
}

// ComparisonResult 比较结果
type ComparisonResult struct {
	// 是否匹配
	Match bool
	// 差异像素数量
	DiffPixels int
	// 总像素数量
	TotalPixels int
	// 差异百分比
	DiffPercent float64
	// 差异图像（标记出不同的像素）
	DiffImage *image.RGBA
}

// NewVisualComparator 创建视觉比较器
func NewVisualComparator(tolerance float64) *VisualComparator {
	return &VisualComparator{
		Tolerance: tolerance,
	}
}

// AddIgnoreRegion 添加忽略区域
func (vc *VisualComparator) AddIgnoreRegion(r image.Rectangle) {
	vc.IgnoreRegions = append(vc.IgnoreRegions, r)
}

// Compare 比较两张图像
func (vc *VisualComparator) Compare(actual, expected image.Image) (*ComparisonResult, error) {
	// 检查尺寸是否一致
	if actual.Bounds() != expected.Bounds() {
		return nil, fmt.Errorf("图像尺寸不匹配: actual=%v, expected=%v",
			actual.Bounds(), expected.Bounds())
	}

	bounds := actual.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	totalPixels := width * height

	// 创建差异图像
	diffImg := image.NewRGBA(bounds)

	// 复制原图作为基础
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			diffImg.Set(x, y, actual.At(x, y))
		}
	}

	diffPixels := 0

	// 逐像素比较
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			// 检查是否在忽略区域
			if vc.isInIgnoreRegion(x, y) {
				continue
			}

			actualColor := actual.At(x, y)
			expectedColor := expected.At(x, y)

			if !vc.colorsMatch(actualColor, expectedColor) {
				diffPixels++
				// 在差异图像中标记为红色
				diffImg.Set(x, y, color.RGBA{R: 255, A: 128})
			}
		}
	}

	diffPercent := float64(diffPixels) / float64(totalPixels) * 100
	match := diffPercent <= vc.Tolerance*100

	return &ComparisonResult{
		Match:       match,
		DiffPixels:  diffPixels,
		TotalPixels: totalPixels,
		DiffPercent: diffPercent,
		DiffImage:   diffImg,
	}, nil
}

// isInIgnoreRegion 检查坐标是否在忽略区域内
func (vc *VisualComparator) isInIgnoreRegion(x, y int) bool {
	for _, r := range vc.IgnoreRegions {
		if r.Min.X <= x && x < r.Max.X && r.Min.Y <= y && y < r.Max.Y {
			return true
		}
	}
	return false
}

// colorsMatch 检查两个颜色是否在容差范围内匹配
func (vc *VisualComparator) colorsMatch(c1, c2 color.Color) bool {
	r1, g1, b1, a1 := c1.RGBA()
	r2, g2, b2, a2 := c2.RGBA()

	// 计算颜色差异（欧几里得距离）
	dr := float64(r1) - float64(r2)
	dg := float64(g1) - float64(g2)
	db := float64(b1) - float64(b2)
	da := float64(a1) - float64(a2)

	distance := (dr*dr + dg*dg + db*db + da*da) / (4 * 65535 * 65535)

	// 容差阈值（可调整）
	return distance < 0.01
}

// SaveDiffImage 保存差异图像
func (cr *ComparisonResult) SaveDiffImage(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return png.Encode(file, cr.DiffImage)
}

// Report 生成比较报告
func (cr *ComparisonResult) Report() string {
	status := "❌ 不匹配"
	if cr.Match {
		status = "✅ 匹配"
	}

	return fmt.Sprintf(`
视觉比较报告
============
状态: %s
差异像素: %d / %d
差异百分比: %.2f%%
`, status, cr.DiffPixels, cr.TotalPixels, cr.DiffPercent)
}

// LoadImage 加载 PNG 图像
func LoadImage(filename string) (image.Image, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return png.Decode(file)
}

// SaveImage 保存 PNG 图像
func SaveImage(img image.Image, filename string) error {
	// 确保目录存在
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return png.Encode(file, img)
}

// ImageToBytes 将图像转换为 PNG 字节
func ImageToBytes(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
