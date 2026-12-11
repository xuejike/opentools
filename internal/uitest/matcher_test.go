package uitest

import "testing"

// buildPair 构造一对结构相似的设计/模板树
func buildPair() (*DesignNode, *ResolvedNode) {
	design := &DesignNode{ID: "d0", Type: "frame", X: 0, Y: 0, Width: 100, Height: 100, Children: []*DesignNode{
		{ID: "d1", Type: "text", X: 0, Y: 0, Width: 100, Height: 20, Content: DesignContent{Text: "标题"}},
		{ID: "d2", Type: "frame", X: 0, Y: 20, Width: 100, Height: 80},
	}}
	tmpl := &InspectNode{Tag: "column", ID: "t0", Children: []*InspectNode{
		{Tag: "text", ID: "t1", Text: "标题"},
		{Tag: "column", ID: "t2", Props: map[string]string{"grow": "1"}},
	}}
	return design, ResolveTemplate(tmpl, 100, 100)
}

// TestMatchTextAnchor 文本锚点匹配
func TestMatchTextAnchor(t *testing.T) {
	d, tr := buildPair()
	res := MatchNodes(d, tr, NodeMap{})
	var found bool
	for _, m := range res.Matches {
		if m.Design.ID == "d1" && m.Template.Node.ID == "t1" && m.Method == MatchText {
			found = true
		}
	}
	if !found {
		t.Errorf("应通过文本锚点匹配 d1↔t1, 实际 %+v", res.Matches)
	}
}

// TestMatchExplicit 显式映射优先
func TestMatchExplicit(t *testing.T) {
	d, tr := buildPair()
	res := MatchNodes(d, tr, NodeMap{"d2": "t2"})
	var found bool
	for _, m := range res.Matches {
		if m.Design.ID == "d2" && m.Method == MatchExplicit {
			found = true
		}
	}
	if !found {
		t.Errorf("应通过显式映射匹配 d2, 实际 %+v", res.Matches)
	}
}

// TestMatchGeometry 几何兜底匹配容器
func TestMatchGeometry(t *testing.T) {
	d, tr := buildPair()
	res := MatchNodes(d, tr, NodeMap{})
	var geo int
	for _, m := range res.Matches {
		if m.Method == MatchGeometry {
			geo++
		}
	}
	if geo == 0 {
		t.Errorf("应有几何兜底匹配, 实际 %+v", res.Matches)
	}
}

// TestMatchMissingExtra 缺失/多余与 v-for 豁免
func TestMatchMissingExtra(t *testing.T) {
	design := &DesignNode{ID: "d0", Type: "frame", Width: 100, Height: 100, Children: []*DesignNode{
		{ID: "d1", Type: "text", Width: 100, Height: 20, Content: DesignContent{Text: "只有设计有"}},
	}}
	tmpl := &InspectNode{Tag: "column", Children: []*InspectNode{
		{Tag: "text", Text: "只有实现有"},
		{Tag: "row", VFor: "items", Children: []*InspectNode{{Tag: "text", Text: "动态项"}}},
	}}
	res := MatchNodes(design, ResolveTemplate(tmpl, 100, 100), NodeMap{})
	if len(res.Missing) != 1 || res.Missing[0].ID != "d1" {
		t.Errorf("应报 1 个缺失 d1, 实际 %+v", res.Missing)
	}
	// 多余应只含静态 text，v-for 子树豁免
	if len(res.Extra) != 1 || res.Extra[0].Node.Text != "只有实现有" {
		t.Errorf("多余应豁免 v-for, 实际 %+v", res.Extra)
	}
}
