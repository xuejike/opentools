// runtime_color.go 运行时配色采样：按设计节点 bbox 从截图中提取主色，与设计 fill 做 ΔE 比对。
package uitest

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

// RuntimeColorDiff 运行时配色差异
type RuntimeColorDiff struct {
	DesignID   string     `json:"designId"`
	Expected   string     `json:"expected"`
	Actual     string     `json:"actual"`
	DeltaE     float64    `json:"deltaE"`
	Grade      ColorGrade `json:"grade"`
	Confidence float64    `json:"confidence"` // 采样可信度 0~1
}

// RuntimeColorCheck 运行时配色比对
func RuntimeColorCheck(img image.Image, ab *DesignArtboard, tol float64) []RuntimeColorDiff {
	var diffs []RuntimeColorDiff
	if img == nil || ab == nil || ab.Root == nil {
		return diffs
	}

	// 遍历设计节点，对 fill 非空的节点采样
	ab.Root.Walk(func(n *DesignNode) bool {
		if n.Fill == nil || n.Fill.Color == "" || n.Type == "text" {
			return true
		}
		// 采样区域：节点 bbox
		r := image.Rect(
			int(math.Round(n.X)),
			int(math.Round(n.Y)),
			int(math.Round(n.X+n.Width)),
			int(math.Round(n.Y+n.Height)),
		)
		sample, err := SampleRegion(img, r)
		if err != nil {
			return true
		}
		// 设计 fill 颜色
		exp, err := ParseHexColor(n.Fill.Color)
		if err != nil {
			return true
		}
		// ΔE 比对
		de := DeltaE2000(exp, sample.Background)
		grade := GradeDeltaE(de)
		// 可信度：背景覆盖率越高越可信
		confidence := sample.BackgroundCoverage
		if confidence > 1 {
			confidence = 1
		}
		diffs = append(diffs, RuntimeColorDiff{
			DesignID:   n.ID,
			Expected:   n.Fill.Color,
			Actual:     rgbToHex(sample.Background),
			DeltaE:     de,
			Grade:      grade,
			Confidence: confidence,
		})
		return true
	})
	return diffs
}

// rgbToHex 把 color.RGBA 转为 #rrggbb
func rgbToHex(c color.RGBA) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}
