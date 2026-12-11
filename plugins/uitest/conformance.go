// conformance.go 静态一致性比对：对匹配的设计/实现节点输出布局与配色差异清单。
// 布局 ±tol（默认 2px）容差；配色用 ΔE2000 分级。结果供 6.x 报告序列化复用。
package uitest

import (
	"fmt"
	"strings"
)

// DefaultLayoutTolerance 布局容差（像素）。
const DefaultLayoutTolerance = 2.0

// LayoutDiff 单条布局差异。
type LayoutDiff struct {
	DesignID   string  `json:"designId"`
	TemplateID string  `json:"templateId"`
	Field      string  `json:"field"` // x/y/width/height/gap/padding/align/mode
	Expected   string  `json:"expected"`
	Actual     string  `json:"actual"`
	Delta      float64 `json:"delta"`
	Pass       bool    `json:"pass"`
}

// ColorDiff 单条配色差异。
type ColorDiff struct {
	DesignID   string     `json:"designId"`
	TemplateID string     `json:"templateId"`
	Expected   string     `json:"expected"`
	Actual     string     `json:"actual"`
	DeltaE     float64    `json:"deltaE"`
	Grade      ColorGrade `json:"grade"`
}

// StaticResult 静态验证结果。
type StaticResult struct {
	Layout  []LayoutDiff    `json:"layout"`
	Color   []ColorDiff     `json:"color"`
	Missing []*DesignNode   `json:"missing"`
	Extra   []*ResolvedNode `json:"extra"`
	Matches []NodeMatch     `json:"-"`
}

// StaticCheck 对单个画板与模板视图做静态比对。tol<=0 时用默认容差。
func StaticCheck(ab *DesignArtboard, tmpl *InspectNode, nm NodeMap, tol float64) *StaticResult {
	if tol <= 0 {
		tol = DefaultLayoutTolerance
	}
	res := &StaticResult{}
	if ab == nil || ab.Root == nil || tmpl == nil {
		return res
	}
	resolved := ResolveTemplate(tmpl, ab.Width, ab.Height)
	mr := MatchNodes(ab.Root, resolved, nm)
	res.Matches = mr.Matches
	res.Missing = mr.Missing
	res.Extra = mr.Extra

	for _, m := range mr.Matches {
		res.Layout = append(res.Layout, compareLayout(m.Design, m.Template, tol)...)
		if cd, ok := compareColor(m.Design, m.Template, ab.Theme); ok {
			res.Color = append(res.Color, cd)
		}
	}
	return res
}

// compareLayout 比对几何与自动布局声明。
func compareLayout(d *DesignNode, t *ResolvedNode, tol float64) []LayoutDiff {
	var out []LayoutDiff
	add := func(field string, exp, act float64) {
		delta := act - exp
		pass := delta <= tol && delta >= -tol
		if !pass {
			out = append(out, LayoutDiff{
				DesignID: d.ID, TemplateID: t.Node.ID, Field: field,
				Expected: fmt.Sprintf("%.1f", exp), Actual: fmt.Sprintf("%.1f", act),
				Delta: delta, Pass: pass,
			})
		}
	}
	add("x", d.X, t.X)
	add("y", d.Y, t.Y)
	add("width", d.Width, t.W)
	add("height", d.Height, t.H)

	// 自动布局声明（仅容器）
	if d.AutoLayout != nil && tagDirection(t.Node.Tag) != "" {
		al := d.AutoLayout
		if mode := tagDirection(t.Node.Tag); al.Mode != "" && al.Mode != "none" && mode != al.Mode {
			out = append(out, LayoutDiff{DesignID: d.ID, TemplateID: t.Node.ID, Field: "mode", Expected: al.Mode, Actual: mode, Pass: false})
		}
		add("gap", al.Gap, parseFloat(t.Node.Props, "gap", 0))
		tp := parsePadding(t.Node.Props["padding"])
		for i, side := range []string{"top", "right", "bottom", "left"} {
			if i < len(al.Padding) {
				add("padding."+side, al.Padding[i], tp[i])
			}
		}
		if na, nb := normAlign(al.Align), normAlign(t.Node.Props["align"]); na != nb {
			out = append(out, LayoutDiff{DesignID: d.ID, TemplateID: t.Node.ID, Field: "align", Expected: na, Actual: nb, Pass: false})
		}
	}
	return out
}

// normAlign 归一化对齐值（空/start 视为 start）。
func normAlign(s string) string {
	switch s {
	case "", "start", "stretch":
		return "start"
	default:
		return s
	}
}

// compareColor 比对设计 fill 与模板实际颜色。
func compareColor(d *DesignNode, t *ResolvedNode, theme string) (ColorDiff, bool) {
	if d.Fill == nil || d.Fill.Color == "" {
		return ColorDiff{}, false
	}
	hex, _, ok := TemplateColor(t.Node, theme)
	if !ok {
		return ColorDiff{}, false
	}
	exp, err1 := ParseHexColor(d.Fill.Color)
	act, err2 := ParseHexColor(hex)
	if err1 != nil || err2 != nil {
		return ColorDiff{}, false
	}
	de := DeltaE2000(exp, act)
	return ColorDiff{
		DesignID: d.ID, TemplateID: t.Node.ID,
		Expected: strings.ToLower(d.Fill.Color), Actual: hex,
		DeltaE: de, Grade: GradeDeltaE(de),
	}, true
}

// Verdict 聚合整体判定：有失败级配色或超容差布局或缺失 → 失败；仅警告 → 警告；否则通过。
func (r *StaticResult) Verdict() ColorGrade {
	grade := GradePass
	for _, c := range r.Color {
		if c.Grade > grade {
			grade = c.Grade
		}
	}
	for _, l := range r.Layout {
		if !l.Pass && grade < GradeFail {
			grade = GradeFail
		}
	}
	if len(r.Missing) > 0 && grade < GradeFail {
		grade = GradeFail
	}
	return grade
}
