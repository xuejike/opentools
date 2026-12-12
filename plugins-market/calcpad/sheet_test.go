package calcpad

import (
	"math/big"
	"testing"
)

func TestSheet(t *testing.T) {
	sheet := NewSheet("test", "Test Sheet")
	
	// 添加行
	line := sheet.AddLine("1 + 2")
	if line.Error != "" {
		t.Errorf("unexpected error: %s", line.Error)
	}
	if line.Result != "3" {
		t.Errorf("expected '3', got '%s'", line.Result)
	}
	
	// 添加更多行
	sheet.AddLine("ans * 2")
	sheet.AddLine("prev + 10")
	
	// 检查行数
	if sheet.LineCount() != 3 {
		t.Errorf("expected 3 lines, got %d", sheet.LineCount())
	}
	
	// 获取行
	line, err := sheet.GetLine(2)
	if err != nil {
		t.Fatalf("GetLine failed: %v", err)
	}
	if line.Result != "6" {
		t.Errorf("expected '6', got '%s'", line.Result)
	}
}

func TestSheetUpdate(t *testing.T) {
	sheet := NewSheet("test", "Test Sheet")
	
	sheet.AddLine("1 + 1")
	
	// 更新行
	err := sheet.UpdateLine(1, "2 + 2")
	if err != nil {
		t.Fatalf("UpdateLine failed: %v", err)
	}
	
	line, _ := sheet.GetLine(1)
	if line.Result != "4" {
		t.Errorf("expected '4', got '%s'", line.Result)
	}
}

func TestSheetRemove(t *testing.T) {
	sheet := NewSheet("test", "Test Sheet")
	
	sheet.AddLine("1")
	sheet.AddLine("2")
	sheet.AddLine("3")
	
	// 移除第二行
	err := sheet.RemoveLine(2)
	if err != nil {
		t.Fatalf("RemoveLine failed: %v", err)
	}
	
	// 检查行数
	if sheet.LineCount() != 2 {
		t.Errorf("expected 2 lines, got %d", sheet.LineCount())
	}
	
	// 检查行号重新编号
	lines := sheet.GetLines()
	if lines[0].Number != 1 || lines[1].Number != 2 {
		t.Error("line numbers not renumbered correctly")
	}
}

func TestSheetVariables(t *testing.T) {
	sheet := NewSheet("test", "Test Sheet")
	
	// 设置变量
	sheet.SetVariable("x", new(big.Rat).SetInt64(10))
	
	// 使用变量
	line := sheet.AddLine("x * 2")
	if line.Result != "20" {
		t.Errorf("expected '20', got '%s'", line.Result)
	}
	
	// 检查变量
	val, ok := sheet.GetVariable("x")
	if !ok || val.Cmp(new(big.Rat).SetInt64(10)) != 0 {
		t.Errorf("expected x=10, got %v", val)
	}
}

func TestSheetError(t *testing.T) {
	sheet := NewSheet("test", "Test Sheet")
	
	// 无效表达式
	line := sheet.AddLine("1 +")
	if line.Error == "" {
		t.Error("expected error for invalid expression")
	}
}

func TestSheetClear(t *testing.T) {
	sheet := NewSheet("test", "Test Sheet")
	
	sheet.AddLine("1 + 1")
	sheet.SetVariable("x", new(big.Rat).SetInt64(10))
	
	sheet.Clear()
	
	if sheet.LineCount() != 0 {
		t.Errorf("expected 0 lines after clear, got %d", sheet.LineCount())
	}
	
	_, ok := sheet.GetVariable("x")
	if ok {
		t.Error("variables should be cleared")
	}
}

func TestSheetManager(t *testing.T) {
	manager := NewSheetManager(3)
	
	// 创建稿纸
	sheet1, err := manager.CreateSheet("Sheet 1")
	if err != nil {
		t.Fatalf("CreateSheet failed: %v", err)
	}
	
	sheet2, err := manager.CreateSheet("Sheet 2")
	if err != nil {
		t.Fatalf("CreateSheet failed: %v", err)
	}
	
	// 检查数量
	if manager.Count() != 2 {
		t.Errorf("expected 2 sheets, got %d", manager.Count())
	}
	
	// 获取稿纸
	got, ok := manager.GetSheet(sheet1.ID)
	if !ok || got.Name != "Sheet 1" {
		t.Error("GetSheet failed")
	}
	
	// 当前稿纸应该是第一个
	current, ok := manager.GetCurrentSheet()
	if !ok || current.ID != sheet1.ID {
		t.Error("current sheet should be sheet1")
	}
	
	// 切换当前稿纸
	err = manager.SetCurrentSheet(sheet2.ID)
	if err != nil {
		t.Fatalf("SetCurrentSheet failed: %v", err)
	}
	
	current, _ = manager.GetCurrentSheet()
	if current.ID != sheet2.ID {
		t.Error("current sheet should be sheet2")
	}
	
	// 删除稿纸
	err = manager.DeleteSheet(sheet1.ID)
	if err != nil {
		t.Fatalf("DeleteSheet failed: %v", err)
	}
	
	if manager.Count() != 1 {
		t.Errorf("expected 1 sheet after delete, got %d", manager.Count())
	}
}

func TestSheetManagerLimit(t *testing.T) {
	manager := NewSheetManager(2)
	
	manager.CreateSheet("Sheet 1")
	manager.CreateSheet("Sheet 2")
	
	// 第三个应该失败
	_, err := manager.CreateSheet("Sheet 3")
	if err == nil {
		t.Error("expected error when exceeding limit")
	}
}

func TestParseExpression(t *testing.T) {
	tests := []struct {
		expr     string
		expected int
	}{
		{"1 + 2", 3},
		{"x * 2", 3},
		{"sin(30)", 4},
		{"1.5 + 2.5", 3},
	}
	
	for _, tt := range tests {
		tokens, err := ParseExpression(tt.expr)
		if err != nil {
			t.Errorf("ParseExpression(%q) failed: %v", tt.expr, err)
			continue
		}
		if len(tokens) != tt.expected {
			t.Errorf("ParseExpression(%q) returned %d tokens, expected %d", tt.expr, len(tokens), tt.expected)
		}
	}
}

func TestValidateExpression(t *testing.T) {
	// 有效表达式
	err := ValidateExpression("1 + 2")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	
	// 空表达式
	err = ValidateExpression("")
	if err != nil {
		t.Errorf("expected no error for empty expression, got %v", err)
	}
	
	// 空白表达式
	err = ValidateExpression("   ")
	if err != nil {
		t.Errorf("expected no error for whitespace expression, got %v", err)
	}
}

func TestFormatResult(t *testing.T) {
	tests := []struct {
		input    *big.Rat
		expected string
	}{
		{new(big.Rat).SetInt64(3), "3"},
		{new(big.Rat).SetFrac64(314, 100), "3.14"},
		{new(big.Rat).SetInt64(3), "3"},
		{nil, ""},
	}
	
	for _, tt := range tests {
		result := formatResult(tt.input)
		if result != tt.expected {
			t.Errorf("formatResult(%v) = %q, expected %q", tt.input, result, tt.expected)
		}
	}
}
