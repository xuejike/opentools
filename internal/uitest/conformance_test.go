package uitest

import (
	"fmt"
	"testing"
)

// TestEvalColorExpr 静态 hex 与 theme 引用求值
func TestEvalColorExpr(t *testing.T) {
	if hex, ok := EvalColorExpr("#B91C1C", "light"); !ok || hex != "#b91c1c" {
		t.Errorf("静态 hex 求值错误: %s %v", hex, ok)
	}
	l, ok1 := EvalColorExpr("theme.background", "light")
	d, ok2 := EvalColorExpr("theme.background", "dark")
	if !ok1 || !ok2 {
		t.Fatalf("theme.background 应可求值")
	}
	if l == d {
		t.Errorf("亮/暗 background 应不同: %s", l)
	}
	if _, ok := EvalColorExpr("isValid()", "light"); ok {
		t.Errorf("函数调用不应静态求值")
	}
}

// TestTemplateColor 文本取 color、容器取 background
func TestTemplateColor(t *testing.T) {
	txt := &InspectNode{Tag: "text", DynamicProps: map[string]string{"color": "theme.textMuted"}}
	if hex, src, ok := TemplateColor(txt, "light"); !ok || src != ":color" || hex == "" {
		t.Errorf("文本颜色提取错误: %s %s %v", hex, src, ok)
	}
	box := &InspectNode{Tag: "column", Props: map[string]string{"background": "#fef2f2"}}
	if hex, _, ok := TemplateColor(box, "light"); !ok || hex != "#fef2f2" {
		t.Errorf("容器背景提取错误: %s %v", hex, ok)
	}
}

// buildArtboard 构造根+单子容器的画板与模板
func buildArtboard(childH float64, designFill, tmplBg string) (*DesignArtboard, *InspectNode) {
	ab := &DesignArtboard{Theme: "light", Width: 100, Height: 100, Root: &DesignNode{
		ID: "d0", Type: "frame", Width: 100, Height: 100, Children: []*DesignNode{
			{ID: "d1", Type: "frame", X: 0, Y: 0, Width: 100, Height: childH,
				Fill: &DesignFill{Type: "solid", Color: designFill, Alpha: 1}},
		},
	}}
	tmpl := &InspectNode{Tag: "column", ID: "t0", Children: []*InspectNode{
		{Tag: "column", ID: "t1", Props: map[string]string{"width": "100", "height": itoa(childH), "background": tmplBg}},
	}}
	return ab, tmpl
}

func itoa(f float64) string {
	return fmt.Sprintf("%.0f", f)
}

// TestStaticLayoutTolerance 容差内通过、超容差报差异
func TestStaticLayoutTolerance(t *testing.T) {
	ab, tmpl := buildArtboard(20, "#ffffff", "#ffffff")
	res := StaticCheck(ab, tmpl, NodeMap{}, 2)
	for _, l := range res.Layout {
		if l.DesignID == "d1" && !l.Pass {
			t.Errorf("容差内不应报布局差异: %+v", l)
		}
	}

	ab2, tmpl2 := buildArtboard(20, "#ffffff", "#ffffff")
	// 模板高度改 30 → 超容差
	tmpl2.Children[0].Props["height"] = "30"
	res2 := StaticCheck(ab2, tmpl2, NodeMap{}, 2)
	var found bool
	for _, l := range res2.Layout {
		if l.DesignID == "d1" && l.Field == "height" && !l.Pass {
			found = true
		}
	}
	if !found {
		t.Errorf("超容差应报 height 差异: %+v", res2.Layout)
	}
}

// TestStaticColorGrades 三级配色判定
func TestStaticColorGrades(t *testing.T) {
	cases := []struct {
		design, tmpl string
		want         ColorGrade
	}{
		{"#b91c1c", "#b91c1c", GradePass},
		{"#b91c1c", "#dc2626", GradeFail},
	}
	for _, c := range cases {
		ab, tmpl := buildArtboard(20, c.design, c.tmpl)
		res := StaticCheck(ab, tmpl, NodeMap{}, 2)
		var got *ColorDiff
		for i := range res.Color {
			if res.Color[i].DesignID == "d1" {
				got = &res.Color[i]
			}
		}
		if got == nil {
			t.Fatalf("应产出 d1 配色差异 (%s vs %s)", c.design, c.tmpl)
		}
		if got.Grade != c.want {
			t.Errorf("%s vs %s ΔE=%.2f 分级=%v, 期望 %v", c.design, c.tmpl, got.DeltaE, got.Grade, c.want)
		}
	}
}

// TestStaticVerdict 聚合判定
func TestStaticVerdict(t *testing.T) {
	ab, tmpl := buildArtboard(20, "#b91c1c", "#dc2626")
	if g := StaticCheck(ab, tmpl, NodeMap{}, 2).Verdict(); g != GradeFail {
		t.Errorf("明显色差应判失败, 实际 %v", g)
	}
	ab2, tmpl2 := buildArtboard(20, "#ffffff", "#ffffff")
	if g := StaticCheck(ab2, tmpl2, NodeMap{}, 2).Verdict(); g != GradePass {
		t.Errorf("一致应判通过, 实际 %v", g)
	}
}
