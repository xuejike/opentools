// Package calcpad 提供计算稿纸的 ViewModel。
package calcpad

import (
	"fmt"
	"time"
)

// ViewModel 计算稿纸的 ViewModel。
type ViewModel struct {
	// 稿纸名称
	SheetName string

	// 当前稿纸索引
	CurrentSheet int

	// 稿纸列表
	sheets []*Sheet

	// 当前行索引
	currentLine int

	// 最后保存时间
	lastSave time.Time
}

// NewViewModel 创建 ViewModel。
func NewViewModel() *ViewModel {
	vm := &ViewModel{
		sheets:   []*Sheet{NewSheet("default", "稿纸 1")},
		lastSave: time.Now(),
	}
	vm.SheetName = vm.sheets[0].Name
	return vm
}

// currentSheet 获取当前稿纸。
func (vm *ViewModel) currentSheetObj() *Sheet {
	if vm.CurrentSheet < 0 || vm.CurrentSheet >= len(vm.sheets) {
		return nil
	}
	return vm.sheets[vm.CurrentSheet]
}

// LineCount 行数。
func (vm *ViewModel) LineCount() int {
	sheet := vm.currentSheetObj()
	if sheet == nil {
		return 0
	}
	return len(sheet.Lines)
}

// VarCount 变量数量。
func (vm *ViewModel) VarCount() int {
	sheet := vm.currentSheetObj()
	if sheet == nil {
		return 0
	}
	return len(sheet.Variables)
}

// LineNumber 获取行号。
func (vm *ViewModel) LineNumber(i int) int {
	sheet := vm.currentSheetObj()
	if sheet == nil || i >= len(sheet.Lines) {
		return i + 1
	}
	return sheet.Lines[i].Number
}

// LineExpr 获取行表达式。
func (vm *ViewModel) LineExpr(i int) string {
	sheet := vm.currentSheetObj()
	if sheet == nil || i >= len(sheet.Lines) {
		return ""
	}
	return sheet.Lines[i].Expression
}

// LineResult 获取行结果。
func (vm *ViewModel) LineResult(i int) string {
	sheet := vm.currentSheetObj()
	if sheet == nil || i >= len(sheet.Lines) {
		return ""
	}
	return sheet.Lines[i].Result
}

// LineError 获取行错误。
func (vm *ViewModel) LineError(i int) string {
	sheet := vm.currentSheetObj()
	if sheet == nil || i >= len(sheet.Lines) {
		return ""
	}
	return sheet.Lines[i].Error
}

// LineVarName 获取行变量名（如果有赋值）。
func (vm *ViewModel) LineVarName(i int) string {
	sheet := vm.currentSheetObj()
	if sheet == nil || i >= len(sheet.Lines) {
		return ""
	}
	expr := sheet.Lines[i].Expression
	// 简单的变量赋值检测
	for j, c := range expr {
		if c == '=' && (j+1 >= len(expr) || expr[j+1] != '=') {
			return expr[:j]
		}
	}
	return ""
}

// LineClass 获取行样式类。
func (vm *ViewModel) LineClass(i int) string {
	sheet := vm.currentSheetObj()
	if sheet == nil || i >= len(sheet.Lines) {
		return ""
	}
	if sheet.Lines[i].Error != "" {
		return "error"
	}
	if sheet.Lines[i].Selected {
		return "selected"
	}
	return ""
}

// SheetList 稿纸列表。
func (vm *ViewModel) SheetList() []map[string]interface{} {
	result := make([]map[string]interface{}, len(vm.sheets))
	for i, sheet := range vm.sheets {
		result[i] = map[string]interface{}{
			"value": i,
			"label": sheet.Name,
		}
	}
	return result
}

// LastSaveTime 最后保存时间。
func (vm *ViewModel) LastSaveTime() string {
	if vm.lastSave.IsZero() {
		return "未保存"
	}
	diff := time.Since(vm.lastSave)
	if diff < time.Minute {
		return "刚刚"
	}
	if diff < time.Hour {
		return fmt.Sprintf("%d 分钟前", int(diff.Minutes()))
	}
	return vm.lastSave.Format("15:04")
}

// OnNameChange 名称变化。
func (vm *ViewModel) OnNameChange() {
	sheet := vm.currentSheetObj()
	if sheet != nil {
		sheet.Name = vm.SheetName
	}
}

// OnSheetChange 稿纸切换。
func (vm *ViewModel) OnSheetChange() {
	sheet := vm.currentSheetObj()
	if sheet != nil {
		vm.SheetName = sheet.Name
	}
}

// OnLineChange 行内容变化。
func (vm *ViewModel) OnLineChange(i int, value string) {
	sheet := vm.currentSheetObj()
	if sheet == nil {
		return
	}
	if i >= len(sheet.Lines) {
		// 新增行
		sheet.AddLine(value)
	} else {
		// 更新行（UpdateLine 使用 1-based 行号）
		_ = sheet.UpdateLine(i+1, value)
	}
}

// OnLineSubmit 行提交（回车）。
func (vm *ViewModel) OnLineSubmit(i int) {
	sheet := vm.currentSheetObj()
	if sheet == nil {
		return
	}
	// 添加新行
	sheet.AddLine("")
}

// NewSheet 新建稿纸。
func (vm *ViewModel) NewSheet() {
	name := fmt.Sprintf("稿纸 %d", len(vm.sheets)+1)
	sheet := NewSheet(fmt.Sprintf("sheet-%d", len(vm.sheets)), name)
	vm.sheets = append(vm.sheets, sheet)
	vm.CurrentSheet = len(vm.sheets) - 1
	vm.SheetName = name
}

// SaveSheet 保存稿纸。
func (vm *ViewModel) SaveSheet() {
	// 由宿主处理持久化
	vm.lastSave = time.Now()
}

// LoadSheet 打开稿纸。
func (vm *ViewModel) LoadSheet() {
	// 由宿主处理文件选择
}

// ClearAll 清空。
func (vm *ViewModel) ClearAll() {
	sheet := vm.currentSheetObj()
	if sheet == nil {
		return
	}
	sheet.Clear()
}

// CalcAll 计算全部。
func (vm *ViewModel) CalcAll() {
	sheet := vm.currentSheetObj()
	if sheet == nil {
		return
	}
	// 逐行重新计算
	for i, line := range sheet.Lines {
		_ = sheet.UpdateLine(i+1, line.Expression)
	}
}

// Close 关闭。
func (vm *ViewModel) Close() {
	// 由宿主处理
}
