// runtime_pixel.go 像素兜底比对：抗锯齿感知全图比对 + 差异聚类，
// 整体差异率门禁默认 ≤0.5%，动态内容用忽略区域遮罩。
package uitest

import (
	"image"
	"math"
)

// DefaultPixelTolerance 默认像素差异率门禁（0.5%）
const DefaultPixelTolerance = 0.005

// RuntimePixelResult 像素比对结果
type RuntimePixelResult struct {
	Match       bool           `json:"match"`
	DiffPercent float64        `json:"diffPercent"`
	DiffPixels  int            `json:"diffPixels"`
	TotalPixels int            `json:"totalPixels"`
	Clusters    []DiffCluster  `json:"clusters"`
	DiffImage   *image.RGBA    `json:"-"`
}

// RuntimePixelCheck 像素兜底比对
func RuntimePixelCheck(actual, expected image.Image, ignoreRegions []image.Rectangle, tol float64) (*RuntimePixelResult, error) {
	if tol <= 0 {
		tol = DefaultPixelTolerance
	}
	vc := NewVisualComparator(tol)
	vc.IgnoreRegions = ignoreRegions
	cr, err := vc.Compare(actual, expected)
	if err != nil {
		return nil, err
	}
	clusters := cr.Clusters(10) // 过滤小噪点
	return &RuntimePixelResult{
		Match:       cr.Match,
		DiffPercent: cr.DiffPercent,
		DiffPixels:  cr.DiffPixels,
		TotalPixels: cr.TotalPixels,
		Clusters:    clusters,
		DiffImage:   cr.DiffImage,
	}, nil
}

// TextMaskRegions 按设计文本节点 bbox 生成遮罩区域（外扩 2px）
func TextMaskRegions(ab *DesignArtboard) []image.Rectangle {
	var regions []image.Rectangle
	if ab == nil || ab.Root == nil {
		return regions
	}
	ab.Root.Walk(func(n *DesignNode) bool {
		if n.Type == "text" {
			r := image.Rect(
				int(math.Round(n.X))-2,
				int(math.Round(n.Y))-2,
				int(math.Round(n.X+n.Width))+2,
				int(math.Round(n.Y+n.Height))+2,
			)
			regions = append(regions, r)
		}
		return true
	})
	return regions
}
