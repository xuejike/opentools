// Package pluginui 提供插件 UI 原语实现。
package pluginui

import (
	"fmt"
	"strings"
)

// RichText 富文本原语。
type RichText struct {
	// 内容
	Content string
	
	// 样式
	Bold      bool
	Italic    bool
	Underline bool
	Color     string
	FontSize  int
	
	// 链接
	Link string
	
	// 点击事件
	OnClick func()
}

// Render 渲染富文本。
func (rt *RichText) Render() string {
	var sb strings.Builder
	
	// 开始标签
	sb.WriteString("<rich-text")
	
	if rt.Bold {
		sb.WriteString(" bold")
	}
	if rt.Italic {
		sb.WriteString(" italic")
	}
	if rt.Underline {
		sb.WriteString(" underline")
	}
	if rt.Color != "" {
		sb.WriteString(fmt.Sprintf(` color="%s"`, rt.Color))
	}
	if rt.FontSize > 0 {
		sb.WriteString(fmt.Sprintf(` font-size="%d"`, rt.FontSize))
	}
	if rt.Link != "" {
		sb.WriteString(fmt.Sprintf(` link="%s"`, rt.Link))
	}
	
	sb.WriteString(">")
	sb.WriteString(rt.Content)
	sb.WriteString("</rich-text>")
	
	return sb.String()
}

// TextArea 文本区域原语（支持虚拟化）。
type TextArea struct {
	// 值
	Value string
	
	// 占位符
	Placeholder string
	
	// 只读
	ReadOnly bool
	
	// 等宽字体
	Monospace bool
	
	// 行数
	Lines int
	
	// 装饰
	Decorations []TextDecoration
	
	// 视口
	ViewportStart int
	ViewportEnd   int
	
	// 光标位置
	CaretPosition int
	
	// 选区
	SelectionStart int
	SelectionEnd   int
	
	// 事件
	OnInput    func(value string)
	OnViewport func(start, end int)
	OnCaret    func(position int)
	OnSelection func(start, end int)
	
	//  gutter
	ShowGutter bool
	GutterWidth int
}

// TextDecoration 文本装饰。
type TextDecoration struct {
	// 范围
	Start int
	End   int
	
	// 样式
	Color      string
	Background string
	Underline  bool
	
	// 类型（错误、警告、信息等）
	Type string
}

// Render 渲染文本区域。
func (ta *TextArea) Render() string {
	var sb strings.Builder
	
	sb.WriteString("<text-area")
	
	if ta.Placeholder != "" {
		sb.WriteString(fmt.Sprintf(` placeholder="%s"`, ta.Placeholder))
	}
	if ta.ReadOnly {
		sb.WriteString(" read-only")
	}
	if ta.Monospace {
		sb.WriteString(" monospace")
	}
	if ta.Lines > 0 {
		sb.WriteString(fmt.Sprintf(` lines="%d"`, ta.Lines))
	}
	if ta.ShowGutter {
		sb.WriteString(" gutter")
		if ta.GutterWidth > 0 {
			sb.WriteString(fmt.Sprintf(` gutter-width="%d"`, ta.GutterWidth))
		}
	}
	
	sb.WriteString(">")
	sb.WriteString(ta.Value)
	sb.WriteString("</text-area>")
	
	return sb.String()
}

// KeyCapture 键盘捕获原语。
type KeyCapture struct {
	// 捕获的按键
	Key string
	
	// 修饰键
	Ctrl  bool
	Shift bool
	Alt   bool
	Meta  bool
	
	// 全局捕获
	Global bool
	
	// 事件
	OnPress func()
	
	// 条件
	When string
}

// Render 渲染键盘捕获。
func (kc *KeyCapture) Render() string {
	var sb strings.Builder
	
	sb.WriteString("<key-capture")
	sb.WriteString(fmt.Sprintf(` key="%s"`, kc.Key))
	
	if kc.Ctrl {
		sb.WriteString(" ctrl")
	}
	if kc.Shift {
		sb.WriteString(" shift")
	}
	if kc.Alt {
		sb.WriteString(" alt")
	}
	if kc.Meta {
		sb.WriteString(" meta")
	}
	if kc.Global {
		sb.WriteString(" global")
	}
	if kc.When != "" {
		sb.WriteString(fmt.Sprintf(` :when="%s"`, kc.When))
	}
	
	sb.WriteString(" />")
	
	return sb.String()
}

// PointerArea 指针区域原语。
type PointerArea struct {
	// 区域
	X      int
	Y      int
	Width  int
	Height int
	
	// 事件
	OnMove  func(x, y int)
	OnDown  func(x, y int)
	OnUp    func(x, y int)
	OnEnter func()
	OnLeave func()
	
	// 光标
	Cursor string
}

// Render 渲染指针区域。
func (pa *PointerArea) Render() string {
	var sb strings.Builder
	
	sb.WriteString("<pointer-area")
	sb.WriteString(fmt.Sprintf(` x="%d" y="%d"`, pa.X, pa.Y))
	sb.WriteString(fmt.Sprintf(` width="%d" height="%d"`, pa.Width, pa.Height))
	
	if pa.Cursor != "" {
		sb.WriteString(fmt.Sprintf(` cursor="%s"`, pa.Cursor))
	}
	
	sb.WriteString(" />")
	
	return sb.String()
}

// Menu 菜单原语。
type Menu struct {
	// 菜单项
	Items []MenuItem
	
	// 事件
	OnSelect func(index int)
}

// MenuItem 菜单项。
type MenuItem struct {
	// 标签
	Label string
	
	// 图标
	Icon string
	
	// 快捷键
	Shortcut string
	
	// 分隔符
	Separator bool
	
	// 禁用
	Disabled bool
	
	// 子菜单
	Submenu *Menu
}

// Render 渲染菜单。
func (m *Menu) Render() string {
	var sb strings.Builder
	
	sb.WriteString("<menu>\n")
	
	for _, item := range m.Items {
		if item.Separator {
			sb.WriteString("  <menu-separator />\n")
			continue
		}
		
		sb.WriteString("  <menu-item")
		sb.WriteString(fmt.Sprintf(` label="%s"`, item.Label))
		
		if item.Icon != "" {
			sb.WriteString(fmt.Sprintf(` icon="%s"`, item.Icon))
		}
		if item.Shortcut != "" {
			sb.WriteString(fmt.Sprintf(` shortcut="%s"`, item.Shortcut))
		}
		if item.Disabled {
			sb.WriteString(" disabled")
		}
		
		sb.WriteString(" />\n")
	}
	
	sb.WriteString("</menu>")
	
	return sb.String()
}

// Popover 弹出框原语。
type Popover struct {
	// 锚点
	Anchor string
	
	// 位置
	Position string // top, bottom, left, right
	
	// 内容
	Content string
	
	// 显示
	Visible bool
	
	// 事件
	OnClose func()
}

// Render 渲染弹出框。
func (p *Popover) Render() string {
	var sb strings.Builder
	
	sb.WriteString("<popover")
	sb.WriteString(fmt.Sprintf(` anchor="%s"`, p.Anchor))
	
	if p.Position != "" {
		sb.WriteString(fmt.Sprintf(` position="%s"`, p.Position))
	}
	
	if p.Visible {
		sb.WriteString(" visible")
	}
	
	sb.WriteString(">\n")
	sb.WriteString("  ")
	sb.WriteString(p.Content)
	sb.WriteString("\n")
	sb.WriteString("</popover>")
	
	return sb.String()
}

// Tooltip 工具提示原语。
type Tooltip struct {
	// 文本
	Text string
	
	// 位置
	Position string // top, bottom, left, right
	
	// 延迟
	Delay int // 毫秒
}

// Render 渲染工具提示。
func (t *Tooltip) Render() string {
	var sb strings.Builder
	
	sb.WriteString("<tooltip")
	sb.WriteString(fmt.Sprintf(` text="%s"`, t.Text))
	
	if t.Position != "" {
		sb.WriteString(fmt.Sprintf(` position="%s"`, t.Position))
	}
	if t.Delay > 0 {
		sb.WriteString(fmt.Sprintf(` delay="%d"`, t.Delay))
	}
	
	sb.WriteString(" />")
	
	return sb.String()
}

// Dialog 对话框原语。
type Dialog struct {
	// 标题
	Title string
	
	// 内容
	Content string
	
	// 按钮
	Buttons []DialogButton
	
	// 显示
	Visible bool
	
	// 可关闭
	Closable bool
	
	// 事件
	OnClose func()
}

// DialogButton 对话框按钮。
type DialogButton struct {
	// 标签
	Label string
	
	// 样式
	Variant string // primary, secondary, danger
	
	// 事件
	OnClick func()
}

// Render 渲染对话框。
func (d *Dialog) Render() string {
	var sb strings.Builder
	
	sb.WriteString("<dialog")
	
	if d.Title != "" {
		sb.WriteString(fmt.Sprintf(` title="%s"`, d.Title))
	}
	
	if d.Visible {
		sb.WriteString(" visible")
	}
	if d.Closable {
		sb.WriteString(" closable")
	}
	
	sb.WriteString(">\n")
	sb.WriteString("  ")
	sb.WriteString(d.Content)
	sb.WriteString("\n")
	
	for _, btn := range d.Buttons {
		sb.WriteString(fmt.Sprintf(`  <button variant="%s">%s</button>\n`, btn.Variant, btn.Label))
	}
	
	sb.WriteString("</dialog>")
	
	return sb.String()
}
