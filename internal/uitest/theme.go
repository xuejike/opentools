// theme.go 静态配色求值：把模板的 `theme.xxx` 引用与静态 hex 解析为实际颜色，
// 对接 mygo 内置 Light/Dark 主题，供与设计 fill 做 ΔE 比对。
package uitest

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// themeColor 按主题名返回内置主题。
func themeColor(theme string) *ui.Theme {
	if theme == "dark" {
		return ui.DarkTheme()
	}
	return ui.LightTheme()
}

// themeMember 把 theme.xxx 成员名映射到主题颜色字段。
func themeMember(t *ui.Theme, name string) (ui.Color, bool) {
	switch name {
	case "background":
		return t.Background, true
	case "surface":
		return t.Surface, true
	case "surfaceHover":
		return t.SurfaceHover, true
	case "surfacePressed":
		return t.SurfacePressed, true
	case "border":
		return t.Border, true
	case "text":
		return t.Text, true
	case "textMuted":
		return t.TextMuted, true
	case "accent":
		return t.Accent, true
	case "accentHover":
		return t.AccentHover, true
	case "accentPressed":
		return t.AccentPressed, true
	case "accentText":
		return t.AccentText, true
	case "danger":
		return t.Danger, true
	case "warning":
		return t.Warning, true
	case "success":
		return t.Success, true
	default:
		return ui.Color{}, false
	}
}

// hexOf 把 ui.Color 转为 #rrggbb。
func hexOf(c ui.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// EvalColorExpr 求值颜色表达式：静态 "#hex" 或 "theme.xxx"。
// 返回归一化 #rrggbb 与是否可求值（函数调用等动态表达式不可静态求值）。
func EvalColorExpr(expr, theme string) (string, bool) {
	s := strings.TrimSpace(expr)
	if strings.HasPrefix(s, "#") {
		if c, err := ParseHexColor(s); err == nil {
			return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B), true
		}
		return "", false
	}
	if strings.HasPrefix(s, "theme.") {
		member := strings.TrimPrefix(s, "theme.")
		// 去掉 .alpha(...) 等链式调用，仅取基础成员
		if i := strings.IndexAny(member, ".("); i >= 0 {
			member = member[:i]
		}
		if c, ok := themeMember(themeColor(theme), member); ok {
			return hexOf(c), true
		}
	}
	return "", false
}

// TemplateColor 提取节点的实际颜色（hex）。
// 文本节点取 color，容器取 background；静态属性优先，其次 :动态 表达式。
// 返回 hex、来源描述、是否可求值。
func TemplateColor(n *InspectNode, theme string) (string, string, bool) {
	var keys []string
	if n.Tag == "text" {
		keys = []string{"color"}
	} else {
		keys = []string{"background"}
	}
	for _, k := range keys {
		if v, ok := n.Props[k]; ok {
			if hex, ok2 := EvalColorExpr(v, theme); ok2 {
				return hex, k, true
			}
		}
		if v, ok := n.DynamicProps[k]; ok {
			if hex, ok2 := EvalColorExpr(v, theme); ok2 {
				return hex, ":" + k, true
			}
		}
	}
	return "", "", false
}
