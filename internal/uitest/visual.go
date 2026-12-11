// Package uitest 提供 UI 视觉回归测试工具
package uitest

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// VisualComparator 用于比较应用截图与设计稿。
// 采用 pixelmatch 式算法：YIQ 感知色差 + 抗锯齿像素邻域判定，
// 避免字体边缘抗锯齿造成误报。
type VisualComparator struct {
	// 容差阈值（0-1），表示允许的差异像素比例
	Tolerance float64
	// 忽略区域（如动态内容、时间戳等）
	IgnoreRegions []image.Rectangle
	// 单像素色差阈值（0-1），越大越宽松，默认 0.1
	PixelThreshold float64
	// 是否将抗锯齿像素计入差异（默认 false，即忽略抗锯齿）
	IncludeAA bool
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
	// 差异掩码（1=差异像素），供差异聚类使用，按行优先排列
	DiffMask []byte
	// 图像宽高
	Width, Height int
}

// NewVisualComparator 创建视觉比较器
func NewVisualComparator(tolerance float64) *VisualComparator {
	return &VisualComparator{
		Tolerance:      tolerance,
		PixelThreshold: 0.1,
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

	// 预转换为 RGBA 字节数组，避免逐像素 At() 的开销
	a := toRGBABytes(actual)
	e := toRGBABytes(expected)

	threshold := vc.PixelThreshold
	if threshold <= 0 {
		threshold = 0.1
	}
	// pixelmatch 的阈值换算：35215 = 255² * 0.5437（YIQ 最大色差系数）
	maxDelta := 35215 * threshold * threshold

	// 创建差异图像（复制原图作为基础）
	diffImg := image.NewRGBA(bounds)
	copy(diffImg.Pix, a)

	mask := make([]byte, totalPixels)
	diffPixels := 0

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if vc.isInIgnoreRegion(bounds.Min.X+x, bounds.Min.Y+y) {
				continue
			}
			pos := (y*width + x) * 4
			delta := colorDeltaYIQ(a, e, pos, pos, false)
			if math.Abs(delta) <= maxDelta {
				continue
			}
			// 超阈值：检查是否为抗锯齿像素
			if !vc.IncludeAA &&
				(isAntialiased(a, x, y, width, height, e) || isAntialiased(e, x, y, width, height, a)) {
				continue
			}
			diffPixels++
			mask[y*width+x] = 1
			// 在差异图像中标记为红色
			diffImg.Pix[pos] = 255
			diffImg.Pix[pos+1] = 0
			diffImg.Pix[pos+2] = 0
			diffImg.Pix[pos+3] = 128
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
		DiffMask:    mask,
		Width:       width,
		Height:      height,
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

// toRGBABytes 将任意图像转为紧凑 RGBA 字节数组（左上角为原点）。
func toRGBABytes(img image.Image) []byte {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if rgba, ok := img.(*image.RGBA); ok && b.Min == (image.Point{}) && rgba.Stride == w*4 {
		return rgba.Pix
	}
	out := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bb, a := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			pos := (y*w + x) * 4
			out[pos] = uint8(r >> 8)
			out[pos+1] = uint8(g >> 8)
			out[pos+2] = uint8(bb >> 8)
			out[pos+3] = uint8(a >> 8)
		}
	}
	return out
}

// colorDeltaYIQ 计算两像素的 YIQ 感知色差。
// 返回值为正表示 p1 更亮，为负表示 p2 更亮；yOnly 时仅比较亮度。
// 透明像素按白底合成。
func colorDeltaYIQ(d1, d2 []byte, p1, p2 int, yOnly bool) float64 {
	r1, g1, b1, a1 := float64(d1[p1]), float64(d1[p1+1]), float64(d1[p1+2]), float64(d1[p1+3])
	r2, g2, b2, a2 := float64(d2[p2]), float64(d2[p2+1]), float64(d2[p2+2]), float64(d2[p2+3])

	if a1 == a2 && r1 == r2 && g1 == g2 && b1 == b2 {
		return 0
	}
	if a1 < 255 {
		af := a1 / 255
		r1 = blendWhite(r1, af)
		g1 = blendWhite(g1, af)
		b1 = blendWhite(b1, af)
	}
	if a2 < 255 {
		af := a2 / 255
		r2 = blendWhite(r2, af)
		g2 = blendWhite(g2, af)
		b2 = blendWhite(b2, af)
	}

	y1 := yiqY(r1, g1, b1)
	y2 := yiqY(r2, g2, b2)
	y := y1 - y2
	if yOnly {
		return y
	}

	i := yiqI(r1, g1, b1) - yiqI(r2, g2, b2)
	q := yiqQ(r1, g1, b1) - yiqQ(r2, g2, b2)

	delta := 0.5053*y*y + 0.299*i*i + 0.1957*q*q
	if y1 > y2 {
		return delta
	}
	return -delta
}

func blendWhite(c, alpha float64) float64 { return 255 + (c-255)*alpha }

func yiqY(r, g, b float64) float64 { return r*0.29889531 + g*0.58662247 + b*0.11448223 }
func yiqI(r, g, b float64) float64 { return r*0.59597799 - g*0.27417610 - b*0.32180189 }
func yiqQ(r, g, b float64) float64 { return r*0.21147017 - g*0.52261711 + b*0.31114694 }

// isAntialiased 判断 img 中 (x,y) 是否为抗锯齿像素（pixelmatch 算法）：
// 考察 8 邻域，找到亮度最接近与最远的邻居，若其中任一邻居在两张图中
// 都属于平坦区域（>=3 个相同邻居），则当前像素视为形状边缘的抗锯齿。
func isAntialiased(img []byte, x, y, w, h int, other []byte) bool {
	x0, y0 := max(x-1, 0), max(y-1, 0)
	x1, y1 := min(x+1, w-1), min(y+1, h-1)
	pos := (y*w + x) * 4

	zeroes := 0
	if x == x0 || x == x1 || y == y0 || y == y1 {
		zeroes = 1 // 边界像素按已有 1 个相同邻居计
	}
	var minDelta, maxDelta float64
	var minX, minY, maxX, maxY int

	for ny := y0; ny <= y1; ny++ {
		for nx := x0; nx <= x1; nx++ {
			if nx == x && ny == y {
				continue
			}
			npos := (ny*w + nx) * 4
			delta := colorDeltaYIQ(img, img, pos, npos, true)
			if delta == 0 {
				zeroes++
				if zeroes > 2 {
					return false // 平坦区域内部，不是边缘
				}
			} else if delta < minDelta {
				minDelta = delta
				minX, minY = nx, ny
			} else if delta > maxDelta {
				maxDelta = delta
				maxX, maxY = nx, ny
			}
		}
	}
	if minDelta == 0 || maxDelta == 0 {
		return false
	}

	return (hasManySiblings(img, minX, minY, w, h) && hasManySiblings(other, minX, minY, w, h)) ||
		(hasManySiblings(img, maxX, maxY, w, h) && hasManySiblings(other, maxX, maxY, w, h))
}

// hasManySiblings 判断 (x,y) 是否处于平坦区域（8 邻域中 >=3 个相同像素）。
func hasManySiblings(img []byte, x, y, w, h int) bool {
	x0, y0 := max(x-1, 0), max(y-1, 0)
	x1, y1 := min(x+1, w-1), min(y+1, h-1)
	pos := (y*w + x) * 4
	zeroes := 0
	if x == x0 || x == x1 || y == y0 || y == y1 {
		zeroes = 1
	}
	for ny := y0; ny <= y1; ny++ {
		for nx := x0; nx <= x1; nx++ {
			if nx == x && ny == y {
				continue
			}
			npos := (ny*w + nx) * 4
			if img[pos] == img[npos] && img[pos+1] == img[npos+1] &&
				img[pos+2] == img[npos+2] && img[pos+3] == img[npos+3] {
				zeroes++
				if zeroes > 2 {
					return true
				}
			}
		}
	}
	return false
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