// Package jsontool 提供 JSON 工具的 ViewModel。
package jsontool

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ViewModel JSON 工具的 ViewModel。
type ViewModel struct {
	// 输入内容
	Input string

	// 输出内容
	Output string

	// 视图模式：text 或 tree
	ViewMode string

	// 宽松模式
	LenientMode bool

	// 文档
	doc *Document

	// 统计信息
	stats *Statistics

	// 树节点
	treeNodes []*TreeNode

	// 错误信息
	errorMsg string
	errorLn  int
	errorCol int

	// 可修复数量
	fixCount int
}

// NewViewModel 创建 ViewModel。
func NewViewModel() *ViewModel {
	return &ViewModel{
		ViewMode: "text",
		Input:    "",
		Output:   "",
	}
}

// OnInputChanged 输入变化时的回调。
func (vm *ViewModel) OnInputChanged() {
	vm.parse()
}

// parse 解析输入。
func (vm *ViewModel) parse() {
	if vm.Input == "" {
		vm.doc = nil
		vm.stats = nil
		vm.treeNodes = nil
		vm.Output = ""
		vm.errorMsg = ""
		vm.errorLn = 0
		vm.errorCol = 0
		vm.fixCount = 0
		return
	}

	vm.doc = Parse(vm.Input)

	if vm.doc.Valid {
		vm.errorMsg = ""
		vm.errorLn = 0
		vm.errorCol = 0

		// 计算统计信息
		vm.stats, _ = Analyze(vm.Input)

		// 构建树
		vm.treeNodes = []*TreeNode{BuildTree(vm.doc.Value, "$", 3)}

		// 格式化输出
		if vm.Output == "" || vm.Output == vm.Input {
			vm.Output, _ = Format(vm.Input, "  ")
		}
	} else {
		vm.errorMsg = vm.doc.Error
		vm.errorLn = vm.doc.ErrorLine
		vm.errorCol = vm.doc.ErrorCol

		// 尝试修复
		_, fixes, _ := Repair(vm.Input)
		vm.fixCount = fixes
	}
}

// Format 格式化。
func (vm *ViewModel) Format() {
	if vm.doc == nil || !vm.doc.Valid {
		return
	}
	output, err := Format(vm.Input, "  ")
	if err == nil {
		vm.Output = output
	}
}

// Minify 压缩。
func (vm *ViewModel) Minify() {
	if vm.doc == nil || !vm.doc.Valid {
		return
	}
	output, err := Minify(vm.Input)
	if err == nil {
		vm.Output = output
	}
}

// Validate 校验。
func (vm *ViewModel) Validate() {
	vm.parse()
}

// SortKeys 排序键。
func (vm *ViewModel) SortKeys() {
	if vm.doc == nil || !vm.doc.Valid {
		return
	}
	output, err := SortKeys(vm.Input, "  ")
	if err == nil {
		vm.Output = output
	}
}

// Repair 修复。
func (vm *ViewModel) Repair() {
	if vm.doc != nil && vm.doc.Valid {
		return
	}
	output, _, err := Repair(vm.Input)
	if err == nil {
		vm.Input = output
		vm.parse()
	}
}

// SwitchToText 切换到文本视图。
func (vm *ViewModel) SwitchToText() {
	vm.ViewMode = "text"
}

// SwitchToTree 切换到树视图。
func (vm *ViewModel) SwitchToTree() {
	vm.ViewMode = "tree"
}

// Close 关闭。
func (vm *ViewModel) Close() {
	// 由宿主处理
}

// IsValid 是否有效。
func (vm *ViewModel) IsValid() bool {
	return vm.doc != nil && vm.doc.Valid
}

// HasError 是否有错误。
func (vm *ViewModel) HasError() bool {
	return vm.doc != nil && !vm.doc.Valid
}

// CanRepair 是否可修复。
func (vm *ViewModel) CanRepair() bool {
	return vm.fixCount > 0
}

// ErrorLine 错误行。
func (vm *ViewModel) ErrorLine() int {
	return vm.errorLn
}

// ErrorCol 错误列。
func (vm *ViewModel) ErrorCol() int {
	return vm.errorCol
}

// FixCount 修复数量。
func (vm *ViewModel) FixCount() int {
	return vm.fixCount
}

// InputSize 输入大小。
func (vm *ViewModel) InputSize() int {
	return len(vm.Input)
}

// OutputSize 输出大小。
func (vm *ViewModel) OutputSize() int {
	return len(vm.Output)
}

// StatsText 统计文本。
func (vm *ViewModel) StatsText() string {
	if vm.stats == nil {
		return ""
	}
	parts := []string{}
	if vm.stats.MaxDepth > 0 {
		parts = append(parts, fmt.Sprintf("深度 %d", vm.stats.MaxDepth))
	}
	keyCount := vm.stats.Objects
	if keyCount > 0 {
		parts = append(parts, fmt.Sprintf("%d 个键", keyCount))
	}
	parts = append(parts, fmt.Sprintf("%d B → %d B", len(vm.Input), len(vm.Output)))
	return strings.Join(parts, " · ")
}

// TreeNodes 树节点。
func (vm *ViewModel) TreeNodes() []*TreeNode {
	return vm.treeNodes
}

// OutputSpans 输出语法高亮。
func (vm *ViewModel) OutputSpans() []map[string]interface{} {
	// 简单的语法高亮
	if vm.Output == "" {
		return nil
	}

	spans := []map[string]interface{}{}
	lines := strings.Split(vm.Output, "\n")

	for i, line := range lines {
		// 简单的关键词着色
		if strings.Contains(line, ":") {
			// 键
			colonIdx := strings.Index(line, ":")
			spans = append(spans, map[string]interface{}{
				"line":  i,
				"start": 0,
				"end":   colonIdx,
				"type":  "key",
			})
		}
	}

	return spans
}

// OnInputChange 输入变化处理。
func (vm *ViewModel) OnInputChange() {
	vm.parse()
}

// OnTreeSelect 树节点选择。
func (vm *ViewModel) OnTreeSelect(path string) {
	// 复制路径到剪贴板
	// 由宿主处理
}

// OnTreeExpand 树节点展开。
func (vm *ViewModel) OnTreeExpand(path string) {
	// 懒加载子节点
	// 由宿主处理
}

// TreeNode 树节点（导出给模板使用）。
type TreeNode struct {
	Key        string      `json:"key"`
	Value      interface{} `json:"value"`
	Type       string      `json:"type"`
	Path       string      `json:"path"`
	Children   []*TreeNode `json:"children,omitempty"`
	Expanded   bool        `json:"expanded"`
	ChildCount int         `json:"childCount,omitempty"`
}

// MarshalJSON 自定义序列化。
func (n *TreeNode) MarshalJSON() ([]byte, error) {
	type Alias TreeNode
	return json.Marshal(&struct {
		*Alias
		ValueDisplay string `json:"valueDisplay,omitempty"`
	}{
		Alias:        (*Alias)(n),
		ValueDisplay: formatValue(n.Value),
	})
}

// formatValue 格式化值显示。
func formatValue(v interface{}) string {
	switch val := v.(type) {
	case string:
		if len(val) > 50 {
			return fmt.Sprintf("%q...", val[:50])
		}
		return fmt.Sprintf("%q", val)
	case float64:
		if val == float64(int64(val)) {
			return fmt.Sprintf("%d", int64(val))
		}
		return fmt.Sprintf("%g", val)
	case bool:
		return fmt.Sprintf("%t", val)
	case nil:
		return "null"
	default:
		return ""
	}
}
