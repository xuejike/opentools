package uitest

import (
	"image/color"
	"math"
	"testing"
)

// TestDeltaE2000Lab 用 Sharma et al. 2005 的标准测试向量验证 CIEDE2000 公式，
// 覆盖色相环绕、近零彩度、明度/彩度/色相主导等分支。
func TestDeltaE2000Lab(t *testing.T) {
	cases := []struct {
		name             string
		l1, a1, b1       float64
		l2, a2, b2       float64
		want             float64
	}{
		{"色相主导1", 50, 2.6772, -79.7751, 50, 0, -82.7485, 2.0425},
		{"色相主导2", 50, 3.1571, -77.2803, 50, 0, -82.7485, 2.8615},
		{"色相主导3", 50, 2.8361, -74.0200, 50, 0, -82.7485, 3.4412},
		{"近零彩度1", 50, -1.3802, -84.2814, 50, 0, -82.7485, 1.0000},
		{"近零彩度2", 50, -0.9009, -85.5211, 50, 0, -82.7485, 1.0000},
		{"灰轴附近", 50, 0, 0, 50, -1, 2, 2.3669},
		{"色相环绕1", 50, 2.4900, -0.0010, 50, -2.4900, 0.0009, 7.1792},
		{"色相环绕2", 50, 2.4900, -0.0010, 50, -2.4900, 0.0011, 7.2195},
		{"色相环绕3", 50, -0.0010, 2.4900, 50, 0.0011, -2.4900, 4.7461},
		{"正交色相", 50, 2.5000, 0, 50, 0, -2.5000, 4.3065},
		{"综合差异1", 50, 2.5000, 0, 73, 25, -18, 27.1492},
		{"综合差异2", 50, 2.5000, 0, 61, -5, 29, 22.8977},
		{"综合差异3", 50, 2.5000, 0, 56, -27, -3, 31.9030},
		{"综合差异4", 50, 2.5000, 0, 58, 24, 15, 19.4535},
		{"彩度主导", 50, 2.5000, 0, 50, 3.1736, 0.5854, 1.0000},
		{"真实色对1", 60.2574, -34.0099, 36.2677, 60.4626, -34.1751, 39.4387, 1.2644},
		{"真实色对2", 61.2901, 3.7196, -5.3901, 61.4292, 2.2480, -4.9620, 1.8731},
		{"真实色对3", 22.7233, 20.0904, -46.6940, 23.0331, 14.9730, -42.5619, 2.0373},
		{"暗色对", 6.7747, -0.2908, -2.4247, 5.8714, -0.0985, -2.2286, 0.6377},
		{"极暗色对", 2.0776, 0.0795, -1.1350, 0.9033, -0.0636, -0.5514, 0.9082},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := deltaE2000Lab(c.l1, c.a1, c.b1, c.l2, c.a2, c.b2)
			if math.Abs(got-c.want) > 0.0005 {
				t.Errorf("ΔE00 = %.4f, 期望 %.4f", got, c.want)
			}
		})
	}
}

// TestDeltaE2000RGB 验证 RGB 入口的基本性质
func TestDeltaE2000RGB(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	if de := DeltaE2000(red, red); de != 0 {
		t.Errorf("相同颜色 ΔE 应为 0, 实际 %f", de)
	}

	black := color.RGBA{A: 255}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	if de := DeltaE2000(black, white); math.Abs(de-100) > 0.01 {
		t.Errorf("黑白 ΔE 应约为 100, 实际 %f", de)
	}

	// 设计稿中的真实色对：#b91c1c（期望红）vs #dc2626（偏亮红），应为明显色差
	c1, _ := ParseHexColor("#b91c1c")
	c2, _ := ParseHexColor("#dc2626")
	if de := DeltaE2000(c1, c2); GradeDeltaE(de) != GradeFail {
		t.Errorf("#b91c1c vs #dc2626 ΔE=%.2f, 期望失败级", de)
	}

	// 极接近的灰：应通过
	g1, _ := ParseHexColor("#f3f4f7")
	g2, _ := ParseHexColor("#f4f5f8")
	if de := DeltaE2000(g1, g2); GradeDeltaE(de) != GradePass {
		t.Errorf("接近灰 ΔE=%.2f, 期望通过级", de)
	}
}

// TestParseHexColor 验证 hex 解析与白底合成
func TestParseHexColor(t *testing.T) {
	cases := []struct {
		in   string
		want color.RGBA
	}{
		{"#fff", color.RGBA{255, 255, 255, 255}},
		{"#b91c1c", color.RGBA{0xb9, 0x1c, 0x1c, 255}},
		{"B91C1C", color.RGBA{0xb9, 0x1c, 0x1c, 255}},
		{"#0000002e", color.RGBA{209, 209, 209, 255}}, // 18% 黑合成白底
	}
	for _, c := range cases {
		got, err := ParseHexColor(c.in)
		if err != nil {
			t.Errorf("解析 %s 失败: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("解析 %s = %v, 期望 %v", c.in, got, c.want)
		}
	}
	for _, bad := range []string{"", "#12", "#gggggg", "xyz"} {
		if _, err := ParseHexColor(bad); err == nil {
			t.Errorf("非法值 %q 应报错", bad)
		}
	}
}

// TestGradeDeltaE 验证分级阈值边界
func TestGradeDeltaE(t *testing.T) {
	cases := []struct {
		de   float64
		want ColorGrade
	}{
		{0, GradePass},
		{1.9, GradePass},
		{2, GradeWarn},
		{4.9, GradeWarn},
		{5, GradeFail},
		{100, GradeFail},
	}
	for _, c := range cases {
		if got := GradeDeltaE(c.de); got != c.want {
			t.Errorf("ΔE=%.1f 分级 = %v, 期望 %v", c.de, got, c.want)
		}
	}
	// 自定义阈值
	if got := GradeDeltaEWith(3, 4, 8); got != GradePass {
		t.Errorf("自定义阈值下 ΔE=3 应为通过, 实际 %v", got)
	}
}