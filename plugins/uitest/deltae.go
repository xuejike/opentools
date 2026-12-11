// 色差计算：CIEDE2000（ΔE00）与判定分级。
// 相比 RGB 欧氏距离，ΔE00 与人眼感知一致，用于配色验证的通过/警告/失败判定。
package uitest

import (
	"fmt"
	"image/color"
	"math"
	"strings"
)

// 默认 ΔE 分级阈值：ΔE<2 人眼不可辨（通过），2~5 警告，>=5 失败。
const (
	DefaultDeltaEWarn = 2.0
	DefaultDeltaEFail = 5.0
)

// ColorGrade 配色差异分级
type ColorGrade int

const (
	// GradePass 通过（人眼不可辨）
	GradePass ColorGrade = iota
	// GradeWarn 警告（可察觉但可接受）
	GradeWarn
	// GradeFail 失败（明显色差）
	GradeFail
)

// String 返回分级的中文描述
func (g ColorGrade) String() string {
	switch g {
	case GradePass:
		return "通过"
	case GradeWarn:
		return "警告"
	default:
		return "失败"
	}
}

// GradeDeltaE 按默认阈值对 ΔE 分级
func GradeDeltaE(deltaE float64) ColorGrade {
	return GradeDeltaEWith(deltaE, DefaultDeltaEWarn, DefaultDeltaEFail)
}

// GradeDeltaEWith 按自定义阈值对 ΔE 分级
func GradeDeltaEWith(deltaE, warn, fail float64) ColorGrade {
	switch {
	case deltaE < warn:
		return GradePass
	case deltaE < fail:
		return GradeWarn
	default:
		return GradeFail
	}
}

// ParseHexColor 解析 #rgb / #rrggbb / #rrggbbaa 为 RGBA。
// 带 alpha 的颜色按白底合成，保证与设计工具预览一致。
func ParseHexColor(s string) (color.RGBA, error) {
	orig := s
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.TrimPrefix(s, "#")
	expand := func(t string) string {
		var b strings.Builder
		for _, c := range t {
			b.WriteRune(c)
			b.WriteRune(c)
		}
		return b.String()
	}
	switch len(s) {
	case 3:
		s = expand(s)
	case 4:
		s = expand(s)
	case 6, 8:
	default:
		return color.RGBA{}, fmt.Errorf("非法颜色值: %s", orig)
	}
	var vals [4]uint8
	vals[3] = 255
	for i := 0; i < len(s)/2; i++ {
		var v int
		if _, err := fmt.Sscanf(s[i*2:i*2+2], "%02x", &v); err != nil {
			return color.RGBA{}, fmt.Errorf("非法颜色值: %s", orig)
		}
		vals[i] = uint8(v)
	}
	r, g, b, a := vals[0], vals[1], vals[2], vals[3]
	if a < 255 {
		// 白底合成
		af := float64(a) / 255
		r = uint8(math.Round(float64(r)*af + 255*(1-af)))
		g = uint8(math.Round(float64(g)*af + 255*(1-af)))
		b = uint8(math.Round(float64(b)*af + 255*(1-af)))
		a = 255
	}
	return color.RGBA{R: r, G: g, B: b, A: a}, nil
}

// DeltaE2000 计算两个颜色的 CIEDE2000 色差（忽略 alpha，仅比较 RGB）。
func DeltaE2000(c1, c2 color.Color) float64 {
	l1, a1, b1 := rgbToLab(c1)
	l2, a2, b2 := rgbToLab(c2)
	return deltaE2000Lab(l1, a1, b1, l2, a2, b2)
}

// rgbToLab 将颜色转为 CIE L*a*b*（D65 白点）。
func rgbToLab(c color.Color) (l, a, b float64) {
	r, g, bb, _ := c.RGBA()
	// 16 位值转 0~1 并做 sRGB 线性化
	lin := func(v uint32) float64 {
		f := float64(v) / 65535
		if f <= 0.04045 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	rl, gl, bl := lin(r), lin(g), lin(bb)

	// 线性 RGB → XYZ（D65）
	x := 0.4124564*rl + 0.3575761*gl + 0.1804375*bl
	y := 0.2126729*rl + 0.7151522*gl + 0.0721750*bl
	z := 0.0193339*rl + 0.1191920*gl + 0.9503041*bl

	// 归一化到 D65 白点
	x /= 0.95047
	z /= 1.08883

	f := func(t float64) float64 {
		const delta = 6.0 / 29.0
		if t > delta*delta*delta {
			return math.Cbrt(t)
		}
		return t/(3*delta*delta) + 4.0/29.0
	}
	fx, fy, fz := f(x), f(y), f(z)
	l = 116*fy - 16
	a = 500 * (fx - fy)
	b = 200 * (fy - fz)
	return
}

// deltaE2000Lab 是 CIEDE2000 公式的 Lab 空间实现（Sharma et al. 2005）。
func deltaE2000Lab(l1, a1, b1, l2, a2, b2 float64) float64 {
	const deg2rad = math.Pi / 180
	const rad2deg = 180 / math.Pi
	pow25_7 := math.Pow(25, 7)

	c1 := math.Hypot(a1, b1)
	c2 := math.Hypot(a2, b2)
	cBar := (c1 + c2) / 2
	cBar7 := math.Pow(cBar, 7)
	g := 0.5 * (1 - math.Sqrt(cBar7/(cBar7+pow25_7)))

	a1p := (1 + g) * a1
	a2p := (1 + g) * a2
	c1p := math.Hypot(a1p, b1)
	c2p := math.Hypot(a2p, b2)

	hp := func(b, ap float64) float64 {
		if b == 0 && ap == 0 {
			return 0
		}
		h := math.Atan2(b, ap) * rad2deg
		if h < 0 {
			h += 360
		}
		return h
	}
	h1p := hp(b1, a1p)
	h2p := hp(b2, a2p)

	dLp := l2 - l1
	dCp := c2p - c1p

	var dhp float64
	switch {
	case c1p*c2p == 0:
		dhp = 0
	case math.Abs(h2p-h1p) <= 180:
		dhp = h2p - h1p
	case h2p-h1p > 180:
		dhp = h2p - h1p - 360
	default:
		dhp = h2p - h1p + 360
	}
	dHp := 2 * math.Sqrt(c1p*c2p) * math.Sin(dhp/2*deg2rad)

	lBarp := (l1 + l2) / 2
	cBarp := (c1p + c2p) / 2

	var hBarp float64
	switch {
	case c1p*c2p == 0:
		hBarp = h1p + h2p
	case math.Abs(h1p-h2p) <= 180:
		hBarp = (h1p + h2p) / 2
	case h1p+h2p < 360:
		hBarp = (h1p + h2p + 360) / 2
	default:
		hBarp = (h1p + h2p - 360) / 2
	}

	t := 1 - 0.17*math.Cos((hBarp-30)*deg2rad) +
		0.24*math.Cos(2*hBarp*deg2rad) +
		0.32*math.Cos((3*hBarp+6)*deg2rad) -
		0.20*math.Cos((4*hBarp-63)*deg2rad)

	dTheta := 30 * math.Exp(-math.Pow((hBarp-275)/25, 2))
	cBarp7 := math.Pow(cBarp, 7)
	rc := 2 * math.Sqrt(cBarp7/(cBarp7+pow25_7))

	sl := 1 + (0.015*math.Pow(lBarp-50, 2))/math.Sqrt(20+math.Pow(lBarp-50, 2))
	sc := 1 + 0.045*cBarp
	sh := 1 + 0.015*cBarp*t
	rt := -math.Sin(2*dTheta*deg2rad) * rc

	termL := dLp / sl
	termC := dCp / sc
	termH := dHp / sh
	return math.Sqrt(termL*termL + termC*termC + termH*termH + rt*termC*termH)
}