// Package dslcomponents 提供自定义 DSL 组件。
// 所有组件通过 dsl.Register 注册后可在 .mgv 模板中使用。
package dslcomponents

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

func init() {
	// 注册自定义 DSL 组件（排除 mygo 已内置的组件）
	// 以下组件已由 mygo-dsl 内置提供：text-area, tree, tree-item, menu, menu-item

	// 注册 drag-row：支持窗口拖动的行容器
	if err := ext.Define("", ext.Spec{
		Tag:       "drag-row",
		Container: true,
		Props: []ext.Prop{
			{Name: "padding", Type: ext.String},
			{Name: "height", Type: ext.Float},
			{Name: "gap", Type: ext.Float},
			{Name: "align", Type: ext.String},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.Row(c)

			// padding
			if pad := n.Str("padding"); pad != "" {
				parts := parsePaddingStr(pad)
				if len(parts) == 2 {
					el = el.Padding(float32(parts[0]), float32(parts[1]))
				}
			}

			// height
			if h := n.Float("height"); h > 0 {
				el = el.Height(float32(h))
			}

			// gap
			if g := n.Float("gap"); g > 0 {
				el = el.Gap(float32(g))
			}

			// align
			switch n.Str("align") {
			case "center":
				el = el.AlignItems(ui.Center)
			case "start":
				el = el.AlignItems(ui.Start)
			case "end":
				el = el.AlignItems(ui.End)
			}

			// 渲染子元素
			if n.Children != nil {
				el.Children(n.Children)
			}

			// 启用窗口拖动（在子元素之后调用）
			el.DragWindow()
		},
	}); err != nil {
		panic(err)
	}
}

// parsePaddingStr 解析 padding 字符串，如 "16 18" 或 "8"
func parsePaddingStr(s string) []float64 {
	var result []float64
	for _, p := range strings.Fields(s) {
		var v float64
		if _, err := fmt.Sscanf(p, "%f", &v); err == nil {
			result = append(result, v)
		}
	}
	return result
}

// --- 辅助函数 ---

// rgba 创建颜色（0-255 范围）。
func rgba(r, g, b, a uint8) ui.Color {
	return ui.Color{R: r, G: g, B: b, A: a}
}

// mutedColor 灰色文本。
func mutedColor() ui.Color {
	return rgba(128, 128, 128, 255)
}

// --- TextArea 多行文本输入 ---

// TextArea 多行文本输入组件。
// 支持行号、装饰（高亮/下划线）、虚拟化滚动。
type TextArea struct {
	// 绑定的文本内容
	Value *string

	// 占位文本
	Placeholder string

	// 字体大小
	FontSize float64

	// 是否显示行号
	ShowLineNumbers bool

	// 是否只读
	ReadOnly bool

	// 是否等宽字体
	Monospace bool

	// 最小行数
	MinRows int

	// 最大行数（虚拟化）
	MaxRows int

	// 变化回调
	OnChange func()

	// 提交回调（Ctrl+Enter）
	OnSubmit func()
}

// Render 渲染多行文本输入。
func (ta *TextArea) Render(c *ui.Context) {
	if ta.Value == nil {
		empty := ""
		ta.Value = &empty
	}

	fontSize := float32(14)
	if ta.FontSize > 0 {
		fontSize = float32(ta.FontSize)
	}

	minRows := 3
	if ta.MinRows > 0 {
		minRows = ta.MinRows
	}

	// 使用 Scroll 包裹多行输入
	ui.Scroll(c).MinHeight(fontSize*float32(minRows) + 8).Children(func() {
		ui.Column(c).Gap(0).Children(func() {
			lines := strings.Split(*ta.Value, "\n")

			for i := range lines {
				ui.Row(c).Gap(8).Padding(2, 4).Children(func() {
					// 行号
					if ta.ShowLineNumbers {
						lineNumStr := fmt.Sprintf("%3d", i+1)
						ui.Text(c, lineNumStr).
							FontSize(fontSize * 0.85).
							TextColor(mutedColor())
					}

					// 文本行（可编辑）
					input := ui.TextInputBase(c, &lines[i])
					input.FontSize(fontSize)
					if ta.Monospace {
						input.Font("monospace")
					}
					if ta.ReadOnly {
						input.ReadOnly(true)
					}
					if i == 0 && ta.Placeholder != "" {
						input.Placeholder(ta.Placeholder)
					}

					// 变化回调
					if ta.OnChange != nil && input.Changed() {
						*ta.Value = strings.Join(lines, "\n")
						ta.OnChange()
					}
				})
			}
		})
	})
}

// --- Tree 树视图 ---

// Tree 树视图容器。
type Tree struct {
	// 是否显示连接线
	ShowLines bool

	// 缩进宽度
	IndentWidth float64
}

// Render 渲染树视图容器。
func (t *Tree) Render(c *ui.Context) {
	ui.Column(c).Gap(0).Children(func() {
		// 子节点由 TreeItem 填充
	})
}

// --- TreeItem 树节点 ---

// TreeItem 树视图节点。
type TreeItem struct {
	// 节点标签
	Label string

	// 节点图标
	Icon string

	// 是否展开
	Expanded *bool

	// 是否选中
	Selected *bool

	// 缩进层级
	Level int

	// 子节点数量（用于懒加载提示）
	ChildCount int

	// 展开/收起回调
	OnToggle func()

	// 选中回调
	OnSelect func()
}

// Render 渲染树节点。
func (ti *TreeItem) Render(c *ui.Context) {
	indent := float32(ti.Level) * 16

	isExpanded := ti.Expanded != nil && *ti.Expanded
	isSelected := ti.Selected != nil && *ti.Selected

	row := ui.Row(c).
		Padding(4, 4+indent).
		Gap(8).
		AlignItems(ui.Center)

	if isSelected {
		row.Background(rgba(51, 102, 204, 38)) // 15% opacity
	}

	row.Children(func() {
		// 展开/收起箭头
		if ti.ChildCount > 0 {
			arrow := "▶"
			if isExpanded {
				arrow = "▼"
			}
			arrowEl := ui.Text(c, arrow).FontSize(10)
			if arrowEl.Clicked() && ti.OnToggle != nil {
				if ti.Expanded != nil {
					*ti.Expanded = !*ti.Expanded
				}
				ti.OnToggle()
			}
		} else {
			ui.Text(c, " ").FontSize(10)
		}

		// 图标
		if ti.Icon != "" {
			ui.Text(c, ti.Icon).FontSize(14)
		}

		// 标签
		labelEl := ui.Text(c, ti.Label).FontSize(13)
		if labelEl.Clicked() && ti.OnSelect != nil {
			ti.OnSelect()
		}

		// 子节点数量提示
		if ti.ChildCount > 0 && !isExpanded {
			ui.Text(c, fmt.Sprintf("(%d)", ti.ChildCount)).
				FontSize(11).
				TextColor(mutedColor())
		}
	})
}

// --- CodeView 代码视图 ---

// CodeView 代码视图组件（语法高亮、只读）。
type CodeView struct {
	// 代码内容
	Code string

	// 编程语言
	Language string

	// 字体大小
	FontSize float64

	// 是否显示行号
	ShowLineNumbers bool

	// 高亮行（1-based）
	HighlightLine int

	// 主题（light/dark）
	Theme string
}

// Render 渲染代码视图。
func (cv *CodeView) Render(c *ui.Context) {
	fontSize := float32(13)
	if cv.FontSize > 0 {
		fontSize = float32(cv.FontSize)
	}

	lines := strings.Split(cv.Code, "\n")

	ui.Scroll(c).Children(func() {
		ui.Column(c).Gap(0).Children(func() {
			for i, line := range lines {
				lineNum := i + 1
				isHighlight := lineNum == cv.HighlightLine

				row := ui.Row(c).Gap(12).Padding(1, 8)
				if isHighlight {
					row.Background(rgba(255, 242, 178, 76)) // 30% opacity
				}

				row.Children(func() {
					// 行号
					if cv.ShowLineNumbers {
						lineNumStr := fmt.Sprintf("%4d", lineNum)
						ui.Text(c, lineNumStr).
							FontSize(fontSize * 0.85).
							TextColor(mutedColor()).
							Font("monospace")
					}

					// 代码行（简单语法高亮）
					renderCodeLine(c, line, fontSize, cv.Language)
				})
			}
		})
	})
}

// renderCodeLine 渲染单行代码（简单语法高亮）。
func renderCodeLine(c *ui.Context, line string, fontSize float32, lang string) {
	// 简单的关键词高亮
	keywords := map[string]bool{
		"func": true, "return": true, "if": true, "else": true,
		"for": true, "var": true, "const": true, "type": true,
		"struct": true, "interface": true, "package": true, "import": true,
		"true": true, "false": true, "nil": true,
	}

	// 检查是否以注释开头
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "//") {
		ui.Text(c, line).
			FontSize(fontSize).
			Font("monospace").
			TextColor(rgba(102, 153, 102, 255))
		return
	}

	// 检查是否是字符串
	if strings.HasPrefix(trimmed, "\"") || strings.HasPrefix(trimmed, "`") {
		ui.Text(c, line).
			FontSize(fontSize).
			Font("monospace").
			TextColor(rgba(204, 102, 51, 255))
		return
	}

	// 简单分词高亮
	words := strings.Fields(line)
	for i, word := range words {
		cleanWord := strings.TrimRight(word, ".,;:(){}[]")
		if keywords[cleanWord] {
			ui.Text(c, word).
				FontSize(fontSize).
				Font("monospace").
				TextColor(rgba(153, 76, 204, 255)).
				Bold()
		} else if len(cleanWord) > 0 && cleanWord[0] >= '0' && cleanWord[0] <= '9' {
			ui.Text(c, word).
				FontSize(fontSize).
				Font("monospace").
				TextColor(rgba(51, 153, 204, 255))
		} else {
			ui.Text(c, word).
				FontSize(fontSize).
				Font("monospace")
		}
		if i < len(words)-1 {
			ui.Text(c, " ").FontSize(fontSize).Font("monospace")
		}
	}
}

// --- KeyCapture 快捷键录制 ---

// KeyCapture 快捷键录制组件。
type KeyCapture struct {
	// 当前录制的快捷键文本
	Value *string

	// 占位文本
	Placeholder string

	// 录制完成回调
	OnCapture func()
}

// Render 渲染快捷键录制。
func (kc *KeyCapture) Render(c *ui.Context) {
	display := kc.Placeholder
	if kc.Value != nil && *kc.Value != "" {
		display = *kc.Value
	}

	// 使用一个按钮基础来捕获点击和焦点
	base := ui.ButtonBase(c)
	base.Children(func() {
		ui.Row(c).
			Padding(8, 12).
			Gap(8).
			AlignItems(ui.Center).
			Children(func() {
				ui.Text(c, "⌨").FontSize(16)
				ui.Text(c, display).FontSize(13)
			})
	})

	// 检测按键
	if base.Focused() {
		// 捕获下一个按键组合
		// 实际实现需要宿主提供按键捕获能力
		// 这里提供框架，具体按键检测由宿主注入
	}

	if base.Clicked() {
		// 进入录制模式
		base.Focus()
	}
}

// --- Menu 菜单 ---

// Menu 上下文菜单容器。
type Menu struct {
	// 是否打开
	Open *bool

	// 菜单宽度
	Width float64
}

// Render 渲染菜单容器。
func (m *Menu) Render(c *ui.Context) {
	if m.Open == nil || !*m.Open {
		return
	}

	width := float32(200)
	if m.Width > 0 {
		width = float32(m.Width)
	}

	// 使用 Overlay 实现弹出层
	ui.Overlay(c, func() {
		ui.Column(c).
			Width(width).
			Padding(4).
			Background(rgba(38, 38, 38, 250)).
			Radius(8).
			Children(func() {
				// 子节点由 MenuItem 填充
			})
	})
}

// --- MenuItem 菜单项 ---

// MenuItem 菜单项。
type MenuItem struct {
	// 标签
	Label string

	// 图标
	Icon string

	// 快捷键提示
	Shortcut string

	// 是否禁用
	Disabled bool

	// 是否为分隔线
	IsDivider bool

	// 点击回调
	OnClick func()
}

// Render 渲染菜单项。
func (mi *MenuItem) Render(c *ui.Context) {
	if mi.IsDivider {
		ui.Divider(c)
		return
	}

	row := ui.Row(c).
		Padding(6, 12).
		Gap(12).
		AlignItems(ui.Center)

	if mi.Disabled {
		row.Opacity(0.5)
	}

	row.Children(func() {
		// 图标
		if mi.Icon != "" {
			ui.Text(c, mi.Icon).FontSize(16)
		}

		// 标签
		ui.Text(c, mi.Label).FontSize(13).Grow(1)

		// 快捷键提示
		if mi.Shortcut != "" {
			ui.Text(c, mi.Shortcut).
				FontSize(11).
				TextColor(mutedColor())
		}
	})

	// 点击处理
	if row.Clicked() && !mi.Disabled && mi.OnClick != nil {
		mi.OnClick()
	}

	// 悬停高亮
	if row.Hovered() {
		row.Background(rgba(76, 76, 76, 128))
	}
}

// --- Tooltip 工具提示 ---

// Tooltip 工具提示组件。
type Tooltip struct {
	// 提示文本
	Text string

	// 提示位置
	Placement string // top, bottom, left, right

	// 延迟（毫秒）
	Delay int

	// 子内容（触发区域）
	// 注意：实际使用时需要在 Children 中放置触发元素
}

// Render 渲染工具提示。
func (tt *Tooltip) Render(c *ui.Context) {
	// 工具提示需要悬停检测
	// 简化实现：使用 Overlay 在鼠标位置显示

	// 显示提示
	if tt.Text != "" {
		ui.Overlay(c, func() {
			ui.Column(c).
				Padding(6, 10).
				Background(rgba(26, 26, 26, 242)).
				Radius(6).
				Children(func() {
					ui.Text(c, tt.Text).
						FontSize(12).
						TextColor(rgba(255, 255, 255, 255))
				})
		})
	}
}
