package jsonengine

import (
	"testing"
)

func TestParse(t *testing.T) {
	engine := New(nil)
	
	tests := []struct {
		input string
		valid bool
	}{
		{`{"name": "test"}`, true},
		{`[1, 2, 3]`, true},
		{`{"a": 1, "b": 2}`, true},
		{`{invalid}`, false},
		{`{"unclosed": `, false},
	}
	
	for _, tt := range tests {
		_, result := engine.Parse(tt.input)
		if result.Valid != tt.valid {
			t.Errorf("Parse(%s).Valid = %v, expected %v", tt.input, result.Valid, tt.valid)
		}
	}
}

func TestFormat(t *testing.T) {
	engine := New(nil)
	
	input := `{"name":"test","value":123}`
	output, err := engine.Format(input)
	if err != nil {
		t.Fatalf("Format error: %v", err)
	}
	
	// 应该包含换行和缩进
	if len(output) <= len(input) {
		t.Errorf("Format should expand JSON")
	}
}

func TestMinify(t *testing.T) {
	engine := New(nil)
	
	input := `{
  "name": "test",
  "value": 123
}`
	output, err := engine.Minify(input)
	if err != nil {
		t.Fatalf("Minify error: %v", err)
	}
	
	expected := `{"name":"test","value":123}`
	if output != expected {
		t.Errorf("Minify = %s, expected %s", output, expected)
	}
}

func TestValidate(t *testing.T) {
	engine := New(nil)
	
	// 有效 JSON
	result := engine.Validate(`{"valid": true}`)
	if !result.Valid {
		t.Error("Expected valid JSON")
	}
	
	// 无效 JSON
	result = engine.Validate(`{invalid}`)
	if result.Valid {
		t.Error("Expected invalid JSON")
	}
	if result.Error == nil {
		t.Error("Expected error")
	}
}

func TestRepair(t *testing.T) {
	engine := New(nil)
	
	tests := []struct {
		input   string
		repairs int
	}{
		{`{"a": 1,}`, 1},  // 尾随逗号
		{`{"a": 1`, 1},    // 缺失闭括号
		{`['a', 'b']`, 2}, // 单引号
	}
	
	for _, tt := range tests {
		_, repairs, err := engine.Repair(tt.input)
		if err != nil {
			t.Errorf("Repair(%s) error: %v", tt.input, err)
			continue
		}
		if repairs < tt.repairs {
			t.Errorf("Repair(%s) repairs = %d, expected >= %d", tt.input, repairs, tt.repairs)
		}
	}
}

func TestEscape(t *testing.T) {
	engine := New(nil)
	
	input := "hello\nworld\t\"test\""
	output := engine.Escape(input)
	
	expected := `hello\nworld\t\"test\"`
	if output != expected {
		t.Errorf("Escape = %s, expected %s", output, expected)
	}
}

func TestUnescape(t *testing.T) {
	engine := New(nil)
	
	input := `hello\nworld\t\"test\"`
	output, err := engine.Unescape(input)
	if err != nil {
		t.Fatalf("Unescape error: %v", err)
	}
	
	expected := "hello\nworld\t\"test\""
	if output != expected {
		t.Errorf("Unescape = %s, expected %s", output, expected)
	}
}

func TestSortKeys(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SortKeys = true
	engine := New(cfg)
	
	input := `{"c": 3, "a": 1, "b": 2}`
	output, err := engine.Format(input)
	if err != nil {
		t.Fatalf("Format error: %v", err)
	}
	
	// 键应该按字母顺序排列
	expected := `{
  "a": 1,
  "b": 2,
  "c": 3
}`
	if output != expected {
		t.Errorf("Format with SortKeys = %s, expected %s", output, expected)
	}
}

func TestLargeInput(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxInputSize = 100 // 设置较小的限制
	engine := New(cfg)
	
	// 创建大输入
	largeInput := make([]byte, 200)
	for i := range largeInput {
		largeInput[i] = 'a'
	}
	
	_, result := engine.Parse(string(largeInput))
	if result.Error != ErrTooLarge {
		t.Errorf("Expected ErrTooLarge, got %v", result.Error)
	}
}
