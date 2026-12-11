package uitest

import (
	"path/filepath"
	"testing"
)

// TestStaticConformanceTools 对已实现的 JSON 工具/计算稿纸模板跑静态验证，
// 产出首份真实差异清单（报告形态，不据此失败；差异修复另行确认）。
func TestStaticConformanceTools(t *testing.T) {
	spec, err := LoadDesignSpec(filepath.Join("testdata", "design-spec.json"))
	if err != nil {
		t.Skipf("设计规格缺失: %v", err)
	}
	insp, err := LoadInspect(filepath.Join("testdata", "inspect-tools.json"))
	if err != nil {
		t.Skipf("inspect 产物缺失: %v", err)
	}
	nm, _ := LoadNodeMap(filepath.Join("testdata", "node-map.json"))

	cases := []struct{ view, iface string }{
		{"jsontool", "08 JSON 工具"},
		{"calcpad", "07 计算稿纸"},
	}
	for _, c := range cases {
		v, ok := insp.View(c.view)
		if !ok {
			t.Errorf("inspect 缺视图 %s", c.view)
			continue
		}
		ab, ok := spec.Artboard(c.iface, "light")
		if !ok {
			t.Errorf("设计缺画板 %s light", c.iface)
			continue
		}
		res := StaticCheck(ab, v.Root, nm, 0)
		t.Logf("[%s] 匹配=%d 布局差异=%d 配色差异=%d 缺失=%d 多余=%d 判定=%v",
			c.view, len(res.Matches), len(res.Layout), len(res.Color), len(res.Missing), len(res.Extra), res.Verdict())
		for _, l := range res.Layout {
			t.Logf("  布局 %s.%s 期望=%s 实际=%s Δ=%.1f", l.DesignID, l.Field, l.Expected, l.Actual, l.Delta)
		}
		for _, cd := range res.Color {
			if cd.Grade != GradePass {
				t.Logf("  配色 %s 期望=%s 实际=%s ΔE=%.2f %v", cd.DesignID, cd.Expected, cd.Actual, cd.DeltaE, cd.Grade)
			}
		}
	}
}
