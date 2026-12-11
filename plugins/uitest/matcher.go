// matcher.go 节点匹配：显式映射表 > 文本内容锚点 > 类型+几何 IoU 贪心兜底。
// 未匹配的设计节点报"缺失"，未匹配的实现节点报"多余"（v-for 动态列表项豁免）。
package uitest

import (
	"encoding/json"
	"os"
	"sort"
)

// NodeMap 显式映射：设计节点 id/名称 → 模板组件 id。
type NodeMap map[string]string

// LoadNodeMap 读取可选的映射文件；不存在时返回空映射（不报错）。
func LoadNodeMap(path string) (NodeMap, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return NodeMap{}, nil
	}
	if err != nil {
		return nil, err
	}
	var m NodeMap
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// MatchMethod 匹配方式
type MatchMethod string

const (
	MatchExplicit MatchMethod = "explicit" // 显式映射表
	MatchText     MatchMethod = "text"     // 文本内容锚点
	MatchGeometry MatchMethod = "geometry" // 类型+几何 IoU
)

// NodeMatch 一对匹配的设计/实现节点。
type NodeMatch struct {
	Design   *DesignNode
	Template *ResolvedNode
	Method   MatchMethod
	IoU      float64
}

// MatchResult 匹配结果。
type MatchResult struct {
	Matches []NodeMatch
	Missing []*DesignNode   // 设计有、实现无
	Extra   []*ResolvedNode // 实现有、设计无（已豁免动态项）
}

// designCompatible 判断设计类型与模板标签是否同类（供几何兜底）。
func designCompatible(d *DesignNode, t *InspectNode) bool {
	if d.Type == "text" {
		return t.Tag == "text"
	}
	// frame/容器 ↔ 模板容器标签
	return tagDirection(t.Tag) != "" || t.Tag == "box"
}

// MatchNodes 执行三级匹配。
func MatchNodes(design *DesignNode, tmpl *ResolvedNode, nm NodeMap) *MatchResult {
	res := &MatchResult{}
	if design == nil || tmpl == nil {
		return res
	}

	var dnodes []*DesignNode
	design.Walk(func(n *DesignNode) bool { dnodes = append(dnodes, n); return true })
	var tnodes []*ResolvedNode
	var walkT func(*ResolvedNode)
	walkT = func(r *ResolvedNode) {
		// v-for 动态列表子树整体豁免（不参与匹配与多余报告）
		if r.Node.VFor != "" {
			return
		}
		tnodes = append(tnodes, r)
		for _, c := range r.Children {
			walkT(c)
		}
	}
	walkT(tmpl)

	usedD := make(map[*DesignNode]bool)
	usedT := make(map[*ResolvedNode]bool)

	// 1. 显式映射表
	tByID := make(map[string]*ResolvedNode)
	for _, t := range tnodes {
		if t.Node.ID != "" {
			tByID[t.Node.ID] = t
		}
	}
	for _, d := range dnodes {
		key := d.ID
		tid, ok := nm[key]
		if !ok {
			tid, ok = nm[d.Name]
		}
		if !ok {
			continue
		}
		if t, found := tByID[tid]; found && !usedT[t] {
			res.Matches = append(res.Matches, NodeMatch{Design: d, Template: t, Method: MatchExplicit, IoU: 1})
			usedD[d] = true
			usedT[t] = true
		}
	}

	// 2. 文本内容锚点
	for _, d := range dnodes {
		if usedD[d] || d.Type != "text" || d.Content.Plain() == "" {
			continue
		}
		for _, t := range tnodes {
			if usedT[t] || t.Node.Tag != "text" {
				continue
			}
			if t.Node.Text == d.Content.Plain() {
				res.Matches = append(res.Matches, NodeMatch{Design: d, Template: t, Method: MatchText, IoU: 1})
				usedD[d] = true
				usedT[t] = true
				break
			}
		}
	}

	// 3. 类型+几何 IoU 贪心兜底
	type cand struct {
		d *DesignNode
		t *ResolvedNode
		v float64
	}
	var cands []cand
	for _, d := range dnodes {
		if usedD[d] || d.Type == "text" {
			continue // 文本只走内容锚点，不同内容即不同节点
		}
		dx, dy, dw, dh := d.Rect()
		for _, t := range tnodes {
			if usedT[t] || !designCompatible(d, t.Node) {
				continue
			}
			tx, ty, tw, th := t.Rect()
			v := IoU(dx, dy, dw, dh, tx, ty, tw, th)
			if v > 0.3 {
				cands = append(cands, cand{d, t, v})
			}
		}
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].v > cands[j].v })
	for _, c := range cands {
		if usedD[c.d] || usedT[c.t] {
			continue
		}
		res.Matches = append(res.Matches, NodeMatch{Design: c.d, Template: c.t, Method: MatchGeometry, IoU: c.v})
		usedD[c.d] = true
		usedT[c.t] = true
	}

	// 缺失 / 多余
	for _, d := range dnodes {
		if !usedD[d] {
			res.Missing = append(res.Missing, d)
		}
	}
	for _, t := range tnodes {
		if usedT[t] || isDynamic(t.Node) {
			continue
		}
		res.Extra = append(res.Extra, t)
	}
	return res
}

// isDynamic 判断节点是否处于 v-for 动态列表（豁免多余报告）。
func isDynamic(n *InspectNode) bool {
	return n.VFor != ""
}
