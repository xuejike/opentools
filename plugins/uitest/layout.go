// layout.go 模板侧静态布局解析：把 inspect 树的声明式属性
// （padding/gap/align/width/height/grow/fill）解析为画板坐标系的包围盒，
// 语义与 scripts/export-design-spec.mjs 的 resolveSizes 保持一致，供静态布局比对与几何 IoU 匹配。
package uitest

import (
	"strconv"
	"strings"
)

// 布局方向
const (
	DirVertical   = "vertical"
	DirHorizontal = "horizontal"
)

// tagDirection 返回容器标签的布局方向；非容器返回空串。
func tagDirection(tag string) string {
	switch tag {
	case "column", "box", "scroll", "panel", "collapse":
		return DirVertical
	case "row", "tabs":
		return DirHorizontal
	default:
		return ""
	}
}

// sizeKind 尺寸声明类型
type sizeKind int

const (
	sizeAuto   sizeKind = iota // 未声明（由内容/父分配）
	sizeFixed                  // 数值像素
	sizePercent                // 百分比（相对父内容盒）
	sizeFill                   // fill / fill="parent" / grow>0（占满/分配剩余）
)

// sizeDecl 解析后的尺寸声明
type sizeDecl struct {
	Kind  sizeKind
	Value float64 // fixed 像素 / percent 0~1 / fill 权重(grow)
}

// parseSize 解析 width/height/fill/grow 声明。
func parseSize(props map[string]string, axis string) sizeDecl {
	if v, ok := props[axis]; ok {
		v = strings.TrimSpace(v)
		if strings.HasSuffix(v, "%") {
			if f, err := strconv.ParseFloat(strings.TrimSuffix(v, "%"), 64); err == nil {
				return sizeDecl{Kind: sizePercent, Value: f / 100}
			}
		}
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return sizeDecl{Kind: sizeFixed, Value: f}
		}
		if v == "parent" || v == "fill" || v == "true" {
			return sizeDecl{Kind: sizeFill, Value: 1}
		}
	}
	// fill 无值属性 / fill="parent"
	if v, ok := props["fill"]; ok && (v == "true" || v == "parent" || v == "") {
		return sizeDecl{Kind: sizeFill, Value: 1}
	}
	// grow 权重
	if v, ok := props["grow"]; ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
			return sizeDecl{Kind: sizeFill, Value: f}
		}
	}
	return sizeDecl{Kind: sizeAuto}
}

// parsePadding 解析 "8" / "8 12" / "8 12 8 12" 为 [上,右,下,左]。
func parsePadding(s string) [4]float64 {
	fields := strings.Fields(s)
	nums := make([]float64, 0, 4)
	for _, f := range fields {
		if v, err := strconv.ParseFloat(f, 64); err == nil {
			nums = append(nums, v)
		}
	}
	switch len(nums) {
	case 1:
		return [4]float64{nums[0], nums[0], nums[0], nums[0]}
	case 2:
		return [4]float64{nums[0], nums[1], nums[0], nums[1]}
	case 3:
		return [4]float64{nums[0], nums[1], nums[2], nums[1]}
	case 4:
		return [4]float64{nums[0], nums[1], nums[2], nums[3]}
	default:
		return [4]float64{}
	}
}

// parseFloat 解析数值属性，缺省 def。
func parseFloat(props map[string]string, key string, def float64) float64 {
	if v, ok := props[key]; ok {
		if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			return f
		}
	}
	return def
}

// ResolvedNode 模板节点的解析结果（画板坐标系）。
type ResolvedNode struct {
	Node     *InspectNode
	X, Y     float64
	W, H     float64
	Children []*ResolvedNode
}

// Rect 返回包围盒。
func (r *ResolvedNode) Rect() (x, y, w, h float64) { return r.X, r.Y, r.W, r.H }

// ResolveTemplate 自顶向下解析模板树为包围盒。rootW/rootH 为画板尺寸。
func ResolveTemplate(root *InspectNode, rootW, rootH float64) *ResolvedNode {
	if root == nil {
		return nil
	}
	r := &ResolvedNode{Node: root, X: 0, Y: 0, W: rootW, H: rootH}
	resolveChildren(r)
	return r
}

// intrinsic 叶子节点的固有尺寸估计（无声明尺寸时）。
func intrinsic(n *InspectNode) (w, h float64) {
	switch n.Tag {
	case "text":
		size := parseFloat(n.Props, "font-size", 14)
		// 粗略估计：宽度按字符数×字号×0.6，高度按字号×1.2
		w = float64(len([]rune(n.Text))) * size * 0.6
		h = size * 1.2
	case "icon":
		s := parseFloat(n.Props, "size", 16)
		w, h = s, s
	case "divider":
		if _, ok := n.Props["vertical"]; ok {
			w, h = 1, 0
		} else {
			w, h = 0, 1
		}
	case "spacer":
		w, h = 0, 0
	default:
		w, h = 0, 0
	}
	return
}

// resolveChildren 计算 r 的子节点包围盒（flex 主轴分配 + 交叉轴对齐）。
func resolveChildren(r *ResolvedNode) {
	dir := tagDirection(r.Node.Tag)
	if dir == "" || len(r.Node.Children) == 0 {
		return
	}
	pad := parsePadding(r.Node.Props["padding"])
	gap := parseFloat(r.Node.Props, "gap", 0)
	contentW := r.W - pad[1] - pad[3]
	contentH := r.H - pad[0] - pad[2]

	// 先解析每个子的声明尺寸与固有尺寸
	type childInfo struct {
		node *InspectNode
		w, h sizeDecl
		iw, ih float64
	}
	infos := make([]childInfo, 0, len(r.Node.Children))
	for _, c := range r.Node.Children {
		iw, ih := intrinsic(c)
		infos = append(infos, childInfo{node: c, w: parseSize(c.Props, "width"), h: parseSize(c.Props, "height"), iw: iw, ih: ih})
	}

	// 主轴尺寸分配
	mainIsW := dir == DirHorizontal
	contentMain := contentH
	if mainIsW {
		contentMain = contentW
	}

	// 计算主轴固定总量与 fill 权重和
	fixedMain, fillWeight := 0.0, 0.0
	for _, in := range infos {
		d := in.h
		if mainIsW {
			d = in.w
		}
		switch d.Kind {
		case sizeFixed:
			fixedMain += d.Value
		case sizePercent:
			fixedMain += d.Value * contentMain
		case sizeFill:
			fillWeight += d.Value
		default:
			if mainIsW {
				fixedMain += in.iw
			} else {
				fixedMain += in.ih
			}
		}
	}
	n := len(infos)
	gapTotal := gap * float64(maxInt(n-1, 0))
	availFill := contentMain - fixedMain - gapTotal
	if availFill < 0 {
		availFill = 0
	}

	// 逐子定尺寸并摆放
	mainPos := 0.0
	for _, in := range infos {
		w, h := in.iw, in.ih
		// width
		switch in.w.Kind {
		case sizeFixed:
			w = in.w.Value
		case sizePercent:
			w = in.w.Value * contentW
		case sizeFill:
			if mainIsW {
				w = availFill * in.w.Value / maxF(fillWeight, 1)
			} else {
				w = contentW
			}
		}
		// height
		switch in.h.Kind {
		case sizeFixed:
			h = in.h.Value
		case sizePercent:
			h = in.h.Value * contentH
		case sizeFill:
			if !mainIsW {
				h = availFill * in.h.Value / maxF(fillWeight, 1)
			} else {
				h = contentH
			}
		}
		// auto 交叉轴：容器默认占满（stretch 语义），叶子按 align
		align := r.Node.Props["align"]
		isContainer := tagDirection(in.node.Tag) != ""
		if mainIsW {
			if in.h.Kind == sizeAuto && (isContainer || align == "stretch") {
				h = contentH
			}
		} else {
			if in.w.Kind == sizeAuto && (isContainer || align == "stretch") {
				w = contentW
			}
		}

		var x, y float64
		if mainIsW {
			x = pad[3] + mainPos
			y = pad[0] + crossOffset(align, contentH, h)
			mainPos += w + gap
		} else {
			x = pad[3] + crossOffset(align, contentW, w)
			y = pad[0] + mainPos
			mainPos += h + gap
		}
		child := &ResolvedNode{Node: in.node, X: r.X + x, Y: r.Y + y, W: w, H: h}
		r.Children = append(r.Children, child)
		resolveChildren(child)
	}
}

// crossOffset 交叉轴对齐偏移。
func crossOffset(align string, content, size float64) float64 {
	switch align {
	case "center":
		return (content - size) / 2
	case "end":
		return content - size
	default: // start / stretch
		return 0
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func maxF(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// IoU 两个包围盒的交并比。
func IoU(ax, ay, aw, ah, bx, by, bw, bh float64) float64 {
	x1 := maxF(ax, bx)
	y1 := maxF(ay, by)
	x2 := minF(ax+aw, bx+bw)
	y2 := minF(ay+ah, by+bh)
	if x2 <= x1 || y2 <= y1 {
		return 0
	}
	inter := (x2 - x1) * (y2 - y1)
	union := aw*ah + bw*bh - inter
	if union <= 0 {
		return 0
	}
	return inter / union
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
