// 区域主色提取：以设计节点 bbox 为采样区，从截图中提取背景主色与文本色，
// 供运行时配色验证与设计 fill 做 ΔE 比对。
package uitest

import (
	"fmt"
	"image"
	"image/color"
)

// RegionSample 区域采样结果
type RegionSample struct {
	// 背景主色（平坦区域众数色）
	Background color.RGBA
	// 背景主色占区域像素的比例
	BackgroundCoverage float64
	// 文本色（与背景反差最大的显著色簇）
	Text color.RGBA
	// 文本色占比
	TextCoverage float64
	// 是否存在显著文本/前景色
	HasText bool
	// 区域有效像素数
	Pixels int
}

// textContrastThreshold 判定前景色的最小 ΔE（与背景）
const textContrastThreshold = 10.0

// SampleRegion 采样图像中指定区域的主色。
// 背景取"平坦区域像素"（抗锯齿边缘剔除）的众数色；
// 文本取与背景 ΔE 超过阈值的颜色中频次最高者（抗锯齿过渡色分散，不会成为众数）。
func SampleRegion(img image.Image, r image.Rectangle) (RegionSample, error) {
	b := img.Bounds()
	r = r.Intersect(b)
	if r.Empty() {
		return RegionSample{}, fmt.Errorf("采样区域为空或与图像无交集: %v", r)
	}

	data := toRGBABytes(img)
	w := b.Dx()
	toPos := func(x, y int) int { return ((y-b.Min.Y)*w + (x - b.Min.X)) * 4 }

	type entry struct {
		c     color.RGBA
		count int
	}
	bgHist := make(map[uint32]*entry)   // 平坦像素直方图（背景候选）
	allHist := make(map[uint32]*entry)  // 全部像素直方图（文本候选）
	total := 0

	key := func(pos int) uint32 {
		return uint32(data[pos])<<16 | uint32(data[pos+1])<<8 | uint32(data[pos+2])
	}
	add := func(h map[uint32]*entry, pos int) {
		k := key(pos)
		if e, ok := h[k]; ok {
			e.count++
		} else {
			h[k] = &entry{c: color.RGBA{data[pos], data[pos+1], data[pos+2], 255}, count: 1}
		}
	}

	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			pos := toPos(x, y)
			total++
			add(allHist, pos)
			// 平坦区域判定：8 邻域中 >=3 个相同像素（剔除抗锯齿边缘）
			if hasManySiblings(data, x-b.Min.X, y-b.Min.Y, w, b.Dy()) {
				add(bgHist, pos)
			}
		}
	}

	var sample RegionSample
	sample.Pixels = total

	// 背景：平坦像素众数；无平坦像素时退化为全区域众数
	pickMode := func(h map[uint32]*entry) *entry {
		var best *entry
		for _, e := range h {
			if best == nil || e.count > best.count || (e.count == best.count && keyOf(e.c) < keyOf(best.c)) {
				best = e
			}
		}
		return best
	}
	bg := pickMode(bgHist)
	if bg == nil {
		bg = pickMode(allHist)
	}
	if bg != nil {
		sample.Background = bg.c
		sample.BackgroundCoverage = float64(bg.count) / float64(total)
	}

	// 文本：与背景反差显著的颜色中频次最高者
	var text *entry
	for _, e := range allHist {
		if DeltaE2000(e.c, sample.Background) < textContrastThreshold {
			continue
		}
		if text == nil || e.count > text.count || (e.count == text.count && keyOf(e.c) < keyOf(text.c)) {
			text = e
		}
	}
	if text != nil {
		sample.Text = text.c
		sample.TextCoverage = float64(text.count) / float64(total)
		sample.HasText = true
	}
	return sample, nil
}

func keyOf(c color.RGBA) uint32 {
	return uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
}