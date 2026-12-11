// designspec.go 加载设计规格导出产物 design-spec.json
// （由 scripts/export-design-spec.mjs 从 docs/UI.op 生成）。
package uitest

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// DesignSpecSchemaVersion 是 design-spec.json 的 schema 版本。
const DesignSpecSchemaVersion = 1

// DesignFill 节点填充。
type DesignFill struct {
	Type  string  `json:"type"` // solid 等
	Color string  `json:"color"`
	Alpha float64 `json:"alpha"`
}

// DesignStroke 节点描边。
type DesignStroke struct {
	Color     string          `json:"color"`
	Alpha     float64         `json:"alpha"`
	Thickness DesignThickness `json:"thickness"`
}

// DesignThickness 描边宽度，兼容统一数值与 [上,右,下,左] 数组。
// Value 为标量（数组时取最大值），Sides 保留分边值。
type DesignThickness struct {
	Value float64
	Sides []float64
}

// UnmarshalJSON 兼容 number 与 []number。
func (t *DesignThickness) UnmarshalJSON(b []byte) error {
	var f float64
	if err := json.Unmarshal(b, &f); err == nil {
		t.Value = f
		return nil
	}
	var arr []float64
	if err := json.Unmarshal(b, &arr); err == nil {
		t.Sides = arr
		for _, v := range arr {
			if v > t.Value {
				t.Value = v
			}
		}
		return nil
	}
	return fmt.Errorf("thickness 既非数值也非数组: %s", b)
}

// DesignFont 文本字体。
type DesignFont struct {
	Family     string  `json:"family"`
	Size       float64 `json:"size"`
	Weight     int     `json:"weight"`
	LineHeight float64 `json:"lineHeight"`
	Align      string  `json:"align"`
}

// DesignAutoLayout 自动布局规则。Padding 为 [上,右,下,左]。
type DesignAutoLayout struct {
	Mode    string    `json:"mode"` // vertical / horizontal
	Gap     float64   `json:"gap"`
	Padding []float64 `json:"padding"`
	Justify string    `json:"justify"`
	Align   string    `json:"align"`
}

// DesignTextSegment 富文本分段（content 为数组时）。
type DesignTextSegment struct {
	Text       string `json:"text"`
	Fill       string `json:"fill,omitempty"`
	FontFamily string `json:"fontFamily,omitempty"`
	FontWeight int    `json:"fontWeight,omitempty"`
	Underline  bool   `json:"underline,omitempty"`
}

// DesignContent 文本内容，兼容纯字符串与富文本分段数组。
// Text 始终为拼接后的纯文本，供文本锚点匹配；Segments 保留分段配色。
type DesignContent struct {
	Text     string
	Segments []DesignTextSegment
}

// UnmarshalJSON 兼容 string 与 []segment 两种形态。
func (c *DesignContent) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		c.Text = s
		return nil
	}
	var segs []DesignTextSegment
	if err := json.Unmarshal(b, &segs); err == nil {
		c.Segments = segs
		var sb strings.Builder
		for _, seg := range segs {
			sb.WriteString(seg.Text)
		}
		c.Text = sb.String()
		return nil
	}
	return fmt.Errorf("content 既非字符串也非分段数组: %s", b)
}

// Plain 返回纯文本。
func (c DesignContent) Plain() string { return c.Text }

// DesignNode 设计节点。x/y 为画板相对坐标，relX/relY 为父相对坐标。
type DesignNode struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Type         string            `json:"type"` // frame / text / ...
	X            float64           `json:"x"`
	Y            float64           `json:"y"`
	RelX         float64           `json:"relX"`
	RelY         float64           `json:"relY"`
	Width        float64           `json:"width"`
	Height       float64           `json:"height"`
	Fill         *DesignFill       `json:"fill,omitempty"`
	Stroke       *DesignStroke     `json:"stroke,omitempty"`
	CornerRadius float64           `json:"cornerRadius,omitempty"`
	AutoLayout   *DesignAutoLayout `json:"autoLayout,omitempty"`
	Content      DesignContent     `json:"content,omitempty"`
	Font         *DesignFont       `json:"font,omitempty"`
	Children     []*DesignNode     `json:"children,omitempty"`
}

// DesignArtboard 一个画板（界面 × 主题）。
type DesignArtboard struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	PageID    string      `json:"pageId"`
	Page      string      `json:"page"`
	Interface string      `json:"interface"`
	Theme     string      `json:"theme"` // light / dark
	Width     float64     `json:"width"`
	Height    float64     `json:"height"`
	Root      *DesignNode `json:"root"`
}

// DesignSpec 设计规格根。
type DesignSpec struct {
	Version   int              `json:"version"`
	Source    string           `json:"source"`
	Artboards []DesignArtboard `json:"artboards"`
}

// LoadDesignSpec 读取 design-spec.json 并校验 schema 版本。
func LoadDesignSpec(path string) (*DesignSpec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取设计规格: %w", err)
	}
	var spec DesignSpec
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, fmt.Errorf("解析设计规格 JSON: %w", err)
	}
	if spec.Version != DesignSpecSchemaVersion {
		return nil, fmt.Errorf(
			"design-spec schema 版本不匹配: 文件为 v%d, 本工具支持 v%d；请重新运行 scripts/export-design-spec.mjs",
			spec.Version, DesignSpecSchemaVersion)
	}
	if len(spec.Artboards) == 0 {
		return nil, fmt.Errorf("设计规格不含任何画板")
	}
	return &spec, nil
}

// Artboard 按界面归属与主题查找画板。
func (s *DesignSpec) Artboard(iface, theme string) (*DesignArtboard, bool) {
	for i := range s.Artboards {
		a := &s.Artboards[i]
		if a.Interface == iface && a.Theme == theme {
			return a, true
		}
	}
	return nil, false
}

// Walk 深度优先遍历节点（含根），fn 返回 false 时跳过子树。
func (n *DesignNode) Walk(fn func(*DesignNode) bool) {
	if n == nil {
		return
	}
	if !fn(n) {
		return
	}
	for _, c := range n.Children {
		c.Walk(fn)
	}
}

// Find 按 id 查找节点。
func (n *DesignNode) Find(id string) *DesignNode {
	var found *DesignNode
	n.Walk(func(c *DesignNode) bool {
		if found == nil && c.ID == id {
			found = c
		}
		return found == nil
	})
	return found
}

// Rect 返回节点的画板相对包围盒。
func (n *DesignNode) Rect() (x, y, w, h float64) {
	return n.X, n.Y, n.Width, n.Height
}
