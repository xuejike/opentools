package uitest

import "testing"

func approx(t *testing.T, name string, got, want float64) {
	t.Helper()
	if d := got - want; d > 0.01 || d < -0.01 {
		t.Errorf("%s = %v, 期望 %v", name, got, want)
	}
}

// TestResolveTemplate 验证 padding/gap/fill/固定尺寸的 flex 解析
func TestResolveTemplate(t *testing.T) {
	root := &InspectNode{Tag: "column", Props: map[string]string{"padding": "10 20", "gap": "6"}, Children: []*InspectNode{
		{Tag: "row", Props: map[string]string{"height": "40"}},
		{Tag: "column", Props: map[string]string{"grow": "1"}},
	}}
	r := ResolveTemplate(root, 400, 300)
	if len(r.Children) != 2 {
		t.Fatalf("子数 = %d", len(r.Children))
	}
	row, fill := r.Children[0], r.Children[1]
	// contentW=400-40=360, contentH=300-20=280
	approx(t, "row.X", row.X, 20)
	approx(t, "row.Y", row.Y, 10)
	approx(t, "row.W", row.W, 360)
	approx(t, "row.H", row.H, 40)
	// fill 高 = 280-40-6=234, y=10+40+6=56
	approx(t, "fill.Y", fill.Y, 56)
	approx(t, "fill.H", fill.H, 234)
	approx(t, "fill.W", fill.W, 360)
}

// TestResolvePercent 验证百分比尺寸
func TestResolvePercent(t *testing.T) {
	root := &InspectNode{Tag: "row", Children: []*InspectNode{
		{Tag: "column", Props: map[string]string{"width": "50%"}},
		{Tag: "column", Props: map[string]string{"width": "50%"}},
	}}
	r := ResolveTemplate(root, 400, 300)
	approx(t, "c0.W", r.Children[0].W, 200)
	approx(t, "c1.X", r.Children[1].X, 200)
	approx(t, "c1.W", r.Children[1].W, 200)
}

// TestParsePadding 验证 1/2/4 值 padding
func TestParsePadding(t *testing.T) {
	cases := []struct {
		in   string
		want [4]float64
	}{
		{"8", [4]float64{8, 8, 8, 8}},
		{"8 12", [4]float64{8, 12, 8, 12}},
		{"1 2 3 4", [4]float64{1, 2, 3, 4}},
		{"", [4]float64{0, 0, 0, 0}},
	}
	for _, c := range cases {
		if got := parsePadding(c.in); got != c.want {
			t.Errorf("parsePadding(%q) = %v, 期望 %v", c.in, got, c.want)
		}
	}
}

// TestIoU 验证交并比
func TestIoU(t *testing.T) {
	if v := IoU(0, 0, 10, 10, 0, 0, 10, 10); v != 1 {
		t.Errorf("完全重合 IoU = %v, 期望 1", v)
	}
	if v := IoU(0, 0, 10, 10, 20, 20, 10, 10); v != 0 {
		t.Errorf("分离 IoU = %v, 期望 0", v)
	}
	// 半重叠: inter=50, union=150 → 1/3
	if v := IoU(0, 0, 10, 10, 5, 0, 10, 10); v < 0.33 || v > 0.34 {
		t.Errorf("半重叠 IoU = %v, 期望 ~0.333", v)
	}
}
