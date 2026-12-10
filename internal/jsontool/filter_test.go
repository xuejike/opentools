package jsontool

import (
	"testing"
)

func TestParseFilter(t *testing.T) {
	tests := []struct {
		expr  string
		valid bool
	}{
		{"@.price < 10", true},
		{"@.name == \"test\"", true},
		{"@.active == true", true},
		{"@.count >= 5", true},
		{"@.x != null", true},
		{"@.a > 1 && @.b < 10", true},
		{"@.x == 1 || @.y == 2", true},
		{"", false},
		{"invalid", false},
	}
	
	for _, tt := range tests {
		_, err := ParseFilter(tt.expr)
		if tt.valid && err != nil {
			t.Errorf("ParseFilter(%q) failed: %v", tt.expr, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("ParseFilter(%q) should fail", tt.expr)
		}
	}
}

func TestFilterEvaluate(t *testing.T) {
	data := map[string]interface{}{
		"name":   "test",
		"price":  15.5,
		"count":  10,
		"active": true,
	}
	
	tests := []struct {
		expr     string
		expected bool
	}{
		{"@.price > 10", true},
		{"@.price < 10", false},
		{"@.price >= 15.5", true},
		{"@.price <= 15.5", true},
		{"@.name == \"test\"", true},
		{"@.name != \"other\"", true},
		{"@.active == true", true},
		{"@.count == 10", true},
		{"@.count > 5 && @.price < 20", true},
		{"@.count > 100 || @.price < 20", true},
	}
	
	for _, tt := range tests {
		filter, err := ParseFilter(tt.expr)
		if err != nil {
			t.Errorf("ParseFilter(%q) failed: %v", tt.expr, err)
			continue
		}
		
		result, err := filter.Evaluate(data)
		if err != nil {
			t.Errorf("Evaluate(%q) failed: %v", tt.expr, err)
			continue
		}
		
		if result != tt.expected {
			t.Errorf("Evaluate(%q) = %v, expected %v", tt.expr, result, tt.expected)
		}
	}
}

func TestFilterWithNil(t *testing.T) {
	data := map[string]interface{}{
		"name":  "test",
		"value": nil,
	}
	
	// null 比较
	filter, _ := ParseFilter("@.value == null")
	result, _ := filter.Evaluate(data)
	if !result {
		t.Error("null == null should be true")
	}
	
	filter, _ = ParseFilter("@.name != null")
	result, _ = filter.Evaluate(data)
	if !result {
		t.Error("string != null should be true")
	}
	
	// 不存在的字段
	filter, _ = ParseFilter("@.nonexistent == null")
	result, _ = filter.Evaluate(data)
	if !result {
		t.Error("nonexistent field should be null")
	}
}

func TestResolvePath(t *testing.T) {
	data := map[string]interface{}{
		"name": "test",
		"nested": map[string]interface{}{
			"value": 42,
		},
		"items": []interface{}{1, 2, 3},
	}
	
	tests := []struct {
		path     string
		expected interface{}
		isRoot   bool
	}{
		{"@", data, true},
		{"@.name", "test", false},
		{"@.nested.value", 42, false},
		{"@.items[0]", 1, false},
		{"@.items[2]", 3, false},
	}
	
	for _, tt := range tests {
		result, err := resolvePath(tt.path, data)
		if err != nil {
			t.Errorf("resolvePath(%q) failed: %v", tt.path, err)
			continue
		}
		
		// 特殊处理 @ 返回整个对象
		if tt.isRoot {
			if result == nil {
				t.Errorf("resolvePath(@) should return data")
			}
			continue
		}
		
		if result != tt.expected {
			t.Errorf("resolvePath(%q) = %v, expected %v", tt.path, result, tt.expected)
		}
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		left     interface{}
		right    interface{}
		op       FilterOperator
		expected bool
	}{
		{10.0, 5.0, OpGreater, true},
		{5.0, 10.0, OpLess, true},
		{10.0, 10.0, OpEqual, true},
		{10.0, 5.0, OpNotEqual, true},
		{10.0, 10.0, OpGreaterEq, true},
		{10.0, 10.0, OpLessEq, true},
		{"abc", "abc", OpEqual, true},
		{"abc", "def", OpLess, true},
		{true, true, OpEqual, true},
		{true, false, OpNotEqual, true},
		{nil, nil, OpEqual, true},
		{nil, "test", OpNotEqual, true},
	}
	
	for _, tt := range tests {
		result, err := compare(tt.left, tt.right, tt.op)
		if err != nil {
			t.Errorf("compare(%v, %v, %s) failed: %v", tt.left, tt.right, tt.op, err)
			continue
		}
		
		if result != tt.expected {
			t.Errorf("compare(%v, %v, %s) = %v, expected %v", tt.left, tt.right, tt.op, result, tt.expected)
		}
	}
}

func TestQueryWithFilter(t *testing.T) {
	data := map[string]interface{}{
		"store": map[string]interface{}{
			"books": []interface{}{
				map[string]interface{}{
					"title": "Book1",
					"price": 10,
				},
				map[string]interface{}{
					"title": "Book2",
					"price": 20,
				},
				map[string]interface{}{
					"title": "Book3",
					"price": 5,
				},
			},
		},
	}
	
	// 查询价格小于 15 的书
	results, err := QueryWithFilter(data, "$.store.books[?(@.price < 15)]")
	if err != nil {
		t.Fatalf("QueryWithFilter failed: %v", err)
	}
	
	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}
	
	// 查询价格等于 20 的书
	results, err = QueryWithFilter(data, "$.store.books[?(@.price == 20)]")
	if err != nil {
		t.Fatalf("QueryWithFilter failed: %v", err)
	}
	
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
}

func TestLogicalExpressions(t *testing.T) {
	data := map[string]interface{}{
		"a": 5,
		"b": 15,
		"c": true,
	}
	
	tests := []struct {
		expr     string
		expected bool
	}{
		{"@.a > 0 && @.b > 0", true},
		{"@.a > 10 && @.b > 0", false},
		{"@.a > 10 || @.b > 0", true},
		{"@.a > 10 || @.b > 100", false},
		{"@.c == true && @.a < 10", true},
	}
	
	for _, tt := range tests {
		filter, err := ParseFilter(tt.expr)
		if err != nil {
			t.Errorf("ParseFilter(%q) failed: %v", tt.expr, err)
			continue
		}
		
		result, err := filter.Evaluate(data)
		if err != nil {
			t.Errorf("Evaluate(%q) failed: %v", tt.expr, err)
			continue
		}
		
		if result != tt.expected {
			t.Errorf("Evaluate(%q) = %v, expected %v", tt.expr, result, tt.expected)
		}
	}
}

func TestOperandParsing(t *testing.T) {
	tests := []struct {
		input    string
		expected OperandType
	}{
		{"@.field", OperandPath},
		{"@", OperandPath},
		{"\"string\"", OperandLiteral},
		{"'string'", OperandLiteral},
		{"true", OperandLiteral},
		{"false", OperandLiteral},
		{"null", OperandLiteral},
		{"42", OperandLiteral},
		{"3.14", OperandLiteral},
	}
	
	for _, tt := range tests {
		op, err := parseOperand(tt.input)
		if err != nil {
			t.Errorf("parseOperand(%q) failed: %v", tt.input, err)
			continue
		}
		
		if op.Type != tt.expected {
			t.Errorf("parseOperand(%q).Type = %d, expected %d", tt.input, op.Type, tt.expected)
		}
	}
}

func TestToFloat64(t *testing.T) {
	tests := []struct {
		input    interface{}
		expected float64
		isNum    bool
	}{
		{float64(3.14), 3.14, true},
		{float32(2.5), 2.5, true},
		{int(42), 42, true},
		{int64(100), 100, true},
		{"not a number", 0, false},
		{nil, 0, false},
	}
	
	for _, tt := range tests {
		result, isNum := toFloat64(tt.input)
		if isNum != tt.isNum {
			t.Errorf("toFloat64(%v).isNum = %v, expected %v", tt.input, isNum, tt.isNum)
		}
		if isNum && result != tt.expected {
			t.Errorf("toFloat64(%v) = %v, expected %v", tt.input, result, tt.expected)
		}
	}
}
