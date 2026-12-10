package jsontool

import (
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{`{"name": "test"}`, true},
		{`[1, 2, 3]`, true},
		{`invalid`, false},
		{`{"key": }`, false},
	}
	
	for _, tt := range tests {
		doc := Parse(tt.input)
		if doc.Valid != tt.valid {
			t.Errorf("Parse(%q).Valid = %v, expected %v", tt.input, doc.Valid, tt.valid)
		}
	}
}

func TestFormat(t *testing.T) {
	input := `{"name":"test","value":123}`
	output, err := Format(input, "  ")
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}
	
	expected := "{\n  \"name\": \"test\",\n  \"value\": 123\n}"
	if output != expected {
		t.Errorf("Format output mismatch:\ngot:\n%s\nexpected:\n%s", output, expected)
	}
}

func TestMinify(t *testing.T) {
	input := `{
  "name": "test",
  "value": 123
}`
	output, err := Minify(input)
	if err != nil {
		t.Fatalf("Minify failed: %v", err)
	}
	
	expected := `{"name":"test","value":123}`
	if output != expected {
		t.Errorf("Minify output mismatch:\ngot: %s\nexpected: %s", output, expected)
	}
}

func TestSortKeys(t *testing.T) {
	input := `{"b": 2, "a": 1, "c": 3}`
	output, err := SortKeys(input, "")
	if err != nil {
		t.Fatalf("SortKeys failed: %v", err)
	}
	
	expected := `{"a":1,"b":2,"c":3}`
	if output != expected {
		t.Errorf("SortKeys output mismatch:\ngot: %s\nexpected: %s", output, expected)
	}
}

func TestRepair(t *testing.T) {
	tests := []struct {
		input    string
		expected string
		fixes    int
	}{
		{`{"key": "value",}`, `{"key": "value"}`, 1},
		{`{'key': 'value'}`, `{"key": "value"}`, 2},
		{`{"key": "value"`, `{"key": "value"}`, 1},
	}
	
	for _, tt := range tests {
		output, fixes, err := Repair(tt.input)
		if err != nil {
			t.Errorf("Repair(%q) failed: %v", tt.input, err)
			continue
		}
		if fixes < tt.fixes {
			t.Errorf("Repair(%q) fixes = %d, expected at least %d", tt.input, fixes, tt.fixes)
		}
		// 验证修复后的 JSON 有效
		if err := Validate(output); err != nil {
			t.Errorf("Repair(%q) output is invalid: %v", tt.input, err)
		}
	}
}

func TestParseJSONPath(t *testing.T) {
	tests := []struct {
		path  string
		valid bool
		parts int
	}{
		{"$", true, 1},
		{"$.name", true, 2},
		{"$.store.book", true, 3},
		{"$.store.book[0]", true, 4},
		{"$.store.book[*]", true, 4},
		{"$['store']['book']", true, 3},
		{"invalid", false, 0},
	}
	
	for _, tt := range tests {
		jp, err := ParseJSONPath(tt.path)
		if tt.valid {
			if err != nil {
				t.Errorf("ParseJSONPath(%q) failed: %v", tt.path, err)
				continue
			}
			if len(jp.Parts) != tt.parts {
				t.Errorf("ParseJSONPath(%q) parts = %d, expected %d", tt.path, len(jp.Parts), tt.parts)
			}
		} else {
			if err == nil {
				t.Errorf("ParseJSONPath(%q) should fail", tt.path)
			}
		}
	}
}

func TestQuery(t *testing.T) {
	data := map[string]interface{}{
		"store": map[string]interface{}{
			"book": []interface{}{
				map[string]interface{}{
					"title":  "Book1",
					"price":  10,
				},
				map[string]interface{}{
					"title":  "Book2",
					"price":  20,
				},
			},
		},
	}
	
	tests := []struct {
		path     string
		expected int
	}{
		{"$.store.book", 1},
		{"$.store.book[0]", 1},
		{"$.store.book[*]", 2},
		{"$.store.book[0].title", 1},
	}
	
	for _, tt := range tests {
		results, err := Query(data, tt.path)
		if err != nil {
			t.Errorf("Query(%q) failed: %v", tt.path, err)
			continue
		}
		if len(results) != tt.expected {
			t.Errorf("Query(%q) returned %d results, expected %d", tt.path, len(results), tt.expected)
		}
	}
}

func TestBuildTree(t *testing.T) {
	data := map[string]interface{}{
		"name": "test",
		"items": []interface{}{1, 2, 3},
		"nested": map[string]interface{}{
			"key": "value",
		},
	}
	
	tree := BuildTree(data, "$", 3)
	
	if tree.Type != "object" {
		t.Errorf("expected object type, got %s", tree.Type)
	}
	
	if len(tree.Children) != 3 {
		t.Errorf("expected 3 children, got %d", len(tree.Children))
	}
}

func TestGetColor(t *testing.T) {
	tests := []struct {
		value    interface{}
		expected string
	}{
		{"string", "string"},
		{float64(123), "number"},
		{true, "boolean"},
		{nil, "null"},
		{map[string]interface{}{}, "object"},
		{[]interface{}{}, "array"},
	}
	
	for _, tt := range tests {
		color := GetColor(tt.value)
		if color != tt.expected {
			t.Errorf("GetColor(%v) = %s, expected %s", tt.value, color, tt.expected)
		}
	}
}

func TestAnalyze(t *testing.T) {
	input := `{
		"name": "test",
		"count": 42,
		"active": true,
		"items": [1, 2, 3],
		"nested": {
			"key": "value"
		},
		"nothing": null
	}`
	
	stats, err := Analyze(input)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	
	if stats.Objects != 2 {
		t.Errorf("expected 2 objects, got %d", stats.Objects)
	}
	if stats.Arrays != 1 {
		t.Errorf("expected 1 array, got %d", stats.Arrays)
	}
	if stats.Strings != 2 {
		t.Errorf("expected 2 strings, got %d", stats.Strings)
	}
	if stats.Numbers != 4 {
		t.Errorf("expected 4 numbers, got %d", stats.Numbers)
	}
	if stats.Booleans != 1 {
		t.Errorf("expected 1 boolean, got %d", stats.Booleans)
	}
	if stats.Nulls != 1 {
		t.Errorf("expected 1 null, got %d", stats.Nulls)
	}
}
