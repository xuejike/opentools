package viewmodel

import (
	"testing"
)

func TestBuilder(t *testing.T) {
	// 创建 ViewModel
	vm := NewBuilder().
		Field("title", "Hello").
		Field("count", 0).
		ReadOnlyField("id", "123").
		Action("increment", func() {
			// 动作实现
		}).
		Build()
	
	// 测试获取状态
	state := vm.GetState()
	if state["title"] != "Hello" {
		t.Errorf("期望 title = Hello，实际 %v", state["title"])
	}
	if state["count"] != 0 {
		t.Errorf("期望 count = 0，实际 %v", state["count"])
	}
	if state["id"] != "123" {
		t.Errorf("期望 id = 123，实际 %v", state["id"])
	}
	
	// 测试应用补丁
	err := vm.ApplyPatch(map[string]interface{}{
		"title": "World",
		"count": 5,
	})
	if err != nil {
		t.Fatalf("应用补丁失败: %v", err)
	}
	
	state = vm.GetState()
	if state["title"] != "World" {
		t.Errorf("期望 title = World，实际 %v", state["title"])
	}
	if state["count"] != 5 {
		t.Errorf("期望 count = 5，实际 %v", state["count"])
	}
	
	// 测试只读字段
	err = vm.ApplyPatch(map[string]interface{}{
		"id": "456",
	})
	if err == nil {
		t.Error("应该拒绝修改只读字段")
	}
}

func TestSchema(t *testing.T) {
	builder := NewBuilder().
		Field("name", "").
		Field("age", 0).
		Action("greet", func(name string) string {
			return "Hello, " + name
		})
	
	schema := builder.Schema()
	
	if len(schema.Fields) != 2 {
		t.Errorf("期望 2 个字段，实际 %d", len(schema.Fields))
	}
	
	if len(schema.Actions) != 1 {
		t.Errorf("期望 1 个动作，实际 %d", len(schema.Actions))
	}
	
	// 测试序列化
	data, err := schema.ToJSON()
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}
	
	// 测试反序列化
	schema2, err := FromJSON(data)
	if err != nil {
		t.Fatalf("反序列化失败: %v", err)
	}
	
	if len(schema2.Fields) != len(schema.Fields) {
		t.Errorf("字段数量不匹配")
	}
}

func TestSchemaValidation(t *testing.T) {
	// 测试合法 schema
	schema := &Schema{
		Fields: []Field{
			{Name: "name", Type: "string"},
			{Name: "age", Type: "integer"},
		},
		Actions: []Action{
			{Name: "greet"},
		},
	}
	
	if err := schema.Validate(); err != nil {
		t.Errorf("合法 schema 验证失败: %v", err)
	}
	
	// 测试非法字段名
	schema2 := &Schema{
		Fields: []Field{
			{Name: "", Type: "string"}, // 空名称
		},
	}
	
	if err := schema2.Validate(); err == nil {
		t.Error("应该拒绝空字段名")
	}
	
	// 测试非法字段名（以数字开头）
	schema3 := &Schema{
		Fields: []Field{
			{Name: "123field", Type: "string"},
		},
	}
	
	if err := schema3.Validate(); err == nil {
		t.Error("应该拒绝以数字开头的字段名")
	}
}

func TestNamingConversion(t *testing.T) {
	tests := []struct {
		camel string
		snake string
	}{
		{"HelloWorld", "hello_world"},
		{"UserName", "user_name"},
		{"ID", "i_d"},
		{"HTTPSConnection", "h_t_t_p_s_connection"},
	}
	
	for _, tt := range tests {
		if got := CamelToSnake(tt.camel); got != tt.snake {
			t.Errorf("CamelToSnake(%s) = %s, 期望 %s", tt.camel, got, tt.snake)
		}
	}
	
	// 测试 SnakeToCamel
	snakeTests := []struct {
		snake string
		camel string
	}{
		{"hello_world", "HelloWorld"},
		{"user_name", "UserName"},
	}
	
	for _, tt := range snakeTests {
		if got := SnakeToCamel(tt.snake); got != tt.camel {
			t.Errorf("SnakeToCamel(%s) = %s, 期望 %s", tt.snake, got, tt.camel)
		}
	}
}

func TestInferType(t *testing.T) {
	tests := []struct {
		value    interface{}
		expected string
	}{
		{"hello", "string"},
		{123, "integer"},
		{3.14, "number"},
		{true, "boolean"},
		{[]int{1, 2, 3}, "array"},
		{map[string]int{"a": 1}, "object"},
		{nil, "any"},
	}
	
	for _, tt := range tests {
		if got := inferType(tt.value); got != tt.expected {
			t.Errorf("inferType(%v) = %s, 期望 %s", tt.value, got, tt.expected)
		}
	}
}
