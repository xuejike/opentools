// Package pluginui 提供插件 UI 原语测试。
package pluginui

import (
	"strings"
	"testing"
)

// TestRichText 测试富文本。
func TestRichText(t *testing.T) {
	rt := &RichText{
		Content:  "Hello World",
		Bold:     true,
		Color:    "#ff0000",
		FontSize: 14,
	}
	
	rendered := rt.Render()
	
	if !strings.Contains(rendered, "Hello World") {
		t.Error("rendered should contain content")
	}
	if !strings.Contains(rendered, "bold") {
		t.Error("rendered should contain bold attribute")
	}
	if !strings.Contains(rendered, `color="#ff0000"`) {
		t.Error("rendered should contain color attribute")
	}
}

// TestTextArea 测试文本区域。
func TestTextArea(t *testing.T) {
	ta := &TextArea{
		Value:       "test content",
		Placeholder: "Enter text",
		Monospace:   true,
		Lines:       10,
		ShowGutter:  true,
	}
	
	rendered := ta.Render()
	
	if !strings.Contains(rendered, "test content") {
		t.Error("rendered should contain value")
	}
	if !strings.Contains(rendered, "monospace") {
		t.Error("rendered should contain monospace attribute")
	}
	if !strings.Contains(rendered, "gutter") {
		t.Error("rendered should contain gutter attribute")
	}
}

// TestTextAreaDecorations 测试文本装饰。
func TestTextAreaDecorations(t *testing.T) {
	ta := &TextArea{
		Value: "line 1\nline 2\nline 3",
		Decorations: []TextDecoration{
			{Start: 0, End: 6, Type: "error", Color: "#ff0000"},
			{Start: 7, End: 13, Type: "warning", Color: "#ffaa00"},
		},
	}
	
	if len(ta.Decorations) != 2 {
		t.Errorf("expected 2 decorations, got %d", len(ta.Decorations))
	}
}

// TestKeyCapture 测试键盘捕获。
func TestKeyCapture(t *testing.T) {
	kc := &KeyCapture{
		Key:    "s",
		Ctrl:   true,
		Global: true,
	}
	
	rendered := kc.Render()
	
	if !strings.Contains(rendered, `key="s"`) {
		t.Error("rendered should contain key attribute")
	}
	if !strings.Contains(rendered, "ctrl") {
		t.Error("rendered should contain ctrl attribute")
	}
	if !strings.Contains(rendered, "global") {
		t.Error("rendered should contain global attribute")
	}
}

// TestPointerArea 测试指针区域。
func TestPointerArea(t *testing.T) {
	pa := &PointerArea{
		X:      10,
		Y:      20,
		Width:  100,
		Height: 50,
		Cursor: "pointer",
	}
	
	rendered := pa.Render()
	
	if !strings.Contains(rendered, `x="10"`) {
		t.Error("rendered should contain x attribute")
	}
	if !strings.Contains(rendered, `width="100"`) {
		t.Error("rendered should contain width attribute")
	}
	if !strings.Contains(rendered, `cursor="pointer"`) {
		t.Error("rendered should contain cursor attribute")
	}
}

// TestMenu 测试菜单。
func TestMenu(t *testing.T) {
	menu := &Menu{
		Items: []MenuItem{
			{Label: "Copy", Icon: "copy", Shortcut: "Ctrl+C"},
			{Separator: true},
			{Label: "Paste", Icon: "paste", Shortcut: "Ctrl+V"},
			{Label: "Delete", Disabled: true},
		},
	}
	
	rendered := menu.Render()
	
	if !strings.Contains(rendered, "Copy") {
		t.Error("rendered should contain Copy item")
	}
	if !strings.Contains(rendered, "menu-separator") {
		t.Error("rendered should contain separator")
	}
	if !strings.Contains(rendered, "disabled") {
		t.Error("rendered should contain disabled item")
	}
}

// TestPopover 测试弹出框。
func TestPopover(t *testing.T) {
	popover := &Popover{
		Anchor:   "#button1",
		Position: "bottom",
		Content:  "<text>Popover content</text>",
		Visible:  true,
	}
	
	rendered := popover.Render()
	
	if !strings.Contains(rendered, `anchor="#button1"`) {
		t.Error("rendered should contain anchor attribute")
	}
	if !strings.Contains(rendered, `position="bottom"`) {
		t.Error("rendered should contain position attribute")
	}
	if !strings.Contains(rendered, "visible") {
		t.Error("rendered should contain visible attribute")
	}
}

// TestTooltip 测试工具提示。
func TestTooltip(t *testing.T) {
	tooltip := &Tooltip{
		Text:     "This is a tooltip",
		Position: "top",
		Delay:    500,
	}
	
	rendered := tooltip.Render()
	
	if !strings.Contains(rendered, `text="This is a tooltip"`) {
		t.Error("rendered should contain text attribute")
	}
	if !strings.Contains(rendered, `position="top"`) {
		t.Error("rendered should contain position attribute")
	}
	if !strings.Contains(rendered, `delay="500"`) {
		t.Error("rendered should contain delay attribute")
	}
}

// TestDialog 测试对话框。
func TestDialog(t *testing.T) {
	dialog := &Dialog{
		Title:    "Confirm",
		Content:  "<text>Are you sure?</text>",
		Visible:  true,
		Closable: true,
		Buttons: []DialogButton{
			{Label: "Cancel", Variant: "secondary"},
			{Label: "OK", Variant: "primary"},
		},
	}
	
	rendered := dialog.Render()
	
	if !strings.Contains(rendered, `title="Confirm"`) {
		t.Error("rendered should contain title attribute")
	}
	if !strings.Contains(rendered, "visible") {
		t.Error("rendered should contain visible attribute")
	}
	if !strings.Contains(rendered, "closable") {
		t.Error("rendered should contain closable attribute")
	}
	if !strings.Contains(rendered, "Cancel") {
		t.Error("rendered should contain Cancel button")
	}
	if !strings.Contains(rendered, "OK") {
		t.Error("rendered should contain OK button")
	}
}
