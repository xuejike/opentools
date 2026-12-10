package calc

import (
	"math"
	"testing"
)

func TestBasicArithmetic(t *testing.T) {
	engine := New(nil)
	
	tests := []struct {
		expr     string
		expected float64
	}{
		{"1 + 2", 3},
		{"10 - 3", 7},
		{"4 * 5", 20},
		{"20 / 4", 5},
		{"2 + 3 * 4", 14},
		{"(2 + 3) * 4", 20},
		{"2^3", 8},
		{"mod(10, 3)", 1},
	}
	
	for _, tt := range tests {
		result, err := engine.Eval(tt.expr)
		if err != nil {
			t.Errorf("Eval(%s) error: %v", tt.expr, err)
			continue
		}
		
		f, _ := result.Value.Float64()
		if math.Abs(f-tt.expected) > 0.0001 {
			t.Errorf("Eval(%s) = %v, expected %v", tt.expr, f, tt.expected)
		}
	}
}

func TestPercent(t *testing.T) {
	engine := New(nil)
	
	result, err := engine.Eval("50%")
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	
	f, _ := result.Value.Float64()
	if math.Abs(f-0.5) > 0.0001 {
		t.Errorf("50%% = %v, expected 0.5", f)
	}
}

func TestVariables(t *testing.T) {
	engine := New(nil)
	
	// 设置变量
	_, err := engine.Eval("x = 10")
	if err != nil {
		t.Fatalf("Set variable error: %v", err)
	}
	
	// 使用变量
	result, err := engine.Eval("x * 2")
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	
	f, _ := result.Value.Float64()
	if math.Abs(f-20) > 0.0001 {
		t.Errorf("x * 2 = %v, expected 20", f)
	}
}

func TestPrevAns(t *testing.T) {
	engine := New(nil)
	
	// 计算第一个表达式
	_, err := engine.Eval("10")
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	
	// 使用 prev
	result, err := engine.Eval("prev + 5")
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	
	f, _ := result.Value.Float64()
	if math.Abs(f-15) > 0.0001 {
		t.Errorf("prev + 5 = %v, expected 15", f)
	}
	
	// 使用 ans
	result, err = engine.Eval("ans * 2")
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	
	f, _ = result.Value.Float64()
	if math.Abs(f-30) > 0.0001 {
		t.Errorf("ans * 2 = %v, expected 30", f)
	}
}

func TestFunctions(t *testing.T) {
	engine := New(nil)
	
	tests := []struct {
		expr     string
		expected float64
	}{
		{"sqrt(16)", 4},
		{"abs(-5)", 5},
		{"ceil(3.2)", 4},
		{"floor(3.8)", 3},
		{"round(3.5)", 4},
		{"min(1, 2, 3)", 1},
		{"max(1, 2, 3)", 3},
		{"sum(1, 2, 3)", 6},
		{"avg(2, 4, 6)", 4},
	}
	
	for _, tt := range tests {
		result, err := engine.Eval(tt.expr)
		if err != nil {
			t.Errorf("Eval(%s) error: %v", tt.expr, err)
			continue
		}
		
		f, _ := result.Value.Float64()
		if math.Abs(f-tt.expected) > 0.0001 {
			t.Errorf("Eval(%s) = %v, expected %v", tt.expr, f, tt.expected)
		}
	}
}

func TestTrigFunctions(t *testing.T) {
	engine := New(nil)
	
	// sin(0) = 0
	result, err := engine.Eval("sin(0)")
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	f, _ := result.Value.Float64()
	if math.Abs(f) > 0.0001 {
		t.Errorf("sin(0) = %v, expected 0", f)
	}
	
	// cos(0) = 1
	result, err = engine.Eval("cos(0)")
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	f, _ = result.Value.Float64()
	if math.Abs(f-1) > 0.0001 {
		t.Errorf("cos(0) = %v, expected 1", f)
	}
}

func TestConstants(t *testing.T) {
	engine := New(nil)
	
	// pi
	result, err := engine.Eval("pi")
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	f, _ := result.Value.Float64()
	if math.Abs(f-math.Pi) > 0.0001 {
		t.Errorf("pi = %v, expected %v", f, math.Pi)
	}
	
	// e
	result, err = engine.Eval("e")
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	f, _ = result.Value.Float64()
	if math.Abs(f-math.E) > 0.0001 {
		t.Errorf("e = %v, expected %v", f, math.E)
	}
}

func TestErrors(t *testing.T) {
	engine := New(nil)
	
	// 除零
	_, err := engine.Eval("1 / 0")
	if err != ErrDivideByZero {
		t.Errorf("Expected ErrDivideByZero, got %v", err)
	}
	
	// 无效表达式
	_, err = engine.Eval("1 +")
	if err == nil {
		t.Error("Expected error for invalid expression")
	}
	
	// 未定义变量
	_, err = engine.Eval("undefined_var")
	if err != ErrUndefinedVar {
		t.Errorf("Expected ErrUndefinedVar, got %v", err)
	}
}

func TestMultiLine(t *testing.T) {
	engine := New(nil)
	
	lines := []string{
		"x = 10",
		"y = 20",
		"x + y",
	}
	
	results, err := engine.EvalMultiLine(lines)
	if err != nil {
		t.Fatalf("EvalMultiLine error: %v", err)
	}
	
	if len(results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(results))
	}
	
	// 最后一个结果应该是 30
	f, _ := results[2].Value.Float64()
	if math.Abs(f-30) > 0.0001 {
		t.Errorf("Last result = %v, expected 30", f)
	}
}
